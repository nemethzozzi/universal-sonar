package providers

import "github.com/nemethzozzi/universal-sonar/internal/model"

type ReactProvider struct{}

func (ReactProvider) Name() string  { return "react" }
func (ReactProvider) Priority() int { return 80 }

func (ReactProvider) Detect(dir, subApp string) (*ProviderMatch, error) {
	pkg, ok := readPackageJSON(dir)
	if !ok || !pkg.HasDep("react") {
		return nil, nil
	}

	ev := []string{"package.json:react"}
	conf := model.ConfidenceHigh
	if pkg.HasDep("react-dom") {
		ev = append(ev, "package.json:react-dom")
		conf = model.ConfidenceConfirmed
	}
	if viteCfg, ok := fileExists(dir, "vite.config.ts", "vite.config.js", "vite.config.mts"); ok {
		ev = append(ev, viteCfg)
		conf = model.ConfidenceConfirmed
	}

	return &ProviderMatch{
		ProviderName: "react",
		Priority:     80,
		Frameworks: []model.Finding{{
			Name: "react", Category: "framework", Confidence: conf, Evidence: ev, SubApp: subApp,
		}},
	}, nil
}
