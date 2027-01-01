package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// Version is the release version of the CLI. It is overridden at build time
// with -ldflags "-X example.com/mycli/cmd.Version=1.2.3" (the release
// workflow does this through .goreleaser.yml). When it is left empty the CLI
// reports the fallback version below.
var Version = ""

// defaultVersion is reported when no version was injected at build time.
const defaultVersion = "0.1.0"

// ResolvedVersion returns the version injected at build time, or
// defaultVersion when none was set.
func ResolvedVersion() string {
	if Version == "" {
		return defaultVersion
	}
	return Version
}

// newVersionCmd returns the "version" command printing the resolved version.
func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version of the CLI app",
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "%s version %s\n", appName, ResolvedVersion())
		},
	}
}
