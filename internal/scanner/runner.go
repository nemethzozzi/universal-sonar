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
	absProjectDir, err := filepath.Abs(projectDir)
	if err != nil {
		return "", err
	}
	absPropsPath, err := filepath.Abs(propsPath)
	if err != nil {
		return "", err
	}
	absWorkDir, err := filepath.Abs(workDir)
	if err != nil {
		return "", err
	}

	scannerWorkDir := filepath.Join(absWorkDir, ".scannerwork")
	if err := os.MkdirAll(scannerWorkDir, 0o700); err != nil {
		return "", err
	}

	args := []string{
		"-Dproject.settings=" + absPropsPath,
		"-Dsonar.projectBaseDir=" + absProjectDir,
		"-Dsonar.working.directory=" + scannerWorkDir,
	}
	if debug {
		args = append(args, "-X")
	}

	cmd := exec.CommandContext(ctx, "sonar-scanner", args...)
	cmd.Dir = absProjectDir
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
