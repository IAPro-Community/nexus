#!/usr/bin/env bash
# restart-web.sh — finds a running `nexus web` process, captures its flags,
# kills it gracefully, and relaunches it fully detached so it survives after
# this script (and the make process that called it) exits.
#
# Usage:  scripts/restart-web.sh [binary-path]
#   binary-path defaults to $(which nexus) or ~/.local/bin/nexus

set -euo pipefail

REAL_HOME="${NEXUS_REAL_HOME:-$HOME}"
REAL_HOME="$(printf '%s' "$REAL_HOME" | sed -e 's|/.local/share/nexus/profiles/.*||' -e 's|/.local/share/ai-manager/profiles/.*||' -e 's|/.local/share/ai-cli/profiles/.*||')"

BIN="${1:-}"
if [ -z "$BIN" ]; then
  BIN="$(command -v nexus 2>/dev/null || echo "$REAL_HOME/.local/bin/nexus")"
fi

case "$BIN" in
  */profiles/*)
    echo "✗  refusing to use profile-sandboxed nexus binary: $BIN" >&2
    exit 1
    ;;
esac

if [ ! -x "$BIN" ]; then
  echo "✗  nexus binary not found or not executable: $BIN" >&2
  exit 1
fi

# When managed by systemd --user (iapro-nexus-web.service), restart through
# systemd instead of spawning a competing standalone process. Also clean up any
# stray standalone `nexus web` processes that could block the configured port.
SYSTEMD_ENV_BIN="/usr/bin/env"
if [ ! -x "$SYSTEMD_ENV_BIN" ]; then
  SYSTEMD_ENV_BIN="env"
fi
BUS_PATH="/run/user/$(id -u)/bus"
if command -v systemctl >/dev/null 2>&1 && [ -S "$BUS_PATH" ]; then
  SYSCTL=("$SYSTEMD_ENV_BIN" "HOME=$REAL_HOME" "XDG_RUNTIME_DIR=/run/user/$(id -u)" "DBUS_SESSION_BUS_ADDRESS=unix:path=$BUS_PATH" systemctl --user)
  if "${SYSCTL[@]}" is-enabled iapro-nexus-web.service >/dev/null 2>&1 || "${SYSCTL[@]}" is-active iapro-nexus-web.service >/dev/null 2>&1; then
    MAIN_PID="$("${SYSCTL[@]}" show -p MainPID --value iapro-nexus-web.service 2>/dev/null || echo 0)"
    for candidate in $(pgrep -f 'nexus web' 2>/dev/null || true); do
      if [ "$candidate" = "$MAIN_PID" ]; then
        continue
      fi
      RAW=$(ps -p "$candidate" -o args= 2>/dev/null || true)
      case "$RAW" in
        "$BIN web" | "$BIN web "* | "nexus web" | "nexus web "*)
          echo "⟳  Stopping stray standalone nexus web (PID $candidate)..."
          kill "$candidate" 2>/dev/null || true
          for _ in {1..30}; do
            if ! kill -0 "$candidate" 2>/dev/null; then
              break
            fi
            sleep 0.1
          done
          if kill -0 "$candidate" 2>/dev/null; then
            kill -9 "$candidate" 2>/dev/null || true
            sleep 0.2
          fi
          ;;
      esac
    done
    echo "⟳  Restarting iapro-nexus-web.service via systemd --user..."
    "${SYSCTL[@]}" restart iapro-nexus-web.service
    sleep 1
    if "${SYSCTL[@]}" is-active --quiet iapro-nexus-web.service; then
      NEWPID="$("${SYSCTL[@]}" show -p MainPID --value iapro-nexus-web.service 2>/dev/null || echo unknown)"
      echo "✓  iapro-nexus-web.service restarted (PID $NEWPID). Logs: journalctl --user -u iapro-nexus-web.service -f"
      exit 0
    fi
    echo "✗  iapro-nexus-web.service failed to stay active — check journalctl --user -u iapro-nexus-web.service" >&2
    exit 1
  fi
fi

# Find the first Web process launched from the binary being installed. This
# specifically catches a Unix process whose executable became "(deleted)"
# after an atomic replacement, while leaving unrelated Nexus installations
# alone.
PID=""
for candidate in $(pgrep -f 'nexus web' 2>/dev/null || true); do
  RAW=$(ps -p "$candidate" -o args= 2>/dev/null || true)
  case "$RAW" in
    "$BIN web" | "$BIN web "* | "nexus web" | "nexus web "*)
      PID="$candidate"
      break
      ;;
  esac
done

if [ -z "$PID" ]; then
  echo "ℹ  No running 'nexus web' process found — skipping restart."
  exit 0
fi

# Extract the flags that were passed after `web` (e.g. --listen=0.0.0.0 --remote).
RAW=$(ps -p "$PID" -o args= 2>/dev/null || true)
# Strip everything up to and including 'nexus web', keep the rest.
FLAGS=$(echo "$RAW" | sed 's|.*nexus web||' | sed 's/^ *//')

echo "⟳  Restarting nexus web (PID $PID, flags: $FLAGS)..."

kill "$PID" 2>/dev/null || true
for _ in {1..30}; do
  if ! kill -0 "$PID" 2>/dev/null; then
    break
  fi
  sleep 0.1
done
if kill -0 "$PID" 2>/dev/null; then
  kill -9 "$PID" 2>/dev/null || true
  sleep 0.2
fi

# Fully detach: new session + redirect all std fds + disown. Inherit operator
# environment as-is; the feature catalog owns defaults and Settings remains
# able to apply the user's saved choices. When invoked from a profile-sandboxed
# shell, restore the real HOME/XDG/D-Bus environment so the restarted server
# opens the operator's data dir and OS keyring (e.g. Remote Connect vault).
if [ "$REAL_HOME" != "$HOME" ]; then
  ENV_BIN="/usr/bin/env"
  if [ ! -x "$ENV_BIN" ]; then
    ENV_BIN="env"
  fi
  ENV_UNSETS=()
  ENV_SETS=("HOME=$REAL_HOME")
  for var in XDG_DATA_HOME XDG_CONFIG_HOME XDG_CACHE_HOME; do
    val="${!var:-}"
    case "$val" in
      */profiles/*)
        ENV_UNSETS+=(-u "$var")
        ;;
    esac
  done
  if [ "${DBUS_SESSION_BUS_ADDRESS:-}" = "unix:path=/dev/null" ]; then
    BUS_PATH="/run/user/$(id -u)/bus"
    if [ -S "$BUS_PATH" ]; then
      ENV_SETS+=("DBUS_SESSION_BUS_ADDRESS=unix:path=$BUS_PATH")
    else
      ENV_UNSETS+=(-u DBUS_SESSION_BUS_ADDRESS)
    fi
  fi
  LAUNCH_ENV=("$ENV_BIN" "${ENV_UNSETS[@]}" "${ENV_SETS[@]}")
  # shellcheck disable=SC2086
  setsid "${LAUNCH_ENV[@]}" "$BIN" web $FLAGS >/tmp/nexus-web.log 2>&1 </dev/null &
else
  # shellcheck disable=SC2086
  setsid "$BIN" web $FLAGS >/tmp/nexus-web.log 2>&1 </dev/null &
fi
NEWPID=$!
disown "$NEWPID" 2>/dev/null || true

sleep 0.8

if kill -0 "$NEWPID" 2>/dev/null; then
  echo "✓  nexus web restarted (PID $NEWPID). Log: /tmp/nexus-web.log"
else
  echo "✗  Process died — check /tmp/nexus-web.log:" >&2
  cat /tmp/nexus-web.log >&2
  exit 1
fi
