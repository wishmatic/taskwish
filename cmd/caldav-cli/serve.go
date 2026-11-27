package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"go.uber.org/zap"

	"github.com/wishmatic/caldav-mcp/internal/caldav"
	"github.com/wishmatic/caldav-mcp/internal/cli"
	"github.com/wishmatic/caldav-mcp/internal/config"
	"github.com/wishmatic/caldav-mcp/internal/server"
	"github.com/wishmatic/caldav-mcp/internal/store"
)

const (
	shutdownTimeout = 15 * time.Second

	// firstFetchTimeout bounds the fetch a cold start makes before it serves,
	// so an unreachable server delays the port opening but never wedges it.
	firstFetchTimeout = 2 * time.Minute
)

func newServeCommand(deps cli.Deps) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Run the MCP server",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return serve(cmd.Context(), deps)
		},
	}
}

func serve(parent context.Context, deps cli.Deps) error {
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

	srv, err := server.New(cfg, log, cache)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(parent, os.Interrupt, syscall.SIGTERM)
	defer stop()

	startFetching(ctx, cfg, syncer, cache, log)

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Run()
	}()

	select {
	case err := <-errCh:
		if err != nil {
			return err
		}
	case <-ctx.Done():
		log.Info("shutdown signal received")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, context.DeadlineExceeded) {
			log.Error("graceful shutdown failed", zap.Error(err))
		}
	}

	log.Info("server stopped")

	return nil
}

// startFetching makes the first fetch and starts the ones that follow it.
//
// An empty cache is filled before anything is served, because until events land
// there is nothing to answer with, and a client asking in the meantime would be
// told the calendar is empty. A cache that already holds events is refreshed in
// the background instead, so a restart is never held up by a slow CalDAV
// server.
func startFetching(ctx context.Context, cfg config.Config, syncer *caldav.Syncer, cache *store.Store, log *zap.Logger) {
	empty, err := cache.Empty(ctx)
	if err != nil {
		log.Warn("could not tell whether the cache is empty; fetching before serving", zap.Error(err))

		empty = true
	}

	interval := cfg.SyncInterval()

	switch {
	case empty:
		log.Info("the cache is empty, fetching before serving")

		firstCtx, cancel := context.WithTimeout(ctx, firstFetchTimeout)
		defer cancel()

		if err := syncer.Run(firstCtx); err != nil {
			log.Error("the first fetch failed; the cache stays empty until the next one", zap.Error(err))
		}
	case interval > 0:
		// A restart should not wait for the interval to refresh what it holds.
		go func() {
			if err := syncer.Run(ctx); err != nil {
				log.Error("sync failed", zap.Error(err))
			}
		}()
	}

	if interval == 0 {
		log.Info("periodic fetch disabled; run `caldav-cli sync` to fill the cache")

		return
	}

	log.Info("fetching events", zap.Duration("interval", interval))

	go func() {
		if err := syncer.Loop(ctx, interval); err != nil {
			log.Error("fetch stopped", zap.Error(err))
		}
	}()
}
