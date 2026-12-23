// Package web: masaüstü arayüzünün yerel HTTP sunucusu.
// Yalnız 127.0.0.1'e bağlanır. İlk açılış adresindeki tek kullanımlık jeton oturum çerezine çevrilir;
// API çerez olmadan, yanlış Host başlığıyla (DNS rebinding) ya da başka kökenden gelen yazma isteğiyle çalışmaz.
package web

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"net"
	"net/http"
	"sync"

	"evidence/internal/capture"
	"evidence/internal/store"
)

//go:embed assets
var assets embed.FS

const cookieName = "evidence_session"

// Server: arayüz sunucusu.
type Server struct {
	Store *store.Store
	// Capture/Clip: test için değiştirilebilir.
	Capture func() ([]byte, error)
	// CaptureX: pencereli uygulamada bölge seçimi + x-ray (doluysa "Ekrandan seç" bunu kullanır).
	CaptureX func() ([]byte, *store.XRay, error)
	// Erişilebilirlik izni (x-ray'in arayüz öğeleri için; pencereli uygulama doldurur).
	AccessibilityStatus  func() string
	RequestAccessibility func()
	Clip                 func() ([]byte, error)

	Version string
	// İzin kancaları (pencereli uygulama doldurur; boşsa izin durumu "unknown", istek/yeniden başlatma yok).
	PermissionStatus  func() string // "granted" | "denied" | "unknown"
	RequestPermission func()        // sistem istemi; izin yoksa Ayarlar'ı açar
	Relaunch          func() error  // uygulamayı yeniden başlatır (izin yeniden başlatmada geçerli olur)
	// Ayar kancaları (pencereli uygulama doldurur).
	GetSettings  func() Settings
	SaveHotkey   func(spec string) (label string, err error)
	SetLoginItem func(on bool) error
	HideWindow   func()                // hızlı kayıttan sonra: pencereyi gizle, odak önceki uygulamaya dönsün
	PickFolder   func() (string, bool) // yerel klasör seçme penceresi (pencereli uygulama); false: vazgeçildi
	WatchFinish  func()                // izleme sürerken: Detay formunda Tamam → izlemeyi sessizce bitir
	// Ingest: adaptör isteği (pencereli uygulama doldurur): bölge seçimi + x-ray birleştirme + form.
	Ingest      func(req IngestRequest, image []byte)
	ingestToken string

	mu          sync.Mutex
	openToken   string // tek kullanımlık
	session     string
	host        string // 127.0.0.1:port
	snapping    sync.Mutex
	hotkey      string // ⌃⌥E (boşsa kapalı)
	hotkeyErr   string
	pending     map[string]pendingCapture // kısayolla yakalanıp arayüzün alacağı görseller (tek kullanımlık)
	pendingKeys []string
}

// SetHotkey: arayüzde gösterilecek kısayol etiketi ya da neden çalışmadığı.
func (s *Server) SetHotkey(label, errMsg string) {
	s.mu.Lock()
	s.hotkey, s.hotkeyErr = label, errMsg
	s.mu.Unlock()
}

const maxPending = 5

// pendingCapture: yakalanan görseller (izleme modunda birden çok kare) ve (varsa) x-ray'i.
type pendingCapture struct {
	shots [][]byte
	xray  *store.XRay
}

// AddPending: görseli (ve x-ray'i) bekletir, arayüzün bir kez alabileceği kimliği döner. En eski taşan silinir.
func (s *Server) AddPending(data []byte, xray *store.XRay) string {
	var shots [][]byte
	if len(data) > 0 {
		shots = [][]byte{data}
	}
	return s.AddPendingShots(shots, xray)
}

// AddPendingShots: izleme modu: kareler (zaman sırasıyla; zaman çizgisindeki görsel numaraları bunlara) ve x-ray.
func (s *Server) AddPendingShots(shots [][]byte, xray *store.XRay) string {
	id := randHex(8)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending == nil {
		s.pending = map[string]pendingCapture{}
	}
	s.pending[id] = pendingCapture{shots, xray}
	s.pendingKeys = append(s.pendingKeys, id)
	for len(s.pendingKeys) > maxPending {
		delete(s.pending, s.pendingKeys[0])
		s.pendingKeys = s.pendingKeys[1:]
	}
	return id
}

func randHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// New: sunucu ve tek kullanımlık açılış jetonu.
func New(st *store.Store) *Server {
	return &Server{Store: st, Capture: capture.Region, Clip: capture.Clipboard, openToken: randHex(16), session: randHex(32), ingestToken: randHex(32)}
}

// Listen: 127.0.0.1'de boş bir portta dinler, açılış adresini döner.
func (s *Server) Listen() (net.Listener, string, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, "", err
	}
	s.host = ln.Addr().String()
	return ln, "http://" + s.host + "/open?t=" + s.openToken, nil
}

