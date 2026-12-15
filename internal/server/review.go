package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/cdimonaco/job-apply-clanker/internal/answers"
	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

const (
	maxTextFile    = 1 << 20
	maxPreview     = 2 << 20
	maxDecision    = 256 << 10
	maxFeedback    = 2000
	previewCSP     = "default-src 'none'; style-src 'unsafe-inline'; img-src data:; frame-ancestors 'self'; sandbox"
	staleAnswers   = "The answers changed since you opened the page. Reload to see the new version; your edits are still in the form."
	answersProblem = "required answer missing"
)

var errNotRegular = errors.New("not a regular file, or too large")

// openRegular opens path when it is a regular file of at most max bytes.
// A link is never followed, and opening does not block on a pipe.
func openRegular(path string, max int64) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) {
			return nil, errNotRegular
		}
		return nil, err
	}
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > max {
		_ = f.Close()
		if err == nil {
			err = errNotRegular
		}
		return nil, err
	}
	return f, nil
}

func readRegular(path string, max int64) ([]byte, error) {
	f, err := openRegular(path, max)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	data, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > max {
		return nil, errNotRegular
	}
	return data, nil
}

func (s *Server) appPath(id, name string) (string, error) {
	dir := filepath.Join(s.ws.ApplicationsPath(), id)
	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errNotRegular
	}
	return filepath.Join(dir, name), nil
}

// appFile reads one file of applications/<id>/. The folder itself must be a
// real folder, not a link.
func (s *Server) appFile(id, name string, max int64) ([]byte, error) {
	path, err := s.appPath(id, name)
	if err != nil {
		return nil, err
	}
	return readRegular(path, max)
}

func (s *Server) appHas(id, name string, max int64) bool {
	path, err := s.appPath(id, name)
	if err != nil {
		return false
	}
	f, err := openRegular(path, max)
	if err != nil {
		return false
	}
	_ = f.Close()
	return true
}

type optionView struct {
	Value   string
	Checked bool
	Invalid bool
}

type questionView struct {
	Index    int
	ID       string
	Question string
	Kind     string
	Required bool
	Source   string
	Missing  bool
	Invalid  bool
	Warning  string
	// Control is text, textarea, radio, checkbox or file.
	Control string
	Text    string
	Options []optionView
}

type reviewView struct {
	ID      string
	Company string
	Title   string
	// Gone is set when there is no job to review; Notice then says so.
	Gone          bool
	State         string
	StateLabel    string
	Notice        string
	Editable      bool
	Diff          []diffLine
	DiffNotice    string
	PreviewURL    string
	PreviewNotice string
	AnswersNotice string
	Questions     []questionView
	Version       string
	Problems      int
}

var applyLabels = map[string]string{
	"requested":         "waiting for the agent",
	"drafting":          "drafting",
	"ready":             "ready for review",
	"approved":          "approved",
	"changes_requested": "changes requested",
	"manual":            "manual",
	"submitted":         "submitted",
}

func applyState(j job.Job) string {
	if j.Apply == nil {
		return ""
	}
	return j.Apply.State
}

func stateNotice(j job.Job, state string, hasFolder bool) string {
	switch state {
	case "requested":
		return "The application is waiting for the agent"
	case "drafting":
		return "The agent is still drafting"
	case "approved":
		return "Approved, you can submit it"
	case "changes_requested":
		return "Changes requested: " + j.Apply.Feedback
	case "manual":
		return "Applied by hand: " + j.Apply.Feedback
	case "submitted":
		return "Submitted"
	case "":
		if hasFolder {
			return "The agent has not marked this application ready"
		}
		return "No application prepared for this job"
	}
	return ""
}

func (s *Server) newReviewView(j job.Job) reviewView {
	id := j.ID
	state := applyState(j)
	_, dirErr := os.Lstat(filepath.Join(s.ws.ApplicationsPath(), id))
	hasFolder := dirErr == nil
	v := reviewView{
		ID: id, Company: j.Company, Title: j.Title,
		State:      state,
		StateLabel: applyLabels[state],
		Notice:     stateNotice(j, state, hasFolder),
	}
	if !hasFolder && state == "" {
		return v
	}

	tailored, tailoredErr := s.appFile(id, "cv.md", maxTextFile)
	base, baseErr := readRegular(filepath.Join(s.ws.Dir, "cv", "base.md"), maxTextFile)
	switch {
	case tailoredErr != nil:
		v.DiffNotice = "cv.md has not been prepared"
	case baseErr != nil:
		v.DiffNotice = "No base CV in markdown to compare with"
	default:
		v.Diff = diffText(string(base), string(tailored))
	}

	if s.appHas(id, "cv.html", maxPreview) {
		v.PreviewURL = "/jobs/" + id + "/review/cv.html"
	} else {
		v.PreviewNotice = "No printable CV yet"
		if s.appHas(id, "cv.pdf", 1<<30) {
			v.PreviewNotice += ". Open applications/" + id + "/cv.pdf to check it"
		}
	}

	data, err := s.appFile(id, "answers.yaml", maxTextFile)
	if err != nil {
		v.AnswersNotice = "The answers have not been prepared"
		return v
	}
	qs, err := answers.Parse(data)
	if err != nil {
		v.AnswersNotice = "answers.yaml cannot be read: " + err.Error()
		return v
	}
	v.Version = answers.Version(data)
	v.Editable = state == "ready"
	for i, q := range qs {
		qv := newQuestionView(i, q)
		if q.Problem() != "" {
			v.Problems++
		}
		v.Questions = append(v.Questions, qv)
	}
	return v
}

