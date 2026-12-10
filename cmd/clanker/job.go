package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/place"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

func newJobCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "job",
		Short: "List, show and update jobs",
		RunE: func(cmd *cobra.Command, argv []string) error {
			if len(argv) > 0 {
				return usageError{fmt.Errorf("unknown command %q for \"clanker job\"", argv[0])}
			}
			return cmd.Help()
		},
	}
	cmd.AddCommand(newJobListCmd(a), newJobShowCmd(a), newJobStatusCmd(a), newJobNoteCmd(a), newJobCompanyCmd(a), newJobFetchCmd(a), newJobFormCmd(a), newJobAddCmd(a))
	return cmd
}

// truncate cuts s to at most n runes, ending in an ellipsis when it cuts.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

type listItem struct {
	ID        string     `json:"id"`
	Company   string     `json:"company"`
	Title     string     `json:"title"`
	URL       string     `json:"url"`
	Locations []string   `json:"locations"`
	Comp      job.Comp   `json:"comp"`
	Status    job.Status `json:"status"`
	Closed    bool       `json:"closed"`
	AgentTrap []string   `json:"agent_trap"`
}

func (it listItem) flags() string {
	var f []string
	if it.Closed {
		f = append(f, "closed")
	}
	if len(it.AgentTrap) > 0 {
		f = append(f, "ai-trap")
	}
	return strings.Join(f, " ")
}

// countryFlag uppercases a --country value and rejects what is not a known country or region code.
func countryFlag(value string) (string, error) {
	code := strings.ToUpper(strings.TrimSpace(value))
	if code == "" || place.KnownCode(code) {
		return code, nil
	}
	if codes, ok := place.Lookup(code); ok && len(codes) == 1 && place.KnownCode(codes[0]) {
		return "", usageError{fmt.Errorf("unknown country %q, did you mean %s?", code, codes[0])}
	}
	return "", usageError{fmt.Errorf("unknown country %q (want an ISO 3166 alpha-2 code, or one of %s)", code, strings.Join(job.RegionCodes, ", "))}
}

func newJobListCmd(a *app) *cobra.Command {
	var (
		status  string
		country string
		company string
		open    bool
	)
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List jobs, sorted by company and title (discarded jobs only with --status DISCARDED)",
		Args:  args(0),
		RunE: func(*cobra.Command, []string) error {
			if status != "" && !job.Status(status).Valid() {
				return usageError{fmt.Errorf("unknown status %q (want one of %s)", status, job.StatusNames())}
			}
			code, err := countryFlag(country)
			if err != nil {
				return err
			}
			country = code
			ws, err := a.workspace()
			if err != nil {
				return err
			}
			ids, err := ws.JobIDs()
			if err != nil {
				return err
			}
			items := []listItem{}
			for _, id := range ids {
				j, _, err := ws.ReadJob(id)
				if err != nil {
					return fmt.Errorf("%w (run \"clanker validate\")", err)
				}
				if status != "" && j.Status != job.Status(status) ||
					status == "" && j.Status == job.Discarded ||
					country != "" && !slices.ContainsFunc(j.Locations, func(l string) bool { return place.Covers(l, country) }) ||
					company != "" && !strings.EqualFold(j.Company, company) ||
					open && j.Closed {
					continue
				}
				items = append(items, listItem{j.ID, j.Company, j.Title, j.URL, j.Locations, j.Comp, j.Status, j.Closed, append([]string{}, j.AgentTrap...)})
			}
			sort.SliceStable(items, func(x, y int) bool {
				cx, cy := strings.ToLower(items[x].Company), strings.ToLower(items[y].Company)
				if cx != cy {
					return cx < cy
				}
				return strings.ToLower(items[x].Title) < strings.ToLower(items[y].Title)
			})
			return a.print(items, func(w io.Writer) error {
				tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
				_, _ = fmt.Fprintln(tw, "ID\tCOMPANY\tTITLE\tLOCATIONS\tRANGE\tSTATUS\tFLAGS")
				for _, it := range items {
					_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", it.ID, truncate(it.Company, 24), truncate(it.Title, 48),
						truncate(strings.Join(it.Locations, " "), 30), it.Comp.Raw, it.Status, it.flags())
				}
				return tw.Flush()
			})
		},
	}
	cmd.Flags().StringVar(&status, "status", "", "only jobs with this status ("+job.StatusNames()+")")
	cmd.Flags().StringVar(&country, "country", "", "only jobs open to this country (two letters, or EU, EMEA, AMER, GLOBAL; regions that hold the country count)")
	cmd.Flags().StringVar(&company, "company", "", "only jobs at this company (case-insensitive)")
	cmd.Flags().BoolVar(&open, "open", false, "only jobs whose posting is not closed")
	return cmd
}

