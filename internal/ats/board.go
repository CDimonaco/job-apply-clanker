package ats

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// BoardPosting is one open posting on a board, as the board list gives it.
// The text is untrusted.
type BoardPosting struct {
	ID    string
	Title string
	URL   string
	// Locations are location codes, empty when no name could be mapped.
	Locations    []string
	LocationsRaw string
	// Remote is one of job.RemoteValues, or empty when the ATS does not say.
	Remote string
	// Published is a date, empty when the ATS does not say.
	Published string
}

// ListBoard reads every open posting of a board. A board that has no list of
// postings is an error, never an empty board.
func (c *Client) ListBoard(ctx context.Context, name, org string) ([]BoardPosting, error) {
	if !Supported(name) {
		return nil, fmt.Errorf("%s: %w", name, ErrUnsupported)
	}
	if !partRE.MatchString(org) || strings.Contains(org, "..") {
		return nil, fmt.Errorf("%s: %q cannot be part of a request", name, org)
	}
	switch name {
	case "ashby":
		return c.listAshby(ctx, org)
	case "greenhouse":
		return c.listGreenhouse(ctx, org)
	}
	return c.listLever(ctx, org)
}

func day(iso string) string {
	if len(iso) < 10 {
		return ""
	}
	if _, err := time.Parse(time.DateOnly, iso[:10]); err != nil {
		return ""
	}
	return iso[:10]
}

func (c *Client) listAshby(ctx context.Context, org string) ([]BoardPosting, error) {
	jobs, err := c.ashbyBoard(ctx, org)
	if err != nil {
		return nil, err
	}
	out := make([]BoardPosting, 0, len(jobs))
	for _, j := range jobs {
		p := BoardPosting{ID: j.ID, Title: j.Title, URL: j.JobURL, Remote: j.remote(), Published: day(j.PublishedAt)}
		p.Locations, p.LocationsRaw, _ = locate(j.entries())
		out = append(out, p)
	}
	return out, nil
}

func (c *Client) listGreenhouse(ctx context.Context, org string) ([]BoardPosting, error) {
	status, body, err := c.get(ctx, "greenhouse", c.hosts.Greenhouse, "/v1/boards/"+esc(org)+"/jobs")
	if err != nil {
		return nil, err
	}
	if status == 404 {
		return nil, fmt.Errorf("greenhouse has no board %q", org)
	}
	var board struct {
		Jobs []struct {
			ID       json.Number `json:"id"`
			Title    string      `json:"title"`
			URL      string      `json:"absolute_url"`
			Location struct {
				Name string `json:"name"`
			} `json:"location"`
			FirstPublished string `json:"first_published"`
		} `json:"jobs"`
	}
	if err := json.Unmarshal(body, &board); err != nil {
		return nil, fmt.Errorf("greenhouse answered something that is not a job board: %w", err)
	}
	if board.Jobs == nil {
		return nil, errors.New("greenhouse answered something that is not a job board: no jobs list")
	}
	out := make([]BoardPosting, 0, len(board.Jobs))
	for _, j := range board.Jobs {
		p := BoardPosting{ID: j.ID.String(), Title: j.Title, URL: j.URL, Published: day(j.FirstPublished)}
		p.Locations, p.LocationsRaw, _ = locate([]locEntry{{text: j.Location.Name}})
		out = append(out, p)
	}
	return out, nil
}

func (c *Client) listLever(ctx context.Context, org string) ([]BoardPosting, error) {
	status, body, err := c.get(ctx, "lever", c.hosts.Lever, "/v0/postings/"+esc(org)+"?mode=json")
	if err != nil {
		return nil, err
	}
	if status == 404 {
		return nil, fmt.Errorf("lever has no board %q", org)
	}
	var list []struct {
		ID         string `json:"id"`
		Text       string `json:"text"`
		HostedURL  string `json:"hostedUrl"`
		CreatedAt  int64  `json:"createdAt"`
		Country    string `json:"country"`
		Categories struct {
			Location     string   `json:"location"`
			AllLocations []string `json:"allLocations"`
		} `json:"categories"`
		WorkplaceType string `json:"workplaceType"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, fmt.Errorf("lever answered something that is not a job board: %w", err)
	}
	if list == nil {
		return nil, errors.New("lever answered something that is not a job board: no list of postings")
	}
	out := make([]BoardPosting, 0, len(list))
	for _, j := range list {
		p := BoardPosting{ID: j.ID, Title: j.Text, URL: j.HostedURL, Remote: leverRemote(j.WorkplaceType)}
		if j.CreatedAt > 0 {
			p.Published = time.UnixMilli(j.CreatedAt).UTC().Format(time.DateOnly)
		}
		p.Locations, p.LocationsRaw, _ = locate(leverEntries(j.Categories.Location, j.Categories.AllLocations, j.Country))
		out = append(out, p)
	}
	return out, nil
}

func leverEntries(location string, all []string, country string) []locEntry {
	if len(all) == 0 && location != "" {
		all = []string{location}
	}
	var entries []locEntry
	for _, n := range all {
		entries = append(entries, locEntry{text: n})
	}
	if country != "" {
		entries = append(entries, locEntry{country: country})
	}
	return entries
}

func leverRemote(workplaceType string) string {
	switch strings.ToLower(workplaceType) {
	case "remote":
		return "remote"
	case "hybrid":
		return "hybrid"
	case "on-site", "onsite":
		return "onsite"
	}
	return ""
}
