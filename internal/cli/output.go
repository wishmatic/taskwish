package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/wishmatic/caldav-mcp/internal/store"
)

const (
	defaultDurationDays = 14

	timedLayout = "2006-01-02 15:04 MST"
	dateLayout  = "2006-01-02"
)

func WindowDays(days int) int {
	if days <= 0 {
		return defaultDurationDays
	}

	return days
}

// EventsOutput is the get_events result the MCP tool returns.
type EventsOutput struct {
	From   string        `json:"from"`
	To     string        `json:"to"`
	Events []EventOutput `json:"events"`
}

type EventOutput struct {
	ID          string `json:"id"`
	Summary     string `json:"summary"`
	Start       string `json:"start"`
	End         string `json:"end"`
	AllDay      bool   `json:"allDay"`
	Location    string `json:"location,omitempty"`
	Description string `json:"description,omitempty"`
	Calendar    string `json:"calendar"`
	Server      string `json:"server"`
	Recurrence  string `json:"recurrence,omitempty"`
}

func NewEventsOutput(from, to time.Time, events []store.Event) EventsOutput {
	output := EventsOutput{
		From:   from.UTC().Format(time.RFC3339),
		To:     to.UTC().Format(time.RFC3339),
		Events: make([]EventOutput, 0, len(events)),
	}

	for _, cached := range events {
		output.Events = append(output.Events, EventOutput{
			ID:          cached.UID,
			Summary:     cached.Summary,
			Start:       cached.Start.UTC().Format(time.RFC3339),
			End:         cached.End.UTC().Format(time.RFC3339),
			AllDay:      cached.AllDay,
			Location:    cached.Location,
			Description: cached.Description,
			Calendar:    cached.Calendar,
			Server:      cached.Server,
			Recurrence:  cached.Recurrence,
		})
	}

	return output
}

func WriteJSON(w io.Writer, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("encode JSON: %w", err)
	}

	if _, err := fmt.Fprintln(w, string(data)); err != nil {
		return fmt.Errorf("write JSON: %w", err)
	}

	return nil
}

func WriteEventLines(w io.Writer, events []store.Event) error {
	for _, event := range events {
		if err := writeEventLine(w, event); err != nil {
			return err
		}
	}

	return nil
}

func writeEventLine(w io.Writer, event store.Event) error {
	line := fmt.Sprintf("%s  %s  %s  (%s@%s)",
		formatStart(event), formatEnd(event), event.Summary, event.Calendar, event.Server,
	)

	if event.AllDay {
		line += "  [all-day]"
	}

	if _, err := fmt.Fprintln(w, line); err != nil {
		return fmt.Errorf("write event: %w", err)
	}

	if event.Description != "" {
		for _, line := range strings.Split(event.Description, "\n") {
			if _, err := fmt.Fprintf(w, "    %s\n", line); err != nil {
				return fmt.Errorf("write event: %w", err)
			}
		}
	}

	return nil
}

func formatStart(event store.Event) string {
	if event.AllDay {
		return event.Start.Format(dateLayout)
	}

	return event.Start.Format(timedLayout)
}

func formatEnd(event store.Event) string {
	if event.AllDay {
		return event.End.Format(dateLayout)
	}

	return event.End.Format(timedLayout)
}
