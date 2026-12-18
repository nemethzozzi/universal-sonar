package reporting

import (
	"fmt"
	"io"
	"strings"

	"github.com/nemethzozzi/universal-sonar/internal/config"
	"github.com/nemethzozzi/universal-sonar/internal/model"
)

// PrintDetectionReport writes a structured pre-analysis report to w.
func PrintDetectionReport(w io.Writer, rep *model.DetectionReport, cfg *model.ResolvedConfig, dryRun bool) {
	fmt.Fprintln(w, "========================================")
	fmt.Fprintln(w, "UNIVERSAL SONAR")
	fmt.Fprintln(w, "========================================")
	fmt.Fprintln(w, "[PROJECT INFORMATION]")
	fmt.Fprintf(w, "Project:   %s\n", rep.Project)
	fmt.Fprintf(w, "Type:      %s\n", rep.Type)
	fmt.Fprintf(w, "Structure: %s\n\n", rep.Structure)

	fmt.Fprintln(w, "[TECHNOLOGY DETECTION]")
	printFindings(w, "Language", rep.Languages)
	printFindings(w, "Framework", rep.Frameworks)
	printFindings(w, "Package Manager", rep.PackageManagers)
	printFindings(w, "Testing", rep.Testing)
	if rep.Coverage.Detected {
		fmt.Fprintf(w, "Coverage:        %s (%s) [%s]\n", strings.Join(rep.Coverage.Paths, ", "), rep.Coverage.Format, rep.Coverage.Status)
	} else {
		fmt.Fprintf(w, "Coverage:        Not detected [%s]\n", rep.Coverage.Status)
	}
	fmt.Fprintln(w)

	fmt.Fprintln(w, "[PROJECT STRUCTURE]")
	fmt.Fprintf(w, "Sources:  %s\n", strings.Join(rep.Sources, ", "))
	if len(rep.Tests) > 0 {
		fmt.Fprintf(w, "Tests:    %s\n", strings.Join(rep.Tests, ", "))
	}
	fmt.Fprintf(w, "Excluded: %d rules (%s...)\n\n", len(rep.Exclusions), strings.Join(firstN(rep.Exclusions, 4), ", "))

	if len(rep.Warnings) > 0 {
		fmt.Fprintln(w, "[WARNINGS]")
		for _, warn := range rep.Warnings {
			fmt.Fprintf(w, "  ! %s\n", warn)
		}
		fmt.Fprintln(w)
	}

	if cfg != nil {
		fmt.Fprintln(w, "[SONAR CONFIGURATION]")
		fmt.Fprintf(w, "Project Key:        %s\n", cfg.ProjectKey)
		fmt.Fprintf(w, "Mode:               %s\n", cfg.Mode)
		fmt.Fprintf(w, "Auto Configuration: %v\n", cfg.AutoDetect)
		if cfg.ExistingProperties != "" {
			fmt.Fprintf(w, "Existing Config:    %s\n", cfg.ExistingProperties)
		}
		if dryRun {
			fmt.Fprintln(w, "\n[GENERATED sonar-project.properties (DRY RUN)]")
			fmt.Fprint(w, config.RenderProperties(cfg))
		}
	}
	fmt.Fprintln(w, "========================================")
}

// PrintAnalysisSummary writes post-analysis results and dashboard link to w.
func PrintAnalysisSummary(w io.Writer, summary *model.AnalysisSummary) {
	fmt.Fprintln(w, "\n========================================")
	fmt.Fprintln(w, "ANALYSIS RESULT")
	fmt.Fprintln(w, "========================================")
	fmt.Fprintf(w, "Project Key:  %s\n", summary.ProjectKey)
	if summary.TaskStatus != "" {
		fmt.Fprintf(w, "Server Task:  %s\n", summary.TaskStatus)
	}
	if summary.QualityGate != "" {
		fmt.Fprintf(w, "Quality Gate: %s\n", summary.QualityGate)
	}
	fmt.Fprintf(w, "Open Issues:  %d\n", summary.OpenIssues)
	fmt.Fprintf(w, "Dashboard:    %s\n", summary.DashboardURL)
	fmt.Fprintln(w, "========================================")
}

func printFindings(w io.Writer, label string, items []model.Finding) {
	if len(items) == 0 {
		fmt.Fprintf(w, "%-16s None detected\n", label+":")
		return
	}
	parts := make([]string, 0, len(items))
	for _, it := range items {
		loc := ""
		if it.SubApp != "" && it.SubApp != "." {
			loc = "@" + it.SubApp
		}
		parts = append(parts, fmt.Sprintf("%s%s (%s)", it.Name, loc, it.Confidence))
	}
	fmt.Fprintf(w, "%-16s %s\n", label+":", strings.Join(parts, ", "))
}

func firstN(s []string, n int) []string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
