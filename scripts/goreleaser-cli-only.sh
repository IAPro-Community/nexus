#!/usr/bin/env bash
# Writes a GoReleaser config whose package has only the CLI. Used when the
# certified Desktop/HUD artifacts are withheld (NEX release gate), so that no
# build publishes them through the package instead.
# Usage: config="$(scripts/goreleaser-cli-only.sh)"; goreleaser ... --config "$config"
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/.."
mkdir -p .release-native
config=.release-native/goreleaser-cli-only.yaml
sed '/# native-begin/,/# native-end/d' .goreleaser.yaml >"$config"
echo "$config"
