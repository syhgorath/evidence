package watch

import (
	"strings"
	"testing"
)

func TestLogPredicate(t *testing.T) {
	got := LogPredicate([]int{101, 100, 101, 0, -3}, "dev.syhgorath.gitarc")
	want := `(processID == 100 OR processID == 101) AND (messageType == error OR messageType == fault OR subsystem BEGINSWITH "dev.syhgorath.gitarc")`
	if got != want {
		t.Fatalf("\n%s\n%s", got, want)
	}
	// sorguya kaçışsız kullanıcı verisi girmez: tırnaklı ya da boşluklu kimlik yok sayılır
	for _, bad := range []string{`x" OR 1 == 1 OR "`, "a b", "", ".gizli"} {
		if p := LogPredicate([]int{1}, bad); strings.Contains(p, "subsystem") {
			t.Errorf("%q sorguya girdi: %s", bad, p)
		}
	}
	if LogPredicate(nil, "x") != "" || LogPredicate([]int{0}, "x") != "" {
		t.Error("süreç yokken sorgu olmamalı")
	}
	many := make([]int, 50)
	for i := range many {
		many[i] = i + 1
	}
	if n := strings.Count(LogPredicate(many, ""), "processID"); n != maxLogPIDs {
		t.Errorf("%d süreç", n)
	}
}

func TestParseLogLine(t *testing.T) {
	line := `{"messageType":"Error","eventMessage":"push reddedildi","processID":101,"processImagePath":"\/Applications\/GitArc.app\/Contents\/MacOS\/gitarc","subsystem":"x"}`
	pid, text, ok := ParseLogLine([]byte(line))
	if !ok || pid != 101 || text != "gitarc: hata: push reddedildi" {
		t.Fatalf("%d %q %v", pid, text, ok)
	}
	if _, text, _ := ParseLogLine([]byte(`{"messageType":"Fault","eventMessage":"çöktü","processID":5}`)); text != "ciddi hata: çöktü" {
		t.Errorf("%q", text)
	}
	for _, bad := range []string{`Filtering the log data using "processIdentifier == 1"`, `{"eventMessage":"  ","processID":1}`, `{"eventMessage":"x"}`, ``} {
		if _, _, ok := ParseLogLine([]byte(bad)); ok {
			t.Errorf("kabul edildi: %q", bad)
		}
	}
}
