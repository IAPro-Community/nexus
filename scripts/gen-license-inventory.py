#!/usr/bin/env python3
"""Generate a license inventory for the Go and Web dependency graphs.

This is a technical inventory, not legal advice. It reads the license file
shipped by each module already present in the build graph and classifies it by
well-known text markers. Anything it cannot classify, or any copyleft/unknown
license, is reported as REVIEW so a human decides before distribution.

Usage:
  python3 scripts/gen-license-inventory.py            # write docs/legal/*_LICENSES.md
  python3 scripts/gen-license-inventory.py --strict    # exit 1 when anything needs review
  python3 scripts/gen-license-inventory.py --print     # write to stdout only
"""

from __future__ import annotations

import json
import os
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
GO_OUT = ROOT / "docs/legal/GO_LICENSES.md"
WEB_OUT = ROOT / "docs/legal/WEB_LICENSES.md"

LICENSE_FILES = (
    "LICENSE",
    "LICENSE.md",
    "LICENSE.txt",
    "LICENCE",
    "LICENCE.md",
    "COPYING",
    "COPYING.md",
    "COPYING.txt",
    "LICENSE-APACHE",
    "LICENSE-MIT",
)

# Order matters: the first match wins. Copyleft is checked before the generic
# permissive patterns so a file that embeds both Apache and GPL text is not
# reported as permissive.
MARKERS = (
    ("AGPL-3.0", ("GNU AFFERO GENERAL PUBLIC LICENSE",)),
    ("GPL-3.0", ("GNU GENERAL PUBLIC LICENSE", "Version 3")),
    ("GPL-2.0", ("GNU GENERAL PUBLIC LICENSE", "Version 2")),
    ("LGPL-3.0", ("GNU LESSER GENERAL PUBLIC LICENSE", "Version 3")),
    ("LGPL-2.1", ("GNU LESSER GENERAL PUBLIC LICENSE", "Version 2.1")),
    ("SSPL-1.0", ("SERVER SIDE PUBLIC LICENSE",)),
    ("EUPL-1.2", ("EUROPEAN UNION PUBLIC LICENCE",)),
    ("MPL-2.0", ("MOZILLA PUBLIC LICENSE", "2.0")),
    ("Apache-2.0", ("Apache License", "Version 2.0")),
    ("ISC", ("Permission to use, copy, modify, and", "distribute this software", "with or without fee")),
    ("MIT", ("Permission is hereby granted, free of charge",)),
    ("BSD-3-Clause", ("Redistribution and use in source and binary forms", "Neither the name")),
    ("BSD-2-Clause", ("Redistribution and use in source and binary forms",)),
    ("Unlicense", ("This is free and unencumbered software released into the public domain",)),
    ("CC0-1.0", ("CC0 1.0 Universal",)),
    ("Zlib", ("This software is provided 'as-is'",)),
)

COPYLEFT = {"AGPL-3.0", "GPL-3.0", "GPL-2.0", "LGPL-3.0", "LGPL-2.1", "SSPL-1.0", "EUPL-1.2"}


def normalize(text: str) -> str:
    return re.sub(r"\s+", " ", text)


def classify(path: Path) -> tuple[str, str]:
    """Return (spdx-or-UNKNOWN, relative file name)."""
    try:
        raw = path.read_text(encoding="utf-8", errors="replace")
    except OSError as exc:  # unreadable license is not proof of anything
        return f"UNREADABLE ({exc.strerror})", path.name
    text = normalize(raw)
    lowered = text.lower()
    for spdx, needles in MARKERS:
        if all(n.lower() in lowered for n in needles):
            return spdx, path.name
    return "UNKNOWN", path.name


