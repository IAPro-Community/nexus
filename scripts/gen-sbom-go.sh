#!/usr/bin/env bash
# Generate a CycloneDX 1.5 component SBOM for the Go module graph.
# Deterministic: component identity is module@version; no tool installation
# required. License details for direct dependencies are maintained in
# docs/legal/THIRD_PARTY_NOTICES.md — this SBOM is the machine-readable
# complement, not a legal approval.
set -euo pipefail
root="$(cd "$(dirname "$0")/.." && pwd)"
cd "$root"

name="$(go list -m)"
version="$(go list -m -f '{{.Version}}')"
timestamp="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

components='[]'
while IFS= read -r line; do
  [ -n "$line" ] || continue
  path="${line%% *}"
  rest="${line#* }"
  ver="${rest%% *}"
  if [ "$path" = "$line" ]; then continue; fi
  case "$path" in */*) ;; *) continue;; esac
  component=$(jq -cn --arg p "$path" --arg v "$ver" \
    '{type:"library",name:$p,version:$v,purl:"pkg:golang/" + $p + "@v" + $v}')
  components=$(jq -c --argjson c "$component" '. + [$c]' <<<"$components")
done < <(go list -m all | tail -n +2)

jq -n \
  --arg name "$name" --arg version "$version" --arg ts "$timestamp" \
  --argjson components "$components" \
  '{bomFormat:"CycloneDX",specVersion:"1.5",
    serialNumber:"urn:uuid:nexus-sbom-go-" + ($ts | gsub("[:\\-]";"") | gsub("\\.";"-")),
    version:1,
    metadata:{timestamp:$ts,component:{type:"application",name:$name,version:$version}},
    components:$components}' \
  > "${1:-docs/legal/sbom-go-cyclonedx.json}"

echo "SBOM gerado: ${1:-docs/legal/sbom-go-cyclonedx.json} ($(jq '.components|length' "${1:-docs/legal/sbom-go-cyclonedx.json}") componentes)"
