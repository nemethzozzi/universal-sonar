package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

const DefaultWorkDir = "/tmp/universal-sonar"

// RenderProperties formats a ResolvedConfig as sonar-project.properties content.
func RenderProperties(cfg *model.ResolvedConfig) string {
	var b strings.Builder
	fmt.Fprintf(&b, "sonar.projectKey=%s\n", cfg.ProjectKey)
	fmt.Fprintf(&b, "sonar.projectName=%s\n", cfg.ProjectName)
	fmt.Fprintf(&b, "sonar.sources=%s\n", strings.Join(cfg.Sources, ","))
	if len(cfg.Tests) > 0 {
		fmt.Fprintf(&b, "sonar.tests=%s\n", strings.Join(cfg.Tests, ","))
	}
	if len(cfg.Exclusions) > 0 {
		fmt.Fprintf(&b, "sonar.exclusions=%s\n", strings.Join(cfg.Exclusions, ","))
	}
	if len(cfg.Tests) > 0 && len(cfg.TestInclusions) > 0 {
		fmt.Fprintf(&b, "sonar.test.inclusions=%s\n", strings.Join(cfg.TestInclusions, ","))
	}
	if cfg.PythonVersion != "" {
		fmt.Fprintf(&b, "sonar.python.version=%s\n", cfg.PythonVersion)
	}
	if len(cfg.LCOVPaths) > 0 {
		fmt.Fprintf(&b, "sonar.javascript.lcov.reportPaths=%s\n", strings.Join(cfg.LCOVPaths, ","))
	}
	if len(cfg.PythonCoveragePaths) > 0 {
		fmt.Fprintf(&b, "sonar.python.coverage.reportPaths=%s\n", strings.Join(cfg.PythonCoveragePaths, ","))
	}
	if len(cfg.PHPCoveragePaths) > 0 {
		fmt.Fprintf(&b, "sonar.php.coverage.reportPaths=%s\n", strings.Join(cfg.PHPCoveragePaths, ","))
	}
	if len(cfg.GoCoveragePaths) > 0 {
		fmt.Fprintf(&b, "sonar.go.coverage.reportPaths=%s\n", strings.Join(cfg.GoCoveragePaths, ","))
	}
	fmt.Fprintf(&b, "sonar.sourceEncoding=%s\n", cfg.SourceEncoding)

	keys := make([]string, 0, len(cfg.ExtraProperties))
	for k := range cfg.ExtraProperties {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "%s=%s\n", k, cfg.ExtraProperties[k])
	}
	return b.String()
}

// WriteArtifacts writes detection-report.json, resolved-config.yaml, and sonar-project.properties to workDir.
func WriteArtifacts(workDir string, report *model.DetectionReport, cfg *model.ResolvedConfig) (string, error) {
	if err := os.MkdirAll(workDir, 0o700); err != nil {
		return "", err
	}

	if report != nil {
		repBytes, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(workDir, "detection-report.json"), repBytes, 0o644); err != nil {
			return "", err
		}
	}

	yamlBytes, err := yaml.Marshal(cfg)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(workDir, "resolved-config.yaml"), yamlBytes, 0o600); err != nil {
		return "", err
	}

	propsPath := filepath.Join(workDir, "sonar-project.properties")
	if err := os.WriteFile(propsPath, []byte(RenderProperties(cfg)), 0o644); err != nil {
		return "", err
	}
	return propsPath, nil
}
