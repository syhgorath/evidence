//go:build webview && darwin

package main

// Süreç gözlemcisi: izlenen uygulamanın süreç ağacını, komut satırlarını, çıkış kodlarını ve açtığı bağlantıları
// izler; olayları kanalla izleme döngüsüne gönderir (kayıt, internal/watch Recorder'ı tek goroutine'den kullanır).
// Kök süreç: izlenen pencerenin uygulaması; tarayıcıda yerel bir adres (http://127.0.0.1:PORT) açıksa o portu
// dinleyen süreç (yerelde çalışan web arayüzlü uygulamalar: GitArc, KeyLab, Evidence).

import (
	"os/exec"
	"strconv"
	"sync"
	"time"

	"evidence/internal/store"
	"evidence/internal/watch"
)

const (
	probeWait   = 100 // ms: kqueue bekleme; bağlantılar da bu aralıkla okunur
	probeMaxPID = 400 // izlenen en çok süreç (ağaç taşarsa yenileri izlenmez)
)

type probeKind int

const (
	probeProc probeKind = iota // yeni süreç ya da exec: pid, ppid, text = komut satırı
	probeExit                  // code
	probeConn                  // text = uzak adres
	probeLog                   // text = günlük satırı (probe_log_darwin.go)
)

type probeEvent struct {
	kind            probeKind
	at              time.Time
	pid, ppid, code int
	text            string
}

type probeProcInfo struct {
	pid, ppid int
	cmd       string
}

type procProbe struct {
	root   int
	events chan probeEvent
	done   chan struct{}
	wg     sync.WaitGroup
	mu     sync.Mutex
	live   map[int]probeProcInfo
	conns  map[string]bool
	kq     int
	logCmd *exec.Cmd // probe_log_darwin.go
}

// startProbe: root'un ağacını ve günlüğünü (subsystem: uygulamanın paket kimliği) izlemeye başlar; root
// geçersizse nil (izleme gözlemcisiz sürer).
func startProbe(root int, subsystem string) *procProbe {
	if root <= 0 {
		return nil
	}
	kq := probeOpen()
	if kq < 0 {
		return nil
	}
	p := &procProbe{root: root, events: make(chan probeEvent, 512), done: make(chan struct{}),
		live: map[int]probeProcInfo{}, conns: map[string]bool{}, kq: kq}
	p.add(root, probePPid(root), false)
	p.scan(root)
	p.startLog(subsystem)
	p.wg.Add(1)
	go p.loop()
	return p
}

func (p *procProbe) stop() {
	if p == nil {
		return
	}
	close(p.done)
	p.stopLog()
	p.wg.Wait()
	probeClose(p.kq)
}

// ch: olay kanalı; gözlemci yoksa nil (select'te hiç gelmez).
func (p *procProbe) ch() <-chan probeEvent {
	if p == nil {
		return nil
	}
	return p.events
}

// snapshot: şu an çalışan süreçler (kayıt başlarken "zaten çalışıyor" olarak yazılır).
func (p *procProbe) snapshot() []probeProcInfo {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]probeProcInfo, 0, len(p.live))
	for _, i := range p.live {
		out = append(out, i)
	}
	return out
}

func (p *procProbe) pids() []int {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]int, 0, len(p.live))
	for pid := range p.live {
		out = append(out, pid)
	}
	return out
}

func (p *procProbe) loop() {
	defer p.wg.Done()
	last := time.Now()
	for {
		select {
		case <-p.done:
			return
		default:
		}
		if pid, bits, code, ok := probeNext(p.kq, probeWait); ok {
			p.handle(pid, bits, code)
		}
		if time.Since(last) >= probeWait*time.Millisecond {
			last = time.Now()
			p.sampleConns()
		}
	}
}

