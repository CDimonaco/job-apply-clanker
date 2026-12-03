package main

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/cdimonaco/job-apply-clanker/internal/ats"
	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/posting"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

func newJobAddCmd(a *app) *cobra.Command {
	var company string
	cmd := &cobra.Command{
		Use:   "add <url>",
		Short: "Add a job from its Ashby, Greenhouse or Lever link",
		Args:  args(1),
		RunE: func(_ *cobra.Command, argv []string) error {
			link := strings.TrimSpace(argv[0])
			kind, org, ref := ats.Detect(link)
			if !ats.Supported(kind) || org == "" || ref == "" {
				return usageError{fmt.Errorf("%q is not an Ashby, Greenhouse or Lever posting link (supported: jobs.ashbyhq.com, boards.greenhouse.io, job-boards.greenhouse.io, jobs.lever.co)", link)}
			}
			ws, err := a.workspace()
			if err != nil {
				return err
			}
			ids, err := ws.JobIDs()
			if err != nil {
				return err
			}
			for _, id := range ids {
				if j, _, err := ws.ReadJob(id); err == nil && j.ATS == kind && j.ATSRef == ref {
					return fmt.Errorf("the posting is already in the workspace as %s", id)
				}
			}

			p, err := a.ats.Fetch(a.ctx, kind, org, ref)
			if err != nil {
				return err
			}
			if p.Closed {
				return fmt.Errorf("the posting is closed: %s has no posting %s", kind, ref)
			}
			if strings.TrimSpace(p.Title) == "" {
				return fmt.Errorf("%s gave a posting without a title", kind)
			}
			name := company
			if name == "" {
				name = p.Company
			}
			if name == "" {
				name = capitalize(org)
			}

			md, _ := posting.Markdown(p.HTML)
			body, err := job.SetDescription(job.DescriptionBody, md)
			if err != nil {
				return err
			}
			today := a.today()
			j := job.Job{
				Company:      name,
				Title:        strings.TrimSpace(p.Title),
				URL:          link,
				ATS:          kind,
				ATSRef:       ref,
				Source:       "manual",
				Locations:    p.Locations,
				LocationsRaw: p.LocationsRaw,
				Remote:       "remote",
				Comp:         job.ParseComp(""),
				Status:       job.NotApplied,
				History:      []job.HistoryEntry{{At: today, Status: job.NotApplied, Note: "added with clanker job add"}},
				FirstSeen:    today,
				LastSeen:     today,
			}
			j.Italy = slices.Contains(j.Locations, "IT")
			if p.Remote != "" {
				j.Remote = p.Remote
			}
			if p.Comp != nil {
				j.Comp = *p.Comp
			}
			if traps := posting.Traps(strings.Join(append([]string{p.HTML}, p.Form...), "<hr>")); len(traps) > 0 {
				j.AgentTrap = traps
			}

			base := job.ID(j.Company, j.Title)
			if base == "" {
				return fmt.Errorf("company %q and title %q give an empty id", j.Company, j.Title)
			}
			for n := 1; ; n++ {
				j.ID = base
				if n > 1 {
					j.ID = fmt.Sprintf("%s-%d", base, n)
				}
				if ps := job.Validate(workspace.RelJobPath(j.ID), j.ID, j, body); len(ps) > 0 {
					return fmt.Errorf("the posting would not make a valid job: %s: %s", ps[0].Field, ps[0].Message)
				}
				err := ws.CreateJob(j, body)
				if err == nil {
					break
				}
				if !errors.Is(err, workspace.ErrJobExists) {
					return err
				}
			}
			return a.printJob(ws, j, body)
		},
	}
	cmd.Flags().StringVar(&company, "company", "", "company name, for postings that do not give it (default: the board name)")
	return cmd
}

func capitalize(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}
