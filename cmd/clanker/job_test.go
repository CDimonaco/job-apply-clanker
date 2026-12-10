package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

// seeded returns a workspace holding the importer's golden job files.
func seeded(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if _, err := workspace.Init(dir); err != nil {
		t.Fatal(err)
	}
	src := "../../internal/importer/testdata/golden/jobs"
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "jobs", e.Name()), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func listIDs(t *testing.T, dir string, argv ...string) []string {
	t.Helper()
	r := clanker(t, dir, append([]string{"job", "list", "--json"}, argv...)...)
	if r.code != exitOK {
		t.Fatalf("job list %v: %+v", argv, r)
	}
	var items []listItem
	if err := json.Unmarshal([]byte(r.stdout), &items); err != nil {
		t.Fatalf("%v: %q", err, r.stdout)
	}
	ids := []string{}
	for _, it := range items {
		ids = append(ids, it.ID)
	}
	return ids
}

func TestJobList(t *testing.T) {
	dir := seeded(t)
	all := listIDs(t, dir)
	if len(all) != 15 || all[0] != "cobalt-data-senior-software-engineer-go-sdk-client-libraries" || all[len(all)-1] != "tidewater-senior-backend-engineer-3" {
		t.Errorf("order: %v", all)
	}
	tests := []struct {
		argv []string
		want string
	}{
		{[]string{"--country", "IT"}, "[cobalt-data-senior-software-engineer-go-sdk-client-libraries elmwood-senior-software-engineer-ingest elmworks-infrastructure-security-engineer granite-labs-staff-software-engineer kestrel-backend-engineer lumen-product-engineer riverbyte-senior-application-security-engineer sable-software-engineer soren-co-developpeur-go-rust]"},
		{[]string{"--country", "EMEA"}, "[kestrel-backend-engineer riverbyte-senior-application-security-engineer soren-co-developpeur-go-rust]"},
		{[]string{"--country", "AMER"}, "[kestrel-backend-engineer soren-co-developpeur-go-rust]"},
		{[]string{"--status", "REJECTED"}, "[cobalt-data-senior-software-engineer-go-sdk-client-libraries]"},
		{[]string{"--country", "it", "--status", "NOT_APPLIED"}, "[elmwood-senior-software-engineer-ingest elmworks-infrastructure-security-engineer granite-labs-staff-software-engineer sable-software-engineer soren-co-developpeur-go-rust]"},
		{[]string{"--company", "tidewater"}, "[tidewater-senior-backend-engineer tidewater-senior-backend-engineer-2 tidewater-senior-backend-engineer-3]"},
		{[]string{"--company", "tele"}, "[]"},
	}
	for _, tt := range tests {
		if got := listIDs(t, dir, tt.argv...); "["+strings.Join(got, " ")+"]" != tt.want {
			t.Errorf("%v: got %v, want %s", tt.argv, got, tt.want)
		}
	}
	if r := clanker(t, dir, "job", "list", "--status", "DONE"); r.code != exitUsage {
		t.Errorf("bad status: exit %d", r.code)
	}
	if r := clanker(t, dir, "job", "list", "--country", "ITA"); r.code != exitUsage {
		t.Errorf("bad country: exit %d", r.code)
	}
	if r := clanker(t, dir, "job", "list", "--italy"); r.code != exitUsage {
		t.Errorf("removed flag: exit %d", r.code)
	}
	if r := clanker(t, dir, "job", "list"); !strings.HasPrefix(r.stdout, "ID ") || strings.Count(r.stdout, "\n") != 16 {
		t.Errorf("human table:\n%s", r.stdout)
	}
}

func TestCountryFlag(t *testing.T) {
	tests := []struct {
		in, want, err string
	}{
		{"", "", ""},
		{"it", "IT", ""},
		{" IT ", "IT", ""},
		{"XK", "XK", ""},
		{"EMEA", "EMEA", ""},
		{"amer", "AMER", ""},
		{"UK", "", `unknown country "UK", did you mean GB?`},
		{"XX", "", `unknown country "XX" (want an ISO 3166 alpha-2 code, or one of EU, EMEA, AMER, GLOBAL)`},
		{"NAMER", "", `unknown country "NAMER" (want an ISO 3166 alpha-2 code, or one of EU, EMEA, AMER, GLOBAL)`},
	}
	for _, tt := range tests {
		got, err := countryFlag(tt.in)
		if tt.err == "" && (err != nil || got != tt.want) || tt.err != "" && (err == nil || err.Error() != tt.err) {
			t.Errorf("countryFlag(%q) = %q, %v; want %q, %q", tt.in, got, err, tt.want, tt.err)
		}
	}
	dir := seeded(t)
	for _, argv := range [][]string{{"job", "list", "--country", "UK"}, {"board", "scan", "--country", "UK"}} {
		if r := clanker(t, dir, argv...); r.code != exitUsage || !strings.Contains(r.stderr, "did you mean GB?") {
			t.Errorf("%v: %+v", argv, r)
		}
	}
}

