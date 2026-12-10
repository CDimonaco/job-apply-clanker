package server

import (
	"encoding/json"
	"net/http"
	"sort"
	"time"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
)

// betweenWaits is how long after a wait ended the agent still counts as listening: it handles
// an event, then waits again.
const betweenWaits = 2 * time.Minute

const (
	textListening = "Agent listening"
	textNobody    = "No agent listening. Open your agent in this workspace and ask it to work from the UI; requests wait until then."
)

// listenerView is the line the pages show about the agent that waits for events.
type listenerView struct {
	State string `json:"state"`
	Text  string `json:"text"`
}

func (s *Server) listener() listenerView {
	v := listenerView{State: "none", Text: textNobody}
	if l, err := s.ws.ReadListener(); err == nil {
		ended, endErr := time.Parse(time.RFC3339, l.EndedAt)
		switch {
		case l.Waiting():
			v = listenerView{State: "listening", Text: textListening}
		case l.EndedAt != "" && endErr == nil && s.now().Sub(ended) < betweenWaits:
			v = listenerView{State: "between", Text: textListening}
		}
	}
	if drafting := s.drafting(); drafting != "" && v.State != "none" {
		v.Text += " (preparing " + drafting + ")"
	}
	return v
}

// drafting names the job the agent is preparing: the first drafting application by request time.
func (s *Server) drafting() string {
	ids, err := s.ws.JobIDs()
	if err != nil {
		return ""
	}
	var found []job.Job
	for _, id := range ids {
		if j, _, err := s.ws.ReadJob(id); err == nil && j.Apply != nil && j.Apply.State == "drafting" {
			found = append(found, j)
		}
	}
	if len(found) == 0 {
		return ""
	}
	sort.SliceStable(found, func(x, y int) bool {
		rx, ry := found[x].Apply.RequestedAt, found[y].Apply.RequestedAt
		if rx != ry {
			return ry == "" || rx != "" && rx < ry
		}
		return found[x].ID < found[y].ID
	})
	return found[0].Company + ", " + found[0].Title
}

func (s *Server) handleListener(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(s.listener())
}

// listenerFrame is the SSE message that tells the pages the line changed.
func listenerFrame(v listenerView) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return []byte("event: listener\ndata: " + string(data) + "\n\n"), nil
}