// Handler: tüm yollar.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	static, _ := fs.Sub(assets, "assets")
	files := http.FileServer(http.FS(static))
	mux.HandleFunc("GET /open", s.open)
	mux.Handle("GET /", s.auth(files))
	mux.Handle("GET /api/projects", s.auth(http.HandlerFunc(s.projects)))
	mux.Handle("GET /api/project", s.auth(http.HandlerFunc(s.projectInfo)))
	mux.Handle("GET /api/project/probe", s.auth(http.HandlerFunc(s.projectProbe)))
	mux.Handle("POST /api/project/create", s.auth(http.HandlerFunc(s.projectCreate)))
	mux.Handle("POST /api/watch/finish", s.auth(http.HandlerFunc(s.watchFinish)))
	mux.Handle("POST /api/pick-folder", s.auth(http.HandlerFunc(s.pickFolder)))
	mux.Handle("POST /api/project/repo", s.auth(http.HandlerFunc(s.projectRepo)))
	mux.Handle("POST /api/project/rename", s.auth(http.HandlerFunc(s.projectRename)))
	mux.Handle("GET /api/findings", s.auth(http.HandlerFunc(s.findings)))
	mux.Handle("GET /api/finding", s.auth(http.HandlerFunc(s.finding)))
	mux.Handle("GET /api/image", s.auth(http.HandlerFunc(s.image)))
	mux.Handle("POST /api/findings", s.auth(http.HandlerFunc(s.create)))
	mux.Handle("POST /api/status", s.auth(http.HandlerFunc(s.status)))
	mux.Handle("POST /api/snap", s.auth(http.HandlerFunc(s.snap)))
	mux.Handle("POST /api/clip", s.auth(http.HandlerFunc(s.clip)))
	mux.Handle("POST /api/finding/edit", s.auth(http.HandlerFunc(s.edit)))
	mux.Handle("POST /api/finding/images", s.auth(http.HandlerFunc(s.addImages)))
	mux.Handle("POST /api/finding/image/remove", s.auth(http.HandlerFunc(s.removeImage)))
	mux.Handle("POST /api/finding/image/replace", s.auth(http.HandlerFunc(s.replaceImage)))
	mux.Handle("POST /api/finding/delete", s.auth(http.HandlerFunc(s.deleteFinding)))
	mux.Handle("GET /api/trash", s.auth(http.HandlerFunc(s.trash)))
	mux.Handle("POST /api/trash/restore", s.auth(http.HandlerFunc(s.restore)))
	mux.Handle("POST /api/trash/purge", s.auth(http.HandlerFunc(s.purge)))
	mux.Handle("POST /api/finding/archive", s.auth(http.HandlerFunc(s.archive)))
	mux.Handle("POST /api/archive-closed", s.auth(http.HandlerFunc(s.archiveClosed)))
	mux.Handle("GET /api/export", s.auth(http.HandlerFunc(s.exportMarkdown)))
	mux.Handle("GET /api/prefs", s.auth(http.HandlerFunc(s.prefs)))
	mux.Handle("POST /api/prefs", s.auth(http.HandlerFunc(s.savePref)))
	mux.Handle("GET /api/lang", s.auth(http.HandlerFunc(s.lang)))
	mux.Handle("POST /api/lang", s.auth(http.HandlerFunc(s.saveLang)))
	mux.Handle("GET /api/settings", s.auth(http.HandlerFunc(s.settings)))
	mux.Handle("GET /api/mcp", s.auth(http.HandlerFunc(s.mcpConnections)))
	mux.Handle("POST /api/settings/hotkey", s.auth(http.HandlerFunc(s.saveHotkey)))
	mux.Handle("POST /api/settings/login-item", s.auth(http.HandlerFunc(s.saveLoginItem)))
	mux.Handle("POST /api/window/hide", s.auth(http.HandlerFunc(s.hideWindow)))
	mux.Handle("POST /api/ingest", s.ingestAuth(s.ingest)) // adaptörler: çerez değil anahtar (bkz. handlers_ingest.go)
	mux.Handle("GET /api/info", s.auth(http.HandlerFunc(s.info)))
	mux.Handle("GET /api/permission", s.auth(http.HandlerFunc(s.permission)))
	mux.Handle("POST /api/permission/request", s.auth(http.HandlerFunc(s.permissionRequest)))
	mux.Handle("POST /api/relaunch", s.auth(http.HandlerFunc(s.relaunch)))
	mux.Handle("POST /api/pending", s.auth(http.HandlerFunc(s.takePending)))
	return s.guard(mux)
}

// guard: Host denetimi (DNS rebinding) ve güvenlik başlıkları.
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.host != "" && r.Host != s.host {
			http.Error(w, "yanlış host", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' blob: data:; style-src 'self'; script-src 'self'; frame-ancestors 'none'")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) open(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	tok := s.openToken
	okTok := tok != "" && subtle.ConstantTimeCompare([]byte(r.URL.Query().Get("t")), []byte(tok)) == 1
	if okTok {
		s.openToken = "" // tek kullanımlık
	}
	s.mu.Unlock()
	if !okTok {
		http.Error(w, "geçersiz ya da kullanılmış açılış adresi; uygulamayı yeniden başlatın", http.StatusForbidden)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: s.session, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil || subtle.ConstantTimeCompare([]byte(c.Value), []byte(s.session)) != 1 {
			http.Error(w, "oturum yok", http.StatusUnauthorized)
			return
		}
		if r.Method != http.MethodGet {
			if o := r.Header.Get("Origin"); o != "" && o != "http://"+s.host {
				http.Error(w, "köken reddedildi", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	code := http.StatusInternalServerError
	switch {
	case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrNoProject):
		code = http.StatusNotFound
	case errors.Is(err, store.ErrBadInput), errors.Is(err, store.ErrBadProject):
		code = http.StatusBadRequest
	case errors.Is(err, capture.ErrCancelled), errors.Is(err, store.ErrProjectExists):
		code = http.StatusConflict
	}
	writeJSON(w, code, map[string]string{"error": err.Error()})
}
