package watch

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"evidence/internal/store"
)

// İzlenen uygulamanın dışarıdan görülen işleri: başlattığı süreçler (alt süreçleriyle), açtığı ağ bağlantıları ve
// sistem günlüğüne yazdıkları. Yerel tarafın (kqueue, soket, log stream) bulduklarını tutar; sonuçta zaman
// çizgisine dönüşür. Her iş bir tıklamaya bağlanır: tıklamadan sonra clickWindow içinde başlayan süreç, ya da
// tıklamaya bağlı bir sürecin alt süreci. Bağlanamayanlar "arka plan"dır ve sonuçta özetlenir (uygulamanın
// kendi düzenli işleri, ör. her 5 saniyede "git status", zaman çizgisini doldurmasın).

const (
	clickWindow = 10 * time.Second
	maxProcs    = 80 // zaman çizgisine tek tek yazılan en çok süreç (arka plan özeti hariç)
	maxConns    = 40
	maxLogs     = 40
	maxCmd      = 240
	bgKinds     = 6 // arka plan özetinde en çok bu kadar komut türü
)

type proc struct {
	pid, ppid int
	start     time.Duration
	end       time.Duration
	cmd       string
	code      int
	exited    bool
	existing  bool // kayıt başlamadan önce de çalışıyordu (uygulamanın kendisi, yardımcı süreci)
	click     int  // bağlı tıklamanın sırası; -1: arka plan
}

type activity struct {
	procs   map[int]*proc
	order   []int   // görülme sırası
	conns   []event // tıklamaya bağlı bağlantılar (sınır yalnız bunları sayar)
	bgConns []event // bağlanamayanlar (özetlenmezse yazılır; en çok maxConns)
	bgConnN int     // bağlanamayanların hepsi (özet için)
	bgFirst time.Duration
	connK   map[string]bool
	logs    []event
	drop    map[string]int // sınırı aşan olay sayısı (tür başına)
	foldBG  bool           // arka plan tıklama olmasa da özetlenir (uzun takip)
}

// FoldBackground: tıklamaya bağlanamayan süreç ve bağlantılar, kayıtta tıklama olmasa da özetlenir (takip:
// saatler süren kayıtta uygulamanın düzenli işleri zaman çizgisini doldurmasın).
func (r *Recorder) FoldBackground() { r.act().foldBG = true }

func (r *Recorder) act() *activity {
	if r.activity == nil {
		r.activity = &activity{procs: map[int]*proc{}, connK: map[string]bool{}, drop: map[string]int{}}
	}
	return r.activity
}

// Existing: kayıt başlarken çalışan süreç (uygulama ve yardımcıları); zaman çizgisine yazılmaz, ağaç için tutulur.
func (r *Recorder) Existing(pid, ppid int, cmd string) {
	a := r.act()
	if _, ok := a.procs[pid]; !ok {
		a.procs[pid] = &proc{pid: pid, ppid: ppid, cmd: shortCmd(cmd), existing: true, click: -1}
	}
}

// Proc: yeni süreç ya da sürecin yeni programı (exec). Aynı pid ikinci kez gelirse yalnız komutu güncellenir.
func (r *Recorder) Proc(at time.Duration, pid, ppid int, cmd string) {
	a := r.act()
	if p, ok := a.procs[pid]; ok {
		if c := shortCmd(cmd); c != "" {
			p.cmd = c
		}
		return
	}
	click := r.clickAt(at)
	if parent := a.procs[ppid]; parent != nil && !parent.existing && parent.click >= 0 {
		click = parent.click // tıklamanın başlattığı sürecin alt süreci, pencere dışında başlasa da ona bağlı
	}
	c := shortCmd(cmd)
	if c == "" {
		c = fmt.Sprintf("süreç %d", pid) // komut satırı okunamadı (çok kısa sürdü)
	}
	a.procs[pid] = &proc{pid: pid, ppid: ppid, start: at, cmd: c, click: click}
	a.order = append(a.order, pid)
}

