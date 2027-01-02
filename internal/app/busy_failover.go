package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/IAPro-Community/IAPro-SDK/lease"
	sdkproviders "github.com/IAPro-Community/IAPro-SDK/providers"
	"github.com/IAPro-Community/nexus/internal/control/launcher"
	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/model"
	"github.com/IAPro-Community/nexus/internal/core/profilepolicy"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
	"github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/core/quota"
	"github.com/IAPro-Community/nexus/internal/core/scheduler"
	"github.com/IAPro-Community/nexus/internal/localization"
	"github.com/IAPro-Community/nexus/internal/profile"
)

type runtimeLauncher interface {
	Launch(context.Context, launcher.LaunchOptions) (*registry.RuntimeSession, error)
}

type profileSelector interface {
	SelectBestProfile(ctx context.Context, provider string, workspace string, candidates []model.Profile, accounts map[string]model.AccountInfo, excludeProfiles []string, requirements ...scheduler.SelectionRequirements) (*scheduler.SelectionResult, error)
}

type balancedProfileSelector interface {
	SelectNextBalancedProfile(ctx context.Context, provider string, workspace string, candidates []model.Profile, accounts map[string]model.AccountInfo, excludeProfiles []string, requirements ...scheduler.SelectionRequirements) (*scheduler.SelectionResult, error)
}

func resolveLaunchProfileTracked(ctx context.Context, provider, explicit, workspace, configuredDefault string, candidates []model.Profile, accounts map[string]model.AccountInfo, selector profileSelector, excluded []string, stderr io.Writer, attemptedRefresh map[string]bool, requirements scheduler.SelectionRequirements, balanced ...bool) (string, error) {
	if stderr == nil {
		stderr = os.Stderr
	}
	if attemptedRefresh == nil {
		attemptedRefresh = map[string]bool{}
	}
	excluded = scheduler.ExpandIdentityExclusions(candidates, accounts, excluded)
	names := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		if profileNameExcluded(candidate.Name, excluded) {
			continue
		}
		names = append(names, candidate.Name)
	}
	if len(names) == 0 {
		return "", fmt.Errorf("no usable %s profiles remaining", provider)
	}
	var selectionErr error
	var lastResult *scheduler.SelectionResult
	isBalanced := len(balanced) > 0 && balanced[0]
	selected := profile.ResolveDefault(provider, explicit, names, configuredDefault, func() (string, error) {
		if selector == nil {
			selectionErr = fmt.Errorf("profile selector unavailable")
			return "", selectionErr
		}
		remaining := remainingProfiles(candidates, excluded)
		result, err := selectLaunchProfile(ctx, selector, provider, workspace, remaining, accounts, excluded, isBalanced, requirements)
		lastResult = result
		if err != nil {
			selectionErr = err
			return "", err
		}
		if result == nil || result.SelectedProfile == nil {
			selectionErr = fmt.Errorf("profile selector returned no usable %s profile", provider)
			return "", selectionErr
		}
		return result.SelectedProfile.Name, nil
	})
	// Refresh any stale/unknown authenticated candidates in parallel when automatic
	// selection ran (even if another candidate had fresh cache, so :balanced never
	// picks a wrong leader because a sibling's cache expired or rolled over).
	if strings.TrimSpace(explicit) == "" && selector != nil && lastResult != nil && len(lastResult.NeedsRefresh) > 0 {
		if refreshScopesInParallelTracked(ctx, provider, lastResult.NeedsRefresh, candidates, accounts, stderr, attemptedRefresh) {
			remaining := remainingProfiles(candidates, excluded)
			if result, err := selectLaunchProfile(ctx, selector, provider, workspace, remaining, accounts, excluded, isBalanced, requirements); err == nil && result != nil && result.SelectedProfile != nil {
				lastResult = result
				selectionErr = nil
				selected = result.SelectedProfile.Name
			} else if err != nil {
				selectionErr = err
				lastResult = result
			}
		}
	}
	if strings.TrimSpace(explicit) == "" && selectionErr != nil {
		// Typed decision: the reject reasons are localized, so matching their
		// text would silently stop refreshing the moment a message changes.
		if lastResult.QuotaUnverifiable() {
			remaining := remainingProfiles(candidates, excluded)
			if refreshLaunchCandidatesTracked(ctx, provider, explicit, remaining, accounts, stderr, attemptedRefresh) && selector != nil {
				result, err := selectLaunchProfile(ctx, selector, provider, workspace, remaining, accounts, excluded, isBalanced, requirements)
				if err == nil && result != nil && result.SelectedProfile != nil {
					if result.UsedAuxiliaryFallback {
						fmt.Fprintf(stderr, "%s\n", localization.T("launch.auxiliaryFallback", map[string]any{
							"Provider": provider, "Profile": result.SelectedProfile.Name,
						}))
					}
					return result.SelectedProfile.Name, nil
				}
			}
			if fallback := findHealthyFallbackProfile(names, configuredDefault, accounts); fallback != "" {
				if launchProfileOverrideRequested() {
					fmt.Fprintf(stderr, "%s\n", localization.T("launch.realtimeQuotaUnavailableExplicit", map[string]any{
						"Provider": provider, "Profile": fallback,
					}))
					return fallback, nil
				}
				fmt.Fprintf(stderr, "%s\n", localization.T("launch.realtimeQuotaUnavailable"))
				fmt.Fprintf(stderr, "%s\n", localization.T("launch.realtimeQuotaHint", map[string]any{
					"P": progName(), "Provider": provider, "Fallback": fallback,
				}))
				return "", fmt.Errorf("%s", localization.T("launch.quotaUnverifiable", map[string]any{"Provider": provider}))
			}
		}
		return "", selectionErr
	}
	if !containsProfileName(names, selected) {
		return "", fmt.Errorf("profile %q is not configured for provider %s", selected, provider)
	}
	if strings.TrimSpace(explicit) == "" {
		reportChosenAccount(stderr, provider, selected, lastResult)
	}
	if lastResult != nil && lastResult.UsedAuxiliaryFallback {
		fmt.Fprintf(stderr, "%s\n", localization.T("launch.auxiliaryFallback", map[string]any{
			"Provider": provider, "Profile": selected,
		}))
	}
	return selected, nil
}

