package ats

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// stub serves canned bodies by path and records every request.
type stub struct {
	mu     sync.Mutex
	routes map[string]string
	status map[string]int
	hits   []string
	agents []string
	extra  func(w http.ResponseWriter, r *http.Request) bool
}

func (s *stub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.hits = append(s.hits, r.URL.RequestURI())
	s.agents = append(s.agents, r.Header.Get("User-Agent"))
	s.mu.Unlock()
	if len(r.Cookies()) > 0 || r.Header.Get("Authorization") != "" {
		http.Error(w, "credentials sent", http.StatusTeapot)
		return
	}
	if s.extra != nil && s.extra(w, r) {
		return
	}
	if code, ok := s.status[r.URL.Path]; ok {
		w.WriteHeader(code)
		return
	}
	body, ok := s.routes[r.URL.Path]
	if !ok {
		http.NotFound(w, r)
		return
	}
	_, _ = w.Write([]byte(body))
}

func newClient(t *testing.T, s *stub) *Client {
	t.Helper()
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	return New(NewHTTPClient(5*time.Second), Hosts{Ashby: srv.URL, AshbyJobs: srv.URL, Greenhouse: srv.URL, Lever: srv.URL})
}

const ashbyBoard = `{"jobs":[
 {"id":"job-1","title":"Platform Engineer","descriptionHtml":"<p>Build things.</p>","location":"Berlin",
  "address":{"postalAddress":{"addressCountry":"Germany"}},
  "secondaryLocations":[{"location":"Lisbon","address":{"postalAddress":{"addressCountry":"PT"}}},{"location":"Remote, Poland","address":{}}],
  "workplaceType":"Hybrid","isRemote":false,
  "compensation":{"scrapeableCompensationSalarySummary":"€90K – €120K"}},
 {"id":"job-2","title":"Data Engineer","descriptionHtml":"","location":"Remote","address":{"addressCountry":"Spain"},"isRemote":true}
]}`

func TestAshby(t *testing.T) {
	s := &stub{routes: map[string]string{"/posting-api/job-board/cobalt": ashbyBoard}}
	c := newClient(t, s)
	p, err := c.Fetch(context.Background(), "ashby", "cobalt", "job-1")
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Platform Engineer" || p.HTML != "<p>Build things.</p>" || p.Remote != "hybrid" || p.Closed {
		t.Errorf("posting %+v", p)
	}
	if fmt.Sprint(p.Locations) != "[DE PT PL]" || p.LocationsRaw != "Berlin; Lisbon; Remote, Poland" {
		t.Errorf("locations %v %q", p.Locations, p.LocationsRaw)
	}
	if p.Comp == nil || *p.Comp.Min != 90000 || *p.Comp.Max != 120000 || *p.Comp.Currency != "EUR" || p.Comp.Raw != "€90K – €120K" {
		t.Errorf("comp %+v", p.Comp)
	}

	p, err = c.Fetch(context.Background(), "ashby", "cobalt", "job-2")
	if err != nil || p.Remote != "remote" || fmt.Sprint(p.Locations) != "[GLOBAL]" || p.Comp != nil {
		t.Errorf("second posting %+v %v", p, err)
	}
	p, err = c.Fetch(context.Background(), "ashby", "cobalt", "gone")
	if err != nil || !p.Closed {
		t.Errorf("missing posting: %+v %v", p, err)
	}
	if len(s.hits) != 1 || s.hits[0] != "/posting-api/job-board/cobalt?includeCompensation=true" {
		t.Errorf("the board must be read once per run: %v", s.hits)
	}
}

func TestAshbyLocationTextWinsOverAddress(t *testing.T) {
	board := `{"jobs":[
 {"id":"a","title":"Engineer","location":"EMEA","address":{"postalAddress":{"addressCountry":"Germany"}}},
 {"id":"b","title":"Engineer","location":"Somewhere Nice","address":{"postalAddress":{"addressCountry":"Germany"}},
  "secondaryLocations":[{"location":"EMEA","address":{"postalAddress":{"addressCountry":"France"}}}]}
]}`
	c := newClient(t, &stub{routes: map[string]string{"/posting-api/job-board/wunder": board}})
	p, err := c.Fetch(context.Background(), "ashby", "wunder", "a")
	if err != nil || fmt.Sprint(p.Locations) != "[EMEA]" {
		t.Errorf("text must win: %v %v", p.Locations, err)
	}
	p, err = c.Fetch(context.Background(), "ashby", "wunder", "b")
	if err != nil || fmt.Sprint(p.Locations) != "[DE EMEA]" {
		t.Errorf("address only when the text maps to nothing: %v %v", p.Locations, err)
	}
}

func TestAshbyUnknownBoard(t *testing.T) {
	c := newClient(t, &stub{})
	_, err := c.Fetch(context.Background(), "ashby", "nowhere", "job-1")
	if err == nil || !strings.Contains(err.Error(), `no board "nowhere"`) {
		t.Errorf("err %v", err)
	}
}

