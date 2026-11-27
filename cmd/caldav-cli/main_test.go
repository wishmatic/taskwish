package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/wishmatic/caldav-mcp/internal/cli"
)

func TestNewRoot(t *testing.T) {
	t.Run("help does not require config", func(t *testing.T) {
		out, _, err := runCommand(t, cli.Deps{}, "help")
		if err != nil {
			t.Fatalf("Execute() error: %v", err)
		}

		for _, command := range []string{"serve", "sync", "events"} {
			if !strings.Contains(out, command) {
				t.Errorf("help output does not mention %q:\n%s", command, out)
			}
		}
	})

	t.Run("help for a subcommand", func(t *testing.T) {
		for _, command := range []string{"serve", "sync", "events"} {
			out, _, err := runCommand(t, cli.Deps{}, command, "--help")
			if err != nil {
				t.Fatalf("%s --help error: %v", command, err)
			}

			if !strings.Contains(out, "caldav-cli "+command) {
				t.Errorf("%s --help output = %q, want the usage", command, out)
			}
		}
	})
}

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
