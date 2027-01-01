package cmd

import (
	"testing"
)

func TestResolvedVersionUsesInjectedVersion(t *testing.T) {
	orig := Version
	Version = "1.4.0"
	defer func() { Version = orig }()

	if got := ResolvedVersion(); got != "1.4.0" {
		t.Errorf("ResolvedVersion() = %q, want %q", got, "1.4.0")
	}
}

func TestResolvedVersionFallsBackToDefault(t *testing.T) {
	orig := Version
	Version = ""
	defer func() { Version = orig }()

	if got := ResolvedVersion(); got != defaultVersion {
		t.Errorf("ResolvedVersion() = %q, want %q", got, defaultVersion)
	}
}
