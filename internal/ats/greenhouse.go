package ats

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
)

func (c *Client) fetchGreenhouse(ctx context.Context, org, ref string) (Posting, error) {
	status, body, err := c.get(ctx, "greenhouse", c.hosts.Greenhouse, "/v1/boards/"+esc(org)+"/jobs/"+esc(ref)+"?pay_transparency=true&questions=true")
	if err != nil {
		return Posting{}, err
	}
	if status == 404 {
		return c.closedOrMissing(ctx, "greenhouse", c.hosts.Greenhouse, "/v1/boards/"+esc(org), org)
	}
	var j struct {
		Title       string `json:"title"`
		CompanyName string `json:"company_name"`
		Content     string `json:"content"`
		Location    struct {
			Name string `json:"name"`
		} `json:"location"`
		Questions []struct {
			Label       string `json:"label"`
			Description string `json:"description"`
		} `json:"questions"`
		PayInputRanges []struct {
			MinCents     int64  `json:"min_cents"`
			MaxCents     int64  `json:"max_cents"`
			CurrencyType string `json:"currency_type"`
		} `json:"pay_input_ranges"`
	}
	if err := json.Unmarshal(body, &j); err != nil {
		return Posting{}, fmt.Errorf("greenhouse answered something that is not a posting: %w", err)
	}
	p := Posting{Title: j.Title, Company: j.CompanyName, HTML: html.UnescapeString(j.Content)}
	for _, q := range j.Questions {
		p.Form = append(p.Form, html.UnescapeString(q.Label), html.UnescapeString(q.Description))
	}
	p.Locations, p.LocationsRaw, p.Unknown = locate([]locEntry{{text: j.Location.Name}})
	if len(j.PayInputRanges) > 0 {
		r := j.PayInputRanges[0]
		p.Comp = payRange(r.CurrencyType, r.MinCents/100, r.MaxCents/100, "year")
	}
	return p, nil
}

// closedOrMissing tells a closed posting from a board that is gone: the
// posting was not found, so the board must answer for it to count as closed.
func (c *Client) closedOrMissing(ctx context.Context, name, base, boardPath, org string) (Posting, error) {
	status, _, err := c.get(ctx, name, base, boardPath)
	if err != nil {
		return Posting{}, err
	}
	if status == 404 {
		return Posting{}, fmt.Errorf("%s has no board %q", name, org)
	}
	return Posting{Closed: true}, nil
}