func TestJobListOpen(t *testing.T) {
	dir := seeded(t)
	const id = "kestrel-backend-engineer"
	path := filepath.Join(dir, "jobs", id+".md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), "closed: false", "closed: true", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if all := listIDs(t, dir, "--status", "DECLINED"); !slices.Contains(all, id) {
		t.Fatalf("closed job is listed without --open: %v", all)
	}
	if got := listIDs(t, dir, "--open"); len(got) != 14 || slices.Contains(got, id) {
		t.Errorf("--open: %v", got)
	}
	if got := listIDs(t, dir, "--open", "--status", "DECLINED"); slices.Contains(got, id) {
		t.Errorf("--open with --status: %v", got)
	}
	if got := listIDs(t, dir, "--open", "--country", "EMEA"); slices.Contains(got, id) || len(got) != 2 {
		t.Errorf("--open with --country: %v", got)
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		in   string
		n    int
		want string
	}{
		{"short", 10, "short"},
		{"exactly10!", 10, "exactly10!"},
		{"eleven char", 10, "eleven ch…"},
		{"ÅÄÖ日本語テスト株式会社", 6, "ÅÄÖ日本…"},
		{"", 3, ""},
	}
	for _, tt := range tests {
		got := truncate(tt.in, tt.n)
		if got != tt.want || !utf8.ValidString(got) || utf8.RuneCountInString(got) > tt.n {
			t.Errorf("truncate(%q, %d) = %q, want %q", tt.in, tt.n, got, tt.want)
		}
	}
}

func TestJobListTableTruncates(t *testing.T) {
	dir := seeded(t)
	long := strings.Repeat("Ü", 60)
	if r := clanker(t, dir, "job", "company", "kestrel-backend-engineer", long); r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	r := clanker(t, dir, "job", "list")
	if !strings.Contains(r.stdout, strings.Repeat("Ü", 23)+"…") || strings.Contains(r.stdout, strings.Repeat("Ü", 24)) {
		t.Errorf("company not cut at 24 runes:\n%s", r.stdout)
	}
	if !strings.Contains(r.stdout, "kestrel-backend-engineer") {
		t.Errorf("id was cut:\n%s", r.stdout)
	}
	if got := listIDs(t, dir, "--company", long); len(got) != 1 {
		t.Errorf("json keeps the full company: %v", got)
	}
}

func TestJobListURL(t *testing.T) {
	dir := seeded(t)
	r := clanker(t, dir, "job", "list", "--json", "--company", "kestrel")
	var items []listItem
	if err := json.Unmarshal([]byte(r.stdout), &items); err != nil || len(items) != 1 || !strings.HasPrefix(items[0].URL, "https://") {
		t.Errorf("%v: %q", err, r.stdout)
	}
	if !strings.Contains(r.stdout, `"url"`) {
		t.Errorf("no url field: %q", r.stdout)
	}
}

func TestJobListEmpty(t *testing.T) {
	dir := t.TempDir()
	if _, err := workspace.Init(dir); err != nil {
		t.Fatal(err)
	}
	if r := clanker(t, dir, "job", "list", "--json"); r.code != exitOK || strings.TrimSpace(r.stdout) != "[]" {
		t.Errorf("%+v", r)
	}
}

func TestJobShow(t *testing.T) {
	dir := seeded(t)
	r := clanker(t, dir, "job", "show", "kestrel-backend-engineer", "--json")
	var out map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &out); err != nil {
		t.Fatalf("%v: %q", err, r.stdout)
	}
	if out["company"] != "Kestrel" || out["status"] != "DECLINED" || out["body"] != "\n## Description\n" || out["apply"] != nil {
		t.Errorf("show: %v", out)
	}
	if traps, ok := out["agent_trap"].([]any); !ok || len(traps) != 0 {
		t.Errorf("agent_trap of a job without traps: %v", out["agent_trap"])
	}
	file, _ := os.ReadFile(filepath.Join(dir, "jobs", "kestrel-backend-engineer.md"))
	if r := clanker(t, dir, "job", "show", "kestrel-backend-engineer"); r.stdout != string(file) {
		t.Errorf("human show is not the file:\n%s", r.stdout)
	}
	for _, id := range []string{"missing-job", "../profile"} {
		if r := clanker(t, dir, "job", "show", id); r.code != exitFail {
			t.Errorf("%s: exit %d", id, r.code)
		}
	}
}

