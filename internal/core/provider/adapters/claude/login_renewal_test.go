package claude

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/model"
)

func writeClaudeCredentials(t *testing.T, home, access, refresh string, expires time.Time) {
	t.Helper()
	raw := `{"claudeAiOauth":{"accessToken":"` + access + `","refreshToken":"` + refresh +
		`","expiresAt":` + formatMillis(expires) + `,"subscriptionType":"max"}}`
	if err := os.WriteFile(filepath.Join(home, ".claude", ".credentials.json"), []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
}

func stubOfficialRenewal(t *testing.T, fn func(home string) error) *atomic.Int32 {
	t.Helper()
	var calls atomic.Int32
	original := runOfficialRenewal
	t.Cleanup(func() { runOfficialRenewal = original })
	runOfficialRenewal = func(home string) error {
		calls.Add(1)
		return fn(home)
	}
	return &calls
}

func stubUsageHTTP(t *testing.T, status int, tokens *[]string) {
	t.Helper()
	fixture, err := os.ReadFile(filepath.Join("testdata", "oauth_usage_v1.json"))
	if err != nil {
		t.Fatal(err)
	}
	original := claudeUsageHTTPClient
	t.Cleanup(func() { claudeUsageHTTPClient = original })
	claudeUsageHTTPClient = &http.Client{Transport: claudeRoundTripFunc(func(req *http.Request) (*http.Response, error) {
		*tokens = append(*tokens, req.Header.Get("Authorization"))
		return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(fixture))), Request: req}, nil
	})}
}

func TestExpiredClaudeLoginIsRenewedByTheOfficialCLI(t *testing.T) {
	home := setupClaudeProfile(t, "idle")
	writeClaudeCredentials(t, home, "old", "refresh", time.Now().Add(-time.Hour))
	calls := stubOfficialRenewal(t, func(home string) error {
		writeClaudeCredentials(t, home, "new", "refresh-2", time.Now().Add(time.Hour))
		return nil
	})
	var tokens []string
	stubUsageHTTP(t, http.StatusOK, &tokens)

	snap := New().RefreshUsage(context.Background(), model.Profile{Provider: "claude", Name: "idle"})
	if snap.Status != model.UsageLive || calls.Load() != 1 {
		t.Fatalf("status=%s calls=%d error=%q", snap.Status, calls.Load(), snap.Error)
	}
	if len(tokens) != 1 || tokens[0] != "Bearer new" {
		t.Fatalf("usage read must use the renewed token only, got %d reads", len(tokens))
	}
}

func TestClaudeRenewalFailuresKeepTheirCause(t *testing.T) {
	cases := []struct {
		name   string
		renew  func(t *testing.T, home string) error
		status model.UsageStatus
		code   string
	}{
		{"rejected login empties the credentials", func(t *testing.T, home string) error {
			writeClaudeCredentials(t, home, "", "", time.UnixMilli(0))
			return nil
		}, model.UsageError, "AUTH_REQUIRED"},
		{"unchanged credentials", func(*testing.T, string) error { return nil }, model.UsageUnknown, diagnosticRenewalFailed},
		{"cli error", func(*testing.T, string) error { return errors.New("exit status 1") }, model.UsageUnknown, diagnosticRenewalFailed},
		{"cli missing", func(*testing.T, string) error { return errClaudeBinaryMissing }, model.UsageUnknown, "BINARY_MISSING"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := setupClaudeProfile(t, "p")
			writeClaudeCredentials(t, home, "old", "refresh", time.Now().Add(-time.Hour))
			calls := stubOfficialRenewal(t, func(home string) error { return tc.renew(t, home) })
			var tokens []string
			stubUsageHTTP(t, http.StatusOK, &tokens)
			for range 2 {
				snap := New().RefreshUsage(context.Background(), model.Profile{Provider: "claude", Name: "p"})
				if snap.Status != tc.status || snap.DiagnosticCode != tc.code || snap.Error == "" {
					t.Fatalf("status=%s code=%q error=%q", snap.Status, snap.DiagnosticCode, snap.Error)
				}
			}
			if calls.Load() != 1 {
				t.Fatalf("renewal ran %d times; a recent failure must back off", calls.Load())
			}
			if len(tokens) != 0 {
				t.Fatal("an expired token must not be sent")
			}
		})
	}
}

func TestClaudeRenewalIsSkippedWhileASessionIsActive(t *testing.T) {
	home := setupClaudeProfile(t, "busy")
	writeClaudeCredentials(t, home, "old", "refresh", time.Now().Add(-time.Hour))
	runtimes := `[{"runtime_id":"r1","provider_id":"claude","profile_id":"busy","state":"RUNNING"}]`
	if err := os.WriteFile(filepath.Join(os.Getenv("AI_CLI_DATA_DIR"), "runtimes.json"), []byte(runtimes), 0o600); err != nil {
		t.Fatal(err)
	}
	calls := stubOfficialRenewal(t, func(string) error { return nil })
	snap := New().RefreshUsage(context.Background(), model.Profile{Provider: "claude", Name: "busy"})
	if calls.Load() != 0 || snap.DiagnosticCode != "PROFILE_LOCKED" {
		t.Fatalf("calls=%d code=%q error=%q", calls.Load(), snap.DiagnosticCode, snap.Error)
	}
}

func TestConcurrentClaudeReadsShareOneRenewal(t *testing.T) {
	home := setupClaudeProfile(t, "shared")
	writeClaudeCredentials(t, home, "old", "refresh", time.Now().Add(-time.Hour))
	calls := stubOfficialRenewal(t, func(home string) error {
		time.Sleep(50 * time.Millisecond)
		writeClaudeCredentials(t, home, "new", "refresh-2", time.Now().Add(time.Hour))
		return nil
	})
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if got, err := renewClaudeLogin(context.Background(), "shared", home); err != nil || got.AccessToken != "new" {
				t.Errorf("err=%v", err)
			}
		})
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("calls=%d want 1", calls.Load())
	}
}

func TestCancelledReadLeavesTheRenewalRunning(t *testing.T) {
	home := setupClaudeProfile(t, "slow")
	writeClaudeCredentials(t, home, "old", "refresh", time.Now().Add(-time.Hour))
	finished := make(chan struct{})
	stubOfficialRenewal(t, func(home string) error {
		defer close(finished)
		time.Sleep(80 * time.Millisecond)
		writeClaudeCredentials(t, home, "new", "refresh-2", time.Now().Add(time.Hour))
		return nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_, err := renewClaudeLogin(ctx, "slow", home)
	if renewalDiagnostic(err) != "TIMEOUT" {
		t.Fatalf("err=%v", err)
	}
	<-finished
	if got, err := renewClaudeLogin(context.Background(), "slow", home); err != nil || got.AccessToken != "new" {
		t.Fatalf("renewed login was lost: %v", err)
	}
}

func TestRejectedClaudeTokenRequiresLogin(t *testing.T) {
	home := setupClaudeProfile(t, "revoked")
	writeClaudeCredentials(t, home, "token", "refresh", time.Now().Add(time.Hour))
	var tokens []string
	stubUsageHTTP(t, http.StatusUnauthorized, &tokens)
	snap := New().RefreshUsage(context.Background(), model.Profile{Provider: "claude", Name: "revoked"})
	if snap.Status != model.UsageError || snap.DiagnosticCode != "AUTH_REQUIRED" {
		t.Fatalf("status=%s code=%q", snap.Status, snap.DiagnosticCode)
	}
}
