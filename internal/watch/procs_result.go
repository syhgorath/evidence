package watch

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"evidence/internal/store"
)

// activityEvents: süreç, bağlantı ve günlük kayıtlarını zaman çizgisi olaylarına çevirir. Kayıtta tıklama varsa,
// hiçbir tıklamaya bağlanamayan süreç ve bağlantılar tek tek yazılmaz, tek satırda özetlenir. Günlük satırları
// her zaman yazılır (hata mesajı arka planda da önemlidir). Kaydı değiştirmez.
func (r *Recorder) activityEvents() []event {
	a := r.activity
	if a == nil {
		return nil
	}
	fold := a.foldBG || r.hasClicks()
	depth := map[int]int{} // zaman çizgisine yazılan süreçler ve girintileri
	var out []event
	bg := &bgSummary{count: map[string]int{}, failed: map[string]int{}}
	dropped := 0
	for _, pid := range a.order {
		p := a.procs[pid]
		switch {
		case fold && p.click < 0:
			bg.addProc(p)
		case len(depth) >= maxProcs:
			dropped++
		default:
			d := 0
			if pd, ok := depth[p.ppid]; ok {
				d = min(pd+1, store.MaxTimelineDepth)
			}
			depth[pid] = d
			out = append(out, event{at: p.start, kind: store.TLProc, text: p.text(), frame: -1, depth: d, pid: pid})
		}
	}
	for _, e := range a.conns {
		out = append(out, under(e, depth))
	}
	bgDropped := 0 // özetlenmeyen ve sınırı aşan arka plan bağlantıları (kaydı değiştirmeden sayılır)
	if fold && a.bgConnN > 0 {
		bg.addConns(a.bgConnN, a.bgFirst)
	} else if !fold {
		for _, e := range a.bgConns {
			out = append(out, under(e, depth))
		}
		bgDropped = a.bgConnN - len(a.bgConns)
	}
	for _, e := range a.logs {
		out = append(out, under(e, depth))
	}
	out = append(out, bg.events()...)
	return append(out, a.dropNotes(dropped, bgDropped)...)
}

// attached: bağlantı bir tıklamaya bağlı mı (sürecinden ya da, uygulamanın kendisininse, zamanından).
func (r *Recorder) attached(e event) bool {
	if p := r.activity.procs[e.pid]; p != nil && !p.existing {
		return p.click >= 0
	}
	return r.clickAt(e.at) >= 0
}

// under: olay, zaman çizgisine yazılan bir sürecinse onun altına girintilenir.
func under(e event, depth map[int]int) event {
	if d, ok := depth[e.pid]; ok {
		e.depth = min(d+1, store.MaxTimelineDepth)
	}
	return e
}

func (a *activity) dropNotes(procs, bgConns int) []event {
	var out []event
	for _, d := range []struct {
		n    int
		what string
	}{{procs, "süreç"}, {a.drop[store.TLNet] + bgConns, "bağlantı"}, {a.drop[store.TLLog], "günlük satırı"}} {
		if d.n > 0 {
			out = append(out, ev(a.last(), store.TLNote, fmt.Sprintf("… ve %d %s daha (sınır aşıldı)", d.n, d.what), -1))
		}
	}
	return out
}

// last: kaydedilen son işin zamanı (sınır notları sona yazılır).
func (a *activity) last() time.Duration {
	var t time.Duration
	for _, p := range a.procs {
		t = max(t, p.start, p.end)
	}
	for _, e := range append(append([]event(nil), a.conns...), a.logs...) {
		t = max(t, e.at)
	}
	return t
}

// bgSummary: tıklamaya bağlanamayan işlerin özeti: "arka plan: git status ×12, git fetch ×2 (1 hatalı); 3 bağlantı".
type bgSummary struct {
	count  map[string]int
	failed map[string]int
	order  []string
	conns  int
	first  time.Duration
	any    bool
}

func (b *bgSummary) seen(at time.Duration) {
	if !b.any || at < b.first {
		b.first = at
	}
	b.any = true
}

func (b *bgSummary) addProc(p *proc) {
	b.seen(p.start)
	k := cmdKind(p.cmd)
	if b.count[k] == 0 {
		b.order = append(b.order, k)
	}
	b.count[k]++
	if p.exited && p.code != 0 {
		b.failed[k]++
	}
}

func (b *bgSummary) addConns(n int, first time.Duration) {
	b.seen(first)
	b.conns += n
}

func (b *bgSummary) events() []event {
	if !b.any {
		return nil
	}
	order := append([]string(nil), b.order...)
	sort.SliceStable(order, func(i, j int) bool { return b.count[order[i]] > b.count[order[j]] })
	var parts []string
	for i, k := range order {
		if i == bgKinds {
			parts = append(parts, fmt.Sprintf("… %d tür daha", len(order)-i))
			break
		}
		s := fmt.Sprintf("%s ×%d", k, b.count[k])
		if f := b.failed[k]; f > 0 {
			s += fmt.Sprintf(" (%d hatalı)", f)
		}
		parts = append(parts, s)
	}
	if b.conns > 0 {
		parts = append(parts, fmt.Sprintf("%d bağlantı", b.conns))
	}
	text := "arka plan (tıklamaya bağlı değil): " + strings.Join(parts, ", ")
	return []event{ev(b.first, store.TLProc, text, -1)}
}

// cmdKind: komutun türü: program ve ilk alt komut ("git -C /x status --short" → "git status").
func cmdKind(cmd string) string {
	f := strings.Fields(cmd)
	if len(f) == 0 {
		return "?"
	}
	for i := 1; i < len(f); i++ {
		a := f[i]
		if strings.HasPrefix(a, "-") {
			if len(a) == 2 && i+1 < len(f) && !strings.HasPrefix(f[i+1], "-") { // "-C /yol" gibi değerli kısa bayrak
				i++
			}
			continue
		}
		if !strings.ContainsAny(a, "/=") {
			return f[0] + " " + a
		}
	}
	return f[0]
}
