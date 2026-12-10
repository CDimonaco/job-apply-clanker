package workspace

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

var cvNow = time.Date(2026, 12, 10, 9, 30, 15, 0, time.UTC)

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestSaveBaseCVFirstUpload(t *testing.T) {
	w := newWorkspace(t)
	e, err := w.SaveBaseCV("md", []byte("# Jane Doe\n"), cvNow)
	if err != nil {
		t.Fatal(err)
	}
	if e.Type != CVBaseUpdated || e.Kind != "md" || e.Job != "" || e.Seq != 1 {
		t.Errorf("event %+v", e)
	}
	if got := readFile(t, filepath.Join(w.Dir, "cv", "base.md")); got != "# Jane Doe\n" {
		t.Errorf("base.md %q", got)
	}
	if _, err := os.Stat(filepath.Join(w.Dir, "cv", "previous")); err == nil {
		t.Error("previous folder created without a previous file")
	}
}

func TestSaveBaseCVKeepsThePreviousFile(t *testing.T) {
	w := newWorkspace(t)
	base := filepath.Join(w.Dir, "cv", "base.md")
	if err := os.MkdirAll(filepath.Dir(base), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(base, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := w.SaveBaseCV("md", []byte("new"), cvNow); err != nil {
		t.Fatal(err)
	}
	if readFile(t, base) != "new" {
		t.Error("base.md not replaced")
	}
	if got := readFile(t, filepath.Join(w.Dir, "cv", "previous", "base-20261210-093015.md")); got != "old" {
		t.Errorf("previous %q", got)
	}
}

func TestSaveBaseCVSameSecondTwice(t *testing.T) {
	w := newWorkspace(t)
	for _, content := range []string{"one", "two", "three", "four"} {
		if _, err := w.SaveBaseCV("pdf", []byte("%PDF-"+content), cvNow); err != nil {
			t.Fatal(err)
		}
	}
	prev := filepath.Join(w.Dir, "cv", "previous")
	for name, want := range map[string]string{
		"base-20261210-093015.pdf":   "%PDF-one",
		"base-20261210-093015-2.pdf": "%PDF-two",
		"base-20261210-093015-3.pdf": "%PDF-three",
	} {
		if got := readFile(t, filepath.Join(prev, name)); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
	if got := readFile(t, filepath.Join(w.Dir, "cv", "base.pdf")); got != "%PDF-four" {
		t.Errorf("base.pdf %q", got)
	}
}

func TestSaveBaseCVLeavesOtherKinds(t *testing.T) {
	w := newWorkspace(t)
	if err := os.MkdirAll(filepath.Join(w.Dir, "cv"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"base.md", "base.docx"} {
		if err := os.WriteFile(filepath.Join(w.Dir, "cv", f), []byte("keep "+f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.SaveBaseCV("pdf", []byte("%PDF-1"), cvNow); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{"base.md", "base.docx"} {
		if readFile(t, filepath.Join(w.Dir, "cv", f)) != "keep "+f {
			t.Errorf("%s changed", f)
		}
	}
	if _, err := os.Stat(filepath.Join(w.Dir, "cv", "previous")); err == nil {
		t.Error("another kind was moved to previous")
	}
}

func TestSaveBaseCVUnknownKind(t *testing.T) {
	w := newWorkspace(t)
	for _, kind := range []string{"txt", "", "../md", "MD"} {
		if _, err := w.SaveBaseCV(kind, []byte("x"), cvNow); err == nil {
			t.Errorf("kind %q accepted", kind)
		}
	}
	if _, err := os.Stat(filepath.Join(w.Dir, "cv")); err == nil {
		entries, _ := os.ReadDir(filepath.Join(w.Dir, "cv"))
		if len(entries) > 0 {
			t.Errorf("files written: %v", entries)
		}
	}
	if events, _, _ := w.ReadEvents(false); len(events) != 0 {
		t.Errorf("events %+v", events)
	}
}
