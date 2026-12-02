package workspace

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

const serverFile = "server.json"

// ErrNoServer means no server info file exists.
var ErrNoServer = errors.New("no UI server info")

// ServerInfo is .clanker/server.json: it exists only while a UI server runs.
type ServerInfo struct {
	Port      int    `json:"port"`
	PID       int    `json:"pid"`
	Token     string `json:"token"`
	StartedAt string `json:"started_at"`
}

func (w *Workspace) serverPath() string { return filepath.Join(w.Dir, stateDir, serverFile) }

// WriteServerInfo replaces server.json with mode 0600; the temp file is
// created 0600 too, so the token is never readable by others.
func (w *Workspace) WriteServerInfo(si ServerInfo) error {
	data, err := json.Marshal(si)
	if err != nil {
		return err
	}
	return writeFileAtomicMode(w.serverPath(), append(data, '\n'), 0o600)
}

// ReadServerInfo returns ErrNoServer when the file is missing.
func (w *Workspace) ReadServerInfo() (ServerInfo, error) {
	data, err := os.ReadFile(w.serverPath())
	if errors.Is(err, fs.ErrNotExist) {
		return ServerInfo{}, ErrNoServer
	}
	if err != nil {
		return ServerInfo{}, err
	}
	var si ServerInfo
	if err := json.Unmarshal(data, &si); err != nil {
		return ServerInfo{}, err
	}
	return si, nil
}

// RemoveServerInfo deletes server.json; a missing file is not an error.
func (w *Workspace) RemoveServerInfo() error {
	err := os.Remove(w.serverPath())
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}

// Live reports whether the process that wrote the info still runs.
func (si ServerInfo) Live() bool {
	if si.PID <= 0 {
		return false
	}
	err := syscall.Kill(si.PID, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}
