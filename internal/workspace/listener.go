package workspace

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"time"
)

const listenerFile = "listener.json"

// ErrNoListener means no listener record exists.
var ErrNoListener = errors.New("no listener record")

// ListenerBusyError is what ClaimListener returns while another live process waits.
type ListenerBusyError struct{ PID int }

func (e ListenerBusyError) Error() string {
	return fmt.Sprintf("another agent is already waiting for events (pid %d); stop it or stop waiting here", e.PID)
}

// Listener is .clanker/listener.json: the agent that waits for events. The
// record stays after the wait with ended_at set, so a reader can tell
// "between two waits" from "nobody".
type Listener struct {
	PID       int    `json:"pid"`
	StartedAt string `json:"started_at"`
	EndedAt   string `json:"ended_at"`
}

func (w *Workspace) listenerPath() string { return filepath.Join(w.Dir, stateDir, listenerFile) }

// Waiting reports whether the record names a live process that has not ended its wait.
func (l Listener) Waiting() bool {
	return l.EndedAt == "" && pidLive(l.PID)
}

func pidLive(pid int) bool {
	if pid <= 0 {
		return false
	}
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// ReadListener returns ErrNoListener when the file is missing.
func (w *Workspace) ReadListener() (Listener, error) {
	data, err := os.ReadFile(w.listenerPath())
	if errors.Is(err, fs.ErrNotExist) {
		return Listener{}, ErrNoListener
	}
	if err != nil {
		return Listener{}, err
	}
	var l Listener
	if err := json.Unmarshal(data, &l); err != nil {
		return Listener{}, err
	}
	return l, nil
}

// ClaimListener records pid as the waiting agent, refusing with
// ListenerBusyError while another live process holds a wait that has not ended.
func (w *Workspace) ClaimListener(pid int, now time.Time) error {
	unlock, err := w.Lock()
	if err != nil {
		return err
	}
	defer unlock()
	// A missing or broken record is free to take.
	if l, err := w.ReadListener(); err == nil && l.PID != pid && l.Waiting() {
		return ListenerBusyError{PID: l.PID}
	}
	return w.writeListener(Listener{PID: pid, StartedAt: now.UTC().Format(time.RFC3339)})
}

// ReleaseListener marks the wait of pid as ended; a record of another process is left alone.
func (w *Workspace) ReleaseListener(pid int, now time.Time) error {
	unlock, err := w.Lock()
	if err != nil {
		return err
	}
	defer unlock()
	l, err := w.ReadListener()
	if err != nil || l.PID != pid {
		return nil
	}
	l.EndedAt = now.UTC().Format(time.RFC3339)
	return w.writeListener(l)
}

func (w *Workspace) writeListener(l Listener) error {
	data, err := json.Marshal(l)
	if err != nil {
		return err
	}
	return WriteFileAtomic(w.listenerPath(), append(data, '\n'))
}
