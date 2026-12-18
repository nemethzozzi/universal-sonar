package scanner

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/nemethzozzi/universal-sonar/internal/model"
)

// RunScanner executes the SonarScanner CLI against projectDir using propsPath and a writable workDir.
// Credentials are passed via process environment, never via command arguments or property files.
func RunScanner(ctx context.Context, projectDir, propsPath, workDir string, cfg *model.ResolvedConfig, debug bool) (ceTaskID string, err error) {
	scannerWorkDir := filepath.Join(workDir, ".scannerwork")
	if err := os.MkdirAll(scannerWorkDir, 0o755); err != nil {
		return "", err
	}

	args := []string{
		"-Dproject.settings=" + propsPath,
		"-Dsonar.projectBaseDir=" + projectDir,
		"-Dsonar.working.directory=" + scannerWorkDir,
	}
	if debug {
		args = append(args, "-X")
	}

	cmd := exec.CommandContext(ctx, "sonar-scanner", args...)
	cmd.Dir = projectDir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = append(os.Environ(),
		"SONAR_HOST_URL="+cfg.HostURL,
		"SONAR_TOKEN="+cfg.Token,
	)

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("sonar-scanner failed: %w", err)
	}

	return readCETaskID(filepath.Join(scannerWorkDir, "report-task.txt")), nil
}

func readCETaskID(reportTaskPath string) string {
	f, err := os.Open(reportTaskPath)
	if err != nil {
		return ""
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "ceTaskId=") {
			return strings.TrimPrefix(line, "ceTaskId=")
		}
	}
	return ""
}
