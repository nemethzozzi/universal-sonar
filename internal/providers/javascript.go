package providers

import (
	"fmt"
	"strings"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

type JavaScriptProvider struct{}

func (JavaScriptProvider) Name() string  { return "javascript" }
func (JavaScriptProvider) Priority() int { return 40 }

func (JavaScriptProvider) Detect(dir, subApp string) (*ProviderMatch, error) {
	pkg, hasPkg := readPackageJSON(dir)
	_, hasTSConfig := fileExists(dir, "tsconfig.json")
	if !hasPkg && !hasTSConfig {
		return nil, nil
	}

	m := &ProviderMatch{ProviderName: "javascript", Priority: 40}

	hasTS := hasTSConfig || pkg.HasDep("typescript")
	if hasTS {
		ev := []string{}
		if hasTSConfig {
			ev = append(ev, "tsconfig.json")
		}
		if pkg.HasDep("typescript") {
			ev = append(ev, "package.json:typescript")
		}
		conf := model.ConfidenceHigh
		if len(ev) > 1 {
			conf = model.ConfidenceConfirmed
		}
		m.Languages = append(m.Languages, model.Finding{
			Name: "typescript", Category: "language", Confidence: conf, Evidence: ev, SubApp: subApp,
		})
	}
	if hasPkg {
		m.Languages = append(m.Languages, model.Finding{
			Name: "javascript", Category: "language", Confidence: model.ConfidenceConfirmed,
			Evidence: []string{"package.json"}, SubApp: subApp,
		})
	}

	detectPackageManagers(dir, subApp, m)
	detectJSTesting(dir, subApp, pkg, m)
	return m, nil
}

func detectPackageManagers(dir, subApp string, m *ProviderMatch) {
	lockfiles := []struct {
		file string
		name string
	}{
		{"pnpm-lock.yaml", "pnpm"},
		{"yarn.lock", "yarn"},
		{"bun.lock", "bun"},
		{"bun.lockb", "bun"},
		{"package-lock.json", "npm"},
	}

	found := map[string][]string{}
	for _, lf := range lockfiles {
		if _, ok := fileExists(dir, lf.file); ok {
			found[lf.name] = append(found[lf.name], lf.file)
		}
	}

	if len(found) == 0 {
		return
	}
	if len(found) > 1 {
		names := make([]string, 0, len(found))
		evs := make([]string, 0, len(found))
		for k, files := range found {
			names = append(names, k)
			evs = append(evs, files...)
		}
		m.HasConflicts = true
		m.Warnings = append(m.Warnings, fmt.Sprintf("Multiple lockfiles detected (%s); package manager is ambiguous", strings.Join(evs, ", ")))
		m.PackageManagers = append(m.PackageManagers, model.Finding{
			Name: strings.Join(names, "/"), Category: "package_manager", Confidence: model.ConfidenceConflict,
			Evidence: evs, SubApp: subApp,
		})
		return
	}

	for name, files := range found {
		m.PackageManagers = append(m.PackageManagers, model.Finding{
			Name: name, Category: "package_manager", Confidence: model.ConfidenceConfirmed,
			Evidence: files, SubApp: subApp,
		})
	}
}

func detectJSTesting(dir, subApp string, pkg *PackageJSON, m *ProviderMatch) {
	if pkg.HasDep("vitest") {
		ev := []string{"package.json:vitest"}
		if cfg, ok := fileExists(dir, "vitest.config.ts", "vitest.config.js", "vitest.config.mts"); ok {
			ev = append(ev, cfg)
		}
		m.Testing = append(m.Testing, model.Finding{
			Name: "vitest", Category: "testing", Confidence: model.ConfidenceHigh, Evidence: ev, SubApp: subApp,
		})
	}
	if pkg.HasDep("jest") {
		ev := []string{"package.json:jest"}
		if cfg, ok := fileExists(dir, "jest.config.ts", "jest.config.js", "jest.config.mjs"); ok {
			ev = append(ev, cfg)
		}
		m.Testing = append(m.Testing, model.Finding{
			Name: "jest", Category: "testing", Confidence: model.ConfidenceHigh, Evidence: ev, SubApp: subApp,
		})
	}
	if pkg.HasDep("karma") {
		ev := []string{"package.json:karma"}
		if cfg, ok := fileExists(dir, "karma.conf.js"); ok {
			ev = append(ev, cfg)
		}
		m.Testing = append(m.Testing, model.Finding{
			Name: "karma", Category: "testing", Confidence: model.ConfidenceHigh, Evidence: ev, SubApp: subApp,
		})
	}
	if pkg.HasDep("@playwright/test") {
		m.Testing = append(m.Testing, model.Finding{
			Name: "playwright", Category: "testing", Confidence: model.ConfidenceHigh,
			Evidence: []string{"package.json:@playwright/test"}, SubApp: subApp,
		})
	}
}
