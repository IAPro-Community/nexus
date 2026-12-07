package spec

import (
	"context"
	"github.com/IAPro-Community/nexus/internal/executil"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
)

// cursorVersionProbe returns `<path> --version` output. Tests replace it.
var cursorVersionProbe = func(path string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	out, _ := executil.CommandContext(ctx, path, "--version").Output()
	return string(out)
}

var cursorAgentVerdicts sync.Map // resolved path -> bool

// acceptCursorBinary vets the generic "agent" candidate. Cursor installs
// `agent` as an alias of `cursor-agent`, but other CLIs ship the same name:
// Grok's CLI installs agent.exe, so without this check `nexus cursor` and
// `nexus doctor` picked up Grok on machines without Cursor. The explicit
// `cursor-agent` name is always accepted.
func acceptCursorBinary(candidate, path string) bool {
	if candidate != "agent" {
		return true
	}
	resolved := path
	if real, err := filepath.EvalSymlinks(path); err == nil {
		resolved = real
	}
	if strings.Contains(strings.ToLower(resolved), "cursor") {
		return true
	}
	if verdict, ok := cursorAgentVerdicts.Load(resolved); ok {
		return verdict.(bool)
	}
	accepted := !versionNamesOtherProduct(cursorVersionProbe(path))
	cursorAgentVerdicts.Store(resolved, accepted)
	return accepted
}

// versionNamesOtherProduct reports whether --version output starts with a
// product name other than Cursor ("grok 1.0.92 ..."). Bare versions such as
// "2025.09.18-7ae6800" or "v1.2.3", empty output and failures are accepted so
// an unrecognized Cursor release is never rejected.
func versionNamesOtherProduct(out string) bool {
	fields := strings.Fields(strings.ToLower(out))
	if len(fields) == 0 {
		return false
	}
	first := []rune(fields[0])
	if !unicode.IsLetter(first[0]) {
		return false
	}
	if first[0] == 'v' && len(first) > 1 && unicode.IsDigit(first[1]) {
		return false
	}
	return !strings.Contains(fields[0], "cursor")
}
