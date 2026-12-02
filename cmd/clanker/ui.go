package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/spf13/cobra"

	"github.com/cdimonaco/job-apply-clanker/internal/server"
	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

func authURL(port int, token string) string {
	return fmt.Sprintf("http://127.0.0.1:%d/auth?token=%s", port, token)
}

func newUICmd(a *app) *cobra.Command {
	var (
		port   int
		noOpen bool
	)
	cmd := &cobra.Command{
		Use:   "ui",
		Short: "Serve the local web UI until Ctrl-C",
		Args:  args(0),
		RunE: func(*cobra.Command, []string) error {
			if port < 0 || port > 65535 {
				return usageError{fmt.Errorf("--port %d is out of range", port)}
			}
			ws, err := a.workspace()
			if err != nil {
				return err
			}
			srv, err := startUI(a, ws, port)
			if err != nil {
				return err
			}
			defer func() { _ = ws.RemoveServerInfo() }()

			url := authURL(srv.Port(), srv.Token())
			if a.cfg.JSON {
				if err := json.NewEncoder(a.stdout).Encode(map[string]any{"url": url, "port": srv.Port(), "pid": os.Getpid()}); err != nil {
					_ = srv.Close()
					return err
				}
			} else {
				_, _ = fmt.Fprintf(a.stdout, "clanker UI for %s\nopen %s\npress Ctrl-C to stop\n", ws.Dir, url)
			}
			if !noOpen {
				if err := a.openURL(url); err != nil {
					a.log.Warn("could not open the browser", "error", err)
				}
			}
			return srv.Run(a.ctx)
		},
	}
	cmd.Flags().IntVar(&port, "port", 0, "port to listen on (default: a free one)")
	cmd.Flags().BoolVar(&noOpen, "no-open", false, "do not open the browser")
	return cmd
}

// startUI binds the port and records the server in server.json, both under
// the workspace lock, so two starts cannot both win.
func startUI(a *app, ws *workspace.Workspace, port int) (*server.Server, error) {
	unlock, err := ws.Lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	info, err := ws.ReadServerInfo()
	switch {
	case err == nil && info.Live():
		return nil, fmt.Errorf("another UI is already running for this workspace: open %s", authURL(info.Port, info.Token))
	case err != nil && !errors.Is(err, workspace.ErrNoServer):
		a.log.Warn("ignoring unreadable server info", "error", err)
	}
	srv, err := server.New(server.Options{Workspace: ws, Port: port, Log: a.log, Now: a.now})
	if err != nil {
		return nil, err
	}
	err = ws.WriteServerInfo(workspace.ServerInfo{
		Port:      srv.Port(),
		PID:       os.Getpid(),
		Token:     srv.Token(),
		StartedAt: a.now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		_ = srv.Close()
		return nil, err
	}
	return srv, nil
}

// openBrowser hands the address to the system opener as a single argument.
func openBrowser(url string) error {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	}
	cmd := exec.Command(name, url)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
