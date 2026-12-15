package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cdimonaco/job-apply-clanker/internal/answers"
	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

const reviewJob = "kestrel-backend-engineer"

const reviewAnswers = `- id: q1
  question: Are you legally authorized to work in Ireland?
  kind: choice
  options: [Yes, No]
  required: true
  answer: Yes
  by: profile
- id: q2
  question: Tell us about a client library you made faster.
  kind: textarea
  required: true
  answer: ""
  by: ""
- id: q3
  question: Which regions can you work from?
  kind: multichoice
  options: [EU, UK, US]
  required: false
  answer: [EU, UK]
  by: agent
- id: q4
  question: Current employer
  kind: text
  required: false
  answer: Elmwood Systems
  by: cv
- id: q5
  question: Do you need visa sponsorship?
  kind: boolean
  required: true
  answer: "No"
  by: person
- id: q6
  question: Upload your portfolio
  kind: file
  required: false
  answer: portfolio.pdf
  by: agent
`

const (
	baseCV     = "# Jane Doe\n\nBackend engineer.\nWorked on ingest.\n"
	tailoredCV = "# Jane Doe\n\nBackend engineer for data tooling.\nWorked on ingest.\n"
)

// prepare writes the base CV and an application folder; state "" leaves the job without an apply block.
func prepare(t *testing.T, ws *workspace.Workspace, id, state string, files map[string]string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(ws.Dir, "cv", "base.md"), []byte(baseCV), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(ws.ApplicationsPath(), id)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	setState(t, ws, id, state, "")
}

