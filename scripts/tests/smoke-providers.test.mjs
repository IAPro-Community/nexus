import test from "node:test";
import assert from "node:assert/strict";
import { chmodSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { spawnSync } from "node:child_process";
import { tmpdir } from "node:os";
import { join } from "node:path";

const repo = new URL("../../", import.meta.url).pathname;
const script = join(repo, "scripts/smoke-providers.sh");

const STUB = `#!/usr/bin/env bash
set -euo pipefail
case "$1" in
  version) echo "nexus stub" ; exit 0 ;;
  usage)
    python3 - "$LIVE_LIST" <<'PY'
import json, sys
ids = [item for item in sys.argv[1].split() if item]
print(json.dumps([{"provider_id": i, "status": "LIVE"} for i in ids]))
PY
    exit 0 ;;
esac
provider="$1"
if [ "$2" = "--direct" ]; then
  case " $GOOD_LIST " in
    *" $provider "*) echo "NEXUS_PROVIDER_SMOKE_OK" ; exit 0 ;;
  esac
  echo "provider $provider failed" >&2
  exit 1
fi
echo "unexpected args: $*" >&2
exit 2
`;

function run(env) {
  const dir = mkdtempSync(join(tmpdir(), "nexus-smoke-"));
  try {
    const bin = join(dir, "nexus");
    writeFileSync(bin, STUB);
    chmodSync(bin, 0o755);
    const fullEnv = {
      ...process.env,
      NEXUS_BIN: bin,
      NEXUS_SMOKE_TMPDIR: dir,
      SMOKE_REQUIRED_PROVIDERS: "codex agy claude",
      SMOKE_MIN_PROVIDERS: "2",
      ...env,
    };
    for (const [key, value] of Object.entries(env)) {
      if (value === null) delete fullEnv[key];
    }
    return spawnSync("bash", [script], {
      cwd: repo,
      encoding: "utf8",
      env: fullEnv,
    });
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

test("quorum holds when one provider is out of quota", () => {
  const result = run({ LIVE_LIST: "agy claude", GOOD_LIST: "agy claude" });
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /SKIP codex/);
  assert.match(result.stdout, /quorum 2\/3, minimum 2/);
});

test("quorum fails when fewer than the minimum are live", () => {
  const result = run({ LIVE_LIST: "agy", GOOD_LIST: "agy" });
  assert.equal(result.status, 1);
  assert.match(result.stderr, /passed for 1 of 3 required \(minimum 2\)/);
});

test("a live provider that fails its round trip does not count toward quorum", () => {
  const result = run({ LIVE_LIST: "agy claude", GOOD_LIST: "agy" });
  assert.equal(result.status, 1);
  assert.match(result.stderr, /FAIL claude/);
  assert.match(result.stderr, /minimum 2/);
});

test("quorum below the minimum still passes and warns when extra providers fail", () => {
  const result = run({
    LIVE_LIST: "agy claude codex",
    GOOD_LIST: "agy claude",
    SMOKE_MIN_PROVIDERS: "2",
  });
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stderr, /WARN provider round trip failed but quorum held: codex/);
});

test("an explicit impossible minimum is rejected before any provider call", () => {
  const result = run({ LIVE_LIST: "agy claude", GOOD_LIST: "agy claude", SMOKE_MIN_PROVIDERS: "4" });
  assert.equal(result.status, 2);
  assert.match(result.stderr, /exceeds SMOKE_REQUIRED_PROVIDERS/);
});

test("the default quorum clamps to a single-provider list", () => {
  const result = run({
    SMOKE_MIN_PROVIDERS: null,
    SMOKE_REQUIRED_PROVIDERS: "codex",
    LIVE_LIST: "codex",
    GOOD_LIST: "codex",
  });
  assert.equal(result.status, 0, result.stderr);
  assert.match(result.stdout, /quorum 1\/1, minimum 1/);
});