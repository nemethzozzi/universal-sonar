package analyzer

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

var defaultExclusions = []string{
	"**/node_modules/**",
	"**/dist/**",
	"**/.next/**",
	"**/.nuxt/**",
	"**/coverage/**",
	"**/htmlcov/**",
	"**/__pycache__/**",
	"**/*.pyc",
	"**/.venv/**",
	"**/venv/**",
	"**/vendor/**",
	"**/*.min.js",
	"**/.scannerwork/**",
}

var testInclusions = []string{
	"**/*.test.js", "**/*.test.jsx", "**/*.test.ts", "**/*.test.tsx",
	"**/*.spec.js", "**/*.spec.jsx", "**/*.spec.ts", "**/*.spec.tsx",
	"**/tests/**", "**/__tests__/**", "**/test/**", "**/test_*.py", "**/*_test.py",
}

var ignoredSourceDirs = map[string]bool{
	".git": true, "node_modules": true, ".venv": true, "venv": true,
	"dist": true, "build": true, ".next": true, ".nuxt": true,
	"vendor": true, "coverage": true, "htmlcov": true, "__pycache__": true,
	".scannerwork": true, ".angular": true, "tests": true, "__tests__": true, "test": true,
}

// Analyze inspects project directories, exclusions, tests, and existing coverage reports.
func Analyze(rootDir string, report *model.DetectionReport) error {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return err
	}

	sources, tests := discoverSourcesAndTests(absRoot, report)
	report.Sources = sources
	report.Tests = tests
	report.TestInclusions = append([]string(nil), testInclusions...)
	report.Exclusions = buildExclusions(absRoot, report)
	report.Coverage = detectCoverage(absRoot, report)

	if len(report.Testing) > 0 && !report.Coverage.Detected {
		report.Warnings = append(report.Warnings,
			"Testing framework detected without existing coverage report (lcov.info / coverage.xml). Analysis will continue without coverage data.")
	}
	return nil
}

func discoverSourcesAndTests(absRoot string, report *model.DetectionReport) ([]string, []string) {
	var sources []string
	var tests []string

	subAppSet := map[string]bool{}
	for _, sa := range report.SubApps {
		subAppSet[filepath.ToSlash(sa.Path)] = true
	}

	roots := []string{"."}
	for _, sa := range report.SubApps {
		roots = append(roots, sa.Path)
	}

	for _, rel := range roots {
		base := absRoot
		if rel != "." {
			base = filepath.Join(absRoot, rel)
		}

		// Standard source subdirectories inside this root.
		// Only treat `app`/`pages` as source roots for JS/TS apps (e.g. Next.js), not Django apps inside `api/`.
		_, hasPkg := os.Stat(filepath.Join(base, "package.json"))
		isJS := hasPkg == nil
		candidates := []string{"src", "lib"}
		if isJS {
			candidates = []string{"src", "app", "pages", "lib"}
		}

		var subSources []string
		for _, cand := range candidates {
			p := filepath.Join(base, cand)
			if isDir(p) && hasCodeFiles(p) {
				subSources = appendUnique(subSources, joinRel(rel, cand))
			}
		}

		unmatched := findUnmatchedCodeDirs(base, rel, candidates, subAppSet)

		if rel != "." {
			if (len(subSources) == 0 || (!isJS && len(unmatched) > 0)) && hasCodeFiles(base) {
				// Index the sub-app root itself so Django/Python apps (e.g. app/ alongside lib/) are covered without overlap.
				sources = appendUnique(sources, rel)
			} else {
				sources = appendUnique(sources, subSources...)
			}
		} else {
			sources = appendUnique(sources, subSources...)
			if !isJS && len(subSources) > 0 {
				sources = appendUnique(sources, unmatched...)
			}
		}

		// Standalone test folders (excluded from sonar.sources via sonar.exclusions).
		for _, tCand := range []string{"tests", "__tests__", "test"} {
			p := filepath.Join(base, tCand)
			if isDir(p) {
				tests = appendUnique(tests, joinRel(rel, tCand))
			}
		}
	}

	// Catch top-level shared code directories (e.g., `domain/`, `shared/`) not already covering detected sub-apps.
	if len(report.SubApps) > 0 {
		for _, extra := range []string{"domain", "shared", "common", "packages"} {
			if hasSubAppOrSourceUnder(report.SubApps, sources, extra) {
				continue
			}
			p := filepath.Join(absRoot, extra)
			if isDir(p) && !containsStr(sources, extra) && hasCodeFiles(p) {
				sources = appendUnique(sources, extra)
			}
		}
	}

	if len(sources) == 0 {
		sources = []string{"."}
	}
	sources = CollapseOverlappingPaths(sources)

	// Ensure colocated test files inside source roots (e.g., src/index.test.ts, api/app/test_views.py) are covered by sonar.tests.
	for _, src := range sources {
		srcAbs := absRoot
		if src != "." {
			srcAbs = filepath.Join(absRoot, src)
		}
		if hasColocatedTestFiles(srcAbs, src, tests) {
			tests = appendUnique(tests, src)
		}
	}

	sort.Strings(sources)
	sort.Strings(tests)
	return sources, tests
}

