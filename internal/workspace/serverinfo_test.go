package workspace

import (
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestServerInfoRoundTrip(t *testing.T) {
	w := newWorkspace(t)
	if _, err := w.ReadServerInfo(); !errors.Is(err, ErrNoServer) {
		t.Fatalf("missing file: %v", err)
	}
	want := ServerInfo{Port: 53124, PID: os.Getpid(), Token: strings.Repeat("ab", 32), StartedAt: "2026-12-02T10:00:00Z"}
	if err := w.WriteServerInfo(want); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(w.serverPath())
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("mode %v, %v", info.Mode().Perm(), err)
	}
	got, err := w.ReadServerInfo()
	if err != nil || got != want {
		t.Fatalf("got %+v, %v", got, err)
	}
	if err := w.WriteServerInfo(ServerInfo{Port: 1, PID: 1}); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(w.serverPath()); info.Mode().Perm() != 0o600 {
		t.Errorf("rewrite changed mode to %v", info.Mode().Perm())
	}
	entries, _ := os.ReadDir(w.Dir + "/.clanker")
	for _, e := range entries {
		if strings.Contains(e.Name(), ".tmp-") {
			t.Errorf("temp file left: %s", e.Name())
		}
	}
	if err := w.RemoveServerInfo(); err != nil {
		t.Fatal(err)
	}
	if err := w.RemoveServerInfo(); err != nil {
		t.Errorf("second remove: %v", err)
	}
	if _, err := w.ReadServerInfo(); !errors.Is(err, ErrNoServer) {
		t.Errorf("after remove: %v", err)
	}
}

func TestServerInfoGarbage(t *testing.T) {
	w := newWorkspace(t)
	if err := os.WriteFile(w.serverPath(), []byte("{nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := w.ReadServerInfo(); err == nil || errors.Is(err, ErrNoServer) {
		t.Errorf("garbage should be a plain error: %v", err)
	}
}

func TestServerInfoLive(t *testing.T) {
	if !(ServerInfo{PID: os.Getpid()}).Live() {
		t.Error("own process should be live")
	}
	for _, pid := range []int{0, -1} {
		if (ServerInfo{PID: pid}).Live() {
			t.Errorf("pid %d should not be live", pid)
		}
	}
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Skip(err)
	}
	if (ServerInfo{PID: cmd.Process.Pid}).Live() {
		t.Error("exited process should not be live")
	}
}
