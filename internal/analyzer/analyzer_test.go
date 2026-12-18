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

func TestAnalyzeDjangoAppAlongsideLibAndSubAppTests(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "api/manage.py", "")
	writeFile(t, dir, "api/requirements.txt", "Django\npytest\n")
	writeFile(t, dir, "api/lib/helpers.py", "def helper(): return 1\n")
	writeFile(t, dir, "api/app/views.py", "def index(): return 2\n")
	writeFile(t, dir, "api/tests/test_views.py", "def test_index(): pass\n")

	rep, err := detector.NewDefaultEngine().Detect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := Analyze(dir, rep); err != nil {
		t.Fatal(err)
	}

	if !slices.Contains(rep.Sources, "api") || slices.Contains(rep.Sources, "api/lib") {
		t.Fatalf("expected covering sub-app root 'api' without overlapping 'api/lib', got %v", rep.Sources)
	}
	if !slices.Contains(rep.Tests, "api/tests") {
		t.Fatalf("expected 'api/tests' in tests, got %v", rep.Tests)
	}
}

func TestAnalyzeRootDjangoAppAndLibWithoutOverlap(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "manage.py", "")
	writeFile(t, dir, "requirements.txt", "Django\n")
	writeFile(t, dir, "lib/helpers.py", "x = 1\n")
	writeFile(t, dir, "app/views.py", "def ok(): pass\n")

	rep, err := detector.NewDefaultEngine().Detect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := Analyze(dir, rep); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"app", "lib"} {
		if !slices.Contains(rep.Sources, want) {
			t.Fatalf("expected %q in sources %v", want, rep.Sources)
		}
	}
}

func TestAnalyzeColocatedTestsInSrcAndMonorepoPackages(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "packages/a/package.json", `{"dependencies":{"react":"^19.0.0"}}`)
	writeFile(t, dir, "packages/a/src/index.ts", "export const x = 1;")
	writeFile(t, dir, "packages/a/src/index.test.ts", "test('x', () => {});")

	rep, err := detector.NewDefaultEngine().Detect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := Analyze(dir, rep); err != nil {
		t.Fatal(err)
	}

	if slices.Contains(rep.Sources, "packages") {
		t.Fatalf("did not expect overlapping 'packages' in sources %v", rep.Sources)
	}
	if !slices.Contains(rep.Sources, "packages/a/src") {
		t.Fatalf("expected 'packages/a/src' in sources %v", rep.Sources)
	}
	if !slices.Contains(rep.Tests, "packages/a/src") {
		t.Fatalf("expected colocated test root 'packages/a/src' in tests %v", rep.Tests)
	}
}

func TestAnalyzeCollapsesOverlappingTestRoots(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "api/manage.py", "")
	writeFile(t, dir, "api/requirements.txt", "Django\npytest\n")
	writeFile(t, dir, "api/app/views.py", "def ok(): pass\n")
	writeFile(t, dir, "api/app/test_views.py", "def test_ok(): pass\n")
	writeFile(t, dir, "api/tests/test_smoke.py", "def test_smoke(): pass\n")

	rep, err := detector.NewDefaultEngine().Detect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := Analyze(dir, rep); err != nil {
		t.Fatal(err)
	}

	if !slices.Contains(rep.Tests, "api") || slices.Contains(rep.Tests, "api/tests") {
		t.Fatalf("expected overlapping 'api/tests' collapsed under 'api', got %v", rep.Tests)
	}
}

func TestAnalyzeNextJSAppRouterWithSiblingFolders(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "package.json", `{"dependencies":{"next":"^15.0.0","react":"^19.0.0"}}`)
	writeFile(t, dir, "next.config.ts", "export default {};")
	writeFile(t, dir, "app/page.tsx", "export default function Home() { return null; }")
	writeFile(t, dir, "components/Button.tsx", "export const Button = () => null;")
	writeFile(t, dir, "utils/format.ts", "export const f = () => '';")

	rep, err := detector.NewDefaultEngine().Detect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := Analyze(dir, rep); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"app", "components", "utils"} {
		if !slices.Contains(rep.Sources, want) {
			t.Fatalf("expected %q in sources %v", want, rep.Sources)
		}
	}
}

func TestAnalyzeServicesMonorepoAndMultiCoverage(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "services/web/package.json", `{"dependencies":{"svelte":"^5.0.0"}}`)
	writeFile(t, dir, "services/web/src/App.svelte", "<script>let x = 1;</script>")
	writeFile(t, dir, "services/web/reports/lcov.info", "SF:src/App.svelte\nend_of_record\n")
	writeFile(t, dir, "services/php/composer.json", `{"require":{"laravel/framework":"^11.0"}}`)
	writeFile(t, dir, "services/php/app/Http/Controller.php", "<?php class C {}")
	writeFile(t, dir, "services/php/build/clover.xml", "<coverage/>")
	writeFile(t, dir, "services/go/go.mod", "module example.com/svc\n")
	writeFile(t, dir, "services/go/main.go", "package main\nfunc main() {}\n")
	writeFile(t, dir, "services/go/coverage.out", "mode: set\n")

	rep, err := detector.NewDefaultEngine().Detect(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := Analyze(dir, rep); err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{"services/go", "services/php", "services/web/src"} {
		if !slices.Contains(rep.Sources, want) {
			t.Fatalf("expected %q in sources %v", want, rep.Sources)
		}
	}
	if !rep.Coverage.Detected || len(rep.Coverage.Paths) != 3 {
		t.Fatalf("expected 3 coverage files (lcov, clover, go), got %+v", rep.Coverage)
	}
}
