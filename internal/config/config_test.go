package config

import (
	"strings"
	"testing"
	"time"
)

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr string
	}{
		{name: "accepts the defaults", cfg: Config{}},
		{
			name:    "rejects a negative sync lookahead",
			cfg:     Config{SyncLookaheadDays: -1},
			wantErr: "SYNC_",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() error = %v, want the config accepted", err)
				}

				return
			}

			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Validate() error = %v, want it to name %s", err, tt.wantErr)
			}
		})
	}
}

func TestSyncLookahead(t *testing.T) {
	tests := []struct {
		name string
		days int
		want time.Duration
	}{
		{name: "falls back to sixty days at zero", days: 0, want: 60 * 24 * time.Hour},
		{name: "reads days", days: 30, want: 30 * 24 * time.Hour},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (Config{SyncLookaheadDays: tt.days}).SyncLookahead(); got != tt.want {
				t.Errorf("SyncLookahead() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	t.Run("reads the environment", func(t *testing.T) {
		t.Setenv("LOG_LEVEL", "debug")
		t.Setenv("CALDAV_SERVERS", "personal=https://cal.example.com/dav")
		t.Setenv("CACHE_PATH", "/tmp/caldav.db")
		t.Setenv("SYNC_LOOKAHEAD_DAYS", "30")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() error: %v", err)
		}

		if cfg.LogLevel != "debug" {
			t.Errorf("Load() = %+v, want the configured level", cfg)
		}

		if cfg.CalDAVServers != "personal=https://cal.example.com/dav" || cfg.CachePath != "/tmp/caldav.db" {
			t.Errorf("Load() = %+v, want the configured servers and cache path", cfg)
		}

		if cfg.SyncLookahead() != 30*24*time.Hour {
			t.Errorf("SyncLookahead() = %v, want 720h", cfg.SyncLookahead())
		}
	})

	t.Run("applies the defaults", func(t *testing.T) {
		t.Setenv("LOG_LEVEL", "")
		t.Setenv("CALDAV_SERVERS", "")
		t.Setenv("CACHE_PATH", "")
		t.Setenv("SYNC_LOOKAHEAD_DAYS", "")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() error: %v", err)
		}

		if cfg.LogLevel != "info" || cfg.CalDAVServers != "" {
			t.Errorf("Load() = %+v, want the documented defaults", cfg)
		}

		if cfg.CachePath != "/data/caldav.db" {
			t.Errorf("CachePath = %q, want /data/caldav.db", cfg.CachePath)
		}

		if cfg.SyncLookahead() != 60*24*time.Hour {
			t.Errorf("SyncLookahead() = %v, want 1440h", cfg.SyncLookahead())
		}
	})
}
