// Command studio_test prints "hello world".
package main

import (
	"fmt"
	"os"

	"github.com/joemanx1/studio_test/hello"
)

func main() {
	if _, err := fmt.Fprintln(os.Stdout, hello.Message()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
