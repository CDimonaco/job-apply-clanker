package importer

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func newWorkspace(t *testing.T) *workspace.Workspace {
	t.Helper()
	dir := t.TempDir()
	if _, err := workspace.Init(dir); err != nil {
		t.Fatal(err)
	}
	ws, err := workspace.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return ws
}

func TestImportGolden(t *testing.T) {
	ws := newWorkspace(t)
	rep, err := Import(ws, "testdata/tracker.md", "2026-12-02")
	if err != nil {
		t.Fatal(err)
	}
	report, _ := json.MarshalIndent(rep, "", "  ")
	compareGolden(t, "testdata/golden/report.json", append(report, '\n'))

	ids, _ := ws.JobIDs()
	if len(ids) != 15 {
		t.Errorf("created %d files, want 15", len(ids))
	}
	for _, id := range ids {
		got, err := os.ReadFile(filepath.Join(ws.Dir, workspace.RelJobPath(id)))
		if err != nil {
			t.Fatal(err)
		}
		compareGolden(t, filepath.Join("testdata/golden/jobs", id+".md"), got)
	}
	if !*update {
		golden, _ := os.ReadDir("testdata/golden/jobs")
		if len(golden) != len(ids) {
			t.Errorf("%d golden files, %d imported", len(golden), len(ids))
		}
	}
}

func TestImportTwiceSkips(t *testing.T) {
	ws := newWorkspace(t)
	if _, err := Import(ws, "testdata/tracker.md", "2026-12-02"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(ws.Dir, workspace.RelJobPath("tidewater-senior-backend-engineer"))
	before, _ := os.ReadFile(path)
	rep, err := Import(ws, "testdata/tracker.md", "2026-12-09")
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Created) != 0 || len(rep.Skipped) != 15 {
		t.Errorf("second import: %d created, %d skipped", len(rep.Created), len(rep.Skipped))
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Error("existing job file modified")
	}
}

func TestImportBadTableWritesNothing(t *testing.T) {
	ws := newWorkspace(t)
	good, _ := os.ReadFile("testdata/tracker.md")
	lines := strings.Split(string(good), "\n")
	// Break the last row of the table: the rows before it must not be written.
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.HasPrefix(lines[i], "| Sable") {
			lines[i] = "| Sable | Extra | broken |"
			break
		}
	}
	bad := filepath.Join(t.TempDir(), "bad.md")
	if err := os.WriteFile(bad, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(ws, bad, "2026-12-02"); err == nil || !strings.Contains(err.Error(), "line 21") {
		t.Fatalf("error %v, want one naming line 21", err)
	}
	if ids, _ := ws.JobIDs(); len(ids) != 0 {
		t.Errorf("files written despite the error: %v", ids)
	}
}

func TestImportInvalidRowWritesNothing(t *testing.T) {
	ws := newWorkspace(t)
	tracker := filepath.Join(t.TempDir(), "t.md")
	table := "| Azienda | Fonte | Ruolo | Dove | IT | Range | Link | STATUS | Note |\n|---|---|---|---|---|---|---|---|---|\n" +
		"| Acme | ETT | Engineer | UK |  |  | https://jobs.lever.co/acme/1 |  |  |\n" +
		"| Beta | ETT | Engineer | UK |  |  | not a link |  |  |\n"
	if err := os.WriteFile(tracker, []byte(table), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Import(ws, tracker, "2026-12-02")
	if err == nil || !strings.Contains(err.Error(), "line 4: url") {
		t.Fatalf("error %v, want one naming line 4 and url", err)
	}
	if ids, _ := ws.JobIDs(); len(ids) != 0 {
		t.Errorf("files written despite the error: %v", ids)
	}
}

func compareGolden(t *testing.T, path string, got []byte) {
	t.Helper()
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("%s differs\n--- got\n%s\n--- want\n%s", path, got, want)
	}
}
