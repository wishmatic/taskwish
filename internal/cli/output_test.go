package cli

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wishmatic/caldav-mcp/internal/store"
)

func TestWindowDays(t *testing.T) {
	tests := []struct {
		name string
		in   int
		want int
	}{
		{name: "defaults zero to fourteen", in: 0, want: 14},
		{name: "defaults a negative value to fourteen", in: -1, want: 14},
		{name: "keeps a positive value", in: 30, want: 30},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := WindowDays(tt.in); got != tt.want {
				t.Errorf("WindowDays(%d) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestNewEventsOutput(t *testing.T) {
	t.Run("mirrors the cached events", func(t *testing.T) {
		start := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
		from := start.Add(-time.Hour)
		to := start.Add(24 * time.Hour)

		output := NewEventsOutput(from, to, []store.Event{{
			Server:      "work",
			Calendar:    "Team",
			UID:         "standup",
			Recurrence:  start.Format(time.RFC3339),
			Start:       start,
			End:         start.Add(30 * time.Minute),
			Summary:     "Standup",
			Description: "Daily sync",
			Location:    "Room 1",
		}})

		if output.From != from.Format(time.RFC3339) || output.To != to.Format(time.RFC3339) {
			t.Errorf("window = %s..%s, want RFC 3339 UTC", output.From, output.To)
		}

		if len(output.Events) != 1 {
			t.Fatalf("events = %d, want 1", len(output.Events))
		}

		event := output.Events[0]
		if event.ID != "standup" || event.Start != start.Format(time.RFC3339) {
			t.Errorf("event = %+v, want the cached fields", event)
		}

		if event.Calendar != "Team" || event.Server != "work" || event.Description != "Daily sync" {
			t.Errorf("event = %+v, want the calendar, server and description", event)
		}
	})
}

func TestWriteEventLines(t *testing.T) {
	t.Run("prints timed events", func(t *testing.T) {
		start := time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)
		event := store.Event{
			Server:      "work",
			Calendar:    "Team",
			Start:       start,
			End:         start.Add(time.Hour),
			Summary:     "Standup",
			Description: "Daily sync",
		}

		out := &bytes.Buffer{}
		if err := WriteEventLines(out, []store.Event{event}); err != nil {
			t.Fatalf("WriteEventLines() error: %v", err)
		}

		got := out.String()

		for _, want := range []string{
			"2026-03-02 09:00 UTC",
			"2026-03-02 10:00 UTC",
			"Standup",
			"(Team@work)",
			"\n    Daily sync\n",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("output = %q, want it to contain %q", got, want)
			}
		}

		if strings.Contains(got, "[all-day]") {
			t.Errorf("output = %q, want no all-day marker on a timed event", got)
		}
	})

	t.Run("marks all-day events by date", func(t *testing.T) {
		day := time.Date(2026, 3, 2, 0, 0, 0, 0, time.UTC)
		event := store.Event{
			Server:   "work",
			Calendar: "Team",
			Start:    day,
			End:      day.AddDate(0, 0, 1),
			AllDay:   true,
			Summary:  "Holiday",
		}

		out := &bytes.Buffer{}
		if err := WriteEventLines(out, []store.Event{event}); err != nil {
			t.Fatalf("WriteEventLines() error: %v", err)
		}

		got := out.String()

		if !strings.Contains(got, "2026-03-02") || !strings.Contains(got, "2026-03-03") {
			t.Errorf("output = %q, want the dates", got)
		}

		if !strings.Contains(got, "[all-day]") {
			t.Errorf("output = %q, want the all-day marker", got)
		}

		if strings.Contains(got, "UTC") {
			t.Errorf("output = %q, want dates only for an all-day event", got)
		}
	})

	t.Run("prints nothing for no events", func(t *testing.T) {
		out := &bytes.Buffer{}
		if err := WriteEventLines(out, nil); err != nil {
			t.Fatalf("WriteEventLines() error: %v", err)
		}

		if out.Len() != 0 {
			t.Errorf("output = %q, want nothing", out)
		}
	})
}

func openCache(t *testing.T) *store.Store {
	t.Helper()

	cache, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "caldav.db"))
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}

	t.Cleanup(func() { _ = cache.Close() })

	return cache
}
