// Package hello returns a simple greeting.
package hello

import "fmt"

// Message returns the greeting message "hello world".
func Message() string {
	return "hello world"
}

// Greet returns the greeting message prefixed by "Greeting: ".
func Greet() string {
	return fmt.Sprintf("Greeting: %s", Message())
}
