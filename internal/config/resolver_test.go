package config

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

func TestResolvePrecedence(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "sonar-project.properties"), []byte("sonar.projectKey=from-props\nsonar.sources=legacy-src\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".universal-sonar.yaml"), []byte("sonar:\n  project_key: from-yaml\nsources:\n  - yaml-src\nprettier: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	tokenFile := filepath.Join(dir, "token")
	if err := os.WriteFile(tokenFile, []byte("secret-from-file\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	rep := &model.DetectionReport{
		Project: "auto",
		Sources: []string{"auto-src"},
	}

	// Explicit ProjectKey overrides .universal-sonar.yaml, while YAML sources override sonar-project.properties.
	cfg, err := Resolve(dir, rep, Options{
		ProjectKey: "from-env",
		HostURL:    "http://localhost:9007/",
		TokenFile:  tokenFile,
		Mode:       model.ModeAuto,
		AutoDetect: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Prettier {
		t.Fatalf("expected prettier enabled from .universal-sonar.yaml")
	}
	disabled := false
	cfgOverride, err := Resolve(dir, rep, Options{
		Mode:     model.ModeAuto,
		Prettier: &disabled,
	})
	if err != nil {
		t.Fatal(err)
	}
	if cfgOverride.Prettier {
		t.Fatalf("expected explicit Prettier=false option to override .universal-sonar.yaml")
	}
	if cfg.ProjectKey != "from-env" {
		t.Fatalf("expected from-env, got %s", cfg.ProjectKey)
	}
	if len(cfg.Sources) != 1 || cfg.Sources[0] != "yaml-src" {
		t.Fatalf("expected yaml-src, got %v", cfg.Sources)
	}
	if cfg.Token != "secret-from-file" {
		t.Fatalf("expected token from file")
	}
	if cfg.HostURL != "http://localhost:9007" {
		t.Fatalf("expected trailing slash trimmed, got %s", cfg.HostURL)
	}
}

func TestValidateGuidedConflictAndDryRun(t *testing.T) {
	cfg := &model.ResolvedConfig{
		ProjectKey: "demo",
		Sources:    []string{"src"},
		Mode:       model.ModeGuided,
	}
	rep := &model.DetectionReport{HasConflicts: true, Type: "Web Application"}
	if err := Validate(cfg, rep, true); err == nil {
		t.Fatalf("expected guided mode error on conflict")
	}

	cfg.Mode = model.ModeAuto
	if err := Validate(cfg, rep, true); err != nil {
		t.Fatalf("dry-run should succeed without host/token: %v", err)
	}
	if err := Validate(cfg, rep, false); err == nil || !strings.Contains(err.Error(), "SONAR_HOST_URL") {
		t.Fatalf("expected missing SONAR_HOST_URL error, got %v", err)
	}
}

func TestWriteArtifactsPermissionsAndTokenExclusion(t *testing.T) {
	workDir := filepath.Join(t.TempDir(), "out")
	cfg := &model.ResolvedConfig{
		ProjectKey:     "demo",
		ProjectName:    "Demo",
		HostURL:        "http://localhost:9007",
		Token:          "super-secret-token",
		Mode:           model.ModeAuto,
		Sources:        []string{"packages", "packages/a/src"},
		SourceEncoding: "UTF-8",
	}
	resolved, err := Resolve(t.TempDir(), nil, Options{
		ProjectKey: "demo",
		Sources:    "packages,packages/a/src",
		Mode:       model.ModeAuto,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resolved.Sources) != 1 || resolved.Sources[0] != "packages" {
		t.Fatalf("expected overlapping sources collapsed to [packages], got %v", resolved.Sources)
	}

	rawJSON, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawJSON), "super-secret-token") {
		t.Fatalf("token leaked into JSON serialization")
	}

	if _, err := WriteArtifacts(workDir, nil, cfg); err != nil {
		t.Fatal(err)
	}

	dirInfo, err := os.Stat(workDir)
	if err != nil {
		t.Fatal(err)
	}
	if dirInfo.Mode().Perm() != 0o700 {
		t.Fatalf("expected workDir mode 0700, got %o", dirInfo.Mode().Perm())
	}

	yamlPath := filepath.Join(workDir, "resolved-config.yaml")
	yamlInfo, err := os.Stat(yamlPath)
	if err != nil {
		t.Fatal(err)
	}
	if yamlInfo.Mode().Perm() != 0o600 {
		t.Fatalf("expected resolved-config.yaml mode 0600, got %o", yamlInfo.Mode().Perm())
	}
	rawYAML, err := os.ReadFile(yamlPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawYAML), "super-secret-token") {
		t.Fatalf("token leaked into YAML serialization")
	}
}
