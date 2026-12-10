package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/cdimonaco/job-apply-clanker/internal/answers"
	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

func newApplyCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "apply",
		Short: "Track the state of an application",
		RunE: func(cmd *cobra.Command, argv []string) error {
			if len(argv) > 0 {
				return usageError{fmt.Errorf("unknown command %q for \"clanker apply\"", argv[0])}
			}
			return cmd.Help()
		},
	}
	cmd.AddCommand(newApplyStateCmd(a), newApplyListCmd(a))
	return cmd
}

type applyStateOutput struct {
	ID        string `json:"id"`
	State     string `json:"state"`
	ReviewURL string `json:"review_url"`
}

func newApplyStateCmd(a *app) *cobra.Command {
	var reason string
	cmd := &cobra.Command{
		Use:   "state <id> <drafting|ready|manual|none>",
		Short: "Set the state of an application: drafting, ready for the person's review, manual, or none to drop a request",
		Long: `Set the application state of a job. ready needs a parseable
applications/<id>/answers.yaml and prints the review link when the UI is running.
manual needs --reason and is the only state for a job with instructions for AI agents.
none clears the application of a requested or drafting job (a closed posting).`,
		Args: args(2),
		RunE: func(_ *cobra.Command, argv []string) error {
			id, to := argv[0], argv[1]
			if !slices.Contains([]string{"drafting", "ready", "manual", "none"}, to) {
				return usageError{fmt.Errorf("unknown state %q (want drafting, ready, manual or none)", to)}
			}
			switch {
			case to == "manual" && strings.TrimSpace(reason) == "":
				return usageError{errors.New("state manual needs --reason")}
			case to != "manual" && reason != "":
				return usageError{errors.New("--reason is only for state manual")}
			}
			ws, err := a.workspace()
			if err != nil {
				return err
			}
			_, err = ws.UpdateJob(id, func(j *job.Job) error {
				if to != "manual" && to != "none" && len(j.AgentTrap) > 0 {
					return fmt.Errorf("%s has instructions for AI agents: only state manual is allowed", id)
				}
				if to == "ready" {
					if err := checkAnswersFile(ws, id); err != nil {
						return err
					}
				}
				return job.SetApplyState(j, to, a.now(), reason)
			})
			if err != nil {
				return err
			}
			out := applyStateOutput{ID: id, State: to, ReviewURL: reviewURL(ws, id)}
			return a.print(out, func(w io.Writer) error {
				_, _ = fmt.Fprintf(w, "%s: application %s\n", id, to)
				if out.ReviewURL != "" && to == "ready" {
					_, err := fmt.Fprintf(w, "review: %s\n", out.ReviewURL)
					return err
				}
				return nil
			})
		},
	}
	cmd.Flags().StringVar(&reason, "reason", "", "why the person applies by hand (state manual only)")
	return cmd
}

func checkAnswersFile(ws *workspace.Workspace, id string) error {
	rel := filepath.Join("applications", id, "answers.yaml")
	data, err := os.ReadFile(filepath.Join(ws.ApplicationsPath(), id, "answers.yaml"))
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s does not exist: write the answers before marking the application ready", rel)
	}
	if err != nil {
		return err
	}
	if _, err := answers.Parse(data); err != nil {
		return fmt.Errorf("%s: %w", rel, err)
	}
	return nil
}

// reviewURL is the sign-in link to the review page of a job while a UI server
// runs, and "" otherwise.
func reviewURL(ws *workspace.Workspace, id string) string {
	info, err := ws.ReadServerInfo()
	if err != nil || !info.Live() {
		return ""
	}
	return authURL(info.Port, info.Token) + "&next=/jobs/" + id + "/review"
}

type applyListItem struct {
	ID          string `json:"id"`
	Company     string `json:"company"`
	Title       string `json:"title"`
	State       string `json:"state"`
	RequestedAt string `json:"requested_at"`
	Note        string `json:"note"`
	Feedback    string `json:"feedback"`
}

func newApplyListCmd(a *app) *cobra.Command {
	var state string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List the jobs with an application, oldest request first",
		Long: `List every job that has an application state, ordered by the time the
application was requested, then by id. --state keeps one state:
"clanker apply list --state requested" is the queue the agent works through.`,
		Args: args(0),
		RunE: func(*cobra.Command, []string) error {
			if state != "" && !slices.Contains(job.ApplyStates, state) {
				return usageError{fmt.Errorf("unknown state %q (want one of %s)", state, strings.Join(job.ApplyStates, ", "))}
			}
			ws, err := a.workspace()
			if err != nil {
				return err
			}
			ids, err := ws.JobIDs()
			if err != nil {
				return err
			}
			items := []applyListItem{}
			for _, id := range ids {
				j, _, err := ws.ReadJob(id)
				if err != nil {
					return fmt.Errorf("%w (run \"clanker validate\")", err)
				}
				if j.Apply == nil || j.Apply.State == "" || state != "" && j.Apply.State != state {
					continue
				}
				items = append(items, applyListItem{j.ID, j.Company, j.Title, j.Apply.State, j.Apply.RequestedAt, j.Apply.Note, j.Apply.Feedback})
			}
			sort.SliceStable(items, func(x, y int) bool {
				rx, ry := items[x].RequestedAt, items[y].RequestedAt
				if rx != ry {
					return ry == "" || rx != "" && rx < ry
				}
				return items[x].ID < items[y].ID
			})
			return a.print(items, func(w io.Writer) error {
				for _, it := range items {
					if _, err := fmt.Fprintf(w, "%s %s %s %s\n", it.State, it.ID, it.Company, it.Title); err != nil {
						return err
					}
				}
				return nil
			})
		},
	}
	cmd.Flags().StringVar(&state, "state", "", "only applications in this state ("+strings.Join(job.ApplyStates, ", ")+")")
	return cmd
}
