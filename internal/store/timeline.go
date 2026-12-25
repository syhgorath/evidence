package store

import (
	"fmt"
	"strings"
)

// Zaman çizgisi: izleme modunun ("MR") kaydı. Kayıt başından itibaren göreli zamanlı olaylar; her olay isteğe
// bağlı olarak bulgunun bir görseline (shot, 1'den başlar) işaret eder.

// Olay türleri.
const (
	TLClick = "click" // çerçeve içinde tıklama
	TLUI    = "ui"    // arayüz öğesi durumu: etkin/devre dışı, yazı, yeni/kaybolan öğe
	TLText  = "text"  // görüntüde yeni çıkan / kaybolan yazı (OCR)
	TLFrame = "frame" // görünür değişiklik (kare)
	TLNote  = "note"  // izleyicinin notu: pencere gizlendi, öğe kayboldu, süre doldu…
	TLProc  = "proc"  // izlenen uygulamanın başlattığı süreç: komut satırı, çıkış kodu, süre
	TLNet   = "net"   // izlenen uygulamanın (ya da süreçlerinin) açtığı ağ bağlantısı
	TLLog   = "log"   // izlenen uygulamanın sistem günlüğüne yazdığı hata/uyarı
	TLState = "state" // takip edilen işin durumu (ekran / GitHub): değişiklik, geri dönüş, ayrışma
)

const (
	// MaxTimeline: bir kayıttaki en çok olay; izleyici sonucu bu sınıra göre kısaltır.
	MaxTimeline     = 200
	maxTimelineText = 300
	// MaxTimelineDepth: süreç ağacında en çok girinti (süreç → alt süreç → …).
	MaxTimelineDepth = 3
)

// TimelineEvent: zaman çizgisinin bir satırı.
type TimelineEvent struct {
	T    int    `json:"t"`              // kaydın başından milisaniye
	Kind string `json:"kind"`           // TLClick, TLUI, TLText, TLFrame, TLNote
	Text string `json:"text,omitempty"` // olayın kısa anlatımı
	Shot int    `json:"shot,omitempty"` // ilgili görsel (1'den); 0: yok
	// Depth: olayın bağlı olduğu sürece göre girinti (0: üst düzey; 1: bir sürecin alt süreci ya da bağlantısı…).
	Depth int `json:"depth,omitempty"`
}

var timelineKinds = map[string]string{
	TLClick: "TIK", TLUI: "ARAYÜZ", TLText: "YAZI", TLFrame: "KARE", TLNote: "NOT",
	TLProc: "SÜREÇ", TLNet: "AĞ", TLLog: "GÜNLÜK", TLState: "DURUM",
}

func cleanTimeline(in []TimelineEvent) ([]TimelineEvent, error) {
	if len(in) > MaxTimeline {
		return nil, fmt.Errorf("%w: zaman çizgisi en çok %d olay", ErrBadInput, MaxTimeline)
	}
	var out []TimelineEvent
	for _, e := range in {
		if timelineKinds[e.Kind] == "" || e.T < 0 || e.Shot < 0 || e.Shot > maxShots || e.Depth < 0 || e.Depth > MaxTimelineDepth {
			return nil, fmt.Errorf("%w: zaman çizgisi olayı (%q, t=%d, görsel=%d)", ErrBadInput, e.Kind, e.T, e.Shot)
		}
		e.Text = MaskSecrets(strings.TrimSpace(clean(e.Text, maxTimelineText)))
		out = append(out, e)
	}
	return out, nil
}

// Line: AI'a ve Markdown'a giden biçim: "+2.10  YAZI    + "Kuyruk durdu"   [görsel 3]".
func (e TimelineEvent) Line() string {
	indent := ""
	if e.Depth > 0 {
		indent = strings.Repeat("  ", e.Depth-1) + "└ "
	}
	s := fmt.Sprintf("+%d.%02d  %-6s  %s%s", e.T/1000, e.T%1000/10, timelineKinds[e.Kind], indent, e.Text)
	if e.Shot > 0 {
		s += fmt.Sprintf("   [görsel %d]", e.Shot)
	}
	return strings.TrimRight(s, " ")
}
