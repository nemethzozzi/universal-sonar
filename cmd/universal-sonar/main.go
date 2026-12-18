package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/nemethzozzi/universal-sonar/internal/analyzer"
	"github.com/nemethzozzi/universal-sonar/internal/config"
	"github.com/nemethzozzi/universal-sonar/internal/detector"
	"github.com/nemethzozzi/universal-sonar/internal/model"
	"github.com/nemethzozzi/universal-sonar/internal/prettier"
	"github.com/nemethzozzi/universal-sonar/internal/reporting"
	"github.com/nemethzozzi/universal-sonar/internal/scanner"
)

var version = "0.1.0"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "universal-sonar error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cmd := "analyze"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		switch args[0] {
		case "analyze", "detect", "export", "format", "version", "help":
			cmd = args[0]
			args = args[1:]
		}
	} else if len(args) > 0 && (args[0] == "-h" || args[0] == "--help") {
		printUsage()
		return nil
	}

	switch cmd {
	case "version":
		fmt.Printf("universal-sonar %s\n", version)
		return nil
	case "help":
		printUsage()
		return nil
	case "detect":
		return runDetect(args)
	case "export":
		return runExport(args)
	case "format":
		return runFormat(args)
	case "analyze":
		return runAnalyze(args)
	default:
		return fmt.Errorf("unknown command %q", cmd)
	}
}

func runExport(args []string) error {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	format := fs.String("format", envOr("EXPORT_FORMAT", "json"), "export format: json or md")
	outPath := fs.String("out", envOr("EXPORT_OUT", "-"), "output file path or '-' for stdout")
	projectKey := fs.String("project-key", envOr("SONAR_PROJECT_KEY", ""), "override sonar.projectKey")
	hostURL := fs.String("host-url", envOr("SONAR_HOST_URL", ""), "SonarQube server URL")

	valueFlags := map[string]bool{"format": true, "out": true, "project-key": true, "host-url": true}
	if err := fs.Parse(reorderFlagsFirst(args, valueFlags)); err != nil {
		return err
	}

	target := resolveTarget(fs.Args())
	cfg, err := config.Resolve(target, nil, config.Options{
		ProjectKey: *projectKey,
		HostURL:    *hostURL,
		Token:      os.Getenv("SONAR_TOKEN"),
		TokenFile:  os.Getenv("SONAR_TOKEN_FILE"),
		Mode:       model.ModeManual,
	})
	if err != nil {
		return err
	}
	if err := config.Validate(cfg, nil, false); err != nil {
		return err
	}

	ctx := context.Background()
	client := scanner.NewClient(cfg.HostURL, cfg.Token)
	issues, err := client.ExportIssues(ctx, cfg.ProjectKey)
	if err != nil {
		return err
	}
	return reporting.WriteIssuesExport(*outPath, *format, cfg.ProjectKey, issues)
}

func runDetect(args []string) error {
	fs := flag.NewFlagSet("detect", flag.ContinueOnError)
	jsonOut := fs.Bool("json", false, "output detection report as JSON")
	if err := fs.Parse(reorderFlagsFirst(args, map[string]bool{})); err != nil {
		return err
	}

	target := resolveTarget(fs.Args())
	rep, err := detectAndAnalyze(target)
	if err != nil {
		return err
	}
	if *jsonOut {
		raw, err := json.MarshalIndent(rep, "", "  ")
		if err != nil {
			return err
		}
		fmt.Println(string(raw))
		return nil
	}
	reporting.PrintDetectionReport(os.Stdout, rep, nil, false)
	return nil
}

func runFormat(args []string) error {
	fs := flag.NewFlagSet("format", flag.ContinueOnError)
	write := fs.Bool("write", false, "rewrite formatted files in place instead of checking")
	workDir := fs.String("work-dir", envOr("UNIVERSAL_SONAR_WORKDIR", config.DefaultWorkDir), "writable directory for fallback ignore file")
	if err := fs.Parse(reorderFlagsFirst(args, map[string]bool{"work-dir": true})); err != nil {
		return err
	}

	rootDir, targets := resolveFormatTargets(fs.Args())
	return prettier.Run(context.Background(), rootDir, prettier.Options{
		Write:   *write,
		WorkDir: *workDir,
		Targets: targets,
	})
}

func resolveFormatTargets(positional []string) (string, []string) {
	if len(positional) == 0 {
		return resolveTarget(nil), nil
	}
	if len(positional) == 1 {
		if info, err := os.Stat(positional[0]); err == nil && info.IsDir() {
			return positional[0], nil
		}
	}
	return ".", positional
}

