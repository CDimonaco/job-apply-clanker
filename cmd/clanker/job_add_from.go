package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/cdimonaco/job-apply-clanker/internal/ats"
	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/place"
	"github.com/cdimonaco/job-apply-clanker/internal/posting"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

const (
	maxAddInput    = 8 << 20
	maxAddEntries  = 100
	maxAddLine     = 200
	maxAddNote     = 500
	minDescription = 200
)

var addStatuses = []job.Status{job.Suggested, job.NotApplied, job.Discarded}

// postingInput is one posting as the agent read it on a page.
type postingInput struct {
	URL         string `json:"url"`
	Company     string `json:"company"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Location    string `json:"location"`
	Remote      string `json:"remote"`
	Pay         string `json:"pay"`
	PayPeriod   string `json:"pay_period"`
	Status      string `json:"status"`
	Note        string `json:"note"`
}

type addedJob struct {
	ID        string   `json:"id"`
	AgentTrap []string `json:"agent_trap"`
	Warnings  []string `json:"warnings"`
	Similar   []string `json:"similar"`
}

type duplicateJob struct {
	Index  int        `json:"index"`
	ID     string     `json:"id"`
	Status job.Status `json:"status"`
}

type addFailure struct {
	Index int    `json:"index"`
	Field string `json:"field,omitempty"`
	Error string `json:"error"`
}

type addOutput struct {
	Added      []addedJob     `json:"added"`
	Duplicates []duplicateJob `json:"duplicates"`
	Failed     []addFailure   `json:"failed"`
}

// fieldError is a problem with one field of a posting.
type fieldError struct{ field, msg string }

func (e fieldError) Error() string { return e.msg }

// knownJob is what the duplicate check needs of a job already in the workspace.
type knownJob struct {
	id, company, title, url, ats, ref string
	status                            job.Status
}

func loadKnown(ws *workspace.Workspace) ([]knownJob, error) {
	ids, err := ws.JobIDs()
	if err != nil {
		return nil, err
	}
	var known []knownJob
	for _, id := range ids {
		if j, _, err := ws.ReadJob(id); err == nil {
			known = append(known, knownJob{id, j.Company, j.Title, job.NormalizeURL(j.URL), j.ATS, j.ATSRef, j.Status})
		}
	}
	return known, nil
}

func (a *app) addFrom(from string) error {
	raw, err := a.readAddInput(from)
	if err != nil {
		return err
	}
	entries, err := splitPostings(raw)
	if err != nil {
		return usageError{err}
	}
	ws, err := a.workspace()
	if err != nil {
		return err
	}
	known, err := loadKnown(ws)
	if err != nil {
		return err
	}
	out := addOutput{Added: []addedJob{}, Duplicates: []duplicateJob{}, Failed: []addFailure{}}
	for i, entry := range entries {
		if err := a.ctx.Err(); err != nil {
			return err
		}
		added, dup, err := a.addOne(ws, &known, entry)
		var fe fieldError
		switch {
		case errors.As(err, &fe):
			out.Failed = append(out.Failed, addFailure{i, fe.field, fe.msg})
		case err != nil:
			out.Failed = append(out.Failed, addFailure{Index: i, Error: err.Error()})
		case dup != nil:
			dup.Index = i
			out.Duplicates = append(out.Duplicates, *dup)
		default:
			out.Added = append(out.Added, *added)
		}
	}
	if err := a.print(out, func(w io.Writer) error { return writeAddSummary(w, out) }); err != nil {
		return err
	}
	if len(out.Failed) > 0 {
		return silentError{}
	}
	return nil
}

func (a *app) readAddInput(from string) ([]byte, error) {
	r := a.stdin
	if from != "-" {
		f, err := os.Open(from)
		if err != nil {
			return nil, err
		}
		defer func() { _ = f.Close() }()
		r = f
	}
	raw, err := io.ReadAll(io.LimitReader(r, maxAddInput+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > maxAddInput {
		return nil, usageError{fmt.Errorf("the input is larger than %d MiB", maxAddInput>>20)}
	}
	return raw, nil
}

func splitPostings(raw []byte) ([]json.RawMessage, error) {
	raw = bytes.TrimSpace(raw)
	switch {
	case len(raw) == 0:
		return nil, errors.New("the input is empty")
	case !json.Valid(raw):
		return nil, errors.New("the input is not valid JSON")
	case raw[0] == '{':
		return []json.RawMessage{raw}, nil
	case raw[0] != '[':
		return nil, errors.New("the input must be a JSON object or an array of objects")
	}
	var entries []json.RawMessage
	if err := json.Unmarshal(raw, &entries); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, errors.New("the array is empty")
	}
	if len(entries) > maxAddEntries {
		return nil, fmt.Errorf("the array has %d postings, the limit is %d", len(entries), maxAddEntries)
	}
	return entries, nil
}

func decodePosting(entry json.RawMessage) (postingInput, error) {
	var in postingInput
	dec := json.NewDecoder(bytes.NewReader(entry))
	dec.DisallowUnknownFields()
	err := dec.Decode(&in)
	var typeErr *json.UnmarshalTypeError
	switch {
	case err == nil:
		return in, nil
	case errors.As(err, &typeErr):
		if typeErr.Field == "" {
			return in, fieldError{"", "the posting must be a JSON object"}
		}
		return in, fieldError{typeErr.Field, "must be text"}
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		name := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
		return in, fieldError{name, "is not a field of a posting"}
	}
	return in, fieldError{"", "the posting is not valid JSON"}
}

// addOne saves one posting. It returns the duplicate instead when the
// workspace already has the posting.
func (a *app) addOne(ws *workspace.Workspace, known *[]knownJob, entry json.RawMessage) (*addedJob, *duplicateJob, error) {
	in, err := decodePosting(entry)
	if err != nil {
		return nil, nil, err
	}
	link := strings.TrimSpace(in.URL)
	if err := checkLink(link); err != nil {
		return nil, nil, fieldError{"url", err.Error()}
	}
	status := job.Status(in.Status)
	if in.Status == "" {
		status = job.Suggested
	} else if !slices.Contains(addStatuses, status) {
		return nil, nil, fieldError{"status", fmt.Sprintf("%q is not one of SUGGESTED, NOT_APPLIED, DISCARDED", in.Status)}
	}
	note := strings.Join(strings.Fields(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && !unicode.IsSpace(r) {
			return -1
		}
		return r
	}, in.Note)), " ")
	if n := utf8.RuneCountInString(note); n > maxAddNote {
		return nil, nil, fieldError{"note", fmt.Sprintf("has %d characters, the limit is %d", n, maxAddNote)}
	}
	if note == "" {
		note = "added with clanker job add --from"
	}

	kind, org, ref := ats.Detect(link)
	fromATS := ats.Supported(kind) && org != "" && ref != ""
	norm := job.NormalizeURL(link)
	for _, k := range *known {
		if k.url == norm || fromATS && k.ats == kind && k.ref == ref {
			return nil, &duplicateJob{ID: k.id, Status: k.status}, nil
		}
	}

	var (
		j        job.Job
		body     string
		warnings []string
	)
	if fromATS {
		company := ""
		if strings.TrimSpace(in.Company) != "" {
			if company, err = checkLine("company", in.Company, true); err != nil {
				return nil, nil, err
			}
		}
		if j, body, warnings, err = a.jobFromATS(link, kind, org, ref, company, "search", status, note); err != nil {
			return nil, nil, fieldError{"url", err.Error()}
		}
	} else if j, body, warnings, err = a.jobFromPosting(in, link, status, note); err != nil {
		return nil, nil, err
	}

	var similar []string
	slug := job.ID(j.Company, j.Title)
	for _, k := range *known {
		if job.ID(k.company, k.title) == slug {
			similar = append(similar, k.id)
		}
	}
	if err := createJob(ws, &j, body); err != nil {
		return nil, nil, err
	}
	*known = append(*known, knownJob{j.ID, j.Company, j.Title, norm, j.ATS, j.ATSRef, j.Status})
	return &addedJob{
		ID:        j.ID,
		AgentTrap: append([]string{}, j.AgentTrap...),
		Warnings:  append([]string{}, warnings...),
		Similar:   append([]string{}, similar...),
	}, nil, nil
}

func checkLink(link string) error {
	if link == "" {
		return errors.New("is required")
	}
	u, err := url.Parse(link)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		strings.ContainsFunc(link, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return errors.New("must be an absolute http(s) link without spaces")
	}
	return nil
}

// checkLine trims s and checks that it is one line of at most 200 characters.
func checkLine(field, s string, required bool) (string, error) {
	s = strings.TrimSpace(s)
	switch {
	case s == "" && required:
		return "", fieldError{field, "is required"}
	case strings.ContainsFunc(s, unicode.IsControl):
		return "", fieldError{field, "must be one line without control characters"}
	case utf8.RuneCountInString(s) > maxAddLine:
		return "", fieldError{field, fmt.Sprintf("has %d characters, the limit is %d", utf8.RuneCountInString(s), maxAddLine)}
	}
	return s, nil
}

func (a *app) jobFromPosting(in postingInput, link string, status job.Status, note string) (job.Job, string, []string, error) {
	var j job.Job
	var err error
	if j.Company, err = checkLine("company", in.Company, true); err != nil {
		return j, "", nil, err
	}
	if j.Title, err = checkLine("title", in.Title, true); err != nil {
		return j, "", nil, err
	}
	text := posting.PlainText(in.Description)
	if n := utf8.RuneCountInString(text); n < minDescription {
		return j, "", nil, fieldError{"description", fmt.Sprintf("needs at least %d characters, has %d", minDescription, n)}
	}
	if j.LocationsRaw, err = checkLine("location", in.Location, true); err != nil {
		return j, "", nil, err
	}
	if !slices.Contains(job.RemoteValues, in.Remote) {
		return j, "", nil, fieldError{"remote", fmt.Sprintf("%q is not one of %s", in.Remote, strings.Join(job.RemoteValues, ", "))}
	}
	pay, err := checkLine("pay", in.Pay, false)
	if err != nil {
		return j, "", nil, err
	}
	period := in.PayPeriod
	if period == "" {
		period = "year"
	}
	if !slices.Contains(job.PeriodValues, period) {
		return j, "", nil, fieldError{"pay_period", fmt.Sprintf("%q is not one of %s", in.PayPeriod, strings.Join(job.PeriodValues, ", "))}
	}
	body, err := job.SetDescription(job.DescriptionBody, text)
	if err != nil {
		return j, "", nil, err
	}

	codes, unknown := place.Parse(j.LocationsRaw)
	var warnings []string
	for _, u := range unknown {
		warnings = append(warnings, fmt.Sprintf("unknown location %q", u))
	}
	today := a.today()
	j.URL, j.ATS, j.Source = link, "other", "search"
	j.Locations, j.Remote = codes, in.Remote
	j.Comp = job.ParseComp(pay)
	j.Comp.Period = period
	j.Status = status
	j.History = []job.HistoryEntry{{At: today, Status: status, Note: note}}
	j.FirstSeen, j.LastSeen = today, today
	j.AgentTrap = posting.Traps(in.Description)
	return j, body, warnings, nil
}

func writeAddSummary(w io.Writer, out addOutput) error {
	for _, j := range out.Added {
		line := "added " + j.ID
		if len(j.AgentTrap) > 0 {
			line += fmt.Sprintf(" [ai-trap: %s]", strings.Join(j.AgentTrap, " | "))
		}
		for _, warn := range j.Warnings {
			line += " [warning: " + warn + "]"
		}
		if len(j.Similar) > 0 {
			line += " [similar: " + strings.Join(j.Similar, ", ") + "]"
		}
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	for _, d := range out.Duplicates {
		if _, err := fmt.Fprintf(w, "posting %d is already in the workspace as %s (%s)\n", d.Index, d.ID, d.Status); err != nil {
			return err
		}
	}
	for _, f := range out.Failed {
		msg := f.Error
		if f.Field != "" {
			msg = f.Field + ": " + msg
		}
		if _, err := fmt.Fprintf(w, "posting %d failed: %s\n", f.Index, msg); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "%d added, %d duplicates, %d failed\n", len(out.Added), len(out.Duplicates), len(out.Failed))
	return err
}
