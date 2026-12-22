package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"evidence/internal/web"
)

// runUI: yerel arayüz sunucusunu başlatır; gömülü pencere varsa onu açar (kapanınca çıkar),
// yoksa adresi varsayılan tarayıcıda açar ve Ctrl+C'ye kadar çalışır.
func runUI(browser, noOpen bool, out io.Writer) error {
	st, err := openStore()
	if err != nil {
		return err
	}
	srv := web.New(st)
	ln, url, err := srv.Listen()
	if err != nil {
		return err
	}
	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = hs.Serve(ln) }()
	defer hs.Close()

	if windowSupported() && !browser {
		runWindow(url, "Evidence")
		return nil
	}
	fmt.Fprintf(out, "Evidence arayüzü: %s\n(adres tek kullanımlıktır; kapatmak için Ctrl+C)\n", url)
	if runtime.GOOS == "darwin" && !noOpen {
		_ = exec.Command("open", url).Start()
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	return nil
}
