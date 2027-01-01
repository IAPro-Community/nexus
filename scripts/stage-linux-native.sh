#!/usr/bin/env bash
# Puts the certified Linux Desktop and HUD archives where GoReleaser's package
# definition expects them.
# Usage: scripts/stage-linux-native.sh <dir with the nexus-*_Linux_x86_64.tar.gz>
set -euo pipefail

source_dir="$(cd "${1:?usage: stage-linux-native.sh <dir>}" && pwd)"
cd "$(dirname "${BASH_SOURCE[0]}")/.."

stage=.release-native
rm -rf "$stage"
mkdir -p "$stage"
tar -xzf "$source_dir/nexus-desktop_Linux_x86_64.tar.gz" -C "$stage" nexus-desktop nexus-icon-256.png nexus-whisper whisper.cpp.LICENSE
tar -xzf "$source_dir/nexus-hud_Linux_x86_64.tar.gz" -C "$stage" nexus-hud nex-hud-icon-256.png
test -x "$stage/nexus-desktop" -a -x "$stage/nexus-hud" -a -x "$stage/nexus-whisper"
echo "staged native Linux binaries in $stage"
