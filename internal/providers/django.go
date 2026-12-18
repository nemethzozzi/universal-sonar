package providers

import (
	"path/filepath"
	"strings"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

type DjangoProvider struct{}

func (DjangoProvider) Name() string  { return "django" }
func (DjangoProvider) Priority() int { return 90 }

func (DjangoProvider) Detect(dir, subApp string) (*ProviderMatch, error) {
	_, hasManage := fileExists(dir, "manage.py")
	hasDep := false
	ev := []string{}
	if hasManage {
		ev = append(ev, "manage.py")
	}
	for _, f := range []string{"pyproject.toml", "requirements.txt", "requirements-ci.txt"} {
		if txt, ok := readTextLower(filepath.Join(dir, f)); ok && strings.Contains(txt, "django") {
			hasDep = true
			ev = append(ev, f+":django")
		}
	}
	if !hasManage && !hasDep {
		return nil, nil
	}

	conf := model.ConfidenceHigh
	if hasManage && hasDep {
		conf = model.ConfidenceConfirmed
	}

	return &ProviderMatch{
		ProviderName: "django",
		Priority:     90,
		Frameworks: []model.Finding{{
			Name: "django", Category: "framework", Confidence: conf, Evidence: ev, SubApp: subApp,
		}},
	}, nil
}
