package hello

import "testing"

func TestMessage(t *testing.T) {
	got := Message()
	want := "hello world"
	if got != want {
		t.Errorf("Message() = %q, want %q", got, want)
	}
}

func TestGreet(t *testing.T) {
	got := Greet()
	want := "Greeting: hello world"
	if got != want {
		t.Errorf("Greet() = %q, want %q", got, want)
	}
}
