package server

import (
	"context"
	"net/http"
)

type hub struct{}

func newHub() *hub { return &hub{} }

func (s *Server) watch(ctx context.Context) error {
	<-ctx.Done()
	return nil
}

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) { notImplemented(w, r) }
