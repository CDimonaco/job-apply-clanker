package server

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
)

const someJob = "/jobs/kestrel-backend-engineer/status"

func TestGuardRules(t *testing.T) {
	s := newServer(t, seeded(t))
	port := s.port
	body := `{"status":"APPLIED"}`
	tests := []struct {
		name string
		req  req
		want int
	}{
		{"no cookie on page", req{path: "/", noCookie: true}, http.StatusUnauthorized},
		{"wrong cookie on page", req{path: "/", cookie: "nope"}, http.StatusUnauthorized},
		{"empty cookie value", req{path: "/", cookie: " "}, http.StatusUnauthorized},
		{"token as cookie", req{path: "/", cookie: s.token}, http.StatusUnauthorized},
		{"no cookie on rows", req{path: "/rows", noCookie: true}, http.StatusUnauthorized},
		{"no cookie on stream", req{path: "/stream", noCookie: true}, http.StatusUnauthorized},
		{"no cookie on static", req{path: "/static/app.css", noCookie: true}, http.StatusUnauthorized},
		{"no cookie on post", req{method: http.MethodPost, path: someJob, body: body, noCookie: true}, http.StatusUnauthorized},
		{"wrong host with valid cookie", req{path: "/", host: "evil.test"}, http.StatusBadRequest},
		{"right name wrong port", req{path: "/", host: "127.0.0.1:1"}, http.StatusBadRequest},
		{"host without port", req{path: "/", host: "127.0.0.1"}, http.StatusBadRequest},
		{"ipv6 loopback is not allowed", req{path: "/", host: fmt.Sprintf("[::1]:%d", port)}, http.StatusBadRequest},
		{"wrong host on auth", req{path: "/auth?token=" + s.token, host: "evil.test", noCookie: true}, http.StatusBadRequest},
		{"wrong host on static", req{path: "/static/app.css", host: "evil.test"}, http.StatusBadRequest},
		{"localhost host is allowed", req{path: "/", host: fmt.Sprintf("localhost:%d", port)}, http.StatusOK},
		{"post without origin", req{method: http.MethodPost, path: someJob, body: body, noOrigin: true}, http.StatusForbidden},
		{"post with foreign origin", req{method: http.MethodPost, path: someJob, body: body, origin: "http://evil.test"}, http.StatusForbidden},
		{"post with right host, wrong port origin", req{method: http.MethodPost, path: someJob, body: body, origin: "http://127.0.0.1:1"}, http.StatusForbidden},
		{"post with https origin", req{method: http.MethodPost, path: someJob, body: body, origin: fmt.Sprintf("https://127.0.0.1:%d", port)}, http.StatusForbidden},
		{"post with null origin", req{method: http.MethodPost, path: someJob, body: body, origin: "null"}, http.StatusForbidden},
		{"post with localhost origin", req{method: http.MethodPost, path: someJob, body: body, origin: fmt.Sprintf("http://localhost:%d", port)}, http.StatusOK},
		{"unknown id format", req{method: http.MethodPost, path: "/jobs/Not_An_Id/status", body: body}, http.StatusBadRequest},
		{"encoded slash in id", req{method: http.MethodPost, path: "/jobs/a%2Fb/status", body: body}, http.StatusBadRequest},
		{"encoded traversal in id", req{method: http.MethodPost, path: "/jobs/..%2F..%2Fetc/status", body: body}, http.StatusBadRequest},
		{"dots in id", req{method: http.MethodPost, path: "/jobs/../status", body: body}, http.StatusBadRequest},
		{"valid request", req{path: "/"}, http.StatusOK},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := s.do(t, tc.req)
			if rec.Code != tc.want {
				t.Errorf("status %d, want %d (body %q)", rec.Code, tc.want, rec.Body.String())
			}
			if tc.want == http.StatusUnauthorized && !strings.Contains(rec.Body.String(), "clanker ui") {
				t.Errorf("401 body does not tell the person what to do: %q", rec.Body.String())
			}
		})
	}
}

func TestInvalidIDIsRefusedBeforeAnyFileAccess(t *testing.T) {
	ws := seeded(t)
	s := newServer(t, ws)
	if err := os.RemoveAll(ws.Dir); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"UPPER", "a_b", "-a", "a--b", "a%20b", "..%2Fx", "%00"} {
		rec := s.do(t, req{method: http.MethodPost, path: "/jobs/" + id + "/status", body: `{"status":"APPLIED"}`})
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%q: status %d (%s), want 400", id, rec.Code, rec.Body.String())
		}
	}
}

