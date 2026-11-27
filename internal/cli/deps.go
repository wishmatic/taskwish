package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/wishmatic/caldav-mcp/internal/caldav"
	"github.com/wishmatic/caldav-mcp/internal/config"
	"github.com/wishmatic/caldav-mcp/internal/store"
)

// Deps carries the process dependencies a command may replace in tests.
type Deps struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer

	Config *config.Config
	Log    *zap.Logger
	Cache  *store.Store
	Syncer *caldav.Syncer
}

func DefaultDeps() Deps {
	return Deps{
		In:  os.Stdin,
		Out: os.Stdout,
		Err: os.Stderr,
	}
}

func WithDefaults(deps Deps) Deps {
	if deps.In == nil {
		deps.In = os.Stdin
	}
	if deps.Out == nil {
		deps.Out = os.Stdout
	}
	if deps.Err == nil {
		deps.Err = os.Stderr
	}

	return deps
}

func (d Deps) LoadConfig() (config.Config, error) {
	if d.Config != nil {
		return *d.Config, nil
	}

	cfg, err := config.Load()
	if err != nil {
		return config.Config{}, err
	}

	if err := cfg.Validate(); err != nil {
		return config.Config{}, err
	}

	return cfg, nil
}

func (d Deps) Logger(cfg config.Config) *zap.Logger {
	if d.Log != nil {
		return d.Log
	}

	return NewLogger(cfg.LogLevel)
}

func (d Deps) OpenCache(ctx context.Context, path string) (*store.Store, error) {
	if d.Cache != nil {
		return d.Cache, nil
	}

	return store.Open(ctx, path)
}

// OpenExistingCache refuses to create a cache, so a typo in CACHE_PATH is
// reported instead of becoming an empty cache that answers nothing.
func (d Deps) OpenExistingCache(ctx context.Context, path string) (*store.Store, error) {
	if d.Cache != nil {
		return d.Cache, nil
	}

	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf(
				"no event cache at %s (CACHE_PATH); run `caldav-cli sync` first", path,
			)
		}

		return nil, fmt.Errorf("check the event cache at %s (CACHE_PATH): %w", path, err)
	}

	return store.Open(ctx, path)
}

func (d Deps) NewSyncer(cfg config.Config, cache *store.Store, log *zap.Logger) (*caldav.Syncer, error) {
	if d.Syncer != nil {
		return d.Syncer, nil
	}

	servers, err := Servers(cfg)
	if err != nil {
		return nil, err
	}

	return caldav.NewSyncer(servers, caldav.NewFetcher(cfg.SyncLookahead(), log), cache, log), nil
}

func Servers(cfg config.Config) ([]caldav.Server, error) {
	servers, err := caldav.ParseServers(cfg.CalDAVServers)
	if err != nil {
		return nil, err
	}

	if len(servers) == 0 {
		return nil, errors.New("CALDAV_SERVERS is empty; expected name=url,name=url")
	}

	return servers, nil
}

func NewLogger(level string) *zap.Logger {
	var lvl zapcore.Level
	if err := lvl.UnmarshalText([]byte(level)); err != nil {
		lvl = zapcore.InfoLevel
	}

	cfg := zap.NewProductionConfig()
	cfg.Level = zap.NewAtomicLevelAt(lvl)

	log, err := cfg.Build()
	if err != nil {
		panic(err)
	}

	return log
}