func answerValues(a any) (values []string, isList bool) {
	switch a := a.(type) {
	case []string:
		return a, true
	case string:
		if strings.TrimSpace(a) != "" {
			return []string{a}, false
		}
	}
	return nil, false
}

func newQuestionView(i int, q answers.Question) questionView {
	qv := questionView{Index: i, ID: q.ID, Question: q.Question, Kind: q.Kind, Required: q.Required, Source: q.By}
	if qv.Source == "" {
		qv.Source = "empty"
	}
	values, isList := answerValues(q.Answer)
	problem := q.Problem()
	qv.Missing = problem == answersProblem
	qv.Invalid = problem != "" && !qv.Missing
	listForSingle := isList && q.Kind != "multichoice"
	switch problem {
	case "a list is not a valid answer to a single choice":
		qv.Warning = fmt.Sprintf("The stored answer is a list, which a single choice cannot take: %s. Pick one.", strings.Join(values, ", "))
	case "answer is not one of the options":
		qv.Warning = fmt.Sprintf("The stored answer %s is not one of the options. Pick a valid one.", strings.Join(values, ", "))
	}

	options := q.Options
	switch q.Kind {
	case "file":
		qv.Control = "file"
		qv.Text = strings.Join(values, ", ")
		return qv
	case "textarea":
		qv.Control = "textarea"
	case "text":
		qv.Control = "text"
	case "choice", "boolean":
		if q.Kind == "boolean" && len(options) == 0 {
			options = []string{"Yes", "No"}
		}
		qv.Control = "radio"
		if len(options) == 0 {
			qv.Control = "text"
		}
	case "multichoice":
		qv.Control = "checkbox"
	}
	if qv.Control == "text" || qv.Control == "textarea" {
		if !listForSingle && len(values) > 0 {
			qv.Text = values[0]
		}
		return qv
	}
	for _, o := range options {
		qv.Options = append(qv.Options, optionView{Value: o, Checked: !listForSingle && slices.Contains(values, o)})
	}
	if !listForSingle {
		for _, v := range values {
			if !slices.Contains(options, v) {
				qv.Options = append(qv.Options, optionView{Value: v, Checked: true, Invalid: true})
			}
		}
	}
	return qv
}

func (s *Server) handleReview(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !job.ValidID(id) {
		http.Error(w, "invalid job id", http.StatusBadRequest)
		return
	}
	j, _, err := s.ws.ReadJob(id)
	switch {
	case errors.Is(err, workspace.ErrJobNotFound):
		s.writeHTMLStatus(w, http.StatusNotFound, "layout", pageData{Review: &reviewView{ID: id, Gone: true, Notice: "No job with this id"}})
		return
	case err != nil:
		s.log.Warn("job file cannot be read", "id", id, "error", err)
		s.writeHTMLStatus(w, http.StatusInternalServerError, "layout", pageData{Review: &reviewView{ID: id, Gone: true, Notice: "This job file cannot be read. Run clanker validate to see why."}})
		return
	}
	v := s.newReviewView(j)
	s.writeHTML(w, "layout", pageData{Review: &v})
}

