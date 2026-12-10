package server

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
)

const liveJob = "kestrel-backend-engineer"

func runServer(t *testing.T, s *Server) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx) }()
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Errorf("Run: %v", err)
			}
		case <-time.After(10 * time.Second):
			t.Error("Run did not return")
		}
	})
}

type stream struct {
	frames chan string
	closed chan struct{}
	resp   *http.Response
}

// openStream connects to /stream and returns once the server's greeting arrived.
func openStream(t *testing.T, s *Server) *stream {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, fmt.Sprintf("http://127.0.0.1:%d/stream", s.port), nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: s.session})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("status %d, type %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	st := &stream{frames: make(chan string, 64), closed: make(chan struct{}), resp: resp}
	go func() {
		defer close(st.closed)
		sc := bufio.NewScanner(resp.Body)
		sc.Buffer(make([]byte, 0, 1<<16), 1<<22)
		var frame []string
		for sc.Scan() {
			if sc.Text() == "" {
				st.frames <- strings.Join(frame, "\n")
				frame = nil
				continue
			}
			frame = append(frame, sc.Text())
		}
	}()
	if got := st.next(t, 5*time.Second); got != ": connected" {
		t.Fatalf("greeting %q", got)
	}
	return st
}

func (st *stream) next(t *testing.T, wait time.Duration) string {
	t.Helper()
	select {
	case f := <-st.frames:
		return f
	case <-time.After(wait):
		t.Fatalf("no frame within %v", wait)
		return ""
	}
}

func (st *stream) none(t *testing.T, wait time.Duration) {
	t.Helper()
	select {
	case f := <-st.frames:
		t.Fatalf("unexpected frame %.200q", f)
	case <-time.After(wait):
	}
}

