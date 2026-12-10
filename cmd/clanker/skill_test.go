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

	assets "github.com/cdimonaco/job-apply-clanker"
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
	agent := filepath.Join(home, ".claude", "agents", "job-scout.md")
	for _, tc := range []struct {
		argv  []string
		want  string
		agent bool
	}{
		{[]string{"skill", "install"}, filepath.Join(home, ".claude", "skills"), true},
		{[]string{"skill", "install", "--agent", "claude"}, filepath.Join(home, ".claude", "skills"), true},
		{[]string{"skill", "install", "--agent", "codex"}, filepath.Join(home, ".agents", "skills"), false},
		{[]string{"skill", "install", "--dir", custom}, custom, false},
		{[]string{"skill", "install", "--agent", "codex", "--dir", custom}, custom, false},
	} {
		_ = os.RemoveAll(filepath.Dir(agent))
		r := clankerHome(t, home, tc.argv...)
		if r.code != exitOK {
			t.Fatalf("%v: exit %d: %s", tc.argv, r.code, r.stderr)
		}
		for _, name := range assets.Skills {
			if _, err := os.Stat(filepath.Join(tc.want, name, "SKILL.md")); err != nil {
				t.Errorf("%v: %v", tc.argv, err)
			}
			if !strings.Contains(r.stdout, filepath.Join(tc.want, name)) {
				t.Errorf("%v: output %q does not name %s", tc.argv, r.stdout, name)
			}
		}
		if _, err := os.Stat(filepath.Join(tc.want, "job-search", "presets", "backend.md")); err != nil {
			t.Errorf("%v: presets not installed: %v", tc.argv, err)
		}
		if _, err := os.Stat(agent); (err == nil) != tc.agent {
			t.Errorf("%v: agent installed %t, want %t", tc.argv, err == nil, tc.agent)
		}
	}
}

func TestSkillInstallOutput(t *testing.T) {
	home := t.TempDir()
	skills := filepath.Join(home, ".claude", "skills")
	agents := filepath.Join(home, ".claude", "agents")
	r := clankerHome(t, home, "skill", "install")
	want := "installed the job-apply skill in " + skills + "/job-apply\n" +
		"installed the job-search skill in " + skills + "/job-search\n" +
		"installed the job-scout agent in " + agents + "\n"
	if r.stdout != want {
		t.Errorf("stdout %q, want %q", r.stdout, want)
	}
	r = clankerHome(t, home, "skill", "install")
	if want := "the job-apply skill in " + skills + "/job-apply is up to date\n"; !strings.HasPrefix(r.stdout, want) || strings.Count(r.stdout, "up to date") != 3 {
		t.Errorf("stdout %q", r.stdout)
	}
	r = clankerHome(t, home, "--json", "skill", "install")
	var got struct {
		Installed []struct{ Name, Path, Action, Version string }
		Edited    []string
	}
	if err := json.Unmarshal([]byte(r.stdout), &got); err != nil {
		t.Fatalf("%v: %q", err, r.stdout)
	}
	if len(got.Installed) != 3 || got.Edited == nil || len(got.Edited) != 0 {
		t.Fatalf("json %+v", got)
	}
	for i, name := range []string{"job-apply", "job-search", "job-scout"} {
		if it := got.Installed[i]; it.Name != name || it.Action != "up_to_date" || it.Version == "" || it.Path == "" {
			t.Errorf("item %d: %+v", i, it)
		}
	}
}

