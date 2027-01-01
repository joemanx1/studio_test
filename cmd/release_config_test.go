package cmd

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// These tests guard the release configuration of the CLI: the GoReleaser
// config (.goreleaser.yml) and the GitHub Actions release workflow
// (.github/workflows/release.yml). They read the files so a change to either
// is caught by `go test`.

// repoRoot returns the module root (the folder holding go.mod), walking up
// from the directory of the running test.
func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	for i := 0; i < 10; i++ {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	t.Fatal("no go.mod found above the test package")
	return ""
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(repoRoot(t), name))
	if err != nil {
		t.Fatalf("reading %s: %v", name, err)
	}
	return string(data)
}

// goVersionPattern matches a go directive line and captures its version.
var goVersionPattern = regexp.MustCompile(`(?m)^go\s+([0-9]+(?:\.[0-9]+)+)\s*$`)

func TestGoReleaserConfigExists(t *testing.T) {
	config := readFile(t, ".goreleaser.yml")
	if strings.TrimSpace(config) == "" {
		t.Fatal(".goreleaser.yml is empty")
	}
}

func TestGoReleaserConfigTargetsLinuxAndWindows(t *testing.T) {
	config := readFile(t, ".goreleaser.yml")
	for _, want := range []string{
		"version: 2",
		"goos:",
		"- linux",
		"- windows",
		"goarch:",
		"- amd64",
	} {
		if !strings.Contains(config, want) {
			t.Errorf(".goreleaser.yml missing %q", want)
		}
	}
}

func TestGoReleaserConfigArchivesPerOS(t *testing.T) {
	config := readFile(t, ".goreleaser.yml")
	// Windows archives must be zip, Linux keeps the default tar.gz.
	if !strings.Contains(config, "format_overrides:") {
		t.Error(".goreleaser.yml missing archive format_overrides")
	}
	if !strings.Contains(config, "- zip") {
		t.Error(".goreleaser.yml does not build zip archives (needed for Windows)")
	}
	if !strings.Contains(config, `name_template: "checksums.txt"`) {
		t.Error(".goreleaser.yml does not generate checksums.txt")
	}
}

func TestGoReleaserConfigInjectsVersion(t *testing.T) {
	config := readFile(t, ".goreleaser.yml")
	// The ldflags must set the variable ResolvedVersion() reads.
	if !strings.Contains(config, "cmd.Version=") {
		t.Fatal(".goreleaser.yml does not inject cmd.Version via ldflags")
	}
	if !strings.Contains(config, "{{ .Version }}") {
		t.Error(".goreleaser.yml ldflags does not use the tag version {{ .Version }}")
	}
	if !strings.Contains(config, "main: .") {
		t.Error(".goreleaser.yml build does not use the module root as main")
	}
}

func TestReleaseWorkflowExists(t *testing.T) {
	workflow := readFile(t, filepath.Join(".github", "workflows", "release.yml"))
	if strings.TrimSpace(workflow) == "" {
		t.Fatal("release workflow is empty")
	}
}

func TestReleaseWorkflowRunsOnVersionTags(t *testing.T) {
	workflow := readFile(t, filepath.Join(".github", "workflows", "release.yml"))
	if !strings.Contains(workflow, "tags:") {
		t.Fatal("release workflow is not triggered by tags")
	}
	if !regexp.MustCompile(`(?m)^\s*-\s*"?v\*"?`).MatchString(workflow) {
		t.Errorf("release workflow does not trigger on v* tags:\n%s", workflow)
	}
}

func TestReleaseWorkflowUsesGoReleaser(t *testing.T) {
	workflow := readFile(t, filepath.Join(".github", "workflows", "release.yml"))
	if !strings.Contains(workflow, "goreleaser/goreleaser-action") {
		t.Error("release workflow does not use goreleaser-action")
	}
	if !strings.Contains(workflow, "actions/checkout") {
		t.Error("release workflow does not check the code out")
	}
	if !strings.Contains(workflow, "fetch-depth: 0") {
		t.Error("release workflow does not fetch full git history (needed for the changelog)")
	}
	if !strings.Contains(workflow, "release --clean") {
		t.Error("release workflow does not run 'goreleaser release --clean'")
	}
	if !strings.Contains(workflow, "GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}") {
		t.Error("release workflow does not pass GITHUB_TOKEN to GoReleaser")
	}
}

func TestReleaseWorkflowHasWritePermission(t *testing.T) {
	workflow := readFile(t, filepath.Join(".github", "workflows", "release.yml"))
	if !strings.Contains(workflow, "permissions:") ||
		!strings.Contains(workflow, "contents: write") {
		t.Error("release workflow lacks 'contents: write', needed to publish the release")
	}
}

func TestReleaseWorkflowGoVersionMatchesModule(t *testing.T) {
	workflow := readFile(t, filepath.Join(".github", "workflows", "release.yml"))
	module := readFile(t, "go.mod")

	moduleVersion := goVersionPattern.FindStringSubmatch(module)
	if moduleVersion == nil {
		t.Fatalf("go.mod has no 'go x.y' directive:\n%s", module)
	}
	if !strings.Contains(workflow, "go-version-file: go.mod") {
		t.Errorf("release workflow does not pin Go with go-version-file (module needs go %s)",
			moduleVersion[1])
	}
}

func TestWorkflowFileIsYAMLWithTopLevelKeys(t *testing.T) {
	workflow := readFile(t, filepath.Join(".github", "workflows", "release.yml"))
	for _, want := range []string{"name:", "on:", "jobs:", "steps:"} {
		if !strings.Contains(workflow, want) {
			t.Errorf("release workflow missing top level key %q", want)
		}
	}
}
