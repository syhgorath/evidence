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
	"io"
	"io/fs"
	"net"
	"net/http"
	"strconv"
	"strings"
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
	Clip    func() ([]byte, error)

	Version string
	// İzin kancaları (pencereli uygulama doldurur; boşsa izin durumu "unknown", istek/yeniden başlatma yok).
	PermissionStatus  func() string // "granted" | "denied" | "unknown"
	RequestPermission func()        // sistem istemi; izin yoksa Ayarlar'ı açar
	Relaunch          func() error  // uygulamayı yeniden başlatır (izin yeniden başlatmada geçerli olur)

	mu          sync.Mutex
	openToken   string // tek kullanımlık
	session     string
	host        string // 127.0.0.1:port
	snapping    sync.Mutex
	hotkey      string // ⌃⌥E (boşsa kapalı)
	hotkeyErr   string
	pending     map[string][]byte // kısayolla yakalanıp arayüzün alacağı görseller (tek kullanımlık)
	pendingKeys []string
}

// SetHotkey: arayüzde gösterilecek kısayol etiketi ya da neden çalışmadığı.
func (s *Server) SetHotkey(label, errMsg string) {
	s.mu.Lock()
	s.hotkey, s.hotkeyErr = label, errMsg
	s.mu.Unlock()
}

const maxPending = 5

// AddPending: görseli bekletir, arayüzün bir kez alabileceği kimliği döner. En eski taşan silinir.
func (s *Server) AddPending(data []byte) string {
	id := randHex(8)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending == nil {
		s.pending = map[string][]byte{}
	}
	s.pending[id] = data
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
	return &Server{Store: st, Capture: capture.Region, Clip: capture.Clipboard, openToken: randHex(16), session: randHex(32)}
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
	case errors.Is(err, store.ErrNotFound):
		code = http.StatusNotFound
	case errors.Is(err, store.ErrBadInput), errors.Is(err, store.ErrBadProject):
		code = http.StatusBadRequest
	case errors.Is(err, capture.ErrCancelled):
		code = http.StatusConflict
	}
	writeJSON(w, code, map[string]string{"error": err.Error()})
}

type projectInfo struct {
	Name   string `json:"name"`
	Active int    `json:"active"`
	Fixed  int    `json:"fixed"`
	Total  int    `json:"total"`
}

func (s *Server) projects(w http.ResponseWriter, r *http.Request) {
	names, err := s.Store.Projects()
	if err != nil {
		writeErr(w, err)
		return
	}
	out := []projectInfo{}
	for _, n := range names {
		all, _ := s.Store.List(n)
		pi := projectInfo{Name: n, Total: len(all)}
		for _, f := range all {
			switch f.Status {
			case store.StatusOpen, store.StatusInProgress:
				pi.Active++
			case store.StatusFixed:
				pi.Fixed++
			}
		}
		out = append(out, pi)
	}
	writeJSON(w, http.StatusOK, out)
}

func statusFilter(f string) ([]string, error) {
	switch f {
	case "", "active":
		return []string{store.StatusOpen, store.StatusInProgress}, nil
	case "all":
		return nil, nil
	}
	if !store.ValidStatus(f) {
		return nil, store.ErrBadInput
	}
	return []string{f}, nil
}

