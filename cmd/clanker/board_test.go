package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	boardsElmworks = `{"jobs":[
 {"id":"00000000-0000-4000-8000-000000000005","title":"Infrastructure Security Engineer","location":"Dublin","jobUrl":"https://jobs.ashbyhq.com/Elmworks/00000000-0000-4000-8000-000000000005"},
 {"id":"00000000-0000-4000-8000-000000000006","title":"Full Stack Engineer","location":"Rome","jobUrl":"https://jobs.ashbyhq.com/Elmworks/00000000-0000-4000-8000-000000000006"},
 {"id":"00000000-0000-4000-8000-000000000007","title":"Platform Engineer","location":"EMEA","address":{"postalAddress":{"addressCountry":"Germany"}},"workplaceType":"Remote","publishedAt":"2026-12-01T09:00:00Z","jobUrl":"https://jobs.ashbyhq.com/Elmworks/00000000-0000-4000-8000-000000000007"},
 {"id":"00000000-0000-4000-8000-000000000008","title":"Data Engineer","location":"Austin, United States","jobUrl":"https://jobs.ashbyhq.com/Elmworks/00000000-0000-4000-8000-000000000008"}
]}`
	boardsCobalt = `{"jobs":[
 {"id":5512345004,"title":"Senior Software Engineer, Go SDK","absolute_url":"https://job-boards.greenhouse.io/cobalt-data/jobs/5512345004","location":{"name":"Berlin, Germany"}},
 {"id":5512345099,"title":"Support Engineer","absolute_url":"https://job-boards.greenhouse.io/cobalt-data/jobs/5512345099","location":{"name":"Somewhere Nice"},"first_published":"2026-11-30T10:00:00Z"}
]}`
	boardsKestrel = `[{"id":"7f1c2a22-aaaa-bbbb-cccc-0123456789ab","text":"Backend Engineer","hostedUrl":"https://jobs.lever.co/kestrel/7f1c2a22-aaaa-bbbb-cccc-0123456789ab","categories":{"location":"Rome, Italy"}},
 {"id":"9d9d-0001","text":"Site Reliability Engineer","hostedUrl":"https://jobs.lever.co/kestrel/9d9d-0001","categories":{"location":"Rome, Italy"},"workplaceType":"hybrid","createdAt":1764576000000}]`
	boardsEmpty = `{"jobs":[]}`
)

func scanWorld() *world {
	return &world{
		ashby: map[string]string{"Elmworks": boardsElmworks, "lumen": boardsEmpty, "pinecrest": boardsEmpty,
			"summit": boardsEmpty, "sable": boardsEmpty, "riverbyte": boardsEmpty, "tidewater": boardsEmpty},
		greenhouse: map[string]string{"cobalt-data/": boardsCobalt, "granitelabs/": boardsEmpty},
		lever:      map[string]string{"kestrel": boardsKestrel},
	}
}

func decodeScan(t *testing.T, r result) scanOutput {
	t.Helper()
	var out scanOutput
	if err := json.Unmarshal([]byte(r.stdout), &out); err != nil {
		t.Fatalf("%v: %q (stderr %q)", err, r.stdout, r.stderr)
	}
	return out
}

func titles(out scanOutput) []string {
	var ts []string
	for _, p := range out.Postings {
		ts = append(ts, p.Title)
	}
	slices.Sort(ts)
	return ts
}

func TestBoardScanListsPostingsNotInTheWorkspace(t *testing.T) {
	dir := seeded(t)
	if r := clanker(t, dir, "job", "status", "cobalt-data-senior-software-engineer-go-sdk-client-libraries", "DISCARDED", "--note", "too far"); r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	host := scanWorld().start(t)
	before := readJobFile(t, dir, elmworksSecurity)

	r := clankerATS(t, dir, host, "board", "scan", "--json")
	if r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	out := decodeScan(t, r)
	want := []string{"Data Engineer", "Platform Engineer", "Site Reliability Engineer", "Support Engineer"}
	if got := titles(out); !slices.Equal(got, want) || out.Boards != 10 || len(out.Failed) != 0 {
		t.Fatalf("titles %v, boards %d, failed %v", got, out.Boards, out.Failed)
	}
	for _, p := range out.Postings {
		if p.Title != "Platform Engineer" {
			continue
		}
		if p.Board != "ashby:elmworks" || p.Company != "Elmworks" || p.Location != "EMEA" || !slices.Equal(p.Locations, []string{"EMEA"}) ||
			p.Remote != "remote" || p.Published != "2026-12-01" || !strings.HasSuffix(p.URL, "0007") {
			t.Errorf("posting %+v", p)
		}
	}
	if readJobFile(t, dir, elmworksSecurity) != before {
		t.Error("scan must not write")
	}
	if _, err := os.Stat(filepath.Join(dir, "boards.txt")); err == nil {
		t.Error("scan must not write boards.txt")
	}
}

func TestBoardScanCountry(t *testing.T) {
	dir := seeded(t)
	host := scanWorld().start(t)
	out := decodeScan(t, clankerATS(t, dir, host, "board", "scan", "--country", "it", "--json"))
	if got := titles(out); !slices.Equal(got, []string{"Platform Engineer", "Site Reliability Engineer", "Support Engineer"}) {
		t.Errorf("IT keeps EMEA, Italy and unknown places: %v", got)
	}
	out = decodeScan(t, clankerATS(t, dir, host, "board", "scan", "--country", "US", "--json"))
	if got := titles(out); !slices.Equal(got, []string{"Data Engineer", "Platform Engineer", "Support Engineer"}) {
		t.Errorf("US: %v", got)
	}
	if r := clankerATS(t, dir, host, "board", "scan", "--country", "Italy"); r.code != exitUsage {
		t.Errorf("a country name is a usage error: %+v", r)
	}
}

