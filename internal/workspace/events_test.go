package workspace

import (
	"errors"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
)

func statusEvent(id string) Event {
	return Event{Type: StatusChanged, Job: id, From: "NOT_APPLIED", To: "APPLIED"}
}

func TestAppendEventSequential(t *testing.T) {
	w := newWorkspace(t)
	for want := int64(1); want <= 3; want++ {
		e, err := w.AppendEvent(statusEvent("a"))
		if err != nil || e.Seq != want {
			t.Fatalf("append %d: %+v %v", want, e, err)
		}
	}
}

func TestAppendEventConcurrent(t *testing.T) {
	w := newWorkspace(t)
	const n = 50
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := w.AppendEvent(statusEvent("a")); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	events, invalid, err := w.ReadEvents(false)
	if err != nil || invalid != 0 || len(events) != n {
		t.Fatalf("%d events, %d invalid, %v", len(events), invalid, err)
	}
	seqs := make([]int, 0, n)
	for _, e := range events {
		seqs = append(seqs, int(e.Seq))
	}
	sort.Ints(seqs)
	for i, s := range seqs {
		if s != i+1 {
			t.Fatalf("seqs have a gap or a duplicate: %v", seqs)
		}
	}
}

func TestAppendEventTimestamp(t *testing.T) {
	w := newWorkspace(t)
	e, err := w.AppendEvent(statusEvent("a"))
	if err != nil {
		t.Fatal(err)
	}
	at, err := time.Parse(time.RFC3339, e.At)
	if err != nil || !strings.HasSuffix(e.At, "Z") {
		t.Fatalf("at %q is not RFC 3339 UTC: %v", e.At, err)
	}
	if time.Since(at) > time.Minute {
		t.Errorf("at %q is not now", e.At)
	}
	fixed, _ := w.AppendEvent(Event{Type: StatusChanged, Job: "a", At: "2026-12-02T10:00:00Z"})
	if fixed.At != "2026-12-02T10:00:00Z" {
		t.Errorf("explicit at overwritten: %q", fixed.At)
	}
}

