package ats

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
)

type ashbyAddress struct {
	PostalAddress struct {
		AddressCountry string `json:"addressCountry"`
	} `json:"postalAddress"`
	AddressCountry string `json:"addressCountry"`
}

func (a ashbyAddress) country() string {
	if a.PostalAddress.AddressCountry != "" {
		return a.PostalAddress.AddressCountry
	}
	return a.AddressCountry
}

type ashbyJob struct {
	ID                 string       `json:"id"`
	Title              string       `json:"title"`
	DescriptionHTML    string       `json:"descriptionHtml"`
	Location           string       `json:"location"`
	Address            ashbyAddress `json:"address"`
	SecondaryLocations []struct {
		Location string       `json:"location"`
		Address  ashbyAddress `json:"address"`
	} `json:"secondaryLocations"`
	WorkplaceType string `json:"workplaceType"`
	IsRemote      bool   `json:"isRemote"`
	PublishedAt   string `json:"publishedAt"`
	JobURL        string `json:"jobUrl"`
	Compensation  struct {
		Summary string `json:"scrapeableCompensationSalarySummary"`
	} `json:"compensation"`
}

// boardAnswer is the answer of a board, kept for the run. A failure is kept
// too, so a board that is down is not asked again for each of its jobs.
type boardAnswer struct {
	jobs []ashbyJob
	err  error
}

func (c *Client) readAshbyBoard(ctx context.Context, org string) ([]ashbyJob, error) {
	status, body, err := c.get(ctx, "ashby", c.hosts.Ashby, "/posting-api/job-board/"+esc(org)+"?includeCompensation=true")
	if err != nil {
		return nil, err
	}
	if status == 404 {
		return nil, fmt.Errorf("ashby has no board %q", org)
	}
	var board struct {
		Jobs []ashbyJob `json:"jobs"`
	}
	if err := json.Unmarshal(body, &board); err != nil {
		return nil, fmt.Errorf("ashby answered something that is not a job board: %w", err)
	}
	// Without this check an answer of another shape would close every job.
	if board.Jobs == nil {
		return nil, errors.New("ashby answered something that is not a job board: no jobs list")
	}
	return board.Jobs, nil
}

func (j ashbyJob) entries() []locEntry {
	entries := []locEntry{{j.Location, j.Address.country()}}
	for _, s := range j.SecondaryLocations {
		entries = append(entries, locEntry{s.Location, s.Address.country()})
	}
	return entries
}

func (j ashbyJob) remote() string {
	switch strings.ToLower(j.WorkplaceType) {
	case "remote":
		return "remote"
	case "hybrid":
		return "hybrid"
	case "onsite", "on-site":
		return "onsite"
	}
	if j.IsRemote {
		return "remote"
	}
	return ""
}

// ashbyBoard reads a board once per run. Names are compared without case,
// since Ashby accepts any.
func (c *Client) ashbyBoard(ctx context.Context, org string) ([]ashbyJob, error) {
	key := strings.ToLower(org)
	board, ok := c.ashby[key]
	if !ok {
		board.jobs, board.err = c.readAshbyBoard(ctx, org)
		c.ashby[key] = board
	}
	return board.jobs, board.err
}

func (c *Client) fetchAshby(ctx context.Context, org, ref string) (Posting, error) {
	jobs, err := c.ashbyBoard(ctx, org)
	if err != nil {
		return Posting{}, err
	}
	for _, j := range jobs {
		if j.ID != ref {
			continue
		}
		p := Posting{Title: j.Title, HTML: j.DescriptionHTML, Remote: j.remote()}
		p.Locations, p.LocationsRaw, p.Unknown = locate(j.entries())
		if s := strings.TrimSpace(j.Compensation.Summary); s != "" {
			if c := job.ParseComp(s); c.Min != nil {
				p.Comp = &c
			}
		}
		return p, nil
	}
	return Posting{Closed: true}, nil
}
