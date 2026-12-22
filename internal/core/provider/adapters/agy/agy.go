package agy

import (
	"bufio"
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/classifier"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/historysync"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/authcopy"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/core/provider/versionprobe"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/runtime"
	_ "modernc.org/sqlite"
)

var emailRegex = regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)

type Adapter struct{}

// agySecretServiceEnabled controls the optional Linux Secret Service bridge.
// AGY's file-backed OAuth session is the non-interactive default: starting a
// fresh private gnome-keyring for every launch can trigger GNOME's
// SystemPrompter when the keyring is locked. Users who explicitly need a
// Secret Service credential can opt in with NEXUS_AGY_ENABLE_SECRET_SERVICE=1.
func agySecretServiceEnabled() bool {
	return os.Getenv("NEXUS_AGY_ENABLE_SECRET_SERVICE") == "1"
}

func New() *Adapter {
	return &Adapter{}
}

func (a *Adapter) ID() model.ProviderID {
	return "agy"
}

func (a *Adapter) Name() string {
	return "AGY"
}

func (a *Adapter) Capabilities() model.Capabilities {
	return model.Capabilities{
		Login:              true,
		Logout:             true,
		Usage:              true,
		Conversations:      true,
		Resume:             true,
		CrossAccountResume: true,
		HotAccountSwitch:   false,
		IsolatedRuntime:    true,
		ProjectBinding:     true,
	}
}

func (a *Adapter) Detect(ctx context.Context) model.DetectionResult {
	bin, err := spec.MustGet("agy").ResolveBinary()
	if err != nil {
		return model.DetectionResult{Installed: false, Error: "not found in PATH"}
	}
	return versionprobe.Detect(ctx, bin)
}

func (a *Adapter) Prepare(ctx context.Context, p model.Profile) error {
	root, err := config.ProfileRoot(string(a.ID()), p.Name)
	if err != nil {
		return err
	}
	home := filepath.Join(root, "home")
	keyrings := filepath.Join(home, ".local", "share", "keyrings")
	geminiDir := filepath.Join(home, ".gemini")

	for _, d := range []string{root, home, keyrings, geminiDir} {
		if err := os.MkdirAll(d, 0700); err != nil {
			return err
		}
	}

	// Apply isolation preset policies
	cfgObj, _ := config.LoadConfig()
	policy := security.GetPolicy(cfgObj.IsolationPreset)
	if err := security.ApplyIsolation(home, policy); err != nil {
		return err
	}

	// Synchronize shared non-credential conversation history artifacts.
	if err := historysync.SyncProviderHistory(string(a.ID()), p.Name, home); err != nil {
		slog.Warn("AGY history sync warning", "profile", p.Name, "err", err)
	}

	return nil
}

func (a *Adapter) Run(ctx context.Context, p model.Profile, args []string) (model.Failure, error) {
	if err := a.Prepare(ctx, p); err != nil {
		return model.Failure{Kind: model.FailureCommand, Message: err.Error()}, err
	}
	bin, err := spec.MustGet("agy").ResolveBinary()
	if err != nil {
		return model.Failure{Kind: model.FailureProvider, Message: "agy binary not found"}, err
	}
	root, _ := config.ProfileRoot(string(a.ID()), p.Name)
	home := filepath.Join(root, "home")
	cwd, _ := os.Getwd()

	internalBin, err := runtime.InternalBinDir()
	if err != nil {
		return model.Failure{Kind: model.FailureCommand, Message: err.Error()}, err
	}

	// Set isolated environment. Unsetting DBUS_SESSION_BUS_ADDRESS alone is not
	// enough: AGY's keyring client autolaunches onto the host session bus and
	// then ChainedAuth prefers that token over the profile's oauth file — which
	// is how kivervinicius leaked into the kiveromegasistemas splash.
	envOverrides := map[string]string{
		"HOME":                             home,
		"XDG_CONFIG_HOME":                  filepath.Join(home, ".config"),
		"XDG_CACHE_HOME":                   filepath.Join(home, ".cache"),
		"XDG_DATA_HOME":                    filepath.Join(home, ".local", "share"),
		"XDG_STATE_HOME":                   filepath.Join(home, ".local", "state"),
		"PATH":                             runtime.EnhancedPATH(internalBin, filepath.Dir(bin)),
		"BROWSER":                          runtime.BrowserHelperPath(internalBin),
		"AI_HOST_DBUS_SESSION_BUS_ADDRESS": os.Getenv("DBUS_SESSION_BUS_ADDRESS"),
		"PYTHON_KEYRING_BACKEND":           "keyring.backends.null.Keyring",
	}

	env := runtime.EnvSet(os.Environ(), runtime.ApplyProviderEnv(home, envOverrides), "DBUS_SESSION_BUS_ADDRESS", "GNOME_KEYRING_CONTROL", "GNOME_KEYRING_PID")

	wrappedBin, wrappedArgs := bin, args
	if agySecretServiceEnabled() {
		wrappedBin, wrappedArgs, err = runtime.WrapWithIsolatedSecretServiceChecked(bin, args)
		if err != nil {
			return model.Failure{Kind: model.FailureCommand, Message: err.Error()}, err
		}
	} else {
		// Keep AI_HOST_DBUS for the browser helper; only the session bus that
		// feeds AGY's keyringAuth must fail closed.
		env = runtime.EnvSet(env, map[string]string{
			"DBUS_SESSION_BUS_ADDRESS": "unix:path=/dev/null",
		}, "GNOME_KEYRING_CONTROL", "GNOME_KEYRING_PID")
	}
	return runtime.RunInteractiveWithProfileContext(ctx, wrappedBin, wrappedArgs, env, cwd, string(a.ID()), p.Name)
}