func TestCutLastLine(t *testing.T) {
	w := newWorkspace(t)
	if _, err := w.AppendEvent(statusEvent("a")); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(w.eventsPath(), os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(`{"seq":2,"at":"2026-12-0`); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	events, invalid, err := w.ReadEvents(false)
	if err != nil || len(events) != 1 || invalid != 1 {
		t.Fatalf("%d events, %d invalid, %v", len(events), invalid, err)
	}
	e, err := w.AppendEvent(statusEvent("b"))
	if err != nil || e.Seq != 2 {
		t.Fatalf("next seq: %+v %v", e, err)
	}
	events, invalid, _ = w.ReadEvents(false)
	if len(events) != 2 || invalid != 1 || events[1].Job != "b" {
		t.Errorf("%+v invalid=%d", events, invalid)
	}
}

func TestReadEventsAdvance(t *testing.T) {
	w := newWorkspace(t)
	if events, _, err := w.ReadEvents(true); err != nil || len(events) != 0 {
		t.Fatalf("empty log: %v %v", events, err)
	}
	for range 3 {
		_, _ = w.AppendEvent(statusEvent("a"))
	}
	events, _, _ := w.ReadEvents(false)
	if len(events) != 3 {
		t.Fatalf("peek: %d", len(events))
	}
	events, _, _ = w.ReadEvents(false)
	if len(events) != 3 {
		t.Fatalf("peek moved the cursor: %d", len(events))
	}
	events, _, _ = w.ReadEvents(true)
	if len(events) != 3 {
		t.Fatalf("advance: %d", len(events))
	}
	events, _, _ = w.ReadEvents(true)
	if len(events) != 0 {
		t.Fatalf("second read: %d", len(events))
	}
	_, _ = w.AppendEvent(statusEvent("a"))
	events, _, _ = w.ReadEvents(true)
	if len(events) != 1 || events[0].Seq != 4 {
		t.Fatalf("after append: %+v", events)
	}
}

func TestCursorMissingGarbageBeyond(t *testing.T) {
	w := newWorkspace(t)
	_, _ = w.AppendEvent(statusEvent("a"))
	_, _ = w.AppendEvent(statusEvent("a"))
	for name, content := range map[string]string{"garbage": "not a number\n", "negative": "-4\n"} {
		if err := os.WriteFile(w.cursorPath(), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		events, _, _ := w.ReadEvents(false)
		if len(events) != 2 {
			t.Errorf("%s cursor: %d events, want 2", name, len(events))
		}
	}
	if err := os.WriteFile(w.cursorPath(), []byte("99\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	events, _, _ := w.ReadEvents(true)
	if len(events) != 0 {
		t.Errorf("cursor beyond last: %d events", len(events))
	}
	if got := w.readCursor(); got != 99 {
		t.Errorf("cursor moved backwards to %d", got)
	}
}

func TestConcurrentReadersDeliverOnce(t *testing.T) {
	w := newWorkspace(t)
	const n = 30
	for range n {
		_, _ = w.AppendEvent(statusEvent("a"))
	}
	var (
		mu   sync.Mutex
		seen = map[int64]int{}
		wg   sync.WaitGroup
	)
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			events, _, err := w.ReadEvents(true)
			if err != nil {
				t.Error(err)
			}
			mu.Lock()
			defer mu.Unlock()
			for _, e := range events {
				seen[e.Seq]++
			}
		}()
	}
	wg.Wait()
	if len(seen) != n {
		t.Fatalf("delivered %d distinct events, want %d", len(seen), n)
	}
	for seq, c := range seen {
		if c != 1 {
			t.Errorf("seq %d delivered %d times", seq, c)
		}
	}
}

func TestUpdateJobEmit(t *testing.T) {
	w := newWorkspace(t)
	if err := w.CreateJob(sampleJob("acme-engineer"), "\n## Description\n"); err != nil {
		t.Fatal(err)
	}
	_, err := w.UpdateJobEmit("acme-engineer", func(j *job.Job) (*Event, error) {
		j.Company = "Acme Two"
		return &Event{Type: StatusChanged, Job: j.ID, From: "NOT_APPLIED", To: "APPLIED"}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	events, _, _ := w.ReadEvents(false)
	j, _, _ := w.ReadJob("acme-engineer")
	if len(events) != 1 || j.Company != "Acme Two" {
		t.Errorf("events %+v job %+v", events, j)
	}

	boom := errors.New("boom")
	if _, err := w.UpdateJobEmit("acme-engineer", func(j *job.Job) (*Event, error) {
		j.Company = "Nope"
		return &Event{Type: StatusChanged, Job: j.ID}, boom
	}); !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
	events, _, _ = w.ReadEvents(false)
	j, _, _ = w.ReadJob("acme-engineer")
	if len(events) != 1 || j.Company != "Acme Two" {
		t.Errorf("failed update left traces: events %+v job %+v", events, j)
	}
}

func TestUpdateJobEmitFailedWriteAppendsNoEvent(t *testing.T) {
	w := newWorkspace(t)
	if err := w.CreateJob(sampleJob("acme-engineer"), "\n## Description\n"); err != nil {
		t.Fatal(err)
	}
	_, err := w.UpdateJobEmit("acme-engineer", func(j *job.Job) (*Event, error) {
		if err := os.Chmod(w.Dir+"/jobs", 0o500); err != nil {
			t.Fatal(err)
		}
		return &Event{Type: StatusChanged, Job: j.ID}, nil
	})
	_ = os.Chmod(w.Dir+"/jobs", 0o755)
	if err == nil {
		t.Skip("directory permissions are not enforced here (running as root?)")
	}
	events, _, _ := w.ReadEvents(false)
	if len(events) != 0 {
		t.Errorf("event appended after failed job write: %+v", events)
	}
}

func TestEventFeedbackAndKindRoundTrip(t *testing.T) {
	w := newWorkspace(t)
	for _, e := range []Event{
		{Type: ApplyChangesRequested, Job: "acme-engineer", Feedback: "shorten the summary"},
		{Type: CVBaseUpdated, Kind: "docx"},
		{Type: ApplyApproved, Job: "acme-engineer"},
	} {
		if _, err := w.AppendEvent(e); err != nil {
			t.Fatal(err)
		}
	}
	events, _, err := w.ReadEvents(false)
	if err != nil || len(events) != 3 {
		t.Fatalf("%v %+v", err, events)
	}
	if events[0].Type != "apply.changes_requested" || events[0].Feedback != "shorten the summary" {
		t.Errorf("%+v", events[0])
	}
	if events[1].Type != "cv.base_updated" || events[1].Kind != "docx" || events[1].Job != "" {
		t.Errorf("%+v", events[1])
	}
	if events[2].Type != "apply.approved" {
		t.Errorf("%+v", events[2])
	}
	data, err := os.ReadFile(w.eventsPath())
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if strings.Contains(lines[2], "feedback") || strings.Contains(lines[2], "kind") || strings.Contains(lines[0], "kind") {
		t.Errorf("empty fields are not omitted:\n%s", data)
	}
	if !strings.Contains(lines[1], `"job":""`) {
		t.Errorf("job is not printed for cv.base_updated: %s", lines[1])
	}
}
