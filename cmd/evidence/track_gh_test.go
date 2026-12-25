package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"evidence/internal/watch"
)

// Yalnız "gh pr view <GitHub PR adresi> --json …"; adres dışı her şey (başka komut, kabuk karakteri, başka sunucu,
// fazladan argüman) reddedilir.
func TestGHArgsReadOnly(t *testing.T) {
	url := "https://github.com/acme/app/pull/387"
	if got := strings.Join(ghArgs(url), " "); got != "pr view "+url+" --json "+watch.GHFields {
		t.Fatalf("%q", got)
	}
	for _, bad := range []string{"", "387", "https://github.com/acme/app/pull/387; gh pr merge 387",
		"https://github.com/acme/app/pull/387 --admin", "https://evil.example/acme/app/pull/387",
		"https://github.com/acme/app/issues/387", "--repo=x", "https://github.com/acme/app/pull/387\n"} {
		if a := ghArgs(bad); a != nil {
			t.Errorf("kabul edildi: %q → %v", bad, a)
		}
	}
}

// fakeGH: PATH'in başına argümanlarını günlüğe yazan ve durum dosyasını basan sahte gh koyar.
func fakeGH(t *testing.T, state string) (stateFile, logFile string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("sahte gh betiği unix")
	}
	dir := t.TempDir()
	stateFile, logFile = filepath.Join(dir, "state.json"), filepath.Join(dir, "gh.log")
	script := "#!/bin/sh\necho \"$*\" >> '" + logFile + "'\ncat '" + stateFile + "'\n"
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	writeGHState(t, stateFile, state)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	old := ghEvery
	ghEvery = 200 * time.Millisecond
	t.Cleanup(func() { ghEvery = old })
	return stateFile, logFile
}

func writeGHState(t *testing.T, file, state string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(state), 0o600); err != nil {
		t.Fatal(err)
	}
}

// ghReadOnlyLog: sahte gh'nin günlüğündeki her çağrı salt okuma (pr view) olmalı.
func ghReadOnlyLog(t *testing.T, logFile string) []string {
	t.Helper()
	b, _ := os.ReadFile(logFile)
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	for _, l := range lines {
		if !strings.HasPrefix(l, "pr view https://github.com/") || !strings.HasSuffix(l, "--json "+watch.GHFields) {
			t.Errorf("salt okuma dışı gh çağrısı: %q", l)
		}
	}
	return lines
}

func TestGHPollerFakeGH(t *testing.T) {
	stateFile, logFile := fakeGH(t, `{"state":"OPEN","statusCheckRollup":[{"status":"IN_PROGRESS"}]}`)
	p := startGH("https://github.com/acme/app/pull/387")
	defer p.stop()
	next := func() ghResult {
		select {
		case r := <-p.ch():
			return r
		case <-time.After(5 * time.Second):
			t.Fatal("gh sonucu gelmedi")
			return ghResult{}
		}
	}
	if r := next(); r.err != nil || r.st != watch.StCIRunning {
		t.Fatalf("ilk: %+v", r)
	}
	writeGHState(t, stateFile, `{"state":"MERGED"}`)
	deadline := time.Now().Add(5 * time.Second)
	for r := next(); r.st != watch.StMerged; r = next() {
		if time.Now().After(deadline) {
			t.Fatal("birleşti görülmedi")
		}
	}
	p.stop()
	if n := len(ghReadOnlyLog(t, logFile)); n < 2 {
		t.Fatalf("gh %d kez çağrıldı", n)
	}
	if startGH("https://evil.example/a/b/pull/1") != nil {
		t.Fatal("geçersiz adresle okuyucu başladı")
	}
}
