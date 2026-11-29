package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/ayushkothari27/spire-playground/internal/spire"
)

// fakeSpire is an in-memory spire.Reader for tests.
type fakeSpire struct {
	agents  []spire.Agent
	entries []spire.Entry
	err     error
	delay   time.Duration
}

func (f *fakeSpire) ListAgents(ctx context.Context) ([]spire.Agent, error) {
	if err := f.wait(ctx); err != nil {
		return nil, err
	}
	return f.agents, f.err
}

func (f *fakeSpire) ListEntries(ctx context.Context) ([]spire.Entry, error) {
	if err := f.wait(ctx); err != nil {
		return nil, err
	}
	return f.entries, f.err
}

// wait simulates a slow server, honoring cancellation like a real gRPC call.
func (f *fakeSpire) wait(ctx context.Context) error {
	select {
	case <-time.After(f.delay):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func newTestServer(reader spire.Reader, assets fstest.MapFS) http.Handler {
	if assets == nil {
		assets = fstest.MapFS{"index.html": {Data: []byte("<h1>app</h1>")}}
	}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	return NewServer(reader, 50*time.Millisecond, assets, log).Handler()
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func TestEntriesOK(t *testing.T) {
	h := newTestServer(&fakeSpire{entries: []spire.Entry{{ID: "e1", SpiffeID: "spiffe://example.org/client"}}}, nil)

	rec := get(t, h, "/api/entries")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var body struct{ Entries []spire.Entry }
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Entries) != 1 || body.Entries[0].SpiffeID != "spiffe://example.org/client" {
		t.Errorf("entries = %+v", body.Entries)
	}
}

func TestAgentsEmptyListIsArrayNotNull(t *testing.T) {
	h := newTestServer(&fakeSpire{}, nil)

	rec := get(t, h, "/api/agents")

	if got := strings.TrimSpace(rec.Body.String()); got != `{"agents":[]}` {
		t.Errorf("body = %s, want {\"agents\":[]}", got)
	}
}

func TestSpireDownReturns502(t *testing.T) {
	h := newTestServer(&fakeSpire{err: errors.New("connection refused")}, nil)

	rec := get(t, h, "/api/entries")

	if rec.Code != http.StatusBadGateway {
		t.Fatalf("status = %d, want 502", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "connection refused") {
		t.Error("internal error details should not be sent to the browser")
	}
}

func TestSpireTimeoutReturns502WithTimeoutMessage(t *testing.T) {
	h := newTestServer(&fakeSpire{delay: time.Second}, nil)

	rec := get(t, h, "/api/agents")

	if rec.Code != http.StatusBadGateway || !strings.Contains(rec.Body.String(), "did not respond in time") {
		t.Errorf("status = %d, body = %s", rec.Code, rec.Body.String())
	}
}

func TestFrontendFallsBackToIndex(t *testing.T) {
	h := newTestServer(&fakeSpire{}, nil)

	rec := get(t, h, "/some/client/route")

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "<h1>app</h1>") {
		t.Errorf("status = %d, body = %q", rec.Code, rec.Body.String())
	}
}

func TestFrontendNotBuilt(t *testing.T) {
	h := newTestServer(&fakeSpire{}, fstest.MapFS{".gitkeep": {}})

	rec := get(t, h, "/")

	if rec.Code != http.StatusServiceUnavailable || !strings.Contains(rec.Body.String(), "make web") {
		t.Errorf("status = %d, body = %q", rec.Code, rec.Body.String())
	}
}

func TestSecurityHeaders(t *testing.T) {
	rec := get(t, newTestServer(&fakeSpire{}, nil), "/healthz")

	for _, h := range []string{"X-Content-Type-Options", "X-Frame-Options", "Content-Security-Policy"} {
		if rec.Header().Get(h) == "" {
			t.Errorf("missing header %s", h)
		}
	}
}

func TestUnknownMethodRejected(t *testing.T) {
	h := newTestServer(&fakeSpire{}, nil)
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/entries", nil))

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}