def find_license(directory: Path) -> tuple[str, str]:
    if not directory.is_absolute() or not directory.is_dir():
        return "MISSING SOURCE", ""
    for name in LICENSE_FILES:
        candidate = directory / name
        if candidate.is_file():
            return classify(candidate)
    # Some modules ship per-license files; report the set instead of guessing.
    extra = sorted(p.name for p in directory.glob("LICEN[SC]E*") if p.is_file())
    if extra:
        spdx, _ = classify(directory / extra[0])
        return spdx, ", ".join(extra)
    # Some modules (e.g. go-localereader v0.0.1) publish an explicit SPDX
    # declaration in their README only. Never infer from mentions in prose or
    # use a README to override a license file that could not be classified.
    readme = directory / "README.md"
    if readme.is_file():
        try:
            text = readme.read_text(encoding="utf-8")
        except (OSError, UnicodeError):
            return "UNREADABLE", readme.name
        sections = re.findall(
            r"^#{1,6}[ \t]+License[ \t]*$([^#]*?)(?=^#{1,6}[ \t]|\Z)",
            text, re.MULTILINE,
        )
        if len(sections) == 1 and sections[0].strip() == "MIT":
            return "MIT", "README.md (declaração explícita)"
    return "MISSING LICENSE FILE", ""


def go_modules() -> list[dict]:
    def run(args: list[str], **env: str) -> list[str]:
        completed = subprocess.run(
            args, cwd=ROOT, env={**os.environ, "GOWORK": "off", **env}, capture_output=True, text=True, check=False
        )
        if completed.returncode != 0:
            sys.stderr.write(completed.stderr)
            raise SystemExit(f"{' '.join(args)} failed")
        return [line for line in completed.stdout.splitlines() if line]

    main = run(["go", "list", "-m"])[0].strip()
    # Read the module root after Go has loaded each target's packages.
    # A graph listed before download may contain empty module directories.
    seen: dict[tuple[str, str], str] = {}
    for target in ("linux", "darwin", "windows"):
        for line in run(
            [
                "go", "list", "-deps", "-f",
                "{{if .Module}}{{.Module.Path}}\t{{.Module.Version}}\t{{.Module.Dir}}{{end}}",
                "./...",
            ], GOOS=target, GOARCH="amd64", CGO_ENABLED="1"
        ):
            path, version, directory = line.split("\t", 2)
            if path != main:
                seen[(path, version)] = directory
    modules = []
    for (path, version), directory in sorted(seen.items()):
        spdx, source = find_license(Path(directory))
        modules.append(
            {
                "path": path,
                "version": version,
                "license": spdx,
                "source": source,
                "review": spdx in COPYLEFT
                or spdx.startswith(("MISSING", "UNREAD", "UNKNOWN")),
            }
        )
    return modules


def web_packages() -> list[dict]:
    node_modules = ROOT / "web/node_modules"
    result: list[dict] = []
    if not node_modules.is_dir():
        return [
            {
                "path": "web/node_modules",
                "version": "",
                "license": "NOT INSTALLED",
                "source": "",
                "review": True,
            }
        ]
    package = json.loads((ROOT / "web/package.json").read_text(encoding="utf-8"))
    direct = {**package.get("dependencies", {}), **package.get("optionalDependencies", {})}
    seen: set[Path] = set()
    for manifest in sorted(node_modules.rglob("package.json")):
        if "node_modules/.bin" in manifest.as_posix():
            continue
        if manifest in seen:
            continue
        seen.add(manifest)
        parts = manifest.parent.relative_to(node_modules).parts
        # A package root is `node_modules/<name>`, `node_modules/@scope/<name>`,
        # or the same pair nested under another package. Manifests shipped inside
        # a package (benchmarks/, fixtures/, test/) are not installed dependencies.
        top_level = len(parts) == 1 or (len(parts) == 2 and parts[0].startswith("@"))
        nested = len(parts) >= 2 and parts[-2] == "node_modules"
        nested_scoped = (
            len(parts) >= 3 and parts[-3] == "node_modules" and parts[-2].startswith("@")
        )
        if not (top_level or nested or nested_scoped):
            continue
        try:
            data = json.loads(manifest.read_text(encoding="utf-8"))
        except (OSError, ValueError):
            continue
        name = str(data.get("name") or "")
        directory_name = (
            parts[-2] + "/" + parts[-1] if len(parts) >= 2 and parts[-2].startswith("@") else parts[-1]
        )
        # A direct npm alias has a different install path from its published name.
        alias = f"npm:{name}@{data.get('version', '')}"
        if not name or (name != directory_name and not (
            top_level and direct.get(directory_name) == alias
        )):
            continue
        raw = data.get("license")
        if isinstance(raw, dict):
            raw = raw.get("type")
        if not raw:
            licenses = data.get("licenses")
            if isinstance(licenses, list):
                raw = ", ".join(
                    str(item.get("type", item)) if isinstance(item, dict) else str(item)
                    for item in licenses
                )
            elif isinstance(licenses, dict):
                raw = licenses.get("type")
        spdx = str(raw or "UNKNOWN").strip() or "UNKNOWN"
        upper = spdx.upper()
        review = (
            upper in {"UNKNOWN", "UNLICENSED", "NONE", ""}
            or any(token in upper for token in COPYLEFT)
            or "SEE LICENSE IN" in upper
        )
        result.append(
            {
                "path": name,
                "version": str(data.get("version") or ""),
                "license": spdx,
                "source": "package.json",
                "review": review,
            }
        )
    return result


