package runtime

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/IAPro-Community/nexus/internal/service"
)

// EnsureCLIPath completes this process's PATH with the folders where people
// install coding CLIs. A process opened from the desktop menu or a user service
// does not read the shell profile, and npm CLIs need `node` on PATH to start.
func EnsureCLIPath() {
	_ = os.Setenv("PATH", AugmentedPath(service.RealHomeDir(), os.Getenv("PATH")))
}

// AugmentedPath appends the existing user CLI folders that current lacks. It
// never reorders what is already there.
func AugmentedPath(home, current string) string {
	if strings.TrimSpace(home) == "" {
		return current
	}
	entries := filepath.SplitList(current)
	candidates := []string{
		filepath.Join(home, ".local", "bin"),
		filepath.Join(home, ".bun", "bin"),
		filepath.Join(home, ".opencode", "bin"),
		filepath.Join(home, ".cargo", "bin"),
		// Where the Codex installer puts the program on Windows.
		filepath.Join(home, "AppData", "Local", "Programs", "OpenAI", "Codex", "bin"),
		filepath.Join(home, ".npm-global", "bin"),
		newestNodeBin(home),
	}
	for _, dir := range candidates {
		if info, err := os.Stat(dir); dir == "" || err != nil || !info.IsDir() || slices.Contains(entries, dir) {
			continue
		}
		entries = append(entries, dir)
	}
	return strings.Join(entries, string(os.PathListSeparator))
}

// newestNodeBin returns the bin folder of the highest Node version under nvm.
func newestNodeBin(home string) string {
	matches, _ := filepath.Glob(filepath.Join(home, ".nvm", "versions", "node", "v*", "bin"))
	if len(matches) == 0 {
		return ""
	}
	version := func(bin string) []int {
		var parts []int
		for _, p := range strings.Split(strings.TrimPrefix(filepath.Base(filepath.Dir(bin)), "v"), ".") {
			n, _ := strconv.Atoi(p)
			parts = append(parts, n)
		}
		return parts
	}
	return slices.MaxFunc(matches, func(a, b string) int { return slices.Compare(version(a), version(b)) })
}
