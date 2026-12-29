#!/usr/bin/env bash
# Keep the exact last installed bytes. Never claim an edited file or symlink.
launcher_is_managed() {
    local file="$1" baseline="${1}.nexus-original"
    [[ -f "$file" && ! -L "$file" && -f "$baseline" && ! -L "$baseline" ]] &&
        cmp -s "$file" "$baseline"
}

# Releases before the application-ID rename had no ownership marker.
# Match their entire entry, including the current installation and icon paths.
launcher_is_legacy() {
    local file="$1" bin="$2" data="$3" icon wm_class=""
    local icons="$data/icons/hicolor/256x256/apps"
    [[ -f "$file" && ! -L "$file" && ! -e "$file.nexus-original" && ! -L "$file.nexus-original" ]] || return 1
    icon="$(grep -m 1 '^Icon=' "$file")" || return 1
    case "${file##*/}" in
        iapro-nexus.desktop|"IAPro Nexus.desktop")
            [[ "$icon" == "Icon=$icons/iapro-nexus.png" || "$icon" == "Icon=application-x-executable" ]] || return 1
            # The first Desktop archives predate StartupWMClass.
            if grep -Fxq 'StartupWMClass=com.iapro.nexus.desktop' "$file"; then
                wm_class=$'\nStartupWMClass=com.iapro.nexus.desktop'
            fi
            cmp -s "$file" - <<EOF
[Desktop Entry]
Type=Application
Version=1.0
Name=IAPro Nexus
Comment=IAPro Nexus Workspace OS
Exec=$bin/nexus-desktop
$icon
Terminal=false
Categories=Development;$wm_class
EOF
            ;;
        iapro-nexus-hud.desktop)
            [[ "$icon" == "Icon=$icons/iapro-nexus-hud.png" || "$icon" == "Icon=$icons/iapro-nexus.png" ||
                "$icon" == "Icon=application-x-executable" ]] || return 1
            cmp -s "$file" - <<EOF
[Desktop Entry]
Type=Application
Version=1.0
Name=Nexus HUD
Name[pt_BR]=Nexus HUD
Name[es]=Nexus HUD
Comment=IAPro Nexus operational HUD
Comment[pt_BR]=HUD operacional do IAPro Nexus
Comment[es]=HUD operativo de IAPro Nexus
Exec="$bin/nexus-hud"
$icon
Terminal=false
Categories=Utility;
StartupNotify=false
StartupWMClass=com.iapro.nexus.hud
EOF
            ;;
        *) return 1 ;;
    esac
}

backup_legacy_launcher() {
    local file="$1" backup
    # The backup stays beside the original, outside the *.desktop menu filter.
    backup="$(mktemp "${file}.nexus-backup.XXXXXX")" || return 1
    if ! cp -p -- "$file" "$backup" || [[ -L "$file" ]] || ! cmp -s "$file" "$backup"; then
        rm -f -- "$backup"
        return 1
    fi
    printf 'Saved original launcher at %s\n' "$backup"
}

migrate_legacy_launcher() {
    local file="$1" replacement="$2" bin="$3" data="$4"
    launcher_is_managed "$replacement" || return 0
    [[ -f "$file" && ! -L "$file" ]] || return 0
    if launcher_is_legacy "$file" "$bin" "$data" ||
        { [[ ! -e "$file.nexus-original" && ! -L "$file.nexus-original" ]] && cmp -s "$file" "$replacement"; }; then
        backup_legacy_launcher "$file" || return 1
        rm -f -- "$file"
        printf 'If you pinned %s, re-pin %s from the applications menu.\n' "${file##*/}" "${replacement##*/}"
    fi
}

install_managed_launcher() {
    local source="$1" file="$2" baseline="${2}.nexus-original" temporary
    if [[ -e "$file" || -L "$file" ]]; then
        if ! launcher_is_managed "$file" && ! { [[ -f "$file" && ! -L "$file" ]] && cmp -s "$source" "$file"; }; then
            if [[ $# == 4 ]] && launcher_is_legacy "$file" "$3" "$4"; then
                backup_legacy_launcher "$file" || return 1
            else
                printf 'Preserving custom launcher %s\n' "$file" >&2
                return 0
            fi
        fi
    fi
    if [[ -L "$baseline" || -d "$baseline" ]]; then
        return 1
    fi
    temporary="$(mktemp "${baseline}.XXXXXX")"
    install -m 0755 "$source" "$temporary"
    mv -f -- "$temporary" "$file"
    temporary="$(mktemp "${baseline}.XXXXXX")"
    cp "$source" "$temporary"
    mv -f -- "$temporary" "$baseline"
}

remove_managed_launcher() {
    local file="$1"
    if launcher_is_managed "$file"; then
        rm -f -- "$file" "${file}.nexus-original"
    elif [[ $# == 3 ]] && launcher_is_legacy "$file" "$2" "$3"; then
        backup_legacy_launcher "$file" || return 1
        rm -f -- "$file"
    fi
}
