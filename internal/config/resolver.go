package config

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/nemethzozzi/universal-sonar/internal/analyzer"
	"github.com/nemethzozzi/universal-sonar/internal/model"
)

var invalidKeyChars = regexp.MustCompile(`[^a-zA-Z0-9._:-]+`)

// Options represents explicit CLI / environment overrides.
type Options struct {
	ProjectKey  string
	ProjectName string
	HostURL     string
	Token       string
	TokenFile   string
	Mode        model.Mode
	AutoDetect  bool
	Framework   string
	Sources     string
	Tests       string
	Exclusions  string
	Prettier    *bool
}

// Resolve merges explicit overrides, project configs, auto-detection, and safe defaults.
// Precedence: Explicit CLI/Env > .universal-sonar.yaml > sonar-project.properties > Auto-detect > Defaults.
func Resolve(rootDir string, report *model.DetectionReport, opts Options) (*model.ResolvedConfig, error) {
	fileCfg, _, err := LoadProjectFileConfig(rootDir)
	if err != nil {
		return nil, err
	}
	sonarProps, propsPath, err := FindExistingSonarProperties(rootDir)
	if err != nil {
		return nil, err
	}

	resolved := &model.ResolvedConfig{
		HostURL:            strings.TrimRight(opts.HostURL, "/"),
		Token:              resolveToken(opts.Token, opts.TokenFile),
		Mode:               opts.Mode,
		AutoDetect:         opts.AutoDetect,
		FrameworkOverride:  opts.Framework,
		SourceEncoding:     "UTF-8",
		ExistingProperties: propsPath,
		ExtraProperties:    map[string]string{},
	}

	// 1. Defaults & Auto-detected values
	defaultKey := sanitizeKey(deriveProjectName(rootDir))
	resolved.ProjectKey = defaultKey
	resolved.ProjectName = deriveProjectName(rootDir)

	if opts.AutoDetect && opts.Mode != model.ModeManual && report != nil {
		resolved.Sources = append([]string(nil), report.Sources...)
		resolved.Tests = append([]string(nil), report.Tests...)
		resolved.Exclusions = append([]string(nil), report.Exclusions...)
		resolved.TestInclusions = append([]string(nil), report.TestInclusions...)
		resolved.PythonVersion = report.PythonVersion
		for _, p := range report.Coverage.Paths {
			switch {
			case strings.HasSuffix(p, ".info"):
				resolved.LCOVPaths = append(resolved.LCOVPaths, p)
			case strings.HasSuffix(p, "clover.xml"):
				resolved.PHPCoveragePaths = append(resolved.PHPCoveragePaths, p)
			case strings.HasSuffix(p, ".xml"):
				resolved.PythonCoveragePaths = append(resolved.PythonCoveragePaths, p)
			case strings.HasSuffix(p, ".out"):
				resolved.GoCoveragePaths = append(resolved.GoCoveragePaths, p)
			}
		}
	}

	// 2. Existing sonar-project.properties
	if sonarProps != nil {
		applySonarProps(resolved, sonarProps)
	}

	// 3. Project .universal-sonar.yaml
	if fileCfg != nil {
		applyFileConfig(resolved, fileCfg)
	}

	// 4. Explicit CLI / Env overrides (highest precedence)
	if opts.ProjectKey != "" {
		resolved.ProjectKey = sanitizeKey(opts.ProjectKey)
	}
	if opts.ProjectName != "" {
		resolved.ProjectName = opts.ProjectName
	}
	if opts.Sources != "" {
		resolved.Sources = splitCSV(opts.Sources)
	}
	if opts.Tests != "" {
		resolved.Tests = splitCSV(opts.Tests)
	}
	if opts.Exclusions != "" {
		resolved.Exclusions = splitCSV(opts.Exclusions)
	}
	if opts.Prettier != nil {
		resolved.Prettier = *opts.Prettier
	}

	if len(resolved.Sources) == 0 {
		resolved.Sources = []string{"."}
	}
	resolved.Sources = analyzer.CollapseOverlappingPaths(resolved.Sources)
	return resolved, nil
}

