package store

// X-ray: ekran görüntüsünün altındaki yapı — hangi uygulama/pencere/sayfa, seçili bölgedeki arayüz öğeleri
// (erişilebilirlik ağacından; web içeriğinde DOM kimliği ve sınıfları) ve görüntüdeki yazılar (OCR).
// Dışarıdan (macOS erişilebilirlik + Vision) ya da ileride uygulamanın içinden (adaptör) gelir; her durumda
// SanitizeXRay'den geçer: boyut sınırları, denetim karakterleri, gizli bilgi maskeleme.

import (
	"fmt"
	"regexp"
	"strings"
)

// XRay: bir yakalamanın x-ray'i. Tüm alanlar isteğe bağlıdır.
type XRay struct {
	Source   string          `json:"source,omitempty"` // "macos" (dışarıdan) | adaptör adı
	App      *XRayApp        `json:"app,omitempty"`
	Window   string          `json:"window,omitempty"`   // pencere başlığı
	URL      string          `json:"url,omitempty"`      // web içeriğiyse sayfa adresi
	Document string          `json:"document,omitempty"` // açık belge (dosya yolu ya da adres)
	Region   *XRayRect       `json:"region,omitempty"`   // seçilen bölge (ekran noktası)
	Elements []XRayElem      `json:"elements,omitempty"` // bölgedeki arayüz öğeleri
	Text     []string        `json:"text,omitempty"`     // OCR satırları
	Extra    []XRayExtra     `json:"extra,omitempty"`    // adaptörün eklediği bölümler (konsol, ağ, durum…)
	Timeline []TimelineEvent `json:"timeline,omitempty"` // izleme modu: kayıt boyunca olaylar (timeline.go)
}

// XRayApp: yakalanan uygulama.
type XRayApp struct {
	Name    string `json:"name,omitempty"`
	Bundle  string `json:"bundle,omitempty"`
	Version string `json:"version,omitempty"`
}

// XRayRect: ekran koordinatı (nokta, sol üst köşe).
type XRayRect struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

// XRayElem: tek arayüz öğesi.
type XRayElem struct {
	Role       string    `json:"role,omitempty"` // AXButton, AXStaticText, AXLink…
	Subrole    string    `json:"subrole,omitempty"`
	Title      string    `json:"title,omitempty"`
	Label      string    `json:"label,omitempty"` // AXDescription
	Value      string    `json:"value,omitempty"`
	Identifier string    `json:"identifier,omitempty"` // AXIdentifier (geliştiricinin verdiği kimlik)
	DOMID      string    `json:"dom_id,omitempty"`     // web içeriği: HTML id
	DOMClasses []string  `json:"dom_classes,omitempty"`
	Path       string    `json:"path,omitempty"` // üst öğeler: "AXWindow › AXGroup › AXButton"
	Frame      *XRayRect `json:"frame,omitempty"`
	Disabled   bool      `json:"disabled,omitempty"` // AXEnabled=false (ör. işlem sürerken kilitlenen düğme)
}

// XRayExtra: adaptörün serbest bölümü (başlık + satırlar).
type XRayExtra struct {
	Title string   `json:"title"`
	Lines []string `json:"lines"`
}

const (
	maxXRayElems  = 60
	maxXRayText   = 200
	maxXRayExtras = 10
	maxXRayLines  = 200
	maxXRayField  = 300
	maxXRayLine   = 500
)

var (
	// tokenLike: ayraçsız uzun harf-rakam dizileri (API anahtarı, oturum kimliği), isteğe bağlı "sk_live_"/"ghp_"
	// gibi öneklerle, ve JWT. Tire/altçizgiyle bölünmüş adlar (sunucu adı, CSS sınıfı, slug) eşleşmez.
	tokenLike = regexp.MustCompile(`\beyJ[A-Za-z0-9_\-]+\.[A-Za-z0-9_\-]+\.[A-Za-z0-9_\-]+|\b(?:[A-Za-z0-9]{2,12}_)*[A-Za-z0-9]{20,}\b`)
	// secretPair: "password=…", "token: …", "Authorization: …" gibi anahtar-değer çiftlerinde değer gizlenir.
	secretPair = regexp.MustCompile(`(?i)\b(pass(word)?|passwd|parola|şifre|secret|token|api[_-]?key|authorization|cookie|session)(\s*[:=]\s*)((?:bearer|basic)\s+)?(\S+)`)
	// secretFlag: komut satırında boşlukla verilen değer ("--token X", "-password X"); izleme modunun süreç satırları.
	secretFlag = regexp.MustCompile(`(?i)(\s--?(?:[a-z]+-)?(?:pass(?:word)?|passwd|secret|token|api-?key|auth)\s+)(\S+)`)
	// urlCreds: adresteki kullanıcı şifresi ("https://ali:şifre@sunucu").
	urlCreds = regexp.MustCompile(`(://[^/\s:@]+:)[^@\s/]+@`)
)

