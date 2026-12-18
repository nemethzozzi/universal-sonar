package detector

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/nemethzozzi/universal-sonar/internal/model"
	"github.com/nemethzozzi/universal-sonar/internal/providers"
)

var ignoredScanDirs = map[string]bool{
	".git": true, "node_modules": true, ".venv": true, "venv": true,
	"dist": true, "build": true, ".next": true, ".nuxt": true,
	".svelte-kit": true, ".astro": true, "vendor": true,
	"coverage": true, "htmlcov": true, "__pycache__": true,
	".scannerwork": true, ".angular": true,
	"tests": true, "__tests__": true, "test": true,
}

// Engine runs registered providers across the project root and sub-applications.
type Engine struct {
	Providers []providers.Provider
}

// NewDefaultEngine creates an Engine with all built-in providers.
func NewDefaultEngine() *Engine {
	return &Engine{Providers: providers.DefaultProviders()}
}

// Detect scans rootDir and nested sub-app directories (up to depth 3), returning a unified DetectionReport.
func (e *Engine) Detect(rootDir string) (*model.DetectionReport, error) {
	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return nil, err
	}

	report := &model.DetectionReport{
		Project:   filepath.Base(absRoot),
		Type:      "Web Application",
		Structure: "Standard",
	}

	targets := discoverTargets(absRoot, 3)
	for _, target := range targets {
		matches, err := e.runProviders(target.absPath, target.relPath)
		if err != nil {
			return nil, err
		}
		if len(matches) == 0 {
			continue
		}

		subApp := model.SubAppInfo{Path: target.relPath}
		for _, m := range matches {
			report.Languages = mergeFindings(report.Languages, m.Languages)
			report.Frameworks = mergeFindings(report.Frameworks, m.Frameworks)
			report.PackageManagers = mergeFindings(report.PackageManagers, m.PackageManagers)
			report.Testing = mergeFindings(report.Testing, m.Testing)
			report.Warnings = append(report.Warnings, m.Warnings...)
			if m.HasConflicts {
				report.HasConflicts = true
			}
			if m.PythonVersion != "" && m.PythonVersion > report.PythonVersion {
				report.PythonVersion = m.PythonVersion
			}
			for _, f := range m.Languages {
				subApp.Languages = appendUnique(subApp.Languages, f.Name)
			}
			for _, f := range m.Frameworks {
				subApp.Frameworks = appendUnique(subApp.Frameworks, f.Name)
			}
		}
		if target.relPath != "." {
			report.SubApps = append(report.SubApps, subApp)
		}
	}

	if len(report.SubApps) > 1 || (len(report.SubApps) == 1 && len(report.Languages) > 1) {
		report.Structure = "Multi-Stack"
		report.Type = "Multi-Stack Web Application"
	} else if len(report.Languages) == 0 && len(report.Frameworks) == 0 {
		report.Type = "Unknown"
		report.Warnings = append(report.Warnings, "No supported web technologies detected automatically.")
	}

	return report, nil
}

type scanTarget struct {
	absPath string
	relPath string
}

func discoverTargets(absRoot string, maxDepth int) []scanTarget {
	var targets []scanTarget

	_ = filepath.WalkDir(absRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if path == absRoot {
			targets = append(targets, scanTarget{absPath: absRoot, relPath: "."})
			return nil
		}
		name := d.Name()
		if ignoredScanDirs[name] || strings.HasPrefix(name, ".") {
			return filepath.SkipDir
		}
		rel, rErr := filepath.Rel(absRoot, path)
		if rErr != nil {
			return filepath.SkipDir
		}
		rel = filepath.ToSlash(rel)
		depth := strings.Count(rel, "/") + 1
		targets = append(targets, scanTarget{absPath: path, relPath: rel})
		if depth >= maxDepth {
			return filepath.SkipDir
		}
		return nil
	})

	sort.Slice(targets, func(i, j int) bool {
		if targets[i].relPath == "." {
			return true
		}
		if targets[j].relPath == "." {
			return false
		}
		return targets[i].relPath < targets[j].relPath
	})
	return targets
}

func (e *Engine) runProviders(dir, subApp string) ([]*providers.ProviderMatch, error) {
	var out []*providers.ProviderMatch
	for _, p := range e.Providers {
		m, err := p.Detect(dir, subApp)
		if err != nil {
			return nil, err
		}
		if m != nil {
			out = append(out, m)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Priority > out[j].Priority })
	return out, nil
}

func mergeFindings(existing, incoming []model.Finding) []model.Finding {
	for _, inc := range incoming {
		merged := false
		for i := range existing {
			if existing[i].Name == inc.Name && existing[i].SubApp == inc.SubApp {
				existing[i].Evidence = appendUniqueSlice(existing[i].Evidence, inc.Evidence)
				if inc.Confidence == model.ConfidenceConflict || inc.Confidence == model.ConfidenceConfirmed {
					existing[i].Confidence = inc.Confidence
				}
				merged = true
				break
			}
		}
		if !merged {
			existing = append(existing, inc)
		}
	}
	return existing
}

func appendUnique(slice []string, val string) []string {
	for _, s := range slice {
		if s == val {
			return slice
		}
	}
	return append(slice, val)
}

func appendUniqueSlice(dst, src []string) []string {
	for _, s := range src {
		dst = appendUnique(dst, s)
	}
	return dst
}
