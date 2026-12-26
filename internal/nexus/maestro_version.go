package nexus

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/IAPro-Community/nexus/internal/executil"
)

var maestroSemverPattern = regexp.MustCompile(`^v?(\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?(?:\+[0-9A-Za-z.-]+)?)$`)

// NormalizeMaestroVersion returns the semantic version printed by Maestro
// ("1.2.1", "v1.2.1" or "orquestrador-maestro 1.2.1" on the first line), or
// "" when the text is not a release version. Protocol labels such as
// "bridge-v1" are rejected on purpose: comparing them with a registry
// version made the update banner permanent.
func NormalizeMaestroVersion(raw string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(raw), "\n")
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return ""
	}
	match := maestroSemverPattern.FindStringSubmatch(fields[len(fields)-1])
	if match == nil {
		return ""
	}
	return match[1]
}

// maestroVersionProbe runs `<maestro> --version`. Tests replace it.
var maestroVersionProbe = func(ctx context.Context, bin string) (string, error) {
	out, err := executil.CommandContext(ctx, bin, "--version").Output()
	return string(out), err
}

// InstalledVersion returns the installed Maestro release, or "" when it is
// unknown. It uses the Bridge serverInfo.version captured by the capability
// handshake and otherwise runs `--version`, because Bridge v1 does not report
// its release. The probe starts a Node process, so it runs only here, for the
// maintenance view, and not on every capability check.
func (c *MaestroClient) InstalledVersion() string {
	if c.status.Capabilities != nil && c.status.Capabilities.InstalledVersion != "" {
		return c.status.Capabilities.InstalledVersion
	}
	return c.resolveInstalledVersion("")
}

// resolveInstalledVersion prefers serverVersion and falls back to `--version`.
func (c *MaestroClient) resolveInstalledVersion(serverVersion string) string {
	if version := NormalizeMaestroVersion(serverVersion); version != "" {
		return version
	}
	if c.maestroBin == "" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	out, err := maestroVersionProbe(ctx, c.maestroBin)
	if err != nil {
		return ""
	}
	return NormalizeMaestroVersion(out)
}
