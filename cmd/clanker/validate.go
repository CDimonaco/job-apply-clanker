package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

func newValidateCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "validate",
		Short: "Check every job file against the job format",
		Args:  args(0),
		RunE: func(*cobra.Command, []string) error {
			ws, err := a.workspace()
			if err != nil {
				return err
			}
			ids, err := ws.JobIDs()
			if err != nil {
				return err
			}
			problems := []job.Problem{}
			for _, id := range ids {
				rel := workspace.RelJobPath(id)
				if !job.ValidID(id) {
					problems = append(problems, job.Problem{File: rel, Field: "id", Message: fmt.Sprintf("file name %q is not a valid id", id+".md")})
					continue
				}
				data, err := os.ReadFile(filepath.Join(ws.Dir, rel))
				if err != nil {
					return err
				}
				j, body, err := job.Parse(data)
				if err != nil {
					problems = append(problems, job.Problem{File: rel, Field: "frontmatter", Message: err.Error()})
					continue
				}
				problems = append(problems, job.Validate(rel, id, j, body)...)
			}
			out := struct {
				Checked  int           `json:"checked"`
				Problems []job.Problem `json:"problems"`
			}{len(ids), problems}
			if err := a.print(out, func(w io.Writer) error {
				for _, p := range problems {
					if _, err := fmt.Fprintf(w, "%s: %s: %s\n", p.File, p.Field, p.Message); err != nil {
						return err
					}
				}
				_, err := fmt.Fprintf(w, "%d files checked, %d problems\n", len(ids), len(problems))
				return err
			}); err != nil {
				return err
			}
			if len(problems) > 0 {
				return silentError{}
			}
			return nil
		},
	}
}
