package app

// Per-command help. `nexus <command> --help` used to fall through to the
// command itself: part of the CLI answered with an "unknown subcommand" error,
// part ran the action (accounts opened the quota table, doctor ran a full
// diagnostic, export dumped its payload, resume forwarded "--help" to the
// provider as a session id) and `nexus current --help` read "--help" as a
// provider name. Every documented command now resolves a help page before its
// handler runs, so asking for help never has a side effect.
//
// A page carries only language-neutral parts (command syntax, flag names and
// examples). The sentence describing the command comes from the localization
// catalog under help.cmd.<topic>, so the page is answered in the user's
// language.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/IAPro-Community/nexus/internal/localization"
)

type commandHelpPage struct {
	usage    []string
	flags    []string
	examples []string
	// delegate hands the request to a command's own richer help screen
	// (remote-access, control center) instead of a compact page.
	delegate func()
}

var commandHelpPages = map[string]commandHelpPage{
	"setup": {
		usage: []string{"{{.P}} setup"},
	},
	"accounts": {
		usage: []string{
			"{{.P}} accounts [list] [--json] [--refresh]",
			"{{.P}} accounts add <provider> [name] [--no-login]",
			"{{.P}} accounts remove <provider> <name> [--yes]",
			"{{.P}} accounts rename <provider> <old> <new>",
			"{{.P}} accounts login|logout <provider> [name]",
			"{{.P}} accounts use <provider> <name>",
			"{{.P}} accounts status [provider[:profile]]",
			"{{.P}} accounts explain <provider> [--json]",
		},
		flags:    []string{"--json", "--refresh", "--no-login", "--yes"},
		examples: []string{"{{.P}} accounts add codex trabalho"},
	},
	"providers": {
		usage: []string{
			"{{.P}} providers [--json]",
			"{{.P}} providers status [--json]",
			"{{.P}} providers register <provider> [--profile <name>] [--no-login]",
		},
		flags: []string{"--json", "--profile <name>", "--no-login"},
	},
	"profiles": {
		usage: []string{"{{.P}} profiles [--json]", "{{.P}} profiles dedupe"},
		flags: []string{"--json"},
	},
	"extensions": {
		usage: []string{
			"{{.P}} extensions list|status [--json]",
			"{{.P}} extensions sync|rollback [--dry-run | --apply TOKEN] [--json]",
		},
		flags:    []string{"--json", "--dry-run", "--apply TOKEN"},
		examples: []string{"{{.P}} extensions sync --dry-run"},
	},
	"projects": {
		usage: []string{
			"{{.P}} projects [list]",
			"{{.P}} projects add <path> [--name <name>] [--isolation project|worktree|none]",
			"{{.P}} projects prune [--apply] [--include-opened] [--json]",
		},
		flags:    []string{"--name <name>", "--isolation <mode>", "--apply", "--include-opened", "--json"},
		examples: []string{"{{.P}} projects add ~/code/app --isolation worktree"},
	},
	"agents": {
		usage:    []string{"{{.P}} agents [project-id]"},
		examples: []string{"{{.P}} agents"},
	},
	"plan": {
		usage:    []string{"{{.P}} plan [list|create|show|compile|run] [args...]"},
		examples: []string{"{{.P}} plan list"},
	},
	"sessions": {
		usage: []string{
			"{{.P}} sessions [search <term>] [--all] [--json]",
			"{{.P}} sessions unify [--apply | --undo] [--yes] [--json]",
		},
		flags: []string{"--all", "--json", "--refresh", "--apply", "--undo", "--yes"},
	},
	"storage": {
		usage:    []string{"{{.P}} storage [clean [--apply] [--yes]] [--json]"},
		flags:    []string{"--apply", "--yes", "--json"},
		examples: []string{"{{.P}} storage", "{{.P}} storage clean", "{{.P}} storage clean --apply"},
	},
	"resume": {
		usage: []string{"{{.P}} resume [session-id] [provider[:profile]]"},
		examples: []string{
			"{{.P}} resume",
			"{{.P}} resume 7f3c1a2b codex:trabalho",
			"{{.P}} codex resume",
			"{{.P}} codex resume --last",
			"{{.P}} claude agents",
			"{{.P}} claude attach 4b378624",
		},
	},
	"runtime": {
		usage: []string{
			"{{.P}} runtime ps",
			"{{.P}} runtime start <provider> [--profile <name>] [args...]",
			"{{.P}} runtime stop <runtime-id>",
			"{{.P}} runtime attach <runtime-id>",
			"{{.P}} runtime handoff <runtime-id> <provider:profile>",
			"{{.P}} runtime continue <runtime-id> --with <provider[:profile]>",
		},
		flags:    []string{"--profile <name>", "--with <provider[:profile]>"},
		examples: []string{"{{.P}} runtime start codex --profile trabalho"},
	},
	"resets": {usage: []string{"{{.P}} resets list|history [--json]", "{{.P}} resets refresh <provider:profile>|--all [--json]", "{{.P}} resets redeem <provider:profile>|--all --dry-run [--json]", "{{.P}} resets redeem claude:<profile> [...] --allow-claude-once --dry-run [--json]", "{{.P}} resets redeem --apply TOKEN [--json]", "{{.P}} resets cancel <provider:profile> [--json]"}},
	"usage": {
		usage: []string{"{{.P}} usage [--json] [--refresh]"},
		flags: []string{"--json", "--refresh"},
	},
	"status": {
		usage: []string{"{{.P}} status [provider[:profile]]"},
	},
	"doctor": {
		usage: []string{
			"{{.P}} doctor [terminal] [--json] [--bundle]",
			"{{.P}} doctor --storage",
			"{{.P}} doctor --prune-caches [--apply]",
		},
		flags: []string{"--json", "--bundle", "--storage", "--prune-caches", "--apply"},
	},
	"security": {
		usage: []string{"{{.P}} security [--json]"},
		flags: []string{"--json"},
	},
	"cost": {
		usage: []string{
			"{{.P}} cost summary [--days N] [--project-id <id>] [--json]",
			"{{.P}} cost analytics [--days N] [--project-id <id>] [--json]",
		},
		flags: []string{"--days <n>", "--project-id <id>", "--json"},
	},
	"audit": {
		usage: []string{
			"{{.P}} audit verify [--json]",
			"{{.P}} audit list [--limit N] [--json]",
		},
		flags: []string{"--json", "--limit <n>"},
	},
	"config": {
		usage: []string{
			"{{.P}} config show",
			"{{.P}} config validate",
			"{{.P}} config language <auto|pt-BR|en|es>",
			"{{.P}} config fallback <enable|disable>",
		},
	},
	"update": {
		usage: []string{"{{.P}} update [check|rollback] [--json] [--channel <stable|beta>]"},
		flags: []string{"--json", "--channel <stable|beta>"},
	},
	"completion": {
		usage: []string{"{{.P}} completion <bash|zsh|fish|powershell>"},
	},
	"run": {
		usage: []string{
			"{{.P}} run \"<goal>\"",
			"{{.P}} run <provider> [profile] [--] [args...]",
		},
		examples: []string{"{{.P}} run \"corrija o build do pacote web\""},
	},
	"bind": {
		usage:    []string{"{{.P}} bind <provider>:<profile>"},
		examples: []string{"{{.P}} bind codex:trabalho"},
	},
	"unbind": {
		usage: []string{"{{.P}} unbind <provider>"},
	},
	"bindings": {
		usage: []string{"{{.P}} bindings [--json]"},
		flags: []string{"--json"},
	},
	"explain": {
		usage:    []string{"{{.P}} explain <provider> [--json]"},
		flags:    []string{"--json"},
		examples: []string{"{{.P}} explain codex"},
	},
	"inspect": {
		usage: []string{"{{.P}} inspect <provider> <name>"},
	},
	"add": {
		usage: []string{"{{.P}} add <provider> [name] [--no-login]"},
		flags: []string{"--no-login"},
	},
	"remove": {
		usage:    []string{"{{.P}} remove <provider> <name> [--yes]"},
		flags:    []string{"--yes"},
		examples: []string{"{{.P}} remove codex trabalho"},
	},
	"rename": {
		usage: []string{"{{.P}} rename <provider> <old> <new>"},
	},
	"login": {
		usage: []string{"{{.P}} login <provider> [name]"},
	},
	"logout": {
		usage: []string{"{{.P}} logout <provider> <name>"},
	},
	"use": {
		usage: []string{"{{.P}} use <provider> <name>"},
	},
	"import": {
		usage: []string{"{{.P}} import"},
	},
	"paths": {
		usage: []string{"{{.P}} paths"},
	},
	"current": {
		usage: []string{"{{.P}} current"},
	},
	"history": {
		usage: []string{"{{.P}} history [--json]"},
		flags: []string{"--json"},
	},
	"stats": {
		usage: []string{"{{.P}} stats [--json]"},
		flags: []string{"--json"},
	},
	"export": {
		usage: []string{"{{.P}} export [--json]"},
		flags: []string{"--json"},
	},
	"issue-report": {
		usage: []string{"{{.P}} issue-report"},
	},
	"maestro": {
		usage: []string{
			"{{.P}} maestro [status|doctor|update] [--json]",
			"{{.P}} maestro memory-recovery-status [--json]",
			"{{.P}} maestro memory-migrate <plan|apply|recover|rollback> [--workspace <path>] [--reason <text>] [--confirm]",
		},
		flags: []string{"--json", "--workspace <path>", "--reason <text>", "--confirm"},
	},
	"version": {
		usage: []string{"{{.P}} version [--json]"},
		flags: []string{"--json"},
	},
	"release": {
		usage: []string{"{{.P}} release"},
	},
	"conductor": {
		usage: []string{
			"{{.P}} conductor policy [get|set]",
			"{{.P}} conductor dispatch <goal>",
		},
	},
	"web": {
		delegate: controlWebHelp,
	},
	"tunnel": {
		delegate: tunnelHelp,
	},
	"control": {
		delegate: controlHelp,
	},
}

