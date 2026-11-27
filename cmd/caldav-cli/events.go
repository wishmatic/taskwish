package main

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/wishmatic/caldav-mcp/internal/cli"
)

func newEventsCommand(deps cli.Deps) *cobra.Command {
	var (
		days   int
		asJSON bool
	)

	cmd := &cobra.Command{
		Use:   "events",
		Short: "Print the events already in the cache",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runEvents(cmd.Context(), deps, days, asJSON)
		},
	}

	cmd.Flags().IntVar(&days, "days", 0, "how many days ahead to look; defaults to 14")
	cmd.Flags().BoolVar(&asJSON, "json", false, "print the get_events JSON shape")

	return cmd
}

func runEvents(ctx context.Context, deps cli.Deps, days int, asJSON bool) error {
	cfg, err := deps.LoadConfig()
	if err != nil {
		return err
	}

	cache, err := deps.OpenExistingCache(ctx, cfg.CachePath)
	if err != nil {
		return err
	}

	defer cache.Close()

	from := time.Now()
	to := from.AddDate(0, 0, cli.WindowDays(days))

	events, err := cache.Between(ctx, from, to)
	if err != nil {
		return fmt.Errorf("read the event cache: %w", err)
	}

	if asJSON {
		return cli.WriteJSON(deps.Out, cli.NewEventsOutput(from, to, events))
	}

	return cli.WriteEventLines(deps.Out, events)
}