// CollapseOverlappingPaths removes child paths already covered by a parent path in the same list.
func CollapseOverlappingPaths(paths []string) []string {
	if len(paths) <= 1 {
		return paths
	}
	sorted := append([]string(nil), paths...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i] == "." {
			return true
		}
		if sorted[j] == "." {
			return false
		}
		di := strings.Count(sorted[i], "/")
		dj := strings.Count(sorted[j], "/")
		if di != dj {
			return di < dj
		}
		return sorted[i] < sorted[j]
	})

	var out []string
	for _, p := range sorted {
		if !isSubpathOfAny(p, out) {
			out = append(out, p)
		}
	}
	return out
}

func findUnmatchedCodeDirs(base, rel string, candidates []string, subAppSet map[string]bool) []string {
	entries, err := os.ReadDir(base)
	if err != nil {
		return nil
	}
	candSet := map[string]bool{}
	for _, c := range candidates {
		candSet[c] = true
	}

	var out []string
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || strings.HasPrefix(name, ".") || ignoredSourceDirs[name] || candSet[name] {
			continue
		}
		joined := joinRel(rel, name)
		if rel == "." && (subAppSet[joined] || name == "apps" || name == "packages") {
			continue
		}
		if hasCodeFiles(filepath.Join(base, name)) {
			out = append(out, joined)
		}
	}
	sort.Strings(out)
	return out
}