// reportChosenAccount says which account automatic selection picked and why.
func reportChosenAccount(w io.Writer, provider, selected string, result *scheduler.SelectionResult) {
	if result == nil {
		return
	}
	for _, ev := range result.Evaluations {
		if ev.Profile.Name != selected {
			continue
		}
		if reasons := explainFactors(ev.Factors); len(reasons) > 0 {
			fmt.Fprintf(w, "%s\n", localization.T("launch.accountChosen", map[string]any{
				"Provider": provider, "Profile": selected, "Reason": strings.Join(reasons, "; "),
			}))
		}
		return
	}
}

func selectLaunchProfile(ctx context.Context, selector profileSelector, provider, workspace string, candidates []model.Profile, accounts map[string]model.AccountInfo, excluded []string, balanced bool, requirements scheduler.SelectionRequirements) (*scheduler.SelectionResult, error) {
	choose := func() (*scheduler.SelectionResult, error) {
		return chooseLaunchProfile(ctx, selector, provider, workspace, candidates, accounts, excluded, balanced, requirements)
	}
	// Claim the account so a launch starting at the same moment picks another.
	if s, ok := selector.(*scheduler.Selector); ok {
		return s.SelectReserved(ctx, provider, candidates, accounts, choose)
	}
	return choose()
}

func chooseLaunchProfile(ctx context.Context, selector profileSelector, provider, workspace string, candidates []model.Profile, accounts map[string]model.AccountInfo, excluded []string, balanced bool, requirements scheduler.SelectionRequirements) (*scheduler.SelectionResult, error) {
	if balanced {
		balancedSelector, ok := selector.(balancedProfileSelector)
		if !ok {
			return nil, fmt.Errorf("balanced profile selection is unavailable")
		}
		return balancedSelector.SelectNextBalancedProfile(ctx, provider, workspace, candidates, accounts, excluded, requirements)
	}
	return selector.SelectBestProfile(ctx, provider, workspace, candidates, accounts, excluded, requirements)
}

