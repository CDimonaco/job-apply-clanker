package skill

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

func srcFS(body string) fstest.MapFS {
	return fstest.MapFS{
		"SKILL.md":       {Data: []byte(body)},
		"extra/guide.md": {Data: []byte("guide " + body)},
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func install(t *testing.T, src fstest.MapFS, dir, version string, force bool) Result {
	t.Helper()
	res, err := Install(src, dir, version, force)
	if err != nil {
		t.Fatalf("Install: %v", err)
	}
	return res
}

func TestInstallFresh(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "skills", "job-apply")
	res := install(t, srcFS("v1"), dir, "v0.1.0", false)
	if res.Action != ActionInstalled || res.Path != dir || res.Version != "v0.1.0" {
		t.Errorf("result %+v", res)
	}
	if got := read(t, filepath.Join(dir, "extra", "guide.md")); got != "guide v1" {
		t.Errorf("guide = %q", got)
	}
	for _, f := range []string{"SKILL.md", "extra/guide.md", markerFile} {
		fi, err := os.Stat(filepath.Join(dir, f))
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm() != 0o644 {
			t.Errorf("%s mode %v", f, fi.Mode().Perm())
		}
	}
}

func TestInstallUpToDateWritesNothing(t *testing.T) {
	dir := t.TempDir()
	install(t, srcFS("v1"), dir, "v0.1.0", false)
	old := time.Now().Add(-time.Hour)
	paths := []string{"SKILL.md", "extra/guide.md", markerFile}
	for _, f := range paths {
		if err := os.Chtimes(filepath.Join(dir, f), old, old); err != nil {
			t.Fatal(err)
		}
	}
	res := install(t, srcFS("v1"), dir, "v0.2.0", false)
	if res.Action != ActionUpToDate {
		t.Errorf("action %q", res.Action)
	}
	for _, f := range paths {
		fi, _ := os.Stat(filepath.Join(dir, f))
		if !fi.ModTime().Equal(old) {
			t.Errorf("%s was rewritten", f)
		}
	}
}

func TestInstallUpdatesOlderVersion(t *testing.T) {
	dir := t.TempDir()
	install(t, srcFS("v1"), dir, "v0.1.0", false)
	res := install(t, srcFS("v2"), dir, "v0.2.0", false)
	if res.Action != ActionUpdated {
		t.Errorf("action %q", res.Action)
	}
	if got := read(t, filepath.Join(dir, "SKILL.md")); got != "v2" {
		t.Errorf("SKILL.md = %q", got)
	}
	if got := read(t, filepath.Join(dir, markerFile)); !strings.Contains(got, "v0.2.0") {
		t.Errorf("marker = %q", got)
	}
	if res := install(t, srcFS("v2"), dir, "v0.2.0", false); res.Action != ActionUpToDate {
		t.Errorf("second run: %q", res.Action)
	}
}

func TestInstallUpdateAddsAFile(t *testing.T) {
	dir := t.TempDir()
	install(t, srcFS("v1"), dir, "v0.1.0", false)
	v2 := srcFS("v2")
	v2["extra/new.md"] = &fstest.MapFile{Data: []byte("new")}
	if res := install(t, v2, dir, "v0.2.0", false); res.Action != ActionUpdated {
		t.Errorf("action %q", res.Action)
	}
	if got := read(t, filepath.Join(dir, "extra", "new.md")); got != "new" {
		t.Errorf("new.md = %q", got)
	}
}

func TestInstallUpdateKeepsAPersonsFileWithANewName(t *testing.T) {
	dir := t.TempDir()
	install(t, srcFS("v1"), dir, "v0.1.0", false)
	mine := filepath.Join(dir, "extra", "new.md")
	if err := os.WriteFile(mine, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	v2 := srcFS("v2")
	v2["extra/new.md"] = &fstest.MapFile{Data: []byte("new")}
	if _, err := Install(v2, dir, "v0.2.0", false); !errors.As(err, new(EditedError)) {
		t.Errorf("err = %v", err)
	}
	if got := read(t, mine); got != "mine" {
		t.Errorf("the person's file was replaced: %q", got)
	}
}

func TestInstallRefreshesAStaleMarker(t *testing.T) {
	dir := t.TempDir()
	install(t, srcFS("v1"), dir, "v0.1.0", false)
	stale := read(t, filepath.Join(dir, markerFile))
	install(t, srcFS("v2"), dir, "v0.2.0", false)
	// An update interrupted before the marker: v2 files, v1 marker.
	if err := os.WriteFile(filepath.Join(dir, markerFile), []byte(stale), 0o644); err != nil {
		t.Fatal(err)
	}
	if res := install(t, srcFS("v2"), dir, "v0.2.0", false); res.Action != ActionUpToDate {
		t.Errorf("action %q", res.Action)
	}
	if res := install(t, srcFS("v3"), dir, "v0.3.0", false); res.Action != ActionUpdated {
		t.Errorf("next upgrade: %q", res.Action)
	}
}

func TestInstallEditedNeedsForce(t *testing.T) {
	dir := t.TempDir()
	install(t, srcFS("v1"), dir, "v0.1.0", false)
	skillPath := filepath.Join(dir, "SKILL.md")
	if err := os.WriteFile(skillPath, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, src := range []fstest.MapFS{srcFS("v1"), srcFS("v2")} {
		_, err := Install(src, dir, "v0.2.0", false)
		var edited EditedError
		if !errors.As(err, &edited) || edited.Dir != dir || !strings.Contains(err.Error(), "--force") {
			t.Errorf("err = %v", err)
		}
		if got := read(t, skillPath); got != "mine" {
			t.Errorf("edited file replaced: %q", got)
		}
	}
	res := install(t, srcFS("v2"), dir, "v0.2.0", true)
	if res.Action != ActionUpdated || read(t, skillPath) != "v2" {
		t.Errorf("force: %+v", res)
	}
}

func TestInstallWithoutMarker(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte("foreign"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "extra"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "extra", "guide.md"), []byte("foreign"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(srcFS("v1"), dir, "v0.1.0", false); !errors.As(err, new(EditedError)) {
		t.Errorf("err = %v", err)
	}
}

func TestInstallInterrupted(t *testing.T) {
	dir := t.TempDir()
	install(t, srcFS("v1"), dir, "v0.1.0", false)
	if err := os.Remove(filepath.Join(dir, markerFile)); err != nil {
		t.Fatal(err)
	}
	t.Run("same content gets its marker back", func(t *testing.T) {
		res := install(t, srcFS("v1"), dir, "v0.1.0", false)
		if res.Action != ActionUpToDate {
			t.Errorf("action %q", res.Action)
		}
		if _, err := os.Stat(filepath.Join(dir, markerFile)); err != nil {
			t.Errorf("marker not restored: %v", err)
		}
	})
	t.Run("other content is edited", func(t *testing.T) {
		if err := os.Remove(filepath.Join(dir, markerFile)); err != nil {
			t.Fatal(err)
		}
		if _, err := Install(srcFS("v2"), dir, "v0.2.0", false); !errors.As(err, new(EditedError)) {
			t.Errorf("err = %v", err)
		}
	})
	t.Run("a missing file is edited", func(t *testing.T) {
		if err := os.Remove(filepath.Join(dir, "extra", "guide.md")); err != nil {
			t.Fatal(err)
		}
		if _, err := Install(srcFS("v1"), dir, "v0.1.0", false); !errors.As(err, new(EditedError)) {
			t.Errorf("err = %v", err)
		}
	})
}

func TestInstallLeavesOtherFilesAlone(t *testing.T) {
	dir := t.TempDir()
	install(t, srcFS("v1"), dir, "v0.1.0", false)
	notes := filepath.Join(dir, "notes.md")
	if err := os.WriteFile(notes, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if res := install(t, srcFS("v1"), dir, "v0.1.0", false); res.Action != ActionUpToDate {
		t.Errorf("extra file changed the verdict: %q", res.Action)
	}
	if res := install(t, srcFS("v2"), dir, "v0.2.0", false); res.Action != ActionUpdated {
		t.Errorf("action %q", res.Action)
	}
	fi, err := os.Stat(notes)
	if err != nil || fi.Mode().Perm() != 0o600 || read(t, notes) != "mine" {
		t.Errorf("notes.md changed: %v", err)
	}
}

func TestInstallNotWritable(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores permissions")
	}
	parent := t.TempDir()
	if err := os.Chmod(parent, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o700) })
	dir := filepath.Join(parent, "job-apply")
	if _, err := Install(srcFS("v1"), dir, "v0.1.0", false); err == nil {
		t.Fatal("want an error")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Errorf("folder left behind: %v", err)
	}
}