func hasSubAppOrSourceUnder(subApps []model.SubAppInfo, sources []string, dir string) bool {
	prefix := dir + "/"
	for _, sa := range subApps {
		p := filepath.ToSlash(sa.Path)
		if p == dir || strings.HasPrefix(p, prefix) {
			return true
		}
	}
	for _, s := range sources {
		if s == dir || strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}

func hasColocatedTestFiles(srcAbs, srcRel string, existingTests []string) bool {
	found := false
	_ = filepath.WalkDir(srcAbs, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if ignoredSourceDirs[name] || strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			relFromSrc, rErr := filepath.Rel(srcAbs, path)
			if rErr == nil && relFromSrc != "." {
				fullRel := joinRel(srcRel, filepath.ToSlash(relFromSrc))
				if isSubpathOfAny(fullRel, existingTests) {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if isTestFilename(d.Name()) {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

func isTestFilename(name string) bool {
	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, "test_") && strings.HasSuffix(lower, ".py") {
		return true
	}
	if strings.HasSuffix(lower, "_test.py") {
		return true
	}
	for _, ext := range []string{".js", ".jsx", ".ts", ".tsx"} {
		if strings.HasSuffix(lower, ".test"+ext) || strings.HasSuffix(lower, ".spec"+ext) {
			return true
		}
	}
	return false
}

func buildExclusions(absRoot string, report *model.DetectionReport) []string {
	excl := append([]string(nil), defaultExclusions...)

	// Only exclude build/ if it looks like generated output or is gitignored, not raw source.
	if hasBuildArtifacts(filepath.Join(absRoot, "build")) || gitignoreContains(absRoot, "build") {
		excl = appendUnique(excl, "**/build/**")
	}

	if hasFrameworkOrLang(report, "django") {
		excl = appendUnique(excl, "**/migrations/**")
	}
	if hasFrameworkOrLang(report, "javascript") || hasFrameworkOrLang(report, "typescript") {
		excl = appendUnique(excl, "**/generated/**", "**/types/generated/**", "**/constants/generated/**")
	}

	// Exclude test files from main sources so SonarQube never double-indexes.
	excl = appendUnique(excl, "**/tests/**", "**/__tests__/**", "**/test/**", "**/*.test.*", "**/*.spec.*", "**/test_*.py", "**/*_test.py")

	for _, pat := range parseGitignoreDirs(absRoot) {
		excl = appendUnique(excl, pat)
	}
	return excl
}

func detectCoverage(absRoot string, report *model.DetectionReport) model.CoverageInfo {
	var paths []string
	formats := map[string]bool{}

	candidates := []struct {
		rel    string
		format string
	}{
		{"coverage/lcov.info", "lcov"},
		{"coverage.xml", "cobertura"},
		{"reports/coverage.xml", "cobertura"},
	}

	for _, sa := range report.SubApps {
		candidates = append(candidates,
			struct{ rel, format string }{filepath.ToSlash(filepath.Join(sa.Path, "coverage/lcov.info")), "lcov"},
			struct{ rel, format string }{filepath.ToSlash(filepath.Join(sa.Path, "coverage.xml")), "cobertura"},
		)
	}

	for _, c := range candidates {
		if info, err := os.Stat(filepath.Join(absRoot, c.rel)); err == nil && !info.IsDir() {
			paths = appendUnique(paths, c.rel)
			formats[c.format] = true
		}
	}

	if len(paths) == 0 {
		return model.CoverageInfo{Detected: false, Status: model.ConfidenceUnknown}
	}

	formatList := make([]string, 0, len(formats))
	for f := range formats {
		formatList = append(formatList, f)
	}
	sort.Strings(formatList)

	return model.CoverageInfo{
		Detected: true,
		Format:   strings.Join(formatList, "+"),
		Paths:    paths,
		Status:   model.ConfidenceConfirmed,
	}
}

func parseGitignoreDirs(absRoot string) []string {
	f, err := os.Open(filepath.Join(absRoot, ".gitignore"))
	if err != nil {
		return nil
	}
	defer f.Close()

	var out []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "!") {
			continue
		}
		line = strings.TrimPrefix(line, "/")
		if strings.HasSuffix(line, "/") {
			trimmed := strings.TrimSuffix(line, "/")
			if trimmed != "" && !strings.ContainsAny(trimmed, "*?") {
				out = append(out, "**/"+trimmed+"/**")
			}
		}
	}
	return out
}

func gitignoreContains(absRoot, target string) bool {
	raw, err := os.ReadFile(filepath.Join(absRoot, ".gitignore"))
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(raw), "\n") {
		clean := strings.Trim(strings.TrimSpace(line), "/")
		if clean == target {
			return true
		}
	}
	return false
}

func hasBuildArtifacts(dir string) bool {
	if !isDir(dir) {
		return false
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		name := e.Name()
		if name == "static" || name == "assets" || strings.HasSuffix(name, ".js") || strings.HasSuffix(name, ".map") || name == "index.html" {
			return true
		}
	}
	return false
}

func hasCodeFiles(dir string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			name := d.Name()
			if name == "node_modules" || name == ".git" || name == "__pycache__" || name == "dist" || name == ".next" || name == ".venv" {
				return filepath.SkipDir
			}
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		switch ext {
		case ".js", ".jsx", ".ts", ".tsx", ".vue", ".py", ".css", ".scss", ".html":
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

func hasFrameworkOrLang(report *model.DetectionReport, name string) bool {
	for _, f := range report.Frameworks {
		if f.Name == name {
			return true
		}
	}
	for _, l := range report.Languages {
		if l.Name == name {
			return true
		}
	}
	return false
}

func joinRel(base, child string) string {
	if base == "." || base == "" {
		return child
	}
	return filepath.ToSlash(filepath.Join(base, child))
}

func isDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

func isSubpathOfAny(candidate string, parents []string) bool {
	for _, p := range parents {
		if candidate == p || strings.HasPrefix(candidate, p+"/") {
			return true
		}
	}
	return false
}

func containsStr(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}

func appendUnique(slice []string, vals ...string) []string {
	for _, val := range vals {
		if !containsStr(slice, val) {
			slice = append(slice, val)
		}
	}
	return slice
}
