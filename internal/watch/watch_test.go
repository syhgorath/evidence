package watch

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
	"time"

	"evidence/internal/store"
)

// screen: 200×150 gri ekran; boxes içindeki dikdörtgenler koyu çizilir.
func screen(t *testing.T, boxes ...image.Rectangle) ([]byte, Sig) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 200, 150))
	for y := 0; y < 150; y++ {
		for x := 0; x < 200; x++ {
			img.Set(x, y, color.Gray{200})
			for _, b := range boxes {
				if image.Pt(x, y).In(b) {
					img.Set(x, y, color.Gray{30})
				}
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes(), Signature(img)
}

func TestSignatureIgnoresCursorBlink(t *testing.T) {
	_, a := screen(t)
	_, cursor := screen(t, image.Rect(100, 70, 102, 80)) // imleç: tek hücre
	_, toast := screen(t, image.Rect(20, 100, 180, 140)) // bildirim kartı
	if Changed(a, cursor) {
		t.Errorf("imleç değişiklik sayıldı (%d hücre)", ChangedCells(a, cursor))
	}
	if !Changed(a, toast) {
		t.Errorf("kart değişiklik sayılmadı (%d hücre)", ChangedCells(a, toast))
	}
}

func btn(title string, disabled bool) store.XRayElem {
	return store.XRayElem{Role: "AXButton", Title: title, DOMID: "merge-380", Disabled: disabled}
}

func ms(n int) time.Duration { return time.Duration(n) * time.Millisecond }

// Kuyruk örneği: tıklama → düğme kilitlenir, yazısı değişir → hata kartı çıkar → düğme açılır.
func TestRecorderMergeStory(t *testing.T) {
	r := New()
	p0, s0 := screen(t)
	p1, s1 := screen(t, image.Rect(10, 10, 60, 30))
	p2, s2 := screen(t, image.Rect(10, 10, 60, 30), image.Rect(20, 100, 180, 140))
	card := store.XRayElem{Role: "AXGroup", Label: "KRİTİK · İŞLEM HATASI", Frame: &store.XRayRect{X: 20, Y: 100, W: 160, H: 40}}

	r.Click(0, `Button "Merge"`)
	if i := r.Add(Sample{At: 0, PNG: p0, Sig: s0, Elems: []store.XRayElem{btn("Merge", false)}}); i != 0 {
		t.Fatalf("ilk kare: %d", i)
	}
	r.Text(0, []string{"PR #380", "Merge"})
	i := r.Add(Sample{At: ms(20), PNG: p1, Sig: s1, Elems: []store.XRayElem{btn("Kuyrukta…", true)}})
	r.Text(i, []string{"PR #380", "Kuyrukta…"})
	r.Add(Sample{At: ms(300), PNG: p1, Sig: s1, Elems: []store.XRayElem{btn("Kuyrukta…", true)}}) // değişiklik yok
	i = r.Add(Sample{At: ms(2100), PNG: p2, Sig: s2, Elems: []store.XRayElem{btn("Merge", false), card}})
	r.Text(i, []string{"PR #380", "Merge", "Kuyruk koşusu durdu (blocked)"})

	shots, tl := r.Result(10)
	if len(shots) != 3 {
		t.Fatalf("kare sayısı: %d", len(shots))
	}
	var lines []string
	for _, e := range tl {
		lines = append(lines, e.Line())
	}
	got := strings.Join(lines, "\n")
	for _, want := range []string{
		`+0.00  TIK     Button "Merge"   [görsel 1]`,
		`+0.02  ARAYÜZ  Button "Merge" devre dışı oldu   [görsel 2]`,
		`+0.02  ARAYÜZ  Button "Merge" yazısı: "Merge" → "Kuyrukta…"   [görsel 2]`,
		`+0.02  YAZI    + "Kuyrukta…"   [görsel 2]`,
		`+2.10  ARAYÜZ  Button "Kuyrukta…" etkin oldu   [görsel 3]`,
		`+2.10  ARAYÜZ  yeni öğe: Group "KRİTİK · İŞLEM HATASI"   [görsel 3]`,
		`+2.10  YAZI    + "Kuyruk koşusu durdu (blocked)"   [görsel 3]`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("yok: %s\n---\n%s", want, got)
		}
	}
	if strings.Contains(got, "görünür değişiklik") {
		t.Errorf("başka olayı olan kare için 'görünür değişiklik' yazılmamalı:\n%s", got)
	}
	if _, err := store.SanitizeXRay(&store.XRay{Timeline: tl}); err != nil {
		t.Fatalf("store kabul etmedi: %v", err)
	}
}

func TestRecorderChoosesFramesWithinLimit(t *testing.T) {
	r := New()
	for k := 0; k < 30; k++ { // her örnek farklı: 30 kare
		p, s := screen(t, image.Rect(0, 0, 10+k*6, 10+k*4))
		i := r.Add(Sample{At: ms(k * 300), PNG: p, Sig: s})
		if k == 17 {
			r.Text(i, []string{"önce"})
		}
		if k == 18 {
			r.Text(i, []string{"Hata: bağlantı koptu"})
		}
	}
	shots, tl := r.Result(5)
	if len(shots) != 5 {
		t.Fatalf("en çok 5 kare: %d", len(shots))
	}
	first, _ := screen(t, image.Rect(0, 0, 10, 10))
	if !bytes.Equal(shots[0], first) {
		t.Error("ilk kare seçilmeli")
	}
	var hasErr bool
	for _, e := range tl {
		if strings.Contains(e.Text, "Hata: bağlantı koptu") {
			hasErr = e.Shot > 0
		}
		if e.Shot > 5 {
			t.Errorf("geçersiz görsel numarası: %+v", e)
		}
	}
	if !hasErr {
		t.Errorf("olaylı kare seçilmeli:\n%+v", tl)
	}
}

func TestRecorderHiddenWindowAndLastFrame(t *testing.T) {
	r := New()
	p0, s0 := screen(t)
	p1, s1 := screen(t, image.Rect(50, 50, 150, 100))
	r.Add(Sample{At: 0, PNG: p0, Sig: s0})
	r.Add(Sample{At: ms(500), Hidden: true})
	r.Add(Sample{At: ms(900), PNG: p1, Sig: s1})
	r.Add(Sample{At: ms(1200), PNG: p1, Sig: s1})
	shots, tl := r.Result(10)
	if len(shots) != 2 {
		t.Fatalf("kare: %d", len(shots))
	}
	var notes []string
	for _, e := range tl {
		if e.Kind == store.TLNote {
			notes = append(notes, e.Text)
		}
	}
	if len(notes) != 2 || !strings.Contains(notes[0], "görünmüyor") || !strings.Contains(notes[1], "yeniden görünür") {
		t.Fatalf("notlar: %v", notes)
	}
}

func TestDiffElemsCapsNoise(t *testing.T) {
	var many []store.XRayElem
	for i := 0; i < 20; i++ {
		many = append(many, store.XRayElem{Role: "AXStaticText", Value: fmt.Sprintf("satır %d", i), Frame: &store.XRayRect{Y: i * 40, W: 100, H: 20}})
	}
	msgs, _ := diffElems(map[string]elemState{}, map[string]string{}, many)
	if len(msgs) != maxElemEvents+1 || !strings.Contains(msgs[maxElemEvents], "12 öğe değişikliği daha") {
		t.Fatalf("%d olay: %v", len(msgs), msgs)
	}
}

func TestCropRetina(t *testing.T) {
	// 100×80 noktalık pencere, 2× görüntü (200×160); içinde (20,10)-(50,30) noktası koyu
	img := image.NewRGBA(image.Rect(0, 0, 200, 160))
	for y := 0; y < 160; y++ {
		for x := 0; x < 200; x++ {
			c := color.Gray{220}
			if x >= 40 && x < 100 && y >= 20 && y < 60 {
				c = color.Gray{10}
			}
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	png.Encode(&buf, img)
	win := store.XRayRect{X: 300, Y: 200, W: 100, H: 80}
	out, sig, err := Crop(buf.Bytes(), win, store.XRayRect{X: 320, Y: 210, W: 30, H: 20})
	if err != nil {
		t.Fatal(err)
	}
	got, _ := png.Decode(bytes.NewReader(out))
	if got.Bounds().Dx() != 60 || got.Bounds().Dy() != 40 {
		t.Fatalf("boyut: %v", got.Bounds())
	}
	if r, _, _, _ := got.At(got.Bounds().Min.X+30, got.Bounds().Min.Y+20).RGBA(); r>>8 > 50 {
		t.Errorf("kesit koyu alan olmalı: %d", r>>8)
	}
	if sig[0] > 50 {
		t.Errorf("imza kesitten: %d", sig[0])
	}
	if _, _, err := Crop(buf.Bytes(), win, store.XRayRect{X: 0, Y: 0, W: 10, H: 10}); err == nil {
		t.Error("pencere dışı hedef reddedilmeli")
	}
}

// Detay: sonuç kayıt sürerken alınabilir; kaydı değiştirmez. Eski hata: son örnek son kareden yalnız biraz
// farklıysa (imleç), Result onu kalıcı kare yapıyordu; her Detay kayda gereksiz bir kare ekliyordu.
func TestResultDoesNotDisturbRecording(t *testing.T) {
	r := New()
	p0, s0 := screen(t)
	p1, s1 := screen(t, image.Rect(50, 50, 150, 100))
	pc, sc := screen(t, image.Rect(50, 50, 150, 100), image.Rect(170, 120, 172, 126)) // + imleç: kare sayılmaz
	p2, s2 := screen(t, image.Rect(10, 10, 190, 40))
	r.Add(Sample{At: 0, PNG: p0, Sig: s0})
	r.Add(Sample{At: ms(300), PNG: p1, Sig: s1})
	r.Add(Sample{At: ms(600), PNG: pc, Sig: sc})
	shots1, tl1 := r.Result(10)
	if len(shots1) != 3 { // ilk, değişiklik, son hal (imleçli)
		t.Fatalf("Detay: %d kare", len(shots1))
	}
	r.Add(Sample{At: ms(900), PNG: p2, Sig: s2})
	shots2, tl2 := r.Result(10)
	if len(shots2) != 3 || len(tl2) <= len(tl1) {
		t.Fatalf("Detay'dan sonra: %d kare (beklenen 3: ilk, değişiklik, son), %d→%d olay", len(shots2), len(tl1), len(tl2))
	}
}

// Takipte her durum değişikliğinin görüntüsü: karesi olmayan DURUM satırları kontrol noktası karesine bağlanır.
func TestShotStates(t *testing.T) {
	r := New()
	p0, s0 := screen(t)
	p1, s1 := screen(t, image.Rect(50, 50, 150, 100))
	r.Add(Sample{At: 0, PNG: p0, Sig: s0})
	r.State(ms(100), "ekran: açık → CI sürüyor (1 sn sonra)")
	r.ShotStates(r.Add(Sample{At: ms(200), PNG: p1, Sig: s1}))
	r.State(ms(300), "GitHub: CI sürüyor")
	r.ShotStates(-1) // kare değişmedi: son kareye
	shots, tl := r.Result(10)
	n := 0
	for _, e := range tl {
		if e.Kind == store.TLState && e.Shot > 0 {
			n++
		}
	}
	if len(shots) != 2 || n != 2 {
		t.Fatalf("%d kare, görselli DURUM %d:\n%s", len(shots), n, lines(tl))
	}
}
