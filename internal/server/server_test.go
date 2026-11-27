package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"

	"github.com/wishmatic/caldav-mcp/internal/auth"
	"github.com/wishmatic/caldav-mcp/internal/config"
	"github.com/wishmatic/caldav-mcp/internal/store"
)

// stubEvents stands in for the cache; these tests are about the transport.
type stubEvents struct {
	events []store.Event
	err    error
}

func (s stubEvents) Between(context.Context, time.Time, time.Time) ([]store.Event, error) {
	return s.events, s.err
}

func newServer(t *testing.T, events stubEvents) *Server {
	t.Helper()

	srv, err := New(config.Config{Port: 8080, APIKey: "server-key"}, zap.NewNop(), events)
	if err != nil {
		t.Fatalf("New() error: %v", err)
	}

	return srv
}

type bearerRoundTripper struct {
	token string
	base  http.RoundTripper
}

func (t bearerRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.Header.Set("Authorization", "Bearer "+t.token)

	return t.base.RoundTrip(clone)
}

func TestNew(t *testing.T) {
	t.Run("requires an API key", func(t *testing.T) {
		_, err := New(config.Config{Port: 8080}, zap.NewNop(), stubEvents{})
		if !errors.Is(err, auth.ErrNoAPIKey) {
			t.Errorf("New() error = %v, want auth.ErrNoAPIKey", err)
		}
	})

	t.Run("rejects an invalid port", func(t *testing.T) {
		_, err := New(config.Config{APIKey: "server-key"}, zap.NewNop(), stubEvents{})
		if err == nil || !strings.Contains(err.Error(), "PORT") {
			t.Errorf("New() error = %v, want it to name PORT", err)
		}
	})

	authHeaders := []struct {
		name             string
		header           string
		wantUnauthorized bool
	}{
		{name: "rejects a missing header", wantUnauthorized: true},
		{name: "rejects a wrong token", header: "Bearer nope", wantUnauthorized: true},
		{name: "rejects a wrong scheme", header: "Basic server-key", wantUnauthorized: true},
		{name: "accepts the configured token", header: "Bearer server-key"},
	}

	for _, tt := range authHeaders {
		t.Run(tt.name, func(t *testing.T) {
			srv := newServer(t, stubEvents{})

			req := httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader("{}"))
			if tt.header != "" {
				req.Header.Set("Authorization", tt.header)
			}

			rec := httptest.NewRecorder()
			srv.router.ServeHTTP(rec, req)

			if tt.wantUnauthorized {
				if rec.Code != http.StatusUnauthorized {
					t.Errorf("status = %d, want 401", rec.Code)
				}

				return
			}

			if rec.Code == http.StatusUnauthorized {
				t.Error("status = 401, want the request to reach the MCP handler")
			}
		})
	}

	t.Run("serves healthz", func(t *testing.T) {
		srv := newServer(t, stubEvents{})

		rec := httptest.NewRecorder()
		srv.router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 without a bearer token", rec.Code)
		}

		if rec.Body.String() != "ok" {
			t.Errorf("body = %q, want ok", rec.Body.String())
		}
	})

	t.Run("lists the get_events tool over HTTP", func(t *testing.T) {
		srv := newServer(t, stubEvents{})

		api := httptest.NewServer(srv.router)
		t.Cleanup(api.Close)

		session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "v0"}, nil).Connect(
			context.Background(),
			&mcp.StreamableClientTransport{
				Endpoint: api.URL + "/mcp",
				HTTPClient: &http.Client{Transport: bearerRoundTripper{
					token: "server-key",
					base:  http.DefaultTransport,
				}},
				DisableStandaloneSSE: true,
			},
			nil,
		)
		if err != nil {
			t.Fatalf("Connect() error: %v", err)
		}

		t.Cleanup(func() { _ = session.Close() })

		tools, err := session.ListTools(context.Background(), nil)
		if err != nil {
			t.Fatalf("ListTools() error: %v", err)
		}

		if len(tools.Tools) != 1 || tools.Tools[0].Name != "get_events" {
			t.Errorf("tools = %v, want just get_events", tools.Tools)
		}
	})
}

func TestShutdown(t *testing.T) {
	t.Run("shuts down cleanly", func(t *testing.T) {
		srv := newServer(t, stubEvents{})

		if err := srv.Shutdown(context.Background()); err != nil {
			t.Fatalf("Shutdown() error: %v", err)
		}
	})
}
