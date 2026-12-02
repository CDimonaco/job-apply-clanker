// Command clanker is the CLI the agent drives and the person installs.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

const (
	exitOK    = 0
	exitFail  = 1
	exitUsage = 64
)

func main() {
	cwd, _ := os.Getwd()
	os.Exit(run(os.Args[1:], env{
		getenv: os.Getenv,
		cwd:    cwd,
		now:    time.Now,
		stdout: os.Stdout,
		stderr: os.Stderr,
	}))
}

// env is everything the process takes from the outside world.
type env struct {
	getenv func(string) string
	cwd    string
	now    func() time.Time
	stdout io.Writer
	stderr io.Writer
}

// app is what every command receives once flags are parsed.
type app struct {
	cfg    Config
	now    func() time.Time
	stdout io.Writer
}

type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }

func run(args []string, e env) int {
	a := &app{now: e.now, stdout: e.stdout}
	var (
		workspaceFlag string
		jsonFlag      bool
		started       bool
	)
	root := &cobra.Command{
		Use:           "clanker",
		Short:         "Job applications driven by a coding agent, kept in plain files",
		SilenceErrors: true,
		SilenceUsage:  true,
		PersistentPreRunE: func(*cobra.Command, []string) error {
			started = true
			cfg, err := newConfig(workspaceFlag, e.getenv, e.cwd, jsonFlag)
			a.cfg = cfg
			return err
		},
	}
	root.PersistentFlags().StringVar(&workspaceFlag, "workspace", "", "workspace folder (default $"+workspaceEnv+", then the current directory)")
	root.PersistentFlags().BoolVar(&jsonFlag, "json", false, "print machine-readable JSON on stdout")
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageError{err} })
	root.SetOut(e.stdout)
	root.SetErr(e.stderr)
	root.SetArgs(args)
	root.AddCommand(
		newInitCmd(a),
		newImportCmd(a),
		newJobCmd(a),
		newValidateCmd(a),
		newVersionCmd(a),
	)

	err := root.Execute()
	if err == nil {
		return exitOK
	}
	var silent silentError
	if errors.As(err, &silent) {
		return exitFail
	}
	code := exitFail
	var usage usageError
	// Errors returned before any command started (unknown command, bad
	// arguments, flag parsing) are usage errors.
	if errors.As(err, &usage) || !started {
		code = exitUsage
	}
	if jsonFlag {
		_ = json.NewEncoder(e.stderr).Encode(map[string]string{"error": err.Error()})
	} else {
		_, _ = fmt.Fprintf(e.stderr, "clanker: %v\n", err)
		if code == exitUsage {
			_, _ = fmt.Fprintln(e.stderr, `Run "clanker --help" for usage.`)
		}
	}
	return code
}

// silentError makes the command exit 1 when it already reported the failure.
type silentError struct{}

func (silentError) Error() string { return "failed" }

// args validates the positional argument count as a usage error.
func args(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, a []string) error {
		if err := cobra.ExactArgs(n)(cmd, a); err != nil {
			return usageError{err}
		}
		return nil
	}
}

// print writes v as one JSON document with --json, else calls human.
func (a *app) print(v any, human func(io.Writer) error) error {
	if a.cfg.JSON {
		enc := json.NewEncoder(a.stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	}
	return human(a.stdout)
}

func (a *app) workspace() (*workspace.Workspace, error) {
	return workspace.Open(a.cfg.Workspace)
}

func (a *app) today() job.Date { return job.DateOf(a.now()) }
