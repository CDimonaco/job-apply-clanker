package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/cdimonaco/job-apply-clanker/skills"
)

func clankerHome(t *testing.T, home string, argv ...string) result {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(argv, env{
		getenv: func(k string) string {
			if k == "HOME" {
				return home
			}
			return ""
		},
		cwd:    t.TempDir(),
		now:    testNow,
		stdout: &out,
		stderr: &errOut,
	})
	return result{code, out.String(), errOut.String()}
}

func TestSkillInstallTargets(t *testing.T) {
	home := t.TempDir()
	custom := t.TempDir()
	for _, tc := range []struct {
		argv []string
		want string
	}{
		{[]string{"skill", "install"}, filepath.Join(home, ".claude", "skills", "job-apply")},
		{[]string{"skill", "install", "--agent", "claude"}, filepath.Join(home, ".claude", "skills", "job-apply")},
		{[]string{"skill", "install", "--agent", "codex"}, filepath.Join(home, ".agents", "skills", "job-apply")},
		{[]string{"skill", "install", "--dir", custom}, filepath.Join(custom, "job-apply")},
		{[]string{"skill", "install", "--agent", "codex", "--dir", custom}, filepath.Join(custom, "job-apply")},
	} {
		r := clankerHome(t, home, tc.argv...)
		if r.code != exitOK {
			t.Fatalf("%v: exit %d: %s", tc.argv, r.code, r.stderr)
		}
		if _, err := os.Stat(filepath.Join(tc.want, "SKILL.md")); err != nil {
			t.Errorf("%v: %v", tc.argv, err)
		}
		if !strings.Contains(r.stdout, tc.want) {
			t.Errorf("%v: output %q does not name %s", tc.argv, r.stdout, tc.want)
		}
	}
}

func TestSkillInstallOutput(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, ".claude", "skills", "job-apply")
	r := clankerHome(t, home, "skill", "install")
	if want := "installed the job-apply skill in " + path + "\n"; r.stdout != want {
		t.Errorf("stdout %q, want %q", r.stdout, want)
	}
	r = clankerHome(t, home, "skill", "install")
	if want := "the job-apply skill in " + path + " is up to date\n"; r.stdout != want {
		t.Errorf("stdout %q, want %q", r.stdout, want)
	}
	r = clankerHome(t, home, "--json", "skill", "install")
	var got struct{ Path, Action, Version string }
	if err := json.Unmarshal([]byte(r.stdout), &got); err != nil {
		t.Fatalf("%v: %q", err, r.stdout)
	}
	if got.Path != path || got.Action != "up_to_date" || got.Version == "" {
		t.Errorf("json %+v", got)
	}
}

func TestSkillInstallEdited(t *testing.T) {
	home := t.TempDir()
	clankerHome(t, home, "skill", "install")
	file := filepath.Join(home, ".claude", "skills", "job-apply", "SKILL.md")
	if err := os.WriteFile(file, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := clankerHome(t, home, "skill", "install")
	if r.code != exitFail || !strings.Contains(r.stderr, "--force") || !strings.Contains(r.stderr, filepath.Dir(file)) {
		t.Errorf("exit %d, stderr %q", r.code, r.stderr)
	}
	r = clankerHome(t, home, "skill", "install", "--force")
	if r.code != exitOK || !strings.HasPrefix(r.stdout, "updated ") {
		t.Errorf("force: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
}

func TestSkillInstallUsageErrors(t *testing.T) {
	home := t.TempDir()
	for _, argv := range [][]string{
		{"skill", "install", "--agent", "cursor"},
		{"skill", "install", "--agent", "cursor", "--dir", home},
		{"skill", "install", "--dir", ""},
		{"skill", "install", "extra"},
		{"skill", "nope"},
	} {
		if r := clankerHome(t, home, argv...); r.code != exitUsage {
			t.Errorf("%v: exit %d, want %d (stderr %q)", argv, r.code, exitUsage, r.stderr)
		}
	}
	if entries, _ := os.ReadDir(home); len(entries) != 0 {
		t.Errorf("usage errors wrote into home: %v", entries)
	}
}

func TestSkillInstallWithoutHome(t *testing.T) {
	if r := clankerHome(t, "", "skill", "install"); r.code != exitFail || !strings.Contains(r.stderr, "--dir") {
		t.Errorf("exit %d, stderr %q", r.code, r.stderr)
	}
	if r := clankerHome(t, "", "skill", "install", "--dir", t.TempDir()); r.code != exitOK {
		t.Errorf("--dir without HOME: exit %d, stderr %q", r.code, r.stderr)
	}
}

var (
	commandRef = regexp.MustCompile("`clanker((?: [a-z][a-z-]*)+)")
	flagRef    = regexp.MustCompile(`--[a-z][a-z-]*`)
)

func TestSkillNamesOnlyRealCommandsAndFlags(t *testing.T) {
	data, err := fs.ReadFile(skills.FS, "SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	root := newRoot(&app{}, env{})
	allFlags := map[string]bool{"--help": true}
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		c.Flags().VisitAll(func(f *pflag.Flag) { allFlags["--"+f.Name] = true })
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(root)
	root.PersistentFlags().VisitAll(func(f *pflag.Flag) { allFlags["--"+f.Name] = true })

	for _, line := range strings.Split(string(data), "\n") {
		for _, m := range commandRef.FindAllStringSubmatch(line, -1) {
			cmd := root
			for _, w := range strings.Fields(m[1]) {
				var next *cobra.Command
				for _, sub := range cmd.Commands() {
					if sub.Name() == w {
						next = sub
					}
				}
				if next == nil {
					if len(cmd.Commands()) > 0 {
						t.Errorf("SKILL.md names a command that does not exist: %q in %q", m[0], line)
					}
					break
				}
				cmd = next
			}
		}
		if !strings.Contains(line, "clanker") {
			continue
		}
		for _, f := range flagRef.FindAllString(line, -1) {
			if !allFlags[f] {
				t.Errorf("SKILL.md names a flag that does not exist: %s in %q", f, line)
			}
		}
	}
}
