package store

import (
	"errors"
	"strings"
	"testing"
)

func TestMaskSecrets(t *testing.T) {
	cases := map[string]string{
		"Authorization: Bearer abc":                          "Authorization: •••",
		"password=hunter2 kullanıcı=ali":                     "password=••• kullanıcı=ali",
		"parola: gizli123":                                   "parola: •••",
		"anahtar demo_key_9Xk2Lm7Qp4Rt8Vw3Yz6Ab1Cd":          "anahtar •••",
		"jwt eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.abc-def_1": "jwt •••",
		"Sunucu kartında uzun ad taşıyor":                    "Sunucu kartında uzun ad taşıyor",
		"/private/tmp/claude-501/s/948365940911/scratchpad":  "/private/tmp/claude-501/s/948365940911/scratchpad",
		"internationalizationandlocalizationwords":           "internationalizationandlocalizationwords",
		"#3 Token log dosyasında görünüyor":                  "#3 Token log dosyasında görünüyor",
		// izleme modunun süreç satırları: adres içindeki şifre ve boşlukla verilen bayrak değerleri
		"git clone https://ali:demo_pw@example.test/r.git": "git clone https://ali:•••@example.test/r.git",
		"cli --token demo123 --repo evidence":              "cli --token ••• --repo evidence",
		"login -password gizli -u ali":                     "login -password ••• -u ali",
		"git push https://example.test/r.git":              "git push https://example.test/r.git",
	}
	for in, want := range cases {
		if got := MaskSecrets(in); got != want {
			t.Errorf("%q → %q, beklenen %q", in, got, want)
		}
	}
}

func TestSanitizeXRay(t *testing.T) {
	x := &XRay{
		Source: "macos", App: &XRayApp{Name: "Safari", Bundle: "com.apple.Safari", Version: "19.0"},
		Window: "KeyLab\x00", URL: "http://127.0.0.1:8080/?t=a1b2c3d4e5f6a7b8c9d0e1f2a3b4c5d6e7f8",
		Region: &XRayRect{X: 10, Y: 20, W: 300, H: 100},
		Elements: []XRayElem{
			{Role: "AXTextField", Subrole: "AXSecureTextField", Value: "çokgizliparola", Title: "Parola"},
			{Role: "AXButton", Title: "  Kaydet  ", DOMID: "save", DOMClasses: []string{"btn", "", "primary"}, Frame: &XRayRect{X: 1, Y: 2, W: 0, H: 5}},
		},
		Text: []string{"  Sunucular  ", "", "token: abc123"},
	}
	got, err := SanitizeXRay(x)
	if err != nil {
		t.Fatal(err)
	}
	if got.Window != "KeyLab" || !strings.Contains(got.URL, "t=•••") {
		t.Fatalf("pencere/adres: %q %q", got.Window, got.URL)
	}
	if got.Elements[0].Value != "" {
		t.Fatal("parola alanının değeri saklanmamalı")
	}
	if e := got.Elements[1]; e.Title != "Kaydet" || strings.Join(e.DOMClasses, ".") != "btn.primary" || e.Frame != nil {
		t.Fatalf("öğe: %+v", e)
	}
	if strings.Join(got.Text, "|") != "Sunucular|token: •••" {
		t.Fatalf("metin: %v", got.Text)
	}
	sum := got.Summary()
	for _, want := range []string{"Uygulama: Safari 19.0 (com.apple.Safari)", "Bölge: 10,20 300×100", `AXButton "Kaydet" #save .btn.primary`, "Görüntüdeki yazılar (OCR):\n  Sunucular"} {
		if !strings.Contains(sum, want) {
			t.Errorf("özette yok: %q\n%s", want, sum)
		}
	}
	if x, _ := SanitizeXRay(&XRay{Text: []string{" "}}); x != nil {
		t.Fatal("boş x-ray nil olmalı")
	}
	big := &XRay{Elements: make([]XRayElem, maxXRayElems+1)}
	if _, err := SanitizeXRay(big); !errors.Is(err, ErrBadInput) {
		t.Fatalf("sınır: %v", err)
	}
	s := newStore(t)
	f, err := s.Create("p", New{Title: "x", XRay: x})
	if err != nil || f.XRay == nil || f.XRay.Elements[0].Value != "" {
		t.Fatalf("oluştururken temizlenmeli: %v %+v", err, f.XRay)
	}
}

