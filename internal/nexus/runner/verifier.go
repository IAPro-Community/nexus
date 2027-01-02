package runner

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/executil"
)

// VerificationEngine executes concrete gates against the package workspace.
type VerificationEngine struct{}

func NewVerificationEngine() *VerificationEngine { return &VerificationEngine{} }

// dangerousPatterns matches shell metacharacters that enable injection.
var dangerousPatterns = regexp.MustCompile(`\||;|&&|\|\||>|<|>>|<<|` + "`" + `|\$\(|\$\{|\n|\r`)

// dangerousCommands blocks known destructive commands regardless of context.
var dangerousCommands = regexp.MustCompile(`(?i)^\s*(rm\s|dd\s|mkfs|shutdown(\s|$)|reboot(\s|$)|:\(\)\s*\{)`) //nolint:gocritic

// validateCommand rejects shell commands that contain dangerous metacharacters
// or match known destructive command patterns. It returns nil for valid commands.
func validateCommand(cmd string) error {
	if strings.TrimSpace(cmd) == "" {
		return errors.New("empty command")
	}
	if dangerousCommands.MatchString(cmd) {
		return errors.New("command matches a dangerous pattern")
	}
	if dangerousPatterns.MatchString(cmd) {
		return errors.New("command contains disallowed shell metacharacters")
	}
	return nil
}

// RunVerification executes each approved command through the platform shell so
// quoting and package-manager syntax behave consistently on Unix and Windows.
func (v *VerificationEngine) RunVerification(ctx context.Context, workspace string, commands []string) []VerificationResult {
	workspace = filepath.Clean(strings.TrimSpace(workspace))
	startHead, startFingerprint := workspaceVerificationState(ctx, workspace)
	finish := func(results []VerificationResult) []VerificationResult {
		endHead, endFingerprint := workspaceVerificationState(ctx, workspace)
		stable := startHead == endHead && startFingerprint == endFingerprint
		for i := range results {
			results[i].Workspace = workspace
			results[i].WorkspaceHead = endHead
			results[i].WorkspaceFingerprint = endFingerprint
			results[i].WorkspaceStable = stable
		}
		return results
	}
	var results []VerificationResult
	setupCommand := lockedPackageDependencySetup(workspace, commands)
	setup := packageDependencySetup(workspace, commands)
	if len(setup) == 0 && len(setupCommand) > 0 && verificationPathExists(filepath.Join(workspace, "node_modules", ".bin")) {
		results = append(results, VerificationResult{
			Command: strings.Join(setupCommand, " "), Passed: true, Skipped: true,
			OutputSnippet: "Skipped: node_modules/.bin already exists.",
			VerifiedAt:    time.Now().UTC(), Source: VerificationSourceDependencySetupSkipped,
		})
	}
	if len(setup) > 0 {
		started := time.Now()
		setupCommand := strings.Join(setup, " ")
		cmd := platformShellCommand(ctx, strings.Join(setup, " "))
		executil.HideConsoleWindow(cmd)
		cmd.Dir = workspace
		out, err := cmd.CombinedOutput()
		if err != nil {
			snippet := string(out)
			if len(snippet) > 8192 {
				snippet = snippet[len(snippet)-8192:]
			}
			exitCode := -1
			if exitErr, ok := err.(*exec.ExitError); ok {
				exitCode = exitErr.ExitCode()
			}
			return finish([]VerificationResult{{
				Command:       setupCommand,
				Passed:        false,
				ExitCode:      exitCode,
				OutputSnippet: snippet,
				DurationMs:    time.Since(started).Milliseconds(),
				VerifiedAt:    time.Now().UTC(),
				Source:        VerificationSourceCommandExecution,
			}})
		}
		setupOutput := string(out)
		if len(setupOutput) > 8192 {
			setupOutput = setupOutput[len(setupOutput)-8192:]
		}
		results = append(results, VerificationResult{
			Command: setupCommand, Passed: true, ExitCode: 0,
			OutputSnippet: setupOutput, DurationMs: time.Since(started).Milliseconds(),
			VerifiedAt: time.Now().UTC(), Source: VerificationSourceCommandExecution,
		})
	}
	for _, cmdStr := range commands {
		cmdStr = strings.TrimSpace(cmdStr)
		if cmdStr == "" {
			continue
		}
		if err := validateCommand(cmdStr); err != nil {
			results = append(results, VerificationResult{
				Command: cmdStr, Passed: false, ExitCode: -1,
				OutputSnippet: "blocked by command validation: " + err.Error(),
				DurationMs:    0, VerifiedAt: time.Now().UTC(),
				Source: VerificationSourceCommandExecution,
			})
			break
		}
		start := time.Now()
		cmd := platformShellCommand(ctx, cmdStr)
		executil.HideConsoleWindow(cmd)
		cmd.Dir = workspace
		out, err := cmd.CombinedOutput()
		dur := time.Since(start).Milliseconds()
		exitCode, passed := 0, err == nil
		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				exitCode = exitErr.ExitCode()
			} else {
				exitCode = -1
			}
		}
		snippet := string(out)
		if len(snippet) > 8192 {
			snippet = snippet[len(snippet)-8192:]
		}
		results = append(results, VerificationResult{Command: cmdStr, Passed: passed, ExitCode: exitCode, OutputSnippet: snippet, DurationMs: dur, VerifiedAt: time.Now().UTC(), Source: VerificationSourceCommandExecution})
		if !passed {
			break
		}
	}
	return finish(results)
}

