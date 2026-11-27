package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/wishmatic/caldav-mcp/internal/cli"
)

func main() {
	if err := newRoot(cli.DefaultDeps()).Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func newRoot(deps cli.Deps) *cobra.Command {
	deps = cli.WithDefaults(deps)

	root := &cobra.Command{
		Use:           "caldav-cli",
		Short:         "Use CalDAV from the command line",
		Long:          "Run the MCP server, refresh the event cache, and read the cached events.",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.SetIn(deps.In)
	root.SetOut(deps.Out)
	root.SetErr(deps.Err)

	root.AddCommand(
		newServeCommand(deps),
		newSyncCommand(deps),
		newEventsCommand(deps),
	)

	return root
}