func refreshLaunchCandidatesTracked(ctx context.Context, providerName, explicitProfile string, candidates []model.Profile, accounts map[string]model.AccountInfo, stderr io.Writer, attempted map[string]bool) bool {
	if strings.TrimSpace(explicitProfile) != "" {
		return false
	}
	if s, ok := spec.Get(providerName); ok && s.Quota == spec.QuotaUnsupported {
		return false
	}
	now := time.Now()
	var toProbe []model.Profile
	for _, p := range candidates {
		if attempted != nil && attempted[p.Name] {
			continue
		}
		acc, ok := accounts[p.Name]
		if !ok || !acc.Authenticated {
			continue
		}
		if acc.Usage.Status == model.UsageError && strings.EqualFold(strings.TrimSpace(acc.Usage.DiagnosticCode), "AUTH_REQUIRED") {
			continue
		}
		qv := quota.BuildQuotaView(acc.Usage, acc.Email, acc.Plan)
		proj := qv.ProjectionAt(now, quota.DefaultTTL, acc.Authenticated, string(acc.Health))
		if proj.TruthState == quota.TruthStale || proj.TruthState == quota.TruthUnknown || proj.NeedsResetReprobe {
			toProbe = append(toProbe, p)
			if attempted != nil {
				attempted[p.Name] = true
			}
		}
	}
	if len(toProbe) == 0 {
		return false
	}
	if stderr != nil {
		fmt.Fprintf(stderr, "%s\n", localization.T("launch.refreshingAccounts", map[string]any{
			"Count": len(toProbe), "Provider": providerName,
		}))
	}
	outcomes := profile.RefreshUsageBatch(ctx, toProbe, sdkproviders.BatchOptions{
		MaxConcurrency:  4,
		PerProbeTimeout: 10 * time.Second,
		GlobalTimeout:   15 * time.Second,
	})
	refreshed := false
	for _, out := range outcomes {
		name := out.Account.Scope.ProfileID
		acc, ok := accounts[name]
		if !ok {
			continue
		}
		acc.Usage = profile.GetSanitizedUsageSnapshot(providerName, name, acc.Email)
		accounts[name] = acc
		refreshed = true
	}
	return refreshed
}

func refreshScopesInParallelTracked(ctx context.Context, providerName string, scopes []model.AccountScope, candidates []model.Profile, accounts map[string]model.AccountInfo, stderr io.Writer, attempted map[string]bool) bool {
	wanted := make(map[string]bool, len(scopes))
	for _, sc := range scopes {
		if sc.ProfileID != "" && (attempted == nil || !attempted[sc.ProfileID]) {
			wanted[sc.ProfileID] = true
		}
	}
	var toProbe []model.Profile
	for _, p := range candidates {
		if wanted[p.Name] {
			if acc, ok := accounts[p.Name]; ok && acc.Authenticated {
				if acc.Usage.Status == model.UsageError && strings.EqualFold(strings.TrimSpace(acc.Usage.DiagnosticCode), "AUTH_REQUIRED") {
					continue
				}
				toProbe = append(toProbe, p)
				if attempted != nil {
					attempted[p.Name] = true
				}
			}
		}
	}
	if len(toProbe) == 0 {
		return false
	}
	if stderr != nil {
		fmt.Fprintf(stderr, "%s\n", localization.T("launch.revalidatingAccounts", map[string]any{
			"Count": len(toProbe), "Provider": providerName,
		}))
	}
	outcomes := profile.RefreshUsageBatch(ctx, toProbe, sdkproviders.BatchOptions{
		MaxConcurrency:  4,
		PerProbeTimeout: 10 * time.Second,
		GlobalTimeout:   15 * time.Second,
	})
	refreshed := false
	for _, out := range outcomes {
		name := out.Account.Scope.ProfileID
		if acc, ok := accounts[name]; ok {
			acc.Usage = profile.GetSanitizedUsageSnapshot(providerName, name, acc.Email)
			accounts[name] = acc
			refreshed = true
		}
	}
	return refreshed
}