func TestJobStatusAndNote(t *testing.T) {
	dir := seeded(t)
	path := filepath.Join(dir, "jobs", "tidewater-senior-backend-engineer.md")
	before, _ := os.ReadFile(path)

	if r := clanker(t, dir, "job", "status", "tidewater-senior-backend-engineer", "APPLIED", "--note", "applied via Ashby"); r.code != exitOK {
		t.Fatalf("status: %+v", r)
	}
	if r := clanker(t, dir, "job", "note", "tidewater-senior-backend-engineer", "recruiter replied"); r.code != exitOK {
		t.Fatalf("note: %+v", r)
	}
	after, _ := os.ReadFile(path)

	var removed, added []string
	bl, al := strings.Split(string(before), "\n"), strings.Split(string(after), "\n")
	for _, l := range bl {
		if !strings.Contains(string(after), l+"\n") {
			removed = append(removed, l)
		}
	}
	for _, l := range al {
		if !strings.Contains(string(before), l+"\n") && l != "" {
			added = append(added, l)
		}
	}
	wantAdded := []string{
		"status: APPLIED",
		"  - {at: 2026-12-02, status: APPLIED, note: applied via Ashby}",
		"  - {at: 2026-12-02, status: APPLIED, note: recruiter replied}",
	}
	if strings.Join(removed, "|") != "status: NOT_APPLIED" || strings.Join(added, "|") != strings.Join(wantAdded, "|") {
		t.Errorf("diff removed %q added %q", removed, added)
	}

	r := clanker(t, dir, "job", "status", "tidewater-senior-backend-engineer", "APPLIED")
	if r.code != exitFail || !strings.Contains(r.stderr, "clanker job note") {
		t.Errorf("same status: %+v", r)
	}
	if again, _ := os.ReadFile(path); string(again) != string(after) {
		t.Error("refused status change wrote the file")
	}
	if r := clanker(t, dir, "job", "status", "tidewater-senior-backend-engineer", "DONE"); r.code != exitUsage {
		t.Errorf("unknown status: exit %d", r.code)
	}
	if r := clanker(t, dir, "job", "note", "missing-job", "x"); r.code != exitFail {
		t.Errorf("missing job: exit %d", r.code)
	}
}

func TestJobCompany(t *testing.T) {
	dir := seeded(t)
	const id = "tidewater-senior-backend-engineer"
	r := clanker(t, dir, "job", "company", id, "  Tidewater Labs ", "--json")
	var out map[string]any
	if err := json.Unmarshal([]byte(r.stdout), &out); r.code != exitOK || err != nil {
		t.Fatalf("%v: %+v", err, r)
	}
	if out["id"] != id || out["company"] != "Tidewater Labs" {
		t.Errorf("renamed job: %v", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "jobs", id+".md")); err != nil {
		t.Errorf("file moved: %v", err)
	}
	hist := out["history"].([]any)
	last := hist[len(hist)-1].(map[string]any)
	if last["note"] != "company renamed from Tidewater to Tidewater Labs" || last["status"] != out["status"] {
		t.Errorf("last history entry: %v", last)
	}
	path := filepath.Join(dir, "jobs", id+".md")
	before, _ := os.ReadFile(path)
	tests := []struct {
		argv []string
		code int
	}{
		{[]string{id, "Tidewater Labs"}, exitFail},
		{[]string{id, "   "}, exitUsage},
		{[]string{id, ""}, exitUsage},
		{[]string{id, "Tide\nwater"}, exitUsage},
		{[]string{"missing-job", "Acme"}, exitFail},
	}
	for _, tt := range tests {
		if r := clanker(t, dir, append([]string{"job", "company"}, tt.argv...)...); r.code != tt.code {
			t.Errorf("%q: exit %d, want %d", tt.argv, r.code, tt.code)
		}
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Error("a refused rename wrote the file")
	}
}

func TestJobListHidesDiscarded(t *testing.T) {
	dir := seeded(t)
	const id = "kestrel-backend-engineer"
	if r := clanker(t, dir, "job", "status", id, "DISCARDED", "--note", "too far"); r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	if len(listIDs(t, dir)) != 14 || slices.Contains(listIDs(t, dir), id) {
		t.Error("a discarded job is listed")
	}
	if got := listIDs(t, dir, "--status", "DISCARDED"); len(got) != 1 || got[0] != id {
		t.Errorf("--status DISCARDED: %v", got)
	}
	if r := clanker(t, dir, "job", "status", id, "SUGGESTED"); r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	if got := listIDs(t, dir, "--status", "SUGGESTED"); len(got) != 1 || len(listIDs(t, dir)) != 15 {
		t.Errorf("suggested: %v", got)
	}
}