type showOutput struct {
	job.Job
	AgentTrap []string `json:"agent_trap"`
	Body      string   `json:"body"`
}

func newShowOutput(j job.Job, body string) showOutput {
	return showOutput{j, append([]string{}, j.AgentTrap...), body}
}

func newJobShowCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "show <id>",
		Short: "Print a job",
		Args:  args(1),
		RunE: func(_ *cobra.Command, argv []string) error {
			ws, err := a.workspace()
			if err != nil {
				return err
			}
			j, body, err := ws.ReadJob(argv[0])
			if err != nil {
				return err
			}
			return a.printJob(ws, j, body)
		},
	}
}

// printJob prints a job as "job show" does: the file, or the job and its body as JSON.
func (a *app) printJob(ws *workspace.Workspace, j job.Job, body string) error {
	return a.print(newShowOutput(j, body), func(w io.Writer) error {
		data, err := os.ReadFile(filepath.Join(ws.Dir, workspace.RelJobPath(j.ID)))
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	})
}

func newJobStatusCmd(a *app) *cobra.Command {
	var note string
	cmd := &cobra.Command{
		Use:   "status <id> <STATUS>",
		Short: "Change the status of a job and record it in its history",
		Args:  args(2),
		RunE: func(_ *cobra.Command, argv []string) error {
			status := job.Status(argv[1])
			if !status.Valid() {
				return usageError{fmt.Errorf("unknown status %q (want one of %s)", argv[1], job.StatusNames())}
			}
			return a.update(argv[0], func(j *job.Job) error {
				if j.Status == status {
					return job.SameStatusError{Status: status}
				}
				j.Append(a.today(), status, note)
				return nil
			})
		},
	}
	cmd.Flags().StringVar(&note, "note", "", "note recorded with the change")
	return cmd
}

func newJobNoteCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "note <id> <text>",
		Short: "Add a note to the history of a job",
		Args:  args(2),
		RunE: func(_ *cobra.Command, argv []string) error {
			if strings.TrimSpace(argv[1]) == "" {
				return usageError{errors.New("the note is empty")}
			}
			return a.update(argv[0], func(j *job.Job) error {
				j.Append(a.today(), j.Status, argv[1])
				return nil
			})
		},
	}
}

func newJobCompanyCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "company <id> <name>",
		Short: "Set the company name of a job and record it in its history; the id stays",
		Args:  args(2),
		RunE: func(_ *cobra.Command, argv []string) error {
			name := strings.TrimSpace(argv[1])
			switch {
			case name == "":
				return usageError{errors.New("the company name is empty")}
			case strings.ContainsAny(name, "\r\n"):
				return usageError{errors.New("the company name must be one line")}
			}
			return a.update(argv[0], func(j *job.Job) error {
				if j.Company == name {
					return fmt.Errorf("company is already %q", name)
				}
				j.Append(a.today(), j.Status, fmt.Sprintf("company renamed from %s to %s", j.Company, name))
				j.Company = name
				return nil
			})
		},
	}
}

// update applies fn to a job under the workspace lock and prints the result
// as "job show" does.
func (a *app) update(id string, fn func(*job.Job) error) error {
	ws, err := a.workspace()
	if err != nil {
		return err
	}
	if _, err := ws.UpdateJob(id, fn); err != nil {
		return err
	}
	j, body, err := ws.ReadJob(id)
	if err != nil {
		return err
	}
	return a.print(newShowOutput(j, body), func(w io.Writer) error {
		last := j.History[len(j.History)-1]
		line := fmt.Sprintf("%s: %s on %s", j.ID, last.Status, last.At)
		if last.Note != "" {
			line += ": " + last.Note
		}
		_, err := fmt.Fprintln(w, line)
		return err
	})
}
