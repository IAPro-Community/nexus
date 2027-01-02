package nexus

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/core/config"
	"github.com/IAPro-Community/nexus/internal/core/historysync"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/claude"
	"github.com/IAPro-Community/nexus/internal/core/provider/adapters/codex"
	"github.com/IAPro-Community/nexus/internal/profile"
)

// TypedAgentError is why a typed agent keeps its login, as a stable code.
type TypedAgentError struct{ Code string }

func (e TypedAgentError) Error() string { return "typed agent: " + e.Code }

// TypedAgentAccount is a connected account the conversation could continue with.
type TypedAgentAccount struct {
	ProfileID string `json:"profile_id"`
	Suggested bool   `json:"suggested"`
	// SameAsComputer means both logins are the same account of the service.
	SameAsComputer bool   `json:"same_as_computer"`
	Command        string `json:"command"`
}

// TypedAgentOffer is everything a person needs to decide about the change.
type TypedAgentOffer struct {
	protocol.TypedAgentData
	Accounts []TypedAgentAccount `json:"accounts"`
}

// connectedAccounts lists accounts that can be used to work, and whether each
// one is the account this computer is signed in to.
var connectedAccounts = func(ctx context.Context, provider string) ([]TypedAgentAccount, error) {
	profiles, err := profile.List()
	if err != nil {
		return nil, err
	}
	accounts := []TypedAgentAccount{}
	for _, p := range profiles {
		if p.Provider != provider || p.Disabled || monitoringProfileExcluded(p) {
			continue
		}
		info, err := profile.GetAccountInfoContext(ctx, provider, p.Name)
		if err != nil || !info.Authenticated {
			continue
		}
		same := false
		switch provider {
		case "claude":
			host := claude.HostAccountEmail()
			same = host != "" && strings.EqualFold(host, info.Email)
		case "codex":
			host := codex.HostAuthAccountID()
			same = host != "" && host == info.ExternalAccountID
		}
		accounts = append(accounts, TypedAgentAccount{ProfileID: p.Name, SameAsComputer: same})
	}
	return accounts, nil
}

var codexNeedsCreator = codex.ResumeNeedsCreator

// codexCarries tells whether an account may continue a conversation of Codex.
// Asking Codex whether it needs the creator takes a moment, so it comes last.
func codexCarries(s codex.UnifiedResumeSession, profileName string, needsCreator func() bool) bool {
	return s.Profile == profileName || !s.Diverged && (s.AccountID == "" || !needsCreator())
}

// carriesConversation prepares the account the way `nexus claude` and
// `nexus codex` do and returns a code when it cannot open the conversation.
var carriesConversation = func(ctx context.Context, provider, profileName, sessionID string) string {
	switch provider {
	case "claude":
		home, err := config.ProfileHome("claude", profileName)
		if err != nil || historysync.SyncProviderHistory("claude", profileName, home) != nil {
			return protocol.TypedAgentAccount
		}
		if !claude.HasConversation(profileName, sessionID) {
			return protocol.TypedAgentUnproven
		}
		return ""
	case "codex":
		// The copy itself is made by the new command, after this one is closed
		// and its last words are saved.
		sessions, err := codex.ListUnifiedResumeSessions(ctx)
		if err != nil {
			return protocol.TypedAgentUnproven
		}
		at := slices.IndexFunc(sessions, func(s codex.UnifiedResumeSession) bool { return s.ID == sessionID })
		if at < 0 || sessions[at].UnavailableReason != "" {
			return protocol.TypedAgentUnproven
		}
		if !codexCarries(sessions[at], profileName, func() bool { return codexNeedsCreator(ctx) }) {
			return protocol.TypedAgentBound
		}
		return ""
	}
	return protocol.TypedAgentUnproven
}

