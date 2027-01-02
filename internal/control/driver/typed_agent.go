package driver

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"
)

// TypedAgent is a coding agent a person started by typing its own command into
// a terminal. Nexus only reads it: nothing about the command, the login or the
// settings changes.
type TypedAgent struct {
	ProviderID string
	PID        int
	Start      string // kernel start time: tells a reused PID apart
	StartedAt  time.Time
	Login      string // registry.LoginComputer or registry.LoginNexus
	args       []string
	folder     folder
}

// String leaves out the folder and the arguments: one names the person's home,
// the other may hold what they asked.
func (a TypedAgent) String() string { return fmt.Sprintf("%s (pid %d)", a.ProviderID, a.PID) }

// folder is where the agent keeps its login and conversations.
type folder string

var (
	// Options followed by a separate value, which is neither a prompt nor a command.
	claudeValues = wordSet("--add-dir --agent --agents --allowed-tools --allowedTools --append-system-prompt --append-system-prompt-file --betas --channels --debug-file --disallowed-tools --disallowedTools --effort --fallback-model --file --input-format --json-schema --max-budget-usd --max-turns --mcp-config --model --name -n --output-format --permission-mode --permission-prompt-tool --plugin-dir --remote-control-session-name-prefix --session-id --setting-sources --settings --system-prompt --system-prompt-file --tools")
	codexValues  = wordSet("--add-dir --ask-for-approval -a --cd -C --config -c --disable --enable --image -i --local-provider --model -m --profile -p --remote --remote-auth-token-env --sandbox -s")
)

func wordSet(words string) map[string]bool {
	set := map[string]bool{}
	for _, word := range strings.Fields(words) {
		set[word] = true
	}
	return set
}

// agentFolder picks the settings folder from the only three variables read.
func agentFolder(provider, home, claudeDir, codexHome string) folder {
	if provider == "codex" {
		if codexHome != "" {
			return folder(codexHome)
		}
		return folder(filepath.Join(home, ".codex"))
	}
	if claudeDir != "" {
		return folder(claudeDir)
	}
	return folder(filepath.Join(home, ".claude"))
}
