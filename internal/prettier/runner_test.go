package prettier

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestResolveIgnorePathUsesRepoIgnoreFirst(t *testing.T) {
	repoDir := t.TempDir()
	workDir := t.TempDir()

	repoIgnore := filepath.Join(repoDir, ".prettierignore")
	if err := os.WriteFile(repoIgnore, []byte("custom/\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got, err := resolveIgnorePath(repoDir, workDir)
	if err != nil {
		t.Fatal(err)
	}
	if got != repoIgnore {
		t.Fatalf("expected %q, got %q", repoIgnore, got)
	}
}

func TestResolveIgnorePathFallsBackToAbsoluteWorkDir(t *testing.T) {
	repoDir := t.TempDir()
	base := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(base); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	got, err := resolveIgnorePath(repoDir, "out")
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(got) {
		t.Fatalf("expected absolute ignore path, got %q", got)
	}
	want := filepath.Join(base, "out", ".prettierignore")
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
	raw, err := os.ReadFile(got)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "node_modules/") {
		t.Fatalf("expected default ignore rules in %s", got)
	}
}

func TestRunCheckPreservesGitignoreAndTargets(t *testing.T) {
	binDir := t.TempDir()
	argsFile := filepath.Join(binDir, "args.txt")
	script := filepath.Join(binDir, "prettier")
	body := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + argsFile + "\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+":"+os.Getenv("PATH"))

	repoDir := t.TempDir()
	gitIgnore := filepath.Join(repoDir, ".gitignore")
	if err := os.WriteFile(gitIgnore, []byte("ignored_dir/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	workDir := t.TempDir()
	var stdout, stderr bytes.Buffer

	if err := Run(context.Background(), repoDir, Options{
		Write:   false,
		WorkDir: workDir,
		Targets: []string{"src/index.ts"},
		Stdout:  &stdout,
		Stderr:  &stderr,
	}); err != nil {
		t.Fatalf("expected check run to succeed: %v", err)
	}

	recorded, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Fields(string(recorded))
	if len(lines) < 8 || lines[0] != "--check" || lines[1] != "--ignore-unknown" || lines[2] != "--no-error-on-unmatched-pattern" {
		t.Fatalf("unexpected prettier args: %v", lines)
	}
	if !slices.Contains(lines, gitIgnore) {
		t.Fatalf("expected .gitignore (%s) in prettier --ignore-path args: %v", gitIgnore, lines)
	}
	if !slices.Contains(lines, filepath.Join(workDir, ".prettierignore")) {
		t.Fatalf("expected fallback .prettierignore in prettier args: %v", lines)
	}
	if lines[len(lines)-1] != "src/index.ts" {
		t.Fatalf("expected target src/index.ts, got %v", lines)
	}
}
