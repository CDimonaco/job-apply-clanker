package server

import (
	"bytes"
	"fmt"
	"html/template"
	"log/slog"
	"sort"
	"strings"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/server/web"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

// rowView is what the row template needs for one job. The sort fields are
// lowercased company and title; the page orders rows by them, then by id.
type rowView struct {
	ID          string
	Company     string
	Title       string
	Status      job.Status
	Statuses    []job.Status
	SortCompany string
	SortTitle   string
}

func newRowView(j job.Job) rowView {
	return rowView{
		ID:          j.ID,
		Company:     j.Company,
		Title:       j.Title,
		Status:      j.Status,
		Statuses:    job.Statuses,
		SortCompany: strings.ToLower(j.Company),
		SortTitle:   strings.ToLower(j.Title),
	}
}

type pageData struct {
	Rows    []rowView
	Skipped int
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
	data := pageData{Rows: []rowView{}}
	for _, id := range ids {
		j, _, err := ws.ReadJob(id)
		if err != nil {
			log.Warn("job file skipped", "id", id, "error", err)
			data.Skipped++
			continue
		}
		if j.Status == job.Discarded {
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
