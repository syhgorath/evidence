package main

// İzleme panelinin ve menü çubuğu satırının metni (saf; watch_text_test.go). Takipte kimlik ve durum öne çıkar:
// menüde "PR #387 · CI sürüyor · 1:02:03".

import (
	"fmt"
	"time"

	"evidence/internal/watch"
)

// watchStateText: panel ve menü satırı. rec: kayıt sürüyor; key, st: takip kimliği ve son durumu (yoksa boş).
func watchStateText(rec bool, el time.Duration, title, key string, st watch.PRState) (panel, menu string) {
	if !rec {
		return "● Hazır — Başla ya da içine tıklayın · " + title, "Hazır  " + title
	}
	clock := watchClock(el)
	if key == "" {
		// menü satırı dar: kısa durum önde, hedef sonda (uzunsa hedef kesilir, süre görünür kalır)
		return "● Kaydediliyor " + clock + " · " + title, "● " + clock + "  " + title
	}
	what := key
	if st != "" {
		what += " · " + string(st)
	}
	return "● Takip " + clock + " · " + what, what + " · " + clock
}

// watchClock: geçen süre ("0:42", "12:05", "1:02:03").
func watchClock(d time.Duration) string {
	s := int(d / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s%3600/60, s%60)
	}
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
