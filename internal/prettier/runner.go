package prettier

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const defaultIgnoreContent = `node_modules/
dist/
build/
.next/
.nuxt/
coverage/
htmlcov/
.venv/
venv/
vendor/
__pycache__/
.scannerwork/
.angular/
.git/
*.min.js
`

// Options configures a Prettier format check or write run.
type Options struct {
	Write   bool
	WorkDir string
	Targets []string
	Stdout  io.Writer
	Stderr  io.Writer
}

// Run executes Prettier in check (default) or write mode against rootDir/targets.
func Run(ctx context.Context, rootDir string, opts Options) error {
	bin, baseArgs, err := resolvePrettierCommand()
	if err != nil {
		return err
	}

	absRoot, err := filepath.Abs(rootDir)
	if err != nil {
		return err
	}

	ignorePaths, err := resolveIgnorePaths(absRoot, opts.WorkDir)
	if err != nil {
		return err
	}

	modeFlag := "--check"
	if opts.Write {
		modeFlag = "--write"
	}

	args := append([]string{}, baseArgs...)
	args = append(args, modeFlag, "--ignore-unknown", "--no-error-on-unmatched-pattern")
	for _, p := range ignorePaths {
		args = append(args, "--ignore-path", p)
	}
	if len(opts.Targets) > 0 {
		args = append(args, opts.Targets...)
	} else {
		args = append(args, ".")
	}

	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = absRoot
	if opts.Stdout != nil {
		cmd.Stdout = opts.Stdout
	} else {
		cmd.Stdout = os.Stdout
	}
	if opts.Stderr != nil {
		cmd.Stderr = opts.Stderr
	} else {
		cmd.Stderr = os.Stderr
	}

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("prettier %s failed: %w", strings.TrimPrefix(modeFlag, "--"), err)
	}
	return nil
}

func resolvePrettierCommand() (string, []string, error) {
	if p, err := exec.LookPath("prettier"); err == nil {
		return p, nil, nil
	}
	if npx, err := exec.LookPath("npx"); err == nil {
		return npx, []string{"--no-install", "prettier"}, nil
	}
	return "", nil, fmt.Errorf("prettier binary not found in PATH (install prettier or run inside the universal-sonar Docker image)")
}

// resolveIgnorePaths returns ignore paths in order, preserving .gitignore when present.
func resolveIgnorePaths(absRoot, workDir string) ([]string, error) {
	var paths []string
	gitIgnore := filepath.Join(absRoot, ".gitignore")
	if info, err := os.Stat(gitIgnore); err == nil && !info.IsDir() {
		paths = append(paths, gitIgnore)
	}

	prettierIgnore, err := resolveIgnorePath(absRoot, workDir)
	if err != nil {
		return nil, err
	}
	paths = append(paths, prettierIgnore)
	return paths, nil
}

func resolveIgnorePath(absRoot, workDir string) (string, error) {
	repoIgnore := filepath.Join(absRoot, ".prettierignore")
	if info, err := os.Stat(repoIgnore); err == nil && !info.IsDir() {
		return repoIgnore, nil
	}

	if workDir == "" {
		workDir = os.TempDir()
	}
	absWorkDir, err := filepath.Abs(workDir)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(absWorkDir, 0o700); err != nil {
		return "", err
	}
	fallback := filepath.Join(absWorkDir, ".prettierignore")
	if err := os.WriteFile(fallback, []byte(defaultIgnoreContent), 0o644); err != nil {
		return "", err
	}
	return fallback, nil
}
