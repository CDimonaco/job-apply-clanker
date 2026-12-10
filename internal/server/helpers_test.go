package server

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

var testNow = func() time.Time { return time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC) }

// seeded returns a workspace holding the importer's golden job files.
func seeded(t *testing.T) *workspace.Workspace {
	t.Helper()
	dir := t.TempDir()
	if _, err := workspace.Init(dir); err != nil {
		t.Fatal(err)
	}
	src := "../importer/testdata/golden/jobs"
	entries, err := os.ReadDir(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "jobs", e.Name()), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ws, err := workspace.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return ws
}

func quietLog() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func newServer(t *testing.T, ws *workspace.Workspace) *Server {
	t.Helper()
	s, err := New(Options{Workspace: ws, Log: quietLog(), Now: testNow})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// req describes one request to the handler; zero fields mean "valid".
type req struct {
	method, path string
	body         string
	contentType  string
	host         string
	origin       string
	noOrigin     bool
	cookie       string
	noCookie     bool
}

func (s *Server) do(t *testing.T, r req) *httptest.ResponseRecorder {
	t.Helper()
	if r.method == "" {
		r.method = http.MethodGet
	}
	hr := httptest.NewRequest(r.method, r.path, strings.NewReader(r.body))
	if r.contentType != "" {
		hr.Header.Set("Content-Type", r.contentType)
	}
	hr.Host = r.host
	if hr.Host == "" {
		hr.Host = fmt.Sprintf("127.0.0.1:%d", s.port)
	}
	if !r.noCookie {
		value := r.cookie
		if value == "" {
			value = s.session
		}
		hr.AddCookie(&http.Cookie{Name: sessionCookie, Value: value})
	}
	if r.method == http.MethodPost && !r.noOrigin {
		origin := r.origin
		if origin == "" {
			origin = fmt.Sprintf("http://127.0.0.1:%d", s.port)
		}
		hr.Header.Set("Origin", origin)
	}
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, hr)
	return rec
}

var choiceInput = regexp.MustCompile(`<input type="(?:radio|checkbox)" id="([^"]+)"[^>]*>(<label for="[^"]*">)?`)

// checkboxesDrawn fails when a radio or checkbox is not directly followed by its label: system.css hides the
// input and draws the box only on a sibling label.
func checkboxesDrawn(t *testing.T, body string) {
	t.Helper()
	found := choiceInput.FindAllStringSubmatch(body, -1)
	if len(found) == 0 {
		t.Fatal("no radio or checkbox with an id")
	}
	for _, m := range found {
		if m[2] != `<label for="`+m[1]+`">` {
			t.Errorf("input %s is not followed by its label", m[1])
		}
	}
}
