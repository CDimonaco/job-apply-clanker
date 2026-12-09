package ats

import "testing"

func TestDetect(t *testing.T) {
	tests := []struct{ link, ats, org, ref string }{
		{"https://jobs.ashbyhq.com/tidewater/00000000-0000-4000-8000-000000000001", "ashby", "tidewater", "00000000-0000-4000-8000-000000000001"},
		{"https://jobs.ashbyhq.com/Elmworks/a1b2c3d4/application", "ashby", "Elmworks", "a1b2c3d4"},
		{"https://job-boards.greenhouse.io/cobalt-data/jobs/5512345004", "greenhouse", "cobalt-data", "5512345004"},
		{"https://boards.greenhouse.io/acme/jobs/123?gh_src=x", "greenhouse", "acme", "123"},
		{"https://boards.greenhouse.io/embed/job_app?for=acme&gh_jid=456", "greenhouse", "acme", "456"},
		{"https://jobs.lever.co/acme/7f1c-22/apply", "lever", "acme", "7f1c-22"},
		{"https://soren.wd3.myworkdayjobs.com/en-US/careers/job/Remote/Engineer_R123", "workday", "", "Engineer_R123"},
		{"https://jobs.ashbyhq.com/elmwood", "ashby", "elmwood", ""},
		{"https://job-boards.greenhouse.io/Elmwood/", "greenhouse", "Elmwood", ""},
		{"https://boards.greenhouse.io/embed/job_board?for=acme", "greenhouse", "acme", ""},
		{"https://boards.greenhouse.io/embed/job_board", "other", "", ""},
		{"https://jobs.lever.co/kestrel", "lever", "kestrel", ""},
		{"https://careers.elmwood.example/jobs/1234", "other", "", ""},
		{"not a url %%", "other", "", ""},
	}
	for _, tt := range tests {
		ats, org, ref := Detect(tt.link)
		if ats != tt.ats || org != tt.org || ref != tt.ref {
			t.Errorf("Detect(%q) = %q %q %q, want %q %q %q", tt.link, ats, org, ref, tt.ats, tt.org, tt.ref)
		}
	}
}

func TestBoardID(t *testing.T) {
	tests := []struct {
		link, id string
		ok       bool
	}{
		{"https://jobs.ashbyhq.com/Elmwood", "ashby:elmwood", true},
		{"https://jobs.ashbyhq.com/elmwood/00000000-0000-4000-8000-000000000001", "ashby:elmwood", true},
		{"https://job-boards.greenhouse.io/cobalt-data/jobs/5512345004", "greenhouse:cobalt-data", true},
		{"https://jobs.lever.co/Kestrel/apply", "lever:kestrel", true},
		{"https://jobs.lever.co/kestrel$(id)", "", false},
		{"https://jobs.lever.co/ke strel", "", false},
		{"https://jobs.lever.co/..", "", false},
		{"ftp://jobs.lever.co/kestrel", "", false},
		{"https://careers.elmwood.example/jobs/1234", "", false},
		{"https://soren.wd3.myworkdayjobs.com/en-US/careers/job/Remote/Engineer_R123", "", false},
	}
	for _, tt := range tests {
		if id, ok := BoardID(tt.link); id != tt.id || ok != tt.ok {
			t.Errorf("BoardID(%q) = %q %v, want %q %v", tt.link, id, ok, tt.id, tt.ok)
		}
	}
}
