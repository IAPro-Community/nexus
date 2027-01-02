#!/usr/bin/env bash
# Install launchers and icons for binaries already in LOCAL_BIN. This does not
# build binaries, restart services, or prune other profile installations.
set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/managed-launcher.sh"
REAL_HOME="${REAL_HOME:-${NEXUS_REAL_HOME:-$HOME}}"
USER_DATA_HOME="${USER_DATA_HOME:-$(REAL_HOME="$REAL_HOME" XDG_DATA_HOME="${XDG_DATA_HOME:-}" bash "$SCRIPT_DIR/resolve-desktop-data-home.sh")}"
LOCAL_BIN="${LOCAL_BIN:-$REAL_HOME/.local/bin}"

if [[ "$USER_DATA_HOME" != /* || "$LOCAL_BIN" != /* ]]; then
    echo "desktop integration paths must be absolute" >&2
    exit 2
fi

APPLICATIONS_DIR="$USER_DATA_HOME/applications"
ICON_DIR="$USER_DATA_HOME/icons/hicolor/256x256/apps"

install_icon() {
    local source="$1"
    local name="$2"
    local destination="$ICON_DIR/$name.png"
    local temporary

    if [[ ! -f "$source" ]]; then
        return 1
    fi
    mkdir -p "$ICON_DIR"
    temporary="$(mktemp "$ICON_DIR/.${name}.tmp.XXXXXX")"
    if ! install -m 0644 "$source" "$temporary"; then
        rm -f -- "$temporary"
        return 1
    fi
    mv -f -- "$temporary" "$destination"
}

write_launcher() {
    local binary_name="$1"
    local desktop_filename="$2"
    local application_name="$3"
    local comment="$4"
    local icon_name="$5"
    local icon_source="$6"
    local category="$7"
    local application_id="$8"
    local terminal="$9"
    local startup_notify="${10}"
    local binary="$LOCAL_BIN/$binary_name"
    local desktop_path="$APPLICATIONS_DIR/$desktop_filename"
    local executable
    local icon_value="application-x-executable"
    local temporary
    local desktop_temporary

    if [[ ! -x "$binary" ]]; then
        printf 'Skipped %s: executable not installed at %s\n' "$application_name" "$binary"
        return 0
    fi
    if install_icon "$icon_source" "$icon_name"; then
        icon_value="$icon_name"
    fi
    executable="$(bash "$SCRIPT_DIR/desktop-entry-exec-quote.sh" "$binary")"
    mkdir -p "$APPLICATIONS_DIR"
    temporary="$(mktemp "$APPLICATIONS_DIR/.${desktop_filename}.tmp.XXXXXX")"
    desktop_temporary="${temporary}.desktop"
    mv -f -- "$temporary" "$desktop_temporary"
    temporary="$desktop_temporary"
    cat > "$temporary" <<EOF
[Desktop Entry]
Type=Application
Version=1.0
Name=$application_name
Comment=$comment
Exec=$executable
Icon=$icon_value
Terminal=$terminal
Categories=$category;
StartupWMClass=$application_id
StartupNotify=$startup_notify
EOF
    chmod 0755 "$temporary"
    if command -v desktop-file-validate >/dev/null 2>&1 && ! desktop-file-validate "$temporary"; then
        rm -f -- "$temporary"
        echo "invalid desktop launcher: $desktop_path" >&2
        return 1
    fi
    install_managed_launcher "$temporary" "$desktop_path"
    rm -f -- "$temporary"
    launcher_is_managed "$desktop_path" || return 0
    migrate_legacy_launcher "$APPLICATIONS_DIR/$icon_name.desktop" "$desktop_path" "$LOCAL_BIN" "$USER_DATA_HOME"
    printf 'Installed launcher: %s\n' "$desktop_path"
}

write_launcher \
    nexus-desktop \
    com.iapro.nexus.desktop.desktop \
    "IAPro Nexus" \
    "IAPro Nexus Workspace OS" \
    iapro-nexus \
    "$SCRIPT_DIR/../internal/desktop/assets/brand/nexus-icon-256.png" \
    Development \
    com.iapro.nexus.desktop \
    false \
    true

write_launcher \
    nexus-hud \
    com.iapro.nexus.hud.desktop \
    "Nexus HUD" \
    "IAPro Nexus operational HUD" \
    iapro-nexus-hud \
    "$SCRIPT_DIR/../internal/desktop/assets/brand/nex-hud-icon-256.png" \
    Utility \
    com.iapro.nexus.hud \
    false \
    false

if command -v update-desktop-database >/dev/null 2>&1 && [[ -d "$APPLICATIONS_DIR" ]]; then
    update-desktop-database "$APPLICATIONS_DIR" >/dev/null 2>&1 || true
fi
if command -v gtk-update-icon-cache >/dev/null 2>&1 && [[ -d "$USER_DATA_HOME/icons/hicolor" ]]; then
    gtk-update-icon-cache -f -t "$USER_DATA_HOME/icons/hicolor" >/dev/null 2>&1 || true
fi
