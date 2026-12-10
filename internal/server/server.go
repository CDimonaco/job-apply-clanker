// Package server is the local web UI: a loopback HTTP server guarded by a
// session cookie, Host and Origin checks.
package server

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/cdimonaco/job-apply-clanker/internal/workspace"
)

const shutdownGrace = 5 * time.Second

type Options struct {
	Workspace *workspace.Workspace
	// Port is the loopback port to listen on; 0 picks a free one.
	Port int
	Log  *slog.Logger
	Now  func() time.Time
}

type Server struct {
	ws    *workspace.Workspace
	log   *slog.Logger
	now   func() time.Time
	tmpl  *template.Template
	ln    net.Listener
	port  int
	token string
	// session is the cookie value; it never leaves memory except in the cookie.
	session string
	hub     *hub
	watcher *fsnotify.Watcher
	// coalesce and heartbeat are fields so tests can shorten them.
	coalesce      time.Duration
	heartbeat     time.Duration
	listenerEvery time.Duration
	// listenerText is the last listener line the stream announced.
	listenerText string
	static       http.Handler
	handler      http.Handler
	done         chan struct{}
}

// New binds 127.0.0.1 and builds the router. The listener is open when it
// returns, so Port is final; call Run to serve or Close to give it up.
func New(opts Options) (*Server, error) {
	tmpl, err := parseTemplates()
	if err != nil {
		return nil, err
	}
	static, err := staticHandler()
	if err != nil {
		return nil, err
	}
	token, err := randomHex(32)
	if err != nil {
		return nil, err
	}
	session, err := randomHex(32)
	if err != nil {
		return nil, err
	}
	ln, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(opts.Port)))
	if err != nil {
		return nil, fmt.Errorf("cannot listen on port %d: %w", opts.Port, err)
	}
	watcher, err := newWatcher(opts.Workspace)
	if err != nil {
		_ = ln.Close()
		return nil, fmt.Errorf("cannot watch the jobs folder: %w", err)
	}
	s := &Server{
		ws:            opts.Workspace,
		log:           opts.Log,
		now:           opts.Now,
		tmpl:          tmpl,
		ln:            ln,
		port:          ln.Addr().(*net.TCPAddr).Port,
		token:         token,
		session:       session,
		hub:           newHub(),
		watcher:       watcher,
		coalesce:      coalesceWindow,
		heartbeat:     heartbeatEvery,
		listenerEvery: listenerEvery,
		static:        static,
		done:          make(chan struct{}),
	}
	s.listenerText = s.listener().Text
	s.handler = s.routes()
	return s, nil
}

func randomHex(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (s *Server) Port() int { return s.port }

// Token is the secret the authorization address carries.
func (s *Server) Token() string { return s.token }

// Handler is the router; tests drive it without a network.
func (s *Server) Handler() http.Handler { return s.handler }

// Close releases the listener of a server that never ran.
func (s *Server) Close() error {
	_ = s.watcher.Close()
	return s.ln.Close()
}

func (s *Server) routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer, securityHeaders, s.hostGuard)
	r.Get("/auth", s.handleAuth)
	r.Group(func(r chi.Router) {
		r.Use(s.sessionGuard)
		r.Get("/", s.handlePage)
		r.Get("/rows", s.handleRows)
		r.Get("/jobs/{id}", s.handleJob)
		r.Get("/jobs/{id}/view", s.handleJobView)
		r.Get("/jobs/{id}/review", s.handleReview)
		r.Get("/jobs/{id}/review/cv.html", s.handleReviewCV)
		r.Get("/cv", s.handleCV)
		r.Get("/listener", s.handleListener)
		r.Get("/stream", s.handleStream)
		r.Method(http.MethodGet, "/static/*", s.static)
		r.With(s.originGuard).Post("/jobs/{id}/status", s.handleStatus)
		r.With(s.originGuard).Post("/jobs/{id}/review", s.handleDecision)
		r.With(s.originGuard).Post("/jobs/{id}/apply", s.handleApply)
		r.With(s.originGuard).Post("/jobs/{id}/apply/withdraw", s.handleWithdraw)
		r.With(s.originGuard).Post("/cv", s.handleCVUpload)
	})
	return r
}

// Run serves until ctx ends, then shuts down within a short grace period.
func (s *Server) Run(ctx context.Context) error {
	srv := &http.Server{
		Handler:           s.handler,
		ReadHeaderTimeout: 10 * time.Second,
		ErrorLog:          slog.NewLogLogger(s.log.Handler(), slog.LevelWarn),
	}
	srv.RegisterOnShutdown(func() { close(s.done) })

	watchCtx, stopWatch := context.WithCancel(ctx)
	defer stopWatch()
	watchErr := make(chan error, 1)
	go func() {
		if err := s.watch(watchCtx); err != nil {
			watchErr <- err
		}
	}()

	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(s.ln) }()
	s.log.Info("ui server started", "port", s.port)

	select {
	case err := <-errc:
		return err
	case err := <-watchErr:
		_ = srv.Close()
		return err
	case <-ctx.Done():
	}
	shutCtx, cancel := context.WithTimeout(context.Background(), shutdownGrace)
	defer cancel()
	err := srv.Shutdown(shutCtx)
	if errors.Is(err, context.DeadlineExceeded) {
		err = srv.Close()
	}
	s.log.Info("ui server stopped")
	return err
}
