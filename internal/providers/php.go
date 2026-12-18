package providers

import (
	"path/filepath"
	"strings"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

type PHPProvider struct{}

func (PHPProvider) Name() string  { return "php" }
func (PHPProvider) Priority() int { return 70 }

func (PHPProvider) Detect(dir, subApp string) (*ProviderMatch, error) {
	_, hasComposer := fileExists(dir, "composer.json")
	_, hasArtisan := fileExists(dir, "artisan")
	_, hasPHPUnit := fileExists(dir, "phpunit.xml", "phpunit.xml.dist")
	if !hasComposer && !hasArtisan && !hasPHPUnit {
		return nil, nil
	}

	ev := []string{}
	if hasComposer {
		ev = append(ev, "composer.json")
	}
	if hasArtisan {
		ev = append(ev, "artisan")
	}

	m := &ProviderMatch{
		ProviderName: "php",
		Priority:     70,
		Languages: []model.Finding{{
			Name: "php", Category: "language", Confidence: model.ConfidenceConfirmed, Evidence: ev, SubApp: subApp,
		}},
	}
	if _, ok := fileExists(dir, "composer.lock"); ok {
		m.PackageManagers = append(m.PackageManagers, model.Finding{
			Name: "composer", Category: "package_manager", Confidence: model.ConfidenceConfirmed,
			Evidence: []string{"composer.lock"}, SubApp: subApp,
		})
	}

	composerText, _ := readTextLower(filepath.Join(dir, "composer.json"))
	if hasArtisan || strings.Contains(composerText, "laravel/framework") {
		fev := []string{}
		if hasArtisan {
			fev = append(fev, "artisan")
		}
		if strings.Contains(composerText, "laravel/framework") {
			fev = append(fev, "composer.json:laravel/framework")
		}
		conf := model.ConfidenceHigh
		if len(fev) > 1 {
			conf = model.ConfidenceConfirmed
		}
		m.Frameworks = append(m.Frameworks, model.Finding{
			Name: "laravel", Category: "framework", Confidence: conf, Evidence: fev, SubApp: subApp,
		})
	} else if strings.Contains(composerText, "symfony/framework-bundle") {
		m.Frameworks = append(m.Frameworks, model.Finding{
			Name: "symfony", Category: "framework", Confidence: model.ConfidenceHigh,
			Evidence: []string{"composer.json:symfony/framework-bundle"}, SubApp: subApp,
		})
	}

	if hasPHPUnit || strings.Contains(composerText, "phpunit/phpunit") {
		tev := []string{}
		if f, ok := fileExists(dir, "phpunit.xml", "phpunit.xml.dist"); ok {
			tev = append(tev, f)
		}
		if strings.Contains(composerText, "phpunit/phpunit") {
			tev = append(tev, "composer.json:phpunit/phpunit")
		}
		m.Testing = append(m.Testing, model.Finding{
			Name: "phpunit", Category: "testing", Confidence: model.ConfidenceHigh, Evidence: tev, SubApp: subApp,
		})
	}
	return m, nil
}
