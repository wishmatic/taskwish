package main

import (
	"context"
	"time"

	"github.com/spf13/cobra"

	"github.com/wishmatic/caldav-mcp/internal/cli"
)

// syncTimeout bounds the one-shot `sync` a timer outside the container might
// run, so a scheduled job cannot pile up.
const syncTimeout = 10 * time.Minute

func newSyncCommand(deps cli.Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "sync",
		Short: "Fetch events once and exit",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return syncOnce(cmd.Context(), deps)
		},
	}
}

func syncOnce(parent context.Context, deps cli.Deps) error {
	cfg, err := deps.LoadConfig()
	if err != nil {
		return err
	}

	log := deps.Logger(cfg)

	defer log.Sync()

	cache, err := deps.OpenCache(parent, cfg.CachePath)
	if err != nil {
		return err
	}

	defer cache.Close()

	syncer, err := deps.NewSyncer(cfg, cache, log)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(parent, syncTimeout)
	defer cancel()

	return syncer.Run(ctx)
}