func (a *Adapter) Login(ctx context.Context, p model.Profile) error {
	_, err := a.Run(ctx, p, spec.MustGet("agy").LoginCommand())
	return err
}

func (a *Adapter) Logout(ctx context.Context, p model.Profile) error {
	root, err := config.ProfileRoot(string(a.ID()), p.Name)
	if err != nil {
		return err
	}
	home := filepath.Join(root, "home")
	_ = os.RemoveAll(filepath.Join(home, ".gemini", "google_accounts.json"))
	_ = os.RemoveAll(filepath.Join(home, ".gemini", "antigravity-oauth-token"))
	_ = os.RemoveAll(filepath.Join(home, ".gemini", "antigravity-cli", "jetski_state.pbtxt"))
	_ = os.RemoveAll(filepath.Join(home, ".gemini", "antigravity-cli", "antigravity-oauth-token"))
	_ = os.RemoveAll(filepath.Join(home, ".local", "share", "keyrings"))
	return nil
}

// DetectHostAuth inspects the host machine for AGY credentials and installation.
func (a *Adapter) DetectHostAuth(ctx context.Context) (model.HostAuthDetection, bool) {
	det := model.HostAuthDetection{
		Provider: string(a.ID()),
	}
	detectResult := a.Detect(ctx)
	det.Installed = detectResult.Installed

	hostHome := security.FindHostHome()
	if hostHome == "" {
		return det, false
	}
	for _, relative := range []string{
		filepath.Join(".gemini", "antigravity-cli", "antigravity-oauth-token"),
		filepath.Join(".gemini", "antigravity-oauth-token"),
	} {
		tokenPath := filepath.Join(hostHome, relative)
		data, err := os.ReadFile(tokenPath)
		if err != nil {
			continue
		}
		if validHostAgyAuthForHome(data, hostHome) {
			det.Available = true
			det.AuthType = "oauth"
			det.Plan = "Antigravity Personal"
			return det, true
		}
	}
	return det, false
}

// ImportHostAuth copies AGY's file-backed OAuth token into an isolated Nexus
// profile. Shared conversation artifacts are handled separately by Prepare.
func (a *Adapter) ImportHostAuth(ctx context.Context, p model.Profile) (bool, error) {
	hostHome := security.FindHostHome()
	if hostHome == "" {
		return false, nil
	}
	home, err := config.ProfileHome(string(a.ID()), p.Name)
	if err != nil {
		return false, err
	}
	if err := a.Prepare(ctx, p); err != nil {
		return false, err
	}
	for _, relative := range []string{
		filepath.Join(".gemini", "antigravity-cli", "antigravity-oauth-token"),
		filepath.Join(".gemini", "antigravity-oauth-token"),
	} {
		validate := func(data []byte) bool { return validHostAgyAuthForHome(data, hostHome) }
		copied, err := authcopy.CopyValidatedFile(
			filepath.Join(hostHome, relative), filepath.Join(home, relative), validate,
		)
		if err != nil || !copied {
			if err != nil || errors.Is(err, authcopy.ErrDestinationExists) {
				return copied, err
			}
			continue
		}
		if !a.InspectAuth(ctx, p).Authenticated {
			return false, errors.New("host AGY session could not be verified in the Nexus profile")
		}
		return true, nil
	}
	return false, nil
}

func validHostAgyAuthForHome(data []byte, hostHome string) bool {
	var credential struct {
		Token struct {
			AccessToken  string `json:"access_token"`
			RefreshToken string `json:"refresh_token"`
			Expiry       string `json:"expiry"`
		} `json:"token"`
	}
	if json.Unmarshal(data, &credential) != nil {
		return false
	}
	accessToken := strings.TrimSpace(credential.Token.AccessToken)
	refreshToken := strings.TrimSpace(credential.Token.RefreshToken)
	if accessToken == "" && refreshToken == "" {
		return false
	}
	if expiry, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(credential.Token.Expiry)); err == nil && time.Now().After(expiry) {
		if refreshToken == "" || (hostHome != "" && refreshTokenRevoked(hostHome, refreshToken)) {
			return false
		}
	}
	return true
}

