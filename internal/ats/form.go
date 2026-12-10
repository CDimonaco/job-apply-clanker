package ats

import (
	"context"
	"fmt"
	"html"
	"strings"

	"github.com/cdimonaco/job-apply-clanker/internal/posting"
)

// Question is one question of an application form. The form is read from the
// ATS and never stored.
type Question struct {
	ID       string   `json:"id"`
	Section  string   `json:"section"`
	Text     string   `json:"text"`
	Help     string   `json:"help"`
	Kind     string   `json:"kind"`
	ATSKind  string   `json:"ats_kind"`
	Fields   []string `json:"fields"`
	Options  []string `json:"options"`
	Required bool     `json:"required"`
}

// Form is the application form of a posting. Texts holds every question,
// help text and option label, for the search for instructions to AI.
type Form struct {
	Questions []Question
	Texts     []string
	Warnings  []string
}

var formKinds = map[string]map[string]string{
	"ashby": {
		"String": "text", "Email": "text", "Phone": "text", "Number": "text", "Date": "text", "Location": "text", "Url": "text",
		"LongText": "textarea", "ValueSelect": "choice", "MultiValueSelect": "multichoice", "Boolean": "boolean", "File": "file",
	},
	"greenhouse": {
		"input_text": "text", "textarea": "textarea", "multi_value_single_select": "choice",
		"multi_value_multi_select": "multichoice", "input_file": "file",
	},
}

// kindOf maps the type of the ATS to a kind. An unknown type is a text and a
// warning.
func (f *Form) kindOf(ats, atsKind, text string) string {
	if k, ok := formKinds[ats][atsKind]; ok {
		return k
	}
	f.Warnings = append(f.Warnings, fmt.Sprintf("unknown %s question type %q for %q, read as text", ats, atsKind, text))
	return "text"
}

// add keeps a question and its texts. An empty text becomes the id. The help
// text is searched as the ATS serves it, because markup can hide instructions.
func (f *Form) add(q Question, rawHelp string) {
	if q.Text == "" {
		q.Text = q.ID
	}
	f.Texts = append(f.Texts, q.Text, html.UnescapeString(rawHelp))
	f.Texts = append(f.Texts, q.Options...)
	f.Questions = append(f.Questions, q)
}

func plain(s string) string { return strings.Join(strings.Fields(html.UnescapeString(s)), " ") }

func helpText(s string) string {
	if strings.TrimSpace(s) == "" {
		return ""
	}
	md, _ := posting.Markdown(html.UnescapeString(s))
	return strings.Join(strings.Fields(md), " ")
}

// Form reads the application form of a posting. It does not tell a closed
// posting from a missing one: run Fetch first.
func (c *Client) Form(ctx context.Context, name, org, ref string) (Form, error) {
	if name != "ashby" && name != "greenhouse" {
		return Form{}, fmt.Errorf("%s: %w", name, ErrUnsupported)
	}
	if err := checkParts(name, org, ref); err != nil {
		return Form{}, err
	}
	if name == "ashby" {
		return c.formAshby(ctx, org, ref)
	}
	return c.formGreenhouse(ctx, org, ref)
}
