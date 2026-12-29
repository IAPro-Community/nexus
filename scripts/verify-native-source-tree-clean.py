#!/usr/bin/env python3
"""Reject native HUD evidence runs from a dirty source checkout.

Untracked files under a strict in-repository evidence directory are allowed;
tracked changes and all other untracked files block the run.
"""
import argparse
import os
import pathlib
import subprocess
import sys


def is_within(path: pathlib.Path, parent: pathlib.Path) -> bool:
    try:
        path.relative_to(parent)
        return True
    except ValueError:
        return False


def dirty_paths(repo: pathlib.Path, evidence: pathlib.Path) -> list[str]:
    """Return dirty paths, excluding only untracked evidence output files."""
    repo = repo.resolve(strict=True)
    evidence = evidence.resolve(strict=False)
    top = subprocess.run(
        ["git", "-C", str(repo), "rev-parse", "--show-toplevel"],
        check=True,
        capture_output=True,
        text=True,
    ).stdout.strip()
    if pathlib.Path(top).resolve(strict=True) != repo:
        raise ValueError("--repo must be the Git worktree root")

    status = subprocess.run(
        [
            "git", "-C", str(repo), "status", "--porcelain=v1", "-z",
            "--untracked-files=all", "--no-renames",
        ],
        check=True,
        capture_output=True,
    ).stdout

    tracked = subprocess.run(
        ["git", "-C", str(repo), "ls-files", "-z", "--"],
        check=True,
        capture_output=True,
    ).stdout

    # The evidence exclusion is safe only for a strict child directory which
    # contains no tracked paths. A repository/source directory must never be
    # able to hide a newly added source file from this preflight.
    allow_evidence = evidence != repo and is_within(evidence, repo)
    if allow_evidence:
        for raw_path in tracked.split(b"\0"):
            if not raw_path:
                continue
            candidate = (repo / pathlib.Path(os.fsdecode(raw_path))).resolve(strict=False)
            if is_within(candidate, evidence):
                allow_evidence = False
                break
    dirty: list[str] = []
    for record in status.split(b"\0"):
        if not record:
            continue
        if len(record) < 4 or record[2:3] != b" ":
            dirty.append(os.fsdecode(record))
            continue
        state, raw_path = record[:2], record[3:]
        path = pathlib.Path(os.fsdecode(raw_path))
        candidate = (repo / path).resolve(strict=False)
        if state == b"??" and allow_evidence and is_within(candidate, evidence):
            continue
        dirty.append(os.fsdecode(raw_path))
    return dirty


def main() -> int:
    parser = argparse.ArgumentParser()
    parser.add_argument("--repo", type=pathlib.Path, required=True)
    parser.add_argument("--evidence-dir", type=pathlib.Path, required=True)
    args = parser.parse_args()
    try:
        paths = dirty_paths(args.repo, args.evidence_dir)
    except (OSError, ValueError, subprocess.CalledProcessError) as exc:
        print(f"Cannot verify native source checkout: {type(exc).__name__}", file=sys.stderr)
        return 2
    if paths:
        print("Native evidence blocked: source checkout is dirty.", file=sys.stderr)
        for path in paths:
            print(f"  {path}", file=sys.stderr)
        return 1
    print("Native source checkout is clean.")
    return 0


if __name__ == "__main__":
    sys.exit(main())
