// Package devin implements the direct-execution provider contract for the
// Devin CLI (Cognition).
package devin

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/core/classifier"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/core/security"
	"github.com/IAPro-Community/nexus/internal/runtime"
)

// Adapter runs Devin with the same isolated profile HOME semantics as the
// supervised control driver.
type Adapter struct{}

func New() *Adapter                     { return &Adapter{} }
func (a *Adapter) ID() model.ProviderID { return model.ProviderDevin }
func (a *Adapter) Name() string         { return "Devin CLI" }

func (a *Adapter) Capabilities() model.Capabilities {
	return model.Capabilities{
		Login: true, Logout: true, Usage: false, Conversations: false, Resume: true,
		CrossAccountResume: false, HotAccountSwitch: false, IsolatedRuntime: true, ProjectBinding: true,
	}
}

const devinAuthCacheTTL = 3 * time.Minute

type devinAuthCacheEntry struct {
	info      model.AccountInfo
	fetchedAt time.Time
}

var (
	devinAuthCache   = map[string]devinAuthCacheEntry{}
	devinAuthCacheMu sync.Mutex
	devinStatusRun   = runtime.RunCommandCapture
)

func devinBinary() (string, error) {
	return spec.MustGet("devin").ResolveBinary()
}

// ParseVersion extracts "3000.16.16" from "devin 3000.16.16 (37875ab7ce1e)".
func ParseVersion(out string) string {
	fields := strings.Fields(strings.TrimSpace(out))
	if len(fields) >= 2 && strings.EqualFold(fields[0], "devin") {
		return fields[1]
	}
	if len(fields) >= 1 {
		return fields[0]
	}
	return ""
}

func (a *Adapter) Detect(ctx context.Context) model.DetectionResult {
	bin, err := devinBinary()
	if err != nil {
		return model.DetectionResult{Installed: false, Error: "devin binary not found in PATH"}
	}
	out, runErr := runtime.RunCommandCapture(ctx, bin, []string{"--version"}, os.Environ(), "")
	version := ParseVersion(out)
	if runErr != nil && version == "" {
		version = "unknown"
	}
	return model.DetectionResult{Installed: true, BinaryPath: bin, Version: version}
}

// Prepare creates the profile home and the directories Devin requires.
func (a *Adapter) Prepare(ctx context.Context, p model.Profile) error {
	home, err := config.ProfileHome(string(a.ID()), p.Name)
	if err != nil {
		return err
	}
	for _, dir := range spec.DevinProfileDirs(home) {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}
	cfg, _ := config.LoadConfig()
	return security.ApplyIsolation(home, security.GetPolicy(cfg.IsolationPreset))
}

func (a *Adapter) profileEnv(p model.Profile, bin string) []string {
	home, _ := config.ProfileHome(string(a.ID()), p.Name)
	return spec.MustGet("devin").OverlayEnv(os.Environ(), home, filepath.Dir(bin), p.Name)
}

func (a *Adapter) Run(ctx context.Context, p model.Profile, args []string) (model.Failure, error) {
	if err := a.Prepare(ctx, p); err != nil {
		return model.Failure{Kind: model.FailureCommand, Message: err.Error()}, err
	}
	bin, err := devinBinary()
	if err != nil {
		return model.Failure{Kind: model.FailureProvider, Message: "devin binary not found"}, err
	}
	cwd, _ := os.Getwd()
	fullArgs := append(append([]string(nil), spec.DevinInProcessArgs...), args...)
	return runtime.RunInteractive(bin, fullArgs, a.profileEnv(p, bin), cwd)
}

func (a *Adapter) Login(ctx context.Context, p model.Profile) error {
	invalidateDevinAuthCache(p.Name)
	_, err := a.Run(ctx, p, []string{"auth", "login"})
	return err
}

func (a *Adapter) Logout(ctx context.Context, p model.Profile) error {
	invalidateDevinAuthCache(p.Name)
	_, err := a.Run(ctx, p, []string{"auth", "logout"})
	return err
}

func invalidateDevinAuthCache(profile string) {
	devinAuthCacheMu.Lock()
	defer devinAuthCacheMu.Unlock()
	delete(devinAuthCache, profile)
}

// ParseAuthStatus reads `devin auth status`. It reports authentication only
// for an explicit "Logged in" line, never for "Not logged in".
func ParseAuthStatus(out string) (authenticated bool, email, plan string) {
	for _, line := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		switch {
		case strings.HasPrefix(lower, "logged in"):
			authenticated = true
		case strings.HasPrefix(lower, "email:"):
			email = strings.TrimSpace(trimmed[len("email:"):])
		case strings.HasPrefix(lower, "plan:"):
			plan = strings.TrimSpace(trimmed[len("plan:"):])
		}
	}
	return authenticated, email, plan
}

func (a *Adapter) InspectAuth(ctx context.Context, p model.Profile) model.AccountInfo {
	devinAuthCacheMu.Lock()
	if entry, ok := devinAuthCache[p.Name]; ok && time.Since(entry.fetchedAt) < devinAuthCacheTTL {
		info := entry.info
		devinAuthCacheMu.Unlock()
		return info
	}
	devinAuthCacheMu.Unlock()

	info := model.AccountInfo{
		Plan: "Devin", Status: "Not authenticated", Health: model.HealthAuthRequired,
		Usage: model.UsageSnapshot{ProviderID: string(a.ID()), ProfileID: p.Name, Status: model.UsageUnknown, Source: model.SourceNone},
	}
	if err := a.Prepare(ctx, p); err != nil {
		info.Status = err.Error()
		info.Health = model.HealthUnknown
		return info
	}
	bin, err := devinBinary()
	if err != nil {
		return info
	}
	statusCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	args := append(append([]string(nil), spec.DevinInProcessArgs...), "auth", "status")
	out, err := devinStatusRun(statusCtx, bin, args, a.profileEnv(p, bin), "")
	if authenticated, email, plan := ParseAuthStatus(out); err == nil && authenticated {
		info.Authenticated = true
		info.Status = "Authenticated"
		info.Health = model.HealthHealthy
		info.Email = email
		if plan != "" {
			info.Plan = "Devin " + plan
		}
	}

	devinAuthCacheMu.Lock()
	devinAuthCache[p.Name] = devinAuthCacheEntry{info: info, fetchedAt: time.Now()}
	devinAuthCacheMu.Unlock()
	return info
}

func (a *Adapter) GetUsage(ctx context.Context, p model.Profile) model.UsageSnapshot {
	return model.UsageSnapshot{
		ProviderID: string(a.ID()),
		ProfileID:  p.Name,
		Status:     model.UsageUnsupported,
		Source:     model.SourceNone,
		FetchedAt:  time.Now(),
	}
}

func (a *Adapter) RefreshUsage(ctx context.Context, p model.Profile) model.UsageSnapshot {
	return a.GetUsage(ctx, p)
}

func (a *Adapter) ListConversations(ctx context.Context, p model.Profile, workspace string) ([]model.Session, error) {
	// `devin list` prints a human table for the current directory only. Nexus
	// does not scrape it until Devin offers a machine-readable listing.
	return nil, nil
}

func (a *Adapter) Resume(ctx context.Context, p model.Profile, sessionID string, args []string) (model.Failure, error) {
	resume := spec.MustGet("devin").Resume(sessionID)
	resume = append(resume, args...)
	return a.Run(ctx, p, resume)
}

func (a *Adapter) ClassifyError(err error, output string) model.Failure {
	return classifier.Classify(err, output)
}
