package watch

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"evidence/internal/store"
)

func lines(tl []store.TimelineEvent) string {
	var b strings.Builder
	for _, e := range tl {
		b.WriteString(e.Line() + "\n")
	}
	return b.String()
}

// GitArc'ta "Merge": uygulama (100) ve Go yardımcısı (101) zaten çalışıyor; yardımcı düzenli "git status"
// çalıştırıyor (arka plan); tıklama "git push" başlatıyor, onun alt süreci GitHub'a bağlanıyor ve push düşüyor.
func gitarcMerge() *Recorder {
	r := New()
	r.Existing(100, 1, "/Applications/GitArc.app/Contents/MacOS/GitArc")
	r.Existing(101, 100, "/Applications/GitArc.app/Contents/MacOS/gitarc -addr 127.0.0.1:0")
	r.Proc(ms(1000), 200, 101, "git status --short")
	r.ProcExit(ms(1050), 200, 0)
	r.Click(ms(3000), `Button "Merge"`)
	r.Proc(ms(3100), 201, 101, "gitarc")
	r.Proc(ms(3100), 201, 101, "/usr/bin/git push https://ali:demo_pw@example.test/r.git main") // exec
	r.Proc(ms(3200), 202, 201, "/Library/Developer/CommandLineTools/usr/libexec/git-core/git-remote-https origin")
	r.Conn(ms(3300), 202, "140.82.121.4:443")
	r.Conn(ms(3400), 202, "140.82.121.4:443") // aynı bağlantı ikinci kez yazılmaz
	r.Log(ms(3500), 101, "push reddedildi: token=demo_tok_abcdefghij1234567890")
	r.ProcExit(ms(3900), 202, 128)
	r.ProcExit(ms(4300), 201, 1)
	r.Proc(ms(15000), 203, 101, "git status --short") // tıklamadan 12 sn sonra: arka plan
	r.ProcExit(ms(15040), 203, 0)
	r.Proc(ms(16000), 204, 101, "git -C /Users/x/repo fetch origin")
	r.ProcExit(ms(16900), 204, 1)
	r.Conn(ms(16100), 204, "140.82.121.4:443")
	return r
}

func TestActivityStory(t *testing.T) {
	_, tl := gitarcMerge().Result(10)
	got := lines(tl)
	want := []string{
		`+3.00  TIK     Button "Merge"`,
		"+3.10  SÜREÇ   git push https://ali:•••@example.test/r.git main → çıkış 1 (1.2 sn)",
		"+3.20  SÜREÇ   └ git-remote-https origin → çıkış 128 (0.7 sn)",
		"+3.30  AĞ        └ bağlantı: 140.82.121.4:443 (git-remote-https)",
		"+3.50  GÜNLÜK  push reddedildi: token=•••",
		"+1.00  SÜREÇ   arka plan (tıklamaya bağlı değil): git status ×2, git fetch ×1 (1 hatalı), 1 bağlantı",
	}
	for _, w := range want {
		if !strings.Contains(got, w) {
			t.Errorf("yok: %q\n%s", w, got)
		}
	}
	if strings.Count(got, "bağlantı: ") != 1 || strings.Contains(got, "demo_pw") || strings.Contains(got, "GitArc.app") {
		t.Errorf("tekrar, gizli bilgi ya da zaten çalışan süreç yazılmış:\n%s", got)
	}
	if strings.Index(got, "arka plan") > strings.Index(got, "TIK") {
		t.Errorf("arka plan özeti ilk arka plan işinin zamanında olmalı:\n%s", got)
	}
}

