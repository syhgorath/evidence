package watch

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Sistem günlüğü ("log stream --style ndjson"): izlenen süreçlerin hata ve ciddi hata kayıtları, ayrıca
// uygulamanın kendi alt sisteminin (paket kimliğiyle başlayan) bütün kayıtları. Çerçevelerin (WebKit, ağ
// kitaplıkları) olağan kayıtları gürültüdür, alınmaz.

const maxLogPIDs = 20

var subsystemOK = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,99}$`)

// LogPredicate: "log stream --predicate" değeri. subsystem (paket kimliği) yalnız güvenli karakterlerdense girer;
// sorguya kullanıcı verisi kaçışsız girmesin.
func LogPredicate(pids []int, subsystem string) string {
	var ok []int
	seen := map[int]bool{}
	for _, p := range pids {
		if p > 0 && !seen[p] {
			seen[p] = true
			ok = append(ok, p)
		}
	}
	if len(ok) == 0 {
		return ""
	}
	sort.Ints(ok)
	if len(ok) > maxLogPIDs {
		ok = ok[:maxLogPIDs]
	}
	var who []string
	for _, p := range ok {
		who = append(who, fmt.Sprintf("processID == %d", p))
	}
	what := "messageType == error OR messageType == fault"
	if subsystemOK.MatchString(subsystem) {
		what += fmt.Sprintf(" OR subsystem BEGINSWITH %q", subsystem)
	}
	return "(" + strings.Join(who, " OR ") + ") AND (" + what + ")"
}

// ParseLogLine: ndjson satırı → süreç ve "gitarc: hata: push reddedildi" biçiminde metin. JSON olmayan satır
// (log'un ilk "Filtering…" satırı) ya da boş ileti ok=false.
func ParseLogLine(line []byte) (pid int, text string, ok bool) {
	var e struct {
		Type    string `json:"messageType"`
		Message string `json:"eventMessage"`
		PID     int    `json:"processID"`
		Image   string `json:"processImagePath"`
	}
	if json.Unmarshal(line, &e) != nil || strings.TrimSpace(e.Message) == "" || e.PID <= 0 {
		return 0, "", false
	}
	text = e.Message
	switch e.Type {
	case "Error":
		text = "hata: " + text
	case "Fault":
		text = "ciddi hata: " + text
	}
	if e.Image != "" {
		text = filepath.Base(e.Image) + ": " + text
	}
	return e.PID, text, true
}
