package providers

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

// ProviderMatch holds findings produced by a single technology provider for a directory.
type ProviderMatch struct {
	ProviderName    string
	Priority        int
	Subsumes        []string // lower-priority framework names subsumed as primary (metadata kept)
	Languages       []model.Finding
	Frameworks      []model.Finding
	PackageManagers []model.Finding
	Testing         []model.Finding
	PythonVersion   string
	Warnings        []string
	HasConflicts    bool
}

// Provider detects a specific web technology inside a directory.
type Provider interface {
	Name() string
	Priority() int
	Detect(dir string, subApp string) (*ProviderMatch, error)
}

// DefaultProviders returns all built-in MVP providers ordered from highest to lowest priority.
func DefaultProviders() []Provider {
	return []Provider{
		NextJSProvider{},
		DjangoProvider{},
		ReactProvider{},
		VueProvider{},
		AngularProvider{},
		PHPProvider{},
		GoProvider{},
		JavaScriptProvider{},
		PythonProvider{},
	}
}

// PackageJSON captures the relevant subset of a Node package.json file.
type PackageJSON struct {
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

func (p *PackageJSON) HasDep(name string) bool {
	if p == nil {
		return false
	}
	if _, ok := p.Dependencies[name]; ok {
		return true
	}
	_, ok := p.DevDependencies[name]
	return ok
}

func readPackageJSON(dir string) (*PackageJSON, bool) {
	raw, err := os.ReadFile(filepath.Join(dir, "package.json"))
	if err != nil {
		return nil, false
	}
	var pkg PackageJSON
	if err := json.Unmarshal(raw, &pkg); err != nil {
		return nil, false
	}
	return &pkg, true
}

func fileExists(dir string, names ...string) (string, bool) {
	for _, n := range names {
		if info, err := os.Stat(filepath.Join(dir, n)); err == nil && !info.IsDir() {
			return n, true
		}
	}
	return "", false
}

func readTextLower(path string) (string, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	return strings.ToLower(string(raw)), true
}
