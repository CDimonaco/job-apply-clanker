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

	p := Posting{Title: j.Text, HTML: html.String(), Remote: leverRemote(j.WorkplaceType)}
	p.Locations, p.LocationsRaw, p.Unknown = locate(leverEntries(j.Categories.Location, j.Categories.AllLocations, j.Country))
	if s := j.SalaryRange; s != nil {
		period := map[string]string{"per-year-salary": "year", "per-month-salary": "month", "per-hour-wage": "hour"}[s.Interval]
		if period != "" {
			p.Comp = payRange(s.Currency, int64(math.Round(s.Min)), int64(math.Round(s.Max)), period)
		}
	}
	return p, nil
}
