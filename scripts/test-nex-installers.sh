#!/usr/bin/env bash
set -euo pipefail
python3 scripts/sync-installer-helpers.py --check
root="$(mktemp -d)"
trap 'rm -rf -- "$root"' EXIT
export HOME="$root/home" PREFIX="$root/prefix with spaces"
export NEXUS_REAL_HOME="$HOME" REAL_HOME="$HOME" LOCAL_BIN="$PREFIX/bin"
export XDG_DATA_HOME="$HOME/.local/share" USER_DATA_HOME=""
export XDG_CONFIG_HOME="$HOME/.config"
mkdir -p "$LOCAL_BIN" "$HOME/Desktop" "$root/tools"
cat > "$root/tools/xdg-user-dir" <<'EOF'
#!/bin/sh
echo "$HOME/Desktop"
EOF
chmod +x "$root/tools/xdg-user-dir"
export PATH="$root/tools:$PATH"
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

# Exercise just the standalone Linux install functions, offline.
export TARGET_DIR="$LOCAL_BIN" TMP_DIR="$fixture" SCRIPT_DIR="$PWD"
USER_DATA_HOME="$XDG_DATA_HOME"
# shellcheck disable=SC1090
source <(sed -n '
    /^# BEGIN generated/,/^# END generated/p
    /^write_linux_desktop_entry() {$/,/^}$/p
    /^refresh_linux_desktop_caches() {$/,/^}$/p
    /^install_linux_desktop() {$/,/^}$/p
    /^install_linux_hud_launcher() {$/,/^}$/p
' "$root/install.sh")

legacy_desktop="$apps/iapro-nexus.desktop"
legacy_hud="$apps/iapro-nexus-hud.desktop"
shortcut="$HOME/Desktop/IAPro Nexus.desktop"
icons="$USER_DATA_HOME/icons/hicolor/256x256/apps"
# Literal historical entries from ba5e3104, independent of the matcher.
cat > "$root/old-desktop" <<EOF
[Desktop Entry]
Type=Application
Version=1.0
Name=IAPro Nexus
Comment=IAPro Nexus Workspace OS
Exec=$LOCAL_BIN/nexus-desktop
Icon=$icons/iapro-nexus.png
Terminal=false
Categories=Development;
StartupWMClass=com.iapro.nexus.desktop
EOF
cat > "$root/old-hud" <<EOF
[Desktop Entry]
Type=Application
Version=1.0
Name=Nexus HUD
Name[pt_BR]=Nexus HUD
Name[es]=Nexus HUD
Comment=IAPro Nexus operational HUD
Comment[pt_BR]=HUD operacional do IAPro Nexus
Comment[es]=HUD operativo de IAPro Nexus
Exec="$LOCAL_BIN/nexus-hud"
Icon=$icons/iapro-nexus-hud.png
Terminal=false
Categories=Utility;
StartupNotify=false
StartupWMClass=com.iapro.nexus.hud
EOF

assert_backup() {
    local copies=("$1".nexus-backup.*)
    [[ ${#copies[@]} == 1 && -f "${copies[0]}" && ! -L "${copies[0]}" ]]
    cmp "$2" "${copies[0]}"
}

reset_launchers() {
    rm -rf -- "$apps" "$HOME/Desktop"
    mkdir -p "$apps" "$HOME/Desktop"
    cp "$root/old-desktop" "$legacy_desktop"
    cp "$root/old-hud" "$legacy_hud"
    cp "$root/old-desktop" "$shortcut"
    touch "$LOCAL_BIN"/{nexus-desktop,nexus-hud}
    chmod +x "$LOCAL_BIN"/nexus*
}

reset_launchers
for pass in 1 2; do
    install_linux_desktop "$fixture/nexus-desktop" >"$root/desktop-log-$pass"
    install_linux_hud_launcher "$LOCAL_BIN/nexus-hud" >"$root/hud-log-$pass"
    [[ ! -e "$legacy_desktop" && ! -e "$legacy_hud" ]]
    assert_backup "$legacy_desktop" "$root/old-desktop"
    assert_backup "$legacy_hud" "$root/old-hud"
    assert_backup "$shortcut" "$root/old-desktop"
    cmp "$shortcut" "$desktop"
    grep -Fxq 'Icon=iapro-nexus' "$desktop"
    grep -Fxq 'Icon=iapro-nexus-hud' "$hud"
done
grep -Fq "re-pin ${desktop##*/}" "$root/desktop-log-1"
grep -Fq "re-pin ${hud##*/}" "$root/hud-log-1"
bash "$root/uninstall.sh"
[[ ! -e "$shortcut" && ! -e "$desktop" && ! -e "$hud" ]]
assert_backup "$legacy_desktop" "$root/old-desktop"
assert_backup "$legacy_hud" "$root/old-hud"

# 65dc7666 predates the Desktop WMClass and the separate HUD icon.
reset_launchers
sed '/^StartupWMClass=/d' "$root/old-desktop" > "$legacy_desktop"
sed 's|/iapro-nexus-hud.png|/iapro-nexus.png|' "$root/old-hud" > "$legacy_hud"
cp "$legacy_desktop" "$root/first-desktop"
cp "$legacy_hud" "$root/first-hud"
bash scripts/install-local-desktop-launchers.sh
[[ -f "$desktop" && -f "$hud" && ! -e "$legacy_desktop" && ! -e "$legacy_hud" ]]
assert_backup "$legacy_desktop" "$root/first-desktop"
assert_backup "$legacy_hud" "$root/first-hud"

reset_launchers
bash "$root/uninstall.sh"
[[ ! -e "$legacy_desktop" && ! -e "$legacy_hud" && ! -e "$shortcut" ]]
assert_backup "$legacy_desktop" "$root/old-desktop"
assert_backup "$legacy_hud" "$root/old-hud"
assert_backup "$shortcut" "$root/old-desktop"

# Preserve edits, links (including broken ones) and other installations.
for variant in edited linked broken linked-baseline other-prefix custom-icon custom-replacement; do
    reset_launchers
    for file in "$legacy_desktop" "$legacy_hud" "$shortcut"; do
        case "$variant" in
            edited) printf 'X-Custom=true\n' >> "$file" ;;
            linked) mv "$file" "$file.target"; ln -s "$file.target" "$file" ;;
            broken) rm "$file"; ln -s "$file.target" "$file" ;;
            linked-baseline) ln -s "$file.target" "$file.nexus-original" ;;
            other-prefix) sed -i "s|$LOCAL_BIN|/opt/other|" "$file" ;;
            custom-icon) sed -i 's|^Icon=.*|Icon=my-custom-icon|' "$file" ;;
            custom-replacement) printf 'X-Custom=true\n' > "$desktop"; printf 'X-Custom=true\n' > "$hud" ;;
        esac
        if [[ ! -L "$file" ]]; then cp "$file" "$file.expected"; fi
    done
    bash scripts/install-local-desktop-launchers.sh
    install_linux_desktop "$fixture/nexus-desktop"
    install_linux_hud_launcher "$LOCAL_BIN/nexus-hud"
    if [[ "$variant" != custom-replacement ]]; then bash "$root/uninstall.sh"; fi
    for file in "$legacy_desktop" "$legacy_hud" "$shortcut"; do
        if [[ "$variant" == linked || "$variant" == broken ]]; then
            [[ -L "$file" && "$(readlink "$file")" == "$file.target" ]]
        else
            cmp "$file.expected" "$file"
        fi
        if compgen -G "$file.nexus-backup.*" >/dev/null; then
            printf 'Unexpected backup for %s (%s)\n' "$file" "$variant" >&2
            exit 1
        fi
    done
