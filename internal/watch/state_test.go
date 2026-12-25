package watch

import (
	"strings"
	"testing"
	"time"
)

func TestScreenState(t *testing.T) {
	cases := map[string]PRState{
		"PR #387 · CI sürüyor; bitince bu adım yeniden planlanır": StCIRunning,
		"#387 güncellendi; CI yeniden başladı":                    StCIRunning, // güncelleme bitti, CI yeniden çalışıyor
		"dal güncelleniyor": StUpdating,
		"CI başarısız; kuyruk durur, önce testleri düzeltin":  StCIFailed,
		"PR #387 birleştirildi (merge commit, dal ucu abc)":   StMerged,
		"PR #387 birleştirilemedi, hiçbir şey değiştirilmedi": StBlocked, // "birleştirildi" sayılmaz
		"Kuyrukta (2/5)":           StQueued,
		"PR #12 açık · Parsel":     StOpen,
		"Changes requested by ali": StChanges,
		"CI is still running":      StCIRunning,
		"PR #387 merged":           StMerged,
		"iptal edildi (runner)":    StCICancel,
		"PR #387 kapandı":          StClosed,
	}
	for in, want := range cases {
		if got, ok := ScreenState(in); !ok || got != want {
			t.Errorf("ScreenState(%q) = %q %v, beklenen %q", in, got, ok, want)
		}
	}
	if st, ok := ScreenState("PR #387 · Parsel kartı"); ok {
		t.Errorf("durum yazısı yokken %q", st)
	}
}

func TestGHState(t *testing.T) {
	cases := map[string]PRState{
		`{"state":"MERGED"}`: StMerged,
		`{"state":"CLOSED"}`: StClosed,
		`{"state":"OPEN","statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"},{"status":"IN_PROGRESS"}]}`:           StCIRunning,
		`{"state":"OPEN","statusCheckRollup":[{"status":"IN_PROGRESS"},{"status":"COMPLETED","conclusion":"FAILURE"}]}`:           StCIFailed,
		`{"state":"OPEN","statusCheckRollup":[{"status":"COMPLETED","conclusion":"CANCELLED"}]}`:                                  StCICancel,
		`{"state":"OPEN","statusCheckRollup":[{"state":"PENDING"}]}`:                                                              StCIRunning,
		`{"state":"OPEN","statusCheckRollup":[{"status":"COMPLETED","conclusion":"SUCCESS"}],"reviewDecision":"REVIEW_REQUIRED"}`: StReview,
		`{"state":"OPEN","mergeStateStatus":"DIRTY"}`:                                                                             StBlocked,
		`{"state":"OPEN","reviewDecision":"CHANGES_REQUESTED"}`:                                                                   StChanges,
		`{"state":"OPEN","mergeStateStatus":"CLEAN"}`:                                                                             StOpen,
	}
	for in, want := range cases {
		if got, err := GHState([]byte(in)); err != nil || got != want {
			t.Errorf("GHState(%s) = %q %v, beklenen %q", in, got, err, want)
		}
	}
	if _, err := GHState([]byte(`gh: not logged in`)); err == nil {
		t.Error("bozuk çıktı kabul edildi")
	}
}

func TestPRURL(t *testing.T) {
	text := "bkz. https://github.com/acme/app/pull/3871 ve https://github.com/acme/app/pull/387 · PR #387"
	if got := PRURL(text, "PR #387"); got != "https://github.com/acme/app/pull/387" {
		t.Fatalf("%q", got)
	}
	if PRURL("https://evil.example/github.com/a/b/pull/387", "#387") != "" || PRURL("PR #387", "#387") != "" {
		t.Fatal("GitHub dışı adres kabul edildi")
	}
}

func TestStateTracker(t *testing.T) {
	tr := NewStateTracker()
	s := func(d int) time.Duration { return time.Duration(d) * time.Second }
	var lines []string
	add := func(at int, src Source, st PRState) { lines = append(lines, tr.Observe(s(at), src, st)...) }
	add(0, SrcScreen, StOpen)
	add(0, SrcScreen, StOpen) // aynı durum: satır yok
	add(5, SrcScreen, StCIRunning)
	add(65, SrcScreen, StCIFailed)
	add(70, SrcScreen, StCIRunning) // geri dönüş
	add(320, SrcScreen, StMerged)
	want := []string{
		"ekran: açık",
		"ekran: açık → CI sürüyor (5 sn sonra)",
		"ekran: CI sürüyor → CI düştü (1 dk sonra)",
		"⟲ ekran: CI düştü → CI sürüyor, 2. kez (5 sn sonra)",
		"ekran: CI sürüyor → birleşti (4 dk 10 sn sonra)",
	}
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Fatalf("satırlar:\n%s\nbeklenen:\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
	if st, ok := tr.Final(); !ok || st != StMerged {
		t.Fatalf("son durum: %q %v", st, ok)
	}
}

// Ekran ile GitHub kısa süre farklıysa (biri önce görür) ayrışma yazılmaz; DivergeFor boyunca sürerse bir kez yazılır,
// birleşince söylenir.
func TestStateTrackerDivergence(t *testing.T) {
	tr := NewStateTracker()
	tr.DivergeFor = 2 * time.Second
	var all []string
	obs := func(at int, src Source, st PRState) {
		all = append(all, tr.Observe(time.Duration(at)*time.Second, src, st)...)
	}
	obs(0, SrcGitHub, StCIRunning)
	obs(1, SrcScreen, StOpen) // fark başladı
	obs(2, SrcScreen, StOpen) // 1 sn
	if strings.Contains(strings.Join(all, "|"), "ayrışma") {
		t.Fatal("kısa fark ayrışma sayıldı")
	}
	obs(3, SrcScreen, StOpen) // 2 sn: yazılır
	obs(4, SrcScreen, StOpen) // tekrar yazılmaz
	obs(5, SrcScreen, StCIRunning)
	j := strings.Join(all, "|")
	if strings.Count(j, "ayrışma: ekran açık, GitHub CI sürüyor") != 1 || !strings.Contains(j, "ekran ile GitHub yine aynı: CI sürüyor") {
		t.Fatalf("%s", j)
	}
}

func TestSpan(t *testing.T) {
	for d, want := range map[time.Duration]string{12 * time.Second: "12 sn", 4*time.Minute + 12*time.Second: "4 dk 12 sn",
		18 * time.Minute: "18 dk", time.Hour + 3*time.Minute: "1 sa 3 dk"} {
		if got := Span(d); got != want {
			t.Errorf("Span(%v) = %q", d, got)
		}
	}
}
