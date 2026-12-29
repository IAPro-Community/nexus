#!/usr/bin/env python3
"""Private temp-file client for the GNOME Wayland compositor probe extension.

This protocol deliberately does not create release evidence or report a
functional PASS. A separate, runtime-validated runner must observe geometry,
HUD state changes, and the click-target receipt before creating evidence.
"""
import argparse
import json
import os
import pathlib
import re
import secrets
import sys
import time


def make_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--driver-dir", required=True, type=pathlib.Path)
    parser.add_argument("--timeout", type=float, default=10.0)
    sub = parser.add_subparsers(dest="op", required=True)
    sub.add_parser("ping")
    windows = sub.add_parser("windows")
    windows.add_argument("--pid", type=int)
    click = sub.add_parser("click")
    click.add_argument("--x", required=True, type=float)
    click.add_argument("--y", required=True, type=float)
    capture = sub.add_parser("capture")
    capture.add_argument("--x", required=True, type=int)
    capture.add_argument("--y", required=True, type=int)
    capture.add_argument("--width", required=True, type=int)
    capture.add_argument("--height", required=True, type=int)
    capture.add_argument("--name", required=True)
    return parser


def request_for(args: argparse.Namespace, request_id: str) -> dict:
    request = {"id": request_id, "op": args.op}
    if args.op == "windows":
        if args.pid is not None:
            request["pid"] = args.pid
    elif args.op == "click":
        request.update({"x": args.x, "y": args.y})
    elif args.op == "capture":
        if not re.fullmatch(r"[A-Za-z0-9_.-]{1,96}\.png", args.name):
            raise ValueError("capture name must be a filename, not a path")
        request.update({
            "x": args.x,
            "y": args.y,
            "width": args.width,
            "height": args.height,
            "name": args.name,
        })
    return request


def run(args: argparse.Namespace) -> dict:
    if args.timeout <= 0 or args.timeout > 30:
        raise ValueError("timeout must be between 0 and 30 seconds")
    driver_dir = args.driver_dir.resolve(strict=True)
    if not driver_dir.is_dir():
        raise ValueError("driver directory must exist")
    info = driver_dir.stat()
    if os.name == "posix":
        if info.st_uid != os.getuid() or info.st_mode & 0o077:
            raise ValueError("driver directory must be owned by this user with mode 0700")

    request_path = driver_dir / "request.json"
    if request_path.exists() or request_path.is_symlink():
        raise ValueError("a probe request is already pending")
    request_id = secrets.token_hex(12)
    response_path = driver_dir / f"response-{request_id}.json"
    request = request_for(args, request_id)
    temporary_path = driver_dir / f".request-{request_id}.tmp"
    with temporary_path.open("x", encoding="utf-8") as handle:
        os.chmod(temporary_path, 0o600)
        json.dump(request, handle, separators=(",", ":"))
        handle.flush()
        os.fsync(handle.fileno())
    try:
        # A hard link publishes the complete fsynced request without allowing
        # concurrent clients to replace a request the extension has not read.
        os.link(temporary_path, request_path, follow_symlinks=False)
    except FileExistsError as error:
        temporary_path.unlink(missing_ok=True)
        raise ValueError("a probe request became pending concurrently") from error
    temporary_path.unlink()

    deadline = time.monotonic() + args.timeout
    while time.monotonic() < deadline:
        if response_path.is_file() and not response_path.is_symlink():
            response = json.loads(response_path.read_text(encoding="utf-8"))
            response_path.unlink()
            if response.get("id") != request_id:
                raise ValueError("response id mismatch")
            if response.get("ok") is not True:
                raise RuntimeError(response.get("error", "compositor probe rejected request"))
            return response
        time.sleep(0.05)
    raise TimeoutError("no compositor response; probe is BLOCKED")


def main() -> int:
    parser = make_parser()
    args = parser.parse_args()
    try:
        response = run(args)
    except (OSError, ValueError, RuntimeError, TimeoutError, json.JSONDecodeError) as error:
        print(f"Wayland probe BLOCKED: {type(error).__name__}: {error}", file=sys.stderr)
        return 1
    print(json.dumps(response, indent=2, sort_keys=True))
    return 0


if __name__ == "__main__":
    sys.exit(main())
