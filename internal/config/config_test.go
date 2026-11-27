package config

import (
	"strings"
	"testing"
	"time"
)

func TestAddr(t *testing.T) {
	t.Run("joins the host and port", func(t *testing.T) {
		cfg := Config{Host: "127.0.0.1", Port: 9000}

		if got := cfg.Addr(); got != "127.0.0.1:9000" {
			t.Errorf("Addr() = %q, want 127.0.0.1:9000", got)
		}
	})
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr string
	}{
		{name: "accepts the lower port bound", cfg: Config{Port: 1}},
		{name: "accepts the upper port bound", cfg: Config{Port: 65535}},
		{name: "rejects port zero", cfg: Config{Port: 0}, wantErr: "PORT"},
		{name: "rejects a negative port", cfg: Config{Port: -1}, wantErr: "PORT"},
		{name: "rejects a port above the bound", cfg: Config{Port: 65536}, wantErr: "PORT"},
		{
			name:    "rejects a negative sync interval",
			cfg:     Config{Port: 8080, SyncIntervalSeconds: -1},
			wantErr: "SYNC_",
		},
		{
			name:    "rejects a negative sync lookahead",
			cfg:     Config{Port: 8080, SyncLookaheadDays: -1},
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

func TestSyncInterval(t *testing.T) {
	tests := []struct {
		name    string
		seconds int
		want    time.Duration
	}{
		{name: "is off at zero", seconds: 0, want: 0},
		{name: "reads seconds", seconds: 120, want: 2 * time.Minute},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (Config{SyncIntervalSeconds: tt.seconds}).SyncInterval(); got != tt.want {
				t.Errorf("SyncInterval() = %v, want %v", got, tt.want)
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
		t.Setenv("HOST", "127.0.0.1")
		t.Setenv("PORT", "9100")
		t.Setenv("LOG_LEVEL", "debug")
		t.Setenv("API_KEY", "secret")
		t.Setenv("CALDAV_SERVERS", "personal=https://cal.example.com/dav")
		t.Setenv("CACHE_PATH", "/tmp/caldav.db")
		t.Setenv("SYNC_INTERVAL_SECONDS", "120")
		t.Setenv("SYNC_LOOKAHEAD_DAYS", "30")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() error: %v", err)
		}

		if cfg.Addr() != "127.0.0.1:9100" {
			t.Errorf("Addr() = %q, want 127.0.0.1:9100", cfg.Addr())
		}

		if cfg.LogLevel != "debug" || cfg.APIKey != "secret" {
			t.Errorf("Load() = %+v, want the configured level and key", cfg)
		}

		if cfg.CalDAVServers != "personal=https://cal.example.com/dav" || cfg.CachePath != "/tmp/caldav.db" {
			t.Errorf("Load() = %+v, want the configured servers and cache path", cfg)
		}

		if cfg.SyncInterval() != 2*time.Minute {
			t.Errorf("SyncInterval() = %v, want 2m", cfg.SyncInterval())
		}

		if cfg.SyncLookahead() != 30*24*time.Hour {
			t.Errorf("SyncLookahead() = %v, want 720h", cfg.SyncLookahead())
		}
	})

	t.Run("applies the defaults", func(t *testing.T) {
		t.Setenv("HOST", "")
		t.Setenv("PORT", "")
		t.Setenv("LOG_LEVEL", "")
		t.Setenv("API_KEY", "")
		t.Setenv("CALDAV_SERVERS", "")
		t.Setenv("CACHE_PATH", "")
		t.Setenv("SYNC_INTERVAL_SECONDS", "")
		t.Setenv("SYNC_LOOKAHEAD_DAYS", "")

		cfg, err := Load()
		if err != nil {
			t.Fatalf("Load() error: %v", err)
		}

		if cfg.Host != "0.0.0.0" || cfg.Port != 8080 || cfg.LogLevel != "info" || cfg.APIKey != "" {
			t.Errorf("Load() = %+v, want the documented defaults", cfg)
		}

		if cfg.CachePath != "/data/caldav.db" {
			t.Errorf("CachePath = %q, want /data/caldav.db", cfg.CachePath)
		}

		if cfg.SyncInterval() != time.Hour {
			t.Errorf("SyncInterval() = %v, want 1h", cfg.SyncInterval())
		}

		if cfg.SyncLookahead() != 60*24*time.Hour {
			t.Errorf("SyncLookahead() = %v, want 1440h", cfg.SyncLookahead())
		}
	})

	t.Run("rejects a non-numeric port", func(t *testing.T) {
		t.Setenv("PORT", "http")

		if _, err := Load(); err == nil {
			t.Fatal("Load() error = nil, want the malformed port rejected")
		}
	})
}
