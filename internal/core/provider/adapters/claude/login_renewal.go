package claude

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	sdkproviders "github.com/IAPro-Community/IAPro-SDK/providers"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/provider/oauthutil"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/executil"
	"github.com/IAPro-Community/nexus/internal/runtime"
)

const (
	diagnosticAuthRequired  = "AUTH_REQUIRED"
	diagnosticRenewalFailed = "RENEWAL_FAILED"

	// claudeRenewalTimeout is independent from the usage read. The provider
	// rotates the refresh token, so killing the CLI between the answer and the
	// write of the credentials file would log the account out.
	claudeRenewalTimeout = 45 * time.Second
	// claudeRenewalBackoff keeps the one-minute quota monitor from starting the
	// CLI again for an account that has just failed.
	claudeRenewalBackoff = 5 * time.Minute
	claudeRenewalMarker  = ".nexus-login-renewal"
	claudeRenewalPoll    = 100 * time.Millisecond
)

var (
	errClaudeLoginRequired  = errors.New("the Claude login is no longer valid; login required")
	errClaudeSessionActive  = errors.New("the Claude login expired while a session is active; that session renews it on its next request")
	errClaudeBinaryMissing  = errors.New("the Claude login expired and the claude binary was not found to renew it")
	errClaudeRenewalFailed  = errors.New("the Claude login expired and the official CLI did not renew it")
	errClaudeRenewalPending = errors.New("the Claude login renewal is still running")

	// runOfficialRenewal is replaced in tests.
	runOfficialRenewal = renewWithOfficialCLI
)

// renewClaudeLogin returns valid credentials for an expired login, letting the
// official CLI perform the renewal. Nexus does not call the token endpoint: it
// answers 429 to third-party renewals, and two writers of a rotating refresh
// token can invalidate each other.
func renewClaudeLogin(ctx context.Context, profileName, home string) (claudeOAuthCredential, error) {
	type result struct {
		credential claudeOAuthCredential
		err        error
	}
	done := make(chan result, 1)
	go func() {
		credential, err := renewClaudeLoginLocked(ctx, profileName, home)
		done <- result{credential, err}
	}()
	select {
	case r := <-done:
		return r.credential, r.err
	case <-ctx.Done():
		return claudeOAuthCredential{}, errClaudeRenewalPending
	}
}

func renewClaudeLoginLocked(ctx context.Context, profileName, home string) (claudeOAuthCredential, error) {
	lock := oauthutil.MutexFor(home)
	lock.Lock()
	defer lock.Unlock()

	// Another reader may have finished the renewal while this one waited.
	if credential, valid, err := currentClaudeLogin(home); valid || err != nil {
		return credential, err
	}
	if ctx.Err() != nil {
		return claudeOAuthCredential{}, errClaudeRenewalPending
	}
	active, err := profilepolicy.HasActiveSession("claude", profileName)
	if err != nil {
		return claudeOAuthCredential{}, fmt.Errorf("%w: active sessions could not be verified", errClaudeRenewalFailed)
	}
	if active {
		return claudeOAuthCredential{}, errClaudeSessionActive
	}

	marker := filepath.Join(home, ".claude", claudeRenewalMarker)
	claimed, previous := claimClaudeRenewal(marker, time.Now())
	if !claimed {
		return awaitClaudeRenewal(ctx, home, marker, previous)
	}
	runErr := runOfficialRenewal(home)
	credential, valid, err := currentClaudeLogin(home)
	if valid {
		_ = os.Remove(marker)
		return credential, nil
	}
	if err == nil {
		err = errClaudeRenewalFailed
		if errors.Is(runErr, errClaudeBinaryMissing) {
			err = errClaudeBinaryMissing
		}
	}
	_ = os.WriteFile(marker, []byte(renewalDiagnostic(err)+"\n"), 0o600)
	return claudeOAuthCredential{}, err
}

// currentClaudeLogin re-reads the credentials file. The official CLI empties
// the tokens of a login the provider rejected, which is the only reliable
// signal that a person must log in again.
func currentClaudeLogin(home string) (claudeOAuthCredential, bool, error) {
	credential, found, err := readClaudeOAuthCredentials(home)
	if err != nil {
		return credential, false, err
	}
	if !found || credential.RefreshToken == "" {
		return credential, false, errClaudeLoginRequired
	}
	return credential, credential.AccessToken != "" && !credential.expired(time.Now()), nil
}