func (st *stream) patch(t *testing.T, wait time.Duration) patch {
	t.Helper()
	f := st.next(t, wait)
	lines := strings.Split(f, "\n")
	if len(lines) != 2 || lines[0] != "event: patch" || !strings.HasPrefix(lines[1], "data: ") {
		t.Fatalf("not a patch frame: %.200q", f)
	}
	var p patch
	if err := json.Unmarshal([]byte(strings.TrimPrefix(lines[1], "data: ")), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func setStatus(t *testing.T, s *Server, id string, status job.Status) {
	t.Helper()
	if _, err := s.ws.UpdateJob(id, func(j *job.Job) error {
		j.Append("2026-12-02", status, "")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestCLIWriteProducesOnePatchWithTheRow(t *testing.T) {
	s := newServer(t, seeded(t))
	s.coalesce = 100 * time.Millisecond
	runServer(t, s)
	st := openStream(t, s)

	setStatus(t, s, liveJob, job.Applied)
	p := st.patch(t, 5*time.Second)
	row, ok := p.Rows[liveJob]
	if len(p.Rows) != 1 || !ok || len(p.Removed) != 0 || p.Skipped != 0 {
		t.Fatalf("patch %+v", p)
	}
	if !strings.HasPrefix(row, `<tr id="job-`+liveJob+`"`) || !strings.Contains(row, `<option value="APPLIED" selected>`) {
		t.Errorf("row %s", row)
	}
	st.none(t, 400*time.Millisecond)
}

func TestManyWritesInTheWindowAreOnePatch(t *testing.T) {
	s := newServer(t, seeded(t))
	s.coalesce = 2 * time.Second
	runServer(t, s)
	st := openStream(t, s)

	for i := range 50 {
		status := job.Applied
		if i%2 == 1 {
			status = job.InProgress
		}
		setStatus(t, s, liveJob, status)
	}
	p := st.patch(t, 6*time.Second)
	if len(p.Rows) != 1 || !strings.Contains(p.Rows[liveJob], `<option value="IN_PROGRESS" selected>`) {
		t.Fatalf("patch %+v", p)
	}
	st.none(t, 500*time.Millisecond)
}

func TestTempAndForeignFilesAreIgnored(t *testing.T) {
	ws := seeded(t)
	s := newServer(t, ws)
	s.coalesce = 100 * time.Millisecond
	runServer(t, s)
	st := openStream(t, s)

	for _, name := range []string{".kestrel-backend-engineer.md.tmp-123", ".hidden.md", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(ws.Dir, "jobs", name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	st.none(t, 600*time.Millisecond)
}

func TestNewFileAppears(t *testing.T) {
	ws := seeded(t)
	s := newServer(t, ws)
	s.coalesce = 100 * time.Millisecond
	runServer(t, s)
	st := openStream(t, s)

	j := job.Job{
		ID: "orchid-platform-engineer", Company: "Orchid", Title: "Platform Engineer", URL: "https://example.com/o",
		ATS: "other", Source: "manual", Locations: []string{"IT"}, Remote: "remote",
		Comp: job.Comp{Period: "year"}, Status: job.NotApplied,
		History:   []job.HistoryEntry{{At: "2026-12-02", Status: job.NotApplied}},
		FirstSeen: "2026-12-02", LastSeen: "2026-12-02",
	}
	if err := ws.CreateJob(j, job.DescriptionBody); err != nil {
		t.Fatal(err)
	}
	p := st.patch(t, 5*time.Second)
	if _, ok := p.Rows[j.ID]; !ok || len(p.Removed) != 0 {
		t.Errorf("patch %+v", p)
	}
}

func TestDeletedFileIsRemoved(t *testing.T) {
	ws := seeded(t)
	s := newServer(t, ws)
	s.coalesce = 100 * time.Millisecond
	runServer(t, s)
	st := openStream(t, s)

	if err := os.Remove(filepath.Join(ws.Dir, "jobs", liveJob+".md")); err != nil {
		t.Fatal(err)
	}
	p := st.patch(t, 5*time.Second)
	if len(p.Rows) != 0 || len(p.Removed) != 1 || p.Removed[0] != liveJob || p.Skipped != 0 {
		t.Errorf("patch %+v", p)
	}
}

func TestUnreadableFileIsRemovedAndCounted(t *testing.T) {
	ws := seeded(t)
	broken := filepath.Join(ws.Dir, "jobs", "orchid-broken.md")
	if err := os.WriteFile(broken, []byte("garbage"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := newServer(t, ws)
	s.coalesce = 100 * time.Millisecond
	runServer(t, s)
	st := openStream(t, s)

	path := filepath.Join(ws.Dir, "jobs", liveJob+".md")
	data, _ := os.ReadFile(path)
	if err := os.WriteFile(path, []byte("---\nnot: [valid\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	p := st.patch(t, 5*time.Second)
	if len(p.Rows) != 0 || len(p.Removed) != 1 || p.Removed[0] != liveJob || p.Skipped != 2 {
		t.Errorf("after breaking: %+v", p)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	p = st.patch(t, 5*time.Second)
	if _, ok := p.Rows[liveJob]; !ok || len(p.Removed) != 0 || p.Skipped != 1 {
		t.Errorf("after fixing: %+v", p)
	}
}

func TestStatusPostReachesOtherPages(t *testing.T) {
	s := newServer(t, seeded(t))
	s.coalesce = 100 * time.Millisecond
	runServer(t, s)
	st := openStream(t, s)

	code, body := postStatus(t, s, liveJob, `{"status":"OFFER","note":"great call"}`)
	if code != http.StatusOK {
		t.Fatalf("%d %s", code, body)
	}
	p := st.patch(t, 5*time.Second)
	if !strings.Contains(p.Rows[liveJob], `<option value="OFFER" selected>`) {
		t.Errorf("patch %+v", p)
	}
}

func TestHeartbeat(t *testing.T) {
	s := newServer(t, seeded(t))
	s.heartbeat = 50 * time.Millisecond
	runServer(t, s)
	st := openStream(t, s)
	if got := st.next(t, 2*time.Second); got != ": ping" {
		t.Errorf("frame %q", got)
	}
}

func TestStreamEndsWhenTheServerStops(t *testing.T) {
	s := newServer(t, seeded(t))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- s.Run(ctx) }()
	st := openStream(t, s)
	cancel()
	select {
	case <-st.closed:
	case <-time.After(5 * time.Second):
		t.Fatal("stream still open after shutdown")
	}
	if err := <-done; err != nil {
		t.Errorf("Run: %v", err)
	}
}

func TestSlowClientIsDroppedWithoutBlockingOthers(t *testing.T) {
	h := newHub()
	slow, fast := h.subscribe(), h.subscribe()
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		for i := range clientBuffer + 4 {
			h.broadcast([]byte{byte(i)})
			select {
			case <-fast:
			default:
			}
		}
	}()
	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("broadcast blocked on a slow client")
	}
	n := 0
	for range slow {
		n++
	}
	if n != clientBuffer {
		t.Errorf("slow client got %d messages before being closed, want %d", n, clientBuffer)
	}
	h.broadcast([]byte("later"))
	select {
	case msg := <-fast:
		if string(msg) != "later" {
			t.Errorf("fast client got %q", msg)
		}
	default:
		t.Error("fast client was dropped too")
	}
	h.unsubscribe(slow)
	h.unsubscribe(fast)
	h.unsubscribe(fast)
}

func TestDiscardedJobStaysInTheRowsAndComesBack(t *testing.T) {
	ws := seeded(t)
	s := newServer(t, ws)
	s.coalesce = 100 * time.Millisecond
	runServer(t, s)
	st := openStream(t, s)

	setStatus(t, s, liveJob, job.Discarded)
	p := st.patch(t, 5*time.Second)
	row, ok := p.Rows[liveJob]
	if len(p.Rows) != 1 || !ok || len(p.Removed) != 0 {
		t.Fatalf("discarding: patch %+v", p)
	}
	if !strings.Contains(row, `data-status="DISCARDED"`) || !strings.Contains(row, "Discarded: no reason recorded") {
		t.Errorf("row %s", row)
	}
	for _, path := range []string{"/", "/rows"} {
		if body := s.do(t, req{path: path}).Body.String(); !strings.Contains(body, `id="job-`+liveJob+`"`) {
			t.Errorf("%s lacks the discarded job", path)
		}
	}

	setStatus(t, s, liveJob, job.Suggested)
	p = st.patch(t, 5*time.Second)
	if row, ok := p.Rows[liveJob]; !ok || len(p.Removed) != 0 || strings.Contains(row, "Discarded:") {
		t.Errorf("suggesting again: patch %+v", p)
	}
}
