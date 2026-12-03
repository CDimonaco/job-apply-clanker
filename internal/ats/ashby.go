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

func (c *Client) fetchAshby(ctx context.Context, org, ref string) (Posting, error) {
	board, ok := c.ashby[org]
	if !ok {
		board.jobs, board.err = c.readAshbyBoard(ctx, org)
		c.ashby[org] = board
	}
	if board.err != nil {
		return Posting{}, board.err
	}
	for _, j := range board.jobs {
		if j.ID != ref {
			continue
		}
		entries := []locEntry{{j.Location, j.Address.country()}}
		for _, s := range j.SecondaryLocations {
			entries = append(entries, locEntry{s.Location, s.Address.country()})
		}
		p := Posting{Title: j.Title, HTML: j.DescriptionHTML}
		p.Locations, p.LocationsRaw, p.Unknown = locate(entries)
		switch strings.ToLower(j.WorkplaceType) {
		case "remote":
			p.Remote = "remote"
		case "hybrid":
			p.Remote = "hybrid"
		case "onsite", "on-site":
			p.Remote = "onsite"
		default:
			if j.IsRemote {
				p.Remote = "remote"
			}
		}
		if s := strings.TrimSpace(j.Compensation.Summary); s != "" {
			if c := job.ParseComp(s); c.Min != nil {
				p.Comp = &c
			}
		}
		return p, nil
	}
	return Posting{Closed: true}, nil
}