func resolveToken(token, tokenFile string) string {
	if token != "" {
		return strings.TrimSpace(token)
	}
	for _, path := range []string{tokenFile, "/run/secrets/sonar_token"} {
		if path == "" {
			continue
		}
		if raw, err := os.ReadFile(path); err == nil {
			if t := strings.TrimSpace(string(raw)); t != "" {
				return t
			}
		}
	}
	return ""
}

func applySonarProps(r *model.ResolvedConfig, p map[string]string) {
	if v := p["sonar.projectKey"]; v != "" {
		r.ProjectKey = v
	}
	if v := p["sonar.projectName"]; v != "" {
		r.ProjectName = v
	}
	if v := p["sonar.sources"]; v != "" {
		r.Sources = splitCSV(v)
	}
	if v := p["sonar.tests"]; v != "" {
		r.Tests = splitCSV(v)
	}
	if v := p["sonar.exclusions"]; v != "" {
		r.Exclusions = splitCSV(v)
	}
	if v := p["sonar.test.inclusions"]; v != "" {
		r.TestInclusions = splitCSV(v)
	}
	if v := p["sonar.python.version"]; v != "" {
		r.PythonVersion = v
	}
	if v := p["sonar.javascript.lcov.reportPaths"]; v != "" {
		r.LCOVPaths = splitCSV(v)
	}
	if v := p["sonar.python.coverage.reportPaths"]; v != "" {
		r.PythonCoveragePaths = splitCSV(v)
	}
	if v := p["sonar.sourceEncoding"]; v != "" {
		r.SourceEncoding = v
	}
}

func applyFileConfig(r *model.ResolvedConfig, cfg *model.ProjectFileConfig) {
	if cfg.Sonar != nil {
		if cfg.Sonar.ProjectKey != "" {
			r.ProjectKey = sanitizeKey(cfg.Sonar.ProjectKey)
		}
		if cfg.Sonar.ProjectName != "" {
			r.ProjectName = cfg.Sonar.ProjectName
		}
	}
	if cfg.Framework != "" {
		r.FrameworkOverride = cfg.Framework
	}
	if len(cfg.Sources) > 0 {
		r.Sources = cfg.Sources
	}
	if len(cfg.Tests) > 0 {
		r.Tests = cfg.Tests
	}
	if len(cfg.Exclusions) > 0 {
		r.Exclusions = cfg.Exclusions
	}
	if len(cfg.TestInclusions) > 0 {
		r.TestInclusions = cfg.TestInclusions
	}
	if cfg.PythonVersion != "" {
		r.PythonVersion = cfg.PythonVersion
	}
	if cfg.Coverage != nil {
		if len(cfg.Coverage.LCOVPaths) > 0 {
			r.LCOVPaths = cfg.Coverage.LCOVPaths
		}
		if len(cfg.Coverage.PythonPaths) > 0 {
			r.PythonCoveragePaths = cfg.Coverage.PythonPaths
		}
	}
	if cfg.Prettier != nil {
		r.Prettier = *cfg.Prettier
	}
	for k, v := range cfg.ExtraProperties {
		r.ExtraProperties[k] = v
	}
}

func deriveProjectName(rootDir string) string {
	// Prefer git origin repository name if available.
	if raw, err := os.ReadFile(filepath.Join(rootDir, ".git/config")); err == nil {
		for _, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "url =") {
				u := strings.TrimSpace(strings.TrimPrefix(line, "url ="))
				u = strings.TrimSuffix(u, ".git")
				if idx := strings.LastIndexAny(u, "/:"); idx >= 0 && idx+1 < len(u) {
					return u[idx+1:]
				}
			}
		}
	}
	abs, err := filepath.Abs(rootDir)
	if err != nil {
		return "universal-sonar-project"
	}
	return filepath.Base(abs)
}

func sanitizeKey(raw string) string {
	clean := invalidKeyChars.ReplaceAllString(strings.TrimSpace(raw), "-")
	clean = strings.Trim(clean, "-")
	if clean == "" {
		return "universal-sonar-project"
	}
	return clean
}

func splitCSV(raw string) []string {
	parts := strings.Split(raw, ",")
	var out []string
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
