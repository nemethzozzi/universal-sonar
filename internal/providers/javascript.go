package providers

import (
	"fmt"
	"os"
	"path/filepath"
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
		if subApp == "." && hasStaticWebFiles(dir) {
			return &ProviderMatch{
				ProviderName: "javascript",
				Priority:     40,
				Languages: []model.Finding{{
					Name: "javascript", Category: "language", Confidence: model.ConfidencePossible,
					Evidence: []string{"static-web-files"}, SubApp: subApp,
				}},
			}, nil
		}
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

	detectJSFrameworks(dir, subApp, pkg, m)
	detectPackageManagers(dir, subApp, m)
	detectJSTesting(dir, subApp, pkg, m)
	return m, nil
}

func detectJSFrameworks(dir, subApp string, pkg *PackageJSON, m *ProviderMatch) {
	specs := []struct {
		name string
		deps []string
		cfgs []string
	}{
		{"nestjs", []string{"@nestjs/core"}, []string{"nest-cli.json"}},
		{"sveltekit", []string{"@sveltejs/kit"}, nil},
		{"svelte", []string{"svelte"}, []string{"svelte.config.js", "svelte.config.ts"}},
		{"astro", []string{"astro"}, []string{"astro.config.mjs", "astro.config.ts", "astro.config.js"}},
		{"remix", []string{"@remix-run/react", "@remix-run/node"}, []string{"remix.config.js", "remix.config.ts"}},
		{"solid", []string{"solid-js"}, nil},
		{"adonisjs", []string{"@adonisjs/core"}, []string{"adonisrc.ts", ".adonisrc.json"}},
		{"express", []string{"express"}, nil},
		{"fastify", []string{"fastify"}, nil},
		{"hono", []string{"hono"}, nil},
		{"koa", []string{"koa"}, nil},
		{"elysia", []string{"elysia"}, nil},
	}

	for _, sp := range specs {
		matchedDep := ""
		for _, dep := range sp.deps {
			if pkg.HasDep(dep) {
				matchedDep = dep
				break
			}
		}
		cfg, hasCfg := fileExists(dir, sp.cfgs...)
		if matchedDep == "" && !hasCfg {
			continue
		}
		var ev []string
		if matchedDep != "" {
			ev = append(ev, "package.json:"+matchedDep)
		}
		if hasCfg {
			ev = append(ev, cfg)
		}
		conf := model.ConfidenceHigh
		if matchedDep != "" && hasCfg {
			conf = model.ConfidenceConfirmed
		}
		m.Frameworks = append(m.Frameworks, model.Finding{
			Name: sp.name, Category: "framework", Confidence: conf, Evidence: ev, SubApp: subApp,
		})
	}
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
	runners := []struct {
		name string
		dep  string
		cfgs []string
	}{
		{"vitest", "vitest", []string{"vitest.config.ts", "vitest.config.js", "vitest.config.mts"}},
		{"jest", "jest", []string{"jest.config.ts", "jest.config.js", "jest.config.mjs"}},
		{"karma", "karma", []string{"karma.conf.js"}},
		{"playwright", "@playwright/test", []string{"playwright.config.ts", "playwright.config.js"}},
		{"cypress", "cypress", []string{"cypress.config.ts", "cypress.config.js"}},
		{"mocha", "mocha", nil},
	}

	for _, r := range runners {
		if !pkg.HasDep(r.dep) {
			continue
		}
		ev := []string{"package.json:" + r.dep}
		if cfg, ok := fileExists(dir, r.cfgs...); ok {
			ev = append(ev, cfg)
		}
		m.Testing = append(m.Testing, model.Finding{
			Name: r.name, Category: "testing", Confidence: model.ConfidenceHigh, Evidence: ev, SubApp: subApp,
		})
	}
}

func hasStaticWebFiles(dir string) bool {
	if _, ok := fileExists(dir, "index.html"); ok {
		return true
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		switch strings.ToLower(filepath.Ext(e.Name())) {
		case ".js", ".mjs", ".html":
			return true
		}
	}
	return false
}
