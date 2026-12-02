package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

var testNow = func() time.Time { return time.Date(2026, 12, 2, 10, 0, 0, 0, time.Local) }

type result struct {
	code           int
	stdout, stderr string
}

// clanker runs the CLI in-process against dir.
func clanker(t *testing.T, dir string, argv ...string) result {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(argv, env{
		getenv: func(string) string { return "" },
		cwd:    dir,
		now:    testNow,
		stdout: &out,
		stderr: &errOut,
	})
	return result{code, out.String(), errOut.String()}
}

func TestUsageErrors(t *testing.T) {
	dir := t.TempDir()
	for _, argv := range [][]string{
		{"--nope"},
		{"nope"},
		{"version", "extra"},
		{"job", "nope"},
		{"job", "list", "extra"},
	} {
		r := clanker(t, dir, argv...)
		if r.code != exitUsage {
			t.Errorf("%v: exit %d, want %d (stderr %q)", argv, r.code, exitUsage, r.stderr)
		}
	}
}

func TestJSONErrorOnStderr(t *testing.T) {
	r := clanker(t, t.TempDir(), "--json", "--nope")
	var e map[string]string
	if err := json.Unmarshal([]byte(r.stderr), &e); err != nil || e["error"] == "" {
		t.Errorf("stderr is not a JSON error: %q", r.stderr)
	}
	if r.stdout != "" {
		t.Errorf("stdout not empty: %q", r.stdout)
	}
}

func TestVersion(t *testing.T) {
	r := clanker(t, t.TempDir(), "version", "--json")
	var v versionInfo
	if err := json.Unmarshal([]byte(r.stdout), &v); err != nil {
		t.Fatalf("%v: %q", err, r.stdout)
	}
	if v.Version == "" || v.Commit == "" || v.Date == "" {
		t.Errorf("empty field in %+v", v)
	}
}

func TestWorkspaceResolution(t *testing.T) {
	cfg, err := newConfig("", func(string) string { return "/from/env" }, "/cwd", false)
	if err != nil || cfg.Workspace != "/from/env" {
		t.Errorf("env: %+v %v", cfg, err)
	}
	cfg, _ = newConfig("/from/flag", func(string) string { return "/from/env" }, "/cwd", false)
	if cfg.Workspace != "/from/flag" {
		t.Errorf("flag should win: %+v", cfg)
	}
	cfg, _ = newConfig("", func(string) string { return "" }, "/cwd", true)
	if cfg.Workspace != "/cwd" || !cfg.JSON {
		t.Errorf("cwd: %+v", cfg)
	}
	cfg, _ = newConfig("rel", func(string) string { return "" }, "/cwd", false)
	if !strings.HasPrefix(cfg.Workspace, "/") {
		t.Errorf("not absolute: %+v", cfg)
	}
}

func TestNotAWorkspace(t *testing.T) {
	r := clanker(t, t.TempDir(), "import", "tracker.md")
	if r.code != exitFail || !strings.Contains(r.stderr, `clanker init`) {
		t.Errorf("exit %d stderr %q", r.code, r.stderr)
	}
}

func TestInitAndImport(t *testing.T) {
	dir := t.TempDir()
	if r := clanker(t, dir, "init", "--json"); r.code != exitOK || !strings.Contains(r.stdout, `"profile.md"`) {
		t.Fatalf("init: %+v", r)
	}
	r := clanker(t, dir, "import", "../../internal/importer/testdata/tracker.md", "--json")
	if r.code != exitOK {
		t.Fatalf("import: %+v", r)
	}
	var rep struct{ Created, Skipped []string }
	if err := json.Unmarshal([]byte(r.stdout), &rep); err != nil || len(rep.Created) != 15 {
		t.Errorf("report %q (%v)", r.stdout, err)
	}
	if r := clanker(t, dir, "init"); r.code != exitOK || !strings.Contains(r.stdout, "nothing created") {
		t.Errorf("second init: %+v", r)
	}
}
