#!/usr/bin/env python3
"""Run functional HUD acceptance in an isolated GNOME 50 Wayland compositor.

The probe creates only functional evidence. It never marks visual shadow or
transparent click-through review as approved and never creates a build
attestation. The aggregate release gate therefore remains INCONCLUSIVE until a
reviewer verifies the exact binary and the captured native screenshots.
"""
from __future__ import annotations

import argparse
import hashlib
import json
import os
import pathlib
import re
import shutil
import signal
import struct
import subprocess
import sys
import tempfile
import time
import zlib


SHA_RE = re.compile(r"^[0-9a-f]{40}$")
PLATFORM = "linux-wayland"
MONITOR_WIDTH = 1440
MONITOR_HEIGHT = 900
SHELL_DISPLAY = "nexus-test"
EXTENSION_UUID = "nex-wayland-probe@iapro"
EXPECTED_HUD_APP_ID = "com.iapro.nexus.hud"
INTERNAL_PROBE_ENV = "NEXUS_WAYLAND_PROBE_INTERNAL"
SESSION_RESULT_PREFIX = "NEXUS_WAYLAND_RESULT="


class ProbeBlocked(RuntimeError):
    """Environment/provenance failure; the run cannot certify functionality."""


class ProbeNoGo(RuntimeError):
    """A native HUD functional assertion failed during an otherwise valid run."""


def sha256_file(path: pathlib.Path) -> str:
    digest = hashlib.sha256()
    try:
        with path.open("rb") as handle:
            for chunk in iter(lambda: handle.read(1024 * 1024), b""):
                digest.update(chunk)
    except OSError as error:
        raise ProbeBlocked(f"cannot hash HUD binary: {type(error).__name__}") from error
    return digest.hexdigest()


def report_template(sha: str, cycles: int, binary_sha256: str = "") -> dict:
    return {
        "schema_version": 1,
        "platform": PLATFORM,
        "sha": sha,
        "presentation": "unobserved",
        "cycles_requested": cycles,
        "cycles_completed": 0,
        "binary_sha256": binary_sha256,
        "verdict": "BLOCKED",
        "reason": "probe did not finish",
        "visual_shadow_review": "NOT_TESTED",
        "transparent_click_through": "NOT_TESTED",
        "click_through_receipt": "NOT_TESTED",
        "hud_app_id": "NOT_OBSERVED",
        "note": (
            "GNOME 50 headless Wayland functional probe. Manual visual review "
            "and exact-SHA build attestation are still required."
        ),
    }


def parse_args(argv: list[str] | None = None) -> argparse.Namespace:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("hud_binary", type=pathlib.Path)
    parser.add_argument("evidence_directory", type=pathlib.Path)
    parser.add_argument("--sha", required=True, help="full candidate Git SHA")
    parser.add_argument("--cycles", type=int, default=20)
    args = parser.parse_args(argv)
    if not SHA_RE.fullmatch(args.sha):
        parser.error("--sha must be a full lowercase 40-character Git SHA")
    if args.cycles < 1 or args.cycles > 50:
        parser.error("--cycles must be between 1 and 50")
    return args


def run_checked(command: list[str], *, timeout: float = 10, env=None) -> subprocess.CompletedProcess:
    try:
        return subprocess.run(
            command,
            check=True,
            capture_output=True,
            text=True,
            timeout=timeout,
            env=env,
        )
    except (OSError, subprocess.CalledProcessError, subprocess.TimeoutExpired) as error:
        raise ProbeBlocked(f"command unavailable or failed: {pathlib.Path(command[0]).name}") from error


