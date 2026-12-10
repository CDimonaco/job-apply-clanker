package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

type applyRequest struct {
	Note string `json:"note"`
}

func (s *Server) handleApply(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !job.ValidID(id) {
		writeJSONError(w, http.StatusBadRequest, "invalid job id")
		return
	}
	var req applyRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxStatusBody)).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "the request body is not valid JSON")
		return
	}
	note := normalizeNote(req.Note)
	if n := utf8.RuneCountInString(note); n > maxNote {
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("the note is %d characters; the limit is %d", n, maxNote))
		return
	}
	now := s.now()
	j, err := s.ws.UpdateJobEmit(id, func(j *job.Job) (*workspace.Event, error) {
		if reason := job.CanRequestApply(*j); reason != "" {
			return nil, httpError{http.StatusConflict, reason}
		}
		if j.Status == job.Suggested {
			j.Append(job.DateOf(now), job.NotApplied, "accepted to apply from the UI")
		}
		if err := job.RequestApply(j, note, now); err != nil {
			return nil, httpError{http.StatusConflict, err.Error()}
		}
		return &workspace.Event{At: now.UTC().Format(time.RFC3339), Type: workspace.ApplyRequested, Job: id, Note: note}, nil
	})
	s.writeApplyResult(w, id, j, err)
}

func (s *Server) handleWithdraw(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !job.ValidID(id) {
		writeJSONError(w, http.StatusBadRequest, "invalid job id")
		return
	}
	now := s.now()
	j, err := s.ws.UpdateJobEmit(id, func(j *job.Job) (*workspace.Event, error) {
		if err := job.WithdrawApply(j); err != nil {
			return nil, httpError{http.StatusConflict, err.Error()}
		}
		return &workspace.Event{At: now.UTC().Format(time.RFC3339), Type: workspace.ApplyWithdrawn, Job: id}, nil
	})
	s.writeApplyResult(w, id, j, err)
}

func (s *Server) writeApplyResult(w http.ResponseWriter, id string, j job.Job, err error) {
	var he httpError
	switch {
	case errors.As(err, &he):
		writeJSONError(w, he.code, he.msg)
	case errors.Is(err, workspace.ErrJobNotFound):
		writeJSONError(w, http.StatusNotFound, "job not found")
	case err != nil:
		s.log.Error("apply change failed", "id", id, "error", err)
		writeJSONError(w, http.StatusInternalServerError, "the job could not be updated")
	default:
		s.writeHTML(w, "row", newRowView(j))
	}
}