func setState(t *testing.T, ws *workspace.Workspace, id, state, feedback string) {
	t.Helper()
	if state == "" {
		return
	}
	if _, err := ws.UpdateJob(id, func(j *job.Job) error {
		j.Apply = &job.Apply{State: state, Feedback: feedback}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func readyFiles() map[string]string {
	return map[string]string{"cv.md": tailoredCV, "cv.html": "<html><body>CV</body></html>", "answers.yaml": reviewAnswers}
}

func reviewPath(id string) string { return "/jobs/" + id + "/review" }

func TestReviewPageForAReadyApplication(t *testing.T) {
	ws := seeded(t)
	prepare(t, ws, reviewJob, "ready", readyFiles())
	s := newServer(t, ws)
	rec := s.do(t, req{path: reviewPath(reviewJob)})
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		`<tr class="del">`, `<tr class="add">`, `<tr class="same">`,
		"Backend engineer for data tooling.",
		`<iframe sandbox src="/jobs/` + reviewJob + `/review/cv.html"`,
		"Are you legally authorized to work in Ireland?", "Tell us about a client library you made faster.",
		`data-qid="q1"`, `data-kind="choice"`, `data-required="true"`,
		`type="radio"`, `<textarea`, `type="checkbox"`, `type="text"`,
		"profile", "agent", "cv", "person",
		`id="approve"`, `id="request-changes"`,
		"Upload: portfolio.pdf",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	checkboxesDrawn(t, body)
	if !strings.Contains(body, "data-version=") {
		t.Error("the page does not carry the answers version")
	}
	if strings.Count(body, `class="question missing"`) != 1 {
		t.Errorf("want exactly the empty required question flagged:\n%s", body)
	}
	if !strings.Contains(body, "1 answer to fix") {
		t.Error("missing count not shown")
	}
	if strings.Contains(body, `type="file"`) {
		t.Error("a file question is editable")
	}
}

func TestReviewPageEscapesValues(t *testing.T) {
	ws := seeded(t)
	files := readyFiles()
	files["cv.md"] = "# Jane\n<script>alert('cv')</script>\n"
	files["answers.yaml"] = "- {id: q1, question: '<script>alert(\"q\")</script>', kind: text, required: false, answer: '<img src=x onerror=alert(1)>', by: agent}\n"
	prepare(t, ws, reviewJob, "ready", files)
	body := newServer(t, ws).do(t, req{path: reviewPath(reviewJob)}).Body.String()
	for _, bad := range []string{"<script>alert", "<img src=x"} {
		if strings.Contains(body, bad) {
			t.Errorf("page holds unescaped %q", bad)
		}
	}
	if !strings.Contains(body, "&lt;script&gt;alert") {
		t.Error("the value is not shown escaped")
	}
}

func TestReviewPageWarnsOnAListForAChoice(t *testing.T) {
	ws := seeded(t)
	files := readyFiles()
	files["answers.yaml"] = "- {id: q1, question: Pick one, kind: choice, options: [Yes, No], required: true, answer: [Yes, No], by: agent}\n" +
		"- {id: q2, question: Pick again, kind: choice, options: [Yes, No], required: true, answer: Maybe, by: agent}\n"
	prepare(t, ws, reviewJob, "ready", files)
	body := newServer(t, ws).do(t, req{path: reviewPath(reviewJob)}).Body.String()
	if !strings.Contains(body, "a list, which a single choice cannot take") || !strings.Contains(body, "Yes, No") {
		t.Error("no warning for a list given to a single choice")
	}
	if !strings.Contains(body, "Maybe is not one of the options") {
		t.Error("no warning for an answer outside the options")
	}
	if !strings.Contains(body, "2 answers to fix") {
		t.Error("problems not counted")
	}
}

func TestReviewPageNotReady(t *testing.T) {
	tests := []struct {
		state, feedback, want string
	}{
		{"drafting", "", "The agent is still drafting"},
		{"approved", "", "Approved, you can submit it"},
		{"changes_requested", "shorten the summary", "Changes requested: shorten the summary"},
		{"manual", "posting has instructions for AI agents", "Applied by hand: posting has instructions for AI agents"},
		{"submitted", "", "Submitted"},
	}
	for _, tt := range tests {
		t.Run(tt.state, func(t *testing.T) {
			ws := seeded(t)
			prepare(t, ws, reviewJob, "", readyFiles())
			setState(t, ws, reviewJob, tt.state, tt.feedback)
			body := newServer(t, ws).do(t, req{path: reviewPath(reviewJob)}).Body.String()
			if !strings.Contains(body, tt.want) {
				t.Errorf("page lacks %q", tt.want)
			}
			for _, bad := range []string{`id="approve"`, `id="request-changes"`} {
				if strings.Contains(body, bad) {
					t.Errorf("decision bar shown: %s", bad)
				}
			}
			if !strings.Contains(body, `<tr class="add">`) || !strings.Contains(body, "Tell us about a client library") {
				t.Error("diff and answers are not shown read-only")
			}
			if !strings.Contains(body, `class="questions" disabled`) {
				t.Error("inputs are not disabled")
			}
			for _, bad := range []string{"to fix", "ready for approval", `question missing`, `invalid"`} {
				if strings.Contains(body, bad) {
					t.Errorf("a read-only page shows %q", bad)
				}
			}
			if !strings.Contains(body, `data-state="`+tt.state+`"`) {
				t.Error("the page does not carry its state for the stale check")
			}
		})
	}
}

func TestReviewPageNoApplication(t *testing.T) {
	ws := seeded(t)
	body := newServer(t, ws).do(t, req{path: reviewPath(reviewJob)}).Body.String()
	if !strings.Contains(body, "No application prepared for this job") || strings.Contains(body, `id="approve"`) {
		t.Errorf("page:\n%s", body)
	}
}

func TestReviewPageMissingParts(t *testing.T) {
	ws := seeded(t)
	prepare(t, ws, reviewJob, "ready", map[string]string{"cv.md": tailoredCV})
	if err := os.Remove(filepath.Join(ws.Dir, "cv", "base.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(ws.ApplicationsPath(), reviewJob, "cv.pdf"), []byte("%PDF-1"), 0o644); err != nil {
		t.Fatal(err)
	}
	body := newServer(t, ws).do(t, req{path: reviewPath(reviewJob)}).Body.String()
	for _, want := range []string{
		"No base CV in markdown to compare with",
		"No printable CV yet", "applications/" + reviewJob + "/cv.pdf",
		"The answers have not been prepared",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page lacks %q", want)
		}
	}
	if strings.Contains(body, "<iframe") || strings.Contains(body, `id="approve"`) {
		t.Error("iframe or decision bar shown with nothing to show")
	}
}

func TestReviewPageUnparseableAnswers(t *testing.T) {
	ws := seeded(t)
	files := readyFiles()
	files["answers.yaml"] = "- {id: q1, question: Q, kind: text, required: true, answer: x, by: '', colour: red}\n"
	prepare(t, ws, reviewJob, "ready", files)
	body := newServer(t, ws).do(t, req{path: reviewPath(reviewJob)}).Body.String()
	if !strings.Contains(body, "answers.yaml cannot be read") || !strings.Contains(body, "colour") {
		t.Error("parse error not shown")
	}
	for _, bad := range []string{`id="review-form"`, `id="approve"`, `id="request-changes"`} {
		if strings.Contains(body, bad) {
			t.Errorf("page holds %s", bad)
		}
	}
}

func TestReviewRoutesNeedASessionAndAValidJob(t *testing.T) {
	ws := seeded(t)
	prepare(t, ws, reviewJob, "ready", readyFiles())
	s := newServer(t, ws)
	for _, path := range []string{reviewPath(reviewJob), reviewPath(reviewJob) + "/cv.html"} {
		if rec := s.do(t, req{path: path, noCookie: true}); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s without a session: %d", path, rec.Code)
		}
	}
	if rec := s.do(t, req{path: reviewPath("no-such-job")}); rec.Code != http.StatusNotFound {
		t.Errorf("unknown job: %d", rec.Code)
	}
	for _, id := range []string{"Not_An_Id", "a%2Fb", "..%2Fx"} {
		for _, suffix := range []string{"/review", "/review/cv.html"} {
			if rec := s.do(t, req{path: "/jobs/" + id + suffix}); rec.Code != http.StatusBadRequest {
				t.Errorf("%s%s: %d", id, suffix, rec.Code)
			}
		}
	}
}

const previewCSPWant = "default-src 'none'; style-src 'unsafe-inline'; img-src data:; frame-ancestors 'self'; sandbox"

func TestCVPreviewRoute(t *testing.T) {
	ws := seeded(t)
	prepare(t, ws, reviewJob, "ready", readyFiles())
	s := newServer(t, ws)
	rec := s.do(t, req{path: reviewPath(reviewJob) + "/cv.html"})
	if rec.Code != http.StatusOK || rec.Body.String() != "<html><body>CV</body></html>" {
		t.Fatalf("%d %q", rec.Code, rec.Body.String())
	}
	h := rec.Header()
	if h.Get("Content-Security-Policy") != previewCSPWant {
		t.Errorf("CSP %q", h.Get("Content-Security-Policy"))
	}
	if h.Get("Content-Type") != "text/html; charset=utf-8" || h.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("headers %v", h)
	}
	page := s.do(t, req{path: reviewPath(reviewJob)})
	if strings.Contains(page.Header().Get("Content-Security-Policy"), "sandbox") || !strings.Contains(page.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Errorf("the review page lost the global CSP: %q", page.Header().Get("Content-Security-Policy"))
	}
}

func TestCVPreviewRefusals(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "secret.html")
	if err := os.WriteFile(outside, []byte("SECRET"), 0o644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name  string
		setup func(t *testing.T, path string)
	}{
		{"missing", func(*testing.T, string) {}},
		{"symlink", func(t *testing.T, path string) {
			if err := os.Symlink(outside, path); err != nil {
				t.Fatal(err)
			}
		}},
		{"folder", func(t *testing.T, path string) {
			if err := os.Mkdir(path, 0o755); err != nil {
				t.Fatal(err)
			}
		}},
		{"over 2 MiB", func(t *testing.T, path string) {
			if err := os.WriteFile(path, make([]byte, 2<<20+1), 0o644); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ws := seeded(t)
			prepare(t, ws, reviewJob, "ready", map[string]string{"answers.yaml": reviewAnswers})
			tt.setup(t, filepath.Join(ws.ApplicationsPath(), reviewJob, "cv.html"))
			s := newServer(t, ws)
			rec := s.do(t, req{path: reviewPath(reviewJob) + "/cv.html"})
			if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "SECRET") {
				t.Errorf("%d %q", rec.Code, rec.Body.String())
			}
			if page := s.do(t, req{path: reviewPath(reviewJob)}).Body.String(); strings.Contains(page, "<iframe") {
				t.Error("the review page embeds a file the route refuses")
			}
		})
	}
}

