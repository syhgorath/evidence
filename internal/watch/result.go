package watch

import (
	"bytes"
	"fmt"
	"sort"

	"evidence/internal/store"
)

// Result: bulguya girecek kareler (en çok max, zaman sırasıyla) ve görsel numaralarıyla zaman çizgisi.
// Seçim: ilk kare, son kare, olayların olduğu kareler; yer kalırsa diğer değişiklik kareleri eşit aralıkla.
// Seçilmeyen kareye işaret eden olay görselsiz kalır; başka olayla aynı karedeki "görünür değişiklik" satırı atılır.
// Kaydı değiştirmez: izleme sürerken "Detay" ile tekrar tekrar alınabilir, kayıt kaldığı yerden sürer.
func (r *Recorder) Result(max int) ([][]byte, []store.TimelineEvent) {
	c := *r // son kare ve süreç olayları kopyaya eklenir; asıl kayıt değişmez
	c.frames = append([]frame(nil), r.frames...)
	c.events = append(append([]event(nil), r.events...), r.activityEvents()...)
	c.closeLastFrame()
	if len(c.frames) == 0 || max <= 0 {
		return nil, c.timeline(map[int]int{})
	}
	chosen := c.chooseFrames(max)
	shot := map[int]int{}
	var shots [][]byte
	for i, f := range chosen {
		shot[f] = i + 1
		shots = append(shots, c.frames[f].png)
	}
	return shots, c.timeline(shot)
}

// closeLastFrame: son örnek son kareden farklıysa (değişiklik sonrası ekran) son kare olarak eklenir.
func (r *Recorder) closeLastFrame() {
	if len(r.lastPNG) == 0 || len(r.frames) == 0 || len(r.frames) >= maxFrames+1 {
		return
	}
	lastFrame := r.frames[len(r.frames)-1]
	if lastFrame.at != r.lastAt && !bytes.Equal(lastFrame.png, r.lastPNG) {
		r.frames = append(r.frames, frame{r.lastAt, r.lastPNG})
	}
	r.lastPNG = nil
}

func (r *Recorder) chooseFrames(max int) []int {
	n := len(r.frames)
	pick := map[int]bool{0: true, n - 1: true}
	var withEvents []int
	seen := map[int]bool{}
	for _, e := range r.events {
		if e.frame >= 0 && e.kind != store.TLFrame && !seen[e.frame] {
			seen[e.frame] = true
			withEvents = append(withEvents, e.frame)
		}
	}
	sort.Ints(withEvents)
	addEvenly(pick, withEvents, max)
	all := make([]int, n)
	for i := range all {
		all[i] = i
	}
	addEvenly(pick, all, max)
	var out []int
	for i := range pick {
		out = append(out, i)
	}
	sort.Ints(out)
	return out
}

// addEvenly: adaylardan, toplam max'ı geçmeyecek kadarını eşit aralıkla seçer.
func addEvenly(pick map[int]bool, cands []int, max int) {
	var rest []int
	for _, c := range cands {
		if !pick[c] {
			rest = append(rest, c)
		}
	}
	room := max - len(pick)
	if room <= 0 || len(rest) == 0 {
		return
	}
	if len(rest) <= room {
		for _, c := range rest {
			pick[c] = true
		}
		return
	}
	for i := 0; i < room; i++ {
		pick[rest[i*len(rest)/room]] = true
	}
}

func (r *Recorder) timeline(shot map[int]int) []store.TimelineEvent {
	busy := map[int]bool{} // başka olayı olan kareler
	for _, e := range r.events {
		if e.kind != store.TLFrame && e.frame >= 0 {
			busy[e.frame] = true
		}
	}
	evs := append([]event(nil), r.events...)
	sort.SliceStable(evs, func(i, j int) bool { return evs[i].at < evs[j].at })
	var out []store.TimelineEvent
	for _, e := range evs {
		s := 0
		if e.frame >= 0 {
			s = shot[e.frame]
		}
		if e.kind == store.TLFrame && (busy[e.frame] || s == 0) {
			continue
		}
		out = append(out, store.TimelineEvent{T: int(e.at.Milliseconds()), Kind: e.kind, Text: e.text, Shot: s, Depth: e.depth})
	}
	return capTimeline(out)
}

// capTimeline: bulgunun kabul ettiği olay sayısını aşan sonu tek bir notla kısaltır.
func capTimeline(out []store.TimelineEvent) []store.TimelineEvent {
	if len(out) <= store.MaxTimeline {
		return out
	}
	keep := out[:store.MaxTimeline-1]
	note := store.TimelineEvent{T: keep[len(keep)-1].T, Kind: store.TLNote,
		Text: fmt.Sprintf("… zaman çizgisi kısaltıldı: %d olay daha yazılmadı", len(out)-len(keep))}
	return append(keep, note)
}
