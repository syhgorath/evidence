package web

// Adaptör alımı: başka bir uygulama (ör. KeyLab) kendi içinden topladığı bağlamı Evidence'a gönderir.
// Oturum çerezi değil, ayrı bir anahtar kullanılır (Authorization: Bearer <anahtar>); anahtar ve adres Evidence
// açıkken <depo kökü>/api.json'a (0600) yazılır, yalnız kullanıcı okuyabilir. Varsayılan akış: Evidence bölge
// seçiciyi açar, dışarıdan x-ray'i adaptörün bölümleriyle birleştirir ve yeni bulgu formunu açar; kayıt yine
// kullanıcının onayıyla olur. "direct": true doğrudan kaydeder (otomasyon için).

import (
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"evidence/internal/store"
)

// IngestRequest: adaptörün gönderdiği kayıt.
type IngestRequest struct {
	Project string            `json:"project"`
	Source  string            `json:"source"`  // adaptör adı, ör. "keylab"
	Capture string            `json:"capture"` // "region" (varsayılan: Evidence bölge seçtirir) | "none"
	Title   string            `json:"title,omitempty"`
	Context map[string]string `json:"context,omitempty"` // ekran, sürüm… (formun bağlam alanına)
	XRay    *store.XRay       `json:"xray,omitempty"`    // genellikle yalnız extra bölümleri (konsol, istekler…)
	Image   string            `json:"image,omitempty"`   // base64 PNG/JPEG (capture "none" iken)
	Direct  bool              `json:"direct,omitempty"`  // formu açmadan doğrudan kaydet
}

// IngestInfo: adaptörlerin bağlanacağı adres ve anahtar (api.json'a yazılır).
func (s *Server) IngestInfo() (url, token string) { return "http://" + s.host, s.ingestToken }

func (s *Server) ingestAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tok := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if s.ingestToken == "" || subtle.ConstantTimeCompare([]byte(tok), []byte(s.ingestToken)) != 1 {
			http.Error(w, "anahtar yok ya da geçersiz", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}

// ingest: isteği doğrular; direct ise kaydeder, değilse Ingest kancasına (pencereli uygulama) verir ve hemen döner.
func (s *Server) ingest(w http.ResponseWriter, r *http.Request) {
	var in IngestRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 30<<20)).Decode(&in); err != nil {
		writeErr(w, store.ErrBadInput)
		return
	}
	if !store.ValidProject(in.Project) {
		writeErr(w, store.ErrBadProject)
		return
	}
	xr, err := store.SanitizeXRay(in.XRay)
	if err != nil {
		writeErr(w, err)
		return
	}
	in.XRay = xr
	var img []byte
	if in.Image != "" {
		if img, err = base64.StdEncoding.DecodeString(in.Image); err != nil {
			writeErr(w, store.ErrBadInput)
			return
		}
	}
	if in.Direct {
		s.ingestDirect(w, in, img)
		return
	}
	if s.Ingest == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "form yalnız Evidence.app penceresinde açılabilir; direct: true ile doğrudan kaydedin"})
		return
	}
	go s.Ingest(in, img)
	writeJSON(w, http.StatusAccepted, map[string]string{"status": "Evidence'ta bölge seçip formu tamamlayın"})
}

func (s *Server) ingestDirect(w http.ResponseWriter, in IngestRequest, img []byte) {
	n := store.New{Title: in.Title, Context: in.Context, Source: store.ByUser, XRay: in.XRay}
	if len(img) > 0 {
		n.Images = []store.Image{{Data: img}}
	}
	f, err := s.Store.Create(in.Project, n)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"project": f.Project, "id": f.ID})
}
