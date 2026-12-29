package watch

// Takip durumu (docs/izleme.md "Takip", adım 3): takip edilen işin (PR) durumu iki kaynaktan okunur: ekrandaki kart
// yazısı ve GitHub (gh pr view, salt okuma). Durumlar ortak adlara çevrilir; StateTracker değişiklikleri, geri
// dönüşleri ("⟲ CI sürüyor, 2. kez"), bir durumda geçen süreyi ve ekran ile GitHub'ın ayrışmasını satırlara çevirir.

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// PRState: takip edilen işin ortak durumu (zaman çizgisinde olduğu gibi yazılır).
type PRState string

const (
	StOpen      PRState = "açık"
	StCIRunning PRState = "CI sürüyor"
	StCIFailed  PRState = "CI düştü"
	StCICancel  PRState = "CI iptal"
	StReview    PRState = "inceleme bekliyor"
	StChanges   PRState = "değişiklik istendi"
	StQueued    PRState = "kuyrukta"
	StUpdating  PRState = "güncelleniyor"
	StBlocked   PRState = "engellendi"
	StMerged    PRState = "birleşti"
	StClosed    PRState = "kapandı"
)

// Final: son durum (takip biter).
func (s PRState) Final() bool { return s == StMerged || s == StClosed }

// screenRules: kart yazısından durum; ilk eşleşen kazanır (özgülden genele: "birleştirilemedi" "birleştirildi"den önce).
var screenRules = []struct {
	re *regexp.Regexp
	st PRState
}{
	{regexp.MustCompile(`(?i)birleştirilemedi|birleştirilemiyor|could not be merged|cannot be merged|engelliyor|blocked|çakışıyor|conflict`), StBlocked},
	{regexp.MustCompile(`(?i)birleştirildi|birleşti\b|\bmerged\b`), StMerged},
	{regexp.MustCompile(`(?i)kapandı|kapatıldı|\bclosed\b`), StClosed}, // \b yalnız ASCII: Türkçe sözcüklerde kullanılmaz
	{regexp.MustCompile(`(?i)CI (başarısız|düştü|hata)|CI failed|checks? failed|failing`), StCIFailed},
	{regexp.MustCompile(`(?i)CI iptal|iptal edildi|cancell?ed`), StCICancel},
	{regexp.MustCompile(`(?i)değişiklik istendi|changes requested`), StChanges},
	{regexp.MustCompile(`(?i)CI (sürüyor|çalışıyor|yeniden başladı)|CI is (still )?running|checks? (pending|running|in progress)`), StCIRunning},
	{regexp.MustCompile(`(?i)güncelleniyor|güncellendi|\bupdating\b|\bupdated\b`), StUpdating},
	{regexp.MustCompile(`(?i)kuyrukta|sırada|\bqueued\b|in queue`), StQueued},
	{regexp.MustCompile(`(?i)inceleme bekliyor|onay bekliyor|review required|awaiting review`), StReview},
	{regexp.MustCompile(`(?i)(^|\s)açık(\s|$)|\bopen\b`), StOpen},
}

var commitLine = regexp.MustCompile(`(?m)^\s*(?:feat|fix|chore|docs|refactor|test|perf|ci|build|release|hotfix|style|revert)(?:\([^)\n]*\))?!?: .*$`)

// ScreenState: kartın (düğme dışı) yazısından durum; tanınmazsa false.
// Dal adları ve commit başlıkları ("fix: closed tab") durum sayılmaz: kartta PR'ın kendi durumu gibi okunup takibi
// bitirebilirler.
func ScreenState(text string) (PRState, bool) {
	text = branchKey.ReplaceAllString(commitLine.ReplaceAllString(text, ""), "")
	for _, r := range screenRules {
		if r.re.MatchString(text) {
			return r.st, true
		}
	}
	return "", false
}

// ghPR: gh pr view --json state,mergeStateStatus,statusCheckRollup,reviewDecision çıktısı.
type ghPR struct {
	State            string `json:"state"`
	MergeStateStatus string `json:"mergeStateStatus"`
	ReviewDecision   string `json:"reviewDecision"`
	Checks           []struct {
		Status     string `json:"status"`     // CheckRun: QUEUED, IN_PROGRESS, COMPLETED
		Conclusion string `json:"conclusion"` // CheckRun: SUCCESS, FAILURE, CANCELLED…
		State      string `json:"state"`      // StatusContext: PENDING, SUCCESS, FAILURE, ERROR
	} `json:"statusCheckRollup"`
}

// GHFields: gh pr view'a istenen alanlar.
const GHFields = "state,mergeStateStatus,statusCheckRollup,reviewDecision"

// GHState: gh pr view --json çıktısından durum.
func GHState(b []byte) (PRState, error) {
	var p ghPR
	if err := json.Unmarshal(b, &p); err != nil {
		return "", fmt.Errorf("gh çıktısı okunamadı: %w", err)
	}
	switch p.State {
	case "MERGED":
		return StMerged, nil
	case "CLOSED":
		return StClosed, nil
	case "OPEN":
	default:
		return "", fmt.Errorf("gh: bilinmeyen PR durumu %q", p.State)
	}
	if st, ok := checksState(p); ok {
		return st, nil
	}
	switch {
	case p.MergeStateStatus == "DIRTY":
		return StBlocked, nil
	case p.ReviewDecision == "CHANGES_REQUESTED":
		return StChanges, nil
	case p.ReviewDecision == "REVIEW_REQUIRED":
		return StReview, nil
	}
	return StOpen, nil
}

