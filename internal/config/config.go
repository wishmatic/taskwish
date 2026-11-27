package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

const defaultSyncLookaheadDays = 60

type Config struct {
	LogLevel string `env:"LOG_LEVEL" envDefault:"info"`

	// CalDAVServers is the name=url,name=url list of servers to fetch from.
	CalDAVServers string `env:"CALDAV_SERVERS"`

	CachePath string `env:"CACHE_PATH" envDefault:"/data/caldav.db"`

	// SyncLookaheadDays is how far ahead events are fetched, and so the horizon
	// the events command can answer for.
	SyncLookaheadDays int `env:"SYNC_LOOKAHEAD_DAYS" envDefault:"60"`
}

func Load() (Config, error) {
	_ = godotenv.Load()

	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse environment: %w", err)
	}

	return cfg, nil
}

func (c Config) Validate() error {
	if c.SyncLookaheadDays < 0 {
		return fmt.Errorf("SYNC_LOOKAHEAD_DAYS must not be negative, got %d", c.SyncLookaheadDays)
	}

	return nil
}

// SyncLookahead is how far ahead events are fetched.
func (c Config) SyncLookahead() time.Duration {
	days := c.SyncLookaheadDays
	if days <= 0 {
		days = defaultSyncLookaheadDays
	}

	return time.Duration(days) * 24 * time.Hour
}
