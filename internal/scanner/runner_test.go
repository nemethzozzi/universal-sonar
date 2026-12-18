package scanner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

func TestRunScannerResolvesRelativePathsFromRepoRoot(t *testing.T) {
	repo := t.TempDir()
	appDir := filepath.Join(repo, "app")
	outDir := filepath.Join(repo, "out")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		t.Fatal(err)
	}
	propsFile := filepath.Join(outDir, "sonar-project.properties")
	if err := os.WriteFile(propsFile, []byte("sonar.projectKey=demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	binDir := t.TempDir()
	captureFile := filepath.Join(binDir, "capture.txt")
	fakeScanner := filepath.Join(binDir, "sonar-scanner")
	script := "#!/bin/sh\npwd > " + captureFile + "\nprintf '%s\\n' \"$@\" >> " + captureFile + "\n"
	if err := os.WriteFile(fakeScanner, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+":"+os.Getenv("PATH"))
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(repo); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	cfg := &model.ResolvedConfig{HostURL: "http://localhost:9007", Token: "tok"}
	if _, err := RunScanner(context.Background(), "app", filepath.Join("out", "sonar-project.properties"), "out", cfg, false); err != nil {
		t.Fatalf("RunScanner failed: %v", err)
	}

	raw, err := os.ReadFile(captureFile)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 4 output lines, got %v", lines)
	}
	// Resolve symlinks on macOS/Linux tmp dirs if any; filepath.Abs matches t.Chdir(repo).
	wantApp, _ := filepath.EvalSymlinks(appDir)
	gotPwd, _ := filepath.EvalSymlinks(lines[0])
	if gotPwd != wantApp {
		t.Fatalf("expected cmd.Dir %q, got %q", wantApp, gotPwd)
	}
	if lines[1] != "-Dproject.settings="+propsFile {
		t.Fatalf("expected absolute propsPath %q, got %q", "-Dproject.settings="+propsFile, lines[1])
	}
	if lines[2] != "-Dsonar.projectBaseDir="+appDir {
		t.Fatalf("expected absolute projectBaseDir %q, got %q", "-Dsonar.projectBaseDir="+appDir, lines[2])
	}
	wantWork := filepath.Join(outDir, ".scannerwork")
	if lines[3] != "-Dsonar.working.directory="+wantWork {
		t.Fatalf("expected %q, got %q", "-Dsonar.working.directory="+wantWork, lines[3])
	}
}
