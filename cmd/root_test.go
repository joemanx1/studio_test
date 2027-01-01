package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewRootCmdFields(t *testing.T) {
	root := NewRootCmd()
	if root.Use != appName {
		t.Errorf("Use = %q, want %q", root.Use, appName)
	}
	if root.Short == "" || root.Long == "" {
		t.Errorf("expected non-empty Short and Long, got %q / %q", root.Short, root.Long)
	}
}

func TestNewRootCmdRegistersVersion(t *testing.T) {
	root := NewRootCmd()
	var found bool
	for _, c := range root.Commands() {
		if c.Name() == "version" {
			found = true
		}
	}
	if !found {
		t.Fatal("root command does not have a version subcommand")
	}
}

func TestRootHelpOutput(t *testing.T) {
	root := NewRootCmd()
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs([]string{"--help"})

	if err := root.Execute(); err != nil {
		t.Fatalf("help command failed: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"Usage:", "command line application built with Cobra", "version"} {
		if !strings.Contains(out, want) {
			t.Errorf("help output missing %q:\n%s", want, out)
		}
	}
}

func TestRootUnknownCommand(t *testing.T) {
	root := NewRootCmd()
	root.SetOut(&bytes.Buffer{})
	root.SetErr(&bytes.Buffer{})
	root.SetArgs([]string{"nope"})

	if err := root.Execute(); err == nil {
		t.Fatal("expected an error for an unknown command, got nil")
	}
}

func TestExecuteWritesErrorAndExits(t *testing.T) {
	origExit, origStderr := exit, stderr
	var (
		code int
		out  bytes.Buffer
	)
	exit = func(c int) { code = c }
	stderr = &out
	defer func() { exit, stderr = origExit, origStderr }()

	root := NewRootCmd()
	root.SetArgs([]string{"nope"})
	ExecuteWith(root)

	if code != 1 {
		t.Errorf("exit code = %d, want 1", code)
	}
	if !strings.Contains(out.String(), "nope") {
		t.Errorf("stderr missing command name, got %q", out.String())
	}
}
