package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// writeFakeNexus writes a stand-in for the Nexus CLI that behaves like the
// product for the parts the live Mission certification depends on: it reports
// the host data directory, registers the fixture project and answers a Mission
// run by materializing the expected marker and running the fixture verifier.
func writeFakeNexus(t *testing.T, dir, hostData string, wrongMarker bool) string {
	t.Helper()
	wrong := ""
	if wrongMarker {
		wrong = "yes"
	}
	path := filepath.Join(dir, "fake-nexus")
	script := `#!/usr/bin/env bash
set -euo pipefail
case "${1:-}" in
  paths)
    echo "data: ` + hostData + `"
    exit 0
    ;;
  projects)
    exit 0
    ;;
  run)
    if [ "${NEXUS_FEATURES_ENABLED:-}" != "true" ] || [ "${NEXUS_FEATURE_MISSIONS:-}" != "true" ]; then
      echo "mission features are not enabled" >&2
      exit 3
    fi
    expected="$(cat expected-marker.txt)"
    if [ "` + wrong + `" = "yes" ]; then
      printf '%s\n' "wrong-marker" > mission-output.txt
    else
      printf '%s\n' "$expected" > mission-output.txt
    fi
    node verify.mjs >&2
    printf '%s\n' '{"state":"COMPLETED_VERIFIED","run_id":"cert-run-1"}'
    exit 0
    ;;
esac
exit 4
`
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestLiveMissionHarnessBuildsAWorkingFixture proves the certification
// fixture survives shell expansion: the generated verifier must be valid
// JavaScript that accepts the recorded marker. An unquoted heredoc used to
// corrupt the verifier and break the whole certification.
func TestLiveMissionHarnessBuildsAWorkingFixture(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("live Mission harness is a Bash local release gate")
	}
	for _, bin := range []string{"bash", "git", "node", "python3", "timeout"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin + " is unavailable")
		}
	}
	timeoutBin, err := exec.LookPath("timeout")
	if err != nil {
		t.Skip("timeout is unavailable")
	}

	root := t.TempDir()
	hostData := filepath.Join(root, "host-data")
	if err := os.MkdirAll(filepath.Join(hostData, "profiles"), 0o755); err != nil {
		t.Fatal(err)
	}
	fake := writeFakeNexus(t, root, hostData, false)

	script, err := filepath.Abs("certify-live-mission.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script)
	cmd.Env = append(os.Environ(),
		"NEXUS_BIN="+fake,
		"TIMEOUT_BIN="+timeoutBin,
		"NEXUS_LIVE_MISSION_MARKER=NEXUS_LIVE_MISSION_OK",
		"NEXUS_LIVE_MISSION_TIMEOUT=2m",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("live Mission certification failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "certify-live-mission PASS") {
		t.Fatalf("certification did not report PASS:\n%s", out)
	}
	if !strings.Contains(string(out), "live Mission PASS: cert-run-1") {
		t.Fatalf("certification did not verify the Mission result:\n%s", out)
	}
}

// TestLiveMissionHarnessFailsClosedOnWrongMarker proves the generated fixture
// rejects a Mission that produced the wrong content instead of accepting it.
func TestLiveMissionHarnessFailsClosedOnWrongMarker(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("live Mission harness is a Bash local release gate")
	}
	for _, bin := range []string{"bash", "git", "node", "python3", "timeout"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(bin + " is unavailable")
		}
	}
	timeoutBin, err := exec.LookPath("timeout")
	if err != nil {
		t.Skip("timeout is unavailable")
	}

	root := t.TempDir()
	hostData := filepath.Join(root, "host-data")
	if err := os.MkdirAll(filepath.Join(hostData, "profiles"), 0o755); err != nil {
		t.Fatal(err)
	}
	fake := writeFakeNexus(t, root, hostData, true)

	script, err := filepath.Abs("certify-live-mission.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("bash", script)
	cmd.Env = append(os.Environ(),
		"NEXUS_BIN="+fake,
		"TIMEOUT_BIN="+timeoutBin,
		"NEXUS_LIVE_MISSION_MARKER=NEXUS_LIVE_MISSION_OK",
		"NEXUS_LIVE_MISSION_TIMEOUT=2m",
	)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("certification accepted a wrong Mission marker:\n%s", out)
	}
	if strings.Contains(string(out), "certify-live-mission PASS") {
		t.Fatalf("certification reported PASS for a wrong Mission marker:\n%s", out)
	}
}
