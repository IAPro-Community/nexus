#!/usr/bin/env bash
# Real-provider black-box Mission certification.
# Requires at least one authenticated provider/profile eligible for autonomous
# execution on the host. This is intentionally NOT part of ordinary CI.
set -euo pipefail

NEXUS_BIN="${NEXUS_BIN:-./nexus}"
TIMEOUT_BIN="${TIMEOUT_BIN:-timeout}"
MISSION_TIMEOUT="${NEXUS_LIVE_MISSION_TIMEOUT:-45m}"
MARKER="${NEXUS_LIVE_MISSION_MARKER:-NEXUS_LIVE_MISSION_OK}"

if [ ! -x "$NEXUS_BIN" ] && ! command -v "$NEXUS_BIN" >/dev/null 2>&1; then
    echo "NEXUS_BIN is not executable: $NEXUS_BIN" >&2
    exit 2
fi
# The Mission runs with the fixture project as its working directory, so a
# relative binary path would no longer resolve once the script changes into
# the project. Pin the absolute path before that happens.
if [ -x "$NEXUS_BIN" ]; then
    NEXUS_BIN="$(cd "$(dirname "$NEXUS_BIN")" && pwd)/$(basename "$NEXUS_BIN")"
else
    NEXUS_BIN="$(command -v "$NEXUS_BIN")"
fi
for tool in git node "$TIMEOUT_BIN"; do
    if ! command -v "$tool" >/dev/null 2>&1; then
        echo "required tool not found: $tool" >&2
        exit 2
    fi
done

root="$(mktemp -d)"
project="$root/project"
data="$root/data"
state="$root/state"
mkdir -p "$project" "$data" "$state"

# Keep test-owned project/database/state isolated without hiding the authenticated
# provider profiles that make this a real-provider certification. Profiles are
# referenced through a symlink; they are never copied into the fixture.
host_data="$("$NEXUS_BIN" paths | sed -n 's/^data:[[:space:]]*//p' | head -n1)"
if [ -z "$host_data" ] || [ ! -d "$host_data/profiles" ]; then
    echo "No host Nexus provider profiles directory found (data=${host_data:-unknown})" >&2
    exit 2
fi
ln -s "$host_data/profiles" "$data/profiles"

cleanup() {
    rm -rf "$root"
}
trap cleanup EXIT

git -C "$project" init -q
git -C "$project" config user.email "nexus-certification@example.invalid"
git -C "$project" config user.name "Nexus Certification"

cat > "$project/package.json" <<'JSON'
{
  "name": "nexus-live-mission-certification",
  "private": true,
  "scripts": {
    "test": "node verify.mjs"
  }
}
JSON

# The fixture files are written with quoted heredocs on purpose: an unquoted
# heredoc lets bash expand `${...}` and execute backticks, which corrupts the
# JavaScript verifier and turns the Markdown fence into a command.
cat > "$project/verify.mjs" <<'EOF'
import { readFileSync } from 'node:fs';
const expected = readFileSync('expected-marker.txt', 'utf8').trim();
const value = readFileSync('mission-output.txt', 'utf8').trim();
if (value !== expected) {
  throw new Error(`mission-output.txt=${JSON.stringify(value)}, expected ${JSON.stringify(expected)}`);
}
console.log('NEXUS_LIVE_MISSION_VERIFIED');
EOF

# The expected marker travels in its own file so no interpolation is needed.
printf '%s\n' "$MARKER" > "$project/expected-marker.txt"

cat > "$project/README.md" <<'EOF'
# Nexus live Mission certification fixture

The certification task must create `mission-output.txt` containing exactly the
marker recorded in `expected-marker.txt`.

Verification is `npm test`.
EOF

git -C "$project" add package.json verify.mjs expected-marker.txt README.md
git -C "$project" commit -qm "certification fixture"

export NEXUS_DATA_DIR="$data"
export AI_CLI_DATA_DIR="$data"
export NEXUS_STATE_DIR="$state"
export AI_CLI_STATE_DIR="$state"
# Autonomous execution is opt-in in the product; this certification exists to
# exercise that path, so it enables the feature explicitly.
export NEXUS_FEATURES_ENABLED=true
export NEXUS_FEATURE_MISSIONS=true

"$NEXUS_BIN" projects add "$project" --name "Nexus Live Mission Certification" --isolation worktree >"$root/project-add.log"

goal="In this project create mission-output.txt containing exactly ${MARKER}. Do not change package.json or verify.mjs. Run npm test. The task is complete only when npm test exits successfully and the final Mission verification passes."

# A live provider can fail one attempt transiently (rate limit, network,
# provider hiccup) while the product path is healthy. Certification asks for a
# real COMPLETED_VERIFIED outcome, not a luck streak: retry is bounded, every
# attempt is preserved as evidence, and only a persistent failure fails.
attempts="${NEXUS_LIVE_MISSION_ATTEMPTS:-2}"
attempt=1
while :; do
    echo "[live Mission] attempt ${attempt}/${attempts}" >&2
    code=0
    (
        cd "$project"
        "$TIMEOUT_BIN" "$MISSION_TIMEOUT" "$NEXUS_BIN" run "$goal"
    ) >"$root/mission.json" 2>"$root/mission.stderr" || code=$?

    if [ -n "${NEXUS_LIVE_SOAK_WORKDIR:-}" ] && [ -d "${NEXUS_LIVE_SOAK_WORKDIR}" ]; then
        cp "$root/mission.json" "$NEXUS_LIVE_SOAK_WORKDIR/mission-attempt-${attempt}.json" 2>/dev/null || true
        cp "$root/mission.stderr" "$NEXUS_LIVE_SOAK_WORKDIR/mission-attempt-${attempt}.stderr" 2>/dev/null || true
    fi

    verified=0
    if [ "$code" -eq 0 ]; then
        python3 - "$root/mission.json" <<'PY' && verified=1
import json
import sys
from pathlib import Path

path = Path(sys.argv[1])
raw = path.read_text(encoding="utf-8").strip()
if not raw:
    raise SystemExit("live Mission produced no JSON result")
try:
    result = json.loads(raw)
except json.JSONDecodeError as exc:
    raise SystemExit(f"live Mission output is not one JSON object: {exc}\n{raw}")
if result.get("state") != "COMPLETED_VERIFIED":
    raise SystemExit(f"live Mission state={result.get('state')!r}, expected COMPLETED_VERIFIED")
if not result.get("run_id"):
    raise SystemExit("live Mission result has no run_id")
print("live Mission PASS:", result["run_id"])
PY
    else
        echo "live Mission command failed (exit=$code) on attempt ${attempt}/${attempts}" >&2
        cat "$root/mission.stderr" >&2 || true
        cat "$root/mission.json" >&2 || true
    fi

    if [ "$verified" -eq 1 ]; then
        echo "certify-live-mission PASS (${attempt}/${attempts} attempts)"
        exit 0
    fi
    if [ "$attempt" -ge "$attempts" ]; then
        echo "live Mission failed after ${attempt} attempts" >&2
        exit 1
    fi
    attempt=$((attempt + 1))
    echo "retrying live Mission after a transient failure" >&2
    sleep 15
done
