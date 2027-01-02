#!/usr/bin/env bash
# Installs the local build in one go: missing Linux libraries for Desktop/HUD
# (asks for the sudo password only then), then `make install-local`, which
# builds CLI, Desktop and HUD and restarts the Web service.
#
# Usage, from your own terminal:  bash scripts/install-local-full.sh
set -euo pipefail

if [ "$(id -u)" -eq 0 ]; then
  echo "Run as your own user, not with sudo: the install goes to your home." >&2
  exit 1
fi

cd "$(dirname "${BASH_SOURCE[0]}")/.."

for tool in go npm make; do
  command -v "$tool" >/dev/null || { echo "Missing '$tool' in PATH." >&2; exit 1; }
done

if command -v apt-get >/dev/null; then
  missing=()
  for pkg in build-essential pkg-config libgtk-3-dev libwebkit2gtk-4.1-dev libsoup-3.0-dev; do
    dpkg-query -W -f='${Status}' "$pkg" 2>/dev/null | grep -q 'ok installed' || missing+=("$pkg")
  done
  if [ "${#missing[@]}" -gt 0 ]; then
    echo "Installing: ${missing[*]}"
    sudo apt-get install "${missing[@]}"
  fi
fi

make install-local
