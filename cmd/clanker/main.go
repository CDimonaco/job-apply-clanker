// Command clanker is the CLI the agent drives and the person installs.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/cdimonaco/job-apply-clanker/internal/ats"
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
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	code := run(os.Args[1:], env{
		ctx:     ctx,
		getenv:  os.Getenv,
		cwd:     cwd,
		now:     time.Now,
		openURL: openBrowser,
		http:    ats.NewHTTPClient(20 * time.Second),
		hosts:   ats.DefaultHosts(),
		stdin:   os.Stdin,
		stdout:  os.Stdout,
		stderr:  os.Stderr,
	})
	stop()
	os.Exit(code)
}

// env is everything the process takes from the outside world.
type env struct {
	// ctx ends when the process is asked to stop; long-running commands obey it.
	ctx     context.Context
	getenv  func(string) string
	cwd     string
	now     func() time.Time
	openURL func(string) error
	// http and hosts are what posting fetches go through; tests point them at httptest.
	http   *http.Client
	hosts  ats.Hosts
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
}

// app is what every command receives once flags are parsed.
type app struct {
	cfg     Config
	getenv  func(string) string
	ctx     context.Context
	log     *slog.Logger
	now     func() time.Time
	openURL func(string) error
	ats     *ats.Client
	stdin   io.Reader
	stdout  io.Writer
	stderr  io.Writer
	// started is set once a command's pre-run hook ran, which separates
	// usage errors raised by the parser from failures of a command.
	started bool
}

type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }

func run(args []string, e env) int {
	if e.ctx == nil {
		e.ctx = context.Background()
	}
	if e.openURL == nil {
		e.openURL = func(string) error { return nil }
	}
	if e.stdin == nil {
		e.stdin = strings.NewReader("")
	}
	a := &app{
		getenv:  e.getenv,
		ctx:     e.ctx,
		log:     slog.New(slog.NewTextHandler(e.stderr, nil)),
		now:     e.now,
		openURL: e.openURL,
		ats:     ats.New(e.http, e.hosts),
		stdin:   e.stdin,
		stdout:  e.stdout,
		stderr:  e.stderr,
	}
	root := newRoot(a, e)
	root.SetArgs(args)
	err := root.Execute()
	if err == nil {
		return exitOK
	}
	var silent silentError
	if errors.As(err, &silent) {
		return exitFail
	}
	var exit exitError
	if errors.As(err, &exit) {
		return exit.code
	}
	code := exitFail
	var usage usageError
	// Errors returned before any command started (unknown command, bad
	// arguments, flag parsing) are usage errors.
	if errors.As(err, &usage) || !a.started {
		code = exitUsage
	}
	if jsonFlag, _ := root.PersistentFlags().GetBool("json"); jsonFlag {
		_ = json.NewEncoder(e.stderr).Encode(map[string]string{"error": err.Error()})
	} else {
		_, _ = fmt.Fprintf(e.stderr, "clanker: %v\n", err)
		if code == exitUsage {
			_, _ = fmt.Fprintln(e.stderr, `Run "clanker --help" for usage.`)
		}
	}
	return code
}

// newRoot builds the command tree; run executes it and tests walk it.
func newRoot(a *app, e env) *cobra.Command {
	var (
		workspaceFlag string
		jsonFlag      bool
	)
	root := &cobra.Command{
		Use:           "clanker",
		Short:         "Job applications driven by a coding agent, kept in plain files",
		SilenceErrors: true,
		SilenceUsage:  true,
		PersistentPreRunE: func(*cobra.Command, []string) error {
			a.started = true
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
	root.AddCommand(
		newInitCmd(a),
		newImportCmd(a),
		newJobCmd(a),
		newBoardCmd(a),
		newValidateCmd(a),
		newVersionCmd(a),
		newUICmd(a),
		newEventsCmd(a),
		newSkillCmd(a),
		newCVCmd(a),
		newApplyCmd(a),
	)
	return root
}

// silentError makes the command exit 1 when it already reported the failure.
type silentError struct{}

func (silentError) Error() string { return "failed" }

// exitError ends the command with a code and no message.
type exitError struct{ code int }

func (e exitError) Error() string { return fmt.Sprintf("exit %d", e.code) }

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