// ProcExit: süreç bitti. code: çıkış kodu; sinyalle durduysa -1.
func (r *Recorder) ProcExit(at time.Duration, pid, code int) {
	if p := r.act().procs[pid]; p != nil && !p.exited {
		p.end, p.code, p.exited = at, code, true
	}
}

// Conn: sürecin açtığı bağlantı (remote: "140.82.121.4:443"); süreç ve adres başına bir kez yazılır.
func (r *Recorder) Conn(at time.Duration, pid int, remote string) {
	a := r.act()
	key := fmt.Sprint(pid, " ", remote)
	if remote == "" || a.connK[key] {
		return
	}
	a.connK[key] = true
	text := "bağlantı: " + remote
	if p := a.procs[pid]; p != nil {
		text += " (" + progName(p.cmd) + ")"
	}
	e := event{at: at, kind: store.TLNet, text: text, frame: -1, pid: pid}
	if !r.attached(e) { // arka plan: bağlı bağlantıların sınırını doldurmasın
		if a.bgConnN == 0 {
			a.bgFirst = at
		}
		a.bgConnN++
		if len(a.bgConns) < maxConns {
			a.bgConns = append(a.bgConns, e)
		}
		return
	}
	if len(a.conns) >= maxConns {
		a.drop[store.TLNet]++
		return
	}
	a.conns = append(a.conns, e)
}

// Log: sürecin sistem günlüğüne yazdığı hata/uyarı satırı; art arda aynı satır bir kez yazılır.
func (r *Recorder) Log(at time.Duration, pid int, text string) {
	a := r.act()
	text = store.MaskSecrets(strings.Join(strings.Fields(text), " "))
	if text == "" || (len(a.logs) > 0 && a.logs[len(a.logs)-1].text == text) {
		return
	}
	if len(a.logs) >= maxLogs {
		a.drop[store.TLLog]++
		return
	}
	a.logs = append(a.logs, event{at: at, kind: store.TLLog, text: text, frame: -1, pid: pid})
}

// clickAt: at anından önceki clickWindow içindeki son tıklamanın sırası; yoksa -1.
func (r *Recorder) clickAt(at time.Duration) int {
	n, found := 0, -1
	for _, e := range r.events {
		if e.kind != store.TLClick {
			continue
		}
		if e.at <= at && at-e.at <= clickWindow {
			found = n
		}
		n++
	}
	return found
}

func (r *Recorder) hasClicks() bool {
	for _, e := range r.events {
		if e.kind == store.TLClick {
			return true
		}
	}
	return false
}

// shortCmd: komut satırı; program yolu adına indirilir, gizli bilgi maskelenir, uzunsa kısaltılır.
func shortCmd(cmd string) string {
	f := strings.Fields(cmd)
	if len(f) == 0 {
		return ""
	}
	f[0] = filepath.Base(f[0])
	s := store.MaskSecrets(strings.Join(f, " "))
	if r := []rune(s); len(r) > maxCmd {
		s = string(r[:maxCmd]) + "…"
	}
	return s
}

func progName(cmd string) string {
	if f := strings.Fields(cmd); len(f) > 0 {
		return f[0]
	}
	return "?"
}

// procText: "git push origin main → çıkış 1 (1.2 sn)".
func (p *proc) text() string {
	switch {
	case !p.exited:
		return p.cmd + " → sürüyor"
	case p.code < 0:
		return fmt.Sprintf("%s → durduruldu (%s)", p.cmd, secs(p.end-p.start))
	case p.code == 0:
		return fmt.Sprintf("%s → tamam (%s)", p.cmd, secs(p.end-p.start))
	}
	return fmt.Sprintf("%s → çıkış %d (%s)", p.cmd, p.code, secs(p.end-p.start))
}

func secs(d time.Duration) string {
	return fmt.Sprintf("%.1f sn", d.Seconds())
}
