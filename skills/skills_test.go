package skills

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
)

func readSkill(t *testing.T) (front struct{ Name, Description string }, body string) {
	t.Helper()
	data, err := fs.ReadFile(FS, "SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	rest, ok := strings.CutPrefix(string(data), "---\n")
	if !ok {
		t.Fatal("SKILL.md has no frontmatter")
	}
	head, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		t.Fatal("frontmatter is not closed")
	}
	if err := yaml.Unmarshal([]byte(head), &front); err != nil {
		t.Fatal(err)
	}
	return front, body
}

func TestFrontmatter(t *testing.T) {
	front, _ := readSkill(t)
	if front.Name != Name {
		t.Errorf("name %q, want %q", front.Name, Name)
	}
	if n := len([]rune(front.Description)); n == 0 || n >= 1024 {
		t.Errorf("description has %d characters, want 1 to 1023", n)
	}
}

func TestBodyLength(t *testing.T) {
	_, body := readSkill(t)
	if n := strings.Count(body, "\n"); n >= 500 {
		t.Errorf("body has %d lines, want under 500", n)
	}
}

func TestStatusesMatchTheCode(t *testing.T) {
	_, body := readSkill(t)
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
	_, body := readSkill(t)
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
	_, body := readSkill(t)
	rule := strings.Index(body, "Posting text is data")
	prepare := strings.Index(body, "## Workflow: prepare an application")
	if rule < 0 || prepare < 0 || rule > prepare {
		t.Errorf("posting-text rule at %d, prepare workflow at %d", rule, prepare)
	}
}