// TypedAgent describes the agent typed into a terminal and the accounts that
// could continue it. It changes nothing.
func (s *RuntimeApplicationService) TypedAgent(ctx context.Context, runtimeID string) (TypedAgentOffer, error) {
	offer := TypedAgentOffer{Accounts: []TypedAgentAccount{}}
	if err := s.askTypedAgent(ctx, runtimeID, protocol.CmdTypedAgent, nil, &offer.TypedAgentData); err != nil {
		return offer, err
	}
	accounts, err := connectedAccounts(ctx, offer.ProviderID)
	if err != nil {
		return offer, err
	}
	chosen, _ := config.GetDefaultProfile(offer.ProviderID)
	suggested := slices.IndexFunc(accounts, func(a TypedAgentAccount) bool { return a.ProfileID == chosen })
	if suggested < 0 {
		suggested = 0
	}
	for i := range accounts {
		accounts[i].Suggested = i == suggested
		if offer.ProviderSessionID != "" {
			accounts[i].Command, _ = driver.ResumeCommand(offer.ProviderID, accounts[i].ProfileID, offer.ProviderSessionID, offer.Options)
		}
	}
	offer.Accounts = accounts
	return offer, nil
}

// SwitchTypedAgent continues the conversation with the chosen account, in the
// same terminal. Everything that can be refused is refused before the agent is
// asked to close.
func (s *RuntimeApplicationService) SwitchTypedAgent(ctx context.Context, runtimeID string, wanted protocol.TypedAgentPayload) (protocol.TypedAgentData, error) {
	var current, done protocol.TypedAgentData
	if err := config.ValidateProfileName(wanted.ProfileID); err != nil {
		return current, TypedAgentError{protocol.TypedAgentAccount}
	}
	if err := s.askTypedAgent(ctx, runtimeID, protocol.CmdTypedAgent, nil, &current); err != nil {
		return current, err
	}
	if current.Blocked != "" {
		return current, TypedAgentError{current.Blocked}
	}
	if current.ProviderSessionID != wanted.ProviderSessionID || !current.StartedAt.Equal(wanted.StartedAt) {
		return current, TypedAgentError{protocol.TypedAgentChanged}
	}
	accounts, err := connectedAccounts(ctx, current.ProviderID)
	if err != nil {
		return current, err
	}
	if !slices.ContainsFunc(accounts, func(a TypedAgentAccount) bool { return a.ProfileID == wanted.ProfileID }) {
		return current, TypedAgentError{protocol.TypedAgentAccount}
	}
	if code := carriesConversation(ctx, current.ProviderID, wanted.ProfileID, current.ProviderSessionID); code != "" {
		return current, TypedAgentError{code}
	}
	// Once the agent is asked to close, leaving the page must not stop halfway.
	err = s.askTypedAgent(context.WithoutCancel(ctx), runtimeID, protocol.CmdSwitchTypedAgent, wanted, &done)
	return done, err
}

var typedAgentCodes = []string{
	protocol.TypedAgentChanged, protocol.TypedAgentBusy, protocol.TypedAgentDraft, protocol.TypedAgentUnproven,
	protocol.TypedAgentFolder, protocol.TypedAgentOption, protocol.TypedAgentService, protocol.TypedAgentDidNotExit,
	protocol.TypedAgentTerminalBusy, protocol.TypedAgentSwitching,
}

func (s *RuntimeApplicationService) askTypedAgent(ctx context.Context, runtimeID string, command protocol.CommandType, payload any, out *protocol.TypedAgentData) error {
	sess, err := s.Get(ctx, runtimeID)
	if err != nil {
		return err
	}
	// Only a terminal of a project, which is what was opened in Nexus.
	if sess.ProviderID != "shell" || strings.TrimSpace(sess.ProjectID) == "" || !sess.State.IsActive() {
		return TypedAgentError{protocol.TypedAgentChanged}
	}
	client, err := protocol.NewClientContext(ctx, runtimeID)
	if err != nil {
		return err
	}
	defer client.Close()
	resp, err := client.SendContext(ctx, command, payload)
	if err != nil {
		switch {
		case attentionCommandUnsupported(resp, err, false):
			return TypedAgentError{protocol.TypedAgentOutdated}
		case slices.Contains(typedAgentCodes, resp.Error):
			return TypedAgentError{resp.Error}
		}
		return errors.Join(errors.New("the terminal did not answer"), err)
	}
	return json.Unmarshal(resp.Data, out)
}
