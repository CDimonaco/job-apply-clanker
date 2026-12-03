package main

import (
	"strings"
	"testing"
)

func TestJobFetchOddAnswerIsNotClosed(t *testing.T) {
	for _, board := range []string{`{}`, `{"jobs":null}`, `{"results":[]}`} {
		dir := seeded(t)
		before := readJobFile(t, dir, elmworksSecurity)
		w := &world{ashby: map[string]string{"Elmworks": board}}
		r := clankerATS(t, dir, w.start(t), "job", "fetch", elmworksSecurity, "--json")
		if out := decodeFetch(t, r); r.code != exitFail || len(out.Failed) != 1 {
			t.Errorf("%s: %+v", board, r)
		}
		if readJobFile(t, dir, elmworksSecurity) != before {
			t.Errorf("%s: the job file changed", board)
		}
	}
}

func TestJobFetchKeepsTheDescriptionWhenThePostingHasNoText(t *testing.T) {
	dir := seeded(t)
	w := &world{ashby: map[string]string{"Elmworks": elmworksBoard("")}}
	host := w.start(t)
	if r := clankerATS(t, dir, host, "job", "fetch", elmworksSecurity); r.code != exitOK {
		t.Fatalf("%+v", r)
	}
	w.ashby["Elmworks"] = `{"jobs":[{"id":"00000000-0000-4000-8000-000000000005","title":"Infrastructure Security Engineer"}]}`
	out := decodeFetch(t, clankerATS(t, dir, host, "job", "fetch", elmworksSecurity, "--json"))
	if !strings.Contains(readJobFile(t, dir, elmworksSecurity), "Threat models") {
		t.Error("the description was erased")
	}
	if len(out.Fetched) != 1 || len(out.Fetched[0].Warnings) == 0 {
		t.Errorf("no warning: %+v", out)
	}
}

func TestJobFetchAsksAFailingBoardOnce(t *testing.T) {
	dir := seeded(t)
	path := "/posting-api/job-board/Elmworks"
	w := &world{status: map[string]int{path: 503}}
	out := decodeFetch(t, clankerATS(t, dir, w.start(t), "job", "fetch", elmworksSecurity, elmworksBackend, "--json"))
	if len(out.Failed) != 2 || len(w.hits) != 1 {
		t.Errorf("failed %v, requests %v", out.Failed, w.hits)
	}
}
