package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/server/web"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

func (s *Server) writeHTML(w http.ResponseWriter, name string, data any) {
	s.writeHTMLStatus(w, http.StatusOK, name, data)
}

func (s *Server) writeHTMLStatus(w http.ResponseWriter, code int, name string, data any) {
	body, err := render(s.tmpl, name, data)
	if err != nil {
		s.log.Error("render failed", "template", name, "error", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_, _ = w.Write(body)
}

func (s *Server) handlePage(w http.ResponseWriter, _ *http.Request) {
	data, err := loadRows(s.ws, s.log)
	data.Listener = s.listener()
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

// jobFor builds the view of one job and the status code its page answers with.
func (s *Server) jobFor(id string) (jobView, int) {
	j, body, err := s.ws.ReadJob(id)
	switch {
	case errors.Is(err, workspace.ErrJobNotFound):
		return jobView{ID: id, Notice: "No job with this id"}, http.StatusNotFound
	case err != nil:
		s.log.Warn("job file cannot be read", "id", id, "error", err)
		return jobView{ID: id, Notice: "This job file cannot be read. Run clanker validate to see why."}, http.StatusInternalServerError
	}
	files, state := applicationFiles(s.ws, s.log, id)
	v := newJobView(j, body, files, state)
	v.Listener = s.listener()
	return v, http.StatusOK
}

func (s *Server) handleJob(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !job.ValidID(id) {
		http.Error(w, "invalid job id", http.StatusBadRequest)
		return
	}
	v, code := s.jobFor(id)
	s.writeHTMLStatus(w, code, "layout", pageData{Job: &v})
}

func (s *Server) handleJobView(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !job.ValidID(id) {
		http.Error(w, "invalid job id", http.StatusBadRequest)
		return
	}
	v, code := s.jobFor(id)
	if code != http.StatusOK {
		http.Error(w, v.Notice, code)
		return
	}
	s.writeHTML(w, "job-view", v)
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

const (
	maxNote       = 500
	maxStatusBody = 8 << 10
)

var spaces = regexp.MustCompile(`[\t\n\v\f\r ]+`)

// normalizeNote must stay equal to normalizeNote in static/js/note.js.
func normalizeNote(note string) string {
	return strings.TrimSpace(spaces.ReplaceAllString(note, " "))
}

type statusRequest struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

func writeJSONError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !job.ValidID(id) {
		writeJSONError(w, http.StatusBadRequest, "invalid job id")
		return
	}
	var req statusRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxStatusBody)).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "the request body is not valid JSON")
		return
	}
	status := job.Status(req.Status)
	if !status.Valid() {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unknown status %q (want one of %s)", req.Status, job.StatusNames()))
		return
	}
	note := normalizeNote(req.Note)
	if n := utf8.RuneCountInString(note); n > maxNote {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("the note is %d characters; the limit is %d", n, maxNote))
		return
	}
	if status == job.Discarded && note == "" {
		writeJSONError(w, http.StatusBadRequest, "a reason is required to discard a job")
		return
	}
	now := s.now()
	j, err := s.ws.UpdateJobEmit(id, func(j *job.Job) (*workspace.Event, error) {
		if j.Status == status {
			return nil, job.SameStatusError{Status: status}
		}
		ev := &workspace.Event{
			At:   now.UTC().Format(time.RFC3339),
			Type: workspace.StatusChanged,
			Job:  id,
			From: string(j.Status),
			To:   string(status),
			Note: note,
		}
		j.Append(job.DateOf(now), status, note)
		return ev, nil
	})
	var same job.SameStatusError
	switch {
	case errors.Is(err, workspace.ErrJobNotFound):
		writeJSONError(w, http.StatusNotFound, "job not found")
	case errors.As(err, &same):
		writeJSONError(w, http.StatusConflict, err.Error())
	case err != nil:
		s.log.Error("status change failed", "id", id, "error", err)
		writeJSONError(w, http.StatusInternalServerError, "the job could not be updated")
	default:
		s.writeHTML(w, "row", newRowView(j))
	}
}