func findHealthyFallbackProfile(names []string, configuredDefault string, accounts map[string]model.AccountInfo) string {
	if configuredDefault != "" && containsProfileName(names, configuredDefault) {
		if acc, ok := accounts[configuredDefault]; ok && isAccountHealthyForFallback(acc) {
			return configuredDefault
		}
	}
	for _, name := range names {
		if acc, ok := accounts[name]; ok && isAccountHealthyForFallback(acc) {
			return name
		}
	}
	return ""
}

func isAccountHealthyForFallback(acc model.AccountInfo) bool {
	if !acc.Authenticated {
		return false
	}
	if acc.Health != model.HealthHealthy {
		return false
	}
	if acc.Usage.Status == model.UsageRateLimited {
		return false
	}
	return true
}

// launchProfileOverrideRequested reports whether the user explicitly accepted
// launching without verified quota evidence. The flag is opt-in per launch:
// automatic selection stays fail-closed by default.
func launchProfileOverrideRequested() bool {
	if os.Getenv("NEXUS_ACCEPT_UNVERIFIED_QUOTA") == "1" {
		return true
	}
	for _, arg := range os.Args[1:] {
		if arg == "--accept-unverified-quota" {
			return true
		}
	}
	return false
}

func launchWithBusyFailover(
	ctx context.Context,
	l runtimeLauncher,
	selector profileSelector,
	provider, explicit, workspace, configuredDefault string,
	candidates []model.Profile,
	accounts map[string]model.AccountInfo,
	base launcher.LaunchOptions,
	stderr io.Writer,
	automaticFallback bool,
	balanced ...bool,
) (*registry.RuntimeSession, string, error) {
	return launchWithBusyFailoverTracked(ctx, l, selector, provider, explicit, workspace, configuredDefault, candidates, accounts, base, stderr, automaticFallback, nil, balanced...)
}

func launchWithBusyFailoverTracked(
	ctx context.Context,
	l runtimeLauncher,
	selector profileSelector,
	provider, explicit, workspace, configuredDefault string,
	candidates []model.Profile,
	accounts map[string]model.AccountInfo,
	base launcher.LaunchOptions,
	stderr io.Writer,
	automaticFallback bool,
	attemptedRefresh map[string]bool,
	balanced ...bool,
) (*registry.RuntimeSession, string, error) {
	return launchWithBusyFailoverTrackedMode(ctx, l, selector, provider, explicit, workspace, configuredDefault, candidates, accounts, base, stderr, automaticFallback, attemptedRefresh, false, balanced...)
}

func launchWithSelectedProfileFallbackTracked(
	ctx context.Context,
	l runtimeLauncher,
	selector profileSelector,
	provider, explicit, workspace, configuredDefault string,
	candidates []model.Profile,
	accounts map[string]model.AccountInfo,
	base launcher.LaunchOptions,
	stderr io.Writer,
	automaticFallback bool,
	attemptedRefresh map[string]bool,
	balanced ...bool,
) (*registry.RuntimeSession, string, error) {
	return launchWithBusyFailoverTrackedMode(ctx, l, selector, provider, explicit, workspace, configuredDefault, candidates, accounts, base, stderr, automaticFallback, attemptedRefresh, true, balanced...)
}

