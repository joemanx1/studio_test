package cmd

import (
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// appName is the name of the CLI as shown in help and version output.
const appName = "mycli"

// NewRootCmd builds the root command of the CLI. Every call returns a fresh
// command tree so tests never share state.
func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   appName,
		Short: "A backend CLI application",
		Long:  appName + " is a command line application built with Cobra.",
	}
	rootCmd.AddCommand(newVersionCmd("0.1.0"))
	rootCmd.SetOut(io.Discard)
	return rootCmd
}

// ExecuteWith runs the given command. On error it writes the message to the
// package stderr stream and exits with status 1.
func ExecuteWith(cmd *cobra.Command) {
	if err := cmd.Execute(); err != nil {
		fmt.Fprintln(stderr, err)
		exit(1)
	}
}

// Execute runs the root command.
func Execute() {
	ExecuteWith(NewRootCmd())
}
