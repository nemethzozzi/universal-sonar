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
	"**/.svelte-kit/**",
	"**/.astro/**",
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
	"**/*.test.js", "**/*.test.jsx", "**/*.test.ts", "**/*.test.tsx", "**/*.test.mjs",
	"**/*.spec.js", "**/*.spec.jsx", "**/*.spec.ts", "**/*.spec.tsx", "**/*.spec.mjs",
	"**/tests/**", "**/__tests__/**", "**/test/**",
	"**/test_*.py", "**/*_test.py", "**/*_test.go", "**/*Test.php",
}

var ignoredSourceDirs = map[string]bool{
	".git": true, "node_modules": true, ".venv": true, "venv": true,
	"dist": true, "build": true, ".next": true, ".nuxt": true,
	".svelte-kit": true, ".astro": true, "vendor": true,
	"coverage": true, "htmlcov": true, "__pycache__": true,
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
	report.Coverage = detectCoverage(absRoot)

	if len(report.Testing) > 0 && !report.Coverage.Detected {
		report.Warnings = append(report.Warnings,
			"Testing framework detected without existing coverage report (lcov.info / coverage.xml / clover.xml / coverage.out). Analysis will continue without coverage data.")
	}
	return nil
}

func discoverSourcesAndTests(absRoot string, report *model.DetectionReport) ([]string, []string) {
	var sources []string
	var tests []string

	roots := []string{"."}
	for _, sa := range report.SubApps {
		roots = append(roots, sa.Path)
	}

	for _, rel := range roots {
		base := absRoot
		if rel != "." {
			base = filepath.Join(absRoot, rel)
		}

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

		unmatched := findUnmatchedCodeDirs(base, rel, candidates, report.SubApps)

		if rel != "." {
			if (len(subSources) == 0 || len(unmatched) > 0) && hasCodeFiles(base) {
				// Index the sub-app root itself when it has multiple sibling folders (e.g. app/ + components/, cmd/ + internal/, Django).
				sources = appendUnique(sources, rel)
			} else {
				sources = appendUnique(sources, subSources...)
			}
		} else {
			if len(report.SubApps) == 0 && hasRootAppCodeFiles(absRoot) {
				sources = appendUnique(sources, ".")
			} else {
				sources = appendUnique(sources, subSources...)
				sources = appendUnique(sources, unmatched...)
			}
		}

		for _, tCand := range []string{"tests", "__tests__", "test"} {
			if isDir(filepath.Join(base, tCand)) {
				tests = appendUnique(tests, joinRel(rel, tCand))
			}
		}
	}

	if len(sources) == 0 {
		sources = []string{"."}
	}
	sources = CollapseOverlappingPaths(sources)

	// Ensure colocated test files inside source roots are covered by sonar.tests.
	for _, src := range sources {
		srcAbs := absRoot
		if src != "." {
			srcAbs = filepath.Join(absRoot, src)
		}
		if hasColocatedTestFiles(srcAbs, src, tests) {
			tests = appendUnique(tests, src)
		}
	}
	tests = CollapseOverlappingPaths(tests)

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

func findUnmatchedCodeDirs(base, rel string, candidates []string, subApps []model.SubAppInfo) []string {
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
		if isExactSubApp(subApps, joined) {
			continue
		}
		if hasSubAppAtOrUnder(subApps, joined) {
			// Monorepo container (e.g. apps/, services/, domain/): include non-SubApp sibling code folders if any.
			out = append(out, findUnmatchedCodeDirs(filepath.Join(base, name), joined, nil, subApps)...)
			continue
		}
		if hasCodeFiles(filepath.Join(base, name)) {
			out = append(out, joined)
		}
	}
	sort.Strings(out)
	return out
}

func isExactSubApp(subApps []model.SubAppInfo, dir string) bool {
	for _, sa := range subApps {
		if filepath.ToSlash(sa.Path) == dir {
			return true
		}
	}
	return false
}

func hasSubAppAtOrUnder(subApps []model.SubAppInfo, dir string) bool {
	prefix := dir + "/"
	for _, sa := range subApps {
		p := filepath.ToSlash(sa.Path)
		if p == dir || strings.HasPrefix(p, prefix) {
			return true
		}
	}
	return false
}

