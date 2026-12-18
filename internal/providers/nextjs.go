package providers

import "github.com/nemethzozzi/universal-sonar/internal/model"

type NextJSProvider struct{}

func (NextJSProvider) Name() string  { return "nextjs" }
func (NextJSProvider) Priority() int { return 100 }

func (NextJSProvider) Detect(dir, subApp string) (*ProviderMatch, error) {
	pkg, hasPkg := readPackageJSON(dir)
	cfg, hasCfg := fileExists(dir, "next.config.ts", "next.config.js", "next.config.mjs")
	hasDep := hasPkg && pkg.HasDep("next")

	if !hasCfg && !hasDep {
		return nil, nil
	}

	ev := []string{}
	if hasDep {
		ev = append(ev, "package.json:next")
	}
	if hasCfg {
		ev = append(ev, cfg)
	}
	conf := model.ConfidenceHigh
	if hasDep && hasCfg {
		conf = model.ConfidenceConfirmed
	}

	return &ProviderMatch{
		ProviderName: "nextjs",
		Priority:     100,
		Subsumes:     []string{"react"},
		Frameworks: []model.Finding{{
			Name: "nextjs", Category: "framework", Confidence: conf, Evidence: ev, SubApp: subApp,
		}},
	}, nil
}
