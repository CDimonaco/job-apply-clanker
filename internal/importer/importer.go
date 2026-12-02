package importer

import (
	"errors"
	"fmt"
	"os"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

type Warning struct {
	Line    int    `json:"line"`
	ID      string `json:"id"`
	Message string `json:"message"`
}

type Report struct {
	Created  []string  `json:"created"`
	Skipped  []string  `json:"skipped"`
	Warnings []Warning `json:"warnings"`
}

// Import reads the tracker at path and creates one job file per row. Rows
// whose job file already exists are skipped, never modified. Every row is
// parsed before the first write, so a bad table writes nothing.
func Import(ws *workspace.Workspace, path string, today job.Date) (Report, error) {
	rep := Report{Created: []string{}, Skipped: []string{}, Warnings: []Warning{}}
	data, err := os.ReadFile(path)
	if err != nil {
		return rep, err
	}
	rows, err := ParseTable(data)
	if err != nil {
		return rep, fmt.Errorf("%s: %w", path, err)
	}

	jobs := make([]job.Job, 0, len(rows))
	seen := map[string]int{}
	for _, r := range rows {
		j, warnings, err := mapRow(r, today)
		if err != nil {
			return rep, fmt.Errorf("%s: line %d: %w", path, r.Line, err)
		}
		base := job.ID(j.Company, j.Title)
		if base == "" {
			return rep, fmt.Errorf("%s: line %d: company and title give an empty id", path, r.Line)
		}
		seen[base]++
		j.ID = base
		if n := seen[base]; n > 1 {
			j.ID = fmt.Sprintf("%s-%d", base, n)
		}
		for _, w := range warnings {
			rep.Warnings = append(rep.Warnings, Warning{Line: r.Line, ID: j.ID, Message: w})
		}
		if ps := job.Validate(workspace.RelJobPath(j.ID), j.ID, j, job.DescriptionBody); len(ps) > 0 {
			return rep, fmt.Errorf("%s: line %d: %s: %s", path, r.Line, ps[0].Field, ps[0].Message)
		}
		jobs = append(jobs, j)
	}

	for _, j := range jobs {
		err := ws.CreateJob(j, job.DescriptionBody)
		switch {
		case errors.Is(err, workspace.ErrJobExists):
			rep.Skipped = append(rep.Skipped, j.ID)
		case err != nil:
			return rep, err
		default:
			rep.Created = append(rep.Created, j.ID)
		}
	}
	return rep, nil
}