// claimClaudeRenewal takes the cross-process attempt marker. While it is
// younger than the backoff it reports the previous outcome, empty when that
// attempt is still running. The CLI has its own credentials lock, so the small
// window in which two processes replace a stale marker costs one extra run.
func claimClaudeRenewal(marker string, now time.Time) (bool, string) {
	if info, err := os.Stat(marker); err == nil {
		if age := now.Sub(info.ModTime()); age >= 0 && age < claudeRenewalBackoff {
			raw, _ := os.ReadFile(marker)
			return false, strings.TrimSpace(string(raw))
		}
		_ = os.Remove(marker)
	}
	file, err := os.OpenFile(marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) {
		return false, ""
	}
	if err == nil {
		_ = file.Close()
	}
	return true, ""
}

// awaitClaudeRenewal follows an attempt owned by another process.
func awaitClaudeRenewal(ctx context.Context, home, marker, outcome string) (claudeOAuthCredential, error) {
	ticker := time.NewTicker(claudeRenewalPoll)
	defer ticker.Stop()
	for {
		if credential, valid, err := currentClaudeLogin(home); valid || err != nil {
			return credential, err
		}
		switch outcome {
		case "":
		case string(sdkproviders.ProbeBinaryMissing):
			return claudeOAuthCredential{}, errClaudeBinaryMissing
		default:
			return claudeOAuthCredential{}, errClaudeRenewalFailed
		}
		select {
		case <-ctx.Done():
			return claudeOAuthCredential{}, errClaudeRenewalPending
		case <-ticker.C:
		}
		raw, _ := os.ReadFile(marker)
		outcome = strings.TrimSpace(string(raw))
	}
}

// renewWithOfficialCLI runs the local /usage command. It renews an expired
// login, makes no model request and leaves no session behind.
func renewWithOfficialCLI(home string) error {
	bin, err := spec.MustGet("claude").ResolveBinary()
	if err != nil {
		return errClaudeBinaryMissing
	}
	ctx, cancel := context.WithTimeout(context.Background(), claudeRenewalTimeout)
	defer cancel()
	resolved, err := runtime.ResolveCommand(bin)
	if err != nil {
		return errClaudeBinaryMissing
	}
	args := append(append([]string{}, resolved.PrefixArgs...),
		"-p", "/usage", "--output-format", "json", "--no-session-persistence",
		"--strict-mcp-config", "--settings", `{"disableAllHooks":true}`)
	cmd := exec.CommandContext(ctx, resolved.LauncherPath, args...)
	executil.HideConsoleWindow(cmd)
	// An inherited API key or parent session would bypass the profile login.
	cmd.Env = runtime.EnvSet(claudeProfileEnv(home, bin), nil,
		"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_BASE_URL",
		"CLAUDE_CODE_OAUTH_TOKEN", "CLAUDECODE", "CLAUDE_CODE_ENTRYPOINT")
	cmd.Dir = home
	// Output is discarded: it carries account details, and success is judged by
	// the credentials the CLI wrote.
	return cmd.Run()
}

func renewalDiagnostic(err error) string {
	switch {
	case errors.Is(err, errClaudeLoginRequired):
		return diagnosticAuthRequired
	case errors.Is(err, errClaudeSessionActive):
		return string(sdkproviders.ProbeProfileLocked)
	case errors.Is(err, errClaudeBinaryMissing):
		return string(sdkproviders.ProbeBinaryMissing)
	case errors.Is(err, errClaudeRenewalPending):
		return string(sdkproviders.ProbeTimeout)
	default:
		return diagnosticRenewalFailed
	}
}

func withRenewalFailure(snap model.UsageSnapshot, err error) model.UsageSnapshot {
	snap.DiagnosticCode = renewalDiagnostic(err)
	snap.Error = err.Error()
	if snap.DiagnosticCode == diagnosticAuthRequired {
		snap.Status = model.UsageError
	}
	return snap
}
