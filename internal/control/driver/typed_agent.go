package driver

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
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
	claudeCommands = wordSet("agents attach auth auto-mode config doctor gateway import install kill logs mcp migrate-installer plugin plugins project purge rc remote-control respawn rm server setup-token stop ultrareview update upgrade")
	codexCommands  = wordSet("agents app app-server apply a archive cloud completion debug delete doctor e exec execpolicy exec-server features help login logout marketplace mcp mcp-server migrate-nfs-db migrate-rollouts plugin proto queue remote-control responses-api-proxy review sandbox stdio-to-uds tcp-tunnel unarchive update")
	// Options followed by a separate value, which is neither a prompt nor a command.
	claudeValues = wordSet("--add-dir --agent --agents --allowed-tools --allowedTools --append-system-prompt --append-system-prompt-file --betas --channels --debug-file --disallowed-tools --disallowedTools --effort --fallback-model --file --input-format --json-schema --max-budget-usd --max-turns --mcp-config --model --name -n --output-format --permission-mode --permission-prompt-tool --plugin-dir --remote-control-session-name-prefix --session-id --setting-sources --settings --system-prompt --system-prompt-file --tools")
	codexValues  = wordSet("--add-dir --ask-for-approval -a --cd -C --config -c --disable --enable --image -i --local-provider --model -m --profile -p --remote --remote-auth-token-env --sandbox -s")
	quietOptions = wordSet("--print --help -h --version -v -V")
)

func wordSet(words string) map[string]bool {
	set := map[string]bool{}
	for _, word := range strings.Fields(words) {
		set[word] = true
	}
	return set
}

// agentCommand recognizes `claude` and `codex` from an executable and its
// arguments, and returns the arguments that follow the command.
func agentCommand(exe string, argv []string) (provider string, args []string) {
	if len(argv) == 0 {
		return "", nil
	}
	if name := strings.TrimSuffix(filepath.Base(exe), ".exe"); name == "node" || name == "bun" {
		if len(argv) < 2 {
			return "", nil
		}
		return agentProgram(argv[1]), argv[2:]
	}
	// Installers keep each version in its own file, so the name may only be in
	// the path or in the command the person typed.
	if provider = agentProgram(exe); provider == "" && strings.Contains(filepath.ToSlash(exe), "/claude/versions/") {
		provider = "claude"
	}
	return provider, argv[1:]
}

func agentProgram(path string) string {
	path = filepath.ToSlash(path)
	switch strings.TrimSuffix(strings.TrimSuffix(filepath.Base(path), ".exe"), ".js") {
	case "claude":
		return "claude"
	case "codex":
		return "codex"
	case "cli":
		if strings.Contains(path, "/@anthropic-ai/claude-code/") {
			return "claude"
		}
	}
	return ""
}

// interactiveAgent is false for one-shot and service commands, which have
// nobody to call. A prompt is one argument, so it is not taken for a command.
func interactiveAgent(provider string, args []string) bool {
	commands, values := claudeCommands, claudeValues
	if provider == "codex" {
		commands, values = codexCommands, codexValues
	}
	named := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--":
			return true
		case quietOptions[arg], provider == "claude" && arg == "-p":
			return false
		case values[arg]:
			i++
		case strings.HasPrefix(arg, "-") || named:
		case commands[arg]:
			return false
		default:
			named = true
		}
	}
	return true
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

func loginOf(f folder) string {
	data, err := config.DataDir()
	if err != nil {
		return registry.LoginComputer
	}
	rel, err := filepath.Rel(filepath.Join(data, "profiles"), string(f))
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return registry.LoginComputer
	}
	return registry.LoginNexus
}