func (a *Adapter) InspectAuth(ctx context.Context, p model.Profile) model.AccountInfo {
	root, err := config.ProfileRoot(string(a.ID()), p.Name)
	if err != nil {
		return model.AccountInfo{Status: "Error", Health: model.HealthUnknown, Authenticated: false}
	}
	home := filepath.Join(root, "home")

	info := model.AccountInfo{
		Plan:          "Google AI Pro",
		Status:        "Not authenticated",
		Health:        model.HealthAuthRequired,
		Authenticated: false,
		Usage: model.UsageSnapshot{
			ProviderID: string(a.ID()),
			ProfileID:  p.Name,
			Status:     model.UsageUnknown,
			Source:     model.SourceNone,
		},
	}

	// Read email and plan from quota.json or usage.json if available
	quotaCandidates := []string{
		filepath.Join(root, "quota.json"),
		filepath.Join(home, "quota.json"),
		filepath.Join(root, "usage.json"),
		filepath.Join(home, "usage.json"),
	}
	for _, qFile := range quotaCandidates {
		if data, err := os.ReadFile(qFile); err == nil {
			var q struct {
				Account string `json:"account"`
				Email   string `json:"email"`
				Plan    string `json:"plan"`
			}
			if json.Unmarshal(data, &q) == nil {
				if q.Account != "" {
					info.Email = q.Account
				} else if q.Email != "" {
					info.Email = q.Email
				}
				if q.Plan != "" {
					info.Plan = q.Plan
				}
				break
			}
		}
	}

	// 1. Check antigravity-oauth-token in antigravity-cli or .gemini
	tokenFiles := []string{
		filepath.Join(home, ".gemini", "antigravity-cli", "antigravity-oauth-token"),
		filepath.Join(home, ".gemini", "antigravity-oauth-token"),
	}
	for _, tf := range tokenFiles {
		if data, err := os.ReadFile(tf); err == nil && len(data) > 0 {
			var tok struct {
				Token struct {
					AccessToken  string `json:"access_token"`
					RefreshToken string `json:"refresh_token"`
					Expiry       string `json:"expiry"`
				} `json:"token"`
			}
			if json.Unmarshal(data, &tok) == nil && (tok.Token.AccessToken != "" || tok.Token.RefreshToken != "") {
				expired := false
				if tok.Token.Expiry != "" {
					if expTime, err := time.Parse(time.RFC3339Nano, tok.Token.Expiry); err == nil {
						expired = time.Now().After(expTime)
					}
				}
				if email := emailFromIDToken(data); email != "" {
					info.Email = email
				} else if email := resolveEmailFromAccountsFile(home); email != "" {
					info.Email = email
				}
				if info.Email == "" {
					info.Email = p.Name
				}
				if expired {
					refresh := strings.TrimSpace(tok.Token.RefreshToken)
					usable := refresh != "" && !refreshTokenRevoked(home, refresh)
					if usable {
						// Refreshable without human interaction: monitor may
						// keep collecting after ensureFreshAccessToken renews.
						info.Authenticated = true
						info.Status = "Token expired (refreshable)"
						info.Health = model.HealthDegraded
						return info
					}
					info.Status = "Token expired"
					info.Health = model.HealthAuthRequired
					info.Authenticated = false
					return info
				}
				info.Authenticated = true
				info.Status = "Authenticated"
				info.Health = model.HealthHealthy
				return info
			}
		}
	}

	// 2-3. google_accounts.json / jetski_state may help resolve email after a
	// valid OAuth token is found, but they are not authentication evidence on
	// their own (stale leftovers previously fail-opened as Authenticated).

	return info
}

// resolveEmailFromAccountsFile reads the active email from google_accounts.json.
// Returns "" when the file is missing or contains no active account.
func resolveEmailFromAccountsFile(home string) string {
	accountsFile := filepath.Join(home, ".gemini", "google_accounts.json")
	data, err := os.ReadFile(accountsFile)
	if err != nil {
		return ""
	}
	var acc struct {
		Active string `json:"active"`
	}
	if json.Unmarshal(data, &acc) == nil {
		return acc.Active
	}
	return ""
}

func accessTokenExpired(home string) bool {
	for _, tf := range []string{
		filepath.Join(home, ".gemini", "antigravity-cli", "antigravity-oauth-token"),
		filepath.Join(home, ".gemini", "antigravity-oauth-token"),
	} {
		data, err := os.ReadFile(tf)
		if err != nil {
			continue
		}
		var tok struct {
			Token struct {
				Expiry string `json:"expiry"`
			} `json:"token"`
		}
		if json.Unmarshal(data, &tok) != nil || tok.Token.Expiry == "" {
			continue
		}
		expTime, err := time.Parse(time.RFC3339Nano, tok.Token.Expiry)
		if err != nil {
			continue
		}
		return time.Now().After(expTime)
	}
	return false
}

// emailFromIDToken pulls the Google email out of an antigravity oauth blob so
// expired profiles still show which account needs re-login in the UI.
func emailFromIDToken(raw []byte) string {
	var blob struct {
		IDToken      string `json:"id_token"`
		IDTokenEmail string `json:"id_token_email"`
	}
	if json.Unmarshal(raw, &blob) != nil {
		return ""
	}
	if email := strings.TrimSpace(blob.IDTokenEmail); email != "" {
		return email
	}
	if strings.Count(blob.IDToken, ".") != 2 {
		return ""
	}
	payload := strings.Split(blob.IDToken, ".")[1]
	if rem := len(payload) % 4; rem != 0 {
		payload += strings.Repeat("=", 4-rem)
	}
	decoded, err := base64.URLEncoding.DecodeString(payload)
	if err != nil {
		return ""
	}
	var claims struct {
		Email string `json:"email"`
	}
	if json.Unmarshal(decoded, &claims) != nil {
		return ""
	}
	return strings.TrimSpace(claims.Email)
}

func (a *Adapter) GetUsage(ctx context.Context, p model.Profile) model.UsageSnapshot {
	debug := os.Getenv("NEXUS_AGY_DEBUG") == "1" || os.Getenv("NEXUS_DEBUG") == "1"
	if debug {
		slog.Debug("AGY GetUsage: checking cached files", "profile", p.Name)
	}
	// Cache only — live CLI --print=/quota belongs in RefreshUsage.
	if fileSnap, ok := a.readCachedQuotaFiles(p); ok {
		if debug {
			slog.Debug("AGY GetUsage: returning cached snapshot", "profile", p.Name, "status", fileSnap.Status, "fetchedAt", fileSnap.FetchedAt)
		}
		return fileSnap
	}
	if debug {
		slog.Debug("AGY GetUsage: returning unknown (no cached data)", "profile", p.Name)
	}
	return model.UsageSnapshot{
		ProviderID: string(a.ID()),
		ProfileID:  p.Name,
		Status:     model.UsageUnknown,
		Source:     model.SourceNone,
		FetchedAt:  time.Now(),
	}
}

