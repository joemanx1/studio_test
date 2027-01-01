package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// newVersionCmd returns the "version" command printing v, which can be
// overridden at build time with -ldflags "-X example.com/mycli/cmd.Version=1.2.3".
func newVersionCmd(v string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print the version of the CLI app",
		Run: func(cmd *cobra.Command, _ []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "%s version %s\n", appName, v)
		},
	}
}
