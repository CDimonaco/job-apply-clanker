package server

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/cdimonaco/job-apply-clanker/internal/server/web"
)

func notImplemented(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func (s *Server) writeHTML(w http.ResponseWriter, name string, data any) {
	body, err := render(s.tmpl, name, data)
	if err != nil {
		s.log.Error("render failed", "template", name, "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(body)
}

func (s *Server) handlePage(w http.ResponseWriter, _ *http.Request) {
	data, err := loadRows(s.ws, s.log)
	if err != nil {
		s.log.Error("listing jobs failed", "error", err)
		http.Error(w, "cannot read the jobs folder", http.StatusInternalServerError)
		return
	}
	s.writeHTML(w, "layout", data)
}

func (s *Server) handleRows(w http.ResponseWriter, _ *http.Request) {
	data, err := loadRows(s.ws, s.log)
	if err != nil {
		s.log.Error("listing jobs failed", "error", err)
		http.Error(w, "cannot read the jobs folder", http.StatusInternalServerError)
		return
	}
	s.writeHTML(w, "tbody", data)
}

func staticHandler() (http.Handler, error) {
	sub, err := fs.Sub(web.FS, "static")
	if err != nil {
		return nil, err
	}
	files := http.StripPrefix("/static/", http.FileServerFS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		files.ServeHTTP(w, r)
	}), nil
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) { notImplemented(w, r) }
