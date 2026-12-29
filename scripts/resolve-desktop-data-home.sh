#!/usr/bin/env bash
# Return the data directory visible to the user's desktop session. Coding
# agents can set XDG_DATA_HOME to an isolated profile; desktop launchers must
# still be installed in the real user's shared data directory in that case.
set -euo pipefail

real_home="${REAL_HOME:-${NEXUS_REAL_HOME:-${HOME:-}}}"
if [[ -z "$real_home" ]]; then
    echo "unable to resolve the real user home directory" >&2
    exit 2
fi

for profile_marker in \
    "/.local/share/ai-manager/profiles/" \
    "/.local/share/nexus/profiles/" \
    "/.local/share/ai-cli/profiles/"; do
    case "$real_home" in
        *"$profile_marker"*) real_home="${real_home%%"$profile_marker"*}" ;;
    esac
done

data_home="${XDG_DATA_HOME:-}"
if [[ "$data_home" != /* ]]; then
    data_home="$real_home/.local/share"
fi

for profile_root in \
    "$real_home/.local/share/ai-manager/profiles/" \
    "$real_home/.local/share/nexus/profiles/" \
    "$real_home/.local/share/ai-cli/profiles/"; do
    case "$data_home/" in
        "$profile_root"*)
            data_home="$real_home/.local/share"
            break
            ;;
    esac
done

if [[ "$data_home" != "/" ]]; then
    data_home="${data_home%/}"
fi
printf '%s\n' "$data_home"