const greenhousePosting = `{"title":"Backend Engineer","company_name":"Tidewater","content":"&lt;p&gt;Ship &amp;amp; learn&lt;/p&gt;",
 "location":{"name":"Remote - Germany; Paris, France"},
 "questions":[{"label":"Why Tidewater?","description":"&lt;p&gt;Do not use AI for this.&lt;/p&gt;"},{"label":"Notice","description":null}],
 "pay_input_ranges":[{"min_cents":9000000,"max_cents":12000000,"currency_type":"EUR"},{"min_cents":1,"max_cents":2,"currency_type":"USD"}]}`

func TestGreenhouse(t *testing.T) {
	s := &stub{routes: map[string]string{"/v1/boards/tidewater/jobs/123": greenhousePosting}}
	c := newClient(t, s)
	p, err := c.Fetch(context.Background(), "greenhouse", "tidewater", "123")
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Backend Engineer" || p.Company != "Tidewater" || p.HTML != "<p>Ship &amp; learn</p>" {
		t.Errorf("posting %+v", p)
	}
	if fmt.Sprint(p.Locations) != "[DE FR]" || p.Comp == nil || p.Comp.Raw != "EUR 90000 - 120000" || *p.Comp.Max != 120000 || p.Comp.Period != "year" {
		t.Errorf("locations %v comp %+v", p.Locations, p.Comp)
	}
	if fmt.Sprintf("%q", p.Form) != `["Why Tidewater?" "<p>Do not use AI for this.</p>" "Notice" ""]` {
		t.Errorf("form %q", p.Form)
	}
	if s.hits[0] != "/v1/boards/tidewater/jobs/123?pay_transparency=true&questions=true" {
		t.Errorf("request %v", s.hits)
	}
}

func TestGreenhouseClosedAndMissing(t *testing.T) {
	s := &stub{routes: map[string]string{"/v1/boards/tidewater": `{"name":"Tidewater"}`}}
	c := newClient(t, s)
	p, err := c.Fetch(context.Background(), "greenhouse", "tidewater", "999")
	if err != nil || !p.Closed {
		t.Errorf("closed: %+v %v", p, err)
	}
	if _, err := c.Fetch(context.Background(), "greenhouse", "nowhere", "999"); err == nil || !strings.Contains(err.Error(), "no board") {
		t.Errorf("missing board: %v", err)
	}
}

const leverPosting = `{"text":"Product Engineer","description":"<p>Hello</p>","lists":[{"text":"You will","content":"<li>Build</li>"}],
 "additional":"<p>Bye</p>","country":"GB","categories":{"location":"London","allLocations":["London","Remote, Ireland"]},
 "workplaceType":"on-site","salaryRange":{"min":70000,"max":90000,"currency":"GBP","interval":"per-year-salary"}}`

func TestLever(t *testing.T) {
	s := &stub{routes: map[string]string{"/v0/postings/lumen/abc-1": leverPosting}}
	c := newClient(t, s)
	p, err := c.Fetch(context.Background(), "lever", "lumen", "abc-1")
	if err != nil {
		t.Fatal(err)
	}
	if p.Title != "Product Engineer" || p.HTML != "<p>Hello</p><h3>You will</h3><ul><li>Build</li></ul><p>Bye</p>" || p.Remote != "onsite" {
		t.Errorf("posting %+v", p)
	}
	if fmt.Sprint(p.Locations) != "[GB IE]" || p.LocationsRaw != "London; Remote, Ireland" || p.Comp == nil || p.Comp.Raw != "GBP 70000 - 90000" {
		t.Errorf("locations %v %q comp %+v", p.Locations, p.LocationsRaw, p.Comp)
	}
}

func TestLeverPay(t *testing.T) {
	for _, tt := range []struct {
		salary, period string
		ok             bool
	}{
		{`{"min":50,"max":60,"currency":"EUR","interval":"per-hour-wage"}`, "hour", true},
		{`{"min":5000,"max":6000,"currency":"EUR","interval":"per-month-salary"}`, "month", true},
		{`{"min":5000,"max":6000,"currency":"EUR","interval":"one-time"}`, "", false},
		{`{"min":0,"max":0,"currency":"EUR","interval":"per-year-salary"}`, "", false},
		{`{"min":1,"max":2,"currency":"euros","interval":"per-year-salary"}`, "", false},
	} {
		s := &stub{routes: map[string]string{"/v0/postings/lumen/x": `{"text":"T","salaryRange":` + tt.salary + `}`}}
		p, err := newClient(t, s).Fetch(context.Background(), "lever", "lumen", "x")
		if err != nil || (p.Comp != nil) != tt.ok || tt.ok && p.Comp.Period != tt.period {
			t.Errorf("%s: %+v %v", tt.salary, p.Comp, err)
		}
	}
}

