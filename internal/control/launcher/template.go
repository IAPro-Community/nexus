package launcher

import (
	"fmt"
	"path/filepath"
	"strings"
)

// CommandTemplateContext contains the provider-neutral values that a custom
// execution target may interpolate. Templates are still argv-only and never
// evaluated by a shell.
type CommandTemplateContext struct {
	Cwd         string
	TargetCwd   string
	Args        []string
	Provider    string
	Profile     string
	ProfileHome string
}

// ResolveCommandTemplate preserves the v1 compatibility API for existing
// {cwd}/{args} templates.
func ResolveCommandTemplate(template, cwd string, runtimeArgs []string) (string, []string, error) {
	return ResolveCommandTemplateContext(template, CommandTemplateContext{
		Cwd:  cwd,
		Args: runtimeArgs,
	})
}

// ResolveCommandTemplateContext expands a safe custom command template.
//
// Supported placeholders:
//
//	{cwd}          host-side Nexus project workspace
//	{target_cwd}   workspace path as seen by the custom target; falls back to {cwd}
//	{args}         runtime/provider arguments; must occupy a whole token
//	{provider}     logical Nexus provider id
//	{profile}      logical Nexus profile id
//	{profile_home} optional shared provider/profile home exposed by the target
//
// The grammar is intentionally not a shell. Pipes, redirects, command
// substitution and environment interpolation remain rejected.
func ResolveCommandTemplateContext(template string, ctx CommandTemplateContext) (string, []string, error) {
	tokens, err := splitCommandTemplate(template)
	if err != nil {
		return "", nil, err
	}
	if len(tokens) == 0 {
		return "", nil, fmt.Errorf("command template is empty")
	}

	targetCwd := strings.TrimSpace(ctx.TargetCwd)
	if targetCwd == "" {
		targetCwd = ctx.Cwd
	}
	values := map[string]string{
		"{cwd}":        ctx.Cwd,
		"{target_cwd}": targetCwd,
		"{provider}":   strings.TrimSpace(ctx.Provider),
		"{profile}":    strings.TrimSpace(ctx.Profile),
	}
	if strings.TrimSpace(ctx.ProfileHome) != "" {
		values["{profile_home}"] = ctx.ProfileHome
	}

	var out []string
	seenArgs := false
	for _, token := range tokens {
		if token == "{args}" {
			out = append(out, ctx.Args...)
			seenArgs = true
			continue
		}
		if strings.Contains(token, "{args}") {
			return "", nil, fmt.Errorf("{args} must occupy a whole command-template token")
		}

		expanded := token
		for placeholder, value := range values {
			expanded = strings.ReplaceAll(expanded, placeholder, value)
		}
		if strings.Contains(expanded, "{profile_home}") {
			return "", nil, fmt.Errorf("command template requires {profile_home}, but no shared profile home was configured")
		}
		if strings.Contains(expanded, "{provider}") {
			return "", nil, fmt.Errorf("command template requires {provider}, but no provider was configured")
		}
		if strings.Contains(expanded, "{profile}") {
			return "", nil, fmt.Errorf("command template requires {profile}, but no profile was configured")
		}
		out = append(out, expanded)
	}

	if !seenArgs {
		return "", nil, fmt.Errorf("command template must include {args} as its own argument")
	}
	if strings.TrimSpace(out[0]) == "" {
		return "", nil, fmt.Errorf("command template has an empty executable")
	}
	if err := validateTemplateExecutable(out[0]); err != nil {
		return "", nil, err
	}
	return out[0], out[1:], nil
}

