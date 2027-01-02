package claude

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	sdkproviders "github.com/IAPro-Community/IAPro-SDK/providers"
	sdkclaude "github.com/IAPro-Community/IAPro-SDK/providers/parsers/claude"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/oauthutil"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
)

const (
	claudeUsageEndpoint = "https://api.anthropic.com/api/oauth/usage"
	claudeUsageBeta     = "oauth-2025-04-20"
	claudeUsageTimeout  = 12 * time.Second
	claudeUsageMaxBody  = 1 << 20
)

var (
	claudeUsageHTTPClient = oauthutil.HTTPClient(claudeUsageTimeout)
	claudeUsageURL        = claudeUsageEndpoint
)

func (a *Adapter) getLiveUsage(ctx context.Context, p model.Profile, force bool) model.UsageSnapshot {
	_ = force // Refresh always forces; reserved for future TTL short-circuits.
	snap := newClaudeUsageSnapshot(p)
	if oauthutil.KillSwitch("NEXUS_CLAUDE_USAGE_API") {
		return snap
	}

	home, err := config.ProfileHome(string(a.ID()), p.Name)
	if err != nil {
		snap.Error = err.Error()
		return snap
	}
	credentials, found, err := readClaudeOAuthCredentials(home)
	if err != nil {
		snap.Error = err.Error()
		return snap
	}
	if !found {
		snap.Status = model.UsageUnsupported
		return snap
	}

	snap.Account = claudeAccountEmail(home, credentials.Email)
	snap.Plan = credentials.SubscriptionType
	if p.AccountScope.Verifiable() {
		snap.AccountScope = p.AccountScope
	}

	probeCtx, cancel := context.WithTimeout(ctx, claudeUsageTimeout)
	defer cancel()
	if credentials.expired(time.Now()) {
		// An expired token is never sent: the provider would only answer 401 and
		// hide the reason the login could not be renewed.
		credentials, err = renewClaudeLogin(probeCtx, p.Name, home)
		if err != nil {
			return withRenewalFailure(snap, err)
		}
		snap.Plan = credentials.SubscriptionType
	}
	if strings.TrimSpace(credentials.AccessToken) == "" {
		return withRenewalFailure(snap, errClaudeLoginRequired)
	}

	req, err := http.NewRequestWithContext(probeCtx, http.MethodGet, claudeUsageURL, nil)
	if err != nil {
		snap.Error = err.Error()
		return snap
	}
	req.Header.Set("Authorization", "Bearer "+credentials.AccessToken)
	req.Header.Set("anthropic-beta", claudeUsageBeta)
	req.Header.Set("User-Agent", "claude-code/"+claudeCodeVersion(probeCtx))
	req.Header.Set("Content-Type", "application/json")

	resp, err := claudeUsageHTTPClient.Do(req)
	if err != nil {
		snap.Error = err.Error()
		snap.DiagnosticCode = string(sdkproviders.ProbeNetworkError)
		if probeCtx.Err() != nil {
			snap.DiagnosticCode = string(sdkproviders.ProbeTimeout)
		}
		return snap
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, claudeUsageMaxBody))
	if err != nil {
		snap.Error = err.Error()
		return snap
	}

	windows, parseErr := sdkclaude.ParseUsage(body)
	parsed := parseErr == nil
	if resp.StatusCode == http.StatusTooManyRequests {
		// This endpoint limits how often usage may be asked. It says nothing about
		// the account, which may have its whole quota left.
		snap.DiagnosticCode = string(sdkproviders.ProbeRateLimited)
		snap.Error = "Anthropic asked to check the usage less often"
		return snap
	}
	if resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden {
		return withRenewalFailure(snap, errClaudeLoginRequired)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		snap.Error = fmt.Sprintf("Anthropic usage API returned HTTP %d", resp.StatusCode)
		return snap
	}
	if !parsed {
		snap.Error = "Anthropic usage API returned invalid JSON"
		return snap
	}

	snap.Windows = windows
	snap.Status = model.UsageLive
	snap.Source = model.SourceOfficialAPI
	snap.Confidence = model.UsageConfidenceHigh
	return snap
}

func newClaudeUsageSnapshot(p model.Profile) model.UsageSnapshot {
	return model.UsageSnapshot{
		ProviderID: string(model.ProviderClaude),
		ProfileID:  p.Name,
		Status:     model.UsageUnknown,
		Source:     model.SourceNone,
		FetchedAt:  time.Now(),
	}
}

func claudeAccountEmail(home, credentialEmail string) string {
	if email := strings.TrimSpace(credentialEmail); email != "" {
		return email
	}
	data, err := readClaudeIdentityJSON(home)
	if err != nil {
		return ""
	}
	var identity struct {
		OAuthAccount struct {
			Email        string `json:"email"`
			EmailAddress string `json:"emailAddress"`
		} `json:"oauthAccount"`
	}
	if json.Unmarshal(data, &identity) != nil {
		return ""
	}
	if email := strings.TrimSpace(identity.OAuthAccount.EmailAddress); email != "" {
		return email
	}
	return strings.TrimSpace(identity.OAuthAccount.Email)
}

func claudeCodeVersion(_ context.Context) string {
	// Never spawn `claude --version` on the usage hot path — that alone can
	// add multi-second stalls while the TUI/list waits on quota.
	known := spec.MustGet("claude").KnownVersions
	if len(known) > 0 && strings.TrimSpace(known[0]) != "" {
		return strings.TrimSpace(known[0])
	}
	return "unknown"
}
