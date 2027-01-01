package spec

import (
	"slices"
	"strconv"
	"strings"
)

// OpenCodePrivateServer gives an OpenCode terminal its own server. Since version
// 2 the terminal joins a background server on a fixed port that keeps the
// environment of whoever started it: another account's server would answer for
// this one, or the terminal would die because the port is taken.
func OpenCodePrivateServer(version string, args []string) []string {
	digits := strings.TrimLeftFunc(version, func(r rune) bool { return r < '0' || r > '9' })
	major, _, _ := strings.Cut(digits, ".")
	if n, err := strconv.Atoi(major); err != nil || n < 2 {
		return args
	}
	// Subcommands manage the CLI itself and do not take the flag.
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		return args
	}
	if slices.Contains(args, "--standalone") || slices.Contains(args, "--server") {
		return args
	}
	return append([]string{"--standalone"}, args...)
}