func (p *procProbe) handle(pid, bits, code int) {
	if bits&1 != 0 {
		p.scan(pid)
	}
	if bits&2 != 0 {
		cmd := probeArgs(pid)
		p.mu.Lock()
		i, ok := p.live[pid]
		i.cmd = cmd
		if ok {
			p.live[pid] = i
		}
		p.mu.Unlock()
		if ok {
			p.send(probeEvent{kind: probeProc, pid: pid, ppid: i.ppid, text: cmd})
		}
	}
	if bits&4 != 0 {
		p.sampleConn(pid) // kısa ömürlü sürecin son bağlantısı
		p.mu.Lock()
		delete(p.live, pid)
		p.mu.Unlock()
		p.send(probeEvent{kind: probeExit, pid: pid, code: code})
	}
}

// scan: pid'in (yeni) alt süreçlerini, onların da alt süreçlerini izlemeye alır.
func (p *procProbe) scan(pid int) {
	for _, c := range probeChildren(pid) {
		if p.add(c, pid, true) {
			p.scan(c)
		}
	}
}

// add: süreci izlemeye alır; yeni değilse ya da sınır doluysa false. announce: kayda yeni süreç olarak gider.
func (p *procProbe) add(pid, ppid int, announce bool) bool {
	p.mu.Lock()
	_, seen := p.live[pid]
	full := len(p.live) >= probeMaxPID
	p.mu.Unlock()
	if seen || full || !probeWatch(p.kq, pid) {
		return false
	}
	cmd := probeArgs(pid)
	p.mu.Lock()
	p.live[pid] = probeProcInfo{pid: pid, ppid: ppid, cmd: cmd}
	p.mu.Unlock()
	if announce {
		p.send(probeEvent{kind: probeProc, pid: pid, ppid: ppid, text: cmd})
	}
	return true
}

func (p *procProbe) sampleConns() {
	for _, pid := range p.pids() {
		p.sampleConn(pid)
	}
}

func (p *procProbe) sampleConn(pid int) {
	for _, remote := range probeConns(pid) {
		k := strconv.Itoa(pid) + " " + remote
		if p.conns[k] {
			continue
		}
		p.conns[k] = true
		p.send(probeEvent{kind: probeConn, pid: pid, text: remote})
	}
}

// send: döngü yetişemiyorsa olay atlanır (gözlemci beklemez; kayıt sınırlıdır zaten).
func (p *procProbe) send(e probeEvent) {
	e.at = time.Now()
	select {
	case p.events <- e:
	default:
	}
}

// probeTarget: izlenecek kök süreç ve günlük alt sistemi. Tarayıcıda yerel adresli bir sayfa açıksa (adres
// x-ray'den) o portu dinleyen süreç (alt sistemi bilinmez); değilse pencerenin uygulaması ve paket kimliği.
func probeTarget(appPID int, x *store.XRay) (int, string) {
	if x != nil && x.URL != "" {
		if port := watch.LoopbackPort(x.URL); port > 0 {
			if pid := probeListener(port); pid > 0 {
				return pid, ""
			}
		}
	}
	if x != nil && x.App != nil {
		return appPID, x.App.Bundle
	}
	return appPID, ""
}

// probeStart: kayıt başlarken: o an çalışan süreçler "zaten çalışıyor" olarak kayda geçer (ağaç için).
func (w *watcher) probeStart() {
	for _, i := range w.probe.snapshot() {
		w.rec.Existing(i.pid, i.ppid, i.cmd)
	}
}

// onProbe: gözlemcinin olayı kayda geçer; kayıt başlamadıysa (hazır beklerken) yok sayılır.
func (w *watcher) onProbe(e probeEvent) {
	if !w.recording {
		return
	}
	at := max(e.at.Sub(w.start), 0)
	switch e.kind {
	case probeProc:
		w.rec.Proc(at, e.pid, e.ppid, e.text)
	case probeExit:
		w.rec.ProcExit(at, e.pid, e.code)
	case probeConn:
		w.rec.Conn(at, e.pid, e.text)
	case probeLog:
		w.rec.Log(at, e.pid, e.text)
	}
}
