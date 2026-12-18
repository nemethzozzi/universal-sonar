package detector

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

func writeFixtureFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func hasFinding(list []model.Finding, name string) (model.Finding, bool) {
	for _, f := range list {
		if f.Name == name {
			return f, true
		}
	}
	return model.Finding{}, false
}

func TestNextJSPNPMDetection(t *testing.T) {
	dir := t.TempDir()
	writeFixtureFile(t, dir, "package.json", `{
		"dependencies": {"next": "^15.0.0", "react": "^19.0.0", "react-dom": "^19.0.0"},
		"devDependencies": {"typescript": "^5.0.0", "vitest": "^2.0.0"}
	}`)
	writeFixtureFile(t, dir, "next.config.ts", "export default {};")
	writeFixtureFile(t, dir, "tsconfig.json", "{}")
	writeFixtureFile(t, dir, "pnpm-lock.yaml", "lockfileVersion: 9")

	rep, err := NewDefaultEngine().Detect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if rep.HasConflicts {
		t.Fatalf("unexpected conflicts: %v", rep.Warnings)
	}
	if len(rep.Frameworks) < 2 || rep.Frameworks[0].Name != "nextjs" {
		t.Fatalf("expected nextjs prioritized first, got %+v", rep.Frameworks)
	}
	if _, ok := hasFinding(rep.Frameworks, "react"); !ok {
		t.Fatalf("expected react metadata preserved alongside nextjs")
	}
	if f, ok := hasFinding(rep.Languages, "typescript"); !ok || f.Confidence != model.ConfidenceConfirmed {
		t.Fatalf("expected confirmed typescript, got %+v", rep.Languages)
	}
	if pm, ok := hasFinding(rep.PackageManagers, "pnpm"); !ok || pm.Confidence != model.ConfidenceConfirmed {
		t.Fatalf("expected confirmed pnpm, got %+v", rep.PackageManagers)
	}
	if _, ok := hasFinding(rep.Testing, "vitest"); !ok {
		t.Fatalf("expected vitest detected")
	}
}

func TestLockfileConflictDetection(t *testing.T) {
	dir := t.TempDir()
	writeFixtureFile(t, dir, "package.json", `{"dependencies":{"vue":"^3.4.0"}}`)
	writeFixtureFile(t, dir, "package-lock.json", "{}")
	writeFixtureFile(t, dir, "yarn.lock", "")

	rep, err := NewDefaultEngine().Detect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !rep.HasConflicts {
		t.Fatalf("expected conflict when multiple lockfiles exist")
	}
	if _, ok := hasFinding(rep.Frameworks, "vue"); !ok {
		t.Fatalf("expected vue detected")
	}
}

func TestAngularDetection(t *testing.T) {
	dir := t.TempDir()
	writeFixtureFile(t, dir, "package.json", `{"dependencies":{"@angular/core":"^18.0.0"},"devDependencies":{"karma":"^6.4.0"}}`)
	writeFixtureFile(t, dir, "angular.json", "{}")

	rep, err := NewDefaultEngine().Detect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if f, ok := hasFinding(rep.Frameworks, "angular"); !ok || f.Confidence != model.ConfidenceConfirmed {
		t.Fatalf("expected confirmed angular, got %+v", rep.Frameworks)
	}
}

func TestMultiStackDjangoAndReactDetection(t *testing.T) {
	dir := t.TempDir()
	writeFixtureFile(t, dir, "api/manage.py", "#!/usr/bin/env python")
	writeFixtureFile(t, dir, "api/requirements.txt", "Django==5.1\npytest==8.3.0\n")
	writeFixtureFile(t, dir, "api/.python-version", "3.12\n")
	writeFixtureFile(t, dir, "frontend/package.json", `{"dependencies":{"react":"^19.0.0"},"devDependencies":{"typescript":"^5.5.0"}}`)
	writeFixtureFile(t, dir, "frontend/vite.config.ts", "export default {};")

	rep, err := NewDefaultEngine().Detect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Structure != "Multi-Stack" {
		t.Fatalf("expected Multi-Stack, got %s", rep.Structure)
	}
	if rep.PythonVersion != "3.12" {
		t.Fatalf("expected Python 3.12, got %q", rep.PythonVersion)
	}
	if _, ok := hasFinding(rep.Frameworks, "django"); !ok {
		t.Fatalf("expected django detected")
	}
	if _, ok := hasFinding(rep.Frameworks, "react"); !ok {
		t.Fatalf("expected react detected")
	}
}
