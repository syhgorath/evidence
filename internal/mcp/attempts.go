package mcp

// Yeniden açılan bulgu: AI'ın önceki "düzeltildi" denemeleri ve kullanıcının yeniden açarken yazdığı not.
// evidence_get yanıtının başına konur ki AI aynı yanlış düzeltmeyi tekrarlamasın.

import (
	"fmt"
	"strings"

	"evidence/internal/store"
)

// attempt: bir düzeltme denemesi ve (varsa) ardından gelen yeniden açma.
type attempt struct {
	FixedAt    string   `json:"fixed_at"`
	FixNote    string   `json:"fix_note"`
	Files      []string `json:"files,omitempty"`
	Commit     string   `json:"commit,omitempty"`
	ReopenNote string   `json:"reopen_note,omitempty"`
	Reopened   bool     `json:"reopened"`
}

// attempts: geçmişteki her "fixed" geçişi bir deneme; ondan sonraki ilk açık/çalışılıyor geçişi yeniden açmadır.
func attempts(history []store.Event) []attempt {
	var out []attempt
	for _, e := range history {
		switch {
		case e.Status == store.StatusFixed:
			out = append(out, attempt{FixedAt: e.At.Format("2006-01-02 15:04"), FixNote: e.Note, Files: e.Files, Commit: e.Commit})
		case (e.Status == store.StatusOpen || e.Status == store.StatusInProgress) && len(out) > 0 && !out[len(out)-1].Reopened:
			out[len(out)-1].Reopened = true
			out[len(out)-1].ReopenNote = e.Note
		}
	}
	return out
}

// reopenWarning: en az bir deneme yeniden açıldıysa AI'a gösterilecek uyarı; yoksa boş.
func reopenWarning(list []attempt) string {
	var b strings.Builder
	n := 0
	for _, a := range list {
		if !a.Reopened {
			continue
		}
		n++
		fmt.Fprintf(&b, "\n%d) %s düzeltildi denmişti: %s", n, a.FixedAt, oneLine(a.FixNote))
		if len(a.Files) > 0 {
			fmt.Fprintf(&b, " [dosyalar: %s]", strings.Join(a.Files, ", "))
		}
		if a.ReopenNote != "" {
			fmt.Fprintf(&b, "\n   Kullanıcı yeniden açtı: %s", oneLine(a.ReopenNote))
		} else {
			b.WriteString("\n   Kullanıcı not yazmadan yeniden açtı.")
		}
	}
	if n == 0 {
		return ""
	}
	return fmt.Sprintf("DİKKAT: bu bulgu %d kez düzeltildi sanılıp yeniden açıldı. Önceki yaklaşımı tekrarlamadan önce kullanıcının notunu oku:%s", n, b.String())
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
