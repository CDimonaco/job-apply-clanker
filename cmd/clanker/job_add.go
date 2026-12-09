package main

import (
	"errors"
	"fmt"
	"strings"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/cdimonaco/job-apply-clanker/internal/ats"
	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/posting"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

func newJobAddCmd(a *app) *cobra.Command {
	var (
		company string
		from    string
	)
	cmd := &cobra.Command{
		Use:   "add <url> | --from <file|->",
		Short: "Add a job from its Ashby, Greenhouse or Lever link, or postings read from any site",
		Long: "With a link, reads the posting from the public Ashby, Greenhouse or Lever API. " +
			"With --from, reads one JSON object or an array of at most 100 from a file or from stdin (-), " +
			"for postings found on any site: the details and the text are the ones the agent read.",
		Args: func(cmd *cobra.Command, argv []string) error {
			if from != "" && len(argv) > 0 {
				return usageError{errors.New("give a link or --from, not both")}
			}
			if from == "" {
				return args(1)(cmd, argv)
			}
			return nil
		},
		RunE: func(_ *cobra.Command, argv []string) error {
			if from != "" {
				return a.addFrom(from)
			}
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
			j, body, _, err := a.jobFromATS(link, kind, org, ref, company, "manual", job.NotApplied, "added with clanker job add")
			if err != nil {
				return err
			}
			if err := createJob(ws, &j, body); err != nil {
				return err
			}
			return a.printJob(ws, j, body)
		},
	}
	cmd.Flags().StringVar(&company, "company", "", "company name, for postings that do not give it (default: the board name)")
	cmd.Flags().StringVar(&from, "from", "", "read the postings from this JSON file, or - for stdin")
	return cmd
}

// jobFromATS reads a posting from its ATS and builds the job, not yet saved.
// warnings lists the location names that could not be mapped.
func (a *app) jobFromATS(link, kind, org, ref, company, source string, status job.Status, note string) (j job.Job, body string, warnings []string, err error) {
	p, err := a.ats.Fetch(a.ctx, kind, org, ref)
	if err != nil {
		return j, "", nil, err
	}
	if p.Closed {
		return j, "", nil, fmt.Errorf("the posting is closed: %s has no posting %s", kind, ref)
	}
	if strings.TrimSpace(p.Title) == "" {
		return j, "", nil, fmt.Errorf("%s gave a posting without a title", kind)
	}
	name := company
	if name == "" {
		name = p.Company
	}
	if name == "" {
		name = a.companyOnBoard(kind, org)
	}
	if name == "" {
		name = capitalize(org)
	}

	md, _ := posting.Markdown(p.HTML)
	body, err = job.SetDescription(job.DescriptionBody, md)
	if err != nil {
		return j, "", nil, err
	}
	today := a.today()
	j = job.Job{
		Company:      name,
		Title:        strings.TrimSpace(p.Title),
		URL:          link,
		ATS:          kind,
		ATSRef:       ref,
		Source:       source,
		Locations:    p.Locations,
		LocationsRaw: p.LocationsRaw,
		Remote:       "remote",
		Comp:         job.ParseComp(""),
		Status:       status,
		History:      []job.HistoryEntry{{At: today, Status: status, Note: note}},
		FirstSeen:    today,
		LastSeen:     today,
	}
	if p.Remote != "" {
		j.Remote = p.Remote
	}
	if p.Comp != nil {
		j.Comp = *p.Comp
	}
	if traps := posting.Traps(strings.Join(append([]string{p.HTML}, p.Form...), "<hr>")); len(traps) > 0 {
		j.AgentTrap = traps
	}
	for _, u := range p.Unknown {
		warnings = append(warnings, fmt.Sprintf("unknown location %q", u))
	}
	return j, body, warnings, nil
}

// createJob validates j and writes it under the first free id for its
// company and title, which it sets.
func createJob(ws *workspace.Workspace, j *job.Job, body string) error {
	base := job.ID(j.Company, j.Title)
	if base == "" {
		return fmt.Errorf("company %q and title %q give an empty id", j.Company, j.Title)
	}
	for n := 1; ; n++ {
		j.ID = base
		if n > 1 {
			j.ID = fmt.Sprintf("%s-%d", base, n)
		}
		if ps := job.Validate(workspace.RelJobPath(j.ID), j.ID, *j, body); len(ps) > 0 {
			return fmt.Errorf("the posting would not make a valid job: %s: %s", ps[0].Field, ps[0].Message)
		}
		err := ws.CreateJob(*j, body)
		if err == nil {
			return nil
		}
		if !errors.Is(err, workspace.ErrJobExists) {
			return err
		}
	}
}

// companyOnBoard returns the company of a job already saved from the same
// board, so a new posting gets the name the person already sees, not the
// board's slug.
func (a *app) companyOnBoard(kind, org string) string {
	ws, err := a.workspace()
	if err != nil {
		return ""
	}
	ids, err := ws.JobIDs()
	if err != nil {
		return ""
	}
	for _, id := range ids {
		j, _, err := ws.ReadJob(id)
		if err != nil || j.ATS != kind {
			continue
		}
		if _, o, _ := ats.Detect(j.URL); strings.EqualFold(o, org) {
			return j.Company
		}
	}
	return ""
}

func capitalize(s string) string {
	r := []rune(s)
	if len(r) == 0 {
		return s
	}
	r[0] = unicode.ToUpper(r[0])
	return string(r)
}
