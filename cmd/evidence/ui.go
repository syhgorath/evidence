package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"evidence/internal/capture"
	"evidence/internal/web"
)

// windowHooks: pencere katmanına (webview) verilen kancalar.
type windowHooks struct {
	Hotkey         *hotkeySpec
	OnHotkey       func(front func(js string)) // goroutine'de çağrılır
	OnHotkeyResult func(err error)             // kayıt sonucu (nil: başarılı)
}

func jsString(s string) string { b, _ := json.Marshal(s); return string(b) }

// runUI: yerel arayüz sunucusunu başlatır; gömülü pencere varsa onu açar (kapanınca çıkar),
// yoksa adresi varsayılan tarayıcıda açar ve Ctrl+C'ye kadar çalışır.
func runUI(browser, noOpen bool, out io.Writer) error {
	st, err := openStore()
	if err != nil {
		return err
	}
	srv := web.New(st)
	srv.Version = version
	ln, url, err := srv.Listen()
	if err != nil {
		return err
	}
	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = hs.Serve(ln) }()
	defer hs.Close()

	if windowSupported() && !browser {
		hooks := windowHooks{}
		spec, err := parseHotkey(hotkeySetting(st.Root))
		switch {
		case errors.Is(err, errHotkeyOff):
			srv.SetHotkey("", "")
		case err != nil:
			srv.SetHotkey("", "kısayol ayarı geçersiz: "+err.Error())
		default:
			hooks.Hotkey = &spec
			hooks.OnHotkey = func(front func(string)) { quickCapture(srv, front) }
			hooks.OnHotkeyResult = func(err error) {
				if err != nil {
					srv.SetHotkey("", err.Error())
				} else {
					srv.SetHotkey(spec.Label, "")
				}
			}
		}
		runWindow(url, "Evidence", hooks)
		return nil
	}
	srv.SetHotkey("", "global kısayol yalnız pencereli uygulamada (Evidence.app)")
	fmt.Fprintf(out, "Evidence arayüzü: %s\n(adres tek kullanımlıktır; kapatmak için Ctrl+C)\n", url)
	if runtime.GOOS == "darwin" && !noOpen {
		_ = exec.Command("open", url).Start()
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	<-sig
	return nil
}

// quickCapture: kısayol → bölge seçimi → pencere öne gelir, yeni bulgu formu görselle açılır.
// İptalde (Esc) hiçbir şey olmaz; diğer hatalar pencerede gösterilir.
func quickCapture(srv *web.Server, front func(js string)) {
	data, err := srv.Capture()
	if errors.Is(err, capture.ErrCancelled) {
		return
	}
	if err != nil {
		front("window.evidenceToast && evidenceToast(" + jsString(err.Error()) + ", true)")
		return
	}
	id := srv.AddPending(data)
	front("window.evidenceQuickCapture && evidenceQuickCapture(" + jsString(id) + ")")
}
