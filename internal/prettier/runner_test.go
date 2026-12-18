package prettier

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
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

func TestResolveIgnorePathFallsBackToWorkDir(t *testing.T) {
	repoDir := t.TempDir()
	workDir := t.TempDir()

	got, err := resolveIgnorePath(repoDir, workDir)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(workDir, ".prettierignore")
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

func TestRunCheckAndWriteWithFakePrettier(t *testing.T) {
	binDir := t.TempDir()
	argsFile := filepath.Join(binDir, "args.txt")
	script := filepath.Join(binDir, "prettier")
	body := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + argsFile + "\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+":"+os.Getenv("PATH"))

	repoDir := t.TempDir()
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
	if len(lines) < 5 || lines[0] != "--check" || lines[1] != "--no-error-on-unmatched-pattern" {
		t.Fatalf("unexpected prettier args: %v", lines)
	}
	if lines[len(lines)-1] != "src/index.ts" {
		t.Fatalf("expected target src/index.ts, got %v", lines)
	}
}