func runAnalyze(args []string) error {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	dryRun := fs.Bool("dry-run", envBool("DRY_RUN", false), "generate config and report without running sonar-scanner")
	debug := fs.Bool("debug", envBool("DEBUG", false), "enable verbose debug output")
	modeStr := fs.String("mode", envOr("MODE", "auto"), "configuration mode: auto, guided, manual")
	autoDetect := fs.Bool("auto-detect", envBool("AUTO_DETECT", true), "enable automatic technology detection")
	qualityGate := fs.Bool("quality-gate", envBool("QUALITY_GATE", false), "wait for server task and fail if Quality Gate does not pass")
	exportFmt := fs.String("export", envOr("EXPORT_FORMAT", ""), "export open issues after scan: json or md")
	exportOut := fs.String("out", envOr("EXPORT_OUT", "/tmp/universal-sonar/sonar-issues.json"), "output file path for --export")
	workDir := fs.String("work-dir", envOr("UNIVERSAL_SONAR_WORKDIR", config.DefaultWorkDir), "writable directory for generated config and scanner cache")
	projectKey := fs.String("project-key", envOr("SONAR_PROJECT_KEY", ""), "override sonar.projectKey")
	projectName := fs.String("project-name", envOr("SONAR_PROJECT_NAME", ""), "override sonar.projectName")
	hostURL := fs.String("host-url", envOr("SONAR_HOST_URL", ""), "SonarQube server URL")
	framework := fs.String("framework", envOr("FRAMEWORK", ""), "override detected framework")
	prettierCheck := fs.Bool("prettier", envBool("PRETTIER_CHECK", false), "run Prettier formatting check (--check) before analysis")

	valueFlags := map[string]bool{
		"mode": true, "export": true, "out": true, "work-dir": true,
		"project-key": true, "project-name": true, "host-url": true, "framework": true,
	}
	if err := fs.Parse(reorderFlagsFirst(args, valueFlags)); err != nil {
		return err
	}

	var prettierOpt *bool
	prettierFlagSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "prettier" {
			prettierFlagSet = true
		}
	})
	if prettierFlagSet || os.Getenv("PRETTIER_CHECK") != "" {
		v := *prettierCheck
		prettierOpt = &v
	}

	target := resolveTarget(fs.Args())

	mode := model.Mode(strings.ToLower(*modeStr))
	switch mode {
	case model.ModeAuto, model.ModeGuided, model.ModeManual:
	default:
		return fmt.Errorf("invalid mode %q (expected auto, guided, or manual)", *modeStr)
	}

	var rep *model.DetectionReport
	var err error
	if *autoDetect && mode != model.ModeManual {
		rep, err = detectAndAnalyze(target)
		if err != nil {
			return err
		}
	} else {
		rep = &model.DetectionReport{Project: target, Type: "Manual", Structure: "Manual"}
	}

	opts := config.Options{
		ProjectKey:  *projectKey,
		ProjectName: *projectName,
		HostURL:     *hostURL,
		Token:       os.Getenv("SONAR_TOKEN"),
		TokenFile:   os.Getenv("SONAR_TOKEN_FILE"),
		Mode:        mode,
		AutoDetect:  *autoDetect,
		Framework:   *framework,
		Sources:     os.Getenv("SONAR_SOURCES"),
		Tests:       os.Getenv("SONAR_TESTS"),
		Exclusions:  os.Getenv("SONAR_EXCLUSIONS"),
		Prettier:    prettierOpt,
	}

	cfg, err := config.Resolve(target, rep, opts)
	if err != nil {
		return err
	}
	if err := config.Validate(cfg, rep, *dryRun); err != nil {
		return err
	}

	propsPath, err := config.WriteArtifacts(*workDir, rep, cfg)
	if err != nil {
		return err
	}

	reporting.PrintDetectionReport(os.Stdout, rep, cfg, *dryRun)
	if cfg.Prettier {
		fmt.Println("Running Prettier formatting check...")
		if err := prettier.Run(context.Background(), target, prettier.Options{WorkDir: *workDir}); err != nil {
			return err
		}
	}
	if *dryRun {
		fmt.Printf("Dry run complete. Artifacts written to %s\n", *workDir)
		return nil
	}

	ctx := context.Background()
	client := scanner.NewClient(cfg.HostURL, cfg.Token)
	if _, err := client.CheckStatus(ctx); err != nil {
		return err
	}
	if created, warn, err := client.EnsureProject(ctx, cfg.ProjectKey, cfg.ProjectName); err != nil {
		return err
	} else if warn != "" {
		fmt.Fprintf(os.Stderr, "Warning: %s\n", warn)
	} else if created {
		fmt.Printf("Created SonarQube project %q (%s)\n", cfg.ProjectName, cfg.ProjectKey)
	}

	ceTaskID, err := scanner.RunScanner(ctx, target, propsPath, *workDir, cfg, *debug)
	if err != nil {
		return err
	}

	summary := &model.AnalysisSummary{
		ProjectKey:   cfg.ProjectKey,
		DashboardURL: fmt.Sprintf("%s/dashboard?id=%s", cfg.HostURL, url.QueryEscape(cfg.ProjectKey)),
		CETaskID:     ceTaskID,
	}

	if ceTaskID != "" {
		status, analysisID, err := client.WaitForCETask(ctx, ceTaskID)
		if err != nil {
			return err
		}
		summary.TaskStatus = status
		if status != "SUCCESS" {
			return fmt.Errorf("SonarQube background task %s finished with status %s", ceTaskID, status)
		}
		if analysisID != "" {
			if qg, err := client.GetQualityGate(ctx, analysisID); err == nil {
				summary.QualityGate = qg
			}
		}
	}

	if issues, err := client.ExportIssues(ctx, cfg.ProjectKey); err == nil {
		summary.OpenIssues = len(issues)
		if *exportFmt != "" {
			if err := reporting.WriteIssuesExport(*exportOut, *exportFmt, cfg.ProjectKey, issues); err != nil {
				return err
			}
			if *exportOut != "-" && *exportOut != "" {
				fmt.Printf("Exported %d issues to %s (%s)\n", len(issues), *exportOut, *exportFmt)
			}
		}
	}

	reporting.PrintAnalysisSummary(os.Stdout, summary)

	if *qualityGate && summary.QualityGate != "OK" {
		return fmt.Errorf("Quality Gate failed with status %q", summary.QualityGate)
	}
	return nil
}

