#!/usr/bin/env bash
# Keep the exact last installed bytes. Never claim an edited file or symlink.
launcher_is_managed() {
    local file="$1" baseline="${1}.nexus-original"
    [[ -f "$file" && ! -L "$file" && -f "$baseline" && ! -L "$baseline" ]] &&
        cmp -s "$file" "$baseline"
}

install_managed_launcher() {
    local source="$1" file="$2" baseline="${2}.nexus-original" temporary
    if [[ -e "$file" || -L "$file" ]]; then
        if ! launcher_is_managed "$file" && ! { [[ -f "$file" && ! -L "$file" ]] && cmp -s "$source" "$file"; }; then
            printf 'Preserving custom launcher %s\n' "$file" >&2
            return 0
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
    fi
}