// Tıklama yoksa (yalnız izleniyor) hiçbir şey arka plana katlanmaz.
func TestActivityWithoutClicks(t *testing.T) {
	r := New()
	r.Existing(101, 100, "gitarc")
	r.Proc(ms(500), 200, 101, "git status")
	r.ProcExit(ms(520), 200, 0)
	r.Proc(ms(900), 201, 101, "sleep 100")
	r.Conn(ms(600), 101, "140.82.121.4:443")
	_, tl := r.Result(10)
	got := lines(tl)
	for _, w := range []string{"git status → tamam (0.0 sn)", "sleep 100 → sürüyor", "AĞ      bağlantı: 140.82.121.4:443 (gitarc)"} {
		if !strings.Contains(got, w) {
			t.Errorf("yok: %q\n%s", w, got)
		}
	}
	if strings.Contains(got, "arka plan") {
		t.Errorf("tıklama yokken katlanmamalı:\n%s", got)
	}
}

// Sonuç kaydı değiştirmez; izleme sürerken alınan ikinci sonuç, sonradan gelenleri de içerir.
func TestActivityResultDoesNotDisturb(t *testing.T) {
	r := gitarcMerge()
	_, a := r.Result(10)
	_, b := r.Result(10)
	if !reflect.DeepEqual(a, b) {
		t.Fatalf("ikinci sonuç farklı:\n%s\n%s", lines(a), lines(b))
	}
	r.Click(ms(20000), `Button "Retry"`)
	r.Proc(ms(20100), 300, 101, "git push")
	_, c := r.Result(10)
	if !strings.Contains(lines(c), "git push → sürüyor") || len(c) != len(a)+2 {
		t.Fatalf("sonradan gelen yok:\n%s", lines(c))
	}
}

func TestActivityLimits(t *testing.T) {
	r := New()
	for i := 0; i < maxProcs+5; i++ {
		r.Proc(ms(i), 1000+i, 1, fmt.Sprintf("p%d", i))
	}
	for i := 0; i < maxLogs+3; i++ {
		r.Log(ms(i), 1, fmt.Sprintf("satır %d", i))
	}
	_, tl := r.Result(10)
	got := lines(tl)
	if strings.Count(got, "SÜREÇ") != maxProcs || !strings.Contains(got, "… ve 5 süreç daha") || !strings.Contains(got, "… ve 3 günlük satırı daha") {
		t.Fatalf("sınır yok:\n%s", got)
	}
	if len(tl) > store.MaxTimeline {
		t.Fatalf("zaman çizgisi sınırı aşıldı: %d", len(tl))
	}
}

func TestCapTimeline(t *testing.T) {
	in := make([]store.TimelineEvent, store.MaxTimeline+7)
	for i := range in {
		in[i] = store.TimelineEvent{T: i, Kind: store.TLUI, Text: "x"}
	}
	out := capTimeline(in)
	if len(out) != store.MaxTimeline || !strings.Contains(out[len(out)-1].Text, "8 olay daha") {
		t.Fatalf("%d %q", len(out), out[len(out)-1].Text)
	}
	if _, err := store.SanitizeXRay(&store.XRay{Timeline: out}); err != nil {
		t.Fatalf("bulgu kabul etmedi: %v", err)
	}
}

func TestCmdKind(t *testing.T) {
	for in, want := range map[string]string{
		"git -C /Users/x/repo status --short": "git status",
		"git push origin main":                "git push",
		"gh pr merge 42 --squash":             "gh pr",
		"ssh-keygen -q -t ed25519":            "ssh-keygen",
		"osascript":                           "osascript",
		"git --git-dir=/x/.git log":           "git log",
	} {
		if got := cmdKind(in); got != want {
			t.Errorf("%q → %q, beklenen %q", in, got, want)
		}
	}
}

