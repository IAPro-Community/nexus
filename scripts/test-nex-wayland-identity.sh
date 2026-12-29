#!/usr/bin/env bash
# Observe the two GTK clients on a private GNOME Wayland compositor.
# This does not certify the dock, tray or physical display.
set -euo pipefail
umask 077
if [[ $# != 1 ]]; then
    echo "Usage: $0 DIRECTORY_WITH_NEXUS_DESKTOP_AND_HUD" >&2
    exit 2
fi
bin=$(realpath "$1")
scripts=$(dirname "$(realpath "$0")")
for tool in dbus-run-session gnome-shell desktop-file-validate sha256sum findmnt; do
    command -v "$tool" >/dev/null || { echo "Missing $tool" >&2; exit 2; }
done
for client in desktop hud; do
    test -x "$bin/nexus-$client" || { echo "Missing nexus-$client" >&2; exit 2; }
done
home=$(mktemp -d /tmp/nexus-wayland.XXXXXXXX)
remove_profile() {
    # Portal and GVfs mounts can outlive the session bus briefly.
    for _ in {1..50}; do
        if ! findmnt -rn -o TARGET | grep -F "$home/" >/dev/null; then
            find "$home" -xdev -depth -delete
            return
        fi
        sleep 0.2
    done
    echo "Private mounts still active. Profile retained at $home" >&2
    return 1
}
trap remove_profile EXIT
mkdir -m 700 "$home/run"
cd "$home"
/usr/bin/env -i PATH=/usr/bin:/bin USER="$(id -un)" LOGNAME="$(id -un)" LANG=C.UTF-8 \
    HOME="$home" NEXUS_REAL_HOME="$home" NEXUS_DATA_DIR="$home/data" NEXUS_CONFIG_DIR="$home/config" \
    LOCAL_BIN="$bin" XDG_RUNTIME_DIR="$home/run" XDG_SESSION_TYPE=wayland XDG_CURRENT_DESKTOP=GNOME \
    NEXUS_HUD_MODE=persistent NEXUS_HUD_SPAWN=0 GDK_BACKEND=wayland WAYLAND_DISPLAY=nexus-test \
    LIBGL_ALWAYS_SOFTWARE=1 dbus-run-session -- bash -s -- "$scripts" <<'PROBE'
set -euo pipefail
ulimit -c 0
bash "$1/install-local-desktop-launchers.sh" >/dev/null
gnome-shell --wayland --no-x11 --headless --virtual-monitor 1440x900 \
    --wayland-display "$WAYLAND_DISPLAY" >/dev/null 2>&1 &
shell_pid=$!
pids=("$shell_pid")
cleanup() {
    kill -TERM "${pids[@]}" 2>/dev/null || true
    wait "${pids[@]}" 2>/dev/null || true
}
trap cleanup EXIT
for i in {1..60}; do
    [[ -S "$XDG_RUNTIME_DIR/$WAYLAND_DISPLAY" ]] && break
    kill -0 "$shell_pid"
    sleep 0.5
done
test -S "$XDG_RUNTIME_DIR/$WAYLAND_DISPLAY" || { echo 'Wayland unavailable' >&2; exit 1; }
for client in desktop hud; do
    expected="com.iapro.nexus.$client"
    launcher="$HOME/.local/share/applications/$expected.desktop"
    desktop-file-validate "$launcher"
    grep -Fxq "StartupWMClass=$expected" "$launcher"
    # Do not persist WebKit or raw Wayland logs. Keep only the matching ID.
    WAYLAND_DEBUG=client "$LOCAL_BIN/nexus-$client" > /dev/null \
        2> >(grep --line-buffered -oF "set_app_id(\"$expected\")" >"$client.id") &
    pids+=("$!")
    for i in {1..90}; do
        [[ -s "$client.id" ]] && break
        kill -0 "${pids[@]}"
        sleep 0.5
    done
    test -s "$client.id" || { echo "Missing app_id $expected" >&2; exit 1; }
    echo "$client $expected"
done
sleep 5
kill -0 "${pids[@]}"
(cd "$LOCAL_BIN" && sha256sum nexus-desktop nexus-hud)
echo 'PASS GNOME headless Wayland launcher identities'
PROBE
