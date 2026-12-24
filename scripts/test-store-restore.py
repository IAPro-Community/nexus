#!/usr/bin/env python3
"""Offline REV-09 rehearsal with two Store.Open probes and disposable databases."""

from contextlib import closing
from hashlib import sha256
import json
import os
from pathlib import Path
import shutil
import sqlite3
import subprocess
import tarfile
import tempfile
from time import perf_counter

ROOT = Path(__file__).resolve().parents[1]
PUBLISHED = "7e110c64456309a8a8eb59259165fb8c45a1996c"  # v1.0.1
PROBE = """package main

import (
    "log"
    "os"

    "github.com/IAPro-Community/nexus/internal/nexus/store"
)

func main() {
    db, err := store.Open(os.Args[1])
    if err != nil { log.Fatal(err) }
    if err := db.Close(); err != nil { log.Fatal(err) }
}
"""
FIXTURE = """
PRAGMA foreign_keys=ON;
PRAGMA wal_autocheckpoint=0;
PRAGMA wal_checkpoint(TRUNCATE);
BEGIN;
INSERT INTO projects(id,name,slug,canonical_path,created_at,updated_at)
    VALUES ('a','Alpha','alpha','/synthetic/a',datetime('now'),datetime('now')),
           ('b','Beta','beta','/synthetic/b',datetime('now'),datetime('now'));
INSERT INTO work_plans(id,project_id,title,current_revision,created_at,updated_at,execution_owner)
    VALUES ('p','a','Plan',2,datetime('now'),datetime('now'),'MAESTRO');
INSERT INTO plan_revisions(id,plan_id,revision,snapshot_json,created_at)
    VALUES ('v1','p',1,'{"title":"Draft"}',datetime('now')),
           ('v2','p',2,'{"title":"Plan"}',datetime('now'));
INSERT INTO mission_runs(id,plan_id,project_id,state,payload_json,created_at,updated_at,execution_owner)
    VALUES ('r','p','a','BLOCKED_NEEDS_USER','{"id":"r","state":"BLOCKED_NEEDS_USER"}',
            datetime('now'),datetime('now'),'MAESTRO');
INSERT INTO mission_schedules(id,plan_id,project_id,mode,after_run_id,status,created_at,updated_at)
    VALUES ('s','p','a','AFTER_RUN','r','PENDING',datetime('now'),datetime('now'));
INSERT INTO flow_work_receipts(id,run_id,step_id,status,content_json,created_at,updated_at)
    VALUES ('e','r','first','VERIFIED','{"id":"e"}',datetime('now'),datetime('now'));
INSERT INTO cost_observations(id,project_id,mission_run_id,cost_microusd,observed_at)
    VALUES ('observed','a','r',3400,datetime('now')), ('unknown','b','',NULL,datetime('now')),
           ('free','b','',0,datetime('now'));
INSERT INTO external_claude_messages VALUES ('synthetic','msg','model',7,8,9,10,'2026-01-01T00:00:00Z');
INSERT INTO external_claude_offsets VALUES ('synthetic','file',123,'2026-01-01T00:00:00Z');
COMMIT;
"""
TABLES = (
    "projects", "work_plans", "plan_revisions", "mission_runs", "mission_schedules",
    "flow_work_receipts", "cost_observations", "mission_run_events", "runtime_generations",
    "external_claude_messages", "external_claude_offsets",
)


def require(ok, detail):
    if not ok:
        raise RuntimeError(detail)


def build(directory, commit):
    directory.mkdir()
    with tempfile.TemporaryFile() as stream:
        subprocess.run(["git", "archive", commit, "go.mod", "go.sum", "internal"],
                       cwd=ROOT, stdout=stream, check=True)
        stream.seek(0)
        with tarfile.open(fileobj=stream) as source:
            source.extractall(directory, filter="data")
    (directory / "probe.go").write_text(PROBE, encoding="utf-8")
    binary = directory / "probe"
    offline = dict(os.environ, GOPROXY="off", GONOPROXY="none", GOTOOLCHAIN="local",
                   GOWORK="off", GOTELEMETRY="off")
    subprocess.run(["go", "build", "-mod=readonly", "-o", binary, "probe.go"],
                   cwd=directory, check=True, env=offline)
    return binary


def open_store(binary, path, interrupt=False):
    result = subprocess.run([binary, path], cwd=path.parent, text=True, capture_output=True,
                            timeout=30, env={"HOME": str(path.parent), "NEXUS_LOCAL_USAGE": "off"})
    if interrupt:
        require(result.returncode != 0 and "REV09_STOP" in result.stderr,
                f"expected migration interruption, got {result}")
    else:
        require(result.returncode == 0, result.stderr)


def rows(db, table):
    return db.execute(f'SELECT * FROM "{table}" ORDER BY 1').fetchall()