func detectAndAnalyze(target string) (*model.DetectionReport, error) {
	eng := detector.NewDefaultEngine()
	rep, err := eng.Detect(target)
	if err != nil {
		return nil, err
	}
	if err := analyzer.Analyze(target, rep); err != nil {
		return nil, err
	}
	return rep, nil
}

func resolveTarget(positional []string) string {
	if len(positional) > 0 && positional[0] != "" {
		return positional[0]
	}
	if envPath := os.Getenv("PROJECT_PATH"); envPath != "" {
		return envPath
	}
	if wd, err := os.Getwd(); err == nil && (wd == "/usr/src" || wd == "/") {
		for _, m := range []string{"/app", "/work"} {
			if info, err := os.Stat(m); err == nil && info.IsDir() {
				return m
			}
		}
	}
	return "."
}

// reorderFlagsFirst moves flags before positional arguments so Go's stdlib flag parser handles both orders.
func reorderFlagsFirst(args []string, valueFlags map[string]bool) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "-") || a == "-" {
			pos = append(pos, a)
			continue
		}
		flags = append(flags, a)
		name := strings.TrimLeft(a, "-")
		if !strings.Contains(name, "=") && valueFlags[name] && i+1 < len(args) {
			i++
			flags = append(flags, args[i])
		}
	}
	return append(flags, pos...)
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := strings.TrimSpace(strings.ToLower(os.Getenv(key)))
	switch v {
	case "true", "1", "yes":
		return true
	case "false", "0", "no":
		return false
	default:
		return fallback
	}
}

func printUsage() {
	fmt.Println(`Universal Sonar — Zero-Configuration SonarQube Analysis

Usage:
  universal-sonar [analyze] [flags] [path]
  universal-sonar detect [--json] [path]
  universal-sonar export [--format json|md] [--out -|<path>] [path]
  universal-sonar format [--write] [path...]
  universal-sonar version

Flags (analyze):
  --dry-run            Generate config and report without running sonar-scanner
  --mode <mode>        auto (default), guided, manual
  --quality-gate       Wait for server task and exit non-zero if Quality Gate fails
  --prettier           Run Prettier formatting check (--check) before analysis
  --export <json|md>   Export unresolved issues after scan
  --out <path>         Output file path for --export
  --project-key <key>  Override sonar.projectKey
  --host-url <url>     SonarQube server URL
  --debug              Enable verbose scanner logs`)
}