def preflight(repo: pathlib.Path, hud: pathlib.Path, out: pathlib.Path, sha: str) -> str:
    head = run_checked(["git", "-C", str(repo), "rev-parse", "HEAD"]).stdout.strip()
    if head != sha:
        raise ProbeBlocked(f"requested SHA does not match clean HEAD ({head})")

    clean_helper = repo / "scripts" / "verify-native-source-tree-clean.py"
    if not clean_helper.is_file():
        raise ProbeBlocked("native source-tree verifier is missing")
    result = subprocess.run(
        [
            sys.executable,
            str(clean_helper),
            "--repo",
            str(repo),
            "--evidence-dir",
            str(out),
        ],
        capture_output=True,
        text=True,
        check=False,
        timeout=10,
    )
    if result.returncode != 0:
        raise ProbeBlocked("source checkout is not clean for exact-SHA evidence")

    if not hud.is_file() or not os.access(hud, os.X_OK):
        raise ProbeBlocked("HUD binary is missing or not executable")

    for name in ("dbus-run-session", "gnome-shell", "gsettings", "findmnt"):
        if shutil.which(name) is None:
            raise ProbeBlocked(f"missing required tool: {name}")
    version = run_checked(["gnome-shell", "--version"]).stdout.strip()
    match = re.search(r"GNOME Shell\s+(\d+)(?:\.|\s|$)", version)
    if not match or match.group(1) != "50":
        raise ProbeBlocked(f"GNOME Shell 50 is required; found {version or 'unknown'}")
    gtk_check = subprocess.run(
        [
            sys.executable,
            "-c",
            "import gi; gi.require_version('Gtk', '4.0'); from gi.repository import Gtk; print(Gtk.get_major_version())",
        ],
        capture_output=True,
        text=True,
        check=False,
        timeout=10,
    )
    if gtk_check.returncode != 0 or gtk_check.stdout.strip() != "4":
        raise ProbeBlocked("Python GTK4/PyGObject is required for the click receipt target")
    return sha256_file(hud)


def _proc_start(command: list[str], env: dict, stdout_path: pathlib.Path, stderr_path: pathlib.Path) -> subprocess.Popen:
    stdout_handle = stdout_path.open("wb")
    stderr_handle = stderr_path.open("wb")
    try:
        process = subprocess.Popen(
            command,
            env=env,
            stdin=subprocess.DEVNULL,
            stdout=stdout_handle,
            stderr=stderr_handle,
        )
    finally:
        stdout_handle.close()
        stderr_handle.close()
    return process


def _stop_process(process: subprocess.Popen | None, timeout: float = 5) -> None:
    if process is None or process.poll() is not None:
        return
    process.terminate()
    try:
        process.wait(timeout=timeout)
    except subprocess.TimeoutExpired:
        process.kill()
        try:
            process.wait(timeout=timeout)
        except subprocess.TimeoutExpired as error:
            raise ProbeBlocked("direct child did not exit after SIGKILL") from error


def _terminate_process_group(pgid: int, grace_seconds: float = 1.5) -> bool:
    """Terminate the private D-Bus group, escalating to KILL if needed.

    The session runner owns a fresh process group. GNOME Shell, GTK and HUD
    children inherit it, so this cleanup covers descendants too.
    """
    try:
        os.killpg(pgid, signal.SIGTERM)
    except ProcessLookupError:
        return True

    deadline = time.monotonic() + max(0.0, grace_seconds)
    while time.monotonic() < deadline:
        try:
            os.killpg(pgid, 0)
        except ProcessLookupError:
            return True
        time.sleep(0.05)

    try:
        os.killpg(pgid, signal.SIGKILL)
    except ProcessLookupError:
        return True

    deadline = time.monotonic() + 2.0
    while time.monotonic() < deadline:
        try:
            os.killpg(pgid, 0)
        except ProcessLookupError:
            return True
        time.sleep(0.05)
    return False


def _control(repo: pathlib.Path, driver_dir: pathlib.Path, *args: str) -> dict:
    result = run_checked(
        [
            sys.executable,
            str(repo / "scripts" / "wayland-probe" / "control.py"),
            "--driver-dir",
            str(driver_dir),
            "--timeout",
            "5",
            *args,
        ],
        timeout=8,
    )
    try:
        response = json.loads(result.stdout)
    except json.JSONDecodeError as error:
        raise ProbeBlocked("compositor driver returned malformed JSON") from error
    if not isinstance(response, dict):
        raise ProbeBlocked("compositor driver response is not an object")
    return response


def _rect(window: dict) -> tuple[int, int, int, int]:
    frame = window.get("frame")
    if not isinstance(frame, dict):
        raise ProbeBlocked("compositor returned a window without frame geometry")
    values = (frame.get("x"), frame.get("y"), frame.get("width"), frame.get("height"))
    if any(type(value) is not int for value in values):
        raise ProbeBlocked("compositor returned non-integer window geometry")
    x, y, width, height = values
    if width < 1 or height < 1:
        raise ProbeBlocked("compositor returned invalid window geometry")
    return x, y, width, height


def valid_png(path: pathlib.Path) -> bool:
    """Validate a real PNG/IHDR header without decoding captured pixels."""
    try:
        with path.open("rb") as handle:
            header = handle.read(33)
    except OSError:
        return False
    if len(header) != 33 or not header.startswith(b"\x89PNG\r\n\x1a\n"):
        return False
    if header[8:16] != b"\x00\x00\x00\rIHDR":
        return False
    if (zlib.crc32(header[12:29]) & 0xFFFFFFFF) != struct.unpack(">I", header[29:33])[0]:
        return False
    width, height = struct.unpack(">II", header[16:24])
    return 80 <= width <= 16384 and 40 <= height <= 16384


