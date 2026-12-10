package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func cvWorkspace(t *testing.T) string {
	t.Helper()
	dir := seeded(t)
	if err := os.MkdirAll(filepath.Join(dir, "applications", "cobalt-data-go-sdk"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "applications", "cobalt-data-go-sdk", "cv.md"), "# Jane Doe\n\n## Experience\n\n- Built SDKs\n")
	return dir
}

func write(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCVHTML(t *testing.T) {
	dir := cvWorkspace(t)
	r := clanker(t, dir, "cv", "html", "applications/cobalt-data-go-sdk/cv.md", "--lang", "it", "--json")
	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	var out cvHTMLOutput
	if err := json.Unmarshal([]byte(r.stdout), &out); err != nil || out.File != "applications/cobalt-data-go-sdk/cv.html" {
		t.Fatalf("%v %q", err, r.stdout)
	}
	data, err := os.ReadFile(filepath.Join(dir, out.File))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `<html lang="it">`) || !strings.Contains(string(data), "<h1>Jane Doe</h1>") {
		t.Errorf("page:\n%s", data)
	}

	write(t, filepath.Join(dir, "applications", "cobalt-data-go-sdk", "cv.md"), "# Jane Roe\n")
	if r := clanker(t, dir, "cv", "html", "applications/cobalt-data-go-sdk/cv.md"); r.code != exitOK || r.stdout != "applications/cobalt-data-go-sdk/cv.html\n" {
		t.Fatalf("%+v", r)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, out.File)); !strings.Contains(string(data), "Jane Roe") || !strings.Contains(string(data), `lang="en"`) {
		t.Error("the older file was not replaced")
	}
	entries, _ := os.ReadDir(filepath.Join(dir, "applications", "cobalt-data-go-sdk"))
	if len(entries) != 2 {
		t.Errorf("leftover files: %v", entries)
	}
}

func TestCVHTMLAbsolutePathInsideWorkspace(t *testing.T) {
	dir := cvWorkspace(t)
	if r := clanker(t, dir, "cv", "html", filepath.Join(dir, "applications", "cobalt-data-go-sdk", "cv.md")); r.code != exitOK {
		t.Errorf("%+v", r)
	}
}

func TestCVHTMLUsageErrors(t *testing.T) {
	dir := cvWorkspace(t)
	for _, argv := range [][]string{
		{"cv", "html", "applications/cobalt-data-go-sdk/cv.txt"},
		{"cv", "html", "applications/cobalt-data-go-sdk/cv.md", "--lang", "en_US"},
		{"cv", "html", "applications/cobalt-data-go-sdk/cv.md", "--lang", `en"><script>`},
		{"cv", "html", "applications/cobalt-data-go-sdk/cv.md", "--lang", ""},
		{"cv", "html"},
		{"cv", "nothing"},
	} {
		if r := clanker(t, dir, argv...); r.code != exitUsage {
			t.Errorf("%v: %+v", argv, r)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "applications", "cobalt-data-go-sdk", "cv.html")); err == nil {
		t.Error("a refused call wrote a file")
	}
}

func TestCVHTMLRefusals(t *testing.T) {
	dir := cvWorkspace(t)
	outside := t.TempDir()
	write(t, filepath.Join(outside, "secret.md"), "# Not mine\n")
	write(t, filepath.Join(outside, "secret.txt"), "data")
	write(t, filepath.Join(dir, "notes.txt"), "data")
	app := filepath.Join(dir, "applications")
	for name, link := range map[string][2]string{
		"link-outside.md":     {filepath.Join(outside, "secret.md"), "outside"},
		"link-to-text.md":     {filepath.Join(dir, "notes.txt"), "not markdown"},
		"link-outside-dir.md": {outside, "dir outside"},
	} {
		if err := os.Symlink(link[0], filepath.Join(app, name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(outside, filepath.Join(app, "linkdir")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(app, "folder.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(app, "pipe.md"), 0o644); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(app, "big.md"), strings.Repeat("a", maxCVSize+1))
	write(t, filepath.Join(app, "exact.md"), strings.Repeat("a", maxCVSize))

	for _, path := range []string{
		"applications/link-outside.md",
		"applications/link-to-text.md",
		"applications/link-outside-dir.md",
		"applications/linkdir/secret.md",
		"applications/../../" + filepath.Base(outside) + "/secret.md",
		"../" + filepath.Base(outside) + "/secret.md",
		filepath.Join(outside, "secret.md"),
		"applications/folder.md",
		"applications/pipe.md",
		"applications/big.md",
		"applications/missing.md",
	} {
		r := clanker(t, dir, "cv", "html", path)
		if r.code != exitFail {
			t.Errorf("%s: %+v", path, r)
		}
	}
	for _, p := range []string{filepath.Join(outside, "secret.html"), filepath.Join(app, "link-outside.html"), filepath.Join(app, "big.html"), filepath.Join(app, "pipe.html")} {
		if _, err := os.Lstat(p); err == nil {
			t.Errorf("%s was written", p)
		}
	}
	if r := clanker(t, dir, "cv", "html", "applications/exact.md"); r.code != exitOK {
		t.Errorf("a file of exactly 1 MiB is fine: %+v", r)
	}
}

func TestCVHTMLSymlinkInsideWorkspaceIsFine(t *testing.T) {
	dir := cvWorkspace(t)
	app := filepath.Join(dir, "applications")
	if err := os.Symlink(filepath.Join(app, "cobalt-data-go-sdk", "cv.md"), filepath.Join(app, "latest.md")); err != nil {
		t.Fatal(err)
	}
	r := clanker(t, dir, "cv", "html", "applications/latest.md", "--json")
	if r.code != exitOK || !strings.Contains(r.stdout, "applications/cobalt-data-go-sdk/cv.html") {
		t.Errorf("%+v", r)
	}
}

func TestCVHTMLWorkspaceThroughASymlink(t *testing.T) {
	dir := cvWorkspace(t)
	link := filepath.Join(t.TempDir(), "ws")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	if r := clanker(t, link, "cv", "html", "applications/cobalt-data-go-sdk/cv.md"); r.code != exitOK {
		t.Errorf("%+v", r)
	}
}
