package main

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/cdimonaco/job-apply-clanker/internal/ats"
	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/posting"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

type fetchedJob struct {
	ID        string   `json:"id"`
	Changed   []string `json:"changed"`
	AgentTrap []string `json:"agent_trap"`
	Warnings  []string `json:"warnings"`
}

type fetchFailure struct {
	ID    string `json:"id"`
	Error string `json:"error"`
}

type fetchOutput struct {
	Fetched     []fetchedJob   `json:"fetched"`
	Unsupported []string       `json:"unsupported"`
	Failed      []fetchFailure `json:"failed"`
}

func newJobFetchCmd(a *app) *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:   "fetch <id>... | --all",
		Short: "Refresh jobs from the posting on the ATS",
		Long: "Reads the postings from the public Ashby, Greenhouse and Lever APIs and updates the description, " +
			"locations, pay, closed flag and agent_trap of each job. Nothing else in the file changes.",
		Args: func(_ *cobra.Command, argv []string) error {
			if all == (len(argv) > 0) {
				return usageError{errors.New("give one or more job ids, or --all")}
			}
			return nil
		},
		RunE: func(_ *cobra.Command, argv []string) error {
			ws, err := a.workspace()
			if err != nil {
				return err
			}
			ids := argv
			if all {
				if ids, err = ws.JobIDs(); err != nil {
					return err
				}
			}
			out := fetchOutput{Fetched: []fetchedJob{}, Unsupported: []string{}, Failed: []fetchFailure{}}
			for _, id := range ids {
				if err := a.ctx.Err(); err != nil {
					return err
				}
				f, err := a.fetchJob(ws, id)
				switch {
				case errors.Is(err, ats.ErrUnsupported) && all:
					out.Unsupported = append(out.Unsupported, id)
				case err != nil:
					out.Failed = append(out.Failed, fetchFailure{id, err.Error()})
				default:
					out.Fetched = append(out.Fetched, f)
				}
			}
			if err := a.print(out, func(w io.Writer) error { return writeFetchSummary(w, out) }); err != nil {
				return err
			}
			if len(out.Failed) > 0 {
				return silentError{}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "fetch every job on a supported ATS, closed ones included")
	return cmd
}

func writeFetchSummary(w io.Writer, out fetchOutput) error {
	changed := 0
	for _, f := range out.Fetched {
		if len(f.Changed) > 0 {
			changed++
		}
		if len(f.Changed) == 0 && len(f.AgentTrap) == 0 && len(f.Warnings) == 0 {
			continue
		}
		line := f.ID + ":"
		if len(f.Changed) > 0 {
			line += " changed " + strings.Join(f.Changed, ", ")
		}
		if len(f.AgentTrap) > 0 {
			line += fmt.Sprintf(" [ai-trap: %s]", strings.Join(f.AgentTrap, " | "))
		}
		for _, warn := range f.Warnings {
			line += " [warning: " + warn + "]"
		}
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	for _, f := range out.Failed {
		if _, err := fmt.Fprintf(w, "%s: failed: %s\n", f.ID, f.Error); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintf(w, "%d fetched, %d changed, %d failed, %d unsupported\n", len(out.Fetched), changed, len(out.Failed), len(out.Unsupported))
	return err
}

// fetchJob reads the posting of one job and writes it into the job file. The
// request is made before the lock is taken, and a failed request writes nothing.
func (a *app) fetchJob(ws *workspace.Workspace, id string) (fetchedJob, error) {
	j, _, err := ws.ReadJob(id)
	if err != nil {
		return fetchedJob{}, err
	}
	if !ats.Supported(j.ATS) {
		return fetchedJob{}, fmt.Errorf("ats %s: %w", j.ATS, ats.ErrUnsupported)
	}
	kind, org, _ := ats.Detect(j.URL)
	if kind != j.ATS || org == "" {
		return fetchedJob{}, fmt.Errorf("the url %q is not a %s posting link, cannot tell the board", j.URL, j.ATS)
	}
	p, err := a.ats.Fetch(a.ctx, j.ATS, org, j.ATSRef)
	if err != nil {
		return fetchedJob{}, err
	}
	md, fallback := posting.Markdown(p.HTML)

	traps := posting.Traps(strings.Join(append([]string{p.HTML}, p.Form...), "<hr>"))
	f := fetchedJob{ID: id, AgentTrap: append([]string{}, traps...), Warnings: []string{}}
	if fallback {
		f.Warnings = append(f.Warnings, "the description could not be read as HTML, tags were removed")
	}
	if md == "" && !p.Closed {
		f.Warnings = append(f.Warnings, "the posting has no text, the description was kept")
	}
	for _, u := range p.Unknown {
		f.Warnings = append(f.Warnings, fmt.Sprintf("unknown location %q", u))
	}
	_, err = ws.UpdateJobBody(id, func(j *job.Job, body *string) error {
		f.Changed, err = applyPosting(j, body, p, md, traps, a.today())
		return err
	})
	if err != nil {
		return fetchedJob{}, err
	}
	return f, nil
}

// applyPosting writes what the ATS says into the job and its body, and
// returns the names of the fields that changed. last_seen is not one of them.
func applyPosting(j *job.Job, body *string, p ats.Posting, md string, traps []string, today job.Date) ([]string, error) {
	changed := []string{}
	set := func(name string, differs bool) {
		if differs {
			changed = append(changed, name)
		}
	}
	if p.Closed {
		set("closed", !j.Closed)
		if !j.Closed {
			j.Closed = true
			j.Append(today, j.Status, "posting closed")
		}
		return changed, validate(j, *body)
	}

	if md != "" {
		desc, err := job.SetDescription(*body, md)
		if err != nil {
			return nil, err
		}
		set("description", desc != *body)
		*body = desc
	}

	if len(p.Locations) > 0 {
		italy := slices.Contains(p.Locations, "IT")
		set("locations", !slices.Equal(j.Locations, p.Locations))
		set("locations_raw", j.LocationsRaw != p.LocationsRaw)
		set("italy", j.Italy != italy)
		j.Locations, j.LocationsRaw, j.Italy = p.Locations, p.LocationsRaw, italy
	}
	if p.Comp != nil {
		set("comp", !reflect.DeepEqual(j.Comp, *p.Comp))
		j.Comp = *p.Comp
	}
	if p.Remote != "" {
		set("remote", j.Remote != p.Remote)
		j.Remote = p.Remote
	}
	if j.Closed {
		set("closed", true)
		j.Closed = false
		j.Append(today, j.Status, "posting reopened")
	}
	set("agent_trap", !slices.Equal(j.AgentTrap, traps))
	j.AgentTrap = traps
	j.LastSeen = today
	return changed, validate(j, *body)
}

func validate(j *job.Job, body string) error {
	if ps := job.Validate(workspace.RelJobPath(j.ID), j.ID, *j, body); len(ps) > 0 {
		return fmt.Errorf("the result would not be a valid job: %s: %s", ps[0].Field, ps[0].Message)
	}
	return nil
}