func (a *Adapter) RefreshUsage(ctx context.Context, p model.Profile) model.UsageSnapshot {
	debug := os.Getenv("NEXUS_AGY_DEBUG") == "1" || os.Getenv("NEXUS_DEBUG") == "1"
	if debug {
		slog.Debug("AGY RefreshUsage: trying live fetch first", "profile", p.Name)
	}
	// F2.8 (issue #228): anchor the profile's identity BEFORE the live probe
	// runs. The AGY CLI answers with whatever Google account is active at the
	// moment it executes, so an account switch in google_accounts.json while
	// the probe is in flight would otherwise let account B's quota be persisted
	// under account A's scope key.
	var identityAnchor string
	if p.AccountScope.Verifiable() {
		identityAnchor = a.profileIdentityAnchor(p)
	}
	if live, ok := a.fetchLiveQuota(ctx, p); ok {
		if p.AccountScope.Verifiable() && a.snapshotBoundToProfile(p, live, identityAnchor) {
			live.AccountScope = p.AccountScope
			// PersistUsageForScope revalidates the generation under the shared
			// cross-process lock, so a profile deleted or re-authenticated while
			// this probe ran never receives this observation.
			_ = quota.NewEngine(quota.DefaultTTL).PersistUsageForScope(p.AccountScope, live)
		}
		if debug {
			slog.Debug("AGY RefreshUsage: returning live snapshot", "profile", p.Name, "status", live.Status, "windows", len(live.Windows))
		}
		return live
	}
	if debug {
		slog.Debug("AGY RefreshUsage: live fetch failed, trying cached", "profile", p.Name)
	}
	if fileSnap, ok := a.readCachedQuotaFiles(p); ok {
		if debug {
			slog.Debug("AGY RefreshUsage: returning cached snapshot", "profile", p.Name, "status", fileSnap.Status, "fetchedAt", fileSnap.FetchedAt)
		}
		return fileSnap
	}
	if debug {
		slog.Debug("AGY RefreshUsage: returning unknown (no cached or live data)", "profile", p.Name)
	}
	return model.UsageSnapshot{
		ProviderID: string(a.ID()),
		ProfileID:  p.Name,
		Status:     model.UsageUnknown,
		Source:     model.SourceNone,
		FetchedAt:  time.Now(),
	}
}

// profileIdentityAnchor resolves the Google identity this profile was
// authenticated with, using only authoritative identity artifacts: the active
// account in google_accounts.json, jetski_state.pbtxt, or the email claim
// inside the profile's own OAuth token. Cache files such as usage.json are
// evidence, not identity proof, and are deliberately ignored. Returns "" when
// no identity can be proven — the caller must then fail closed.
func (a *Adapter) profileIdentityAnchor(p model.Profile) string {
	root, err := config.ProfileRoot(string(a.ID()), p.Name)
	if err != nil {
		return ""
	}
	home := filepath.Join(root, "home")
	if email := a.resolveAuthenticatedEmail(home); email != "" {
		return strings.TrimSpace(email)
	}
	for _, path := range oauthTokenPaths(home) {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if email := emailFromIDToken(data); email != "" {
			return strings.TrimSpace(email)
		}
	}
	return ""
}

// snapshotBoundToProfile is the fail-closed identity gate for persisting a
// live quota observation. The anchor is the profile identity captured before
// the probe started; the observation may only be written to disk when the
// snapshot's account matches that anchor and the identity artifacts still
// agree after the probe finished. Any doubt returns false: the snapshot is
// still returned to the caller (the profile layer discards it or degrades to
// ESTIMATED), but no evidence of another account is ever persisted under this
// profile's scope.
func (a *Adapter) snapshotBoundToProfile(p model.Profile, live model.UsageSnapshot, anchor string) bool {
	anchor = strings.TrimSpace(anchor)
	if anchor == "" {
		return false
	}
	account := strings.TrimSpace(live.Account)
	if account == "" {
		return false
	}
	if !strings.EqualFold(account, anchor) {
		return false
	}
	identityAfter := a.profileIdentityAnchor(p)
	if identityAfter == "" || !strings.EqualFold(identityAfter, anchor) {
		return false
	}
	return true
}