func launchWithBusyFailoverTrackedMode(
	ctx context.Context,
	l runtimeLauncher,
	selector profileSelector,
	provider, explicit, workspace, configuredDefault string,
	candidates []model.Profile,
	accounts map[string]model.AccountInfo,
	base launcher.LaunchOptions,
	stderr io.Writer,
	automaticFallback bool,
	attemptedRefresh map[string]bool,
	fallbackSelectedProfile bool,
	balanced ...bool,
) (*registry.RuntimeSession, string, error) {
	if stderr == nil {
		stderr = os.Stderr
	}
	if attemptedRefresh == nil {
		attemptedRefresh = map[string]bool{}
	}
	balancedRequest := len(balanced) > 0 && balanced[0]
	// :balance is an explicit request to rotate accounts, so it may skip a
	// profile that cannot be admitted even when automatic fallback is disabled.
	// Ordinary automatic selection still obeys the user's fallback setting.
	currentExplicit := explicit
	allowFailover := strings.TrimSpace(explicit) == "" && (automaticFallback || balancedRequest)
	if fallbackSelectedProfile && strings.TrimSpace(explicit) != "" {
		allowFailover = true
	}
	var excluded []string
	var lastBusy string
	attempted := map[string]bool{}

	for {
		selected, err := resolveLaunchProfileTracked(ctx, provider, currentExplicit, workspace, configuredDefault, candidates, accounts, selector, excluded, stderr, attemptedRefresh, scheduler.SelectionRequirements{Model: launchRequestedModel(base.Model, base.Args)}, balanced...)
		if err != nil {
			if lastBusy != "" {
				return nil, lastBusy, fmt.Errorf("%s profile %s is busy and no fallback profiles are available", provider, lastBusy)
			}
			return nil, "", err
		}
		if attempted[selected] {
			return nil, selected, fmt.Errorf("%s profile %s is busy and no fallback profiles are available", provider, selected)
		}
		attempted[selected] = true

		opts := base
		opts.ProviderID = provider
		opts.ProfileID = selected
		if strings.TrimSpace(opts.Workspace) == "" {
			opts.Workspace = workspace
		}
		session, err := launchReserved(ctx, l, opts, candidates, accounts)
		if errors.Is(err, lease.ErrReconcile) {
			return session, selected, err
		}
		if err == nil {
			return session, selected, nil
		}
		if !isUnavailableProfileError(err) {
			return nil, selected, err
		}
		if !allowFailover {
			return nil, selected, fmt.Errorf("%w", err)
		}
		lastBusy = selected
		excluded = append(excluded, selected)
		currentExplicit = ""
		fmt.Fprintf(stderr, "⚠ Profile %s:%s cannot accept a new run. Automatically falling back...\n", provider, selected)
	}
}

func isUnavailableProfileError(err error) bool {
	return errors.Is(err, lease.ErrBusy) || errors.Is(err, codex.ErrTUIBusy) || errors.Is(err, profilepolicy.ErrProfileBusy)
}

func launchRequestedModel(explicit string, args []string) string {
	if strings.TrimSpace(explicit) != "" {
		return explicit
	}
	for i, arg := range args {
		if strings.HasPrefix(arg, "--model=") {
			return strings.TrimPrefix(arg, "--model=")
		}
		if (arg == "--model" || arg == "-m") && i+1 < len(args) {
			return args[i+1]
		}
	}
	return ""
}

func busyProfileError(provider, profileName string) error {
	return fmt.Errorf("%s profile %s is busy (profile lock held by another session); stop the existing session or retry shortly", provider, profileName)
}

func remainingProfiles(candidates []model.Profile, excluded []string) []model.Profile {
	out := make([]model.Profile, 0, len(candidates))
	for _, candidate := range candidates {
		if profileNameExcluded(candidate.Name, excluded) {
			continue
		}
		out = append(out, candidate)
	}
	return out
}

func profileNameExcluded(name string, excluded []string) bool {
	for _, item := range excluded {
		if item == name {
			return true
		}
	}
	return false
}

func containsProfileName(names []string, wanted string) bool {
	for _, name := range names {
		if name == wanted {
			return true
		}
	}
	return false
}

func launchReserved(ctx context.Context, l runtimeLauncher, opts launcher.LaunchOptions, profiles []model.Profile, accounts map[string]model.AccountInfo) (session *registry.RuntimeSession, err error) {
	guard, err := scheduler.ReserveLaunch(ctx, opts.ProviderID, opts.ProfileID, profiles, accounts)
	if err != nil {
		return nil, err
	}
	finished := false
	defer func() {
		if finishErr := guard.Finish(finished); finishErr != nil {
			err = errors.Join(lease.ErrReconcile, err, finishErr)
		}
	}()
	valid, err := guard.Valid(ctx)
	if err != nil || !valid {
		finished = true
		return nil, errors.Join(lease.ErrStale, err)
	}
	session, err = l.Launch(guard.Context(), opts)
	finished = true
	return session, err
}
