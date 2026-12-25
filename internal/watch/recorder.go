package watch

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"evidence/internal/store"
)

// Bellek sınırları: kayıt en çok maxFrames kare tutar (sonrakiler yalnız son kare olarak güncellenir).
const (
	maxFrames     = 60
	maxTextEvents = 6 // tek karede en çok bu kadar yeni/kaybolan yazı
)

// Sample: izleyicinin bir örneği.
type Sample struct {
	At     time.Duration    // kaydın başından
	PNG    []byte           // görüntü (kare olursa saklanır)
	Sig    Sig              // görüntü imzası (Signature)
	Elems  []store.XRayElem // erişilebilirlik öğeleri; nil: okunamadı (izin yok)
	Hidden bool             // izlenen pencere görünmüyor (küçültüldü, kapandı)
}

type frame struct {
	at  time.Duration
	png []byte
}

// event: zaman çizgisi olayı; frame, karelerin sırası (-1: kare yok); depth, süreç ağacındaki girinti;
// pid, olayı üreten süreç (süreç, bağlantı ve günlük olaylarında; yoksa 0).
type event struct {
	at    time.Duration
	kind  string
	text  string
	frame int
	depth int
	pid   int
}

func ev(at time.Duration, kind, text string, frame int) event {
	return event{at: at, kind: kind, text: text, frame: frame}
}

// Recorder: bir izleme kaydı. Eşzamanlı kullanım için değil (izleyicinin tek döngüsü kullanır).
type Recorder struct {
	frames    []frame
	events    []event
	last      Sig
	hasLast   bool
	lastPNG   []byte
	lastAt    time.Duration
	elems     map[string]elemState
	roles     map[string]string
	texts     map[string]bool
	textInit  bool
	hidden    bool
	overflown bool
	activity  *activity // süreç, bağlantı ve günlük (procs.go); nil: hiç gelmedi
}

// New: boş kayıt.
func New() *Recorder { return &Recorder{roles: map[string]string{}} }

// Click: çerçeve içinde tıklama (desc: tıklanan öğe, ör. `Button "Merge"`).
func (r *Recorder) Click(at time.Duration, desc string) {
	if desc == "" {
		desc = "tıklama"
	}
	r.events = append(r.events, ev(at, store.TLClick, desc, r.lastFrame()))
}

// Note: izleyicinin kendi notu (ör. süre doldu).
func (r *Recorder) Note(at time.Duration, text string) {
	r.events = append(r.events, ev(at, store.TLNote, text, -1))
}

// State: takip edilen işin durum satırı (StateTracker'dan).
func (r *Recorder) State(at time.Duration, text string) {
	r.events = append(r.events, ev(at, store.TLState, text, -1))
}

// ShotStates: karesi olmayan DURUM satırlarını idx karesine (idx < 0: son kareye) bağlar: takipte her durum
// değişikliğinin görüntüsü olur.
func (r *Recorder) ShotStates(idx int) {
	if idx < 0 {
		idx = r.lastFrame()
	}
	if idx < 0 {
		return
	}
	for i := range r.events {
		if r.events[i].kind == store.TLState && r.events[i].frame < 0 {
			r.events[i].frame = idx
		}
	}
}

func (r *Recorder) lastFrame() int { return len(r.frames) - 1 }

// Add: örneği işler. Yeni kare oluştuysa onun sırasını döner (OCR için), yoksa -1.
func (r *Recorder) Add(s Sample) int {
	if s.Hidden != r.hidden {
		r.hidden = s.Hidden
		msg := "izlenen yer yeniden görünür"
		if s.Hidden {
			msg = "izlenen yer görünmüyor (pencere küçültüldü, kapandı ya da başka masaüstüne geçildi)"
		}
		r.events = append(r.events, ev(s.At, store.TLNote, msg, -1))
	}
	if s.Hidden {
		return -1
	}
	idx := -1
	if len(s.PNG) > 0 {
		r.lastPNG, r.lastAt = s.PNG, s.At
		if !r.hasLast || Changed(r.last, s.Sig) {
			idx = r.addFrame(s)
		}
	}
	if s.Elems != nil {
		r.addElems(s)
		if idx >= 0 || len(r.frames) > 0 {
			r.attach(s.At, idx)
		}
	}
	return idx
}

func (r *Recorder) addFrame(s Sample) int {
	first := !r.hasLast
	r.last, r.hasLast = s.Sig, true
	if len(r.frames) >= maxFrames {
		if !r.overflown {
			r.overflown = true
			r.Note(s.At, fmt.Sprintf("en çok %d kare tutulur; sonraki değişiklikler yalnız zaman çizgisinde", maxFrames))
		}
		return -1
	}
	r.frames = append(r.frames, frame{s.At, s.PNG})
	idx := len(r.frames) - 1
	if first {
		for i := range r.events { // kaydı başlatan tıklama ilk kareden önce gelir
			if r.events[i].kind == store.TLClick && r.events[i].frame < 0 {
				r.events[i].frame = idx
			}
		}
	} else {
		r.events = append(r.events, ev(s.At, store.TLFrame, "görünür değişiklik", idx))
	}
	return idx
}

// addElems: öğe değişikliklerini olay olarak yazar (ilk örnek yalnız başlangıç durumudur).
func (r *Recorder) addElems(s Sample) {
	if r.elems == nil {
		_, r.elems = diffElems(map[string]elemState{}, r.roles, s.Elems)
		return
	}
	var msgs []string
	msgs, r.elems = diffElems(r.elems, r.roles, s.Elems)
	for _, m := range msgs {
		r.events = append(r.events, ev(s.At, store.TLUI, m, -1))
	}
}

// attach: aynı anda olan ve karesi olmayan olayları o ana ait kareye (yoksa son kareye) bağlar.
func (r *Recorder) attach(at time.Duration, idx int) {
	if idx < 0 {
		idx = r.lastFrame()
	}
	for i := range r.events {
		if r.events[i].at == at && r.events[i].frame < 0 && r.events[i].kind == store.TLUI {
			r.events[i].frame = idx
		}
	}
}

// Text: karenin OCR satırları; öncekine göre yeni çıkan ve kaybolan yazılar olay olur (ilk kare yalnız başlangıç).
func (r *Recorder) Text(idx int, lines []string) {
	if idx < 0 || idx >= len(r.frames) {
		return
	}
	cur := map[string]bool{}
	var added []string
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" || cur[l] {
			continue
		}
		cur[l] = true
		if r.textInit && !r.texts[l] {
			added = append(added, l)
		}
	}
	var removed []string
	for l := range r.texts {
		if !cur[l] {
			removed = append(removed, l)
		}
	}
	sort.Strings(removed)
	at := r.frames[idx].at
	if r.textInit {
		r.textEvents(at, idx, "+ ", added)
		r.textEvents(at, idx, "− ", removed)
	}
	r.texts, r.textInit = cur, true
}

func (r *Recorder) textEvents(at time.Duration, idx int, sign string, lines []string) {
	for i, l := range lines {
		if i == maxTextEvents {
			r.events = append(r.events, ev(at, store.TLText, fmt.Sprintf("%s… ve %d satır daha", sign, len(lines)-i), idx))
			return
		}
		r.events = append(r.events, ev(at, store.TLText, sign+fmt.Sprintf("%q", l), idx))
	}
}

// Empty: kayıtta hiç kare yok.
func (r *Recorder) Empty() bool { return len(r.frames) == 0 }