// checksState: kontrollerin özeti: biri düştüyse CI düştü, iptal olduysa CI iptal, süren varsa CI sürüyor.
func checksState(p ghPR) (PRState, bool) {
	failed, cancelled, running := false, false, false
	for _, c := range p.Checks {
		failed = failed || checkFailed(c.Conclusion, c.State)
		cancelled = cancelled || c.Conclusion == "CANCELLED"
		running = running || checkRunning(c.Status, c.State)
	}
	switch {
	case failed:
		return StCIFailed, true
	case cancelled:
		return StCICancel, true
	case running:
		return StCIRunning, true
	}
	return "", false
}

func checkFailed(conclusion, state string) bool {
	switch conclusion {
	case "FAILURE", "TIMED_OUT", "STARTUP_FAILURE":
		return true
	}
	return state == "FAILURE" || state == "ERROR"
}

func checkRunning(status, state string) bool {
	switch status {
	case "QUEUED", "IN_PROGRESS", "PENDING", "WAITING":
		return true
	}
	return state == "PENDING"
}

var prURL = regexp.MustCompile(`https://github\.com/[\w.\-]+/[\w.\-]+/pull/(\d+)`)

// PRURL: yazıdaki GitHub PR adresi; kimlik numaralıysa ("PR #387") numarası aynı olan; yoksa "".
func PRURL(text, key string) string {
	num := ""
	if i := strings.LastIndex(key, "#"); i >= 0 {
		num = key[i+1:]
	}
	for _, m := range prURL.FindAllStringSubmatch(text, -1) {
		if num == "" || m[1] == num {
			return m[0]
		}
	}
	return ""
}

// Source: durumun kaynağı.
type Source string

const (
	SrcScreen Source = "ekran"
	SrcGitHub Source = "GitHub"
)

// StateTracker: kaynak başına son durum, durumların kaç kez görüldüğü ve ayrışma.
type StateTracker struct {
	// DivergeFor: kaynaklar bu kadar süre kesintisiz farklıysa ayrışma yazılır. Kaynaklar farklı aralıkla okunur
	// (ekran saniyede bir, GitHub dakikada birkaç kez): biri ötekinden önce görür, kısa fark ayrışma değildir.
	DivergeFor  time.Duration
	cur         map[Source]PRState
	since       map[Source]time.Duration
	visits      map[Source]map[PRState]int
	diverge     bool
	differing   bool
	differSince time.Duration
}

func NewStateTracker() *StateTracker {
	return &StateTracker{DivergeFor: 2 * time.Minute, cur: map[Source]PRState{}, since: map[Source]time.Duration{},
		visits: map[Source]map[PRState]int{}}
}

// Observe: src'nin at anındaki durumu; zaman çizgisine yazılacak satırlar (değişiklik yoksa boş).
func (t *StateTracker) Observe(at time.Duration, src Source, st PRState) []string {
	var out []string
	prev, known := t.cur[src]
	if !known || prev != st {
		if t.visits[src] == nil {
			t.visits[src] = map[PRState]int{}
		}
		t.visits[src][st]++
		out = append(out, t.change(at, src, prev, known, st))
		t.cur[src], t.since[src] = st, at
	}
	if line := t.divergence(at); line != "" {
		out = append(out, line)
	}
	return out
}

func (t *StateTracker) change(at time.Duration, src Source, prev PRState, known bool, st PRState) string {
	if !known {
		return fmt.Sprintf("%s: %s", src, st)
	}
	line := fmt.Sprintf("%s: %s → %s (%s sonra)", src, prev, st, Span(at-t.since[src]))
	if n := t.visits[src][st]; n > 1 {
		line = fmt.Sprintf("⟲ %s: %s → %s, %d. kez (%s sonra)", src, prev, st, n, Span(at-t.since[src]))
	}
	return line
}

func (t *StateTracker) divergence(at time.Duration) string {
	s, okS := t.cur[SrcScreen]
	g, okG := t.cur[SrcGitHub]
	if !okS || !okG {
		return ""
	}
	if s == g {
		t.differing = false
		if t.diverge {
			t.diverge = false
			return fmt.Sprintf("ekran ile GitHub yine aynı: %s", s)
		}
		return ""
	}
	if !t.differing {
		t.differing, t.differSince = true, at
	}
	if !t.diverge && at-t.differSince >= t.DivergeFor {
		t.diverge = true
		return fmt.Sprintf("ayrışma: ekran %s, GitHub %s", s, g)
	}
	return ""
}

// Current: gösterilecek son durum (GitHub biliniyorsa o, yoksa ekran; hiçbiri yoksa "").
func (t *StateTracker) Current() PRState {
	if st, ok := t.cur[SrcGitHub]; ok {
		return st
	}
	return t.cur[SrcScreen]
}

// Final: kaynaklardan biri son durumda mı.
func (t *StateTracker) Final() (PRState, bool) {
	for _, src := range []Source{SrcGitHub, SrcScreen} {
		if st, ok := t.cur[src]; ok && st.Final() {
			return st, true
		}
	}
	return "", false
}

// Span: süre okunur biçimde ("12 sn", "4 dk 12 sn", "1 sa 3 dk").
func Span(d time.Duration) string {
	s := int(d.Round(time.Second) / time.Second)
	switch {
	case s < 60:
		return fmt.Sprintf("%d sn", s)
	case s < 3600:
		if s%60 == 0 {
			return fmt.Sprintf("%d dk", s/60)
		}
		return fmt.Sprintf("%d dk %d sn", s/60, s%60)
	}
	return fmt.Sprintf("%d sa %d dk", s/3600, s%3600/60)
}
