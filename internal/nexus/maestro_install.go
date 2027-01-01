package nexus

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	goruntime "runtime"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/IAPro-Community/nexus/internal/buildinfo"
	"github.com/IAPro-Community/nexus/internal/executil"
	"github.com/IAPro-Community/nexus/internal/runtime"
	"github.com/IAPro-Community/nexus/internal/update"
)

const (
	maestroPackage = "@iapro/orquestrador-maestro-cli"

	// MinMaestroVersion is the first published release whose Bridge offers the
	// methods Nexus uses. Releases up to 1.1.1 complete the handshake but
	// expose none of them, so queryCapabilities refuses them.
	MinMaestroVersion = "1.2.0"
	// maestroVersionCeiling is exclusive: a new major may change the Bridge
	// contract and is only accepted after it is checked against Nexus.
	maestroVersionCeiling = "2.0.0-0"

	maestroLookupTimeout  = 20 * time.Second
	maestroInstallTimeout = 5 * time.Minute
	maestroDetailLimit    = 400
)

// Reasons reported in UpdateResult.MaestroError. The UI translates them.
const (
	MaestroErrNpmMissing   = "npm_missing"
	MaestroErrRegistry     = "registry_unavailable"
	MaestroErrNoCompatible = "no_compatible_version"
	MaestroErrInstall      = "install_failed"
	MaestroErrNotDetected  = "not_detected"
)

// maestroInstallMu keeps two requests from running npm on the same prefix.
var maestroInstallMu sync.Mutex

// MaestroVersionCompatible reports whether a release is inside the range this
// Nexus was checked against.
func MaestroVersionCompatible(version string) bool {
	version = NormalizeMaestroVersion(version)
	return version != "" &&
		update.CompareVersions(version, MinMaestroVersion) >= 0 &&
		update.CompareVersions(version, maestroVersionCeiling) < 0
}

// SelectMaestroVersion returns the newest compatible stable release, or "".
func SelectMaestroVersion(published []string) string {
	best := ""
	for _, raw := range published {
		version := NormalizeMaestroVersion(raw)
		if strings.Contains(version, "-") || !MaestroVersionCompatible(version) {
			continue
		}
		if best == "" || update.CompareVersions(best, version) < 0 {
			best = version
		}
	}
	return best
}

// parsePublishedMaestroVersions reads `npm view <pkg> versions --json`, which
// prints an array, or a bare string when only one release exists.
func parsePublishedMaestroVersions(raw []byte) []string {
	var many []string
	if json.Unmarshal(raw, &many) == nil {
		return many
	}
	var one string
	if json.Unmarshal(raw, &one) == nil && one != "" {
		return []string{one}
	}
	return nil
}

// officialVersion is the release of the installed Maestro package, or "". Only
// the official package counts, because "maestro" is also the command of
// unrelated tools.
func (c *MaestroClient) officialVersion() string {
	if c.maestroBin == "" {
		return ""
	}
	resolved, err := filepath.EvalSymlinks(c.maestroBin)
	if err != nil || !strings.Contains(filepath.ToSlash(resolved), "orquestrador-maestro") {
		return ""
	}
	return c.InstalledVersion()
}

// OutdatedVersion returns the release of an installed Maestro that is too old
// for this Nexus, or "".
func (c *MaestroClient) OutdatedVersion() string {
	if c.status.Available {
		return ""
	}
	version := c.officialVersion()
	if version == "" || update.CompareVersions(version, MinMaestroVersion) >= 0 {
		return ""
	}
	return version
}

type maestroInstallEnv struct {
	findNpm func() (string, error)
	run     func(ctx context.Context, npm string, args ...string) ([]byte, error)
	// detect reports whether a Maestro answers the Bridge, and its release.
	detect func() (available bool, version string)
	// link exposes the installed command where Nexus looks for it.
	link func(npm string)
}

func systemMaestroInstallEnv() maestroInstallEnv {
	return maestroInstallEnv{
		findNpm: func() (string, error) { return runtime.LookPath("npm") },
		run:     runNpm,
		detect: func() (bool, string) {
			client := NewMaestroClient()
			if client.Status().Available {
				return true, client.InstalledVersion()
			}
			return false, client.officialVersion()
		},
		link: func(npm string) {
			if home, err := os.UserHomeDir(); err == nil && home != "" {
				linkMaestroCommand(home, npmGlobalMaestro(npm))
			}
		},
	}
}

// runNpm puts the folder of npm first in PATH: npm and the package are Node
// scripts, and a service started outside a login shell may not see Node.
func runNpm(ctx context.Context, npm string, args ...string) ([]byte, error) {
	cmd := executil.CommandContext(ctx, npm, args...)
	cmd.Env = append(os.Environ(), "PATH="+filepath.Dir(npm)+string(os.PathListSeparator)+os.Getenv("PATH"))
	if args[0] == "view" {
		return cmd.Output()
	}
	return cmd.CombinedOutput()
}

