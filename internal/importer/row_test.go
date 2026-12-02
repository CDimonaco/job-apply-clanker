package importer

import (
	"fmt"
	"testing"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
)

func TestDetectATS(t *testing.T) {
	tests := []struct{ link, ats, ref string }{
		{"https://jobs.ashbyhq.com/tidewater/00000000-0000-4000-8000-000000000001", "ashby", "00000000-0000-4000-8000-000000000001"},
		{"https://jobs.ashbyhq.com/Elmworks/a1b2c3d4/application", "ashby", "a1b2c3d4"},
		{"https://job-boards.greenhouse.io/cobalt-data/jobs/5512345004", "greenhouse", "5512345004"},
		{"https://boards.greenhouse.io/acme/jobs/123?gh_src=x", "greenhouse", "123"},
		{"https://boards.greenhouse.io/embed/job_app?for=acme&gh_jid=456", "greenhouse", "456"},
		{"https://jobs.lever.co/acme/7f1c-22/apply", "lever", "7f1c-22"},
		{"https://soren.wd3.myworkdayjobs.com/en-US/careers/job/Remote/Engineer_R123", "workday", "Engineer_R123"},
		{"https://careers.elmwood.example/jobs/1234", "other", ""},
		{"not a url %%", "other", ""},
	}
	for _, tt := range tests {
		ats, ref := detectATS(tt.link)
		if ats != tt.ats || ref != tt.ref {
			t.Errorf("detectATS(%q) = %q %q, want %q %q", tt.link, ats, ref, tt.ats, tt.ref)
		}
	}
}

func TestMapStatus(t *testing.T) {
	tests := []struct {
		in       string
		want     job.Status
		warnings int
	}{
		{"", job.NotApplied, 0},
		{"APPLIED", job.Applied, 0},
		{"IN PROGRESS", job.InProgress, 0},
		{"in progress", job.InProgress, 0},
		{"OFFER", job.Offer, 0},
		{"REJECTED", job.Rejected, 0},
		{"DECLINED", job.Declined, 0},
		{"GHOSTED", job.NotApplied, 1},
	}
	for _, tt := range tests {
		got, w := mapStatus(tt.in)
		if got != tt.want || len(w) != tt.warnings {
			t.Errorf("mapStatus(%q) = %s %v", tt.in, got, w)
		}
	}
}

func TestNoteHistory(t *testing.T) {
	got := noteHistory("2026-11-20: applied; 2026-11-10: referral from Sam; follow up soon; 2027-01-01: typo date", job.InProgress, "2026-12-02")
	want := []job.HistoryEntry{
		{At: "2026-11-10", Status: job.InProgress, Note: "referral from Sam"},
		{At: "2026-11-20", Status: job.InProgress, Note: "applied"},
		{At: "2026-12-02", Status: job.InProgress, Note: "follow up soon"},
		{At: "2026-12-02", Status: job.InProgress, Note: "2027-01-01: typo date"},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("got %v\nwant %v", got, want)
	}
	if noteHistory("", job.NotApplied, "2026-12-02") != nil {
		t.Error("empty note should give no entries")
	}
}

func TestMapRow(t *testing.T) {
	r := Row{Line: 3, Cells: []string{"Acme", "ETT", "Engineer", "UK, Sofia e altri 2", "sì", "$100K – $150K", "https://jobs.lever.co/acme/abc", "GHOSTED", "2026-11-01: applied"}}
	j, warnings, err := mapRow(r, "2026-12-02")
	if err != nil {
		t.Fatal(err)
	}
	if j.Source != "ett" || j.ATS != "lever" || j.ATSRef != "abc" || j.Remote != "remote" || !j.Italy || j.LocationsRaw != "UK, Sofia e altri 2" {
		t.Errorf("job %+v", j)
	}
	if fmt.Sprint(j.Locations) != "[GB BG IT]" || j.Status != job.NotApplied || len(warnings) != 2 {
		t.Errorf("locations %v status %s warnings %v", j.Locations, j.Status, warnings)
	}
	last := j.History[len(j.History)-1]
	if len(j.History) != 2 || last.Note != `imported from tracker (tracker STATUS was "GHOSTED")` || last.At != "2026-12-02" {
		t.Errorf("history %v", j.History)
	}
	if _, _, err := mapRow(Row{Cells: []string{"A", "Other", "B", "", "", "", "", "", ""}}, "2026-12-02"); err == nil {
		t.Error("unknown Fonte should fail")
	}
}
