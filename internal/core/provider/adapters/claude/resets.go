package claude

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/oauthutil"
	"github.com/IAPro-Community/nexus/internal/core/reset"
)

const (
	cedar   = "cedar_ember"
	juniper = "juniper_tide"
)

var resetID = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,128}$`)
var grantID = regexp.MustCompile(`^[a-z0-9_-]{1,40}$`)

type resetSession struct{ token string }

func (s resetSession) request(ctx context.Context, path string, body map[string]string, out any) int {
	method := http.MethodGet
	var data []byte
	if body != nil {
		method = http.MethodPost
		data, _ = json.Marshal(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimSuffix(claudeUsageURL, "/oauth/usage")+path, bytes.NewReader(data))
	if err != nil {
		return 0
	}
	req.Header.Set("Authorization", "Bearer "+s.token)
	req.Header.Set("anthropic-beta", claudeUsageBeta)
	req.Header.Set("User-Agent", "claude-code/"+claudeCodeVersion(ctx))
	req.Header.Set("Content-Type", "application/json")
	client := *claudeUsageHTTPClient
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	response, err := client.Do(req)
	if err != nil {
		return 0
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return response.StatusCode
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, claudeUsageMaxBody+1))
	if err != nil || len(raw) > claudeUsageMaxBody || json.Unmarshal(raw, out) != nil {
		return 0
	}
	return response.StatusCode
}

func ProbeResets(ctx context.Context, p model.Profile, authorize reset.Authorize) (reset.Snapshot, string) {
	unknown := reset.Snapshot{Status: reset.Unknown}
	login := reset.Snapshot{Status: reset.Login}
	mismatch := reset.Snapshot{Status: reset.Mismatch}
	if p.Provider != "claude" || oauthutil.KillSwitch("NEXUS_CLAUDE_USAGE_API") {
		return unknown, ""
	}
	home, err := config.ProfileHome("claude", p.Name)
	if err != nil {
		return login, ""
	}
	cred, found, err := readClaudeOAuthCredentials(home)
	if err != nil || !found || cred.expired(time.Now()) || cred.AccessToken == "" {
		return login, ""
	}
	local, err := readClaudeIdentityJSON(home)
	var identity struct {
		OAuthAccount struct{ AccountUUID, OrganizationUUID string }
	}
	if err != nil || json.Unmarshal(local, &identity) != nil {
		return mismatch, ""
	}
	expected := identity.OAuthAccount
	if !resetID.MatchString(expected.AccountUUID) || !resetID.MatchString(expected.OrganizationUUID) {
		return mismatch, ""
	}
	session := resetSession{cred.AccessToken}
	var remote struct{ Account, Organization struct{ UUID string } }
	switch session.request(ctx, "/oauth/profile", nil, &remote) {
	case 401, 403:
		return login, ""
	case 200:
		if remote.Account.UUID != expected.AccountUUID || remote.Organization.UUID != expected.OrganizationUUID {
			return mismatch, ""
		}
	default:
		return unknown, ""
	}
	var envelope map[string]json.RawMessage
	if session.request(ctx, "/oauth/usage?cedar_ember=1&skip_spend=1", nil, &envelope) != 200 {
		return unknown, ""
	}
	snap, ids := claudeCredits(envelope, time.Now())
	if snap.Count == 0 && (snap.Status == reset.Unknown || snap.Status == reset.Ready || snap.Status == "surface") {
		var wall map[string]json.RawMessage
		if session.request(ctx, "/oauth/usage?at_wall=1&skip_spend=1", nil, &wall) != 200 {
			return unknown, ""
		}
		if second, keys := claudeCredits(wall, time.Now()); second.Count > 0 || snap.Status == reset.Unknown {
			snap, ids = second, keys
		}
	}
	snap.Identity = reset.Hash([]string{"claude", expected.AccountUUID, expected.OrganizationUUID})
	if authorize == nil || p.Disabled || p.MonitoringOnly {
		return snap, ""
	}
	current, ok, err := readClaudeOAuthCredentials(home)
	if err != nil || !ok || cred.AccessToken != current.AccessToken {
		return mismatch, ""
	}
	key, requestID := authorize(snap)
	if requestID == "" {
		return snap, ""
	}
	next := snap.Next(time.Now())
	if next == nil || key != next.Key || ids[key] == "" {
		return snap, reset.Refused
	}
	body := map[string]string{"program": next.Program}
	if next.Program == cedar {
		body["grant_id"] = ids[key]
		body["request_id"] = requestID
	}
	var response struct{ Result string }
	status := session.request(ctx, "/organizations/"+expected.OrganizationUUID+"/reset_rate_limits", body, &response)
	if status == 200 && response.Result == "reset" {
		return snap, reset.Used
	}
	if status == 400 || status == 401 || status == 403 || status == 404 || status == 429 || response.Result == "ineligible" || response.Result == "unavailable" {
		return snap, reset.Refused
	}
	return snap, reset.Uncertain
}

type cedarGrant struct {
	ID            string
	Count         *int       `json:"resets_left"`
	Start         *time.Time `json:"starts_at"`
	End           *time.Time `json:"ends_at"`
	Paused        bool
	Usable        bool  `json:"usable_now"`
	RequiresLimit *bool `json:"use_requires_limit"`
	Clears        []string
	Percent       map[string]float64 `json:"percent_used"`
}

func unix(t *time.Time) int64 {
	if t == nil {
		return 0
	}
	return t.Unix()
}
func grantWindows(env map[string]json.RawMessage, grant cedarGrant) []reset.Window {
	var windows []reset.Window
	for _, kind := range grant.Clears {
		if !grantID.MatchString(kind) {
			continue
		}
		var usage struct {
			Utilization *float64
			ResetsAt    *time.Time `json:"resets_at"`
		}
		_ = json.Unmarshal(env[kind], &usage)
		if v, ok := grant.Percent[kind]; ok {
			usage.Utilization = &v
		}
		if usage.Utilization == nil || *usage.Utilization < 0 || *usage.Utilization > 100 {
			continue
		}
		windows = append(windows, reset.Window{Kind: kind, Used: *usage.Utilization, Renews: unix(usage.ResetsAt)})
	}
	return windows
}

func claudeCredits(env map[string]json.RawMessage, now time.Time) (reset.Snapshot, map[string]string) {
	s := reset.Snapshot{Status: reset.Unknown, Windows: grantWindows(env, cedarGrant{Clears: []string{"five_hour", "seven_day", "seven_day_sonnet", "seven_day_opus", "seven_day_fable", "seven_day_mythos"}})}
	ids := map[string]string{}
	var c *struct {
		Eligible *bool
		Reason   string     `json:"ineligible_reason"`
		Next     string     `json:"next_grant_id"`
		Cooldown *time.Time `json:"cooldown_until"`
		Grants   []cedarGrant
	}
	if raw := env[cedar]; raw != nil && json.Unmarshal(raw, &c) != nil {
		return reset.Snapshot{Status: reset.Partial}, nil
	}
	if c != nil && c.Eligible != nil {
		if !*c.Eligible && c.Reason == "surface" {
			s.Status = "surface"
			return s, ids
		}
		s.Status = reset.Ready
		for _, item := range c.Grants {
			key := reset.Hash([]string{cedar, item.ID})
			if !grantID.MatchString(item.ID) || item.Count == nil || *item.Count < 0 || *item.Count > 10000 || ids[key] != "" {
				s.Status = reset.Partial
				continue
			}
			if *item.Count == 0 || item.End != nil && !item.End.After(now) {
				continue
			}
			ids[key] = item.ID
			g := reset.Grant{Key: key, Program: cedar, Count: *item.Count, Expires: unix(item.End), Windows: grantWindows(env, item)}
			g.Usable = *c.Eligible && item.ID == c.Next && item.Usable && !item.Paused && unix(item.Start) <= now.Unix() && unix(c.Cooldown) <= now.Unix() &&
				len(g.Windows) == len(item.Clears) && (item.RequiresLimit != nil && !*item.RequiresLimit || g.Peak(now) >= 100)
			s.Count += g.Count
			s.Grants = append(s.Grants, g)
		}
		s.Normalize()
		if s.Count > 0 || s.Status == reset.Partial {
			return s, ids
		}
	}
	var j *struct {
		Eligible  *bool
		Arm       string
		Available bool
		End       *time.Time `json:"weekly_resets_at"`
	}
	if raw := env[juniper]; raw != nil && json.Unmarshal(raw, &j) != nil {
		return reset.Snapshot{Status: reset.Partial}, nil
	}
	if j != nil && j.Eligible != nil {
		s.Status = reset.Ready
		if j.Arm == "reset" && j.Available && *j.Eligible && (j.End == nil || j.End.After(now)) {
			g := reset.Grant{Key: reset.Hash([]any{juniper, j.End}), Program: juniper, Count: 1, Expires: unix(j.End), Windows: grantWindows(env, cedarGrant{Clears: []string{"five_hour"}})}
			g.Usable = g.Peak(now) >= 100
			ids[g.Key] = juniper
			s.Count = 1
			s.Grants = []reset.Grant{g}
		}
	}
	return s, ids
}

// ResetBrowserBinding is in-memory only. It may be used after the OAuth
// observation attested to this exact account and organization.
func ResetBrowserBinding(p model.Profile, identity string) (account, org, email string) {
	home, err := config.ProfileHome("claude", p.Name)
	if err != nil {
		return
	}
	data, err := readClaudeIdentityJSON(home)
	var local struct {
		OAuthAccount struct{ AccountUUID, OrganizationUUID, EmailAddress string }
	}
	if err != nil || json.Unmarshal(data, &local) != nil {
		return
	}
	a := local.OAuthAccount
	if reset.Hash([]string{"claude", a.AccountUUID, a.OrganizationUUID}) != identity {
		return
	}
	return a.AccountUUID, a.OrganizationUUID, a.EmailAddress
}