func TestSkillInstallEdited(t *testing.T) {
	home := t.TempDir()
	clankerHome(t, home, "skill", "install")
	dir := filepath.Join(home, ".claude", "skills", "job-search")
	file := filepath.Join(dir, "SKILL.md")
	if err := os.WriteFile(file, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := clankerHome(t, home, "skill", "install")
	if r.code != exitFail || !strings.Contains(r.stderr, "--force") || !strings.Contains(r.stderr, dir) {
		t.Errorf("exit %d, stderr %q", r.code, r.stderr)
	}
	if !strings.Contains(r.stdout, "the job-scout agent") {
		t.Errorf("the agent was not installed after the failure: %q", r.stdout)
	}
	if data, _ := os.ReadFile(file); string(data) != "mine" {
		t.Errorf("edited skill replaced: %q", data)
	}

	r = clankerHome(t, home, "--json", "skill", "install")
	var got struct {
		Installed []struct{ Name string }
		Edited    []string
	}
	if err := json.Unmarshal([]byte(r.stdout), &got); err != nil || r.code != exitFail {
		t.Fatalf("exit %d, %v: %q", r.code, err, r.stdout)
	}
	if len(got.Edited) != 1 || got.Edited[0] != dir || len(got.Installed) != 2 {
		t.Errorf("json %+v", got)
	}

	r = clankerHome(t, home, "skill", "install", "--force")
	if r.code != exitOK || !strings.Contains(r.stdout, "updated the job-search skill") {
		t.Errorf("force: exit %d, stdout %q, stderr %q", r.code, r.stdout, r.stderr)
	}
}

func TestSkillInstallKeepsAnAgentFileThatIsNotOurs(t *testing.T) {
	home := t.TempDir()
	mine := filepath.Join(home, ".claude", "agents", "job-scout.md")
	if err := os.MkdirAll(filepath.Dir(mine), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mine, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := clankerHome(t, home, "skill", "install")
	if r.code != exitFail || !strings.Contains(r.stderr, filepath.Dir(mine)) {
		t.Errorf("exit %d, stderr %q", r.code, r.stderr)
	}
	if data, _ := os.ReadFile(mine); string(data) != "mine" {
		t.Errorf("the person's agent was replaced: %q", data)
	}
	if _, err := os.Stat(filepath.Join(home, ".claude", "skills", "job-search", "SKILL.md")); err != nil {
		t.Errorf("skills were not installed: %v", err)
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

func TestSkillsNameOnlyRealCommandsAndFlags(t *testing.T) {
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

	var files []string
	err := fs.WalkDir(assets.Assets, ".", func(p string, d fs.DirEntry, err error) error {
		if err == nil && strings.HasSuffix(p, ".md") {
			files = append(files, p)
		}
		return err
	})
	if err != nil || len(files) < 10 {
		t.Fatalf("%d markdown files, %v", len(files), err)
	}
	for _, file := range files {
		data, err := fs.ReadFile(assets.Assets, file)
		if err != nil {
			t.Fatal(err)
		}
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
							t.Errorf("%s names a command that does not exist: %q in %q", file, m[0], line)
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
					t.Errorf("%s names a flag that does not exist: %s in %q", file, f, line)
				}
			}
		}
	}
}

func TestJobApplySkillDrivesTheReviewPage(t *testing.T) {
	data, err := fs.ReadFile(assets.Assets, "skills/job-apply/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	skill := string(data)
	var table string
	for _, line := range strings.Split(skill, "\n") {
		if strings.HasPrefix(line, "| `clanker apply state") {
			table = line
		}
	}
	if table == "" {
		t.Error("the commands table has no row for clanker apply state")
	}
	for _, want := range []string{
		"clanker apply state <id> drafting",
		"clanker apply state <id> ready --json",
		"review_url",
		"clanker events --wait",
		"apply.approved",
		"apply.changes_requested",
		"feedback",
		"cv.base_updated",
		`clanker apply state <id> manual --reason`,
	} {
		if !strings.Contains(skill, want) {
			t.Errorf("the job-apply skill does not mention %q", want)
		}
	}
}

func TestJobApplySkillHasTheListeningMode(t *testing.T) {
	data, err := fs.ReadFile(assets.Assets, "skills/job-apply/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	skill := string(data)
	for _, want := range []string{
		"clanker apply list --state requested --json",
		"clanker apply state <id> none",
		"## Working from the UI",
		"work from the UI",
		"apply.requested",
		"apply.withdrawn",
		"another agent is already waiting",
		"oldest first",
		"`note`",
		"clanker events --wait --timeout 30m",
	} {
		if !strings.Contains(skill, want) {
			t.Errorf("the job-apply skill does not mention %q", want)
		}
	}
}
