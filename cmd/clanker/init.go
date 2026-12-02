package main

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

func newInitCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Create the workspace layout and a profile.md template",
		Args:  args(0),
		RunE: func(*cobra.Command, []string) error {
			created, err := workspace.Init(a.cfg.Workspace)
			if err != nil {
				return err
			}
			if created == nil {
				created = []string{}
			}
			out := struct {
				Workspace string   `json:"workspace"`
				Created   []string `json:"created"`
			}{a.cfg.Workspace, created}
			return a.print(out, func(w io.Writer) error {
				if len(created) == 0 {
					_, err := fmt.Fprintf(w, "%s is already a workspace, nothing created\n", a.cfg.Workspace)
					return err
				}
				_, err := fmt.Fprintf(w, "workspace %s\n", a.cfg.Workspace)
				for _, c := range created {
					_, err = fmt.Fprintf(w, "  created %s\n", c)
				}
				return err
			})
		},
	}
}
