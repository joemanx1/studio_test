package cmd

import (
	"io"
	"os"
)

// stderr and exit are variables so tests can capture output and avoid exiting.
var (
	stderr io.Writer = os.Stderr
	exit   func(int)  = os.Exit
)
