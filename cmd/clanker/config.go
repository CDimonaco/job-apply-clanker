package main

import (
	"errors"
	"path/filepath"
)

// Config is the only place where flags and environment enter the program.
type Config struct {
	Workspace string
	JSON      bool
}

const workspaceEnv = "CLANKER_WORKSPACE"

// newConfig resolves the workspace folder: the flag, then the environment,
// then the working directory. The result is absolute.
func newConfig(flagWorkspace string, getenv func(string) string, cwd string, jsonOut bool) (Config, error) {
	dir := flagWorkspace
	if dir == "" {
		dir = getenv(workspaceEnv)
	}
	if dir == "" {
		dir = cwd
	}
	if dir == "" {
		return Config{}, errors.New("cannot determine the workspace folder")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return Config{}, err
	}
	return Config{Workspace: abs, JSON: jsonOut}, nil
}
