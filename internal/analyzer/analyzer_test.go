package analyzer

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/nemethzozzi/universal-sonar/internal/detector"
)

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAnalyzeMultiStackAndCoverage(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, ".gitignore", "custom-cache/\n")
	writeFile(t, dir, "api/manage.py", "")
	writeFile(t, dir, "api/requirements.txt", "Django\npytest\n")
	writeFile(t, dir, "api/app/views.py", "def ok(): pass\n")
	writeFile(t, dir, "api/coverage.xml", "<coverage/>")
	writeFile(t, dir, "frontend/package.json", `{"dependencies":{"react":"^19.0.0"},"devDependencies":{"vitest":"^2.0.0"}}`)
	writeFile(t, dir, "frontend/src/App.tsx", "export const App = () => null;")
	writeFile(t, dir, "frontend/tests/app.spec.ts", "")
	writeFile(t, dir, "frontend/coverage/lcov.info", "SF:src/App.tsx\nend_of_record\n")
	writeFile(t, dir, "domain/helpers.py", "x = 1\n")

	rep, err := detector.NewDefaultEngine().Detect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := Analyze(dir, rep); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"api", "domain", "frontend/src"} {
		if !slices.Contains(rep.Sources, want) {
			t.Fatalf("expected %q in sources %v", want, rep.Sources)
		}
	}
	if !slices.Contains(rep.Tests, "frontend/tests") {
		t.Fatalf("expected frontend/tests in tests %v", rep.Tests)
	}
	if !rep.Coverage.Detected || len(rep.Coverage.Paths) != 2 {
		t.Fatalf("expected 2 coverage files, got %+v", rep.Coverage)
	}
	if !slices.Contains(rep.Exclusions, "**/custom-cache/**") {
		t.Fatalf("expected .gitignore dir exclusion, got %v", rep.Exclusions)
	}
	if !slices.Contains(rep.Exclusions, "**/migrations/**") {
		t.Fatalf("expected django migrations exclusion")
	}
}

func TestAnalyzeMissingCoverageWarning(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "package.json", `{"dependencies":{"react":"^19.0.0"},"devDependencies":{"vitest":"^2.0.0"}}`)
	writeFile(t, dir, "src/index.ts", "export const a = 1;")

	rep, err := detector.NewDefaultEngine().Detect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := Analyze(dir, rep); err != nil {
		t.Fatal(err)
	}
	if rep.Coverage.Detected {
		t.Fatalf("did not expect coverage to be detected")
	}
	if len(rep.Warnings) == 0 {
		t.Fatalf("expected missing coverage warning")
	}
}