// WorkspaceVerificationFingerprint represents the changed and untracked file
// contents visible to the verification engine. A clean tree has an empty
// fingerprint; callers should also compare the HEAD recorded with the result.
func WorkspaceVerificationFingerprint(ctx context.Context, workspace string) string {
	return snapshotFingerprint(workspaceMutationSnapshot(ctx, workspace))
}

func workspaceVerificationState(ctx context.Context, workspace string) (head, fingerprint string) {
	if workspace == "" || workspace == "." {
		return "", ""
	}
	return gitText(ctx, workspace, "rev-parse", "HEAD"), WorkspaceVerificationFingerprint(ctx, workspace)
}

func packageDependencySetup(workspace string, commands []string) []string {
	workspace = strings.TrimSpace(workspace)
	if workspace == "" || verificationPathExists(filepath.Join(workspace, "node_modules", ".bin")) {
		return nil
	}
	return lockedPackageDependencySetup(workspace, commands)
}

func lockedPackageDependencySetup(workspace string, commands []string) []string {
	workspace = strings.TrimSpace(workspace)
	if workspace == "" || !verificationFileExists(filepath.Join(workspace, "package.json")) {
		return nil
	}
	for _, command := range commands {
		fields := strings.Fields(strings.TrimSpace(command))
		if len(fields) == 0 {
			continue
		}
		switch strings.ToLower(fields[0]) {
		case "npm", "npx":
			if verificationFileExists(filepath.Join(workspace, "package-lock.json")) || verificationFileExists(filepath.Join(workspace, "npm-shrinkwrap.json")) {
				return []string{"npm", "ci", "--ignore-scripts"}
			}
		case "yarn":
			if verificationFileExists(filepath.Join(workspace, "yarn.lock")) {
				return []string{"yarn", "install", "--frozen-lockfile", "--ignore-scripts"}
			}
		case "pnpm":
			if verificationFileExists(filepath.Join(workspace, "pnpm-lock.yaml")) {
				return []string{"pnpm", "install", "--frozen-lockfile", "--ignore-scripts"}
			}
		case "bun":
			if verificationFileExists(filepath.Join(workspace, "bun.lock")) || verificationFileExists(filepath.Join(workspace, "bun.lockb")) {
				return []string{"bun", "install", "--frozen-lockfile", "--ignore-scripts"}
			}
		}
	}
	return nil
}

func verificationFileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func verificationPathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func platformShellCommand(ctx context.Context, command string) *exec.Cmd {
	if runtime.GOOS == "windows" {
		switch strings.TrimSpace(strings.ToLower(command)) {
		case "true":
			command = "exit /b 0"
		case "false":
			command = "exit /b 1"
		}
		return exec.CommandContext(ctx, "cmd.exe", "/d", "/s", "/c", command)
	}
	return exec.CommandContext(ctx, "/bin/sh", "-c", command)
}
