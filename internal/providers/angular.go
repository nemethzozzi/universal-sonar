package providers

import "github.com/nemethzozzi/universal-sonar/internal/model"

type AngularProvider struct{}

func (AngularProvider) Name() string  { return "angular" }
func (AngularProvider) Priority() int { return 80 }

func (AngularProvider) Detect(dir, subApp string) (*ProviderMatch, error) {
	pkg, hasPkg := readPackageJSON(dir)
	cfg, hasCfg := fileExists(dir, "angular.json")
	hasDep := hasPkg && pkg.HasDep("@angular/core")

	if !hasCfg && !hasDep {
		return nil, nil
	}

	ev := []string{}
	if hasDep {
		ev = append(ev, "package.json:@angular/core")
	}
	if hasCfg {
		ev = append(ev, cfg)
	}
	conf := model.ConfidenceHigh
	if hasDep && hasCfg {
		conf = model.ConfidenceConfirmed
	}

	return &ProviderMatch{
		ProviderName: "angular",
		Priority:     80,
		Frameworks: []model.Finding{{
			Name: "angular", Category: "framework", Confidence: conf, Evidence: ev, SubApp: subApp,
		}},
	}, nil
}
