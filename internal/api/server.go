// Package api serves the Control Room's HTTP endpoints: a small JSON API
// under /api and the built web frontend for everything else.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/ayushkothari27/spire-playground/internal/spire"
)

// Server holds the dependencies the HTTP handlers need.
type Server struct {
	spire   spire.Reader
	timeout time.Duration
	assets  fs.FS
	log     *slog.Logger
}

// NewServer builds a Server.
//
//   - reader is used to query SPIRE.
//   - timeout caps each call to SPIRE.
//   - assets holds the built frontend (index.html and its files).
func NewServer(reader spire.Reader, timeout time.Duration, assets fs.FS, log *slog.Logger) *Server {
	return &Server{spire: reader, timeout: timeout, assets: assets, log: log}
}

// Handler returns the router for all endpoints.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /api/agents", s.handleAgents)
	mux.HandleFunc("GET /api/entries", s.handleEntries)
	mux.Handle("GET /", s.frontend())
	return securityHeaders(mux)
}

// handleHealth reports that the Control Room process is up. It does not
// check SPIRE, so a SPIRE outage shows up in the UI instead of restarting us.
func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleAgents returns every attested agent.
func (s *Server) handleAgents(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), s.timeout)
	defer cancel()

	agents, err := s.spire.ListAgents(ctx)
	if err != nil {
		s.spireError(w, "list agents", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"agents": orEmpty(agents)})
}

// handleEntries returns every registration entry.
func (s *Server) handleEntries(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), s.timeout)
	defer cancel()

	entries, err := s.spire.ListEntries(ctx)
	if err != nil {
		s.spireError(w, "list entries", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"entries": orEmpty(entries)})
}

// spireError logs a failed SPIRE call and returns 502, because the problem
// is in the upstream SPIRE server, not in the request.
func (s *Server) spireError(w http.ResponseWriter, op string, err error) {
	msg := "SPIRE server is unreachable"
	if errors.Is(err, context.DeadlineExceeded) {
		msg = "SPIRE server did not respond in time"
	}
	s.log.Error("spire call failed", "op", op, "err", err)
	writeJSON(w, http.StatusBadGateway, map[string]string{"error": msg})
}

// frontend serves the built web app. Unknown paths fall back to index.html
// so client-side routes work; if the app wasn't built, it says so.
func (s *Server) frontend() http.Handler {
	files := http.FileServerFS(s.assets)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := fs.Stat(s.assets, "index.html"); err != nil {
			http.Error(w, "Frontend not built. Run `make web` (or `make up`) first.", http.StatusServiceUnavailable)
			return
		}
		if r.URL.Path != "/" {
			if _, err := fs.Stat(s.assets, r.URL.Path[1:]); err != nil {
				r.URL.Path = "/"
			}
		}
		files.ServeHTTP(w, r)
	})
}

// securityHeaders adds headers that stop other sites from framing the page
// or the browser from guessing content types.
func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'")
		next.ServeHTTP(w, r)
	})
}

// writeJSON encodes v as the response body with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // the client may have gone away; nothing useful to do
}

// orEmpty turns a nil slice into an empty one so JSON renders [] not null.
func orEmpty[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}
