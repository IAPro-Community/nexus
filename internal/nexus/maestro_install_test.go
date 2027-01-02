package nexus

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMaestroVersionCompatibleMatchesProbedReleases(t *testing.T) {
	// Published releases probed against the Bridge handshake on 2026-12-31:
	// everything up to 1.1.1 exposes none of the methods Nexus needs.
	for version, want := range map[string]bool{
		"0.5.0": false, "1.0.0": false, "1.1.1": false, "1.2.0-rc.4": false,
		"1.2.0": true, "1.2.1": true, "1.3.1": true, "1.5.0-rc.0": true,
		"2.0.0-rc.1": false, "2.0.0": false, "": false, "bridge-v1": false,
	} {
		if got := MaestroVersionCompatible(version); got != want {
			t.Errorf("MaestroVersionCompatible(%q) = %v, want %v", version, got, want)
		}
	}
}

func TestSelectMaestroVersionPicksNewestStableInRange(t *testing.T) {
	published := []string{"1.10.0", "1.1.1", "1.5.0-rc.0", "2.0.0", "1.9.3", "not-a-version"}
	if got := SelectMaestroVersion(published); got != "1.10.0" {
		t.Fatalf("selected %q, want 1.10.0", got)
	}
	if got := SelectMaestroVersion([]string{"1.1.1", "2.0.0", "1.5.0-rc.0"}); got != "" {
		t.Fatalf("selected %q although no stable release is compatible", got)
	}
}

func TestParsePublishedMaestroVersionsAcceptsArrayAndSingleValue(t *testing.T) {
	if got := parsePublishedMaestroVersions([]byte(`["1.2.0","1.3.1"]`)); len(got) != 2 {
		t.Fatalf("array: %v", got)
	}
	if got := parsePublishedMaestroVersions([]byte(`"1.2.0"`)); len(got) != 1 || got[0] != "1.2.0" {
		t.Fatalf("single: %v", got)
	}
	if got := parsePublishedMaestroVersions([]byte(`<html>`)); got != nil {
		t.Fatalf("garbage: %v", got)
	}
}

type fakeMaestroHost struct {
	installed []string // version reported before, then after, the install
	available []bool
	published string
	viewErr   error
	installE  error
	calls     []string
	npm       bool
	detects   int
}

func (f *fakeMaestroHost) env() maestroInstallEnv {
	return maestroInstallEnv{
		findNpm: func() (string, error) {
			if !f.npm {
				return "", errors.New("missing")
			}
			return "/fake/npm", nil
		},
		run: func(_ context.Context, _ string, args ...string) ([]byte, error) {
			f.calls = append(f.calls, strings.Join(args, " "))
			if args[0] == "view" {
				return []byte(f.published), f.viewErr
			}
			return []byte("npm error EACCES: permission denied"), f.installE
		},
		detect: func() (bool, string) {
			i := min(f.detects, len(f.installed)-1)
			f.detects++
			return f.available[i], f.installed[i]
		},
		link: func(string) {},
	}
}

func TestInstallMaestroInstallsExactCompatibleVersionAndNothingElse(t *testing.T) {
	host := &fakeMaestroHost{
		npm: true, published: `["1.1.1","1.3.1","1.5.0-rc.0","2.0.0"]`,
		installed: []string{"", "1.3.1"}, available: []bool{false, true},
	}
	res := installMaestro(context.Background(), host.env())
	if !res.MaestroUpdated || res.MaestroVersion != "1.3.1" || res.MaestroError != "" {
		t.Fatalf("unexpected result: %+v", res)
	}
	joined := strings.Join(host.calls, "\n")
	if !strings.Contains(joined, "install -g "+maestroPackage+"@1.3.1") {
		t.Fatalf("exact version was not requested:\n%s", joined)
	}
	if strings.Contains(joined, "latest") || len(host.calls) != 2 {
		t.Fatalf("only the lookup and the exact install may run:\n%s", joined)
	}
}

func TestInstallMaestroNeverReplacesACompatibleNewerRelease(t *testing.T) {
	host := &fakeMaestroHost{
		npm: true, published: `["1.3.1"]`,
		installed: []string{"1.5.0-rc.0"}, available: []bool{true},
	}
	res := installMaestro(context.Background(), host.env())
	if res.MaestroUpdated || res.MaestroError != "" || res.MaestroVersion != "1.5.0-rc.0" || len(host.calls) != 1 {
		t.Fatalf("a newer compatible release must stay: %+v calls=%v", res, host.calls)
	}
}

// A newer release that does not answer is broken, not absent: installing over
// it would replace it with an older one.
func TestInstallMaestroNeverDowngradesAReleaseThatDoesNotAnswer(t *testing.T) {
	host := &fakeMaestroHost{
		npm: true, published: `["1.3.1"]`,
		installed: []string{"2.1.0"}, available: []bool{false},
	}
	res := installMaestro(context.Background(), host.env())
	if res.MaestroUpdated || res.MaestroError != MaestroErrNotDetected || len(host.calls) != 1 {
		t.Fatalf("a newer release must not be replaced: %+v calls=%v", res, host.calls)
	}
}

func TestInstallMaestroReportsWhyItFailed(t *testing.T) {
	good := `["1.3.1"]`
	for name, tc := range map[string]struct {
		host fakeMaestroHost
		want string
	}{
		"no npm":        {fakeMaestroHost{}, MaestroErrNpmMissing},
		"no registry":   {fakeMaestroHost{npm: true, viewErr: errors.New("offline")}, MaestroErrRegistry},
		"no compatible": {fakeMaestroHost{npm: true, published: `["1.1.1"]`}, MaestroErrNoCompatible},
		"npm failed":    {fakeMaestroHost{npm: true, published: good, installE: errors.New("exit 243")}, MaestroErrInstall},
		"not answering": {fakeMaestroHost{npm: true, published: good}, MaestroErrNotDetected},
	} {
		t.Run(name, func(t *testing.T) {
			tc.host.installed, tc.host.available = []string{""}, []bool{false}
			res := installMaestro(context.Background(), tc.host.env())
			if res.MaestroError != tc.want || res.MaestroUpdated {
				t.Fatalf("got %+v, want error %q", res, tc.want)
			}
		})
	}
}

func TestLinkMaestroCommandKeepsFilesItDidNotCreate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("npm creates the command shims on Windows")
	}
	home := t.TempDir()
	bin := filepath.Join(home, "npm", "bin", "orquestrador-maestro")
	local := filepath.Join(home, ".local", "bin")
	for _, dir := range []string{filepath.Dir(bin), local} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(bin, []byte("new"), 0o755); err != nil {
		t.Fatal(err)
	}
	// "maestro" is also the name of an unrelated mobile testing tool.
	foreign := filepath.Join(local, "maestro")
	if err := os.WriteFile(foreign, []byte("mine"), 0o755); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(local, "orquestrador")
	if err := os.Symlink(filepath.Join(home, "old", "orquestrador-maestro"), stale); err != nil {
		t.Fatal(err)
	}

	linkMaestroCommand(home, bin)

	if data, err := os.ReadFile(foreign); err != nil || string(data) != "mine" {
		t.Fatalf("a file of the user was replaced: %q %v", data, err)
	}
	if target, err := os.Readlink(stale); err != nil || target != bin {
		t.Fatalf("own link was not refreshed: %q %v", target, err)
	}
}
