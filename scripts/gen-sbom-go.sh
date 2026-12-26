#!/usr/bin/env bash
# Generate a CycloneDX 1.5 component SBOM for the Go module graph.
# Reproducible: component identity is module@version and the serial is derived
# from the component set. With SOURCE_DATE_EPOCH set, the metadata timestamp is
# fixed too, so two runs on the same graph produce byte-identical output.
# No tool installation required. License details are in docs/legal/*_LICENSES.md
# (generated) and docs/legal/THIRD_PARTY_NOTICES.md — this SBOM is the
# machine-readable complement, not a legal approval.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

name="$(go list -m)"
version="$(go list -m -f '{{.Version}}')"
if [ -n "${SOURCE_DATE_EPOCH:-}" ]; then
  timestamp="$(date -u -d "@${SOURCE_DATE_EPOCH}" +%Y-%m-%dT%H:%M:%SZ)"
else
  timestamp="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
fi

components='[]'
while IFS= read -r line; do
  [ -n "$line" ] || continue
  path="${line%% *}"
  rest="${line#* }"
  ver="${rest%% *}"
  if [ "$path" = "$line" ]; then continue; fi
  case "$path" in */*) ;; *) continue;; esac
  component=$(jq -cn --arg p "$path" --arg v "$ver" \
    '{type:"library",name:$p,version:$v,purl:("pkg:golang/" + $p + "@" + $v)}')
  components=$(jq -c --argjson c "$component" '. + [$c]' <<<"$components")
done < <(go list -m all | tail -n +2)

digest="$(printf '%s' "$components" | sha256sum | cut -c1-32)"
serial="urn:uuid:${digest:0:8}-${digest:8:4}-${digest:12:4}-${digest:16:4}-${digest:20:12}"

jq -n \
  --arg name "$name" --arg version "$version" --arg ts "$timestamp" \
  --arg serial "$serial" \
  --argjson components "$components" \
  '{bomFormat:"CycloneDX",specVersion:"1.5",
    serialNumber:$serial,
    version:1,
    metadata:{timestamp:$ts,component:{type:"application",name:$name,version:$version}},
    components:$components}' \
  > "${1:-docs/legal/sbom-go-cyclonedx.json}"

echo "SBOM gerado: ${1:-docs/legal/sbom-go-cyclonedx.json} ($(jq '.components|length' "${1:-docs/legal/sbom-go-cyclonedx.json}") componentes)"
