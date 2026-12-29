#!/usr/bin/env bash
# Encode one absolute executable path for a Desktop Entry Exec key.
# The Desktop Entry string escape is decoded before Exec quoting, so quoting
# must account for both layers (notably four backslashes for one literal one).
set -euo pipefail

desktop_entry_exec_quote() {
    local path="${1-}"
    local escaped=""
    local character
    local index

    if [[ -z "$path" || "$path" != /* ]]; then
        echo "desktop-entry Exec path must be non-empty and absolute" >&2
        return 2
    fi
    if [[ "$path" == *"="* || "$path" == *$'\n'* || "$path" == *$'\r'* ]]; then
        echo "desktop-entry Exec path cannot contain '=', CR, or LF" >&2
        return 2
    fi

    local LC_ALL=C
    for ((index = 0; index < ${#path}; index++)); do
        character="${path:index:1}"
        case "$character" in
            $'\134') escaped+=$'\134\134\134\134' ;;
            '"') escaped+=$'\134\134\134"' ;;
            '$') escaped+=$'\134\134$' ;;
            $'\140') escaped+=$'\134\134\140' ;;
            '%') escaped+="%%" ;;
            *) escaped+="$character" ;;
        esac
    done

    printf '"%s"\n' "$escaped"
}

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
    if [[ "$#" -ne 1 ]]; then
        echo "usage: $0 /absolute/executable/path" >&2
        exit 2
    fi
    desktop_entry_exec_quote "$1"
fi
