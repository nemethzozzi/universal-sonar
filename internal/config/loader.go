package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

// LoadProjectFileConfig loads `.universal-sonar.yaml` (or `.yml`) if present in rootDir.
func LoadProjectFileConfig(rootDir string) (*model.ProjectFileConfig, string, error) {
	for _, name := range []string{".universal-sonar.yaml", ".universal-sonar.yml"} {
		p := filepath.Join(rootDir, name)
		raw, err := os.ReadFile(p)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, "", err
		}
		var cfg model.ProjectFileConfig
		if err := yaml.Unmarshal(raw, &cfg); err != nil {
			return nil, "", err
		}
		return &cfg, p, nil
	}
	return nil, "", nil
}

// FindExistingSonarProperties checks standard locations for an existing sonar-project.properties.
func FindExistingSonarProperties(rootDir string) (map[string]string, string, error) {
	for _, rel := range []string{"sonar-project.properties", "sonarqube/sonar-project.properties"} {
		p := filepath.Join(rootDir, rel)
		raw, err := os.ReadFile(p)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, "", err
		}
		return parseProperties(string(raw)), p, nil
	}
	return nil, "", nil
}

func parseProperties(content string) map[string]string {
	props := map[string]string{}
	sc := bufio.NewScanner(strings.NewReader(content))
	var acc strings.Builder
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if acc.Len() == 0 && (line == "" || strings.HasPrefix(line, "#")) {
			continue
		}
		if strings.HasSuffix(line, "\\") {
			acc.WriteString(strings.TrimSuffix(line, "\\"))
			continue
		}
		acc.WriteString(line)
		full := acc.String()
		acc.Reset()

		if k, v, ok := strings.Cut(full, "="); ok {
			props[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return props
}