// commandHelpAliases maps dispatch aliases to the topic that documents them.
var commandHelpAliases = map[string]string{
	"account":  "accounts",
	"project":  "projects",
	"agent":    "agents",
	"plans":    "plan",
	"quota":    "usage",
	"upgrade":  "update",
	"runtimes": "runtime",
	"rm":       "remove",
	"list":     "profiles",
	"ls":       "profiles",
	"switch":   "use",
	"swap":     "use",
	"ps":       "runtime",
	"running":  "runtime",
	"start":    "runtime",
	"stop":     "runtime",
	"attach":   "runtime",
	"handoff":  "runtime",
	"continue": "runtime",
	"ui":       "control",
	"open":     "web",
	"serve":    "web",
}

// canonicalHelpTopic resolves an alias or topic name to a documented topic.
func canonicalHelpTopic(name string) (string, bool) {
	name = strings.ToLower(strings.TrimSpace(name))
	if alias, ok := commandHelpAliases[name]; ok {
		name = alias
	}
	if _, ok := commandHelpPages[name]; !ok {
		return "", false
	}
	return name, true
}

// wantsCommandHelp reports whether the operands after a command ask for help.
// Only the exact flags count, so a goal or path that happens to contain the
// word "help" keeps working.
func wantsCommandHelp(operands []string) bool {
	for _, operand := range operands {
		if operand == "--help" || operand == "-h" {
			return true
		}
	}
	if len(operands) > 0 && operands[0] == "help" {
		return true
	}
	return false
}