func TestBoardScanOneBoardFailing(t *testing.T) {
	dir := seeded(t)
	w := scanWorld()
	w.status = map[string]int{"/v0/postings/kestrel": 503}
	host := w.start(t)
	r := clankerATS(t, dir, host, "board", "scan", "--json")
	if r.code != exitFail {
		t.Fatalf("exit %d, want %d", r.code, exitFail)
	}
	out := decodeScan(t, r)
	if len(out.Failed) != 1 || out.Failed[0].Board != "lever:kestrel" || !strings.Contains(out.Failed[0].Error, "503") {
		t.Errorf("failed %+v", out.Failed)
	}
	if got := titles(out); !slices.Equal(got, []string{"Data Engineer", "Platform Engineer", "Support Engineer"}) {
		t.Errorf("the other boards must still be listed: %v", got)
	}
}

func TestBoardScanFilterAndBoardsFile(t *testing.T) {
	dir := seeded(t)
	if err := os.WriteFile(filepath.Join(dir, "boards.txt"), []byte("# follow\nhttps://jobs.lever.co/Kestrel\nhttps://jobs.ashbyhq.com/wren\nnot a link\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	w := scanWorld()
	w.ashby["wren"] = `{"jobs":[{"id":"w1","title":"Compiler Engineer","location":"Remote","jobUrl":"https://jobs.ashbyhq.com/wren/w1"}]}`
	host := w.start(t)

	out := decodeScan(t, clankerATS(t, dir, host, "board", "scan", "--board", "ashby:wren", "--board", "LEVER:kestrel", "--json"))
	if got := titles(out); !slices.Equal(got, []string{"Compiler Engineer", "Site Reliability Engineer"}) || out.Boards != 2 {
		t.Errorf("titles %v boards %d", got, out.Boards)
	}
	for _, p := range out.Postings {
		if want := map[string]string{"ashby:wren": "wren", "lever:kestrel": "Kestrel"}[p.Board]; p.Company != want {
			t.Errorf("%s: company %q, want %q (the company of a job, else the board name)", p.Board, p.Company, want)
		}
	}
	if r := clankerATS(t, dir, host, "board", "scan", "--board", "ashby:nowhere"); r.code != exitUsage {
		t.Errorf("an unknown board is a usage error: %+v", r)
	}

	r := clanker(t, dir, "board", "list", "--json")
	var list boardListOutput
	if err := json.Unmarshal([]byte(r.stdout), &list); err != nil || r.code != exitOK {
		t.Fatalf("%v %+v", err, r)
	}
	got := map[string]string{}
	for _, b := range list.Boards {
		got[b.Board] = strings.Join(b.Sources, ",")
	}
	if got["lever:kestrel"] != "jobs,boards.txt" || got["ashby:wren"] != "boards.txt" || got["ashby:elmworks"] != "jobs" || got["greenhouse:granitelabs"] != "jobs" || len(got) != 11 {
		t.Errorf("boards %v", got)
	}
	if !slices.Equal(list.Unknown, []string{"not a link"}) {
		t.Errorf("unknown %v", list.Unknown)
	}
}

func TestBoardAdd(t *testing.T) {
	dir := seeded(t)
	w := scanWorld()
	w.ashby["wren"] = `{"jobs":[{"id":"w1","title":"Compiler Engineer"},{"id":"w2","title":"Designer"}]}`
	w.ashby["WREN"] = w.ashby["wren"]
	host := w.start(t)

	r := clankerATS(t, dir, host, "board", "add", "https://jobs.ashbyhq.com/wren/w1/application", "--json")
	var out boardAddOutput
	if err := json.Unmarshal([]byte(r.stdout), &out); err != nil || r.code != exitOK {
		t.Fatalf("%v %+v", err, r)
	}
	if out.Board != "ashby:wren" || !out.Added || out.Postings != 2 || out.Link != "https://jobs.ashbyhq.com/wren" {
		t.Errorf("output %+v", out)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "boards.txt")); string(data) != "https://jobs.ashbyhq.com/wren\n" {
		t.Errorf("boards.txt %q", data)
	}
	r = clankerATS(t, dir, host, "board", "add", "https://jobs.ashbyhq.com/WREN", "--json")
	if err := json.Unmarshal([]byte(r.stdout), &out); err != nil || r.code != exitOK || out.Added {
		t.Fatalf("a second add must not write: %v %+v", err, r)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "boards.txt")); string(data) != "https://jobs.ashbyhq.com/wren\n" {
		t.Errorf("boards.txt %q", data)
	}
}

func TestBoardAddRefusals(t *testing.T) {
	dir := seeded(t)
	host := scanWorld().start(t)
	for _, link := range []string{"https://careers.elmwood.example/jobs", "https://soren.wd3.myworkdayjobs.com/en-US/careers", "https://jobs.lever.co/kes$(id)trel", "not a link"} {
		if r := clankerATS(t, dir, host, "board", "add", link); r.code != exitUsage {
			t.Errorf("%q: %+v", link, r)
		}
	}
	if r := clankerATS(t, dir, host, "board", "add", "https://jobs.ashbyhq.com/nowhere"); r.code != exitFail || !strings.Contains(r.stderr, `no board "nowhere"`) {
		t.Errorf("a board that does not exist: %+v", r)
	}
	if _, err := os.Stat(filepath.Join(dir, "boards.txt")); err == nil {
		t.Error("nothing may be written when the board is refused")
	}
}
