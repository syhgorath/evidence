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
	"strings"
	"syscall"
	"time"

	"evidence"
	"evidence/internal/capture"
	"evidence/internal/store"
	"evidence/internal/web"
)

// windowHooks: pencere katmanına (webview) verilen kancalar.
type windowHooks struct {
	Hotkey         *hotkeySpec
	OnCapture      func(front func(js string)) // kısayol ya da menü "Bulgu yakala"; goroutine'de çağrılır
	OnHotkeyResult func(err error)             // kısayol kayıt sonucu (nil: başarılı)
	OnReady        func(dispatch func(func())) // pencere kuruldu; dispatch ana iş parçacığında çalıştırır
}

func jsString(s string) string { b, _ := json.Marshal(s); return string(b) }

// screenSettingsURL: Sistem Ayarları › Gizlilik ve Güvenlik › Ekran ve Sistem Ses Kaydı.
const screenSettingsURL = "x-apple.systempreferences:com.apple.preference.security?Privacy_ScreenCapture"

// runUI: yerel arayüz sunucusunu başlatır; gömülü pencere varsa onu açar (çıkışta döner),
// yoksa adresi varsayılan tarayıcıda açar ve Ctrl+C'ye kadar çalışır.
func runUI(browser, noOpen bool, out io.Writer) error {
	st, err := openStore()
	if err != nil {
		return err
	}
	srv := web.New(st)
	srv.Version = evidence.Build().String()
	ln, url, err := srv.Listen()
	if err != nil {
		return err
	}
	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = hs.Serve(ln) }()
	defer hs.Close()

	if windowSupported() && !browser {
		hooks := windowHooks{OnCapture: func(front func(string)) { quickCapture(srv, front) }}
		spec, err := parseHotkey(hotkeySetting(st.Root))
		switch {
		case errors.Is(err, errHotkeyOff):
			srv.SetHotkey("", "")
		case err != nil:
			srv.SetHotkey("", "kısayol ayarı geçersiz: "+err.Error())
		default:
			hooks.Hotkey = &spec
			hooks.OnHotkeyResult = func(err error) {
				if err != nil {
					srv.SetHotkey("", err.Error())
				} else {
					srv.SetHotkey(spec.Label, "")
				}
			}
		}
		hooks.OnReady = func(dispatch func(func())) {
			wirePermission(srv, dispatch)
			go statusLoop(st, dispatch)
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

// wirePermission: arayüzün izin kartı için denetim, istek ve yeniden başlatma.
func wirePermission(srv *web.Server, dispatch func(func())) {
	srv.PermissionStatus = screenPermission
	srv.RequestPermission = func() {
		done := make(chan bool, 1)
		dispatch(func() { done <- requestScreenPermission() })
		if granted := <-done; !granted {
			_ = exec.Command("/usr/bin/open", screenSettingsURL).Start()
		}
	}
	if bundle := appBundle(); bundle != "" {
		srv.Relaunch = func() error { return relaunch(bundle, dispatch) }
	}
}

// appBundle: .app içinden çalışılıyorsa paket yolu, değilse boş.
func appBundle() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if i := strings.Index(exe, ".app/Contents/MacOS/"); i >= 0 {
		return exe[:i+len(".app")]
	}
	return ""
}

// relaunch: kısa bir gecikmeyle paketi yeniden açan ayrık bir süreç başlatır, sonra uygulamadan çıkar.
// macOS ekran kaydı iznini yalnız yeniden başlatmada uygular.
func relaunch(bundle string, dispatch func(func())) error {
	cmd := exec.Command("/bin/sh", "-c", `sleep 1; exec /usr/bin/open "$1"`, "sh", bundle)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Process.Release()
	dispatch(terminateApp)
	return nil
}

// statusLoop: menü çubuğundaki onay bekleyen/aktif sayılarını tazeler.
func statusLoop(st *store.Store, dispatch func(func())) {
	last := [2]int{-1, -1}
	for {
		fixed, active := 0, 0
		projects, _ := st.Projects()
		for _, p := range projects {
			list, _ := st.List(p, store.StatusFixed, store.StatusOpen, store.StatusInProgress)
			for _, f := range list {
				if f.Status == store.StatusFixed {
					fixed++
				} else {
					active++
				}
			}
		}
		if cur := [2]int{fixed, active}; cur != last {
			last = cur
			dispatch(func() { setStatus(fixed, active) })
		}
		time.Sleep(5 * time.Second)
	}
}

// quickCapture: kısayol/menü → bölge seçimi → pencere öne gelir, yeni bulgu formu görselle açılır.
// İzin yoksa seçim başlatılmaz, pencere izin kartıyla açılır. İptalde (Esc) hiçbir şey olmaz.
func quickCapture(srv *web.Server, front func(js string)) {
	if screenPermission() == "denied" {
		front("window.evidenceNeedPermission && evidenceNeedPermission()")
		return
	}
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
