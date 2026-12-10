package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
)

const exitTimeout = 2

// pollInterval is how often events --wait looks at the log.
// ponytail: polling every 250 ms meets the 1 s goal with no watcher to set up; fsnotify on the events file if latency or idle wakeups ever matter.
const pollInterval = 250 * time.Millisecond

func newEventsCmd(a *app) *cobra.Command {
	var (
		wait, peek bool
		timeout    time.Duration
	)
	cmd := &cobra.Command{
		Use:   "events",
		Short: "Print the events the person caused since the last read, as JSON lines",
		Long: `Print the events after the cursor, one JSON object per line, and move the
cursor past them unless --peek is given. With --wait, block until something is
unread or --timeout passes (exit code 2, no output).`,
		Args: args(0),
		RunE: func(*cobra.Command, []string) error {
			if timeout <= 0 {
				return usageError{errors.New("--timeout must be greater than zero")}
			}
			ws, err := a.workspace()
			if err != nil {
				return err
			}
			if wait {
				pid := os.Getpid()
				if err := ws.ClaimListener(pid, a.now()); err != nil {
					return err
				}
				defer func() { _ = ws.ReleaseListener(pid, a.now()) }()
			}
			deadline := time.Now().Add(timeout)
			reported := false
			for {
				events, invalid, err := ws.ReadEvents(!peek)
				if err != nil {
					return err
				}
				if invalid > 0 && !reported {
					reported = true
					_, _ = fmt.Fprintf(a.stderr, "clanker: skipped %d invalid line(s) in .clanker/events.jsonl\n", invalid)
				}
				if len(events) > 0 {
					enc := json.NewEncoder(a.stdout)
					for _, e := range events {
						if err := enc.Encode(e); err != nil {
							return err
						}
					}
					return nil
				}
				if !wait {
					return nil
				}
				left := time.Until(deadline)
				if left <= 0 {
					return exitError{exitTimeout}
				}
				select {
				case <-a.ctx.Done():
					return exitError{exitFail}
				case <-time.After(min(pollInterval, left)):
				}
			}
		},
	}
	cmd.Flags().BoolVar(&wait, "wait", false, "block until an event arrives")
	cmd.Flags().DurationVar(&timeout, "timeout", 30*time.Minute, "with --wait, give up after this long (exit code 2)")
	cmd.Flags().BoolVar(&peek, "peek", false, "print the unread events without moving the cursor")
	return cmd
}