def _window_list(repo: pathlib.Path, driver_dir: pathlib.Path, pid: int) -> list[dict]:
    response = _control(repo, driver_dir, "windows", "--pid", str(pid))
    windows = response.get("windows")
    if response.get("ok") is not True or not isinstance(windows, list):
        raise ProbeBlocked("compositor window query failed")
    return [window for window in windows if isinstance(window, dict)]


def _wait_until(predicate, *, seconds: float, description: str, poll=0.15):
    deadline = time.monotonic() + seconds
    last_error = None
    while time.monotonic() < deadline:
        try:
            value = predicate()
            if value:
                return value
        except ProbeBlocked as error:
            last_error = error
        time.sleep(poll)
    if last_error is not None:
        raise ProbeBlocked(f"timed out waiting for {description}: {last_error}")
    return None


def _windows_for_pid(repo: pathlib.Path, driver_dir: pathlib.Path, pid: int, process: subprocess.Popen) -> list[dict]:
    if process.poll() is not None:
        raise ProbeBlocked(f"process exited while waiting for Wayland window (pid {pid})")
    return _window_list(repo, driver_dir, pid)


def _find_compact(windows: list[dict]) -> dict | None:
    candidates = []
    for window in windows:
        x, y, width, height = _rect(window)
        if 80 <= width <= 330 and 40 <= height <= 220:
            candidates.append((width * height, window))
    if not candidates:
        return None
    candidates.sort(key=lambda item: item[0])
    return candidates[0][1]


def _find_large(windows: list[dict]) -> dict | None:
    candidates = []
    for window in windows:
        _, _, width, height = _rect(window)
        if width >= 280 and height >= 240:
            candidates.append((width * height, window))
    if not candidates:
        return None
    candidates.sort(key=lambda item: item[0], reverse=True)
    return candidates[0][1]


def _detached_popup_closed(windows: list[dict], expected_capsule: dict, expected_app_id: str) -> dict | None:
    """Return the original compact HUD only after its detached popover is gone."""
    if len(windows) != 1 or _find_large(windows) is not None:
        return None
    compact = _find_compact(windows)
    if compact is None or compact.get("appId") != expected_app_id:
        return None
    if _rect(compact) != _rect(expected_capsule):
        return None
    return compact


def _click(repo: pathlib.Path, driver_dir: pathlib.Path, x: int, y: int) -> None:
    response = _control(repo, driver_dir, "click", "--x", str(x), "--y", str(y))
    if response.get("ok") is not True or response.get("event") != "button-release-queued":
        raise ProbeBlocked("Mutter did not acknowledge the synthetic pointer click")


def _capture(repo: pathlib.Path, driver_dir: pathlib.Path, rect: tuple[int, int, int, int], name: str, stage: tuple[int, int]) -> None:
    x, y, width, height = rect
    stage_width, stage_height = stage
    left = max(0, x - 24)
    top = max(0, y - 24)
    right = min(stage_width, x + width + 24)
    bottom = min(stage_height, y + height + 24)
    if right - left < 80 or bottom - top < 40:
        raise ProbeBlocked("HUD capture region is too small")
    response = _control(
        repo,
        driver_dir,
        "capture",
        "--x",
        str(left),
        "--y",
        str(top),
        "--width",
        str(right - left),
        "--height",
        str(bottom - top),
        "--name",
        name,
    )
    if response.get("ok") is not True or response.get("name") != name:
        raise ProbeBlocked(f"Mutter failed to capture {name}")


def _receipt(path: pathlib.Path) -> int:
    try:
        value = json.loads(path.read_text(encoding="utf-8"))
    except FileNotFoundError:
        return 0
    except (OSError, json.JSONDecodeError) as error:
        raise ProbeBlocked("invalid background click receipt") from error
    if not isinstance(value, dict) or value.get("app_id") != "org.iapro.NexWaylandClickTarget":
        raise ProbeBlocked("background click receipt has the wrong application identity")
    count = value.get("click_count")
    if type(count) is not int or count < 0:
        raise ProbeBlocked("background click receipt has invalid count")
    return count


def _wait_receipt(path: pathlib.Path, expected: int, seconds: float = 3) -> bool:
    deadline = time.monotonic() + seconds
    while time.monotonic() < deadline:
        if _receipt(path) >= expected:
            return True
        time.sleep(0.05)
    return False


