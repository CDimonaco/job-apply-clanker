package server

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/place"
	"github.com/cdimonaco/job-apply-clanker/internal/server/web"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

// rowView is what the row template needs for one job. The Sort fields are
// lowercased copies the page orders and filters on; Covers is every code the
// job's locations cover, for the country filter.
type rowView struct {
	ID            string
	Company       string
	Title         string
	URL           string
	Status        job.Status
	Statuses      []job.Status
	SortCompany   string
	SortTitle     string
	SortPay       string
	FirstLocation string
	LocationShort string
	LocationFull  string
	Covers        string
	Pay           string
	Updated       string
	Closed        bool
	Reason        string
	Search        string
	// ApplyState is the state of the application ("" when there is none), ApplyLabel its words
	// and ApplyReason the reason of a manual application.
	ApplyState  string
	ApplyLabel  string
	ApplyReason string
	// CannotApply is why Apply is disabled ("" when it is not).
	CannotApply string
}

func newRowView(j job.Job) rowView {
	v := rowView{
		ID:            j.ID,
		Company:       j.Company,
		Title:         j.Title,
		URL:           j.URL,
		Status:        j.Status,
		Statuses:      job.Statuses,
		SortCompany:   strings.ToLower(j.Company),
		SortTitle:     strings.ToLower(j.Title),
		SortPay:       strings.ToLower(j.Comp.Raw),
		LocationShort: locationShort(j.Locations),
		LocationFull:  strings.Join(j.Locations, ", "),
		Covers:        strings.Join(place.Expand(j.Locations), " "),
		Pay:           j.Comp.Raw,
		Closed:        j.Closed,
	}
	v.CannotApply = job.CanRequestApply(j)
	v.ApplyState = applyState(j)
	v.ApplyLabel = applyLabels[v.ApplyState]
	switch v.ApplyState {
	case "manual":
		v.ApplyReason = j.Apply.Feedback
	case "requested":
		v.ApplyReason = j.Apply.Note
	}
	if len(j.Locations) > 0 {
		v.FirstLocation = j.Locations[0]
	}
	if n := len(j.History); n > 0 {
		v.Updated = string(j.History[n-1].At)
	}
	parts := []string{j.Company, j.Title, strings.Join(j.Locations, " ")}
	for _, h := range j.History {
		if h.Note != "" {
			parts = append(parts, h.Note)
		}
	}
	v.Search = strings.Join(parts, "\n")
	if j.Status == job.Discarded {
		v.Reason = "no reason recorded"
		for _, h := range slices.Backward(j.History) {
			if h.Status == job.Discarded {
				if h.Note != "" {
					v.Reason = h.Note
				}
				break
			}
		}
	}
	return v
}

// locationShort is the first two locations, then "+N" for the rest.
func locationShort(locations []string) string {
	if len(locations) <= 2 {
		return strings.Join(locations, ", ")
	}
	return fmt.Sprintf("%s, %s +%d", locations[0], locations[1], len(locations)-2)
}

var filterStatuses = slices.DeleteFunc(slices.Clone(job.Statuses), func(s job.Status) bool { return s == job.Discarded })

type pageData struct {
	Rows      []rowView
	Skipped   int
	Countries []place.Country
	// FilterStatuses are the statuses of the filter row; DISCARDED has its own toggle.
	FilterStatuses []job.Status
	// Job is set on the page of one job; the layout shows it instead of the list.
	Job *jobView
	// Review is set on the review page of one job.
	Review *reviewView
	// CV is set on the base CV page.
	CV *cvView
	// Listener is the line about the waiting agent, on the list.
	Listener listenerView
}

func parseTemplates() (*template.Template, error) {
	return template.ParseFS(web.FS, "templates/*.html")
}

func render(t *template.Template, name string, data any) ([]byte, error) {
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, name, data); err != nil {
		return nil, fmt.Errorf("render %s: %w", name, err)
	}
	return buf.Bytes(), nil
}

// loadRows reads every job file. Files that cannot be read are counted and
// logged, not returned.
func loadRows(ws *workspace.Workspace, log *slog.Logger) (pageData, error) {
	ids, err := ws.JobIDs()
	if err != nil {
		return pageData{}, err
	}
	data := pageData{Rows: []rowView{}, Countries: place.Countries(), FilterStatuses: filterStatuses}
	for _, id := range ids {
		j, _, err := ws.ReadJob(id)
		if err != nil {
			log.Warn("job file skipped", "id", id, "error", err)
			data.Skipped++
			continue
		}
		data.Rows = append(data.Rows, newRowView(j))
	}
	sort.SliceStable(data.Rows, func(x, y int) bool {
		a, b := data.Rows[x], data.Rows[y]
		if a.SortCompany != b.SortCompany {
			return a.SortCompany < b.SortCompany
		}
		return a.SortTitle < b.SortTitle
	})
	return data, nil
}

type historyView struct {
	At     string
	Status job.Status
	Note   string
}

// Application folder states of a job page.
const (
	appFiles      = "files"
	appNone       = "none"
	appUnreadable = "unreadable"
)

// jobView is what the job page needs: the row fields plus everything the job
// file holds. Notice replaces the content when the job cannot be shown.
type jobView struct {
	ID        string
	Row       rowView
	Remote    string
	ATS       string
	Source    string
	FirstSeen string
	LastSeen  string
	AgentTrap []string
	History   []historyView
	Body      string
	Files     []string
	AppState  string
	Notice    string
	Listener  listenerView
}

func newJobView(j job.Job, body string, files []string, appState string) jobView {
	v := jobView{
		ID:        j.ID,
		Row:       newRowView(j),
		Remote:    j.Remote,
		ATS:       j.ATS,
		Source:    j.Source,
		FirstSeen: string(j.FirstSeen),
		LastSeen:  string(j.LastSeen),
		AgentTrap: j.AgentTrap,
		Body:      strings.TrimSpace(body),
		Files:     files,
		AppState:  appState,
	}
	for _, h := range j.History {
		v.History = append(v.History, historyView{At: string(h.At), Status: h.Status, Note: h.Note})
	}
	return v
}

// applicationFiles lists the names of the regular files directly inside
// applications/<id>/. The folder itself must be a real folder, not a link.
func applicationFiles(ws *workspace.Workspace, log *slog.Logger, id string) ([]string, string) {
	dir := filepath.Join(ws.ApplicationsPath(), id)
	info, err := os.Lstat(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, appNone
	}
	if err == nil && !info.IsDir() {
		log.Warn("application path is not a folder", "id", id)
		return nil, appUnreadable
	}
	var entries []os.DirEntry
	if err == nil {
		entries, err = os.ReadDir(dir)
	}
	if err != nil {
		log.Warn("application folder cannot be read", "id", id, "error", err)
		return nil, appUnreadable
	}
	var files []string
	for _, e := range entries {
		if e.Type().IsRegular() {
			files = append(files, e.Name())
		}
	}
	return files, appFiles
}