// commandHelpTopic returns the help topic requested by `nexus <cmd> ...`, if
// the invocation is asking for help on a documented command.
func commandHelpTopic(args []string) (string, bool) {
	if len(args) < 2 {
		return "", false
	}
	topic, ok := canonicalHelpTopic(args[0])
	if !ok {
		return "", false
	}
	if !wantsCommandHelp(args[1:]) {
		return "", false
	}
	return topic, true
}

// printCommandHelp answers `nexus <cmd> --help` and `nexus help <cmd>`.
func printCommandHelp(topic string) error {
	page, ok := commandHelpPages[topic]
	if !ok {
		return fmt.Errorf("no help available for %q", topic)
	}
	if page.delegate != nil {
		page.delegate()
		return nil
	}
	prog := progName()

	var out strings.Builder
	fmt.Fprintf(&out, "%s %s — %s\n\n", prog, topic, localization.T("help.cmd."+topic))
	if len(page.usage) > 0 {
		fmt.Fprintf(&out, "%s\n", localization.T("help.usage"))
		for _, line := range page.usage {
			fmt.Fprintf(&out, "  %s\n", strings.ReplaceAll(line, "{{.P}}", prog))
		}
		out.WriteString("\n")
	}
	if len(page.flags) > 0 {
		fmt.Fprintf(&out, "%s\n  %s\n\n", localization.T("help.flags_label"), strings.Join(page.flags, ", "))
	}
	if len(page.examples) > 0 {
		fmt.Fprintf(&out, "%s\n", localization.T("help.examples_label"))
		for _, example := range page.examples {
			fmt.Fprintf(&out, "  %s\n", strings.ReplaceAll(example, "{{.P}}", prog))
		}
		out.WriteString("\n")
	}
	out.WriteString(localization.T("help.see_all", map[string]any{"P": prog}))
	fmt.Println(out.String())
	return nil
}

// completionCommands is the single source for shell tab-completion. It lists the
// top-level commands a user actually types, in the order the short help groups
// them. Keeping it here means adding a command to the help page also makes it
// completable, instead of each shell snippet drifting on its own.
func completionCommands() []string {
	commands := []string{
		"setup", "web", "serve", "tunnel",
		"accounts", "explain", "bind", "unbind", "bindings",
		"runtime", "start", "stop", "ps", "attach", "handoff", "continue",
		"sessions", "resume", "current",
		"projects", "agents", "plan", "run",
		"cost", "audit", "doctor", "security", "storage", "paths", "config",
		"providers", "profiles", "extensions", "add", "import", "remove", "rename",
		"login", "logout", "use", "inspect", "status", "usage", "resets",
		"workspaces", "history", "stats", "export", "issue-report",
		"maestro", "update", "completion", "version", "release", "help",
	}
	seen := make(map[string]bool, len(commands))
	out := make([]string, 0, len(commands))
	for _, command := range commands {
		if seen[command] {
			continue
		}
		seen[command] = true
		out = append(out, command)
	}
	return out
}

// completionProviders lists the provider shorthand commands for completion.
func completionProviders() []string {
	providers := []string{"codex", "agy", "claude", "opencode", "cursor", "omp"}
	sort.Strings(providers)
	return providers
}
