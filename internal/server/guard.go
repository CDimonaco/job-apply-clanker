package server

import (
	"crypto/subtle"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/cdimonaco/job-apply-clanker/internal/job"
)

// reviewNext is the only address /auth may send the person on to.
var reviewNext = regexp.MustCompile(`^/jobs/([^/]+)/review$`)

const (
	sessionCookie = "clanker_session"
	csp           = "default-src 'self'; script-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; connect-src 'self'; frame-ancestors 'none'"
	unauthorized  = "Not authorized. Open the address printed by \"clanker ui\".\n"
)

func (s *Server) hostPort() string { return strconv.Itoa(s.port) }

// hostGuard stops DNS rebinding: only the loopback names with the real port.
func (s *Server) hostGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := strings.ToLower(r.Host)
		if host != "127.0.0.1:"+s.hostPort() && host != "localhost:"+s.hostPort() {
			s.refused(r, "bad host")
			http.Error(w, "bad host", http.StatusBadRequest)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", csp)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// refused logs at debug level; only the path is logged, never the query or headers.
func (s *Server) refused(r *http.Request, reason string) {
	s.log.Debug("request refused", "reason", reason, "method", r.Method, "path", r.URL.Path)
}

func equal(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

func (s *Server) sessionGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(sessionCookie)
		if err != nil || !equal(c.Value, s.session) {
			s.refused(r, "no valid session")
			http.Error(w, unauthorized, http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// originGuard is the CSRF check for writes, next to SameSite=Strict. A write
// without an Origin header is refused.
func (s *Server) originGuard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := strings.ToLower(r.Header.Get("Origin"))
		if origin != "http://127.0.0.1:"+s.hostPort() && origin != "http://localhost:"+s.hostPort() {
			s.refused(r, "bad origin")
			http.Error(w, "bad origin", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleAuth(w http.ResponseWriter, r *http.Request) {
	if !equal(r.URL.Query().Get("token"), s.token) {
		s.refused(r, "bad token")
		http.Error(w, unauthorized, http.StatusUnauthorized)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    s.session,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
	next := "/"
	if m := reviewNext.FindStringSubmatch(r.URL.Query().Get("next")); m != nil && job.ValidID(m[1]) {
		next = m[0]
	}
	http.Redirect(w, r, next, http.StatusSeeOther)
}
