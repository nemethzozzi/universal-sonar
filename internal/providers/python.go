package providers

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

var (
	pyVersionRe       = regexp.MustCompile(`3\.(?:[89]|1[0-4])`)
	pyprojectPythonRe = regexp.MustCompile(`(?m)(?:requires-python|python_requires|python_version)\s*[:=]\s*["'][^"']*?(3\.(?:[89]|1[0-4]))`)
)

type PythonProvider struct{}

func (PythonProvider) Name() string  { return "python" }
func (PythonProvider) Priority() int { return 40 }

func (PythonProvider) Detect(dir, subApp string) (*ProviderMatch, error) {
	ev := []string{}
	var combinedText strings.Builder

	for _, name := range []string{"pyproject.toml", "requirements.txt", "requirements-ci.txt", "setup.py", "Pipfile"} {
		if _, ok := fileExists(dir, name); ok {
			ev = append(ev, name)
			if txt, ok := readTextLower(filepath.Join(dir, name)); ok {
				combinedText.WriteString(txt)
				combinedText.WriteByte('\n')
			}
		}
	}
	if len(ev) == 0 {
		return nil, nil
	}

	conf := model.ConfidenceHigh
	if len(ev) > 1 {
		conf = model.ConfidenceConfirmed
	}

	m := &ProviderMatch{
		ProviderName:  "python",
		Priority:      40,
		PythonVersion: detectPythonVersion(dir),
		Languages: []model.Finding{{
			Name: "python", Category: "language", Confidence: conf, Evidence: ev, SubApp: subApp,
		}},
	}

	combined := combinedText.String()
	for _, fw := range []string{"fastapi", "flask", "litestar", "tornado", "aiohttp", "sanic"} {
		if hasPythonDep(combined, fw) {
			m.Frameworks = append(m.Frameworks, model.Finding{
				Name: fw, Category: "framework", Confidence: model.ConfidenceHigh,
				Evidence: []string{"dependency:" + fw}, SubApp: subApp,
			})
		}
	}

	if _, hasPytestIni := fileExists(dir, "pytest.ini", "conftest.py"); hasPytestIni || strings.Contains(combined, "pytest") {
		tev := []string{}
		if f, ok := fileExists(dir, "pytest.ini", "conftest.py"); ok {
			tev = append(tev, f)
		}
		if strings.Contains(combined, "pytest") {
			tev = append(tev, "dependency:pytest")
		}
		m.Testing = append(m.Testing, model.Finding{
			Name: "pytest", Category: "testing", Confidence: model.ConfidenceHigh, Evidence: tev, SubApp: subApp,
		})
	}

	return m, nil
}

func hasPythonDep(combinedLower, pkg string) bool {
	re := regexp.MustCompile(`(?m)(?:^|[^a-z0-9_-])` + regexp.QuoteMeta(pkg) + `(?:$|[^a-z0-9_-])`)
	return re.MatchString(combinedLower)
}

func detectPythonVersion(dir string) string {
	if raw, ok := readTextLower(filepath.Join(dir, ".python-version")); ok {
		if match := pyVersionRe.FindString(raw); match != "" {
			return match
		}
	}
	if raw, ok := readTextLower(filepath.Join(dir, "pyproject.toml")); ok {
		if matches := pyprojectPythonRe.FindStringSubmatch(raw); len(matches) > 1 {
			return matches[1]
		}
	}
	return ""
}