func (a *Adapter) readCachedQuotaFiles(p model.Profile) (model.UsageSnapshot, bool) {
	debug := os.Getenv("NEXUS_AGY_DEBUG") == "1" || os.Getenv("NEXUS_DEBUG") == "1"
	root, _ := config.ProfileRoot(string(a.ID()), p.Name)
	home, _ := config.ProfileHome(string(a.ID()), p.Name)

	// Resolve the authenticated email for this profile so we can reject
	// cached snapshots that belong to a different Google account.
	authEmail := a.resolveAuthenticatedEmail(home)

	candidates := []string{}
	if root != "" {
		candidates = append(candidates, filepath.Join(root, "usage.json"), filepath.Join(root, "quota.json"))
	}
	if home != "" {
		candidates = append(candidates, filepath.Join(home, "usage.json"), filepath.Join(home, "quota.json"))
	}

	if debug {
		slog.Debug("AGY readCachedQuotaFiles: checking candidates", "profile", p.Name, "candidates", candidates, "authEmail", authEmail)
	}

	for _, file := range candidates {
		data, err := os.ReadFile(file)
		if err != nil {
			if debug {
				slog.Debug("AGY readCachedQuotaFiles: file read error", "profile", p.Name, "file", file, "err", err)
			}
			continue
		}

		var s model.UsageSnapshot
		if json.Unmarshal(data, &s) == nil && s.Status != "" && len(s.Windows) > 0 {
			// Mark status as CACHED if it was originally LIVE (consistent with GetCachedUsage)
			if s.Status == model.UsageLive {
				s.Status = model.UsageCached
			}
			// Reject cached snapshot if the profile_id does not match.
			// This prevents a cache file written for a different profile
			// from being served (e.g. after a directory rename or migration).
			if s.ProfileID != "" && s.ProfileID != p.Name {
				if debug {
					slog.Debug("AGY readCachedQuotaFiles: profile_id mismatch rejected", "profile", p.Name, "file", file, "cacheProfileID", s.ProfileID)
				}
				continue
			}
			// Reject cached snapshot if the account does not match the
			// authenticated email. This prevents stale cross-profile cache
			// from being served when profiles share the same data directory.
			if authEmail != "" && s.Account != "" && !strings.EqualFold(authEmail, s.Account) {
				if debug {
					slog.Debug("AGY readCachedQuotaFiles: account mismatch rejected", "profile", p.Name, "file", file, "cacheAccount", s.Account, "authEmail", authEmail)
				}
				continue
			}
			// When auth email cannot be resolved, still require a matching
			// ProfileID. Snapshots without ProfileID and with a non-empty Account
			// are rejected as unattributable.
			if authEmail == "" {
				if s.ProfileID != "" && s.ProfileID != p.Name {
					if debug {
						slog.Debug("AGY readCachedQuotaFiles: missing authEmail requires profile_id match", "profile", p.Name, "file", file, "cacheProfileID", s.ProfileID)
					}
					continue
				}
				if s.ProfileID == "" && s.Account != "" {
					if debug {
						slog.Debug("AGY readCachedQuotaFiles: unattributable account without profile_id rejected", "profile", p.Name, "file", file, "cacheAccount", s.Account)
					}
					continue
				}
			}
			if debug {
				slog.Debug("AGY readCachedQuotaFiles: found UsageSnapshot", "profile", p.Name, "file", file, "status", s.Status, "fetchedAt", s.FetchedAt, "windows", len(s.Windows), "account", s.Account)
			}
			return s, true
		}

		var leg struct {
			Account   string `json:"account"`
			Email     string `json:"email"`
			ModelName string `json:"model_name"`
			FiveHour  struct {
				PercentLeft float64 `json:"percent_left"`
				ResetsIn    string  `json:"resets_in"`
			} `json:"five_hour"`
			Weekly struct {
				PercentLeft float64 `json:"percent_left"`
				ResetsIn    string  `json:"resets_in"`
			} `json:"weekly"`
			ClaudeFiveHour struct {
				PercentLeft *float64 `json:"percent_left"`
				ResetsIn    string   `json:"resets_in"`
			} `json:"claude_five_hour"`
			ClaudeWeekly struct {
				PercentLeft *float64 `json:"percent_left"`
				ResetsIn    string   `json:"resets_in"`
			} `json:"claude_weekly"`
		}
		if json.Unmarshal(data, &leg) == nil && (leg.FiveHour.PercentLeft > 0 || leg.Weekly.PercentLeft > 0 || leg.FiveHour.ResetsIn != "" || leg.ClaudeFiveHour.PercentLeft != nil || leg.ClaudeWeekly.PercentLeft != nil || leg.ClaudeFiveHour.ResetsIn != "" || leg.ClaudeWeekly.ResetsIn != "") {
			if debug {
				slog.Debug("AGY readCachedQuotaFiles: found legacy format", "profile", p.Name, "file", file, "account", firstNonEmpty(leg.Account, leg.Email), "gemini5h", leg.FiveHour.PercentLeft, "geminiWeekly", leg.Weekly.PercentLeft)
			}
			p5h := agyClampPercent(leg.FiveHour.PercentLeft)
			u5h := 100 - p5h
			pWk := agyClampPercent(leg.Weekly.PercentLeft)
			uWk := 100 - pWk

			windows := []model.UsageWindow{
				{
					Kind:             "5h",
					Group:            "gemini",
					RemainingPercent: &p5h,
					UsedPercent:      &u5h,
					ResetDescription: leg.FiveHour.ResetsIn,
				},
				{
					Kind:             "weekly",
					Group:            "gemini",
					RemainingPercent: &pWk,
					UsedPercent:      &uWk,
					ResetDescription: leg.Weekly.ResetsIn,
				},
			}

			// Exhausted (0%) is not absent: emit Claude when the legacy section exists.
			hasClaude := leg.ClaudeFiveHour.PercentLeft != nil || leg.ClaudeWeekly.PercentLeft != nil ||
				leg.ClaudeFiveHour.ResetsIn != "" || leg.ClaudeWeekly.ResetsIn != ""
			if hasClaude {
				c5hVal := 0.0
				if leg.ClaudeFiveHour.PercentLeft != nil {
					c5hVal = *leg.ClaudeFiveHour.PercentLeft
				}
				pC5h := agyClampPercent(c5hVal)
				uC5h := 100 - pC5h
				windows = append(windows, model.UsageWindow{
					Kind:             "claude_5h",
					Group:            "claude_gpt",
					RemainingPercent: &pC5h,
					UsedPercent:      &uC5h,
					ResetDescription: leg.ClaudeFiveHour.ResetsIn,
				})
				cWkVal := 0.0
				if leg.ClaudeWeekly.PercentLeft != nil {
					cWkVal = *leg.ClaudeWeekly.PercentLeft
				}
				pCWk := agyClampPercent(cWkVal)
				uCWk := 100 - pCWk
				windows = append(windows, model.UsageWindow{
					Kind:             "claude_weekly",
					Group:            "claude_gpt",
					RemainingPercent: &pCWk,
					UsedPercent:      &uCWk,
					ResetDescription: leg.ClaudeWeekly.ResetsIn,
				})
			}

			snap := model.UsageSnapshot{
				ProviderID: string(a.ID()),
				ProfileID:  p.Name,
				Account:    firstNonEmpty(leg.Account, leg.Email),
				Status:     model.UsageCached,
				Source:     model.SourceLocalFiles,
				ModelName:  leg.ModelName,
				FetchedAt:  fileModTime(file),
				Windows:    windows,
			}
			if debug {
				slog.Debug("AGY readCachedQuotaFiles: returning legacy snapshot", "profile", p.Name, "fetchedAt", snap.FetchedAt, "age", time.Since(snap.FetchedAt))
			}
			return snap, true
		}
		if debug {
			slog.Debug("AGY readCachedQuotaFiles: file not recognized", "profile", p.Name, "file", file)
		}
	}

	if debug {
		slog.Debug("AGY readCachedQuotaFiles: no valid cache found", "profile", p.Name)
	}
	return model.UsageSnapshot{}, false
}

