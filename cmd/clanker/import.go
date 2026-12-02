package main

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"

	"github.com/cdimonaco/job-apply-clanker/internal/importer"
)

func newImportCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "import <tracker.md>",
		Short: "Create one job file per row of the markdown tracker",
		Args:  args(1),
		RunE: func(_ *cobra.Command, argv []string) error {
			ws, err := a.workspace()
			if err != nil {
				return err
			}
			rep, err := importer.Import(ws, argv[0], a.today())
			if err != nil {
				return err
			}
			return a.print(rep, func(w io.Writer) error {
				for _, warn := range rep.Warnings {
					if _, err := fmt.Fprintf(w, "warning: line %d (%s): %s\n", warn.Line, warn.ID, warn.Message); err != nil {
						return err
					}
				}
				_, err := fmt.Fprintf(w, "%d created, %d skipped (already present), %d warnings\n",
					len(rep.Created), len(rep.Skipped), len(rep.Warnings))
				return err
			})
		},
	}
}
