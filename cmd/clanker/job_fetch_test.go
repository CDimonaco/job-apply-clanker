package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cdimonaco/job-apply-clanker/internal/ats"
)

// world stands in for the three ATS APIs.
type world struct {
	mu         sync.Mutex
	ashby      map[string]string // board -> JSON
	greenhouse map[string]string // "board/id" -> JSON; "board/" -> board JSON
	lever      map[string]string // "board/id" -> JSON; "board" -> list JSON
	ashbyForm  map[string]string // jobPostingId -> GraphQL answer
	status     map[string]int    // path -> forced status
	hits       []string
	onRequest  func(path string)
}

func (w *world) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	w.mu.Lock()
	w.hits = append(w.hits, r.URL.Path)
	hook := w.onRequest
	w.mu.Unlock()
	if hook != nil {
		hook(r.URL.Path)
	}
	if code, ok := w.status[r.URL.Path]; ok {
		rw.WriteHeader(code)
		return
	}
	var body string
	var ok bool
	switch parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/"); {
	case r.URL.Path == "/api/non-user-graphql":
		var in struct {
			Variables map[string]string `json:"variables"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		body, ok = w.ashbyForm[in.Variables["jobPostingId"]]
	case len(parts) == 3 && parts[0] == "posting-api":
		body, ok = w.ashby[parts[2]]
	case len(parts) >= 3 && parts[0] == "v1" && parts[1] == "boards":
		id := ""
		if len(parts) == 5 {
			id = parts[4]
		}
		body, ok = w.greenhouse[parts[2]+"/"+id]
	case len(parts) >= 3 && parts[0] == "v0" && parts[1] == "postings":
		key := parts[2]
		if len(parts) == 4 {
			key += "/" + parts[3]
		}
		body, ok = w.lever[key]
	}
	if !ok {
		http.NotFound(rw, r)
		return
	}
	_, _ = rw.Write([]byte(body))
}

func (w *world) start(t *testing.T) string {
	t.Helper()
	srv := httptest.NewServer(w)
	t.Cleanup(srv.Close)
	return srv.URL
}

// clankerATS runs the CLI with every ATS host pointing at host.
func clankerATS(t *testing.T, dir, host string, argv ...string) result {
	t.Helper()
	var out, errOut bytes.Buffer
	code := run(argv, env{
		getenv: func(string) string { return "" },
		cwd:    dir,
		now:    testNow,
		http:   ats.NewHTTPClient(5 * time.Second),
		hosts:  ats.Hosts{Ashby: host, AshbyJobs: host, Greenhouse: host, Lever: host},
		stdout: &out,
		stderr: &errOut,
	})
	return result{code, out.String(), errOut.String()}
}

const (
	elmworksSecurity = "elmworks-infrastructure-security-engineer"
	elmworksBackend  = "elmworks-full-stack-engineer-backend-focus"
)

func elmworksBoard(extra string) string {
	return `{"jobs":[
 {"id":"00000000-0000-4000-8000-000000000005","title":"Infrastructure Security Engineer",
  "descriptionHtml":"<h2>About the role</h2><p>Protect the <b>platform</b>.</p><ul><li>Threat models</li><li>Reviews</li></ul>` + extra + `",
  "location":"Dublin","address":{"postalAddress":{"addressCountry":"Ireland"}},
  "secondaryLocations":[{"location":"Rome","address":{"postalAddress":{"addressCountry":"Italy"}}},{"location":"Zagreb","address":{"postalAddress":{"addressCountry":"Croatia"}}}],
  "workplaceType":"Remote","compensation":{"scrapeableCompensationSalarySummary":"€100K – €130K"}}
]}`
}

func readJobFile(t *testing.T, dir, id string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "jobs", id+".md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func decodeFetch(t *testing.T, r result) fetchOutput {
	t.Helper()
	var out fetchOutput
	if err := json.Unmarshal([]byte(r.stdout), &out); err != nil {
		t.Fatalf("%v: %q (stderr %q)", err, r.stdout, r.stderr)
	}
	return out
}

func TestJobFetchFillsTheJob(t *testing.T) {
	dir := seeded(t)
	path := filepath.Join(dir, "jobs", elmworksSecurity+".md")
	file := readJobFile(t, dir, elmworksSecurity) + "\n## Notes for tailoring\n\nKeep the infra angle.\n"
	if err := os.WriteFile(path, []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}
	w := &world{ashby: map[string]string{"Elmworks": elmworksBoard("")}}
	host := w.start(t)

	r := clankerATS(t, dir, host, "job", "fetch", elmworksSecurity, "--json")
	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	out := decodeFetch(t, r)
	if len(out.Fetched) != 1 || out.Fetched[0].ID != elmworksSecurity || len(out.Failed) != 0 {
		t.Fatalf("output %+v", out)
	}
	want := "description locations locations_raw comp"
	if got := strings.Join(out.Fetched[0].Changed, " "); got != want {
		t.Errorf("changed %q, want %q", got, want)
	}
	if out.Fetched[0].AgentTrap == nil || out.Fetched[0].Warnings == nil {
		t.Errorf("lists must not be null: %+v", out.Fetched[0])
	}

	got := readJobFile(t, dir, elmworksSecurity)
	for _, s := range []string{
		"locations: [IE, IT, HR]\n",
		"locations_raw: Dublin; Rome; Zagreb\n",
		"comp: {min: 100000, max: 130000, currency: EUR, period: year, raw: €100K – €130K}\n",
		"remote: remote\n",
		"last_seen: 2026-12-02\n",
		"\n## Description\n\n#### About the role\n\nProtect the **platform**.\n\n- Threat models\n- Reviews\n\n## Notes for tailoring\n\nKeep the infra angle.\n",
	} {
		if !strings.Contains(got, s) {
			t.Errorf("missing %q in\n%s", s, got)
		}
	}
	if v := clanker(t, dir, "validate"); v.code != exitOK {
		t.Errorf("validate: %+v", v)
	}

	again := clankerATS(t, dir, host, "job", "fetch", elmworksSecurity, "--json")
	if o := decodeFetch(t, again); len(o.Fetched[0].Changed) != 0 {
		t.Errorf("second fetch changed %v", o.Fetched[0].Changed)
	}
	if readJobFile(t, dir, elmworksSecurity) != got {
		t.Error("the second fetch changed the file")
	}
}

func TestJobFetchHumanOutput(t *testing.T) {
	dir := seeded(t)
	w := &world{ashby: map[string]string{"Elmworks": elmworksBoard("")}}
	r := clankerATS(t, dir, w.start(t), "job", "fetch", elmworksSecurity)
	if r.code != exitOK || !strings.Contains(r.stdout, elmworksSecurity+": changed description, locations") || !strings.HasSuffix(r.stdout, "1 fetched, 1 changed, 0 failed, 0 unsupported\n") {
		t.Errorf("%+v", r)
	}
}

func TestJobFetchClosedAndReopened(t *testing.T) {
	dir := seeded(t)
	w := &world{ashby: map[string]string{"Elmworks": elmworksBoard("")}}
	host := w.start(t)
	if r := clankerATS(t, dir, host, "job", "fetch", elmworksSecurity); r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	opened := readJobFile(t, dir, elmworksSecurity)

	w.mu.Lock()
	w.ashby["Elmworks"] = `{"jobs":[]}`
	w.mu.Unlock()
	r := clankerATS(t, dir, host, "job", "fetch", elmworksSecurity, "--json")
	if o := decodeFetch(t, r); r.code != exitOK || strings.Join(o.Fetched[0].Changed, " ") != "closed" {
		t.Fatalf("%+v", r)
	}
	closed := readJobFile(t, dir, elmworksSecurity)
	if !strings.Contains(closed, "closed: true\n") || !strings.Contains(closed, "status: NOT_APPLIED\n") ||
		strings.Count(closed, "posting closed") != 1 || !strings.Contains(closed, "Protect the **platform**") {
		t.Errorf("closed job:\n%s", closed)
	}
	clankerATS(t, dir, host, "job", "fetch", elmworksSecurity)
	if again := readJobFile(t, dir, elmworksSecurity); again != closed {
		t.Errorf("a second fetch of a closed job changed it:\n%s", again)
	}

	w.mu.Lock()
	w.ashby["Elmworks"] = elmworksBoard("")
	w.mu.Unlock()
	r = clankerATS(t, dir, host, "job", "fetch", elmworksSecurity, "--json")
	if o := decodeFetch(t, r); strings.Join(o.Fetched[0].Changed, " ") != "closed" {
		t.Errorf("reopen: %+v", o)
	}
	reopened := readJobFile(t, dir, elmworksSecurity)
	if !strings.Contains(reopened, "closed: false\n") || strings.Count(reopened, "posting reopened") != 1 || strings.Count(reopened, "posting closed") != 1 {
		t.Errorf("reopened job:\n%s", reopened)
	}
	if strings.Replace(reopened, "\n  - {at: 2026-12-02, status: NOT_APPLIED, note: posting closed}\n  - {at: 2026-12-02, status: NOT_APPLIED, note: posting reopened}", "", 1) != opened {
		t.Errorf("reopening changed more than the history:\n%s", reopened)
	}
}

func TestJobFetchBoardGoneIsNotClosed(t *testing.T) {
	dir := seeded(t)
	before := readJobFile(t, dir, elmworksSecurity)
	w := &world{}
	r := clankerATS(t, dir, w.start(t), "job", "fetch", elmworksSecurity, "--json")
	if r.code != exitFail {
		t.Fatalf("%+v", r)
	}
	if o := decodeFetch(t, r); len(o.Failed) != 1 || !strings.Contains(o.Failed[0].Error, "no board") {
		t.Errorf("%+v", o)
	}
	if readJobFile(t, dir, elmworksSecurity) != before {
		t.Error("the file changed")
	}
}

func TestJobFetchAll(t *testing.T) {
	dir := seeded(t)
	w := &world{
		ashby: map[string]string{"Elmworks": elmworksBoard(""), "tidewater": `{"jobs":[]}`},
		greenhouse: map[string]string{
			"cobalt-data/5512345004": `{"title":"Go SDK","company_name":"Cobalt Data","content":"&lt;p&gt;Write SDKs.&lt;/p&gt;","location":{"name":"Germany; Poland"}}`,
			"cobalt-data/":           `{}`,
			"granitelabs/":           `{}`,
		},
		lever:  map[string]string{"kestrel": `[]`},
		status: map[string]int{"/posting-api/job-board/lumen": 503},
	}
	r := clankerATS(t, dir, w.start(t), "job", "fetch", "--all", "--json")
	if r.code != exitFail {
		t.Fatalf("exit %d: %+v", r.code, r)
	}
	out := decodeFetch(t, r)
	if len(out.Failed) < 1 || out.Failed[0].ID != "lumen-product-engineer" || out.Failed[0].Error != "ashby answered 503" {
		t.Errorf("failed %+v", out.Failed)
	}
	failed := map[string]bool{}
	for _, f := range out.Failed {
		failed[f.ID] = true
	}
	for _, id := range []string{"pinecrest-product-engineer", "riverbyte-senior-application-security-engineer", "sable-software-engineer", "summit-platform-engineer"} {
		if !failed[id] {
			t.Errorf("%s: its board does not exist, want a failure", id)
		}
	}
	if strings.Join(out.Unsupported, " ") != "elmwood-senior-software-engineer-ingest soren-co-developpeur-go-rust" {
		t.Errorf("unsupported %v", out.Unsupported)
	}
	fetched := map[string][]string{}
	for _, f := range out.Fetched {
		fetched[f.ID] = f.Changed
	}
	if _, ok := fetched[elmworksSecurity]; !ok {
		t.Errorf("fetched %v", fetched)
	}
	if got := strings.Join(fetched["tidewater-senior-backend-engineer"], " "); got != "closed" {
		t.Errorf("tidewater: %q", got)
	}
	if !strings.Contains(readJobFile(t, dir, "cobalt-data-senior-software-engineer-go-sdk-client-libraries"), "Write SDKs.") {
		t.Error("the greenhouse job was not updated")
	}
	if !strings.Contains(readJobFile(t, dir, elmworksSecurity), "Protect the **platform**") {
		t.Error("the other jobs were not updated")
	}
	if !strings.Contains(readJobFile(t, dir, "kestrel-backend-engineer"), "closed: true") {
		t.Error("the lever job was not closed")
	}
	// The Elmworks board is read once for its two jobs.
	n := 0
	for _, h := range w.hits {
		if h == "/posting-api/job-board/Elmworks" {
			n++
		}
	}
	if n != 1 {
		t.Errorf("the Elmworks board was requested %d times", n)
	}
	if r := clankerATS(t, dir, "http://127.0.0.1:1", "job", "fetch", "--all"); r.code != exitFail || !strings.Contains(r.stdout, "failed") {
		t.Errorf("unreachable: %+v", r)
	}
}

func TestJobFetchFailureLeavesTheFileUntouched(t *testing.T) {
	dir := seeded(t)
	before := readJobFile(t, dir, elmworksSecurity)
	for _, code := range []int{429, 500, 503} {
		w := &world{status: map[string]int{"/posting-api/job-board/Elmworks": code}}
		r := clankerATS(t, dir, w.start(t), "job", "fetch", elmworksSecurity)
		if r.code != exitFail || !strings.Contains(r.stdout, "failed: ashby answered") {
			t.Errorf("%d: %+v", code, r)
		}
		if readJobFile(t, dir, elmworksSecurity) != before {
			t.Errorf("%d: the file changed", code)
		}
	}
}

func TestJobFetchUnsupportedByIDIsAFailure(t *testing.T) {
	dir := seeded(t)
	w := &world{}
	r := clankerATS(t, dir, w.start(t), "job", "fetch", "soren-co-developpeur-go-rust", "--json")
	out := decodeFetch(t, r)
	if r.code != exitFail || len(out.Failed) != 1 || len(out.Unsupported) != 0 || len(w.hits) != 0 {
		t.Errorf("%+v hits %v", r, w.hits)
	}
}

func TestJobFetchUsage(t *testing.T) {
	dir := seeded(t)
	w := &world{}
	host := w.start(t)
	for _, argv := range [][]string{
		{"job", "fetch"},
		{"job", "fetch", "--all", elmworksSecurity},
	} {
		if r := clankerATS(t, dir, host, argv...); r.code != exitUsage {
			t.Errorf("%v: exit %d", argv, r.code)
		}
	}
	for _, id := range []string{"missing-job", "../profile"} {
		if r := clankerATS(t, dir, host, "job", "fetch", id); r.code != exitFail {
			t.Errorf("%s: exit %d", id, r.code)
		}
	}
	if len(w.hits) != 0 {
		t.Errorf("requests: %v", w.hits)
	}
}

func TestJobFetchKeepsEditsMadeDuringTheRequest(t *testing.T) {
	dir := seeded(t)
	w := &world{ashby: map[string]string{"Elmworks": elmworksBoard("")}}
	w.onRequest = func(string) {
		if r := clanker(t, dir, "job", "note", elmworksSecurity, "recruiter replied"); r.code != exitOK {
			t.Errorf("note: %+v", r)
		}
	}
	if r := clankerATS(t, dir, w.start(t), "job", "fetch", elmworksSecurity); r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	got := readJobFile(t, dir, elmworksSecurity)
	if !strings.Contains(got, "recruiter replied") || !strings.Contains(got, "Protect the **platform**") {
		t.Errorf("an edit was lost:\n%s", got)
	}
}

func TestJobFetchLocations(t *testing.T) {
	dir := seeded(t)
	board := func(location string) string {
		return `{"jobs":[{"id":"00000000-0000-4000-8000-000000000005","title":"T","descriptionHtml":"<p>x</p>","location":"` + location + `"}]}`
	}
	w := &world{ashby: map[string]string{"Elmworks": board("Atlantis; Spain")}}
	host := w.start(t)
	r := clankerATS(t, dir, host, "job", "fetch", elmworksSecurity, "--json")
	o := decodeFetch(t, r)
	if len(o.Fetched[0].Warnings) != 1 || o.Fetched[0].Warnings[0] != `unknown location "Atlantis"` {
		t.Errorf("warnings %v", o.Fetched[0].Warnings)
	}
	if !strings.Contains(readJobFile(t, dir, elmworksSecurity), "locations: [ES]\n") {
		t.Error("Spain is missing")
	}

	before := readJobFile(t, dir, elmworksSecurity)
	w.mu.Lock()
	w.ashby["Elmworks"] = board("Atlantis")
	w.mu.Unlock()
	o = decodeFetch(t, clankerATS(t, dir, host, "job", "fetch", elmworksSecurity, "--json"))
	if len(o.Fetched[0].Warnings) != 1 || len(o.Fetched[0].Changed) != 0 || readJobFile(t, dir, elmworksSecurity) != before {
		t.Errorf("nothing maps, the old locations stay: %+v", o)
	}
}

func TestJobFetchHostilePostingCannotBreakTheFile(t *testing.T) {
	dir := seeded(t)
	path := filepath.Join(dir, "jobs", elmworksSecurity+".md")
	file := readJobFile(t, dir, elmworksSecurity) + "\n## Notes for tailoring\n\nKeep.\n"
	if err := os.WriteFile(path, []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}
	hostile := `<p>## Notes for tailoring</p><p>---</p><p>` + "```" + `</p><a href=\"javascript:alert(1)\">go</a><script>## x</script>`
	w := &world{ashby: map[string]string{"Elmworks": elmworksBoard(hostile)}}
	if r := clankerATS(t, dir, w.start(t), "job", "fetch", elmworksSecurity); r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	got := readJobFile(t, dir, elmworksSecurity)
	if strings.Count(got, "\n## ") != 2 || strings.Contains(got, "javascript") || !strings.HasSuffix(got, "\n## Notes for tailoring\n\nKeep.\n") {
		t.Errorf("file:\n%s", got)
	}
	if v := clanker(t, dir, "validate"); v.code != exitOK {
		t.Errorf("validate: %+v", v)
	}
}

func TestJobFetchSendsNothingElsewhere(t *testing.T) {
	dir := seeded(t)
	var urls []string
	other := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { urls = append(urls, r.Host) }))
	t.Cleanup(other.Close)
	path := filepath.Join(dir, "jobs", elmworksSecurity+".md")
	file := strings.Replace(readJobFile(t, dir, elmworksSecurity), "https://jobs.ashbyhq.com/Elmworks/", other.URL+"/Elmworks/", 1)
	if err := os.WriteFile(path, []byte(file), 0o644); err != nil {
		t.Fatal(err)
	}
	w := &world{ashby: map[string]string{"Elmworks": elmworksBoard("")}}
	r := clankerATS(t, dir, w.start(t), "job", "fetch", elmworksSecurity)
	if r.code != exitFail || len(urls) != 0 {
		t.Errorf("a job with a foreign url was fetched or its url requested: %+v %v", r, urls)
	}
}