// MaskSecrets: metindeki gizli görünen değerleri "•••" ile değiştirir.
func MaskSecrets(s string) string {
	s = secretPair.ReplaceAllString(s, "$1$3•••")
	s = secretFlag.ReplaceAllString(s, "$1•••")
	s = urlCreds.ReplaceAllString(s, "$1•••@")
	return tokenLike.ReplaceAllStringFunc(s, func(m string) string {
		if strings.HasPrefix(m, "eyJ") && strings.Contains(m, ".") {
			return "•••" // JWT
		}
		body := m[strings.LastIndex(m, "_")+1:]
		if !randomLooking(body) {
			return m
		}
		return "•••"
	})
}

// randomLooking: en az 3 harf ve 3 rakam içeren 20+ karakterlik dizi (sözcükler ve sayılar maskelenmez).
func randomLooking(s string) bool {
	if len(s) < 20 {
		return false
	}
	letters, digits := 0, 0
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z'):
			letters++
		}
	}
	return letters >= 3 && digits >= 3
}

func xrayField(s string) string {
	return MaskSecrets(strings.Join(strings.Fields(clean(s, maxXRayField)), " "))
}

// SanitizeXRay: sınırları uygular, denetim karakterlerini atar, gizli bilgiyi maskeler. Boşsa nil döner.
func SanitizeXRay(x *XRay) (*XRay, error) {
	if x == nil {
		return nil, nil
	}
	out := &XRay{
		Source: xrayField(x.Source), Window: xrayField(x.Window), URL: xrayField(x.URL),
		Document: xrayField(x.Document), Region: cleanRect(x.Region),
	}
	if x.App != nil {
		out.App = &XRayApp{Name: xrayField(x.App.Name), Bundle: xrayField(x.App.Bundle), Version: xrayField(x.App.Version)}
	}
	if len(x.Elements) > maxXRayElems || len(x.Text) > maxXRayText || len(x.Extra) > maxXRayExtras {
		return nil, fmt.Errorf("%w: x-ray çok büyük (öğe ≤ %d, satır ≤ %d, bölüm ≤ %d)", ErrBadInput, maxXRayElems, maxXRayText, maxXRayExtras)
	}
	for _, e := range x.Elements {
		out.Elements = append(out.Elements, cleanElem(e))
	}
	out.Text = cleanLines(x.Text)
	for _, ex := range x.Extra {
		if len(ex.Lines) > maxXRayLines {
			return nil, fmt.Errorf("%w: x-ray bölümü en çok %d satır", ErrBadInput, maxXRayLines)
		}
		out.Extra = append(out.Extra, XRayExtra{Title: xrayField(ex.Title), Lines: cleanLines(ex.Lines)})
	}
	tl, err := cleanTimeline(x.Timeline)
	if err != nil {
		return nil, err
	}
	out.Timeline = tl
	if out.empty() {
		return nil, nil
	}
	return out, nil
}

func cleanElem(e XRayElem) XRayElem {
	c := XRayElem{
		Role: xrayField(e.Role), Subrole: xrayField(e.Subrole), Title: xrayField(e.Title), Label: xrayField(e.Label),
		Identifier: xrayField(e.Identifier), DOMID: xrayField(e.DOMID), Path: xrayField(e.Path), Frame: cleanRect(e.Frame),
		Disabled: e.Disabled,
	}
	if e.Subrole != "AXSecureTextField" && e.Role != "AXSecureTextField" {
		c.Value = xrayField(e.Value) // parola alanının değeri hiç saklanmaz
	}
	for i, cl := range e.DOMClasses {
		if i >= 12 {
			break
		}
		if cl = xrayField(cl); cl != "" {
			c.DOMClasses = append(c.DOMClasses, cl)
		}
	}
	return c
}

func cleanLines(in []string) []string {
	var out []string
	for _, l := range in {
		if l = MaskSecrets(strings.TrimSpace(clean(l, maxXRayLine))); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func cleanRect(r *XRayRect) *XRayRect {
	if r == nil || r.W <= 0 || r.H <= 0 {
		return nil
	}
	c := *r
	return &c
}

func (x *XRay) empty() bool {
	return x.App == nil && x.Window == "" && x.URL == "" && x.Document == "" && x.Region == nil &&
		len(x.Elements) == 0 && len(x.Text) == 0 && len(x.Extra) == 0 && len(x.Timeline) == 0
}
