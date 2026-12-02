package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

func appendEvents(t *testing.T, dir string, n int) {
	t.Helper()
	ws, err := workspace.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	for range n {
		if _, err := ws.AppendEvent(workspace.Event{Type: workspace.StatusChanged, Job: "acme-engineer", From: "NOT_APPLIED", To: "APPLIED", Note: "via referral"}); err != nil {
			t.Fatal(err)
		}
	}
}

func appendRaw(t *testing.T, path, text string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if _, err := f.WriteString(text); err != nil {
		t.Fatal(err)
	}
}

func eventLines(t *testing.T, out string) []workspace.Event {
	t.Helper()
	var events []workspace.Event
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == "" {
			continue
		}
		var e workspace.Event
		if err := json.Unmarshal([]byte(line), &e); err != nil {
			t.Fatalf("not a JSON line: %q", line)
		}
		events = append(events, e)
	}
	return events
}

func TestEventsPrintsUnreadAndAdvances(t *testing.T) {
	dir := seeded(t)
	if r := clanker(t, dir, "events"); r.code != exitOK || r.stdout != "" || r.stderr != "" {
		t.Fatalf("empty log: %+v", r)
	}
	appendEvents(t, dir, 2)
	r := clanker(t, dir, "events")
	events := eventLines(t, r.stdout)
	if r.code != exitOK || len(events) != 2 || events[0].Seq != 1 || events[1].Seq != 2 || events[0].Note != "via referral" || events[0].Type != "status.changed" {
		t.Fatalf("%+v", r)
	}
	if r := clanker(t, dir, "events"); r.code != exitOK || r.stdout != "" {
		t.Errorf("second run: %+v", r)
	}
	appendEvents(t, dir, 1)
	if got := eventLines(t, clanker(t, dir, "events").stdout); len(got) != 1 || got[0].Seq != 3 {
		t.Errorf("after append: %+v", got)
	}
}

func TestEventsPeekDoesNotAdvance(t *testing.T) {
	dir := seeded(t)
	appendEvents(t, dir, 2)
	for range 2 {
		r := clanker(t, dir, "events", "--peek")
		if len(eventLines(t, r.stdout)) != 2 {
			t.Fatalf("%+v", r)
		}
	}
	if len(eventLines(t, clanker(t, dir, "events").stdout)) != 2 {
		t.Error("peek moved the cursor")
	}
	if r := clanker(t, dir, "events", "--peek"); r.stdout != "" {
		t.Errorf("after reading: %q", r.stdout)
	}
}

func TestEventsJSONFlagChangesNothing(t *testing.T) {
	dir := seeded(t)
	appendEvents(t, dir, 1)
	if got := eventLines(t, clanker(t, dir, "--json", "events").stdout); len(got) != 1 {
		t.Errorf("%+v", got)
	}
}

func TestEventsWaitReturnsWhenAnEventArrives(t *testing.T) {
	dir := seeded(t)
	go func() {
		time.Sleep(300 * time.Millisecond)
		appendEvents(t, dir, 1)
	}()
	start := time.Now()
	r := clanker(t, dir, "events", "--wait", "--timeout", "20s")
	took := time.Since(start)
	if r.code != exitOK || len(eventLines(t, r.stdout)) != 1 {
		t.Fatalf("%+v", r)
	}
	if took > 1300*time.Millisecond {
		t.Errorf("took %v after the event was appended, want under 1 s", took-300*time.Millisecond)
	}
}

func TestEventsWaitReturnsAtOnceWhenSomethingIsUnread(t *testing.T) {
	dir := seeded(t)
	appendEvents(t, dir, 1)
	start := time.Now()
	r := clanker(t, dir, "events", "--wait", "--timeout", "20s")
	if r.code != exitOK || len(eventLines(t, r.stdout)) != 1 || time.Since(start) > 200*time.Millisecond {
		t.Errorf("%+v after %v", r, time.Since(start))
	}
}

func TestEventsWaitTimeoutExitsTwo(t *testing.T) {
	dir := seeded(t)
	start := time.Now()
	r := clanker(t, dir, "events", "--wait", "--timeout", "300ms")
	if r.code != 2 || r.stdout != "" || r.stderr != "" {
		t.Errorf("%+v", r)
	}
	if took := time.Since(start); took < 250*time.Millisecond || took > 1500*time.Millisecond {
		t.Errorf("took %v", took)
	}
}

func TestEventsRejectsBadTimeout(t *testing.T) {
	dir := seeded(t)
	for _, v := range []string{"0", "0s", "-1s"} {
		if r := clanker(t, dir, "events", "--wait", "--timeout", v); r.code != exitUsage {
			t.Errorf("--timeout %s: %+v", v, r)
		}
	}
	if r := clanker(t, dir, "events", "--timeout", "soon"); r.code != exitUsage {
		t.Errorf("--timeout soon: %+v", r)
	}
	if r := clanker(t, dir, "events", "extra"); r.code != exitUsage {
		t.Errorf("extra argument: %+v", r)
	}
}

func TestEventsOutsideAWorkspace(t *testing.T) {
	if r := clanker(t, t.TempDir(), "events"); r.code != exitFail || !strings.Contains(r.stderr, "not a clanker workspace") {
		t.Errorf("%+v", r)
	}
}

func TestEventsReportsInvalidLines(t *testing.T) {
	dir := seeded(t)
	appendEvents(t, dir, 1)
	ws, _ := workspace.Open(dir)
	appendRaw(t, ws.Dir+"/.clanker/events.jsonl", "{\"seq\":2,\"at\":\"2026-12")
	r := clanker(t, dir, "events")
	if r.code != exitOK || len(eventLines(t, r.stdout)) != 1 || !strings.Contains(r.stderr, "skipped 1 invalid line") {
		t.Errorf("%+v", r)
	}
}