func (s *Server) findings(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	sts, err := statusFilter(q.Get("status"))
	if err != nil {
		writeErr(w, err)
		return
	}
	list, err := s.Store.List(q.Get("project"), sts...)
	if err != nil {
		writeErr(w, err)
		return
	}
	out := []*store.Finding{}
	for _, f := range list {
		if store.Match(f, q.Get("q")) {
			out = append(out, f)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) lookup(r *http.Request) (*store.Finding, error) {
	q := r.URL.Query()
	id, err := strconv.Atoi(q.Get("id"))
	if err != nil {
		return nil, store.ErrNotFound
	}
	return s.Store.Get(q.Get("project"), id)
}

func (s *Server) finding(w http.ResponseWriter, r *http.Request) {
	f, err := s.lookup(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) image(w http.ResponseWriter, r *http.Request) {
	f, err := s.lookup(r)
	if err != nil {
		writeErr(w, err)
		return
	}
	b, err := s.Store.ReadImage(f, r.URL.Query().Get("name"))
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", http.DetectContentType(b))
	w.Header().Set("Cache-Control", "private, max-age=3600")
	_, _ = w.Write(b)
}

// readImages: çok parçalı formdaki "images" (ya da verilen alan) dosyaları.
func readImages(r *http.Request, field string) ([]store.Image, error) {
	var out []store.Image
	for _, fh := range r.MultipartForm.File[field] {
		f, err := fh.Open()
		if err != nil {
			return nil, err
		}
		b, err := io.ReadAll(io.LimitReader(f, 21<<20))
		f.Close()
		if err != nil {
			return nil, err
		}
		out = append(out, store.Image{Data: b})
	}
	return out, nil
}

func parseMultipart(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, 120<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		return store.ErrBadInput
	}
	return nil
}

type ref struct {
	Project string `json:"project"`
	ID      int    `json:"id"`
	Name    string `json:"name,omitempty"`
}

func decodeJSON(r *http.Request, v any) error {
	if err := json.NewDecoder(io.LimitReader(r.Body, 256<<10)).Decode(v); err != nil {
		return store.ErrBadInput
	}
	return nil
}

func (s *Server) edit(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ref
		Title       *string           `json:"title"`
		Description *string           `json:"description"`
		Expected    *string           `json:"expected"`
		Steps       *string           `json:"steps"`
		Context     map[string]string `json:"context"`
		SetContext  bool              `json:"set_context"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	f, err := s.Store.Edit(in.Project, in.ID, store.ByUser, store.Patch{
		Title: in.Title, Description: in.Description, Expected: in.Expected, Steps: in.Steps,
		Context: in.Context, SetContext: in.SetContext,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func formRef(r *http.Request) (string, int) {
	id, _ := strconv.Atoi(r.FormValue("id"))
	return r.FormValue("project"), id
}

func (s *Server) addImages(w http.ResponseWriter, r *http.Request) {
	if err := parseMultipart(w, r); err != nil {
		writeErr(w, err)
		return
	}
	defer r.MultipartForm.RemoveAll()
	imgs, err := readImages(r, "images")
	if err != nil {
		writeErr(w, err)
		return
	}
	project, id := formRef(r)
	f, err := s.Store.AddImages(project, id, store.ByUser, imgs)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) removeImage(w http.ResponseWriter, r *http.Request) {
	var in ref
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	f, err := s.Store.RemoveImage(in.Project, in.ID, store.ByUser, in.Name)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) replaceImage(w http.ResponseWriter, r *http.Request) {
	if err := parseMultipart(w, r); err != nil {
		writeErr(w, err)
		return
	}
	defer r.MultipartForm.RemoveAll()
	imgs, err := readImages(r, "image")
	if err != nil {
		writeErr(w, err)
		return
	}
	if len(imgs) != 1 {
		writeErr(w, store.ErrBadInput)
		return
	}
	project, id := formRef(r)
	f, err := s.Store.ReplaceImage(project, id, store.ByUser, r.FormValue("name"), imgs[0], r.FormValue("reason"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) deleteFinding(w http.ResponseWriter, r *http.Request) {
	var in ref
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.Store.Delete(in.Project, in.ID); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "çöpe taşındı"})
}

func (s *Server) trash(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.Trash()
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) restore(w http.ResponseWriter, r *http.Request) {
	var in ref
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	f, err := s.Store.Restore(in.Project, in.ID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

// purge: {"project","id"} tek bulguyu, {"all":true} tüm çöpü kalıcı siler.
func (s *Server) purge(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ref
		All bool `json:"all"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	if in.All {
		n, err := s.Store.PurgeAll()
		if err != nil {
			writeErr(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]int{"purged": n})
		return
	}
	if err := s.Store.Purge(in.Project, in.ID); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"purged": 1})
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	if err := parseMultipart(w, r); err != nil {
		writeErr(w, err)
		return
	}
	defer r.MultipartForm.RemoveAll()
	in := store.New{
		Title:       r.FormValue("title"),
		Description: r.FormValue("description"),
		Expected:    r.FormValue("expected"),
		Steps:       r.FormValue("steps"),
		Source:      store.ByUser,
	}
	if c := r.FormValue("context"); c != "" {
		if err := json.Unmarshal([]byte(c), &in.Context); err != nil {
			writeErr(w, store.ErrBadInput)
			return
		}
	}
	imgs, err := readImages(r, "images")
	if err != nil {
		writeErr(w, err)
		return
	}
	in.Images = imgs
	f, err := s.Store.Create(strings.TrimSpace(r.FormValue("project")), in)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, f)
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Project string `json:"project"`
		ID      int    `json:"id"`
		Status  string `json:"status"`
		Note    string `json:"note"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in); err != nil {
		writeErr(w, store.ErrBadInput)
		return
	}
	f, err := s.Store.Update(in.Project, in.ID, store.ByUser, in.Status, in.Note)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) sendImage(w http.ResponseWriter, get func() ([]byte, error)) {
	if !s.snapping.TryLock() {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "başka bir yakalama sürüyor"})
		return
	}
	defer s.snapping.Unlock()
	b, err := get()
	if err != nil {
		writeErr(w, err)
		return
	}
	w.Header().Set("Content-Type", http.DetectContentType(b))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b)
}

func (s *Server) snap(w http.ResponseWriter, r *http.Request) { s.sendImage(w, s.Capture) }
func (s *Server) clip(w http.ResponseWriter, r *http.Request) { s.sendImage(w, s.Clip) }

func (s *Server) info(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]string{"version": s.Version, "hotkey": s.hotkey, "hotkeyError": s.hotkeyErr})
}

// takePending: bekleyen görseli verir ve siler (POST: bir kez alınır).
func (s *Server) takePending(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	s.mu.Lock()
	data, ok := s.pending[id]
	if ok {
		delete(s.pending, id)
		for i, k := range s.pendingKeys {
			if k == id {
				s.pendingKeys = append(s.pendingKeys[:i], s.pendingKeys[i+1:]...)
				break
			}
		}
	}
	s.mu.Unlock()
	if !ok {
		writeErr(w, store.ErrNotFound)
		return
	}
	w.Header().Set("Content-Type", http.DetectContentType(data))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func (s *Server) permission(w http.ResponseWriter, r *http.Request) {
	st := "unknown"
	if s.PermissionStatus != nil {
		st = s.PermissionStatus()
	}
	writeJSON(w, http.StatusOK, map[string]any{"screen": st, "canRequest": s.RequestPermission != nil, "canRelaunch": s.Relaunch != nil})
}

func (s *Server) permissionRequest(w http.ResponseWriter, r *http.Request) {
	if s.RequestPermission == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "izin isteği yalnız Evidence.app içinde"})
		return
	}
	s.RequestPermission()
	s.permission(w, r)
}

func (s *Server) relaunch(w http.ResponseWriter, r *http.Request) {
	if s.Relaunch == nil {
		writeJSON(w, http.StatusNotImplemented, map[string]string{"error": "yeniden başlatma yalnız Evidence.app içinde"})
		return
	}
	if err := s.Relaunch(); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "yeniden başlatılıyor"})
}