done

# The service and the command names that other programs also use.
cat > "$root/tools/systemctl" <<EOF
#!/bin/sh
echo "\$*" >>"$root/systemctl.log"
EOF
chmod +x "$root/tools/systemctl"
units="$HOME/.config/systemd/user"
mkdir -p "$units"
# The format that internal/service writes, with the links of the path resolved.
unit_for() { printf '[Service]\nExecStart=%s web --listen=127.0.0.1 --port=4319 --no-open\n' "$1"; }
unit_for "$(cd "$LOCAL_BIN" && pwd -P)/nexus" >"$units/iapro-nexus-web.service"
mkdir -p "$units/iapro-nexus-web.service.d"
touch "$LOCAL_BIN/nexus"
printf '#!/bin/sh\n# see github.com/IAPro-Community/nexus\n' >"$LOCAL_BIN/ai"
printf 'someone else\n' >"$LOCAL_BIN/orquestrador"
ln -sfn /opt/node/bin/orquestrador-maestro "$LOCAL_BIN/maestro"
bash "$root/uninstall.sh"
[[ ! -e "$units/iapro-nexus-web.service" && ! -e "$units/iapro-nexus-web.service.d" && ! -L "$LOCAL_BIN/maestro" ]]
[[ -f "$LOCAL_BIN/ai" && -f "$LOCAL_BIN/orquestrador" ]]
grep -Fxq -- '--user disable --now iapro-nexus-web.service' "$root/systemctl.log"
# A terminal that stays open is announced and never closed.
bash -c "exec -a '$LOCAL_BIN/nexus __control-host --runtime test' sleep 60" &
terminal=$!
for _ in $(seq 50); do pgrep -f "^$LOCAL_BIN/nexus __control-host" >/dev/null && break; sleep 0.1; done
bash "$root/uninstall.sh" >"$root/uninstall.log"
grep -Fq 'Terminals still running: 1.' "$root/uninstall.log"
kill "$terminal"
# The same installation reached through a link and with a slash at the end.
ln -sfn "$(dirname "$LOCAL_BIN")" "$root/linked"
unit_for "$(cd "$LOCAL_BIN" && pwd -P)/nexus" >"$units/iapro-nexus-web.service"
PREFIX="$root/linked/" bash "$root/uninstall.sh"
[[ ! -e "$units/iapro-nexus-web.service" ]]
# A service of another installation, and an older Nexus command.
: >"$root/systemctl.log"
unit_for /opt/other/bin/nexus >"$units/iapro-nexus-web.service"
printf 'ELF github.com/IAPro-Community/nexus\n' >"$LOCAL_BIN/ai"
bash "$root/uninstall.sh"
[[ -f "$units/iapro-nexus-web.service" && ! -e "$LOCAL_BIN/ai" && ! -s "$root/systemctl.log" ]]
# shellcheck disable=SC1090
source <(sed -n '/^link_maestro() {$/,/^}$/p' "$root/install.sh")
# shellcheck disable=SC2034
MAESTRO_BIN=/opt/new/bin/orquestrador-maestro
ln -sfn /opt/node/bin/orquestrador-maestro "$LOCAL_BIN/maestro"
link_maestro "$LOCAL_BIN/maestro"
link_maestro "$LOCAL_BIN/orquestrador"
[[ "$(readlink "$LOCAL_BIN/maestro")" == "$MAESTRO_BIN" && ! -L "$LOCAL_BIN/orquestrador" ]]
