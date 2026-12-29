package codex

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"time"

	sdkcodex "github.com/IAPro-Community/IAPro-SDK/providers/codex"
	sdkparser "github.com/IAPro-Community/IAPro-SDK/providers/parsers/codex"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/reset"
)

// Only this dedicated operation requests details. Ordinary quota polling keeps
// its cheaper read and can never consume a credit.
type resetRPC struct {
	sdkparser.RPC
	credits json.RawMessage
}

func (r *resetRPC) Close() error { return nil } // caller owns the transport until the decision
func (r *resetRPC) Call(ctx context.Context, method string, params any) (json.RawMessage, error) {
	if method == appServerRateLimitsMethod {
		params = map[string]bool{"excludeResetCreditDetails": false}
	}
	raw, err := r.RPC.Call(ctx, method, params)
	if err == nil && method == appServerRateLimitsMethod {
		r.credits = append(json.RawMessage(nil), raw...)
	}
	return raw, err
}

func ProbeResets(ctx context.Context, p model.Profile, authorize reset.Authorize) (reset.Snapshot, string) {
	unknown := reset.Snapshot{Status: reset.Unknown}
	if !appServerEnabled() || p.Provider != "codex" {
		return unknown, ""
	}
	home, err := config.ProfileHome(p.Provider, p.Name)
	if err != nil {
		return unknown, ""
	}
	scope, err := readProfileScope(home, p.Name)
	if err != nil || !scope.Verifiable() {
		return reset.Snapshot{Status: reset.Login}, ""
	}
	probeHome, cleanup, err := prepareEphemeralProbeHome(home)
	if err != nil {
		return unknown, ""
	}
	defer cleanup()
	if local, err := readProfileScope(probeHome, p.Name); err != nil || local != scope {
		return reset.Snapshot{Status: reset.Mismatch}, ""
	}
	ctx, cancel := context.WithTimeout(ctx, 2*appServerTimeout)
	defer cancel()
	rpc, err := sdkcodex.StartStdioRPC(ctx, func(runCtx context.Context) (*exec.Cmd, error) { return appServerCommand(runCtx, probeHome) })
	if err != nil {
		return unknown, ""
	}
	defer rpc.Close()
	recording := &resetRPC{RPC: rpc}
	usage, err := sdkparser.Probe(ctx, recording, scope, scope.AccountID, probeHome, config.FilesystemPathsEquivalent, time.Now)
	if err != nil {
		return unknown, ""
	}
	if current, err := readProfileScope(home, p.Name); err != nil || current != scope {
		return reset.Snapshot{Status: reset.Mismatch}, ""
	}
	snap, ids := codexCredits(recording.credits, scope.AccountID, usage.Windows, time.Now())
	if authorize == nil || p.MonitoringOnly || p.Disabled {
		return snap, ""
	}
	key, requestID := authorize(snap)
	if requestID == "" {
		return snap, ""
	}
	next := snap.Next(time.Now())
	if next == nil || next.Key != key || ids[key] == "" {
		return snap, reset.Refused
	}
	raw, err := rpc.Call(ctx, "account/rateLimitResetCredit/consume", map[string]string{"creditId": ids[key], "idempotencyKey": requestID})
	var response struct{ Outcome string }
	if err != nil || json.Unmarshal(raw, &response) != nil {
		return snap, reset.Uncertain
	}
	switch response.Outcome {
	case "reset", "alreadyRedeemed":
		return snap, reset.Used
	case "nothingToReset", "noCredit":
		return snap, reset.Refused
	default:
		return snap, reset.Uncertain
	}
}

func codexCredits(raw []byte, account string, windows []model.UsageWindow, now time.Time) (reset.Snapshot, map[string]string) {
	var data struct {
		AccountID             string
		OrdinaryUsageAllowed  *bool
		RateLimitResetCredits *struct {
			AvailableCount *int
			Credits        []struct {
				ID, Status, ResetType string
				ExpiresAt, GrantedAt  int64
			}
		}
	}
	if json.Unmarshal(raw, &data) != nil || data.AccountID != account || account == "" {
		return reset.Snapshot{Status: reset.Mismatch}, nil
	}
	s := reset.Snapshot{Identity: reset.Hash([]string{"codex", account}), Status: reset.Unknown, Allowed: data.OrdinaryUsageAllowed}
	for _, w := range windows {
		if (w.Kind != "5h" && w.Kind != "weekly" && w.Kind != "monthly") || w.UsedPercent == nil || *w.UsedPercent < 0 || *w.UsedPercent > 100 {
			continue
		}
		win := reset.Window{Kind: w.Kind, Used: *w.UsedPercent}
		if w.ResetTime != nil {
			win.Renews = w.ResetTime.Unix()
		}
		s.Windows = append(s.Windows, win)
	}
	summary := data.RateLimitResetCredits
	if summary == nil || summary.AvailableCount == nil || *summary.AvailableCount < 0 {
		return s, nil
	}
	s.Status = reset.Ready
	s.Count = *summary.AvailableCount
	ids := map[string]string{}
	for _, c := range summary.Credits {
		if c.Status != "available" || c.ResetType != "codexRateLimits" || strings.TrimSpace(c.ID) == "" || c.GrantedAt <= 0 || c.GrantedAt > now.Unix() || c.ExpiresAt != 0 && c.ExpiresAt <= now.Unix() {
			s.Status = reset.Partial
			continue
		}
		key := reset.Hash(c.ID)
		if ids[key] != "" {
			s.Status = reset.Partial
			continue
		}
		ids[key] = c.ID
		grant := reset.Grant{Key: key, Program: "codex", Count: 1, Expires: c.ExpiresAt}
		grant.Windows = s.Windows
		peak := grant.Peak(now)
		grant.Usable = peak > 20 || peak > 0 && grant.Expires > 0 && grant.Expires <= now.Add(48*time.Hour).Unix()
		s.Grants = append(s.Grants, grant)
	}
	if len(s.Grants) != s.Count {
		s.Status = reset.Partial
	}
	s.Normalize()
	return s, ids
}

func ResetBrowserAccount(p model.Profile, identity string) string {
	home, err := config.ProfileHome("codex", p.Name)
	if err != nil {
		return ""
	}
	scope, err := readProfileScope(home, p.Name)
	if err != nil || !scope.Verifiable() || reset.Hash([]string{"codex", scope.AccountID}) != identity {
		return ""
	}
	return scope.AccountID
}