// Yanlış pozitif olmasın: tireli adlar (sunucu, CSS sınıfı), UUID, yalnız rakamlı uzun sayılar maskelenmez.
func TestMaskSecretsNoFalsePositives(t *testing.T) {
	keep := []string{
		"ubuntu-uzun-isimli-test-sunucusu-01",
		"server-card name btn-primary-2024",
		"f2bc0e06-088f-4901-a0a2-65bbebe9b2d4",
		"telefon 05321234567890123456",
	}
	for _, s := range keep {
		if got := MaskSecrets(s); got != s {
			t.Errorf("maskelenmemeli: %q → %q", s, got)
		}
	}
	// önekli anahtar biçimi (sahte; gerçek sağlayıcı biçimi kullanılmaz, gizli bilgi taraması yanlış alarm verir)
	if got := MaskSecrets("demo_tok_1234567890abcdefABCDEF1234567890ab"); got != "•••" {
		t.Errorf("önekli anahtar maskelenmeli: %q", got)
	}
}

func TestTimeline(t *testing.T) {
	x := &XRay{Timeline: []TimelineEvent{
		{T: 0, Kind: TLClick, Text: `"Merge" düğmesi`, Shot: 1},
		{T: 2104, Kind: TLText, Text: "+ token=demo_tok_abcdefghijklmnopqrstu"},
		{T: 2150, Kind: TLUI, Text: `"Merge" etkin`},
		{T: 2200, Kind: TLProc, Text: "git push https://ali:demo_pw@example.test/r.git → çıkış 1 (1.2 sn)"},
		{T: 2300, Kind: TLNet, Text: "bağlantı: 140.82.121.4:443", Depth: 1},
		{T: 2400, Kind: TLLog, Text: "push reddedildi"},
	}}
	c, err := SanitizeXRay(x)
	if err != nil || c == nil || len(c.Timeline) != 6 {
		t.Fatalf("%+v %v", c, err)
	}
	if strings.Contains(c.Timeline[1].Text, "demo_tok") {
		t.Fatalf("maskelenmedi: %s", c.Timeline[1].Text)
	}
	s := c.Summary()
	for _, want := range []string{"Zaman çizgisi", `+0.00  TIK     "Merge" düğmesi   [görsel 1]`, "+2.10  YAZI", "+2.15  ARAYÜZ",
		"+2.20  SÜREÇ   git push https://ali:•••@example.test/r.git", "+2.30  AĞ      └ bağlantı", "+2.40  GÜNLÜK  push"} {
		if !strings.Contains(s, want) {
			t.Errorf("özette yok: %q\n%s", want, s)
		}
	}
	for _, bad := range [][]TimelineEvent{
		{{Kind: "uydurma"}}, {{Kind: TLUI, T: -1}}, {{Kind: TLUI, Shot: 11}},
		{{Kind: TLProc, Depth: MaxTimelineDepth + 1}}, {{Kind: TLNet, Depth: -1}},
		make([]TimelineEvent, MaxTimeline+1),
	} {
		if _, err := SanitizeXRay(&XRay{Timeline: bad}); err == nil {
			t.Errorf("kabul edildi: %+v", bad[0])
		}
	}
	if d := (XRayElem{Role: "AXButton", Title: "Merge", Disabled: true}).Describe(); !strings.Contains(d, "[devre dışı]") {
		t.Errorf("devre dışı görünmüyor: %s", d)
	}
}