// PublishedMaestroVersion returns the newest compatible stable release in the
// npm registry, or "" when it cannot be determined.
func PublishedMaestroVersion(ctx context.Context) string {
	env := systemMaestroInstallEnv()
	npm, err := env.findNpm()
	if err != nil {
		return ""
	}
	out, err := env.run(ctx, npm, "view", maestroPackage, "versions", "--json")
	if err != nil {
		return ""
	}
	return SelectMaestroVersion(parsePublishedMaestroVersions(out))
}

// MaestroInstallerAvailable reports whether npm, which carries Maestro, exists.
func MaestroInstallerAvailable() bool {
	_, err := runtime.LookPath("npm")
	return err == nil
}

// installMaestro installs or updates the Maestro package to the newest release
// this Nexus supports. It installs the package and nothing else: Maestro's own
// `update` command also rewrites the personal CLAUDE.md and AGENTS.md of the
// user and moves the CLI to the latest tag, which would undo the choice of a
// compatible release. That command stays with the user.
func installMaestro(ctx context.Context, env maestroInstallEnv) UpdateResult {
	maestroInstallMu.Lock()
	defer maestroInstallMu.Unlock()

	available, current := env.detect()
	res := UpdateResult{NexusVersion: buildinfo.Version, MaestroVersion: current}
	fail := func(reason string, detail []byte) UpdateResult {
		res.MaestroError = reason
		res.MaestroErrorDetail = lastLines(detail, maestroDetailLimit)
		return res
	}

	npm, err := env.findNpm()
	if err != nil {
		return fail(MaestroErrNpmMissing, nil)
	}
	lookupCtx, cancelLookup := context.WithTimeout(ctx, maestroLookupTimeout)
	defer cancelLookup()
	out, err := env.run(lookupCtx, npm, "view", maestroPackage, "versions", "--json")
	if err != nil {
		return fail(MaestroErrRegistry, []byte(err.Error()))
	}
	target := SelectMaestroVersion(parsePublishedMaestroVersions(out))
	if target == "" {
		return fail(MaestroErrNoCompatible, nil)
	}
	// A newer release stays, answering or not: this never downgrades it. The same
	// release is installed again only when it does not answer.
	if current != "" {
		switch order := update.CompareVersions(current, target); {
		case order > 0 && !available:
			return fail(MaestroErrNotDetected, nil)
		case order > 0, order == 0 && available:
			return res
		}
	}

	installCtx, cancelInstall := context.WithTimeout(ctx, maestroInstallTimeout)
	defer cancelInstall()
	out, err = env.run(installCtx, npm, "install", "-g", maestroPackage+"@"+target, "--no-audit", "--no-fund")
	if err != nil {
		return fail(MaestroErrInstall, append(out, []byte("\n"+err.Error())...))
	}
	env.link(npm)

	// npm finishing is not proof: only a Maestro that answers counts.
	available, installed := env.detect()
	if !available || installed != target {
		return fail(MaestroErrNotDetected, nil)
	}
	res.MaestroUpdated = true
	res.MaestroVersion = installed
	return res
}

// npmGlobalMaestro returns the command npm just installed, or "".
func npmGlobalMaestro(npm string) string {
	ctx, cancel := context.WithTimeout(context.Background(), maestroLookupTimeout)
	defer cancel()
	out, err := runNpm(ctx, npm, "prefix", "-g")
	if err != nil {
		return ""
	}
	prefix := strings.TrimSpace(string(out))
	if prefix == "" {
		return ""
	}
	bin := filepath.Join(prefix, "bin", "orquestrador-maestro")
	if _, err := os.Stat(bin); err != nil {
		return ""
	}
	return bin
}

// linkMaestroCommand keeps ~/.local/bin/{maestro,orquestrador} pointing at the
// installed CLI. It only replaces its own links: "maestro" is also the name of
// unrelated tools. npm already creates the shims on Windows.
func linkMaestroCommand(home, bin string) {
	if goruntime.GOOS == "windows" || bin == "" {
		return
	}
	dir := filepath.Join(home, ".local", "bin")
	if os.MkdirAll(dir, 0o755) != nil {
		return
	}
	for _, name := range []string{"maestro", "orquestrador"} {
		path := filepath.Join(dir, name)
		if _, err := os.Lstat(path); err == nil {
			target, err := os.Readlink(path)
			if err != nil || !strings.HasPrefix(filepath.Base(target), "orquestrador-maestro") {
				continue
			}
			if os.Remove(path) != nil {
				continue
			}
		}
		_ = os.Symlink(bin, path)
	}
}

// lastLines keeps the end of a command output, where npm states the reason.
func lastLines(raw []byte, limit int) string {
	var kept []string
	size := 0
	lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
	for _, line := range slices.Backward(lines) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if size += len(line) + 1; size > limit {
			break
		}
		kept = append(kept, line)
	}
	slices.Reverse(kept)
	return strings.Join(kept, "\n")
}
