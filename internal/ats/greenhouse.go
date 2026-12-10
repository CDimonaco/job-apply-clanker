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

type ghQuestion struct {
	Label       string `json:"label"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
	Fields      []struct {
		Name   string `json:"name"`
		Type   string `json:"type"`
		Values []struct {
			Label string `json:"label"`
		} `json:"values"`
	} `json:"fields"`
}

func (c *Client) formGreenhouse(ctx context.Context, org, ref string) (Form, error) {
	status, body, err := c.get(ctx, "greenhouse", c.hosts.Greenhouse, "/v1/boards/"+esc(org)+"/jobs/"+esc(ref)+"?pay_transparency=true&questions=true")
	if err != nil {
		return Form{}, err
	}
	if status == 404 {
		return Form{}, fmt.Errorf("greenhouse has no posting %q", ref)
	}
	var j struct {
		Questions  []ghQuestion `json:"questions"`
		Compliance []struct {
			Description string       `json:"description"`
			Questions   []ghQuestion `json:"questions"`
		} `json:"compliance"`
		Demographic *struct {
			Header      string `json:"header"`
			Description string `json:"description"`
			Questions   []struct {
				ID            json.Number `json:"id"`
				Label         string      `json:"label"`
				Required      bool        `json:"required"`
				Type          string      `json:"type"`
				AnswerOptions []struct {
					Label string `json:"label"`
				} `json:"answer_options"`
			} `json:"questions"`
		} `json:"demographic_questions"`
	}
	if err := json.Unmarshal(body, &j); err != nil {
		return Form{}, fmt.Errorf("greenhouse answered something that is not a posting: %w", err)
	}
	var f Form
	addAll := func(section string, qs []ghQuestion) {
		for _, q := range qs {
			var fields []string
			first := -1
			var options []string
			for i, fl := range q.Fields {
				if fl.Type == "input_hidden" {
					continue
				}
				if first < 0 {
					first = i
					for _, v := range fl.Values {
						options = append(options, plain(v.Label))
					}
				}
				fields = append(fields, fl.Name)
			}
			if first < 0 {
				continue
			}
			fl := q.Fields[first]
			text := plain(q.Label)
			f.add(Question{
				ID: fl.Name, Section: section, Text: text, Help: helpText(q.Description),
				Kind: f.kindOf("greenhouse", fl.Type, text), ATSKind: fl.Type,
				Fields: fields, Options: orEmpty(options), Required: q.Required,
			}, q.Description)
		}
	}
	addAll("", j.Questions)
	for _, comp := range j.Compliance {
		f.Texts = append(f.Texts, html.UnescapeString(comp.Description))
		addAll("compliance", comp.Questions)
	}
	if d := j.Demographic; d != nil {
		f.Texts = append(f.Texts, plain(d.Header), html.UnescapeString(d.Description))
		for _, q := range d.Questions {
			id := "demographic_" + q.ID.String()
			var options []string
			for _, o := range q.AnswerOptions {
				options = append(options, plain(o.Label))
			}
			text := plain(q.Label)
			f.add(Question{
				ID: id, Section: "demographic", Text: text,
				Kind: f.kindOf("greenhouse", q.Type, text), ATSKind: q.Type,
				Fields: []string{id}, Options: orEmpty(options), Required: q.Required,
			}, "")
		}
	}
	if len(f.Questions) == 0 {
		f.Warnings = append(f.Warnings, "greenhouse lists no questions for this posting")
	}
	return f, nil
}

func orEmpty(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
