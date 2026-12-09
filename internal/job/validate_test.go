package job

import (
	"strings"
	"testing"
)

func validJob(t *testing.T) (Job, string) {
	t.Helper()
	j, body, err := Parse(read(t, "testdata/canonical.md"))
	if err != nil {
		t.Fatal(err)
	}
	return j, body
}

func TestValidateValid(t *testing.T) {
	j, body := validJob(t)
	if ps := Validate("jobs/x.md", j.ID, j, body); len(ps) != 0 {
		t.Errorf("valid job has problems: %v", ps)
	}
	h, hbody, err := Parse(read(t, "testdata/handwritten.md"))
	if err != nil {
		t.Fatal(err)
	}
	if ps := Validate("jobs/x.md", h.ID, h, hbody); len(ps) != 0 {
		t.Errorf("handwritten job has problems: %v", ps)
	}
}

func TestValidateRules(t *testing.T) {
	tests := []struct {
		field  string
		mutate func(*Job, *string)
	}{
		{"id", func(j *Job, _ *string) { j.ID = "Bad Id" }},
		{"id", func(j *Job, _ *string) { j.ID = "other-id" }},
		{"company", func(j *Job, _ *string) { j.Company = " " }},
		{"title", func(j *Job, _ *string) { j.Title = "" }},
		{"url", func(j *Job, _ *string) { j.URL = "jobs.ashbyhq.com/x" }},
		{"url", func(j *Job, _ *string) { j.URL = "ftp://x/y" }},
		{"url", func(j *Job, _ *string) { j.URL = "https://example.com/$(id)" }},
		{"url", func(j *Job, _ *string) { j.URL = "https://example.com/`id`" }},
		{"url", func(j *Job, _ *string) { j.URL = "https://example.com/'x" }},
		{"ats", func(j *Job, _ *string) { j.ATS = "workable" }},
		{"ats_ref", func(j *Job, _ *string) { j.ATSRef = "" }},
		{"source", func(j *Job, _ *string) { j.Source = "linkedin" }},
		{"locations", func(j *Job, _ *string) { j.Locations = nil }},
		{"locations", func(j *Job, _ *string) { j.Locations = []string{"GBR"} }},
		{"locations", func(j *Job, _ *string) { j.Locations = []string{"gb"} }},
		{"remote", func(j *Job, _ *string) { j.Remote = "anywhere" }},
		{"comp.min", func(j *Job, _ *string) { j.Comp.Min = new(int64(-1)) }},
		{"comp.max", func(j *Job, _ *string) { j.Comp.Max = new(int64(1)) }},
		{"comp.currency", func(j *Job, _ *string) { j.Comp.Currency = nil }},
		{"comp.currency", func(j *Job, _ *string) { j.Comp.Currency = new("$") }},
		{"comp.period", func(j *Job, _ *string) { j.Comp.Period = "week" }},
		{"status", func(j *Job, _ *string) { j.Status = "DONE" }},
		{"status", func(j *Job, _ *string) { j.Status = Rejected }},
		{"apply.state", func(j *Job, _ *string) { j.Apply = &Apply{State: "sent"} }},
		{"history", func(j *Job, _ *string) { j.History = nil }},
		{"history[1].at", func(j *Job, _ *string) { j.History[1].At = "2026-11-01" }},
		{"history[0].at", func(j *Job, _ *string) { j.History[0].At = "20/11/2026" }},
		{"history[0].status", func(j *Job, _ *string) { j.History[0].Status = "SENT" }},
		{"first_seen", func(j *Job, _ *string) { j.FirstSeen = "" }},
		{"last_seen", func(j *Job, _ *string) { j.LastSeen = "2026-13-01" }},
		{"last_seen", func(j *Job, _ *string) { j.LastSeen = "2026-12-01" }},
		{"agent_trap", func(j *Job, _ *string) { j.AgentTrap = []string{"a", "b", "c", "d", "e", "f"} }},
		{"agent_trap[1]", func(j *Job, _ *string) { j.AgentTrap = []string{"a", " "} }},
		{"agent_trap[0]", func(j *Job, _ *string) { j.AgentTrap = []string{strings.Repeat("x", 301)} }},
		{"body", func(_ *Job, b *string) { *b = "\n## Descr\n" }},
		{"body", func(_ *Job, b *string) { *b = "\nsee ## Description\n" }},
	}
	for _, tt := range tests {
		j, body := validJob(t)
		tt.mutate(&j, &body)
		ps := Validate("jobs/tidewater-senior-backend-engineer.md", "tidewater-senior-backend-engineer", j, body)
		found := false
		for _, p := range ps {
			if p.Field == tt.field && p.File == "jobs/tidewater-senior-backend-engineer.md" && p.Message != "" {
				found = true
			}
		}
		if !found {
			t.Errorf("rule %s: no problem reported, got %v", tt.field, ps)
		}
	}
}

func TestValidateReportsAll(t *testing.T) {
	j, _ := validJob(t)
	j.Status = "DONE"
	j.Remote = "x"
	ps := Validate("jobs/x.md", j.ID, j, "")
	fields := []string{}
	for _, p := range ps {
		fields = append(fields, p.Field)
	}
	got := strings.Join(fields, ",")
	for _, f := range []string{"remote", "status", "body"} {
		if !strings.Contains(got, f) {
			t.Errorf("missing %s in %s", f, got)
		}
	}
}
