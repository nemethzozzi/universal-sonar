package providers

import "github.com/nemethzozzi/universal-sonar/internal/model"

type VueProvider struct{}

func (VueProvider) Name() string  { return "vue" }
func (VueProvider) Priority() int { return 80 }

func (VueProvider) Detect(dir, subApp string) (*ProviderMatch, error) {
	pkg, hasPkg := readPackageJSON(dir)
	cfg, hasCfg := fileExists(dir, "vue.config.js", "nuxt.config.ts", "nuxt.config.js")
	hasVue := hasPkg && pkg.HasDep("vue")
	hasNuxt := hasPkg && pkg.HasDep("nuxt")

	if !hasCfg && !hasVue && !hasNuxt {
		return nil, nil
	}

	ev := []string{}
	if hasNuxt {
		ev = append(ev, "package.json:nuxt")
	}
	if hasVue {
		ev = append(ev, "package.json:vue")
	}
	if hasCfg {
		ev = append(ev, cfg)
	}

	name := "vue"
	if hasNuxt || cfg == "nuxt.config.ts" || cfg == "nuxt.config.js" {
		name = "nuxt"
	}
	conf := model.ConfidenceHigh
	if len(ev) > 1 {
		conf = model.ConfidenceConfirmed
	}

	return &ProviderMatch{
		ProviderName: "vue",
		Priority:     80,
		Frameworks: []model.Finding{{
			Name: name, Category: "framework", Confidence: conf, Evidence: ev, SubApp: subApp,
		}},
	}, nil
}
