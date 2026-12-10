package server

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

const (
	wantListening = "Agent listening"
	wantNobody    = "No agent listening. Open your agent in this workspace and ask it to work from the UI; requests wait until then."
)

func deadPID(t *testing.T) int {
	t.Helper()
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Skip(err)
	}
	return cmd.Process.Pid
}

func TestListenerState(t *testing.T) {
	now := testNow()
	cases := []struct {
		name  string
		setup func(*testing.T, *workspace.Workspace)
		state string
		text  string
	}{
		{"missing file", func(*testing.T, *workspace.Workspace) {}, "none", wantNobody},
		{"live and waiting", func(t *testing.T, ws *workspace.Workspace) {
			if err := ws.ClaimListener(os.Getpid(), now); err != nil {
				t.Fatal(err)
			}
		}, "listening", wantListening},
		{"ended a minute ago", func(t *testing.T, ws *workspace.Workspace) {
			_ = ws.ClaimListener(os.Getpid(), now.Add(-2*time.Minute))
			_ = ws.ReleaseListener(os.Getpid(), now.Add(-time.Minute))
		}, "between", wantListening},
		{"ended three minutes ago", func(t *testing.T, ws *workspace.Workspace) {
			_ = ws.ClaimListener(os.Getpid(), now.Add(-5*time.Minute))
			_ = ws.ReleaseListener(os.Getpid(), now.Add(-3*time.Minute))
		}, "none", wantNobody},
		{"dead pid without ended_at", func(t *testing.T, ws *workspace.Workspace) {
			if err := ws.ClaimListener(deadPID(t), now); err != nil {
				t.Fatal(err)
			}
		}, "none", wantNobody},
		{"broken file", func(t *testing.T, ws *workspace.Workspace) {
			if err := os.WriteFile(ws.Dir+"/.clanker/listener.json", []byte("{nope"), 0o644); err != nil {
				t.Fatal(err)
			}
		}, "none", wantNobody},
		{"unreadable ended_at", func(t *testing.T, ws *workspace.Workspace) {
			data := `{"pid":1,"started_at":"x","ended_at":"yesterday"}`
			if err := os.WriteFile(ws.Dir+"/.clanker/listener.json", []byte(data), 0o644); err != nil {
				t.Fatal(err)
			}
		}, "none", wantNobody},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ws := seeded(t)
			c.setup(t, ws)
			s := newServer(t, ws)
			got := s.listener()
			if got.State != c.state || got.Text != c.text {
				t.Errorf("%+v, want %s %q", got, c.state, c.text)
			}
		})
	}
}

func TestListenerNamesTheJobBeingPrepared(t *testing.T) {
	ws := seeded(t)
	editJob(t, ws, "sable-software-engineer", func(j *job.Job) {
		j.Apply = &job.Apply{State: "drafting", RequestedAt: "2026-12-02T09:00:00Z"}
	})
	editJob(t, ws, applyJob, func(j *job.Job) {
		j.Apply = &job.Apply{State: "drafting", RequestedAt: "2026-12-01T09:00:00Z"}
	})
	editJob(t, ws, "summit-platform-engineer", func(j *job.Job) { j.Apply = &job.Apply{State: "ready"} })
	s := newServer(t, ws)
	j, _, _ := ws.ReadJob(applyJob)
	want := " (preparing " + j.Company + ", " + j.Title + ")"
	if got := s.listener(); got.Text != wantNobody+want {
		t.Errorf("none: %q", got.Text)
	}
	if err := ws.ClaimListener(os.Getpid(), testNow()); err != nil {
		t.Fatal(err)
	}
	if got := s.listener(); got.Text != wantListening+want {
		t.Errorf("listening: %q", got.Text)
	}
}

func TestPagesShowTheListenerLine(t *testing.T) {
	ws := seeded(t)
	s := newServer(t, ws)
	for _, path := range []string{"/", "/jobs/" + applyJob} {
		body := s.do(t, req{path: path}).Body.String()
		if !strings.Contains(body, `id="listener"`) || !strings.Contains(body, `data-state="none"`) || !strings.Contains(body, wantNobody) {
			t.Errorf("%s without a listener:\n%s", path, body)
		}
	}
	if err := ws.ClaimListener(os.Getpid(), testNow()); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/", "/jobs/" + applyJob} {
		body := s.do(t, req{path: path}).Body.String()
		if !strings.Contains(body, `data-state="listening"`) || !strings.Contains(body, ">"+wantListening+"<") || strings.Contains(body, wantNobody) {
			t.Errorf("%s with a listener", path)
		}
	}
	editJob(t, ws, applyJob, func(j *job.Job) { j.Apply = &job.Apply{State: "drafting"} })
	if body := s.do(t, req{path: "/"}).Body.String(); !strings.Contains(body, "preparing ") {
		t.Error("the list does not say what is being prepared")
	}
}

func TestListenerEndpoint(t *testing.T) {
	ws := seeded(t)
	s := newServer(t, ws)
	rec := s.do(t, req{path: "/listener"})
	var got listenerView
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &got) != nil || got.State != "none" || got.Text != wantNobody {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	if rec := s.do(t, req{path: "/listener", noCookie: true}); rec.Code != http.StatusUnauthorized {
		t.Errorf("without a session: %d", rec.Code)
	}
}

func (st *stream) listener(t *testing.T, wait time.Duration) listenerView {
	t.Helper()
	f := st.next(t, wait)
	lines := strings.Split(f, "\n")
	if len(lines) != 2 || lines[0] != "event: listener" || !strings.HasPrefix(lines[1], "data: ") {
		t.Fatalf("not a listener frame: %.200q", f)
	}
	var v listenerView
	if err := json.Unmarshal([]byte(strings.TrimPrefix(lines[1], "data: ")), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestStreamSendsTheListenerOnlyWhenItChanges(t *testing.T) {
	ws := seeded(t)
	s := newServer(t, ws)
	s.listenerEvery = 20 * time.Millisecond
	runServer(t, s)
	st := openStream(t, s)
	st.none(t, 150*time.Millisecond)

	if err := ws.ClaimListener(os.Getpid(), testNow()); err != nil {
		t.Fatal(err)
	}
	if v := st.listener(t, 3*time.Second); v.State != "listening" || v.Text != wantListening {
		t.Errorf("%+v", v)
	}
	st.none(t, 200*time.Millisecond)

	// Between two waits the line reads the same: no frame.
	if err := ws.ReleaseListener(os.Getpid(), testNow()); err != nil {
		t.Fatal(err)
	}
	st.none(t, 200*time.Millisecond)

	if err := ws.ReleaseListener(os.Getpid(), testNow().Add(-3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if v := st.listener(t, 3*time.Second); v.State != "none" || v.Text != wantNobody {
		t.Errorf("%+v", v)
	}
	st.none(t, 200*time.Millisecond)
}