// hasRootAppCodeFiles checks for non-config application files directly in the project root
// (e.g., main.go, app.py, server.js, index.html) so flat projects resolve to ".".
func hasRootAppCodeFiles(absRoot string) bool {
	entries, err := os.ReadDir(absRoot)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		lower := strings.ToLower(e.Name())
		if isConfigLikeFilename(lower) || isTestFilename(lower) {
			continue
		}
		if isCodeExt(filepath.Ext(lower)) {
			return true
		}
	}
	return false
}

func isConfigLikeFilename(lower string) bool {
	for _, marker := range []string{".config.", "rc.", "manage.py", "setup.py", "conftest.py", "gulpfile", "gruntfile"} {
		if strings.Contains(lower, marker) {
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
	if (strings.HasPrefix(lower, "test_") && strings.HasSuffix(lower, ".py")) ||
		strings.HasSuffix(lower, "_test.py") ||
		strings.HasSuffix(lower, "_test.go") ||
		strings.HasSuffix(name, "Test.php") {
		return true
	}
	for _, ext := range []string{".js", ".jsx", ".ts", ".tsx", ".mjs"} {
		if strings.HasSuffix(lower, ".test"+ext) || strings.HasSuffix(lower, ".spec"+ext) {
			return true
		}
	}
	return false
}

func buildExclusions(absRoot string, report *model.DetectionReport) []string {
	excl := append([]string(nil), defaultExclusions...)

	if hasBuildArtifacts(filepath.Join(absRoot, "build")) || gitignoreContains(absRoot, "build") {
		excl = appendUnique(excl, "**/build/**")
	}
	if hasFrameworkOrLang(report, "django") {
		excl = appendUnique(excl, "**/migrations/**")
	}
	if hasFrameworkOrLang(report, "javascript") || hasFrameworkOrLang(report, "typescript") {
		excl = appendUnique(excl, "**/generated/**", "**/types/generated/**", "**/constants/generated/**")
	}

	excl = appendUnique(excl, testInclusions...)
	for _, pat := range parseGitignoreDirs(absRoot) {
		excl = appendUnique(excl, pat)
	}
	return excl
}

func detectCoverage(absRoot string) model.CoverageInfo {
	var paths []string
	formats := map[string]bool{}
	skipWalk := map[string]bool{
		".git": true, "node_modules": true, ".venv": true, "venv": true,
		"vendor": true, "dist": true, ".next": true, ".scannerwork": true,
		"fixtures": true, "testdata": true,
	}

	_ = filepath.WalkDir(absRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if path != absRoot && (skipWalk[d.Name()] || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			rel, rErr := filepath.Rel(absRoot, path)
			if rErr == nil && strings.Count(filepath.ToSlash(rel), "/") >= 4 {
				return filepath.SkipDir
			}
			return nil
		}

		lower := strings.ToLower(d.Name())
		var format string
		switch lower {
		case "lcov.info":
			format = "lcov"
		case "clover.xml":
			format = "clover"
		case "coverage.xml", "cobertura.xml", "cobertura-coverage.xml":
			format = "cobertura"
		case "coverage.out":
			format = "go"
		default:
			return nil
		}

		if rel, rErr := filepath.Rel(absRoot, path); rErr == nil {
			paths = appendUnique(paths, filepath.ToSlash(rel))
			formats[format] = true
		}
		return nil
	})

	if len(paths) == 0 {
		return model.CoverageInfo{Detected: false, Status: model.ConfidenceUnknown}
	}
	sort.Strings(paths)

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
			if ignoredSourceDirs[name] || strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if isCodeExt(filepath.Ext(d.Name())) {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

func isCodeExt(ext string) bool {
	switch strings.ToLower(ext) {
	case ".js", ".jsx", ".ts", ".tsx", ".mjs", ".cjs", ".mts", ".cts",
		".vue", ".svelte", ".astro", ".py", ".php", ".go", ".css", ".scss", ".html":
		return true
	}
	return false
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
