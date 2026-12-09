package ats

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

const boardAshby = `{"jobs":[
 {"id":"a1","title":"Platform Engineer","location":"EMEA","address":{"postalAddress":{"addressCountry":"Germany"}},
  "workplaceType":"Remote","publishedAt":"2026-12-01T09:30:00.000+00:00","jobUrl":"https://jobs.ashbyhq.com/elmwood/a1"},
 {"id":"a2","title":"Designer","location":"Lisbon","isRemote":true,"jobUrl":"https://jobs.ashbyhq.com/elmwood/a2"}
]}`

func TestListAshby(t *testing.T) {
	s := &stub{routes: map[string]string{"/posting-api/job-board/Elmwood": boardAshby}}
	c := newClient(t, s)
	got, err := c.ListBoard(context.Background(), "ashby", "Elmwood")
	if err != nil || len(got) != 2 {
		t.Fatalf("%+v %v", got, err)
	}
	p := got[0]
	if p.ID != "a1" || p.Title != "Platform Engineer" || p.URL != "https://jobs.ashbyhq.com/elmwood/a1" || p.Remote != "remote" ||
		p.Published != "2026-12-01" || fmt.Sprint(p.Locations) != "[EMEA]" || p.LocationsRaw != "EMEA" {
		t.Errorf("first %+v", p)
	}
	if got[1].Remote != "remote" || got[1].Published != "" || fmt.Sprint(got[1].Locations) != "[PT]" {
		t.Errorf("second %+v", got[1])
	}
	if _, err := c.ListBoard(context.Background(), "ashby", "elmwood"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Fetch(context.Background(), "ashby", "ELMWOOD", "a1"); err != nil {
		t.Fatal(err)
	}
	if len(s.hits) != 1 {
		t.Errorf("a board is read once per run, whatever the case of its name: %v", s.hits)
	}
}

func TestListGreenhouse(t *testing.T) {
	body := `{"jobs":[{"id":5512345004,"title":"Backend Engineer","absolute_url":"https://job-boards.greenhouse.io/cobalt/jobs/5512345004",
 "location":{"name":"Remote - Germany"},"updated_at":"2026-12-05T10:00:00-05:00","first_published":"2026-11-20T08:00:00-05:00"}]}`
	s := &stub{routes: map[string]string{"/v1/boards/cobalt/jobs": body}}
	c := newClient(t, s)
	got, err := c.ListBoard(context.Background(), "greenhouse", "cobalt")
	if err != nil || len(got) != 1 {
		t.Fatalf("%+v %v", got, err)
	}
	p := got[0]
	if p.ID != "5512345004" || p.Title != "Backend Engineer" || p.Published != "2026-11-20" || fmt.Sprint(p.Locations) != "[DE]" {
		t.Errorf("posting %+v", p)
	}
}

func TestListLever(t *testing.T) {
	body := `[{"id":"7f1c-22","text":"Site Reliability Engineer","hostedUrl":"https://jobs.lever.co/kestrel/7f1c-22","createdAt":1764576000000,
 "country":"GB","categories":{"location":"London","allLocations":["London","Remote, Ireland"]},"workplaceType":"hybrid"}]`
	c := newClient(t, &stub{routes: map[string]string{"/v0/postings/kestrel": body}})
	got, err := c.ListBoard(context.Background(), "lever", "kestrel")
	if err != nil || len(got) != 1 {
		t.Fatalf("%+v %v", got, err)
	}
	p := got[0]
	if p.ID != "7f1c-22" || p.Title != "Site Reliability Engineer" || p.URL != "https://jobs.lever.co/kestrel/7f1c-22" || p.Remote != "hybrid" ||
		p.Published != "2025-12-01" || fmt.Sprint(p.Locations) != "[GB IE]" {
		t.Errorf("posting %+v", p)
	}
}

func TestListEmptyBoardIsNotAnError(t *testing.T) {
	c := newClient(t, &stub{routes: map[string]string{
		"/posting-api/job-board/quiet": `{"jobs":[]}`,
		"/v1/boards/quiet/jobs":        `{"jobs":[]}`,
		"/v0/postings/quiet":           `[]`,
	}})
	for _, name := range []string{"ashby", "greenhouse", "lever"} {
		got, err := c.ListBoard(context.Background(), name, "quiet")
		if err != nil || len(got) != 0 {
			t.Errorf("%s: %+v %v", name, got, err)
		}
	}
}

func TestListMissingListIsAnError(t *testing.T) {
	c := newClient(t, &stub{routes: map[string]string{
		"/posting-api/job-board/odd": `{"error":"x"}`,
		"/v1/boards/odd/jobs":        `{"error":"x"}`,
		"/v0/postings/odd":           `{"ok":false}`,
		"/v0/postings/null":          `null`,
	}})
	for _, tt := range []struct{ name, org string }{{"ashby", "odd"}, {"greenhouse", "odd"}, {"lever", "odd"}, {"lever", "null"}} {
		got, err := c.ListBoard(context.Background(), tt.name, tt.org)
		if err == nil || got != nil || !strings.Contains(err.Error(), "not a job board") {
			t.Errorf("%s/%s: %+v %v", tt.name, tt.org, got, err)
		}
	}
}

func TestListUnknownBoardAndFailures(t *testing.T) {
	c := newClient(t, &stub{status: map[string]int{"/v0/postings/down": 503}})
	for _, name := range []string{"ashby", "greenhouse", "lever"} {
		_, err := c.ListBoard(context.Background(), name, "nowhere")
		if err == nil || !strings.Contains(err.Error(), `has no board "nowhere"`) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := c.ListBoard(context.Background(), "lever", "down"); err == nil || !strings.Contains(err.Error(), "lever answered 503") {
		t.Errorf("503: %v", err)
	}
	if _, err := c.ListBoard(context.Background(), "lever", "../x"); err == nil {
		t.Error("a name that cannot be part of a request must be refused")
	}
	if _, err := c.ListBoard(context.Background(), "workday", "x"); !errors.Is(err, ErrUnsupported) {
		t.Errorf("unsupported: %v", err)
	}
}
