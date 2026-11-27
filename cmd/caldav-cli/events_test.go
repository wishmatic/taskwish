package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wishmatic/caldav-mcp/internal/cli"
	"github.com/wishmatic/caldav-mcp/internal/config"
	"github.com/wishmatic/caldav-mcp/internal/store"
)

func TestNewEventsCommand(t *testing.T) {
	t.Run("prints cached events", func(t *testing.T) {
		start := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
		cache := seededCache(t, store.Event{
			Server:      "work",
			Calendar:    "Team",
			UID:         "standup",
			Start:       start,
			End:         start.Add(time.Hour),
			Summary:     "Standup",
			Description: "Daily sync",
		})

		out, _, err := runCommand(t, cli.Deps{Cache: cache}, "events")
		if err != nil {
			t.Fatalf("events error: %v", err)
		}

		for _, want := range []string{
			start.Format("2006-01-02 15:04 UTC"),
			"Standup",
			"(Team@work)",
			"\n    Daily sync\n",
		} {
			if !strings.Contains(out, want) {
				t.Errorf("output = %q, want it to contain %q", out, want)
			}
		}
	})

	t.Run("marks all-day events", func(t *testing.T) {
		day := time.Now().UTC().AddDate(0, 0, 2).Truncate(24 * time.Hour)
		cache := seededCache(t, store.Event{
			Server:   "work",
			Calendar: "Team",
			UID:      "holiday",
			Start:    day,
			End:      day.AddDate(0, 0, 1),
			AllDay:   true,
			Summary:  "Holiday",
		})

		out, _, err := runCommand(t, cli.Deps{Cache: cache}, "events")
		if err != nil {
			t.Fatalf("events error: %v", err)
		}

		if !strings.Contains(out, "[all-day]") || !strings.Contains(out, day.Format("2006-01-02")) {
			t.Errorf("output = %q, want the date and the all-day marker", out)
		}
	})

	windows := []struct {
		name        string
		args        []string
		wantVisible bool
	}{
		{name: "defaults to fourteen days", args: []string{"events"}},
		{name: "honours --days", args: []string{"events", "--days", "30"}, wantVisible: true},
		{name: "falls back to fourteen days for zero", args: []string{"events", "--days", "0"}},
		{name: "falls back to fourteen days for a negative value", args: []string{"events", "--days", "-3"}},
	}

	for _, tt := range windows {
		t.Run(tt.name, func(t *testing.T) {
			far := time.Now().UTC().AddDate(0, 0, 20)
			cache := seededCache(t, store.Event{
				Server:   "work",
				Calendar: "Team",
				UID:      "far",
				Start:    far,
				End:      far.Add(time.Hour),
				Summary:  "Far away",
			})

			out, _, err := runCommand(t, cli.Deps{Cache: cache}, tt.args...)
			if err != nil {
				t.Fatalf("events error: %v", err)
			}

			if tt.wantVisible {
				if !strings.Contains(out, "Far away") {
					t.Errorf("output = %q, want the event inside the window", out)
				}

				return
			}

			if out != "" {
				t.Errorf("output = %q, want nothing outside the window", out)
			}
		})
	}

	t.Run("prints the tool JSON shape", func(t *testing.T) {
		start := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)
		cache := seededCache(t, store.Event{
			Server:      "work",
			Calendar:    "Team",
			UID:         "standup",
			Start:       start,
			End:         start.Add(time.Hour),
			Summary:     "Standup",
			Description: "Daily sync",
		})

		out, _, err := runCommand(t, cli.Deps{Cache: cache}, "events", "--json")
		if err != nil {
			t.Fatalf("events --json error: %v", err)
		}

		var got struct {
			From   string `json:"from"`
			To     string `json:"to"`
			Events []struct {
				ID          string `json:"id"`
				Summary     string `json:"summary"`
				Start       string `json:"start"`
				End         string `json:"end"`
				AllDay      bool   `json:"allDay"`
				Description string `json:"description"`
				Calendar    string `json:"calendar"`
				Server      string `json:"server"`
			} `json:"events"`
		}

		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("decode output %q: %v", out, err)
		}

		from, err := time.Parse(time.RFC3339, got.From)
		if err != nil {
			t.Fatalf("from %q is not RFC 3339: %v", got.From, err)
		}

		to, err := time.Parse(time.RFC3339, got.To)
		if err != nil {
			t.Fatalf("to %q is not RFC 3339: %v", got.To, err)
		}

		if !to.After(from) {
			t.Errorf("window = %s..%s, want to after from", got.From, got.To)
		}

		if len(got.Events) != 1 {
			t.Fatalf("events = %d, want 1", len(got.Events))
		}

		event := got.Events[0]
		if event.ID != "standup" || event.Start != start.Format(time.RFC3339) {
			t.Errorf("event = %+v, want the cached start", event)
		}

		if event.AllDay || event.Calendar != "Team" || event.Server != "work" {
			t.Errorf("event = %+v, want the calendar and server", event)
		}

		if event.Description != "Daily sync" {
			t.Errorf("description = %q, want the cached description", event.Description)
		}
	})

	t.Run("prints nothing for an empty cache", func(t *testing.T) {
		cache := seededCache(t)

		out, _, err := runCommand(t, cli.Deps{Cache: cache}, "events")
		if err != nil {
			t.Fatalf("events error: %v", err)
		}

		if out != "" {
			t.Errorf("output = %q, want nothing", out)
		}
	})

	t.Run("reports a missing cache", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing.db")
		cfg := config.Config{CachePath: path}

		_, _, err := runCommand(t, cli.Deps{Config: &cfg}, "events")
		if err == nil {
			t.Fatal("events error = nil, want the missing cache reported")
		}

		if !strings.Contains(err.Error(), "CACHE_PATH") || !strings.Contains(err.Error(), path) {
			t.Errorf("error = %v, want it to name %s and CACHE_PATH", err, path)
		}

		if _, statErr := os.Stat(path); !errors.Is(statErr, os.ErrNotExist) {
			t.Errorf("events created %s; it must not open a cache that is not there", path)
		}
	})

	t.Run("needs only the cache path", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "caldav.db")
		start := time.Now().UTC().Add(24 * time.Hour).Truncate(time.Second)

		cache, err := store.Open(context.Background(), path)
		if err != nil {
			t.Fatalf("Open() error: %v", err)
		}

		event := store.Event{
			Server:   "work",
			Calendar: "Team",
			UID:      "standup",
			Start:    start,
			End:      start.Add(time.Hour),
			Summary:  "Standup",
		}

		if err := cache.Replace(context.Background(), "work", "Team", []store.Event{event}); err != nil {
			t.Fatalf("Replace() error: %v", err)
		}

		if err := cache.Close(); err != nil {
			t.Fatalf("Close() error: %v", err)
		}

		t.Setenv("CACHE_PATH", path)

		out, _, err := runCommand(t, cli.Deps{}, "events")
		if err != nil {
			t.Fatalf("events error: %v", err)
		}

		if !strings.Contains(out, "Standup") {
			t.Errorf("output = %q, want the cached event", out)
		}
	})

	t.Run("help lists its flags", func(t *testing.T) {
		out, _, err := runCommand(t, cli.Deps{}, "events", "--help")
		if err != nil {
			t.Fatalf("events --help error: %v", err)
		}

		for _, flag := range []string{"--days", "--json"} {
			if !strings.Contains(out, flag) {
				t.Errorf("events --help output does not mention %q:\n%s", flag, out)
			}
		}
	})
}

func seededCache(t *testing.T, events ...store.Event) *store.Store {
	t.Helper()

	cache, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "caldav.db"))
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}

	t.Cleanup(func() { _ = cache.Close() })

	if len(events) > 0 {
		if err := cache.Replace(context.Background(), "work", "Team", events); err != nil {
			t.Fatalf("Replace() error: %v", err)
		}
	}

	return cache
}
