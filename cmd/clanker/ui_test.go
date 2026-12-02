package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// uiRun is a "clanker ui" running in-process until stop is called.
type uiRun struct {
	t      *testing.T
	cancel context.CancelFunc
	done   chan int
	out    *syncBuf
	errOut *syncBuf
	opened chan string
}

func runUI(t *testing.T, dir string, openErr error, argv ...string) *uiRun {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	u := &uiRun{t: t, cancel: cancel, done: make(chan int, 1), out: &syncBuf{}, errOut: &syncBuf{}, opened: make(chan string, 4)}
	go func() {
		u.done <- run(append([]string{"ui"}, argv...), env{
			ctx:     ctx,
			getenv:  func(string) string { return "" },
			cwd:     dir,
			now:     testNow,
			openURL: func(url string) error { u.opened <- url; return openErr },
			stdout:  u.out,
			stderr:  u.errOut,
		})
	}()
	t.Cleanup(func() { u.stop() })
	return u
}

func (u *uiRun) waitReady() {
	u.t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(u.out.String(), "\n") {
		select {
		case code := <-u.done:
			u.t.Fatalf("exited early with %d: %s", code, u.errOut.String())
		default:
		}
		if time.Now().After(deadline) {
			u.t.Fatalf("not ready: %q %q", u.out.String(), u.errOut.String())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func (u *uiRun) stop() int {
	u.cancel()
	select {
	case code := <-u.done:
		u.done <- code
		return code
	case <-time.After(10 * time.Second):
		u.t.Fatal("ui did not stop")
		return -1
	}
}

var addr = regexp.MustCompile(`open (http://127\.0\.0\.1:(\d+)/auth\?token=([0-9a-f]{64}))\n`)

func TestUIRefusesOutsideAWorkspace(t *testing.T) {
	r := clanker(t, t.TempDir(), "ui", "--no-open")
	if r.code != exitFail || !strings.Contains(r.stderr, "not a clanker workspace") {
		t.Errorf("%+v", r)
	}
}

func TestUIServesAndCleansUp(t *testing.T) {
	dir := seeded(t)
	u := runUI(t, dir, nil, "--no-open")
	u.waitReady()

	m := addr.FindStringSubmatch(u.out.String())
	if m == nil || !strings.HasPrefix(u.out.String(), "clanker UI for "+dir+"\n") || !strings.HasSuffix(u.out.String(), "press Ctrl-C to stop\n") {
		t.Fatalf("output: %q", u.out.String())
	}
	select {
	case url := <-u.opened:
		t.Errorf("--no-open still opened %s", url)
	default:
	}

	infoPath := filepath.Join(dir, ".clanker", "server.json")
	st, err := os.Stat(infoPath)
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("server.json: %v %v", st, err)
	}
	ws, _ := workspace.Open(dir)
	info, err := ws.ReadServerInfo()
	if err != nil || fmt.Sprint(info.Port) != m[2] || info.Token != m[3] || info.PID != os.Getpid() {
		t.Fatalf("info %+v vs %v (%v)", info, m, err)
	}

	jar, _ := cookiejar.New(nil)
	client := &http.Client{Jar: jar}
	resp, err := client.Get(m[1])
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != 200 || !strings.Contains(string(body), "Cobalt Data") {
		t.Fatalf("page: %d %.200s", resp.StatusCode, body)
	}

	second := clanker(t, dir, "ui", "--no-open")
	if second.code != exitFail || !strings.Contains(second.stderr, "another UI is already running") || !strings.Contains(second.stderr, "http://127.0.0.1:"+m[2]+"/auth?token="+m[3]) {
		t.Errorf("second ui: %+v", second)
	}

	if code := u.stop(); code != exitOK {
		t.Errorf("exit %d: %s", code, u.errOut.String())
	}
	if _, err := os.Stat(infoPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("server.json left behind: %v", err)
	}
	if _, err := client.Get(m[1]); err == nil {
		t.Error("server still answers after stop")
	}
}

func TestUIOpensTheBrowserAndSurvivesFailure(t *testing.T) {
	dir := seeded(t)
	u := runUI(t, dir, errors.New("no opener"))
	u.waitReady()
	m := addr.FindStringSubmatch(u.out.String())
	select {
	case url := <-u.opened:
		if url != m[1] {
			t.Errorf("opened %q, printed %q", url, m[1])
		}
	case <-time.After(2 * time.Second):
		t.Fatal("browser not opened")
	}
	resp, err := http.Get(m[1])
	if err != nil {
		t.Fatalf("server stopped after the opener failed: %v", err)
	}
	_ = resp.Body.Close()
	if !strings.Contains(u.errOut.String(), "could not open the browser") {
		t.Errorf("failure not logged: %q", u.errOut.String())
	}
	if strings.Contains(u.errOut.String(), m[3]) {
		t.Error("the token was logged")
	}
}

func TestUIJSONOutput(t *testing.T) {
	dir := seeded(t)
	u := runUI(t, dir, nil, "--json", "--no-open")
	u.waitReady()
	var out struct {
		URL  string `json:"url"`
		Port int    `json:"port"`
		PID  int    `json:"pid"`
	}
	if err := json.Unmarshal([]byte(u.out.String()), &out); err != nil || out.PID != os.Getpid() || out.Port == 0 ||
		out.URL != fmt.Sprintf("http://127.0.0.1:%d/auth?token=", out.Port)+out.URL[strings.Index(out.URL, "token=")+6:] {
		t.Errorf("%q: %v", u.out.String(), err)
	}
	if strings.Count(u.out.String(), "\n") != 1 {
		t.Errorf("want exactly one line: %q", u.out.String())
	}
}

func TestUIReplacesStaleServerInfo(t *testing.T) {
	dir := seeded(t)
	dead := exec.Command("true")
	if err := dead.Run(); err != nil {
		t.Skip(err)
	}
	ws, _ := workspace.Open(dir)
	if err := ws.WriteServerInfo(workspace.ServerInfo{Port: 1, PID: dead.Process.Pid, Token: strings.Repeat("0", 64)}); err != nil {
		t.Fatal(err)
	}
	u := runUI(t, dir, nil, "--no-open")
	u.waitReady()
	info, _ := ws.ReadServerInfo()
	if info.PID != os.Getpid() || info.Token == strings.Repeat("0", 64) {
		t.Errorf("stale info kept: %+v", info)
	}
}

func TestUIReplacesUnreadableServerInfo(t *testing.T) {
	dir := seeded(t)
	if err := os.WriteFile(filepath.Join(dir, ".clanker", "server.json"), []byte("{nope"), 0o600); err != nil {
		t.Fatal(err)
	}
	u := runUI(t, dir, nil, "--no-open")
	u.waitReady()
	ws, _ := workspace.Open(dir)
	if info, err := ws.ReadServerInfo(); err != nil || info.PID != os.Getpid() {
		t.Errorf("%+v %v", info, err)
	}
}

func TestUIPortInUse(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = ln.Close() }()
	port := ln.Addr().(*net.TCPAddr).Port
	dir := seeded(t)
	r := clanker(t, dir, "ui", "--no-open", "--port", fmt.Sprint(port))
	if r.code != exitFail || !strings.Contains(r.stderr, fmt.Sprint(port)) {
		t.Errorf("%+v", r)
	}
	if _, err := os.Stat(filepath.Join(dir, ".clanker", "server.json")); err == nil {
		t.Error("server.json written for a server that never started")
	}
}

func TestUIPortOutOfRange(t *testing.T) {
	for _, p := range []string{"-1", "70000"} {
		if r := clanker(t, seeded(t), "ui", "--no-open", "--port", p); r.code != exitUsage {
			t.Errorf("--port %s: %+v", p, r)
		}
	}
}
