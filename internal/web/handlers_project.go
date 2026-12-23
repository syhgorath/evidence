package web

// Proje ayarları: bağlı klasör, diskteki özet, yeniden adlandırma.

import (
	"net/http"
	"os"
	"strings"

	"evidence/internal/store"
)

type projectSettings struct {
	Name  string             `json:"name"`
	Repo  string             `json:"repo"`
	Stats store.ProjectStats `json:"stats"`
	Link  string             `json:"link"` // projeyi AI'a bağlayan komut (bağlı klasör varsa)
}

func (s *Server) projectInfo(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("project")
	meta, err := s.Store.ProjectMeta(name)
	if err != nil {
		writeErr(w, err)
		return
	}
	st, err := s.Store.ProjectStats(name)
	if err != nil {
		writeErr(w, err)
		return
	}
	out := projectSettings{Name: name, Repo: meta.Repo, Stats: st}
	if meta.Repo != "" {
		out.Link = linkCommand(meta.Repo)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) projectRepo(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Project string `json:"project"`
		Repo    string `json:"repo"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.Store.SetProjectRepo(in.Project, expandHome(strings.TrimSpace(in.Repo))); err != nil {
		writeErr(w, err)
		return
	}
	s.projectInfo(w, withQuery(r, "project", in.Project))
}

func (s *Server) projectRename(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Project string `json:"project"`
		Name    string `json:"name"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	res, err := s.Store.RenameProject(in.Project, strings.TrimSpace(in.Name))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// linkCommand: bu ikiliyle "evidence link" komutu (kabukta yapıştırılabilir).
func linkCommand(repo string) string {
	bin, err := os.Executable()
	if err != nil {
		bin = "evidence"
	}
	return shellQuote(bin) + " link -repo " + shellQuote(repo)
}

func shellQuote(s string) string {
	if s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789/._-~") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// expandHome: "~/x" → ev klasörü/x (arayüzde yol yazmayı kolaylaştırır).
func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			return h + p[1:]
		}
	}
	return p
}

func withQuery(r *http.Request, k, v string) *http.Request {
	r2 := r.Clone(r.Context())
	q := r2.URL.Query()
	q.Set(k, v)
	r2.URL.RawQuery = q.Encode()
	return r2
}

// lang: arayüz dili (config.json; tarayıcı ve pencere aynı tercihi görür).
func (s *Server) lang(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"lang": s.Store.Lang()})
}

func (s *Server) saveLang(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Lang string `json:"lang"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.Store.SetLang(in.Lang); err != nil {
		writeErr(w, err)
		return
	}
	s.lang(w, r)
}

// prefs: arayüzün hatırladığı seçimler (seçili proje, süzgeçler). localStorage her açılışta değişen porta bağlı olduğu
// için kalıcı değil; bunlar config.json'da tutulur.
func (s *Server) prefs(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.Store.UIPrefs())
}

func (s *Server) savePref(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	if err := s.Store.SetUIPref(in.Key, in.Value); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// projectProbe: klasör için önerilen ad (?repo=).
func (s *Server) projectProbe(w http.ResponseWriter, r *http.Request) {
	p, err := s.Store.ProbeRepo(expandHome(strings.TrimSpace(r.URL.Query().Get("repo"))))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) projectCreate(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
		Repo string `json:"repo"`
	}
	if err := decodeJSON(r, &in); err != nil {
		writeErr(w, err)
		return
	}
	name := strings.TrimSpace(in.Name)
	if err := s.Store.CreateProject(name, expandHome(strings.TrimSpace(in.Repo))); err != nil {
		writeErr(w, err)
		return
	}
	s.projectInfo(w, withQuery(r, "project", name))
}

// pickFolder: pencereli uygulamada yerel klasör seçme penceresi; vazgeçilirse 204, tarayıcı modunda 501.
func (s *Server) pickFolder(w http.ResponseWriter, r *http.Request) {
	if s.PickFolder == nil {
		notInApp(w)
		return
	}
	p, ok := s.PickFolder()
	if !ok {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"path": p})
}

// watchFinish: Detay'dan açılan formda bulgu kaydedildi; süren izleme form açmadan biter. İzleme yoksa 204.
func (s *Server) watchFinish(w http.ResponseWriter, r *http.Request) {
	if f := s.WatchFinish; f != nil {
		f()
	}
	w.WriteHeader(http.StatusNoContent)
}
