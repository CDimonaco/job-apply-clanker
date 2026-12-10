package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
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
	cmd.AddCommand(newApplyStateCmd(a))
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
		Use:   "state <id> <drafting|ready|manual>",
		Short: "Set the state of an application: drafting, ready for the person's review, or manual",
		Long: `Set the application state of a job. ready needs a parseable
applications/<id>/answers.yaml and prints the review link when the UI is running.
manual needs --reason and is the only state for a job with instructions for AI agents.`,
		Args: args(2),
		RunE: func(_ *cobra.Command, argv []string) error {
			id, to := argv[0], argv[1]
			if !slices.Contains([]string{"drafting", "ready", "manual"}, to) {
				return usageError{fmt.Errorf("unknown state %q (want drafting, ready or manual)", to)}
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
				if to != "manual" && len(j.AgentTrap) > 0 {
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