func fileModTime(path string) time.Time {
	if st, err := os.Stat(path); err == nil {
		return st.ModTime()
	}
	return time.Time{}
}

// resolveAuthenticatedEmail reads the actual Google account email for this
// profile from google_accounts.json or jetski_state.pbtxt. Returns "" when
// no authoritative email can be determined (caller should skip mismatch check).
func (a *Adapter) resolveAuthenticatedEmail(home string) string {
	// 1. google_accounts.json — the canonical active account file.
	accountsFile := filepath.Join(home, ".gemini", "google_accounts.json")
	if data, err := os.ReadFile(accountsFile); err == nil {
		var acc struct {
			Active string `json:"active"`
		}
		if json.Unmarshal(data, &acc) == nil && acc.Active != "" {
			return acc.Active
		}
	}

	// 2. jetski_state.pbtxt — may contain the authenticated email.
	jetskiFile := filepath.Join(home, ".gemini", "antigravity-cli", "jetski_state.pbtxt")
	if data, err := os.ReadFile(jetskiFile); err == nil && len(data) > 0 {
		if matches := emailRegex.FindAllString(string(data), -1); len(matches) > 0 {
			return matches[0]
		}
	}

	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func agyClampPercent(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func (a *Adapter) fetchLiveQuota(ctx context.Context, p model.Profile) (model.UsageSnapshot, bool) {
	debug := os.Getenv("NEXUS_AGY_DEBUG") == "1" || os.Getenv("NEXUS_DEBUG") == "1"
	if debug {
		slog.Debug("AGY fetchLiveQuota: starting", "profile", p.Name)
	}

	if !a.InspectAuth(ctx, p).Authenticated {
		if debug {
			slog.Debug("AGY fetchLiveQuota: not authenticated", "profile", p.Name)
		}
		return model.UsageSnapshot{}, false
	}
	if err := a.Prepare(ctx, p); err != nil {
		if debug {
			slog.Debug("AGY fetchLiveQuota: prepare failed", "profile", p.Name, "err", err)
		}
		return model.UsageSnapshot{}, false
	}
	bin, err := spec.MustGet("agy").ResolveBinary()
	if err != nil {
		if debug {
			slog.Debug("AGY fetchLiveQuota: agy binary not found", "profile", p.Name)
		}
		return model.UsageSnapshot{}, false
	}
	root, err := config.ProfileRoot(string(a.ID()), p.Name)
	if err != nil {
		if debug {
			slog.Debug("AGY fetchLiveQuota: profile root failed", "profile", p.Name, "err", err)
		}
		return model.UsageSnapshot{}, false
	}
	home := filepath.Join(root, "home")
	if err := ensureFreshAccessToken(ctx, home); err != nil {
		if debug {
			slog.Debug("AGY fetchLiveQuota: token refresh failed", "profile", p.Name, "err", security.Redact(err.Error()))
		}
	}
	if accessTokenExpired(home) {
		// Never spawn AGY without a valid access_token: even with BROWSER=false
		// the CLI may still invoke xdg-open and open a Google OAuth tab.
		if debug {
			slog.Debug("AGY fetchLiveQuota: access token expired, refusing live probe", "profile", p.Name)
		}
		return model.UsageSnapshot{}, false
	}
	probeBin, err := runtime.NoBrowserBinDir()
	if err != nil {
		if debug {
			slog.Debug("AGY fetchLiveQuota: no-browser bin dir failed", "profile", p.Name, "err", err)
		}
		return model.UsageSnapshot{}, false
	}
	envOverrides := map[string]string{
		"HOME":            home,
		"XDG_CONFIG_HOME": filepath.Join(home, ".config"),
		"XDG_CACHE_HOME":  filepath.Join(home, ".cache"),
		"XDG_DATA_HOME":   filepath.Join(home, ".local", "share"),
		"XDG_STATE_HOME":  filepath.Join(home, ".local", "state"),
		// probeBin comes first so both $BROWSER and any xdg-open fallback hit
		// a no-op that never opens the host browser.
		"PATH":                   runtime.EnhancedPATH(probeBin, filepath.Dir(bin)),
		"BROWSER":                runtime.NoBrowserHelperPath(probeBin),
		"PYTHON_KEYRING_BACKEND": "keyring.backends.null.Keyring",
	}
	env := runtime.DisableSessionSecretService(runtime.EnvSet(os.Environ(), runtime.ApplyProviderEnv(home, envOverrides)))
	args := []string{"--output-format", "text", "--print-timeout", "12s", "--print=/quota"}
	// Quota probes are deliberately non-interactive and must never initialize
	// Secret Service or open a browser. Interactive re-login is the only path
	// allowed to start Google OAuth.

	if debug {
		slog.Debug("AGY fetchLiveQuota: running agy CLI", "profile", p.Name, "home", home, "bin", bin)
	}

	fetchCtx := ctx
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		fetchCtx, cancel = context.WithTimeout(ctx, 12*time.Second)
		defer cancel()
	}
	out, err := runtime.RunCommandCapture(fetchCtx, bin, args, env, home)
	if err != nil {
		if debug {
			slog.Debug("AGY fetchLiveQuota: agy CLI failed", "profile", p.Name, "err", err, "output", security.Redact(out))
		}
		return model.UsageSnapshot{}, false
	}
	if debug {
		slog.Debug("AGY fetchLiveQuota: agy CLI output", "profile", p.Name, "output", security.Redact(out))
	}
	windows, ok := parseAgyQuotaOutput(out)
	if !ok {
		if debug {
			slog.Debug("AGY fetchLiveQuota: parseAgyQuotaOutput failed", "profile", p.Name, "output", security.Redact(out))
		}
		return model.UsageSnapshot{}, false
	}
	info := a.InspectAuth(ctx, p)
	if debug {
		slog.Debug("AGY fetchLiveQuota: success", "profile", p.Name, "email", info.Email, "windows", len(windows))
	}
	return model.UsageSnapshot{
		ProviderID: string(a.ID()),
		ProfileID:  p.Name,
		Account:    firstNonEmpty(info.Email, p.Name),
		Status:     model.UsageLive,
		Source:     model.SourceCLIOutput,
		ModelName:  "Gemini Flash, Gemini Pro / Claude, GPT",
		FetchedAt:  time.Now(),
		Windows:    windows,
	}, true
}

func parseAgyQuotaOutput(output string) ([]model.UsageWindow, bool) {
	var windows []model.UsageWindow
	for _, raw := range strings.Split(output, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) < 3 {
			continue
		}
		groupName := strings.ToLower(strings.TrimSpace(fields[0]))
		label := strings.ToLower(strings.TrimSpace(fields[1]))
		pct, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(fields[2]), "%"), 64)
		if err != nil {
			continue
		}
		pct = agyClampPercent(pct)
		reset := ""
		var resetAt *time.Time
		if len(fields) >= 4 {
			resetAt = parseAgyResetTime(strings.TrimSpace(fields[3]), time.Now())
			reset = formatAgyReset(strings.TrimSpace(fields[3]))
		}
		group := "gemini"
		if strings.Contains(groupName, "claude") || strings.Contains(groupName, "gpt") {
			group = "claude_gpt"
		}
		kind := "weekly"
		if strings.Contains(label, "five hour") || strings.Contains(label, "5h") {
			kind = "5h"
			if group == "claude_gpt" {
				kind = "claude_5h"
			}
		} else if strings.Contains(label, "weekly") {
			if group == "claude_gpt" {
				kind = "claude_weekly"
			}
		} else {
			continue
		}
		remaining, usedCopy, ok := quota.NormalizePercentEvidence(pct, model.UsageSemanticsRemainingPercent)
		if !ok {
			continue
		}
		windows = append(windows, model.UsageWindow{
			Kind:             kind,
			Group:            group,
			RemainingPercent: &remaining,
			UsedPercent:      &usedCopy,
			ResetDescription: reset,
			ResetTime:        resetAt,
		})
	}
	if !agyQuotaComplete(windows) {
		return nil, false
	}
	return windows, true
}