// Tıklamanın başlattığı uzun işin alt süreci, tıklama penceresinden sonra başlasa da tıklamaya bağlıdır.
func TestActivityChildInheritsClick(t *testing.T) {
	r := New()
	r.Existing(101, 100, "gitarc")
	r.Click(ms(0), `Button "Build"`)
	r.Proc(ms(1000), 200, 101, "go build ./...")
	r.Proc(ms(12000), 201, 200, "/usr/bin/cc -c x.c")
	r.Conn(ms(12500), 201, "10.0.0.1:443")
	_, tl := r.Result(10)
	got := lines(tl)
	for _, w := range []string{"└ cc -c x.c → sürüyor", "    └ bağlantı: 10.0.0.1:443 (cc)"} {
		if !strings.Contains(got, w) {
			t.Errorf("yok: %q\n%s", w, got)
		}
	}
	if strings.Contains(got, "arka plan") {
		t.Errorf("alt süreç arka plana düşmemeli:\n%s", got)
	}
}

func TestLoopbackPort(t *testing.T) {
	for in, want := range map[string]int{
		"http://127.0.0.1:50127/#/queue": 50127,
		"http://localhost:5173/":         5173,
		"http://[::1]:8080/x":            8080,
		"https://github.com/":            0,
		"http://192.168.1.3:8080/":       0,
		"http://127.0.0.1/":              0, // port yok: hangi süreç olduğu bilinmez
		"file:///Users/x/a.html":         0,
		"::bozuk":                        0,
	} {
		if got := LoopbackPort(in); got != want {
			t.Errorf("%q → %d, beklenen %d", in, got, want)
		}
	}
}

// Uzun takipte (tıklamasız, Başla ile) uygulamanın saatlerce süren düzenli işleri tek tek yazılıp süreç sınırını
// doldurmamalı: FoldBackground ile özetlenir.
func TestActivityLongRunFoldsBackground(t *testing.T) {
	r := New()
	r.FoldBackground()
	for i := 0; i < 300; i++ {
		r.Proc(time.Duration(i)*5*time.Second, 2000+i, 1, "git status --porcelain")
		r.ProcExit(time.Duration(i)*5*time.Second+50*time.Millisecond, 2000+i, 0)
	}
	_, tl := r.Result(10)
	got := lines(tl)
	if strings.Contains(got, "… ve") || strings.Count(got, "SÜREÇ") != 1 || !strings.Contains(got, "git status ×300") {
		t.Fatalf("arka plan özetlenmedi:\n%s", got)
	}
}

// Arka plandaki bağlantılar (düzenli git fetch) bağlantı sınırını doldurup tıklamaya bağlı bağlantıyı düşürmemeli.
func TestActivityBackgroundConnsDoNotStarve(t *testing.T) {
	r := New()
	for i := 0; i < 2*maxConns; i++ {
		r.Conn(time.Duration(i)*time.Second, 1, fmt.Sprintf("140.82.121.%d:443", i))
	}
	at := 200 * time.Second
	r.Click(at, `Button "Merge"`)
	r.Proc(at+100*time.Millisecond, 5000, 1, "git push origin main")
	r.Conn(at+200*time.Millisecond, 5000, "140.82.121.250:443")
	_, tl := r.Result(10)
	got := lines(tl)
	if !strings.Contains(got, "140.82.121.250:443 (git)") || !strings.Contains(got, fmt.Sprintf("%d bağlantı", 2*maxConns)) {
		t.Fatalf("tıklamaya bağlı bağlantı düştü ya da arka plan sayılmadı:\n%s", got)
	}
}

// Sonuç kaydı değiştirmez: tıklamasız kayıtta sınırı aşan arka plan bağlantılarının notu, Detay'a her basışta aynı.
func TestActivityBackgroundDropStable(t *testing.T) {
	r := New()
	for i := 0; i < 2*maxConns; i++ {
		r.Conn(time.Duration(i)*time.Second, 1, fmt.Sprintf("10.0.0.%d:443", i))
	}
	_, a := r.Result(10)
	_, b := r.Result(10)
	want := fmt.Sprintf("… ve %d bağlantı daha", maxConns)
	if !strings.Contains(lines(a), want) || lines(a) != lines(b) {
		t.Fatalf("ilk:\n%s\nikinci:\n%s", lines(a), lines(b))
	}
}
