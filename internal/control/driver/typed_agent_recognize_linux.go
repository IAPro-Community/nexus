package driver

import (
	"path/filepath"
	"strings"

	"github.com/IAPro-Community/nexus/internal/control/registry"
	"github.com/IAPro-Community/nexus/internal/core/config"
)

// Recognizing a running agent reads the process table, which only Linux does.

var (
	claudeCommands = wordSet("agents attach auth auto-mode config doctor gateway import install kill logs mcp migrate-installer plugin plugins project purge rc remote-control respawn rm server setup-token stop ultrareview update upgrade")
	codexCommands  = wordSet("agents app app-server apply a archive cloud completion debug delete doctor e exec execpolicy exec-server features help login logout marketplace mcp mcp-server migrate-nfs-db migrate-rollouts plugin proto queue remote-control responses-api-proxy review sandbox stdio-to-uds tcp-tunnel unarchive update")
	quietOptions   = wordSet("--print --help -h --version -v -V")
)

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