// agyQuotaComplete accepts output as valid when at least one recognized
// model-family window is present. The AGY CLI may omit entire families when
// a group is exhausted, rate-limited, or when the account subscription does
// not include that family. Requiring both families caused valid partial data
// to be rejected and stale cache to be served instead.
func agyQuotaComplete(windows []model.UsageWindow) bool {
	for _, w := range windows {
		if w.Group == "gemini" || w.Group == "claude_gpt" {
			return true
		}
	}
	return false
}

var agyCountdown = regexp.MustCompile(`(?i)refreshes in\s+(?:(\d+)d)?\s*(?:(\d+)h)?\s*(?:(\d+)m)?`)

// parseAgyResetTime turns the reset field into an absolute time. The CLI prints
// a timestamp or a countdown depending on its version; the countdown has
// one-minute precision, which SameCapacityCycle absorbs.
func parseAgyResetTime(raw string, now time.Time) *time.Time {
	if at, err := time.Parse(time.RFC3339, raw); err == nil {
		if !at.After(now) {
			return nil
		}
		return &at
	}
	match := agyCountdown.FindStringSubmatch(raw)
	if match == nil {
		return nil
	}
	var left time.Duration
	for i, unit := range []time.Duration{24 * time.Hour, time.Hour, time.Minute} {
		if n, err := strconv.Atoi(match[i+1]); err == nil {
			left += time.Duration(n) * unit
		}
	}
	if left <= 0 {
		return nil
	}
	at := now.Add(left).UTC().Truncate(time.Minute)
	return &at
}

func formatAgyReset(raw string) string {
	if raw == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return raw
	}
	d := time.Until(t)
	if d <= 0 {
		return "Quota available"
	}
	hours := int(d.Hours())
	mins := int(d.Minutes()) % 60
	if hours > 0 {
		return fmt.Sprintf("Refreshes in %dh %dm", hours, mins)
	}
	return fmt.Sprintf("Refreshes in %dm", mins)
}

