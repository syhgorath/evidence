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
	WatchHotkey    *hotkeySpec                 // izleme kısayolu (⌃⌥R)
	OnWatch        func(front func(js string)) // kısayol ya da menü "İzle…"; goroutine'de çağrılır
	// OnReady: pencere kuruldu; dispatch ana iş parçacığında çalıştırır, capture kısayolun çağırdığı işlevdir
	// (ayarlarda kısayol değişince yeniden kaydetmek için), front uygulamayı öne getirip arayüzde js çalıştırır.
	OnReady func(dispatch func(func()), capture func(), front func(js string))
}

func jsString(s string) string { b, _ := json.Marshal(s); return string(b) }

// screenSettingsURL: Sistem Ayarları › Gizlilik ve Güvenlik › Ekran ve Sistem Ses Kaydı.
const screenSettingsURL = "x-apple.systempreferences:com.apple.preference.security?Privacy_ScreenCapture"

// accessibilitySettingsURL: Gizlilik ve Güvenlik › Erişilebilirlik (x-ray'in arayüz öğeleri için).
const accessibilitySettingsURL = "x-apple.systempreferences:com.apple.preference.security?Privacy_Accessibility"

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
		defer writeAPIInfo(st.Root, srv)() // adaptörler (ör. KeyLab) Evidence'ı buradan bulur
		runWindow(url, "Evidence", windowSetup(srv, st))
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

// windowSetup: pencereli uygulamanın kancaları: kısayol, hızlı kayıt, izin, ayarlar, menü çubuğu sayıları.
func windowSetup(srv *web.Server, st *store.Store) windowHooks {
	var dispatch func(func()) // OnReady'de (Run'dan önce, ilk kısayoldan önce) atanır
	hk := &hotkeyState{}
	hooks := windowHooks{
		OnCapture: func(front func(string)) { quickCapture(srv, front, dispatch) },
		OnWatch:   func(front func(string)) { watchFlow(srv, front, dispatch) },
	}
	if ws, err := parseHotkey(defaultWatchHotkey); err == nil {
		hooks.WatchHotkey = &ws
	}
	setting := hotkeySetting(st.Root)
	spec, err := parseHotkey(setting)
	switch {
	case errors.Is(err, errHotkeyOff):
		hk.set("off", "", "")
		srv.SetHotkey("", "")
	case err != nil:
		hk.set(setting, "", "kısayol ayarı geçersiz: "+err.Error())
		srv.SetHotkey("", "kısayol ayarı geçersiz: "+err.Error())
	default:
		hooks.Hotkey = &spec
		hooks.OnHotkeyResult = func(err error) {
			if err != nil {
				hk.set(setting, "", err.Error())
				srv.SetHotkey("", err.Error())
			} else {
				hk.set(setting, spec.Label, "")
				srv.SetHotkey(spec.Label, "")
			}
		}
	}
	hooks.OnReady = func(d func(func()), capture func(), front func(string)) {
		dispatch = d
		wirePermission(srv, d)
		wireSettings(srv, st, hk, d, capture)
		srv.Ingest = func(req web.IngestRequest, img []byte) { ingestFlow(srv, req, img, d, front) }
		srv.PickFolder = func() (string, bool) { p := onMain(d, pickFolder); return p.path, p.ok }
		srv.WatchFinish = watchFinishQuiet // izleme yokken etkisiz
		go statusLoop(st, d)
	}
	return hooks
}

// wirePermission: arayüzün izin kartı için denetim, istek ve yeniden başlatma.
func wirePermission(srv *web.Server, dispatch func(func())) {
	srv.PermissionStatus = screenPermission
	srv.AccessibilityStatus = func() string { return accessibilityPermission(false) }
	srv.RequestAccessibility = func() {
		accessibilityPermission(true) // ilk seferde sistem istemi; ayarlar izin varken de açılır (uygulama eklemek için)
		_ = exec.Command("/usr/bin/open", accessibilitySettingsURL).Start()
	}
	// "Ekrandan seç": bölge seçimi + x-ray; pencere açıktı, seçimden sonra (vazgeçilse de) geri gelir.
	srv.CaptureX = func() ([]byte, *store.XRay, error) {
		defer dispatch(restoreWindows)
		return captureWithXRay(dispatch)
	}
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
// İzin yoksa seçim başlatılmaz, pencere izin kartıyla açılır. İptalde (Esc) pencere eski haline döner.
func quickCapture(srv *web.Server, front func(js string), dispatch func(func())) {
	if screenPermission() == "denied" {
		front("window.evidenceNeedPermission && evidenceNeedPermission()")
		return
	}
	if dispatch == nil {
		return // pencere kurulmadan kısayol gelmez (OnReady Run'dan önce)
	}
	// Seçimden önce: hangi uygulama öndeydi (bağlam için) ve pencere açık mıydı (sonra geri gizlenmek için).
	app := onMain(dispatch, frontmostApp)
	visible := onMain(dispatch, windowVisible)
	giveBack := giveBackFunc(dispatch)
	data, xr, err := captureWithXRay(dispatch)
	if errors.Is(err, capture.ErrCancelled) {
		giveBack()
		return
	}
	if err != nil {
		front("window.evidenceToast && evidenceToast(" + jsString(err.Error()) + ", true)")
		return
	}
	id := srv.AddPending(data, xr)
	front(quickCaptureJS(id, map[string]any{"app": app, "returnAfter": !visible}))
}

// giveBackFunc: seçimden önce çağrılır; vazgeçilince pencereyi eski haline döndüren işi verir. Evidence arkada açıksa
// (öndeki uygulama başka) penceresi yine geri gelir: seçim Evidence'ı etkinleştirmediği için öne geçmez.
func giveBackFunc(dispatch func(func())) func() {
	if onMain(dispatch, windowOnScreen) {
		return func() { dispatch(restoreWindows) }
	}
	return func() { dispatch(hideApp) }
}

// quickCaptureJS: arayüzde bekleyen yakalamayla yeni bulgu formunu açan çağrı.
func quickCaptureJS(id string, opts map[string]any) string {
	b, _ := json.Marshal(opts)
	return "window.evidenceQuickCapture && evidenceQuickCapture(" + jsString(id) + ", " + string(b) + ")"
}

// pickedFolder: yerel klasör seçicinin sonucu.
type pickedFolder struct {
	path string
	ok   bool
}
