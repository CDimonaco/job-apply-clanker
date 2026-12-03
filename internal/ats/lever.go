package ats

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

func (c *Client) fetchLever(ctx context.Context, org, ref string) (Posting, error) {
	status, body, err := c.get(ctx, "lever", c.hosts.Lever, "/v0/postings/"+esc(org)+"/"+esc(ref))
	if err != nil {
		return Posting{}, err
	}
	if status == 404 {
		return c.closedOrMissing(ctx, "lever", c.hosts.Lever, "/v0/postings/"+esc(org)+"?limit=1", org)
	}
	var j struct {
		Text        string `json:"text"`
		Description string `json:"description"`
		Lists       []struct {
			Text    string `json:"text"`
			Content string `json:"content"`
		} `json:"lists"`
		Additional string `json:"additional"`
		Country    string `json:"country"`
		Categories struct {
			Location     string   `json:"location"`
			AllLocations []string `json:"allLocations"`
		} `json:"categories"`
		WorkplaceType string `json:"workplaceType"`
		SalaryRange   *struct {
			Min      float64 `json:"min"`
			Max      float64 `json:"max"`
			Currency string  `json:"currency"`
			Interval string  `json:"interval"`
		} `json:"salaryRange"`
	}
	if err := json.Unmarshal(body, &j); err != nil {
		return Posting{}, fmt.Errorf("lever answered something that is not a posting: %w", err)
	}

	var html strings.Builder
	html.WriteString(j.Description)
	for _, l := range j.Lists {
		html.WriteString("<h3>" + l.Text + "</h3><ul>" + l.Content + "</ul>")
	}
	html.WriteString(j.Additional)

	names := j.Categories.AllLocations
	if len(names) == 0 && j.Categories.Location != "" {
		names = []string{j.Categories.Location}
	}
	var entries []locEntry
	for _, n := range names {
		entries = append(entries, locEntry{text: n})
	}
	if j.Country != "" {
		entries = append(entries, locEntry{country: j.Country})
	}
	p := Posting{Title: j.Text, HTML: html.String()}
	p.Locations, p.LocationsRaw, p.Unknown = locate(entries)
	switch strings.ToLower(j.WorkplaceType) {
	case "remote":
		p.Remote = "remote"
	case "hybrid":
		p.Remote = "hybrid"
	case "on-site", "onsite":
		p.Remote = "onsite"
	}
	if s := j.SalaryRange; s != nil {
		period := map[string]string{"per-year-salary": "year", "per-month-salary": "month", "per-hour-wage": "hour"}[s.Interval]
		if period != "" {
			p.Comp = payRange(s.Currency, int64(math.Round(s.Min)), int64(math.Round(s.Max)), period)
		}
	}
	return p, nil
}
