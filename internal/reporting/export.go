package reporting

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

// WriteIssuesExport writes SonarQube issues to outPath (or stdout if "-") in "json" or "md" format.
func WriteIssuesExport(outPath, format string, projectKey string, issues []model.IssueItem) error {
	var data []byte
	switch strings.ToLower(format) {
	case "json":
		payload := struct {
			Total  int               `json:"total"`
			Issues []model.IssueItem `json:"issues"`
		}{
			Total:  len(issues),
			Issues: issues,
		}
		raw, err := json.MarshalIndent(payload, "", "  ")
		if err != nil {
			return err
		}
		data = append(raw, '\n')

	case "md", "markdown":
		var b strings.Builder
		fmt.Fprintf(&b, "# SonarQube Issues — %s (%d open)\n\n", projectKey, len(issues))
		if len(issues) == 0 {
			b.WriteString("No open issues found.\n")
		} else {
			b.WriteString("| Severity | Type | File | Line | Rule | Message |\n")
			b.WriteString("| --- | --- | --- | ---: | --- | --- |\n")
			for _, iss := range issues {
				msg := strings.ReplaceAll(iss.Message, "|", "\\|")
				fmt.Fprintf(&b, "| %s | %s | `%s` | %d | `%s` | %s |\n",
					iss.Severity, iss.Type, iss.File, iss.Line, iss.Rule, msg)
			}
		}
		data = []byte(b.String())

	default:
		return fmt.Errorf("unsupported export format %q (expected json or md)", format)
	}

	if outPath == "-" || outPath == "" {
		_, err := os.Stdout.Write(data)
		return err
	}
	if dir := filepath.Dir(outPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
	}
	return os.WriteFile(outPath, data, 0o644)
}
