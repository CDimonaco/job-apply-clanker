package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
)

func newWorkspace(t *testing.T) *Workspace {
	t.Helper()
	dir := t.TempDir()
	if _, err := Init(dir); err != nil {
		t.Fatal(err)
	}
	w, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func sampleJob(id string) job.Job {
	return job.Job{
		ID: id, Company: "Acme", Title: "Engineer", URL: "https://example.com/1",
		ATS: "other", Source: "manual", Locations: []string{"IT"}, Remote: "remote", Italy: true,
		Comp:   job.Comp{Period: "year"},
		Status: job.NotApplied,
		History: []job.HistoryEntry{
			{At: "2026-12-01", Status: job.NotApplied, Note: "created"},
		},
		FirstSeen: "2026-12-01", LastSeen: "2026-12-01",
	}
}

func TestOpenRequiresStateDir(t *testing.T) {
	if _, err := Open(t.TempDir()); !errors.Is(err, ErrNotWorkspace) {
		t.Fatalf("got %v, want ErrNotWorkspace", err)
	}
}

func TestWriteFileAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f.md")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := WriteFileAtomic(path, []byte("new")); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(path)
	if string(got) != "new" {
		t.Fatalf("content %q", got)
	}
	info, _ := os.Stat(path)
	if info.Mode().Perm() != 0o644 {
		t.Errorf("mode %v, want 0644", info.Mode().Perm())
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Errorf("temp files left: %v", entries)
	}
}

func TestWriteFileAtomicFailureLeavesTarget(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f.md")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A directory in place of the target makes the rename fail.
	target := filepath.Join(dir, "sub")
	if err := os.MkdirAll(filepath.Join(target, "x"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteFileAtomic(target, []byte("new")); err == nil {
		t.Fatal("want error")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 2 {
		t.Errorf("temp file not cleaned: %v", entries)
	}
}

func TestCreateAndReadJob(t *testing.T) {
	w := newWorkspace(t)
	j := sampleJob("acme-engineer")
	if err := w.CreateJob(j, job.DescriptionBody); err != nil {
		t.Fatal(err)
	}
	if err := w.CreateJob(j, job.DescriptionBody); !errors.Is(err, ErrJobExists) {
		t.Fatalf("second create: %v, want ErrJobExists", err)
	}
	got, body, err := w.ReadJob("acme-engineer")
	if err != nil {
		t.Fatal(err)
	}
	if got.Company != "Acme" || body != job.DescriptionBody {
		t.Errorf("read back %+v %q", got, body)
	}
	if _, _, err := w.ReadJob("missing"); !errors.Is(err, ErrJobNotFound) {
		t.Errorf("missing: %v", err)
	}
	if _, _, err := w.ReadJob("../profile"); !errors.Is(err, ErrInvalidID) {
		t.Errorf("traversal: %v", err)
	}
}

func TestUpdateJobErrorWritesNothing(t *testing.T) {
	w := newWorkspace(t)
	if err := w.CreateJob(sampleJob("acme-engineer"), job.DescriptionBody); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(w.Dir, RelJobPath("acme-engineer"))
	before, _ := os.ReadFile(path)
	_, err := w.UpdateJob("acme-engineer", func(j *job.Job) error {
		j.Company = "changed"
		return errors.New("refused")
	})
	if err == nil {
		t.Fatal("want error")
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Error("file changed after a refused update")
	}
}

func TestUpdateJobBody(t *testing.T) {
	w := newWorkspace(t)
	if err := w.CreateJob(sampleJob("acme-engineer"), job.DescriptionBody); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(w.Dir, RelJobPath("acme-engineer"))
	before, _ := os.ReadFile(path)
	if _, err := w.UpdateJobBody("acme-engineer", func(j *job.Job, body *string) error {
		*body += "\nText.\n"
		return errors.New("refused")
	}); err == nil {
		t.Fatal("want error")
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Error("file changed after a refused update")
	}
	if _, err := w.UpdateJobBody("acme-engineer", func(j *job.Job, body *string) error {
		*body += "\nText.\n"
		j.Company = "Elmwood"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	j, body, err := w.ReadJob("acme-engineer")
	if err != nil || j.Company != "Elmwood" || body != job.DescriptionBody+"\nText.\n" {
		t.Errorf("read back %+v %q %v", j, body, err)
	}
}

// SC-004: concurrent writers never lose an entry.
func TestUpdateJobConcurrent(t *testing.T) {
	w := newWorkspace(t)
	if err := w.CreateJob(sampleJob("acme-engineer"), job.DescriptionBody); err != nil {
		t.Fatal(err)
	}
	const n = 100
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := range n {
		wg.Go(func() {
			_, err := w.UpdateJob("acme-engineer", func(j *job.Job) error {
				j.Append("2026-12-02", j.Status, fmt.Sprintf("note %d", i))
				return nil
			})
			errs <- err
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	j, _, err := w.ReadJob("acme-engineer")
	if err != nil {
		t.Fatal(err)
	}
	if got := len(j.History); got != n+1 {
		t.Errorf("history has %d entries, want %d", got, n+1)
	}
}

func TestJobIDs(t *testing.T) {
	w := newWorkspace(t)
	for _, id := range []string{"b-job", "a-job"} {
		if err := w.CreateJob(sampleJob(id), job.DescriptionBody); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"Bad Name.md", ".hidden.md", "notes.txt"} {
		if err := os.WriteFile(filepath.Join(w.Dir, "jobs", name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ids, err := w.JobIDs()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Bad Name", "a-job", "b-job"}
	if fmt.Sprint(ids) != fmt.Sprint(want) {
		t.Errorf("ids %v, want %v", ids, want)
	}
}
