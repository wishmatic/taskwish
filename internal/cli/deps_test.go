package cli

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/wishmatic/caldav-mcp/internal/config"
)

func TestWithDefaults(t *testing.T) {
	t.Run("fills the streams", func(t *testing.T) {
		deps := WithDefaults(Deps{})
		if deps.In == nil || deps.Out == nil || deps.Err == nil {
			t.Fatal("WithDefaults() left a stream nil")
		}
	})
}

func TestLoadConfig(t *testing.T) {
	t.Run("prefers the injected config", func(t *testing.T) {
		want := config.Config{CachePath: filepath.Join(t.TempDir(), "custom.db")}

		got, err := Deps{Config: &want}.LoadConfig()
		if err != nil {
			t.Fatalf("LoadConfig() error: %v", err)
		}

		if got.CachePath != want.CachePath {
			t.Errorf("CachePath = %q, want %q", got.CachePath, want.CachePath)
		}
	})
}

func TestOpenExistingCache(t *testing.T) {
	t.Run("names the missing path", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "missing.db")

		_, err := Deps{}.OpenExistingCache(context.Background(), path)
		if err == nil {
			t.Fatal("OpenExistingCache() error = nil, want the missing file reported")
		}

		if !strings.Contains(err.Error(), "CACHE_PATH") || !strings.Contains(err.Error(), path) {
			t.Errorf("error = %v, want it to name %s and CACHE_PATH", err, path)
		}
	})

	t.Run("uses the injected cache", func(t *testing.T) {
		cache := openCache(t)

		got, err := Deps{Cache: cache}.OpenExistingCache(
			context.Background(), filepath.Join(t.TempDir(), "missing.db"),
		)
		if err != nil {
			t.Fatalf("OpenExistingCache() error: %v", err)
		}

		if got != cache {
			t.Error("OpenExistingCache() did not return the injected cache")
		}
	})
}

func TestServers(t *testing.T) {
	t.Run("rejects an empty spec", func(t *testing.T) {
		if _, err := Servers(config.Config{}); err == nil {
			t.Fatal("Servers() error = nil, want the empty CALDAV_SERVERS reported")
		}
	})
}
