package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewVersionCmdPrintsVersion(t *testing.T) {
	orig := Version
	Version = "1.2.3"
	defer func() { Version = orig }()

	cmd := newVersionCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("version command failed: %v", err)
	}
	got := buf.String()
	want := appName + " version 1.2.3\n"
	if got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestVersionCmdThroughRoot(t *testing.T) {
	orig := Version
	Version = ""
	defer func() { Version = orig }()

	root := NewRootCmd()
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs([]string{"version"})

	if err := root.Execute(); err != nil {
		t.Fatalf("root version failed: %v", err)
	}
	if !strings.Contains(buf.String(), "version "+defaultVersion) {
		t.Errorf("expected default version %q in output, got %q", defaultVersion, buf.String())
	}
}

func TestVersionCmdIgnoresExtraArgs(t *testing.T) {
	orig := Version
	Version = "0.1.0"
	defer func() { Version = orig }()

	cmd := newVersionCmd()
	var buf bytes.Buffer
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"extra"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("version command failed: %v", err)
	}
	if !strings.Contains(buf.String(), "0.1.0") {
		t.Errorf("expected version output, got %q", buf.String())
	}
}
