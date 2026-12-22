package main

// Adaptör alımı (pencereli uygulama): bölge seçimi + dışarıdan x-ray, adaptörün içeriden bağlamıyla birleşir,
// yeni bulgu formu proje/başlık/bağlam dolu açılır. api.json, adaptörlerin Evidence'ı bulması içindir.

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"evidence"
	"evidence/internal/capture"
	"evidence/internal/store"
	"evidence/internal/web"
)

// apiInfo: <depo kökü>/api.json — adaptörler adres ve anahtarı buradan okur (0600, yalnız kullanıcı).
type apiInfo struct {
	URL     string `json:"url"`
	Token   string `json:"token"`
	PID     int    `json:"pid"`
	Version string `json:"version"`
}

// writeAPIInfo: api.json'u yazar; dönen işlev siler (uygulama kapanırken).
func writeAPIInfo(root string, srv *web.Server) func() {
	url, tok := srv.IngestInfo()
	b, _ := json.MarshalIndent(apiInfo{URL: url, Token: tok, PID: os.Getpid(), Version: evidence.Build().String()}, "", "  ")
	p := filepath.Join(root, "api.json")
	tmp := p + ".tmp"
	if os.WriteFile(tmp, append(b, '\n'), 0o600) != nil || os.Rename(tmp, p) != nil {
		return func() {}
	}
	return func() { os.Remove(p) }
}

// ingestFlow: adaptör isteğini işler (goroutine'de). Vazgeçilirse pencere eski haline döner.
func ingestFlow(srv *web.Server, req web.IngestRequest, img []byte, dispatch func(func()), front func(string)) {
	visible := onMain(dispatch, windowVisible)
	var outside *store.XRay
	if req.Capture != "none" {
		data, x, err := captureWithXRay(dispatch)
		if errors.Is(err, capture.ErrCancelled) {
			if visible {
				dispatch(restoreWindows)
			} else {
				dispatch(hideApp)
			}
			return
		}
		if err != nil {
			front("window.evidenceToast && evidenceToast(" + jsString(err.Error()) + ", true)")
			return
		}
		img, outside = data, x
	}
	id := srv.AddPending(img, mergeXRay(outside, req.XRay, req.Source))
	opts, _ := json.Marshal(map[string]any{
		"project": req.Project, "title": req.Title, "context": req.Context, "returnAfter": !visible,
	})
	front("window.evidenceQuickCapture && evidenceQuickCapture(" + jsString(id) + ", " + string(opts) + ")")
}

// mergeXRay: dışarıdan x-ray (uygulama, pencere, öğeler, OCR) ile adaptörün içeriden bağlamını birleştirir.
// Uygulama bilgisi dışarıdan, sayfa adresi ve ek bölümler adaptörden önceliklidir (adaptör gerçek ekranı bilir).
func mergeXRay(outside, inside *store.XRay, source string) *store.XRay {
	if outside == nil && inside == nil {
		return nil
	}
	out := &store.XRay{}
	if outside != nil {
		*out = *outside
	}
	if inside != nil {
		if out.App == nil {
			out.App = inside.App
		}
		if inside.URL != "" {
			out.URL = inside.URL
		}
		if out.Window == "" {
			out.Window = inside.Window
		}
		out.Elements = append(out.Elements, inside.Elements...)
		out.Extra = append(out.Extra, inside.Extra...)
	}
	switch {
	case outside != nil && source != "":
		out.Source = outside.Source + "+" + source
	case source != "":
		out.Source = source
	}
	return out
}