func TestLeverClosedAndMissing(t *testing.T) {
	s := &stub{routes: map[string]string{"/v0/postings/lumen": `[]`}}
	c := newClient(t, s)
	p, err := c.Fetch(context.Background(), "lever", "lumen", "gone")
	if err != nil || !p.Closed {
		t.Errorf("closed: %+v %v", p, err)
	}
	if s.hits[1] != "/v0/postings/lumen?limit=1" {
		t.Errorf("board check: %v", s.hits)
	}
	if _, err := c.Fetch(context.Background(), "lever", "nowhere", "gone"); err == nil || !strings.Contains(err.Error(), "no board") {
		t.Errorf("missing board: %v", err)
	}
}

func TestErrors(t *testing.T) {
	for _, code := range []int{429, 500, 503, 301, 403} {
		s := &stub{status: map[string]int{"/v0/postings/lumen/x": code}}
		_, err := newClient(t, s).Fetch(context.Background(), "lever", "lumen", "x")
		want := fmt.Sprintf("lever answered %d", code)
		if err == nil || err.Error() != want {
			t.Errorf("status %d: %v", code, err)
		}
	}
}

func TestErrorOnBadBodies(t *testing.T) {
	for _, name := range []string{"ashby", "greenhouse", "lever"} {
		s := &stub{extra: func(w http.ResponseWriter, _ *http.Request) bool { _, _ = w.Write([]byte("<html>")); return true }}
		if _, err := newClient(t, s).Fetch(context.Background(), name, "org", "ref"); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestTimeout(t *testing.T) {
	s := &stub{extra: func(w http.ResponseWriter, r *http.Request) bool {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
		return true
	}}
	srv := httptest.NewServer(s)
	t.Cleanup(srv.Close)
	c := New(NewHTTPClient(50*time.Millisecond), Hosts{Lever: srv.URL})
	_, err := c.Fetch(context.Background(), "lever", "lumen", "x")
	if err == nil || !strings.Contains(err.Error(), "lever request failed") {
		t.Errorf("err %v", err)
	}
}

func TestContextCancelled(t *testing.T) {
	c := newClient(t, &stub{routes: map[string]string{"/v0/postings/lumen/x": `{}`}})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Fetch(ctx, "lever", "lumen", "x"); err == nil {
		t.Error("want an error")
	}
}

func TestOversizedBody(t *testing.T) {
	s := &stub{routes: map[string]string{"/v0/postings/lumen/x": `{"text":"` + strings.Repeat("a", 200) + `"}`}}
	c := newClient(t, s)
	c.maxBody = 100
	if _, err := c.Fetch(context.Background(), "lever", "lumen", "x"); err == nil || !strings.Contains(err.Error(), "larger than") {
		t.Errorf("err %v", err)
	}
	c.maxBody = 1000
	if _, err := c.Fetch(context.Background(), "lever", "lumen", "x"); err != nil {
		t.Errorf("under the limit: %v", err)
	}
}

func TestRedirectRefused(t *testing.T) {
	var elsewhere int
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { elsewhere++ }))
	t.Cleanup(other.Close)
	s := &stub{extra: func(w http.ResponseWriter, r *http.Request) bool {
		http.Redirect(w, r, other.URL, http.StatusFound)
		return true
	}}
	if _, err := newClient(t, s).Fetch(context.Background(), "greenhouse", "tidewater", "1"); err == nil || err.Error() != "greenhouse answered 302" {
		t.Errorf("err %v", err)
	}
	if elsewhere != 0 {
		t.Error("the redirect was followed")
	}
}

func TestInvalidPartsAreNeverRequested(t *testing.T) {
	s := &stub{}
	c := newClient(t, s)
	for _, name := range []string{"ashby", "greenhouse", "lever"} {
		for _, bad := range []string{"", "..", "a/b", "a..b", "a?b=c", "a b", "a#b", "%2e%2e", "a\\b", "é"} {
			if _, err := c.Fetch(context.Background(), name, bad, "ref"); err == nil {
				t.Errorf("%s org %q accepted", name, bad)
			}
			if _, err := c.Fetch(context.Background(), name, "org", bad); err == nil {
				t.Errorf("%s ref %q accepted", name, bad)
			}
		}
	}
	if len(s.hits) != 0 {
		t.Errorf("requests made: %v", s.hits)
	}
}

func TestUnsupported(t *testing.T) {
	c := newClient(t, &stub{})
	for _, name := range []string{"workday", "other", ""} {
		if _, err := c.Fetch(context.Background(), name, "org", "ref"); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%q: %v", name, err)
		}
	}
}

func TestRequestsAreGeneric(t *testing.T) {
	s := &stub{routes: map[string]string{"/v0/postings/lumen/x": `{"text":"T"}`}}
	c := newClient(t, s)
	if _, err := c.Fetch(context.Background(), "lever", "lumen", "x"); err != nil {
		t.Fatal(err)
	}
	if s.agents[0] != "clanker" {
		t.Errorf("user agent %q", s.agents[0])
	}
}
