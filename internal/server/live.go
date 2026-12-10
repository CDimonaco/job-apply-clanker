package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

const (
	coalesceWindow = 200 * time.Millisecond
	heartbeatEvery = 15 * time.Second
	listenerEvery  = 2 * time.Second
	clientBuffer   = 16
)

// hub fans messages out to the connected pages. A page whose buffer is full is
// dropped; it reconnects and resyncs with GET /rows.
type hub struct {
	mu      sync.Mutex
	clients map[chan []byte]struct{}
}

func newHub() *hub { return &hub{clients: map[chan []byte]struct{}{}} }

func (h *hub) subscribe() chan []byte {
	ch := make(chan []byte, clientBuffer)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	return ch
}

func (h *hub) unsubscribe(ch chan []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.clients[ch]; ok {
		delete(h.clients, ch)
		close(ch)
	}
}

func (h *hub) broadcast(msg []byte) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.clients {
		select {
		case ch <- msg:
		default:
			delete(h.clients, ch)
			close(ch)
		}
	}
}

type patch struct {
	Rows    map[string]string `json:"rows"`
	Removed []string          `json:"removed"`
	Skipped int               `json:"skipped"`
}

// newWatcher watches the jobs folder; New calls it so no change made after
// the server is built can be missed.
func newWatcher(ws *workspace.Workspace) (*fsnotify.Watcher, error) {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	if err := w.Add(ws.JobsPath()); err != nil {
		_ = w.Close()
		return nil, err
	}
	return w, nil
}

// jobID returns the id for a file name in jobs/ that can hold a job.
func jobID(path string) (string, bool) {
	name := filepath.Base(path)
	if strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".md") {
		return "", false
	}
	return strings.TrimSuffix(name, ".md"), true
}

// watch turns file events into patches until ctx ends: ids are collected for
// the coalesce window after the first event, then one patch goes out.
func (s *Server) watch(ctx context.Context) error {
	defer func() { _ = s.watcher.Close() }()
	unreadable := map[string]bool{}
	if ids, err := s.ws.JobIDs(); err == nil {
		for _, id := range ids {
			if _, _, err := s.ws.ReadJob(id); err != nil {
				unreadable[id] = true
			}
		}
	}
	changed := map[string]bool{}
	var fire <-chan time.Time
	listenerTick := time.NewTicker(s.listenerEvery)
	defer listenerTick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-listenerTick.C:
			v := s.listener()
			if v.Text == s.listenerText {
				continue
			}
			s.listenerText = v.Text
			msg, err := listenerFrame(v)
			if err != nil {
				s.log.Error("building the listener message failed", "error", err)
				continue
			}
			s.hub.broadcast(msg)
		case ev, ok := <-s.watcher.Events:
			if !ok {
				return nil
			}
			if ev.Op == fsnotify.Chmod {
				continue
			}
			id, ok := jobID(ev.Name)
			if !ok {
				continue
			}
			changed[id] = true
			if fire == nil {
				fire = time.After(s.coalesce)
			}
		case err, ok := <-s.watcher.Errors:
			if !ok {
				return nil
			}
			s.log.Warn("file watcher error", "error", err)
		case <-fire:
			fire = nil
			msg, err := s.buildPatch(changed, unreadable)
			changed = map[string]bool{}
			if err != nil {
				s.log.Error("building a patch failed", "error", err)
				continue
			}
			s.hub.broadcast(msg)
		}
	}
}

func (s *Server) buildPatch(changed, unreadable map[string]bool) ([]byte, error) {
	p := patch{Rows: map[string]string{}, Removed: []string{}}
	for id := range changed {
		j, _, err := s.ws.ReadJob(id)
		switch {
		case err == nil:
			delete(unreadable, id)
			row, err := render(s.tmpl, "row", newRowView(j))
			if err != nil {
				return nil, err
			}
			p.Rows[id] = string(row)
		case errors.Is(err, workspace.ErrJobNotFound):
			delete(unreadable, id)
			p.Removed = append(p.Removed, id)
		default:
			s.log.Warn("job file skipped", "id", id, "error", err)
			unreadable[id] = true
			p.Removed = append(p.Removed, id)
		}
	}
	p.Skipped = len(unreadable)
	data, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}
	return []byte("event: patch\ndata: " + string(data) + "\n\n"), nil
}

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	if err := rc.SetWriteDeadline(time.Time{}); err != nil {
		s.log.Warn("cannot clear the write deadline", "error", err)
	}
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("Cache-Control", "no-cache")
	h.Set("X-Accel-Buffering", "no")
	ch := s.hub.subscribe()
	defer s.hub.unsubscribe(ch)
	if _, err := fmt.Fprint(w, ": connected\n\n"); err != nil || rc.Flush() != nil {
		return
	}
	tick := time.NewTicker(s.heartbeat)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-s.done:
			return
		case msg, ok := <-ch:
			if !ok {
				return
			}
			if _, err := w.Write(msg); err != nil || rc.Flush() != nil {
				return
			}
		case <-tick.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil || rc.Flush() != nil {
				return
			}
		}
	}
}
