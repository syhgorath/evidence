package main

// GitHub'dan PR durumu (takip, docs/izleme.md "Takip" adım 3): yalnız "gh pr view <adres> --json …" çalıştırılır
// (salt okuma; kullanıcının gh girişiyle). Adres tam bir GitHub PR adresi olarak doğrulanır, kabuk kullanılmaz.
// Ayrı goroutine'de aralıkla sorar, sonucu kanala verir; izleme döngüsü beklemez. Evidence ağa yalnız burada ve
// yalnız takip sürerken çıkar.

import (
	"context"
	"os/exec"
	"regexp"
	"sync"
	"time"

	"evidence/internal/watch"
)

var (
	ghEvery   = 30 * time.Second // testler kısaltır
	ghTimeout = 15 * time.Second
	ghPRURL   = regexp.MustCompile(`^https://github\.com/[A-Za-z0-9_.\-]+/[A-Za-z0-9_.\-]+/pull/[0-9]{1,7}$`)
)

// ghArgs: çalıştırılacak tek komutun argümanları; adres geçerli bir GitHub PR adresi değilse nil.
func ghArgs(url string) []string {
	if !ghPRURL.MatchString(url) {
		return nil
	}
	return []string{"pr", "view", url, "--json", watch.GHFields}
}

type ghResult struct {
	at  time.Time
	st  watch.PRState
	err error
}

type ghPoller struct {
	events chan ghResult
	done   chan struct{}
	once   sync.Once
	wg     sync.WaitGroup
}

// startGH: url'deki PR'ı hemen ve sonra ghEvery'de bir sorar; adres geçersizse nil.
func startGH(url string) *ghPoller {
	args := ghArgs(url)
	if args == nil {
		return nil
	}
	p := &ghPoller{events: make(chan ghResult, 4), done: make(chan struct{})}
	p.wg.Add(1)
	go func() {
		defer p.wg.Done()
		tick := time.NewTicker(ghEvery)
		defer tick.Stop()
		for {
			p.poll(args)
			select {
			case <-p.done:
				return
			case <-tick.C:
			}
		}
	}()
	return p
}

func (p *ghPoller) poll(args []string) {
	ctx, cancel := context.WithTimeout(context.Background(), ghTimeout)
	defer cancel()
	out, err := exec.CommandContext(ctx, "gh", args...).Output()
	r := ghResult{at: time.Now(), err: err}
	if err == nil {
		r.st, r.err = watch.GHState(out)
	}
	select {
	case p.events <- r:
	default: // döngü yetişemiyorsa atlanır; sonraki sorgu gelir
	}
}

// stop: okuyucuyu durdurur ve bitmesini bekler; birden çok kez çağrılabilir.
func (p *ghPoller) stop() {
	if p == nil {
		return
	}
	p.once.Do(func() { close(p.done) })
	p.wg.Wait()
}

// ch: sonuç kanalı; okuyucu yoksa nil (select'te hiç gelmez).
func (p *ghPoller) ch() <-chan ghResult {
	if p == nil {
		return nil
	}
	return p.events
}
