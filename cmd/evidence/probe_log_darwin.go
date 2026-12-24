//go:build webview && darwin

package main

// Süreç gözlemcisinin günlük parçası: izlenen süreçlerin (kök ve o an çalışan alt süreçleri) sistem günlüğüne
// yazdığı hata kayıtları ve uygulamanın kendi alt sisteminin kayıtları, "log stream" ile. Root gerekmez.
// Sorgu başlarken kurulur: sonradan açılan kısa ömürlü süreçler (git…) günlüğe zaten yazmaz.

import (
	"bufio"
	"os/exec"

	"evidence/internal/watch"
)

// startLog: log stream'i başlatır; başlatılamazsa (sorgu boş, log yok) sessizce geçer.
func (p *procProbe) startLog(subsystem string) {
	pred := watch.LogPredicate(p.pids(), subsystem)
	if pred == "" {
		return
	}
	cmd := exec.Command("/usr/bin/log", "stream", "--style", "ndjson", "--level", "default", "--predicate", pred)
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return
	}
	p.logCmd = cmd
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		sc := bufio.NewScanner(out)
		sc.Buffer(make([]byte, 64*1024), 1024*1024)
		for sc.Scan() {
			if pid, text, ok := watch.ParseLogLine(sc.Bytes()); ok {
				p.send(probeEvent{kind: probeLog, pid: pid, text: text})
			}
		}
		cmd.Wait()
	}()
}

// stopLog: log stream'i kapatır (okuyucu boru kapanınca biter).
func (p *procProbe) stopLog() {
	if p.logCmd != nil && p.logCmd.Process != nil {
		p.logCmd.Process.Kill()
	}
}