func (a *Adapter) ListConversations(ctx context.Context, p model.Profile, workspace string) ([]model.Session, error) {
	var sessions []model.Session

	homeCandidates := []string{}
	if root, err := config.ProfileRoot(string(a.ID()), p.Name); err == nil {
		homeCandidates = append(homeCandidates, filepath.Join(root, "home"), root)
	}
	if hostHome := security.FindHostHome(); hostHome != "" {
		homeCandidates = append(homeCandidates, hostHome)
	}
	if userProf := os.Getenv("USERPROFILE"); userProf != "" {
		homeCandidates = append(homeCandidates, userProf)
	}
	if appData := os.Getenv("APPDATA"); appData != "" {
		homeCandidates = append(homeCandidates, appData, filepath.Join(appData, "antigravity-cli"))
	}
	if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		homeCandidates = append(homeCandidates, localAppData, filepath.Join(localAppData, "antigravity-cli"))
	}

	seen := make(map[string]bool)
	for _, h := range homeCandidates {
		databasePath := filepath.Join(h, ".gemini", "antigravity-cli", "conversation_summaries.db")
		if err := appendAGYSummarySessions(ctx, databasePath, p.Name, workspace, seen, &sessions); err != nil && ctx.Err() != nil {
			return nil, ctx.Err()
		}
	}
	for _, h := range homeCandidates {
		histCandidates := []string{
			filepath.Join(h, ".gemini", "antigravity-cli", "history.jsonl"),
			filepath.Join(h, "antigravity-cli", "history.jsonl"),
			filepath.Join(h, "history.jsonl"),
		}
		for _, histFile := range histCandidates {
			f, err := os.Open(histFile)
			if err != nil {
				continue
			}
			scanner := bufio.NewScanner(f)
			for scanner.Scan() {
				line := strings.TrimSpace(scanner.Text())
				if line == "" {
					continue
				}
				var entry struct {
					Display        string `json:"display"`
					Timestamp      int64  `json:"timestamp"`
					Workspace      string `json:"workspace"`
					ConversationID string `json:"conversationId"`
				}
				if json.Unmarshal([]byte(line), &entry) == nil && entry.ConversationID != "" {
					if seen[entry.ConversationID] {
						continue
					}
					seen[entry.ConversationID] = true

					t := time.UnixMilli(entry.Timestamp)
					title := entry.Display
					if strings.HasPrefix(title, "/") {
						title = "AGY Session " + entry.ConversationID[:8]
					}
					ws := entry.Workspace
					if ws == "" {
						ws = workspace
					}
					sessions = append(sessions, model.Session{
						ProviderID:      string(a.ID()),
						ProfileID:       p.Name,
						ID:              entry.ConversationID,
						Title:           title,
						Workspace:       ws,
						CreatedAt:       t,
						UpdatedAt:       t,
						ResumeSupported: true,
					})
				}
			}
			f.Close()
		}
	}

	return sessions, nil
}

// appendAGYSummarySessions reads the provider's native session index without
// opening it for writes. history.jsonl remains the fallback for older AGY CLI
// installations and entries that have not reached the summary database yet.
func appendAGYSummarySessions(ctx context.Context, path, profileName, workspace string, seen map[string]bool, sessions *[]model.Session) error {
	uriPath := filepath.ToSlash(path)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath
	}
	uri := (&url.URL{Scheme: "file", Path: uriPath, RawQuery: "mode=ro"}).String()
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return err
	}
	defer db.Close()
	rows, err := db.QueryContext(ctx, `SELECT conversation_id, title, last_modified_time, workspace_uris FROM conversation_summaries`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var title, modified, workspaceURIs sql.NullString
		if err := rows.Scan(&id, &title, &modified, &workspaceURIs); err != nil || id == "" || id == "." || id == ".." || strings.ContainsAny(id, `/\\`) || seen[id] {
			continue
		}
		if info, err := os.Stat(filepath.Join(filepath.Dir(path), "conversations", id+".db")); err != nil || !info.Mode().IsRegular() {
			continue
		}
		seen[id] = true
		updatedAt := parseAGYTimestamp(modified.String)
		ws := workspace
		var uris []string
		if json.Unmarshal([]byte(workspaceURIs.String), &uris) == nil && len(uris) > 0 {
			ws = strings.TrimPrefix(uris[0], "file://")
		}
		label := title.String
		if label == "" {
			label = "AGY Session " + id[:min(len(id), 8)]
		}
		*sessions = append(*sessions, model.Session{ProviderID: "agy", ProfileID: profileName, ID: id, Title: label, Workspace: ws, CreatedAt: updatedAt, UpdatedAt: updatedAt, ResumeSupported: true})
	}
	return rows.Err()
}

func parseAGYTimestamp(raw string) time.Time {
	if parsed, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return parsed
	}
	if parsed, err := time.Parse("2006-01-02 15:04:05.999999999-07:00", raw); err == nil {
		return parsed
	}
	return time.Time{}
}

func (a *Adapter) Resume(ctx context.Context, p model.Profile, sessionID string, args []string) (model.Failure, error) {
	resumeArgs := []string{"--conversation=" + sessionID}
	resumeArgs = append(resumeArgs, args...)
	return a.Run(ctx, p, resumeArgs)
}

func (a *Adapter) ClassifyError(err error, output string) model.Failure {
	return classifier.Classify(err, output)
}