def verify(path, version, expected):
    with closing(sqlite3.connect(path.as_uri() + "?mode=ro", uri=True)) as db:
        require(db.execute("PRAGMA integrity_check").fetchall() == [("ok",)], f"{path}: integrity")
        require(not db.execute("PRAGMA foreign_key_check").fetchall(), f"{path}: references")
        versions = [row[0] for row in db.execute("SELECT version FROM schema_migrations ORDER BY 1")]
        require(versions == list(range(1, version + 1)), f"{path}: migrations {versions}")
        for table, before in expected.items():
            after = [] if version >= 56 and table.startswith("external_claude_") else before
            require(rows(db, table) == after, f"{path}: changed rows in {table}")
        tables = {r[0] for r in db.execute("SELECT name FROM sqlite_master WHERE type='table'")}
        require(("workspace_chat_runs" in tables) == (version > 44), f"{path}: chat schema")
        if version > 44:
            require(not rows(db, "workspace_chat_runs"), f"{path}: unexpected chat run")
        require(("local_usage_events" in tables) == (version >= 56), f"{path}: usage schema")
        reset_tables = {"reset_policy", "reset_snapshots", "reset_previews", "reset_attempts",
                        "reset_events", "reset_plans"}
        require(tables & reset_tables == (reset_tables if version >= 57 else set()),
                f"{path}: partial reset migration")
        if version >= 57:
            require(rows(db, "reset_policy") == [(1, 0, "{}")], f"{path}: reset defaults")
            for table in reset_tables - {"reset_policy"}:
                require(not rows(db, table), f"{path}: unexpected data in {table}")
        if version >= 56:
            require(rows(db, "local_usage_events") == [
                ("claude", "msg", "model", "", "", 7, 8, 9, 10, 1767225600)
            ], f"{path}: converted counters")


def digest(path):
    return sha256(path.read_bytes()).digest()


def restore(snapshot, frozen, destination, previous, expected):
    # Never downgrade a migrated file. Reopen a verified backup in a fresh directory.
    require(digest(snapshot) == frozen, "backup changed during migration")
    destination.parent.mkdir()
    shutil.copyfile(snapshot, destination)
    open_store(previous, destination)
    verify(destination, 44, expected)
    require(digest(snapshot) == frozen, "backup changed during restore")


def rehearse(root, previous, current):
    live, snapshot, candidate, fallback, restored = [
        root / name / "nexus.db" for name in ("source", "backup", "upgrade", "fallback", "restore")
    ]
    for path in (live, snapshot, candidate):
        path.parent.mkdir()
    open_store(previous, live)
    wal = live.with_name("nexus.db-wal")
    with closing(sqlite3.connect(live)) as db:
        db.executescript(FIXTURE)
        require(wal.stat().st_size > 32, "fixture missing committed WAL frames")
        original = digest(live), digest(wal)
        expected = {table: rows(db, table) for table in TABLES}
        start = perf_counter()
        with closing(sqlite3.connect(snapshot)) as backup:
            db.backup(backup)
        frozen = digest(snapshot)
        verify(snapshot, 44, expected)
        backed_up = perf_counter()

        # Interrupt the real migration *after* its DELETEs, before its transaction commits.
        shutil.copyfile(snapshot, candidate)
        with closing(sqlite3.connect(candidate)) as copy:
            copy.execute("""CREATE TRIGGER stop_56 BEFORE INSERT ON schema_migrations
                WHEN NEW.version=56 BEGIN SELECT RAISE(ABORT,'REV09_STOP'); END""")
        open_store(current, candidate, interrupt=True)
        verify(candidate, 55, expected)
        interrupted = perf_counter()
        restore(snapshot, frozen, fallback, previous, expected)
        rolled_back = perf_counter()

        with closing(sqlite3.connect(candidate)) as copy:
            copy.execute("DROP TRIGGER stop_56")
            copy.execute("""CREATE TRIGGER stop_57 BEFORE INSERT ON schema_migrations
                WHEN NEW.version=57 BEGIN SELECT RAISE(ABORT,'REV09_STOP'); END""")
        open_store(current, candidate, interrupt=True)
        verify(candidate, 56, expected)
        interrupted_again = perf_counter()
        with closing(sqlite3.connect(candidate)) as copy:
            copy.execute("DROP TRIGGER stop_57")
        open_store(current, candidate)
        verify(candidate, 57, expected)
        upgraded = perf_counter()

        restore(snapshot, frozen, restored, previous, expected)
        recovered = perf_counter()
        require((digest(live), digest(wal)) == original, "source changed")
        files = (live, snapshot, candidate, fallback, restored)
        return {
            "bytes": {p.parent.name: p.stat().st_size for p in files} | {"source_wal": wal.stat().st_size},
            "ms": {
                "backup": round(1000 * (backed_up - start), 2),
                "interrupt": round(1000 * (interrupted - backed_up), 2),
                "fallback": round(1000 * (rolled_back - interrupted), 2),
                "interrupt_57": round(1000 * (interrupted_again - rolled_back), 2),
                "retry": round(1000 * (upgraded - interrupted_again), 2),
                "restore": round(1000 * (recovered - upgraded), 2),
            },
            "rows_before_and_after_restore": {table: len(data) for table, data in expected.items()},
        }


if __name__ == "__main__":
    target = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip()
    with tempfile.TemporaryDirectory(prefix="nexus-restore-") as work:
        root = Path(work).resolve()
        results = rehearse(root, build(root / "old", PUBLISHED), build(root / "new", target))
        print(json.dumps({"published": PUBLISHED, "target": target, **results}, indent=2))
