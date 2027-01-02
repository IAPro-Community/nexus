#!/usr/bin/env bash
set -euo pipefail

NEXUS_BIN="${NEXUS_BIN:-}"
PYTHON_BIN="${PYTHON_BIN:-python3}"
REQUIRED_PROVIDERS="${SMOKE_REQUIRED_PROVIDERS:-codex agy claude}"
# Certification asks for real provider round trips, not for every provider to
# stay available for the whole soak. An 8h run consumes provider quota, so a
# provider can legitimately hit its limit mid-run; require a quorum of live
# providers instead of an exact set.
MIN_PROVIDERS="${SMOKE_MIN_PROVIDERS:-2}"
MARKER="${SMOKE_PROVIDER_MARKER:-NEXUS_PROVIDER_SMOKE_OK}"
TMP_ROOT="${NEXUS_SMOKE_TMPDIR:-${TMPDIR:-/tmp}}"

# The smoke certifies a real provider round trip, so the binary it exercises has
# to be the one under certification. Prefer the build in the working tree and
# fall back to PATH only when it is absent: a stale `nexus` in PATH would
# silently certify an older build than the candidate.
if [ -z "$NEXUS_BIN" ]; then
  if [ -x "./nexus" ]; then
    NEXUS_BIN="./nexus"
  else
    NEXUS_BIN="nexus"
  fi
fi
if [ -x "$NEXUS_BIN" ]; then
  NEXUS_BIN="$(cd "$(dirname "$NEXUS_BIN")" && pwd)/$(basename "$NEXUS_BIN")"
elif command -v "$NEXUS_BIN" >/dev/null 2>&1; then
  NEXUS_BIN="$(command -v "$NEXUS_BIN")"
else
  echo "NEXUS_BIN is not executable: $NEXUS_BIN" >&2
  exit 2
fi

if [[ -z "${MARKER//[[:space:]]/}" || "$MARKER" == *$'\n'* || "$MARKER" == *$'\r'* ]]; then
  echo "SMOKE_PROVIDER_MARKER must be one non-empty line" >&2
  exit 2
fi

read -r -a providers <<<"$REQUIRED_PROVIDERS"
if (("${#providers[@]}" == 0)); then
  echo "SMOKE_REQUIRED_PROVIDERS must contain at least one provider" >&2
  exit 2
fi
if [[ ! "$MIN_PROVIDERS" =~ ^[0-9]+$ ]] || (("$MIN_PROVIDERS" < 1)); then
  echo "SMOKE_MIN_PROVIDERS must be a positive integer" >&2
  exit 2
fi
# A single-provider list can never satisfy a quorum of 2, so the default
# clamps to the list size; an explicit minimum above the list stays an error.
if [[ -z "${SMOKE_MIN_PROVIDERS:-}" ]] && (("$MIN_PROVIDERS" > "${#providers[@]}")); then
  MIN_PROVIDERS="${#providers[@]}"
fi
if (("$MIN_PROVIDERS" > "${#providers[@]}")); then
  echo "SMOKE_MIN_PROVIDERS ($MIN_PROVIDERS) exceeds SMOKE_REQUIRED_PROVIDERS (${#providers[@]})" >&2
  exit 2
fi
for provider in "${providers[@]}"; do
  if [[ ! "$provider" =~ ^[a-z0-9._-]+$ ]]; then
    echo "invalid provider id in SMOKE_REQUIRED_PROVIDERS: $provider" >&2
    exit 2
  fi
done

mkdir -p "$TMP_ROOT"
usage_file="$TMP_ROOT/nexus-usage-smoke.json"

echo "Refreshing live usage (requires authenticated local profiles)…"
echo "certifying binary: $NEXUS_BIN"
"$NEXUS_BIN" version 2>/dev/null || "$NEXUS_BIN" --version 2>/dev/null || true
"$NEXUS_BIN" usage --refresh --json >"$usage_file"

live_providers="$("$PYTHON_BIN" - "$usage_file" "$REQUIRED_PROVIDERS" <<'PY'
import json
import sys

path, required = sys.argv[1], sys.argv[2]
with open(path, encoding="utf-8") as handle:
    rows = json.load(handle)

wanted = set(required.split())
live = sorted({
    row.get("provider_id") or row.get("ProviderID", "")
    for row in rows
    if (row.get("status") or row.get("Status", "")) == "LIVE"
} & wanted)
print("LIVE providers:", ", ".join(live) or "(none)", file=sys.stderr)
print(" ".join(live))
PY
)"

passed=()
live_count=0
for provider in $live_providers; do
  live_count=$((live_count + 1))
done
if ((live_count == 0)); then
  echo "no required provider is LIVE: $REQUIRED_PROVIDERS" >&2
  exit 1
fi

failures=()
for provider in "${providers[@]}"; do
  case " $live_providers " in
  *" $provider "*) ;;
  *)
    echo "SKIP $provider: not LIVE (quota or authentication unavailable)"
    continue
    ;;
  esac
  out="$TMP_ROOT/nexus-$provider-smoke.txt"
  err="$TMP_ROOT/nexus-$provider-smoke.err"
  rm -f "$out" "$err"

  echo "direct smoke $provider"
  if "$NEXUS_BIN" "$provider" --direct --print "Reply with exactly $MARKER and nothing else." >"$out" 2>"$err"; then
    if "$PYTHON_BIN" - "$out" "$MARKER" <<'PY'
import re
import sys

path, marker = sys.argv[1], sys.argv[2]
with open(path, encoding="utf-8", errors="replace") as handle:
    output = handle.read()

output = re.sub(r"\x1b\[[0-?]*[ -/]*[@-~]", "", output)
if not any(line.strip() == marker for line in output.splitlines()):
    raise SystemExit(1)
PY
    then
      echo "PASS $provider"
      passed+=("$provider")
    else
      echo "FAIL $provider: provider exited 0 but did not return the exact marker" >&2
      failures+=("$provider")
    fi
  else
    code=$?
    echo "FAIL $provider: direct smoke exited $code" >&2
    failures+=("$provider")
  fi
done

if (("${#passed[@]}" < MIN_PROVIDERS)); then
  printf 'provider smoke passed for %d of %d required (minimum %d)\n' \
    "${#passed[@]}" "${#providers[@]}" "$MIN_PROVIDERS" >&2
  if (("${#failures[@]}" > 0)); then
    printf 'provider smoke failed for: %s\n' "${failures[*]}" >&2
  fi
  echo "inspect $TMP_ROOT/nexus-<provider>-smoke.{txt,err} for local diagnostics" >&2
  exit 1
fi

if (("${#failures[@]}" > 0)); then
  printf 'WARN provider round trip failed but quorum held: %s\n' "${failures[*]}" >&2
fi

echo "smoke-providers PASS: ${passed[*]} (quorum ${#passed[@]}/${#providers[@]}, minimum $MIN_PROVIDERS)"