def render(title: str, rows: list[dict], note: str) -> str:
    flagged = [row for row in rows if row["review"]]
    out = [
        f"# {title}",
        "",
        "> Gerado por `scripts/gen-license-inventory.py`. Inventário técnico, **não**",
        "> parecer jurídico. `REVIEW` significa licença copyleft, ausente, ilegível ou",
        "> não reconhecida: exige decisão humana antes de distribuir.",
        "",
        note,
        "",
        f"- Componentes: {len(rows)}",
        f"- Precisam de revisão: {len(flagged)}",
        "",
        "| Componente | Versão | Licença | Arquivo | Estado |",
        "| --- | --- | --- | --- | --- |",
    ]
    for row in rows:
        state = "REVIEW" if row["review"] else "OK"
        out.append(
            f"| `{row['path']}` | `{row['version']}` | {row['license']} | {row['source']} | {state} |"
        )
    out.append("")
    return "\n".join(out)


def main(argv: list[str]) -> int:
    strict = "--strict" in argv
    to_stdout = "--print" in argv
    go_rows = go_modules()
    web_rows = web_packages()
    go_doc = render(
        "Licenças do grafo Go",
        go_rows,
        "Escopo: módulos efetivamente usados nos builds linux/amd64, darwin/arm64 e windows/amd64 (`go list -deps ./...`), sem o módulo principal. "
        "A fonte é o arquivo de licença ou a seção License explícita do README publicado pelo módulo.",
    )
    web_doc = render(
        "Licenças do grafo Web",
        web_rows,
        "Escopo: dependências declaradas em `web/package.json` presentes em `web/node_modules`. "
        "Pacotes não instalados aparecem como `NOT INSTALLED` e exigem `bun install` para revisão.",
    )
    flagged = sum(1 for row in go_rows + web_rows if row["review"])
    if to_stdout:
        print(go_doc)
        print(web_doc)
        print(
            f"Go: {len(go_rows)} componentes, {sum(1 for r in go_rows if r['review'])} para revisão",
            file=sys.stderr,
        )
        print(
            f"Web: {len(web_rows)} componentes, {sum(1 for r in web_rows if r['review'])} para revisão",
            file=sys.stderr,
        )
    else:
        GO_OUT.write_text(go_doc, encoding="utf-8")
        WEB_OUT.write_text(web_doc, encoding="utf-8")
        print(f"Go: {len(go_rows)} componentes, {sum(1 for r in go_rows if r['review'])} para revisão")
        print(f"Web: {len(web_rows)} componentes, {sum(1 for r in web_rows if r['review'])} para revisão")
        print(f"Documentos: {GO_OUT.relative_to(ROOT)}, {WEB_OUT.relative_to(ROOT)}")
    return 1 if strict and flagged else 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv[1:]))