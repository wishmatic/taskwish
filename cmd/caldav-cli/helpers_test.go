package main

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/wishmatic/caldav-mcp/internal/cli"
	"github.com/wishmatic/caldav-mcp/internal/store"
)

func runCommand(t *testing.T, deps cli.Deps, args ...string) (string, string, error) {
	t.Helper()

	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	deps.Out = out
	deps.Err = errOut

	command := newRoot(deps)
	command.SetArgs(args)

	err := command.Execute()

	return out.String(), errOut.String(), err
}

func seededCache(t *testing.T, events ...store.Event) *store.Store {
	t.Helper()

	cache, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "caldav.db"))
	if err != nil {
		t.Fatalf("Open() error: %v", err)
	}

	t.Cleanup(func() { _ = cache.Close() })

	if len(events) > 0 {
		if err := cache.Replace(context.Background(), "work", "Team", events); err != nil {
			t.Fatalf("Replace() error: %v", err)
		}
	}

	return cache
}
