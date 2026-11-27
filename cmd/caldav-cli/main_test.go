package main

import (
	"strings"
	"testing"

	"github.com/wishmatic/caldav-mcp/internal/cli"
)

func TestHelpDoesNotRequireConfig(t *testing.T) {
	out, _, err := runCommand(t, cli.Deps{}, "help")
	if err != nil {
		t.Fatalf("Execute() error: %v", err)
	}

	for _, command := range []string{"serve", "sync", "events"} {
		if !strings.Contains(out, command) {
			t.Errorf("help output does not mention %q:\n%s", command, out)
		}
	}
}

func TestHelpForASubcommand(t *testing.T) {
	for _, command := range []string{"serve", "sync", "events"} {
		out, _, err := runCommand(t, cli.Deps{}, command, "--help")
		if err != nil {
			t.Fatalf("%s --help error: %v", command, err)
		}

		if !strings.Contains(out, "caldav-cli "+command) {
			t.Errorf("%s --help output = %q, want the usage", command, out)
		}
	}
}

func TestEventsHelpListsItsFlags(t *testing.T) {
	out, _, err := runCommand(t, cli.Deps{}, "events", "--help")
	if err != nil {
		t.Fatalf("events --help error: %v", err)
	}

	for _, flag := range []string{"--days", "--json"} {
		if !strings.Contains(out, flag) {
			t.Errorf("events --help output does not mention %q:\n%s", flag, out)
		}
	}
}