// blockedTemplateExecutables are interpreter, shell and command-runner binaries
// whose argv can carry inline code. Rejecting shell metacharacters is not enough
// on its own: a template of `bash -c …` or `python3 -c …` executes arbitrary
// code with no metacharacter in sight, and projection probes run these templates
// automatically. The template exists to wrap a provider CLI into a target
// (docker/ssh/wsl/wrapper script), never to run a general-purpose evaluator, so
// failing closed here costs legitimate users nothing.
//
// Matching is by base name, case-insensitively, with a trailing .exe stripped so
// the Windows shells are covered too.
var blockedTemplateExecutables = map[string]string{
	// POSIX / Windows shells.
	"sh": "a POSIX shell", "bash": "a POSIX shell", "zsh": "a POSIX shell",
	"dash": "a POSIX shell", "ksh": "a POSIX shell", "mksh": "a POSIX shell",
	"csh": "a POSIX shell", "tcsh": "a POSIX shell", "fish": "a POSIX shell",
	"ash": "a POSIX shell", "busybox": "a multi-call shell", "rbash": "a POSIX shell",
	"cmd": "the Windows command interpreter", "powershell": "a PowerShell interpreter",
	"pwsh": "a PowerShell interpreter", "osascript": "an AppleScript interpreter",
	// Language interpreters that accept inline code (-c / -e / -r).
	"python": "a Python interpreter", "python2": "a Python interpreter",
	"python3": "a Python interpreter", "py": "a Python interpreter",
	"perl": "a Perl interpreter", "ruby": "a Ruby interpreter", "node": "a Node interpreter",
	"nodejs": "a Node interpreter", "deno": "a Deno interpreter", "bun": "a Bun interpreter",
	"php": "a PHP interpreter", "lua": "a Lua interpreter", "luajit": "a Lua interpreter",
	"tclsh": "a Tcl interpreter", "expect": "an Expect interpreter",
	"awk": "an awk interpreter (system())", "gawk": "an awk interpreter (system())",
	"mawk": "an awk interpreter (system())", "nawk": "an awk interpreter (system())",
	// Command runners: their arguments are the command.
	"env": "a command runner", "sudo": "a privilege escalation wrapper", "su": "a login wrapper",
	"doas": "a privilege escalation wrapper", "runuser": "a login wrapper",
	"xargs": "a command runner", "find": "a command runner (exec)", "make": "a build runner",
	"gmake": "a build runner", "ninja": "a build runner", "chroot": "a command runner",
	"unshare": "a namespace runner", "nsenter": "a namespace runner", "script": "a command runner",
	"tmux": "a multiplexer runner", "screen": "a multiplexer runner", "watch": "a command runner",
	"parallel": "a command runner", "timeout": "a command wrapper", "nohup": "a command wrapper",
	"nice": "a command wrapper", "stdbuf": "a command wrapper", "setsid": "a command wrapper",
	// Network fetch / arbitrary-code installer entry points.
	"curl": "a network fetcher", "wget": "a network fetcher",
	"nc": "a network tool", "ncat": "a network tool", "netcat": "a network tool",
	"socat": "a network tool", "npm": "a package executor", "npx": "a package executor",
	"pnpm": "a package executor", "yarn": "a package executor", "bunx": "a package executor",
	"corepack": "a package executor",
}

// validateTemplateExecutable refuses templates whose executable is a shell,
// interpreter or command runner. Legitimate wrappers (docker, podman, ssh, wsl,
// kubectl, distrobox, nix, a provider binary, or a user's own wrapper script)
// pass unchanged; the executable path is opaque to Nexus, only its base name is
// checked.
func validateTemplateExecutable(exe string) error {
	base := strings.ToLower(filepath.Base(strings.TrimSpace(exe)))
	base = strings.TrimSuffix(base, ".exe")
	if label, blocked := blockedTemplateExecutables[base]; blocked {
		return fmt.Errorf("command template executable %q is %s and cannot be used as a wrapper; use a target wrapper (docker/ssh/wsl) or the provider binary", filepath.Base(exe), label)
	}
	// Versioned interpreter binaries (python3.12, ruby3.2, php8.2, node20, …)
	// are the same evaluators under a different name. A prefix only counts when
	// followed by a version separator, so a wrapper named "node-wrapper" passes.
	for _, prefix := range versionedInterpreterPrefixes {
		if !strings.HasPrefix(base, prefix) {
			continue
		}
		rest := base[len(prefix):]
		if rest == "" || (rest[0] >= '0' && rest[0] <= '9') || rest[0] == '.' {
			return fmt.Errorf("command template executable %q is an interpreter and cannot be used as a wrapper; use a target wrapper (docker/ssh/wsl) or the provider binary", filepath.Base(exe))
		}
	}
	return nil
}

var versionedInterpreterPrefixes = []string{
	"python2", "python3", "ruby", "php", "perl", "node", "lua", "pwsh",
}

// splitCommandTemplate is intentionally a small, non-shell grammar: spaces,
// quotes and backslash escapes are supported; shell operators are rejected.
func splitCommandTemplate(input string) ([]string, error) {
	var tokens []string
	var current strings.Builder
	var quote rune
	escaped := false
	flush := func() {
		if current.Len() > 0 {
			tokens = append(tokens, current.String())
			current.Reset()
		}
	}

	for _, r := range input {
		if escaped {
			switch r {
			case ' ', '\t', '\n', '\\', '\'', '"':
				current.WriteRune(r)
			default:
				// Preserve a Windows/path backslash when it was not escaping a
				// grammar metacharacter (for example C:\\Tools\\opencode.exe).
				current.WriteRune('\\')
				current.WriteRune(r)
			}
			escaped = false
			continue
		}

		if quote != 0 {
			if r == quote {
				quote = 0
				continue
			}
			// Quotes are argv grouping only; they never enable a shell. Reject
			// shell metacharacters even inside quotes so wrappers cannot smuggle
			// bash -c/cmd /c payloads through a visually safe template.
			switch r {
			case '|', ';', '&', '<', '>', '`', '$':
				return nil, fmt.Errorf("command template cannot contain shell operators")
			default:
				current.WriteRune(r)
			}
			continue
		}

		if r == '\\' {
			escaped = true
			continue
		}
		switch r {
		case '\'', '"':
			quote = r
		case ' ', '\t', '\n':
			flush()
		case '|', ';', '&', '<', '>', '`', '$':
			return nil, fmt.Errorf("command template cannot contain shell operators")
		default:
			current.WriteRune(r)
		}
	}
	if escaped || quote != 0 {
		return nil, fmt.Errorf("command template has an unfinished escape or quote")
	}
	flush()
	return tokens, nil
}
