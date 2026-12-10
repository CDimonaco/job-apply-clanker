package main

import (
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/cdimonaco/job-apply-clanker/internal/ats"
	"github.com/cdimonaco/job-apply-clanker/internal/posting"
)

type formOutput struct {
	ID        string         `json:"id"`
	ATS       string         `json:"ats"`
	Status    string         `json:"status"`
	Reason    string         `json:"reason"`
	Questions []ats.Question `json:"questions"`
	AgentTrap []string       `json:"agent_trap"`
	Warnings  []string       `json:"warnings"`
}

func newJobFormCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "form <id>",
		Short: "Read the application form of a job from the ATS",
		Long: "Reads the questions of the application form of a job on Ashby or Greenhouse and prints them in the order of the form. " +
			"Writes nothing. Exits 1 when the posting is closed, the ATS is not supported or the form cannot be read.",
		Args: args(1),
		RunE: func(_ *cobra.Command, argv []string) error {
			ws, err := a.workspace()
			if err != nil {
				return err
			}
			j, _, err := ws.ReadJob(argv[0])
			if err != nil {
				return err
			}
			out := formOutput{ID: j.ID, ATS: j.ATS, Questions: []ats.Question{}, AgentTrap: []string{}, Warnings: []string{}}
			form, status, reason := a.readForm(j.ATS, j.URL, j.ATSRef)
			out.Status, out.Reason = status, reason
			if status == "ok" {
				out.Questions = append(out.Questions, form.Questions...)
				out.Warnings = append(out.Warnings, form.Warnings...)
				out.AgentTrap = append(out.AgentTrap, posting.Traps(strings.Join(form.Texts, "<hr>"))...)
			}
			if err := a.print(out, func(w io.Writer) error { return writeForm(w, out) }); err != nil {
				return err
			}
			if status != "ok" {
				return silentError{}
			}
			return nil
		},
	}
}

// readForm reads the posting first, so a closed posting is told from a form
// that cannot be read, then the form.
func (a *app) readForm(atsName, url, ref string) (form ats.Form, status, reason string) {
	if atsName != "ashby" && atsName != "greenhouse" {
		return form, "unsupported", fmt.Sprintf("the form of a job on %s cannot be read, open the application page", orOther(atsName))
	}
	kind, org, _ := ats.Detect(url)
	if kind != atsName || org == "" {
		return form, "failed", fmt.Sprintf("the url %q is not a %s posting link, cannot tell the board", url, atsName)
	}
	p, err := a.ats.Fetch(a.ctx, atsName, org, ref)
	if err != nil {
		return form, "failed", err.Error()
	}
	if p.Closed {
		return form, "closed", "the posting is closed"
	}
	form, err = a.ats.Form(a.ctx, atsName, org, ref)
	switch {
	case errors.Is(err, ats.ErrUnsupported):
		return ats.Form{}, "unsupported", err.Error()
	case err != nil:
		return ats.Form{}, "failed", err.Error()
	}
	return form, "ok", ""
}

func orOther(name string) string {
	if name == "" {
		return "no known ATS"
	}
	return name
}

func writeForm(w io.Writer, out formOutput) error {
	if out.Status != "ok" {
		_, err := fmt.Fprintf(w, "%s: %s: %s\n", out.ID, out.Status, out.Reason)
		return err
	}
	for i, q := range out.Questions {
		line := fmt.Sprintf("%d. ", i+1)
		if q.Required {
			line += "[required] "
		}
		line += fmt.Sprintf("(%s) %s", q.Kind, q.Text)
		if len(q.Options) > 0 {
			line += "  options: " + strings.Join(q.Options, " | ")
		}
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	for _, t := range out.AgentTrap {
		if _, err := fmt.Fprintf(w, "ai-trap: %s\n", t); err != nil {
			return err
		}
	}
	for _, warn := range out.Warnings {
		if _, err := fmt.Fprintf(w, "warning: %s\n", warn); err != nil {
			return err
		}
	}
	return nil
}
