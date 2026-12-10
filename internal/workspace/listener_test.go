package workspace

import (
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"
)

var listenerAt = time.Date(2026, 12, 10, 9, 30, 0, 0, time.UTC)

func startSleeper(t *testing.T) int {
	t.Helper()
	cmd := exec.Command("sleep", "30")
	if err := cmd.Start(); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	return cmd.Process.Pid
}

func deadPID(t *testing.T) int {
	t.Helper()
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Skip(err)
	}
	return cmd.Process.Pid
}

func TestListenerMissingAndBroken(t *testing.T) {
	w := newWorkspace(t)
	if _, err := w.ReadListener(); !errors.Is(err, ErrNoListener) {
		t.Fatalf("missing: %v", err)
	}
	if err := os.WriteFile(w.listenerPath(), []byte("{nope"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := w.ReadListener(); err == nil || errors.Is(err, ErrNoListener) {
		t.Errorf("broken should be a plain error: %v", err)
	}
	if err := w.ClaimListener(os.Getpid(), listenerAt); err != nil {
		t.Errorf("a broken record blocked a claim: %v", err)
	}
}

func TestClaimListenerOnEmpty(t *testing.T) {
	w := newWorkspace(t)
	if err := w.ClaimListener(os.Getpid(), listenerAt); err != nil {
		t.Fatal(err)
	}
	l, err := w.ReadListener()
	if err != nil || l.PID != os.Getpid() || l.StartedAt != "2026-12-10T09:30:00Z" || l.EndedAt != "" {
		t.Fatalf("%+v %v", l, err)
	}
	if !l.Waiting() {
		t.Error("claimed record is not waiting")
	}
}

func TestClaimListenerOverDeadPID(t *testing.T) {
	w := newWorkspace(t)
	if err := w.ClaimListener(deadPID(t), listenerAt); err != nil {
		t.Fatal(err)
	}
	if err := w.ClaimListener(os.Getpid(), listenerAt.Add(time.Minute)); err != nil {
		t.Fatalf("dead pid blocked a claim: %v", err)
	}
	if l, _ := w.ReadListener(); l.PID != os.Getpid() {
		t.Errorf("%+v", l)
	}
}

func TestClaimListenerRefusedOverLiveOther(t *testing.T) {
	w := newWorkspace(t)
	other := startSleeper(t)
	if err := w.ClaimListener(other, listenerAt); err != nil {
		t.Fatal(err)
	}
	err := w.ClaimListener(os.Getpid(), listenerAt.Add(time.Minute))
	var busy ListenerBusyError
	if !errors.As(err, &busy) || busy.PID != other {
		t.Fatalf("want busy for %d, got %v", other, err)
	}
	if l, _ := w.ReadListener(); l.PID != other {
		t.Errorf("record changed: %+v", l)
	}
	if err := w.ClaimListener(other, listenerAt.Add(time.Minute)); err != nil {
		t.Errorf("the same pid could not claim again: %v", err)
	}
}

func TestClaimListenerOverEndedRecordOfLivePID(t *testing.T) {
	w := newWorkspace(t)
	other := startSleeper(t)
	if err := w.ClaimListener(other, listenerAt); err != nil {
		t.Fatal(err)
	}
	if err := w.ReleaseListener(other, listenerAt.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := w.ClaimListener(os.Getpid(), listenerAt.Add(time.Minute)); err != nil {
		t.Fatalf("an ended record blocked a claim: %v", err)
	}
}

func TestReleaseListener(t *testing.T) {
	w := newWorkspace(t)
	if err := w.ReleaseListener(os.Getpid(), listenerAt); err != nil {
		t.Errorf("release with no file: %v", err)
	}
	if err := w.ClaimListener(os.Getpid(), listenerAt); err != nil {
		t.Fatal(err)
	}
	other := startSleeper(t)
	if err := w.ReleaseListener(other, listenerAt.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	if l, _ := w.ReadListener(); l.EndedAt != "" || l.PID != os.Getpid() {
		t.Fatalf("a foreign release changed the record: %+v", l)
	}
	if err := w.ReleaseListener(os.Getpid(), listenerAt.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	l, _ := w.ReadListener()
	if l.EndedAt != "2026-12-10T09:32:00Z" || l.PID != os.Getpid() || l.StartedAt != "2026-12-10T09:30:00Z" {
		t.Errorf("%+v", l)
	}
	if l.Waiting() {
		t.Error("ended record is waiting")
	}
}
