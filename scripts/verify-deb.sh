#!/usr/bin/env bash
# Checks that the Linux package delivers CLI, Desktop, HUD, menu entries and the
# runtime libraries they need.
# Usage: scripts/verify-deb.sh <package.deb>
set -euo pipefail

deb="${1:?usage: verify-deb.sh <package.deb>}"
files="$(dpkg-deb --contents "$deb")"
depends="$(dpkg-deb --field "$deb" Depends)"
status=0

require_file() { # mode-prefix path
  if ! grep -Eq "^$1.* \./$2\$" <<<"$files"; then
    echo "missing or wrong mode: $2" >&2
    status=1
  fi
}

for bin in nexus nexus-desktop nexus-hud nexus-whisper; do
  require_file '-rwxr-xr-x' "usr/local/bin/$bin"
done
require_file '-' usr/local/bin/.nexus-deb
require_file '-' usr/share/doc/nexus/whisper.cpp.LICENSE
require_file '-' usr/share/applications/com.iapro.nexus.desktop.desktop
require_file '-' usr/share/applications/iapro-nexus-hud.desktop
require_file '-' usr/share/icons/hicolor/256x256/apps/iapro-nexus.png
require_file '-' usr/share/icons/hicolor/256x256/apps/iapro-nexus-hud.png

for dep in 'libc6 (>= 2.39)' 'libgtk-3-0t64 | libgtk-3-0' libwebkit2gtk-4.1-0 libsoup-3.0-0 libx11-6 curl; do
  if ! tr ',' '\n' <<<"$depends" | sed 's/^ *//' | grep -Fxq "$dep"; then
    echo "missing dependency: $dep" >&2
    status=1
  fi
done

[ "$status" -eq 0 ] && echo "deb ok: $deb"
exit "$status"
