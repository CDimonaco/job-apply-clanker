package ats

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
)

const ashbyFormQuery = `query ApiJobPosting($organizationHostedJobsPageName: String!, $jobPostingId: String!) {
  jobPosting(organizationHostedJobsPageName: $organizationHostedJobsPageName, jobPostingId: $jobPostingId) {
    id
    applicationForm { sections { title descriptionHtml fieldEntries { ... on FormFieldEntry {
      id descriptionHtml isRequired field } } } }
  }
}`

func (c *Client) formAshby(ctx context.Context, org, ref string) (Form, error) {
	payload, err := json.Marshal(map[string]any{
		"operationName": "ApiJobPosting",
		"variables":     map[string]string{"organizationHostedJobsPageName": org, "jobPostingId": ref},
		"query":         ashbyFormQuery,
	})
	if err != nil {
		return Form{}, err
	}
	status, body, err := c.post(ctx, "ashby", c.hosts.AshbyJobs, "/api/non-user-graphql?op=ApiJobPosting", payload)
	if err != nil {
		return Form{}, err
	}
	if status != 200 {
		return Form{}, fmt.Errorf("ashby answered %d", status)
	}
	var r struct {
		Errors []json.RawMessage `json:"errors"`
		Data   *struct {
			JobPosting *struct {
				ApplicationForm *struct {
					Sections []struct {
						Title           string `json:"title"`
						DescriptionHTML string `json:"descriptionHtml"`
						FieldEntries    []struct {
							DescriptionHTML string `json:"descriptionHtml"`
							IsRequired      bool   `json:"isRequired"`
							Field           *struct {
								Path             string `json:"path"`
								Title            string `json:"title"`
								Type             string `json:"type"`
								IsDeactivated    bool   `json:"isDeactivated"`
								SelectableValues []struct {
									Label string `json:"label"`
								} `json:"selectableValues"`
							} `json:"field"`
						} `json:"fieldEntries"`
					} `json:"sections"`
				} `json:"applicationForm"`
			} `json:"jobPosting"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return Form{}, fmt.Errorf("ashby answered something that is not a form: %w", err)
	}
	if len(r.Errors) > 0 {
		return Form{}, errors.New("ashby answered with errors")
	}
	if r.Data == nil {
		return Form{}, errors.New("ashby answered something that is not a form: no data")
	}
	var f Form
	if p := r.Data.JobPosting; p != nil && p.ApplicationForm != nil {
		for _, sec := range p.ApplicationForm.Sections {
			title := plain(sec.Title)
			f.Texts = append(f.Texts, title, html.UnescapeString(sec.DescriptionHTML))
			for _, e := range sec.FieldEntries {
				if e.Field == nil || e.Field.IsDeactivated {
					continue
				}
				var options []string
				for _, v := range e.Field.SelectableValues {
					options = append(options, plain(v.Label))
				}
				text := plain(e.Field.Title)
				f.add(Question{
					ID: e.Field.Path, Section: title, Text: text, Help: helpText(e.DescriptionHTML),
					Kind: f.kindOf("ashby", e.Field.Type, text), ATSKind: e.Field.Type,
					Fields: []string{}, Options: orEmpty(options), Required: e.IsRequired,
				}, e.DescriptionHTML)
			}
		}
	}
	if len(f.Questions) == 0 {
		f.Warnings = append(f.Warnings, "ashby lists no questions for this posting")
	}
	return f, nil
}