func (s *Server) handleReviewCV(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !job.ValidID(id) {
		http.Error(w, "invalid job id", http.StatusBadRequest)
		return
	}
	data, err := s.appFile(id, "cv.html", maxPreview)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Content-Security-Policy", previewCSP)
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

type decisionRequest struct {
	Decision string         `json:"decision"`
	Version  string         `json:"version"`
	Answers  map[string]any `json:"answers"`
	Feedback string         `json:"feedback"`
}

type httpError struct {
	code int
	msg  string
}

func (e httpError) Error() string { return e.msg }

func badRequest(format string, a ...any) error {
	return httpError{http.StatusBadRequest, fmt.Sprintf(format, a...)}
}

// normalizeFeedback must stay equal to normalizeFeedback in static/js/review-rules.js.
func normalizeFeedback(s string) string { return strings.TrimSpace(s) }

// submittedAnswer turns a decoded JSON value into a string or a []string.
func submittedAnswer(v any) (any, bool) {
	switch v := v.(type) {
	case string:
		return strings.TrimSpace(v), true
	case []any:
		list := []string{}
		for _, item := range v {
			s, ok := item.(string)
			if !ok {
				return nil, false
			}
			list = append(list, strings.TrimSpace(s))
		}
		return list, true
	}
	return nil, false
}

func sameAnswer(a, b any) bool {
	switch a := a.(type) {
	case string:
		b, ok := b.(string)
		return ok && a == strings.TrimSpace(b)
	case []string:
		b, ok := b.([]string)
		if !ok || len(a) != len(b) {
			return false
		}
		for i := range a {
			if a[i] != strings.TrimSpace(b[i]) {
				return false
			}
		}
		return true
	}
	return false
}

func (s *Server) handleDecision(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !job.ValidID(id) {
		writeJSONError(w, http.StatusBadRequest, "invalid job id")
		return
	}
	var req decisionRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxDecision)).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "the request body is not valid JSON or is too large")
		return
	}
	var to string
	switch req.Decision {
	case "approve":
		to = "approved"
	case "changes":
		to = "changes_requested"
	default:
		writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("unknown decision %q (want approve or changes)", req.Decision))
		return
	}
	submitted := make(map[string]any, len(req.Answers))
	for qid, raw := range req.Answers {
		v, ok := submittedAnswer(raw)
		if !ok {
			writeJSONError(w, http.StatusBadRequest, fmt.Sprintf("the answer to %s is neither text nor a list of text", qid))
			return
		}
		submitted[qid] = v
	}
	feedback := normalizeFeedback(req.Feedback)
	now := s.now()

	_, err := s.ws.UpdateJobEmit(id, func(j *job.Job) (*workspace.Event, error) {
		if err := job.SetApplyStateByPerson(j, to, feedback); err != nil {
			return nil, httpError{http.StatusConflict, notReadyMessage(j)}
		}
		data, err := s.appFile(id, "answers.yaml", maxTextFile)
		if errors.Is(err, fs.ErrNotExist) {
			return nil, httpError{http.StatusNotFound, "this application has no answers.yaml"}
		}
		if err != nil {
			return nil, badRequest("answers.yaml cannot be read")
		}
		qs, err := answers.Parse(data)
		if err != nil {
			return nil, badRequest("answers.yaml cannot be read: %v", err)
		}
		if answers.Version(data) != req.Version {
			return nil, httpError{http.StatusConflict, staleAnswers}
		}
		changed := false
		for qid, value := range submitted {
			i := slices.IndexFunc(qs, func(q answers.Question) bool { return q.ID == qid })
			if i < 0 {
				return nil, badRequest("unknown question %q", qid)
			}
			q := &qs[i]
			if q.Kind == "file" {
				continue
			}
			_, isList := value.([]string)
			if isList != (q.Kind == "multichoice") {
				return nil, badRequest("the answer to %s has the wrong shape for a %s question", qid, q.Kind)
			}
			if sameAnswer(value, q.Answer) {
				continue
			}
			q.Answer, q.By = value, "person"
			changed = true
		}
		if to == "approved" {
			var problems []string
			for _, q := range qs {
				if p := q.Problem(); p != "" {
					problems = append(problems, q.ID+": "+p)
				}
			}
			if len(problems) > 0 {
				return nil, badRequest("cannot approve: %s", strings.Join(problems, "; "))
			}
		} else if n := utf8.RuneCountInString(feedback); n == 0 || n > maxFeedback {
			return nil, badRequest("the comment must be between 1 and %d characters (it is %d)", maxFeedback, n)
		}
		if changed {
			out, err := answers.Encode(qs)
			if err != nil {
				return nil, err
			}
			if err := workspace.WriteFileAtomic(filepath.Join(s.ws.ApplicationsPath(), id, "answers.yaml"), out); err != nil {
				return nil, err
			}
		}
		ev := &workspace.Event{At: now.UTC().Format(time.RFC3339), Type: workspace.ApplyApproved, Job: id}
		if to == "changes_requested" {
			ev.Type, ev.Feedback = workspace.ApplyChangesRequested, feedback
		}
		return ev, nil
	})
	var he httpError
	switch {
	case errors.As(err, &he):
		writeJSONError(w, he.code, he.msg)
	case errors.Is(err, workspace.ErrJobNotFound):
		writeJSONError(w, http.StatusNotFound, "job not found")
	case err != nil:
		s.log.Error("decision failed", "id", id, "error", err)
		writeJSONError(w, http.StatusInternalServerError, "the decision could not be saved")
	default:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"state": to})
	}
}

// notReadyMessage says in the person's words why a decision cannot be taken now.
func notReadyMessage(j *job.Job) string {
	if j.Apply == nil || j.Apply.State == "" {
		return "No application has been prepared for this job yet. Reload the page."
	}
	return fmt.Sprintf("This application is no longer ready for review (it is %s). Reload the page to see where it stands.", strings.ReplaceAll(j.Apply.State, "_", " "))
}
