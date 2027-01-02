package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
	providerspec "github.com/IAPro-Community/nexus/internal/core/provider/spec"
	"github.com/IAPro-Community/nexus/internal/localization"
)

// codexResumeRequest is a request to reopen a Codex conversation that Nexus
// answers itself: Codex's own picker and --last hide other accounts' threads.
type codexResumeRequest struct {
	target     string // id, id prefix or exact title; empty means pick one
	last       bool
	automation bool
	extra      []string
}

// parseCodexResume reads `resume ...` and `--continue`. ok is false when the
// command line is something else and must reach Codex untouched.
func parseCodexResume(args []string) (codexResumeRequest, bool) {
	var req codexResumeRequest
	switch {
	case len(args) > 0 && args[0] == "resume":
		args = args[1:]
	case hasProviderLaunchFlag(args, "--continue"):
		return codexResumeRequest{last: true, extra: removeProviderLaunchFlag(args, "--continue")}, true
	default:
		return req, false
	}
	if hasProviderLaunchFlag(args, "--help") || hasProviderLaunchFlag(args, "-h") || hasProviderLaunchFlag(args, "--remote") {
		return req, false
	}
	req.last = hasProviderLaunchFlag(args, "--last")
	req.automation = hasProviderLaunchFlag(args, "--all") || hasProviderLaunchFlag(args, "--include-non-interactive")
	for _, flag := range []string{"--last", "--all", "--include-non-interactive"} {
		args = removeProviderLaunchFlag(args, flag)
	}
	if !req.last {
		for i, arg := range args {
			if codex.IsSessionID(arg) || (i == 0 && !strings.HasPrefix(arg, "-")) {
				req.target = arg
				args = append(append([]string(nil), args[:i]...), args[i+1:]...)
				break
			}
		}
	}
	req.extra = args
	return req, true
}

func resumeCodex(profile string, req codexResumeRequest) error {
	if req.target == "" && !req.last {
		return resumeFromPicker(true, req.automation, profile, req.extra)
	}
	sessions, err := codex.ListUnifiedResumeSessions(context.Background())
	if err != nil {
		return err
	}
	if req.last {
		selected, ok := latestCodexSession(sessions, mustWorkingDirectory(), req.automation)
		if !ok {
			return errors.New(localization.T("resume.noneInProject"))
		}
		return openCodexConversation(selected, profile, req.extra)
	}
	if selected, ok := findCodexSession(sessions, req.target); ok {
		return openCodexConversation(selected, profile, req.extra)
	}
	// Codex reports an unknown conversation better than Nexus could.
	return launchProvider("codex", profile, append([]string{"resume", req.target}, req.extra...), false)
}

func latestCodexSession(sessions []codex.UnifiedResumeSession, workspace string, automation bool) (codex.UnifiedResumeSession, bool) {
	var latest codex.UnifiedResumeSession
	for _, s := range sessions {
		if s.UnavailableReason != "" || (s.Automation && !automation) || !sessionWorkspaceMatches(s.Workspace, workspace) {
			continue
		}
		if latest.ID == "" || s.UpdatedAt.After(latest.UpdatedAt) {
			latest = s
		}
	}
	return latest, latest.ID != ""
}

// findCodexSession matches a full id, or a title or id prefix only one has.
func findCodexSession(sessions []codex.UnifiedResumeSession, target string) (codex.UnifiedResumeSession, bool) {
	var found codex.UnifiedResumeSession
	matches := 0
	for _, s := range sessions {
		if strings.EqualFold(s.ID, target) {
			return s, true
		}
		if s.Title == target || (len(target) >= 8 && strings.HasPrefix(s.ID, target)) {
			found = s
			matches++
		}
	}
	return found, matches == 1
}

// openCodexConversation continues a conversation with the requested account or,
// when none was requested, with the most available one.
func openCodexConversation(s codex.UnifiedResumeSession, profile string, extra []string) error {
	if s.UnavailableReason != "" {
		return errors.New(s.UnavailableReason)
	}
	holder, open := codex.SessionHolder(s.ID)
	var required bool
	if !open && !s.Diverged {
		required = codex.ResumeNeedsCreator(context.Background())
	}
	profile, notice, err := codexResumeProfile(s, profile, holder, open, required)
	if err != nil {
		return err
	}
	if notice != "" {
		fmt.Fprintln(os.Stderr, notice)
	}
	enterSessionWorkspace(s.Workspace)
	args := append(providerspec.MustGet("codex").Resume(s.ID), extra...)
	return launchProvider("codex", profile, args, false)
}

// codexResumeProfile settles the cases where only one account can continue the
// conversation correctly. An empty profile leaves the choice to availability.
func codexResumeProfile(s codex.UnifiedResumeSession, requested, holder string, open, creatorOnly bool) (profile, notice string, err error) {
	only, reason := "", ""
	switch {
	case open:
		only, reason = holder, "resume.openElsewhere"
	case s.Diverged:
		only, reason = s.Profile, "resume.divergedCopies"
	case creatorOnly && s.AccountID != "":
		only, reason = s.Profile, "resume.creatorRequired"
	default:
		return requested, "", nil
	}
	account := only
	if account == "" {
		account = localization.T("resume.outsideNexus")
	}
	explicit, balanced := resolveProfileSelection(requested)
	message := localization.T(reason, map[string]any{"Account": account})
	if only == "" || (explicit != "" && !balanced && explicit != only) {
		return "", "", errors.New(message)
	}
	return only, message, nil
}
