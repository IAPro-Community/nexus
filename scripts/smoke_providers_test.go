package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestProviderSmokeHarnessFailsClosed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("provider smoke harness is a Bash/Make local release gate")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash is unavailable")
	}
	python, err := exec.LookPath("python3")
	if err != nil {
		t.Skip("python3 is unavailable")
	}

	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fake := filepath.Join(root, "fake-nexus")
	script := `#!/usr/bin/env bash
set -eu
if [[ "$1" == "usage" ]]; then
  cat <<'JSON'
[
  {"provider_id":"codex","status":"LIVE"},
  {"provider_id":"agy","status":"LIVE"}
]
JSON
  exit 0
fi
provider="$1"
if [[ "$provider" == "codex" ]]; then
  echo "NEXUS_PROVIDER_SMOKE_OK"
  exit 0
fi
if [[ "$provider" == "agy" && "${FAKE_AGY_OK:-0}" == "1" ]]; then
  printf '\033[32mNEXUS_PROVIDER_SMOKE_OK\033[0m\n'
  exit 0
fi
echo "provider answered, but without the required marker"
exit 0
`
	if err := os.WriteFile(fake, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}

	run := func(agyOK bool) ([]byte, error) {
		cmd := exec.Command(bash, "smoke-providers.sh")
		cmd.Dir = "."
		env := append(os.Environ(),
			"NEXUS_BIN="+fake,
			"PYTHON_BIN="+python,
			"SMOKE_REQUIRED_PROVIDERS=codex agy",
			"SMOKE_PROVIDER_MARKER=NEXUS_PROVIDER_SMOKE_OK",
			"NEXUS_SMOKE_TMPDIR="+root,
		)
		if agyOK {
			env = append(env, "FAKE_AGY_OK=1")
		} else {
			env = append(env, "FAKE_AGY_OK=0")
		}
		cmd.Env = env
		return cmd.CombinedOutput()
	}

	output, err := run(false)
	if err == nil {
		t.Fatalf("missing provider marker must fail closed; output=%s", output)
	}
	if !strings.Contains(string(output), "provider smoke failed for: agy") {
		t.Fatalf("failure output does not identify the provider: %s", output)
	}

	output, err = run(true)
	if err != nil {
		t.Fatalf("valid provider markers must pass: %v\n%s", err, output)
	}
	if !strings.Contains(string(output), "smoke-providers PASS: codex agy") {
		t.Fatalf("success output missing final evidence line: %s", output)
	}
}

// TestProviderSmokePrefersWorkingTreeBinary proves the smoke cannot silently
// certify a stale `nexus` found in PATH while a newer build sits in the
// working tree.
func TestProviderSmokePrefersWorkingTreeBinary(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("provider smoke harness is a Bash/Make local release gate")
	}
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash is unavailable")
	}
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is unavailable")
	}

	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(root, "certified-binary.txt")
	workdir := filepath.Join(root, "worktree")
	pathDir := filepath.Join(root, "pathbin")
	if err := os.MkdirAll(workdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(pathDir, 0o755); err != nil {
		t.Fatal(err)
	}

	fake := `#!/usr/bin/env bash
set -eu
printf '%s' "` + marker + `" > "$CERTIFIED_MARKER"
case "${1:-}" in
  version|--version)
    echo "IAPro Nexus fake"
    exit 0
    ;;
  usage)
    cat <<'JSON'
[
  {"provider_id":"codex","status":"LIVE"}
]
JSON
    exit 0
    ;;
esac
echo "NEXUS_PROVIDER_SMOKE_OK"
exit 0
`
	writeFake := func(target, identity string) {
		body := strings.Replace(fake, "printf '%s' \""+marker+"\"", "printf '%s' \""+identity+"\"", 1)
		if err := os.WriteFile(target, []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFake(filepath.Join(workdir, "nexus"), "worktree")
	writeFake(filepath.Join(pathDir, "nexus"), "path")

	script, err := filepath.Abs("smoke-providers.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(bash, script)
	cmd.Dir = workdir
	cmd.Env = append(os.Environ(),
		"PATH="+pathDir+string(os.PathListSeparator)+os.Getenv("PATH"),
		"CERTIFIED_MARKER="+marker,
		"SMOKE_REQUIRED_PROVIDERS=codex",
		"SMOKE_PROVIDER_MARKER=NEXUS_PROVIDER_SMOKE_OK",
		"NEXUS_SMOKE_TMPDIR="+root,
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("provider smoke failed: %v\n%s", err, out)
	}
	certified, err := os.ReadFile(marker)
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(certified)) != "worktree" {
		t.Fatalf("smoke certified the wrong binary: %q", certified)
	}
	if !strings.Contains(string(out), filepath.Join(workdir, "nexus")) {
		t.Fatalf("smoke did not certify the working tree binary:\n%s", out)
	}
}