func TestCVPreviewApplicationsFolderLink(t *testing.T) {
	ws := seeded(t)
	prepare(t, ws, reviewJob, "ready", readyFiles())
	elsewhere := t.TempDir()
	if err := os.WriteFile(filepath.Join(elsewhere, "cv.html"), []byte("SECRET"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(ws.ApplicationsPath(), reviewJob)
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, dir); err != nil {
		t.Fatal(err)
	}
	rec := newServer(t, ws).do(t, req{path: reviewPath(reviewJob) + "/cv.html"})
	if rec.Code != http.StatusNotFound || strings.Contains(rec.Body.String(), "SECRET") {
		t.Errorf("%d %q", rec.Code, rec.Body.String())
	}
}

func answersPath(ws *workspace.Workspace, id string) string {
	return filepath.Join(ws.ApplicationsPath(), id, "answers.yaml")
}

func jobBytes(t *testing.T, ws *workspace.Workspace, id string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(ws.JobsPath(), id+".md"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func decide(t *testing.T, s *Server, id string, body any) *httptest.ResponseRecorder {
	t.Helper()
	data, ok := body.(string)
	if !ok {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		data = string(raw)
	}
	return s.do(t, req{method: http.MethodPost, path: reviewPath(id), body: data})
}

func currentVersion(t *testing.T, ws *workspace.Workspace, id string) string {
	t.Helper()
	data, err := os.ReadFile(answersPath(ws, id))
	if err != nil {
		t.Fatal(err)
	}
	return answers.Version(data)
}

func storedAnswers(t *testing.T, ws *workspace.Workspace, id string) map[string]answers.Question {
	t.Helper()
	data, err := os.ReadFile(answersPath(ws, id))
	if err != nil {
		t.Fatal(err)
	}
	qs, err := answers.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]answers.Question{}
	for _, q := range qs {
		m[q.ID] = q
	}
	return m
}

func events(t *testing.T, ws *workspace.Workspace) []workspace.Event {
	t.Helper()
	evs, _, err := ws.ReadEvents(false)
	if err != nil {
		t.Fatal(err)
	}
	return evs
}

func TestApproveSavesOnlyChangedAnswers(t *testing.T) {
	ws := seeded(t)
	prepare(t, ws, reviewJob, "ready", readyFiles())
	s := newServer(t, ws)
	rec := decide(t, s, reviewJob, map[string]any{
		"decision": "approve",
		"version":  currentVersion(t, ws, reviewJob),
		"answers": map[string]any{
			"q1": "Yes",
			"q2": "  Cut p99 latency by 40% in the Tidewater client.\n",
			"q3": []string{"EU", "UK"},
			"q4": " Elmwood Systems ",
			"q6": "evil.pdf",
		},
		"feedback": "ignored on approval",
	})
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"state":"approved"}` {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	got := storedAnswers(t, ws, reviewJob)
	if q := got["q2"]; q.Answer != "Cut p99 latency by 40% in the Tidewater client." || q.By != "person" {
		t.Errorf("q2 %+v", q)
	}
	for id, by := range map[string]string{"q1": "profile", "q3": "agent", "q4": "cv", "q5": "person", "q6": "agent"} {
		if got[id].By != by {
			t.Errorf("%s by %q, want %q", id, got[id].By, by)
		}
	}
	if got["q6"].Answer != "portfolio.pdf" {
		t.Errorf("a file answer was overwritten: %v", got["q6"].Answer)
	}
	j, _, _ := ws.ReadJob(reviewJob)
	if j.Apply.State != "approved" {
		t.Errorf("state %q", j.Apply.State)
	}
	evs := events(t, ws)
	if len(evs) != 1 || evs[0].Type != "apply.approved" || evs[0].Job != reviewJob || evs[0].Feedback != "" {
		t.Errorf("events %+v", evs)
	}
	if j.Status != job.Declined {
		t.Errorf("approving changed the job status to %s", j.Status)
	}
}

func TestApproveWithNothingChangedKeepsTheFile(t *testing.T) {
	ws := seeded(t)
	files := readyFiles()
	files["answers.yaml"] = strings.Replace(reviewAnswers, `answer: ""`, `answer: Done`, 1)
	prepare(t, ws, reviewJob, "ready", files)
	before, _ := os.ReadFile(answersPath(ws, reviewJob))
	rec := decide(t, newServer(t, ws), reviewJob, map[string]any{"decision": "approve", "version": currentVersion(t, ws, reviewJob), "answers": map[string]any{"q4": "Elmwood Systems\n"}})
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	after, _ := os.ReadFile(answersPath(ws, reviewJob))
	if string(before) != string(after) {
		t.Error("answers.yaml was rewritten with nothing changed")
	}
}

func TestRequestChangesSavesAnswersAndFeedback(t *testing.T) {
	ws := seeded(t)
	prepare(t, ws, reviewJob, "ready", readyFiles())
	s := newServer(t, ws)
	rec := decide(t, s, reviewJob, map[string]any{
		"decision": "changes",
		"version":  currentVersion(t, ws, reviewJob),
		"answers":  map[string]any{"q3": []string{"EU"}, "q4": "Tidewater"},
		"feedback": "  Shorten the summary.\nMention ingest.  ",
	})
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != `{"state":"changes_requested"}` {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
	got := storedAnswers(t, ws, reviewJob)
	if q := got["q4"]; q.Answer != "Tidewater" || q.By != "person" {
		t.Errorf("q4 %+v", q)
	}
	if q := got["q3"]; q.By != "person" || len(q.Answer.([]string)) != 1 {
		t.Errorf("q3 %+v", q)
	}
	if got["q2"].Answer != "" {
		t.Errorf("an empty required answer blocked or changed: %+v", got["q2"])
	}
	j, _, _ := ws.ReadJob(reviewJob)
	if j.Apply.State != "changes_requested" || j.Apply.Feedback != "Shorten the summary.\nMention ingest." {
		t.Errorf("apply %+v", j.Apply)
	}
	evs := events(t, ws)
	if len(evs) != 1 || evs[0].Type != "apply.changes_requested" || evs[0].Feedback != "Shorten the summary.\nMention ingest." {
		t.Errorf("events %+v", evs)
	}
}

func TestDecisionRefusals(t *testing.T) {
	long := strings.Repeat("x", 2001)
	full := map[string]any{"q2": "An answer"}
	tests := []struct {
		name    string
		state   string
		files   func(map[string]string)
		body    func(version string) any
		want    int
		message string
	}{
		{"not ready", "drafting", nil, func(v string) any { return map[string]any{"decision": "approve", "version": v, "answers": full} }, 409, "no longer ready for review (it is drafting)"},
		{"already approved", "approved", nil, func(v string) any { return map[string]any{"decision": "changes", "version": v, "feedback": "x"} }, 409, "(it is approved)"},
		{"no application", "", nil, func(v string) any { return map[string]any{"decision": "approve", "version": v} }, 409, "No application has been prepared"},
		{"version mismatch", "ready", nil, func(string) any { return map[string]any{"decision": "approve", "version": "abc", "answers": full} }, 409, "Reload to see the new version"},
		{"unknown question", "ready", nil, func(v string) any {
			return map[string]any{"decision": "approve", "version": v, "answers": map[string]any{"q2": "x", "q99": "y"}}
		}, 400, "q99"},
		{"required empty", "ready", nil, func(v string) any { return map[string]any{"decision": "approve", "version": v} }, 400, "q2: required answer missing"},
		{"required blank", "ready", nil, func(v string) any {
			return map[string]any{"decision": "approve", "version": v, "answers": map[string]any{"q2": "   "}}
		}, 400, "q2: required answer missing"},
		{"outside options", "ready", nil, func(v string) any {
			return map[string]any{"decision": "approve", "version": v, "answers": map[string]any{"q1": "Maybe", "q2": "x"}}
		}, 400, "q1: answer is not one of the options"},
		{"multichoice outside options", "ready", nil, func(v string) any {
			return map[string]any{"decision": "approve", "version": v, "answers": map[string]any{"q3": []string{"EU", "Mars"}, "q2": "x"}}
		}, 400, "q3"},
		{"list for a choice", "ready", nil, func(v string) any {
			return map[string]any{"decision": "approve", "version": v, "answers": map[string]any{"q1": []string{"Yes"}, "q2": "x"}}
		}, 400, "q1"},
		{"text for a multichoice", "ready", nil, func(v string) any {
			return map[string]any{"decision": "approve", "version": v, "answers": map[string]any{"q3": "EU", "q2": "x"}}
		}, 400, "q3"},
		{"number as answer", "ready", nil, func(v string) any {
			return `{"decision":"approve","version":"` + v + `","answers":{"q2":5}}`
		}, 400, "q2"},
		{"empty feedback", "ready", nil, func(v string) any { return map[string]any{"decision": "changes", "version": v} }, 400, "comment"},
		{"blank feedback", "ready", nil, func(v string) any { return map[string]any{"decision": "changes", "version": v, "feedback": " \n "} }, 400, "comment"},
		{"feedback of 2001 characters", "ready", nil, func(v string) any { return map[string]any{"decision": "changes", "version": v, "feedback": long} }, 400, "2000"},
		{"unknown decision", "ready", nil, func(v string) any { return map[string]any{"decision": "reject", "version": v} }, 400, "decision"},
		{"not json", "ready", nil, func(string) any { return "nope" }, 400, "JSON"},
		{"body over 256 KiB", "ready", nil, func(v string) any {
			return `{"decision":"changes","version":"` + v + `","feedback":"` + strings.Repeat("a", 256<<10) + `"}`
		}, 400, "too large"},
		{"no answers.yaml", "ready", func(f map[string]string) { delete(f, "answers.yaml") }, func(string) any { return map[string]any{"decision": "approve", "version": "x"} }, 404, "answers.yaml"},
		{"unparseable answers.yaml", "ready", func(f map[string]string) { f["answers.yaml"] = "- {id: q1, colour: red}\n" }, func(v string) any { return map[string]any{"decision": "approve", "version": v} }, 400, "answers.yaml"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ws := seeded(t)
			files := readyFiles()
			if tt.files != nil {
				tt.files(files)
			}
			prepare(t, ws, reviewJob, tt.state, files)
			version := ""
			if _, ok := files["answers.yaml"]; ok {
				version = currentVersion(t, ws, reviewJob)
			}
			jobBefore := jobBytes(t, ws, reviewJob)
			answersBefore, _ := os.ReadFile(answersPath(ws, reviewJob))
			rec := decide(t, newServer(t, ws), reviewJob, tt.body(version))
			if rec.Code != tt.want || !strings.Contains(rec.Body.String(), tt.message) {
				t.Errorf("%d %q, want %d containing %q", rec.Code, rec.Body.String(), tt.want, tt.message)
			}
			var e map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil || e["error"] == "" {
				t.Errorf("not a JSON error: %q", rec.Body.String())
			}
			answersAfter, _ := os.ReadFile(answersPath(ws, reviewJob))
			if jobBytes(t, ws, reviewJob) != jobBefore || string(answersBefore) != string(answersAfter) {
				t.Error("a refused decision wrote something")
			}
			if evs := events(t, ws); len(evs) != 0 {
				t.Errorf("events %+v", evs)
			}
		})
	}
}

func TestRefusedApprovalSavesNoAnswers(t *testing.T) {
	ws := seeded(t)
	prepare(t, ws, reviewJob, "ready", readyFiles())
	s := newServer(t, ws)
	body := map[string]any{"decision": "approve", "version": currentVersion(t, ws, reviewJob), "answers": map[string]any{"q4": "Changed"}}
	if rec := decide(t, s, reviewJob, body); rec.Code != http.StatusBadRequest {
		t.Fatalf("%d", rec.Code)
	}
	if storedAnswers(t, ws, reviewJob)["q4"].Answer != "Elmwood Systems" {
		t.Error("an answer was saved although the approval was refused")
	}
}

func TestDecisionFeedbackOf2000Characters(t *testing.T) {
	ws := seeded(t)
	prepare(t, ws, reviewJob, "ready", readyFiles())
	rec := decide(t, newServer(t, ws), reviewJob, map[string]any{"decision": "changes", "version": currentVersion(t, ws, reviewJob), "feedback": strings.Repeat("é", 2000)})
	if rec.Code != http.StatusOK {
		t.Fatalf("%d %s", rec.Code, rec.Body.String())
	}
}

func TestDecisionGuards(t *testing.T) {
	ws := seeded(t)
	prepare(t, ws, reviewJob, "ready", readyFiles())
	s := newServer(t, ws)
	body := `{"decision":"changes","version":"x","feedback":"y"}`
	for name, r := range map[string]req{
		"no origin":      {method: http.MethodPost, path: reviewPath(reviewJob), body: body, noOrigin: true},
		"foreign origin": {method: http.MethodPost, path: reviewPath(reviewJob), body: body, origin: "http://evil.test"},
		"no session":     {method: http.MethodPost, path: reviewPath(reviewJob), body: body, noCookie: true},
		"bad host":       {method: http.MethodPost, path: reviewPath(reviewJob), body: body, host: "evil.test"},
	} {
		rec := s.do(t, r)
		if rec.Code != http.StatusForbidden && rec.Code != http.StatusUnauthorized && rec.Code != http.StatusBadRequest {
			t.Errorf("%s: %d", name, rec.Code)
		}
		if rec.Code == http.StatusOK {
			t.Errorf("%s accepted", name)
		}
	}
	if evs := events(t, ws); len(evs) != 0 {
		t.Errorf("events %+v", evs)
	}
	if rec := s.do(t, req{method: http.MethodPost, path: reviewPath("no-such-job"), body: body}); rec.Code != http.StatusNotFound && rec.Code != http.StatusConflict {
		t.Errorf("unknown job: %d", rec.Code)
	}
	if rec := s.do(t, req{method: http.MethodPost, path: "/jobs/Bad_Id/review", body: body}); rec.Code != http.StatusBadRequest {
		t.Errorf("bad id: %d", rec.Code)
	}
}