def _click_frame_point(frame: dict) -> tuple[int, int]:
    x, y, width, height = _rect(frame)
    return x + min(4, width // 4), y + min(4, height // 4)


def _inside(repo: pathlib.Path, hud: pathlib.Path, cycles: int, private: pathlib.Path) -> dict:
    home = private / "home"
    data_home = home / ".local" / "share"
    extension_dir = data_home / "gnome-shell" / "extensions" / EXTENSION_UUID
    extension_source = repo / "scripts" / "wayland-probe"
    driver_dir = private / "driver"
    receipt = driver_dir / "click-receipt.json"
    extension_dir.mkdir(parents=True, mode=0o700)
    driver_dir.mkdir(mode=0o700)
    for name in ("extension.js", "metadata.json"):
        source = extension_source / name
        if not source.is_file():
            raise ProbeBlocked(f"Wayland extension file is missing: {name}")
        shutil.copyfile(source, extension_dir / name)

    env = os.environ.copy()
    env.update(
        {
            "HOME": str(home),
            "XDG_CONFIG_HOME": str(home / ".config"),
            "XDG_DATA_HOME": str(data_home),
            "XDG_CACHE_HOME": str(home / ".cache"),
            "XDG_STATE_HOME": str(home / ".local" / "state"),
            "XDG_RUNTIME_DIR": str(private / "run"),
            "XDG_SESSION_TYPE": "wayland",
            "XDG_CURRENT_DESKTOP": "GNOME",
            "GDK_BACKEND": "wayland",
            "WAYLAND_DISPLAY": SHELL_DISPLAY,
            "NEXUS_WAYLAND_PROBE_DIR": str(driver_dir),
            "NEXUS_WAYLAND_RECEIPT": str(receipt),
            "NEXUS_REAL_HOME": str(home),
            "NEXUS_DATA_DIR": str(home / "nexus-data"),
            "NEXUS_CONFIG_DIR": str(home / "nexus-config"),
            "NEXUS_STATE_DIR": str(home / "nexus-state"),
            "NEXUS_HUD_MODE": "persistent",
            "NEXUS_HUD_SPAWN": "0",
            "LIBGL_ALWAYS_SOFTWARE": "1",
            "NEXUS_TEST_PRIVATE": "1",
        }
    )
    (home / ".config").mkdir(parents=True, mode=0o700, exist_ok=True)
    (home / ".cache").mkdir(parents=True, mode=0o700, exist_ok=True)
    (home / ".local" / "state").mkdir(parents=True, mode=0o700, exist_ok=True)
    (home / "nexus-data").mkdir(mode=0o700, exist_ok=True)
    (home / "nexus-config").mkdir(mode=0o700, exist_ok=True)
    (home / "nexus-state").mkdir(mode=0o700, exist_ok=True)

    shell = target = hud_process = None
    shell_log = private / "gnome-shell.log"
    target_out = private / "click-target.stdout.log"
    target_err = private / "click-target.stderr.log"
    hud_out = private / "hud.stdout.log"
    hud_err = private / "hud.stderr.log"
    presentation = "unobserved"
    completed = 0
    hud_app_id = "NOT_OBSERVED"
    click_through_points = []
    try:
        run_checked(
            [
                "gsettings",
                "set",
                "org.gnome.shell",
                "enabled-extensions",
                f"['{EXTENSION_UUID}']",
            ],
            timeout=10,
            env=env,
        )
        shell = _proc_start(
            [
                "gnome-shell",
                "--wayland",
                "--no-x11",
                "--headless",
                "--virtual-monitor",
                f"{MONITOR_WIDTH}x{MONITOR_HEIGHT}",
                "--wayland-display",
                SHELL_DISPLAY,
            ],
            env,
            private / "gnome-shell.stdout.log",
            shell_log,
        )
        socket = pathlib.Path(env["XDG_RUNTIME_DIR"]) / SHELL_DISPLAY
        deadline = time.monotonic() + 40
        while not socket.exists() and time.monotonic() < deadline:
            if shell.poll() is not None:
                raise ProbeBlocked("private GNOME Shell exited before creating Wayland socket")
            time.sleep(0.2)
        if not socket.exists():
            raise ProbeBlocked("private GNOME Shell did not create its Wayland socket")

        ping = _wait_until(
            lambda: _control(repo, driver_dir, "ping"),
            seconds=20,
            description="GNOME extension readiness",
        )
        if not ping or ping.get("ok") is not True:
            raise ProbeBlocked("GNOME Wayland probe extension did not become ready")
        stage = ping.get("stage")
        if not isinstance(stage, dict) or (stage.get("width"), stage.get("height")) != (MONITOR_WIDTH, MONITOR_HEIGHT):
            raise ProbeBlocked("private compositor dimensions do not match the requested virtual monitor")

        client_env = env.copy()
        client_env["WAYLAND_DISPLAY"] = SHELL_DISPLAY
        client_env["GDK_BACKEND"] = "wayland"
        target = _proc_start(
            [sys.executable, str(extension_source / "click_target.py")],
            client_env,
            target_out,
            target_err,
        )
        target_windows = _wait_until(
            lambda: _windows_for_pid(repo, driver_dir, target.pid, target),
            seconds=15,
            description="background GTK4 click target",
        )
        if not target_windows:
            raise ProbeBlocked("background GTK4 click target has no Wayland window")
        if not any(window.get("appId") == "org.iapro.NexWaylandClickTarget" for window in target_windows):
            raise ProbeBlocked("background click target app_id did not match")

        # Calibrate Mutter virtual input and the background receipt before the
        # HUD is present, so a later missing receipt is attributable to the
        # overlay/input region rather than to the driver.
        _click(repo, driver_dir, MONITOR_WIDTH // 2, MONITOR_HEIGHT // 2)
        if not _wait_receipt(receipt, 1):
            raise ProbeBlocked("background client did not receive calibration click")

        hud_env = client_env.copy()
        hud_process = _proc_start([str(hud)], hud_env, hud_out, hud_err)
        compact = _wait_until(
            lambda: _find_compact(_windows_for_pid(repo, driver_dir, hud_process.pid, hud_process)),
            seconds=30,
            description="compact HUD window geometry",
        )
        if compact is None:
            raise ProbeBlocked("compact HUD window did not appear on Wayland")
        stable = 0
        last_rect = None
        for _ in range(30):
            windows = _windows_for_pid(repo, driver_dir, hud_process.pid, hud_process)
            compact = _find_compact(windows)
            if compact is None:
                stable = 0
            else:
                current = _rect(compact)
                stable = stable + 1 if current == last_rect else 0
                last_rect = current
                if stable >= 3:
                    break
            time.sleep(0.2)
        if stable < 3 or compact is None:
            raise ProbeBlocked("compact HUD geometry did not settle")
        capsule = compact
        hud_app_id = capsule.get("appId")
        if not isinstance(hud_app_id, str) or not hud_app_id:
            raise ProbeBlocked("Mutter did not expose the HUD Wayland app_id")
        if hud_app_id != EXPECTED_HUD_APP_ID:
            raise ProbeNoGo(f"HUD Wayland app_id mismatch: {hud_app_id}")

        x, y, width, height = _rect(capsule)
        corner_x, corner_y = _click_frame_point(capsule)
        if not (0 <= corner_x < MONITOR_WIDTH and 0 <= corner_y < MONITOR_HEIGHT):
            raise ProbeBlocked("HUD transparent-corner sample is outside the virtual monitor")
        _click(repo, driver_dir, corner_x, corner_y)
        if not _wait_receipt(receipt, 2):
            raise ProbeNoGo("Wayland transparent-corner click did not reach the background client")
        click_through_points.append({"x": corner_x, "y": corner_y, "receipt_count": 2})

        compact_rect = _rect(capsule)
        _capture(repo, driver_dir, compact_rect, "HUD_BEFORE.png", stage=(MONITOR_WIDTH, MONITOR_HEIGHT))

        for cycle in range(1, cycles + 1):
            cx = x + (width * 68 // 100)
            cy = y + height - 27
            _click(repo, driver_dir, cx, cy)
            opened = _wait_until(
                lambda: _find_large(_windows_for_pid(repo, driver_dir, hud_process.pid, hud_process)),
                seconds=6,
                description=f"HUD popup open cycle {cycle}",
            )
            if opened is None:
                raise ProbeNoGo(f"HUD popup did not open on cycle {cycle}")
            current_windows = _window_list(repo, driver_dir, hud_process.pid)
            if len(current_windows) > 1:
                presentation = "detached_popover"
                popup = _find_large(current_windows)
                if popup is None:
                    raise ProbeNoGo(f"detached popup geometry missing on cycle {cycle}")
            else:
                presentation = "legacy_single_window"
                popup = opened
            if cycle == 1:
                _capture(repo, driver_dir, _rect(popup), "HUD_EXPANDED.png", stage=(MONITOR_WIDTH, MONITOR_HEIGHT))

            px, py, popup_width, popup_height = _rect(popup)
            if presentation == "detached_popover":
                close_x = px + popup_width - 36
                close_y = py + 36
            else:
                close_x = px + (popup_width * 68 // 100)
                close_y = py + popup_height - 27
            _click(repo, driver_dir, close_x, close_y)
            if presentation == "detached_popover":
                collapsed = _wait_until(
                    lambda: _detached_popup_closed(
                        _windows_for_pid(repo, driver_dir, hud_process.pid, hud_process),
                        capsule,
                        hud_app_id,
                    ),
                    seconds=6,
                    description=f"HUD detached popover close cycle {cycle}",
                )
            else:
                collapsed = _wait_until(
                    lambda: _find_compact(_windows_for_pid(repo, driver_dir, hud_process.pid, hud_process)),
                    seconds=6,
                    description=f"HUD popup close cycle {cycle}",
                )
            if collapsed is None:
                raise ProbeNoGo(f"HUD popup did not close on cycle {cycle}")
            completed = cycle
            capsule = collapsed
            x, y, width, height = _rect(capsule)

        return {
            "verdict": "PASS_FUNCTIONAL_PENDING_VISUAL",
            "reason": "Wayland geometry and click cycles completed; manual visual review pending",
            "presentation": presentation,
            "cycles_completed": completed,
            "hud_app_id": hud_app_id,
            "click_through_receipt": "PASS_FUNCTIONAL_PENDING_VISUAL",
            "click_through_points": click_through_points,
        }
    except ProbeNoGo as error:
        return {
            "verdict": "NO_GO",
            "reason": str(error),
            "presentation": presentation,
            "cycles_completed": completed,
            "hud_app_id": hud_app_id,
            "click_through_receipt": "FAIL" if "click did not reach" in str(error) else "NOT_TESTED",
            "click_through_points": click_through_points,
        }
    except ProbeBlocked as error:
        return {
            "verdict": "BLOCKED",
            "reason": str(error),
            "presentation": presentation,
            "cycles_completed": completed,
            "hud_app_id": hud_app_id,
            "click_through_receipt": "NOT_TESTED" if not click_through_points else "PASS_FUNCTIONAL_PENDING_VISUAL",
            "click_through_points": click_through_points,
        }
    finally:
        _stop_process(hud_process)
        _stop_process(target)
        _stop_process(shell)


def _write_report(out: pathlib.Path, report: dict) -> None:
    destination = out / "HUD_NATIVE_RESULTS.json"
    temp = out / ".HUD_NATIVE_RESULTS.json.tmp"
    with temp.open("x", encoding="utf-8") as handle:
        os.chmod(temp, 0o600)
        json.dump(report, handle, indent=2)
        handle.write("\n")
        handle.flush()
        os.fsync(handle.fileno())
    try:
        # link() creates the destination atomically and fails if any path entry
        # already exists, including a file created after our initial checks.
        os.link(temp, destination, follow_symlinks=False)
    except OSError:
        temp.unlink(missing_ok=True)
        raise ProbeBlocked("refusing to overwrite existing native evidence")
    temp.unlink()


def _prepare_evidence_directory(path: pathlib.Path) -> pathlib.Path:
    requested = path.expanduser()
    if not requested.is_absolute():
        requested = pathlib.Path.cwd() / requested
    if requested.is_symlink():
        raise ProbeBlocked("evidence directory must be a real directory")
    requested.mkdir(parents=True, exist_ok=True, mode=0o700)
    if requested.is_symlink():
        raise ProbeBlocked("evidence directory must be a real directory")
    out = requested.resolve(strict=True)
    if not out.is_dir():
        raise ProbeBlocked("evidence directory must be a real directory")
    info = out.stat()
    if info.st_uid != os.getuid():
        raise ProbeBlocked("evidence directory must be owned by this user")
    if info.st_mode & 0o077:
        raise ProbeBlocked("evidence directory must have mode 0700")
    return out


def _copy_capture(private: pathlib.Path, out: pathlib.Path, name: str) -> None:
    source = private / "driver" / name
    if not source.is_file() or source.stat().st_size < 400 or not valid_png(source):
        raise ProbeBlocked(f"missing or invalid Wayland screenshot: {name}")
    destination = out / name
    with source.open("rb") as src, destination.open("xb") as dst:
        shutil.copyfileobj(src, dst)
        dst.flush()
        os.fsync(dst.fileno())
    os.chmod(destination, 0o600)


def _remove_private(private: pathlib.Path) -> None:
    findmnt = shutil.which("findmnt")
    if findmnt is not None:
        for _ in range(50):
            result = subprocess.run(
                [findmnt, "-rn", "-o", "TARGET"],
                capture_output=True,
                text=True,
                check=False,
                timeout=5,
            )
            if result.returncode == 0 and not any(
                line.startswith(str(private) + os.sep) or line == str(private)
                for line in result.stdout.splitlines()
            ):
                shutil.rmtree(private, ignore_errors=False)
                return
            time.sleep(0.2)
        raise ProbeBlocked(f"private probe profile retained because mounts are still active: {private}")
    shutil.rmtree(private, ignore_errors=False)


def _cleanup_private(private: pathlib.Path | None, report: dict) -> None:
    if private is None:
        return
    try:
        _remove_private(private)
    except (OSError, subprocess.SubprocessError, ProbeBlocked) as error:
        report["verdict"] = "BLOCKED"
        report["reason"] = f"private probe cleanup failed: {type(error).__name__}: {error}"


def _run_session(repo: pathlib.Path, hud: pathlib.Path, cycles: int, private: pathlib.Path) -> dict:
    context = private / "context.json"
    with context.open("x", encoding="utf-8") as handle:
        os.chmod(context, 0o600)
        json.dump({"repo": str(repo), "hud": str(hud), "cycles": cycles, "private": str(private)}, handle)
    env = {
        "PATH": "/usr/bin:/bin",
        "HOME": str(private / "home"),
        "USER": os.environ.get("USER", "nexus-probe"),
        "LOGNAME": os.environ.get("LOGNAME", "nexus-probe"),
        "LANG": "C.UTF-8",
        "XDG_CONFIG_HOME": str(private / "home" / ".config"),
        "XDG_DATA_HOME": str(private / "home" / ".local" / "share"),
        "XDG_CACHE_HOME": str(private / "home" / ".cache"),
        "XDG_STATE_HOME": str(private / "home" / ".local" / "state"),
        "XDG_RUNTIME_DIR": str(private / "run"),
        INTERNAL_PROBE_ENV: "1",
    }
    try:
        session = subprocess.Popen(
            ["dbus-run-session", "--", sys.executable, str(pathlib.Path(__file__).resolve()), "--inside", str(context)],
            env=env,
            stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            text=True,
            start_new_session=True,
        )
    except OSError as error:
        raise ProbeBlocked("private GNOME/D-Bus session could not be started") from error
    try:
        stdout, stderr = session.communicate(timeout=240)
    except subprocess.TimeoutExpired as error:
        _terminate_process_group(session.pid, grace_seconds=1.5)
        try:
            session.communicate(timeout=5)
        except subprocess.TimeoutExpired:
            _terminate_process_group(session.pid, grace_seconds=0)
            try:
                session.communicate(timeout=5)
            except subprocess.TimeoutExpired as final_error:
                raise ProbeBlocked("private D-Bus process group could not be reaped after SIGKILL") from final_error
        raise ProbeBlocked("private Wayland probe exceeded 240 seconds") from error
    finally:
        if not _terminate_process_group(session.pid):
            raise ProbeBlocked("private D-Bus process group did not terminate cleanly")
    payload = parse_session_result(stdout, stderr)
    if session.returncode != 0 and payload.get("verdict") == "PASS_FUNCTIONAL_PENDING_VISUAL":
        raise ProbeBlocked("private GNOME session returned inconsistent exit status")
    return payload


def parse_session_result(stdout: str, stderr: str = "") -> dict:
    """Read the child's marked result while ignoring D-Bus service log lines."""
    result_lines = [
        line[len(SESSION_RESULT_PREFIX) :]
        for line in stdout.splitlines()
        if line.startswith(SESSION_RESULT_PREFIX)
    ]
    if len(result_lines) != 1:
        tail = (stderr or "").strip()[-500:]
        raise ProbeBlocked(
            f"private GNOME session returned {len(result_lines)} structured results; {tail}"
        )
    try:
        payload = json.loads(result_lines[0])
    except json.JSONDecodeError as error:
        tail = (stderr or "").strip()[-500:]
        raise ProbeBlocked(f"private GNOME session returned malformed result {tail}") from error
    if not isinstance(payload, dict) or not isinstance(payload.get("verdict"), str):
        raise ProbeBlocked("private GNOME session result is not a verdict object")
    return payload


def _inside_main(context_file: pathlib.Path) -> int:
    try:
        context = json.loads(context_file.read_text(encoding="utf-8"))
        repo = pathlib.Path(context["repo"]).resolve(strict=True)
        hud = pathlib.Path(context["hud"]).resolve(strict=True)
        cycles = int(context["cycles"])
        private = pathlib.Path(context["private"]).resolve(strict=True)
        report = _inside(repo, hud, cycles, private)
    except (OSError, KeyError, TypeError, ValueError, json.JSONDecodeError, ProbeBlocked) as error:
        report = {
            "verdict": "BLOCKED",
            "reason": f"private Wayland setup failed: {type(error).__name__}: {error}",
            "presentation": "unobserved",
            "cycles_completed": 0,
            "click_through_receipt": "NOT_TESTED",
        }
    print(SESSION_RESULT_PREFIX + json.dumps(report, separators=(",", ":")))
    return 0 if report.get("verdict") == "PASS_FUNCTIONAL_PENDING_VISUAL" else 1


def main(argv: list[str] | None = None) -> int:
    values = list(sys.argv[1:] if argv is None else argv)
    if len(values) == 2 and values[0] == "--inside":
        if os.environ.get(INTERNAL_PROBE_ENV) != "1":
            print(
                SESSION_RESULT_PREFIX
                + json.dumps(
                    {
                        "verdict": "BLOCKED",
                        "reason": "--inside is an internal child entry point; use the outer runner",
                    },
                    separators=(",", ":"),
                )
            )
            return 1
        return _inside_main(pathlib.Path(values[1]))

    args = parse_args(values)
    repo = pathlib.Path(__file__).resolve().parent.parent
    hud = args.hud_binary.expanduser().resolve(strict=False)
    out = args.evidence_directory.expanduser()
    report = report_template(args.sha, args.cycles)
    private = None
    try:
        out = _prepare_evidence_directory(out)
        binary_sha = preflight(repo, hud, out, args.sha)
        report["binary_sha256"] = binary_sha
        private = pathlib.Path(tempfile.mkdtemp(prefix="nexus-wayland-native-"))
        os.chmod(private, 0o700)
        (private / "home").mkdir(mode=0o700)
        (private / "run").mkdir(mode=0o700)
        result = _run_session(repo, hud, args.cycles, private)
        if result.get("verdict") == "PASS_FUNCTIONAL_PENDING_VISUAL":
            for name in ("HUD_BEFORE.png", "HUD_EXPANDED.png"):
                _copy_capture(private, out, name)
        else:
            for name in ("HUD_BEFORE.png", "HUD_EXPANDED.png"):
                source = private / "driver" / name
                if source.is_file() and source.stat().st_size >= 400 and valid_png(source):
                    _copy_capture(private, out, name)
        for key in (
            "verdict",
            "reason",
            "presentation",
            "cycles_completed",
            "click_through_receipt",
            "click_through_points",
            "hud_app_id",
        ):
            if key in result:
                report[key] = result[key]
        if sha256_file(hud) != binary_sha:
            report["verdict"] = "BLOCKED"
            report["reason"] = "HUD binary changed during native test"
        if report["verdict"] == "PASS_FUNCTIONAL_PENDING_VISUAL" and report["cycles_completed"] != args.cycles:
            report["verdict"] = "BLOCKED"
            report["reason"] = "functional report cycle count does not match request"
    except ProbeNoGo as error:
        report["verdict"] = "NO_GO"
        report["reason"] = str(error)
    except ProbeBlocked as error:
        report["verdict"] = "BLOCKED"
        report["reason"] = str(error)
    except (OSError, ValueError, subprocess.SubprocessError) as error:
        report["verdict"] = "BLOCKED"
        report["reason"] = f"native Wayland probe could not complete: {type(error).__name__}"
    finally:
        _cleanup_private(private, report)
    try:
        _write_report(out, report)
    except (OSError, ProbeBlocked) as error:
        print(f"Wayland native evidence was not written: {error}", file=sys.stderr)
        return 1
    if report["verdict"] == "PASS_FUNCTIONAL_PENDING_VISUAL":
        print(
            "Wayland native probe: PASS_FUNCTIONAL_PENDING_VISUAL "
            f"({report['cycles_completed']}/{args.cycles} cycles; functional-only evidence; "
            "exact-SHA build attestation and manual visual review remain required)"
        )
    else:
        print(f"Wayland native probe: {report['verdict']} ({report['cycles_completed']}/{args.cycles} cycles)")
        print(report.get("reason", "no functional evidence"), file=sys.stderr)
        return 1
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
