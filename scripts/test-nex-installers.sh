#!/usr/bin/env bash
set -euo pipefail
python3 scripts/sync-installer-helpers.py --check
root="$(mktemp -d)"
trap 'rm -rf -- "$root"' EXIT
export HOME="$root/home" PREFIX="$root/prefix with spaces"
export NEXUS_REAL_HOME="$HOME" REAL_HOME="$HOME" LOCAL_BIN="$PREFIX/bin"
export XDG_DATA_HOME="$HOME/.local/share" USER_DATA_HOME=""
mkdir -p "$LOCAL_BIN" "$HOME"
cp install.sh uninstall.sh "$root/"
bash "$root/install.sh" --help >/dev/null
touch "$LOCAL_BIN"/{nexus,nexus-desktop,nexus-hud}
chmod +x "$LOCAL_BIN"/nexus*
apps="$XDG_DATA_HOME/applications"
desktop="$apps/com.iapro.nexus.desktop.desktop"
hud="$apps/com.iapro.nexus.hud.desktop"
bash scripts/install-local-desktop-launchers.sh
grep -Fxq 'StartupWMClass=com.iapro.nexus.desktop' "$desktop"
grep -Fxq 'StartupWMClass=com.iapro.nexus.hud' "$hud"
printf 'X-Custom=true\n' >>"$desktop"
cp "$desktop" "$root/original"
ln -s "$desktop" "$apps/iapro-nexus.desktop"
# Exercise the regular install path without rebuilding or restarting real services.
fixture="$root/build"
mkdir -p "$fixture/scripts"
cp Makefile "$fixture/"
ln -s "$PWD/internal" "$fixture/internal"
cp scripts/{resolve-desktop-data-home,install-local-desktop-launchers,managed-launcher,desktop-entry-exec-quote}.sh "$fixture/scripts/"
printf '#!/bin/sh\nexit 0\n' >"$fixture/scripts/restart-web.sh"
chmod +x "$fixture/scripts/restart-web.sh"
touch "$fixture"/{nexus,nexus-desktop,nexus-hud}
make -C "$fixture" -o build MAKE=true install-local
cmp "$root/original" "$desktop"
bash scripts/install-local-desktop-launchers.sh
for pass in 1 2; do
    bash "$root/uninstall.sh"
    [[ ! -e "$LOCAL_BIN/nexus-hud" && ! -e "$hud" && -L "$apps/iapro-nexus.desktop" ]]
    cmp "$root/original" "$desktop"
done