func TestAuth(t *testing.T) {
	s := newServer(t, seeded(t))
	for _, path := range []string{"/auth", "/auth?token=", "/auth?token=wrong", "/auth?token=" + s.token[:63], "/auth?token=" + s.token + "00"} {
		rec := s.do(t, req{path: path, noCookie: true})
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: status %d, want 401", path, rec.Code)
		}
		if len(rec.Result().Cookies()) != 0 {
			t.Errorf("%s: cookie set on failure", path)
		}
	}

	for range 2 {
		rec := s.do(t, req{path: "/auth?token=" + s.token, noCookie: true})
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("status %d, want 303", rec.Code)
		}
		loc := rec.Header().Get("Location")
		if loc != "/" || strings.Contains(loc, s.token) {
			t.Errorf("Location %q", loc)
		}
		cookies := rec.Result().Cookies()
		if len(cookies) != 1 {
			t.Fatalf("%d cookies", len(cookies))
		}
		c := cookies[0]
		if c.Name != "clanker_session" || c.Value != s.session || !c.HttpOnly || c.SameSite != http.SameSiteStrictMode || c.Path != "/" {
			t.Errorf("cookie %+v", c)
		}
		if !c.Expires.IsZero() || c.MaxAge != 0 {
			t.Errorf("cookie should end with the browser session: %+v", c)
		}
		if c.Value == s.token {
			t.Error("the cookie must not be the token")
		}
	}

	rec := s.do(t, req{path: "/", cookie: s.session})
	if rec.Code != http.StatusOK {
		t.Errorf("session cookie from /auth rejected: %d", rec.Code)
	}
}

func TestSecurityHeadersOnEveryResponse(t *testing.T) {
	s := newServer(t, seeded(t))
	wantCSP := "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; frame-ancestors 'none'"
	for _, r := range []req{
		{path: "/"},
		{path: "/rows"},
		{path: "/static/app.css"},
		{path: "/static/js/main.js"},
		{path: "/nope"},
		{path: "/", noCookie: true},
		{path: "/", host: "evil.test"},
		{path: "/auth?token=x", noCookie: true},
		{path: "/auth?token=" + s.token, noCookie: true},
		{method: http.MethodPost, path: someJob, noOrigin: true},
		{method: http.MethodPost, path: someJob, body: `{"status":"APPLIED"}`},
		{method: http.MethodDelete, path: someJob},
	} {
		rec := s.do(t, r)
		h := rec.Header()
		if h.Get("Content-Security-Policy") != wantCSP {
			t.Errorf("%s %s (%d): CSP %q", r.method, r.path, rec.Code, h.Get("Content-Security-Policy"))
		}
		if h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Referrer-Policy") != "no-referrer" {
			t.Errorf("%s %s (%d): headers %v", r.method, r.path, rec.Code, h)
		}
	}
}

func TestOnlyDeclaredMethodsAreServed(t *testing.T) {
	s := newServer(t, seeded(t))
	for _, r := range []req{
		{method: http.MethodPut, path: "/"},
		{method: http.MethodDelete, path: someJob},
		{method: http.MethodGet, path: someJob},
		{method: http.MethodPost, path: "/rows", origin: "http://evil.test"},
	} {
		rec := s.do(t, r)
		if rec.Code != http.StatusMethodNotAllowed && rec.Code != http.StatusForbidden {
			t.Errorf("%s %s: status %d", r.method, r.path, rec.Code)
		}
	}
}

func TestForeignOriginCannotChangeAJob(t *testing.T) {
	ws := seeded(t)
	s := newServer(t, ws)
	before, _, _ := ws.ReadJob("kestrel-backend-engineer")
	rec := s.do(t, req{method: http.MethodPost, path: someJob, body: `{"status":"APPLIED"}`, origin: "http://evil.test"})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status %d", rec.Code)
	}
	after, _, _ := ws.ReadJob("kestrel-backend-engineer")
	if after.Status != before.Status || len(after.History) != len(before.History) {
		t.Error("job changed by a refused request")
	}
	if events, _, _ := ws.ReadEvents(false); len(events) != 0 {
		t.Error("event written by a refused request")
	}
}

func TestAuthNext(t *testing.T) {
	s := newServer(t, seeded(t))
	tests := []struct{ next, want string }{
		{"/jobs/kestrel-backend-engineer/review", "/jobs/kestrel-backend-engineer/review"},
		{"/jobs/a/review", "/jobs/a/review"},
		{"https://example.com", "/"},
		{"//example.com", "/"},
		{"/\\example.com", "/"},
		{"/jobs/../x/review", "/"},
		{"/jobs/BAD ID/review", "/"},
		{"/jobs/Bad_Id/review", "/"},
		{"/jobs/a--b/review", "/"},
		{"/jobs//review", "/"},
		{"/jobs/a/review/", "/"},
		{"/jobs/a/review?x=1", "/"},
		{"/jobs/a/review/cv.html", "/"},
		{"/jobs/a/status", "/"},
		{"/jobs/a/review\n", "/"},
		{"/", "/"},
		{"", "/"},
	}
	for _, tt := range tests {
		t.Run(tt.next, func(t *testing.T) {
			q := url.Values{"token": {s.token}, "next": {tt.next}}
			rec := s.do(t, req{path: "/auth?" + q.Encode(), noCookie: true})
			if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != tt.want {
				t.Errorf("%d %q, want 303 %q", rec.Code, rec.Header().Get("Location"), tt.want)
			}
			if len(rec.Result().Cookies()) != 1 {
				t.Errorf("cookie not set")
			}
		})
	}
	q := url.Values{"token": {"wrong"}, "next": {"/jobs/a/review"}}
	rec := s.do(t, req{path: "/auth?" + q.Encode(), noCookie: true})
	if rec.Code != http.StatusUnauthorized || rec.Header().Get("Location") != "" || len(rec.Result().Cookies()) != 0 {
		t.Errorf("wrong token: %d %v", rec.Code, rec.Header())
	}
}
