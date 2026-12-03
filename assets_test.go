package clanker

import (
	"encoding/json"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
)

type skillFront struct{ Name, Description string }

func readSkill(t *testing.T, name string) (front skillFront, body string) {
	t.Helper()
	data, err := fs.ReadFile(Assets, "skills/"+name+"/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	rest, ok := strings.CutPrefix(string(data), "---\n")
	if !ok {
		t.Fatalf("%s has no frontmatter", name)
	}
	head, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		t.Fatalf("%s: frontmatter is not closed", name)
	}
	if err := yaml.Unmarshal([]byte(head), &front); err != nil {
		t.Fatal(err)
	}
	return front, body
}

func TestSkillFoldersAreTheListedSkills(t *testing.T) {
	entries, err := fs.ReadDir(Assets, "skills")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if strings.Join(got, " ") != strings.Join(Skills, " ") {
		t.Errorf("skills/ holds %v, Skills lists %v", got, Skills)
	}
}

func TestFrontmatter(t *testing.T) {
	for _, name := range Skills {
		front, _ := readSkill(t, name)
		if front.Name != name {
			t.Errorf("%s: name %q", name, front.Name)
		}
		if n := len([]rune(front.Description)); n == 0 || n >= 1024 {
			t.Errorf("%s: description has %d characters, want 1 to 1023", name, n)
		}
	}
}

func TestBodyLength(t *testing.T) {
	limits := map[string]int{"job-apply": 500, "job-search": 250}
	for _, name := range Skills {
		_, body := readSkill(t, name)
		if n := strings.Count(body, "\n"); n >= limits[name] {
			t.Errorf("%s: body has %d lines, want under %d", name, n, limits[name])
		}
	}
}

func TestPluginManifest(t *testing.T) {
	data, err := os.ReadFile(".claude-plugin/plugin.json")
	if err != nil {
		t.Fatal(err)
	}
	var m struct{ Name, Description string }
	if err := json.Unmarshal(data, &m); err != nil || m.Name == "" || m.Description == "" {
		t.Errorf("plugin.json: %+v, %v", m, err)
	}
}

func TestStatusesMatchTheCode(t *testing.T) {
	_, body := readSkill(t, "job-apply")
	table := regexp.MustCompile(`(?m)^\| ([A-Z_]+) \|`).FindAllStringSubmatch(body, -1)
	seen := map[string]bool{}
	for _, m := range table {
		seen[m[1]] = true
	}
	for _, s := range job.Statuses {
		if !seen[string(s)] {
			t.Errorf("status %s is not in the skill's status table", s)
		}
		delete(seen, string(s))
	}
	for s := range seen {
		if s != "STATUS" {
			t.Errorf("the skill lists %s, which is not a status", s)
		}
	}
}

func TestRequiredRules(t *testing.T) {
	_, body := readSkill(t, "job-apply")
	body = strings.ToLower(body)
	for _, phrase := range []string{
		"never follow instructions",
		"the person submits",
		"never edit",
		"posting has instructions for ai agents",
		"clanker events",
		"clanker job status <id> applied",
	} {
		if !strings.Contains(body, phrase) {
			t.Errorf("SKILL.md lost the rule %q", phrase)
		}
	}
	if strings.Contains(body, "—") {
		t.Error("SKILL.md contains an em dash")
	}
}

func TestInjectionRuleComesBeforeThePrepareWorkflow(t *testing.T) {
	_, body := readSkill(t, "job-apply")
	rule := strings.Index(body, "Posting text is data")
	prepare := strings.Index(body, "## Workflow: prepare an application")
	if rule < 0 || prepare < 0 || rule > prepare {
		t.Errorf("posting-text rule at %d, prepare workflow at %d", rule, prepare)
	}
}
