package host

import (
	"encoding/json"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/driver"
	"github.com/IAPro-Community/nexus/internal/control/protocol"
	"github.com/IAPro-Community/nexus/internal/control/terminal"
)

// agentExitTimeout is how long a typed agent has to close by itself.
var agentExitTimeout = 10 * time.Second

func (sh *SessionHost) answerTypedAgent(req protocol.Request) protocol.Response {
	if req.Version != 0 && req.Version != protocol.ProtocolVersion {
		return protocol.NewErrorResponse("ERROR_PROTOCOL_VERSION")
	}
	var data protocol.TypedAgentData
	var refusal string
	if req.Command == protocol.CmdTypedAgent {
		_, data, refusal = sh.typedAgent()
	} else {
		var wanted protocol.TypedAgentPayload
		if req.Payload == nil || json.Unmarshal(req.Payload, &wanted) != nil || wanted.ProfileID == "" {
			return protocol.NewErrorResponse("TARGET_PROFILE_REQUIRED")
		}
		data, refusal = sh.switchTypedAgent(wanted)
	}
	if refusal != "" {
		return protocol.NewErrorResponse(refusal)
	}
	resp, err := protocol.NewResponse(data)
	if err != nil {
		return protocol.NewErrorResponse("TYPED_AGENT_UNREADABLE")
	}
	resp.RuntimeID = sh.session.RuntimeID
	resp.Action = string(req.Command)
	return resp
}

// typedAgent looks at the terminal now and tells whether its agent could
// continue with another account.
func (sh *SessionHost) typedAgent() (driver.TypedAgent, protocol.TypedAgentData, string) {
	sh.refreshForeground()
	sh.foreground.mu.Lock()
	agent, present := sh.foreground.agent, sh.foreground.present
	sh.foreground.mu.Unlock()
	if !present {
		return agent, protocol.TypedAgentData{}, protocol.TypedAgentChanged
	}
	data := protocol.TypedAgentData{
		ProviderID: agent.ProviderID, ProviderSessionID: agent.SessionID(),
		StartedAt: agent.StartedAt, Login: agent.Login, Options: []string{}, Dropped: []string{},
	}
	kept, dropped, err := agent.ResumeOptions()
	if err == nil {
		data.Options, data.Dropped = append(data.Options, kept...), append(data.Dropped, dropped...)
	}
	switch {
	case !agent.UsesComputerFolder():
		data.Blocked = protocol.TypedAgentFolder
	case data.ProviderSessionID == "" && agent.HeldByService():
		data.Blocked = protocol.TypedAgentService
	case data.ProviderSessionID == "":
		data.Blocked = protocol.TypedAgentUnproven
	case err != nil:
		data.Blocked = protocol.TypedAgentOption
	case !agent.Idle():
		data.Blocked = protocol.TypedAgentBusy
	case sh.hasInputDraft():
		data.Blocked = protocol.TypedAgentDraft
	}
	if data.ProviderSessionID != "" && err == nil {
		data.ReturnCommand, _ = driver.ResumeCommand(agent.ProviderID, "", data.ProviderSessionID, kept)
	}
	return agent, data, ""
}

// giveScreenBack undoes, on the screens that watch, what an agent may leave on
// when it is asked to end. Nothing is sent to the shell.
func (sh *SessionHost) giveScreenBack() {
	reset := terminal.KeyboardModeReset + "\x1b[?2026l\x1b[?25h"
	if sh.screen.on.Load() {
		reset = string(leaveAlternateScreen) + reset
		sh.screen.on.Store(false)
	}
	sh.emit([]byte(reset))
}

func (sh *SessionHost) hasInputDraft() bool {
	sh.mu.RLock()
	defer sh.mu.RUnlock()
	return sh.inputDraft
}

// switchTypedAgent closes the agent and continues its conversation, in the same
// terminal, with a Nexus account. It changes nothing unless the agent is the
// one the person saw and is between answers, and it never forces it to close.
func (sh *SessionHost) switchTypedAgent(wanted protocol.TypedAgentPayload) (protocol.TypedAgentData, string) {
	if !sh.switchingAgent.CompareAndSwap(false, true) {
		return protocol.TypedAgentData{}, protocol.TypedAgentSwitching
	}
	defer sh.switchingAgent.Store(false)

	agent, data, refusal := sh.typedAgent()
	if refusal != "" {
		return data, refusal
	}
	if !agent.StartedAt.Equal(wanted.StartedAt) || (data.ProviderSessionID != "" && data.ProviderSessionID != wanted.ProviderSessionID) {
		return data, protocol.TypedAgentChanged
	}
	if data.Blocked != "" {
		return data, data.Blocked
	}
	command, err := driver.ResumeCommand(agent.ProviderID, wanted.ProfileID, data.ProviderSessionID, data.Options)
	if err != nil {
		return data, protocol.TypedAgentOption
	}
	if err := agent.AskToExit(); err != nil {
		return data, protocol.TypedAgentDidNotExit
	}
	sh.mu.RLock()
	shell := sh.session.PID
	sh.mu.RUnlock()
	deadline := time.Now().Add(agentExitTimeout)
	for agent.Running() || !driver.ShellInForeground(shell) {
		if time.Now().After(deadline) {
			if agent.Running() {
				return data, protocol.TypedAgentDidNotExit
			}
			// What called the agent, such as a script, still has the terminal.
			return data, protocol.TypedAgentTerminalBusy
		}
		select {
		case <-sh.doneChan:
			return data, protocol.TypedAgentTerminalBusy
		case <-time.After(50 * time.Millisecond):
		}
	}
	sh.giveScreenBack()
	sh.refreshForeground()
	// Something typed meanwhile would be glued to the command.
	if sh.hasInputDraft() {
		return data, protocol.TypedAgentTerminalBusy
	}
	if err := sh.submitTerminalText([]byte(command)); err != nil {
		return data, protocol.TypedAgentTerminalBusy
	}
	return data, ""
}
