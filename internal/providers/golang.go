package providers

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

type GoProvider struct{}

func (GoProvider) Name() string  { return "go" }
func (GoProvider) Priority() int { return 50 }

func (GoProvider) Detect(dir, subApp string) (*ProviderMatch, error) {
	if _, ok := fileExists(dir, "go.mod"); !ok {
		return nil, nil
	}

	m := &ProviderMatch{
		ProviderName: "go",
		Priority:     50,
		Languages: []model.Finding{{
			Name: "go", Category: "language", Confidence: model.ConfidenceConfirmed,
			Evidence: []string{"go.mod"}, SubApp: subApp,
		}},
	}

	if hasGoTestFiles(dir) {
		m.Testing = append(m.Testing, model.Finding{
			Name: "go-test", Category: "testing", Confidence: model.ConfidenceHigh,
			Evidence: []string{"*_test.go"}, SubApp: subApp,
		})
	}
	return m, nil
}

func hasGoTestFiles(dir string) bool {
	found := false
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == "vendor" || strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), "_test.go") {
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}
