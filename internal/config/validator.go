package config

import (
	"fmt"
	"strings"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

// Validate checks configuration completeness and enforces mode rules before scanning.
func Validate(cfg *model.ResolvedConfig, report *model.DetectionReport, dryRun bool) error {
	if strings.TrimSpace(cfg.ProjectKey) == "" {
		return fmt.Errorf("sonar.projectKey is required")
	}
	if len(cfg.Sources) == 0 {
		return fmt.Errorf("sonar.sources must contain at least one path")
	}

	if cfg.Mode == model.ModeGuided && report != nil {
		if report.HasConflicts {
			return fmt.Errorf("guided mode aborted due to conflicting detections; resolve warnings or switch to manual/auto mode")
		}
		if report.Type == "Unknown" {
			return fmt.Errorf("guided mode aborted because no supported stack was detected; provide .universal-sonar.yaml or use MODE=manual")
		}
	}

	if !dryRun {
		if strings.TrimSpace(cfg.HostURL) == "" {
			return fmt.Errorf("SONAR_HOST_URL is required when DRY_RUN is disabled")
		}
		if strings.TrimSpace(cfg.Token) == "" {
			return fmt.Errorf("SONAR_TOKEN (or SONAR_TOKEN_FILE / /run/secrets/sonar_token) is required when DRY_RUN is disabled")
		}
	}
	return nil
}
