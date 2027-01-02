"""Exibe a fila de execução sem executar comandos ou alterar o plano."""
from pathlib import Path
import re

PLAN = Path(__file__).resolve().parents[2] / "docs/superpowers/plans/2026-12-18-usage-manager.md"


def queue(markdown):
    rows = {}
    for line in markdown.splitlines():
        if not re.match(r"^\| \d\d \|", line):
            continue
        key, phase, title, deps, state, evidence = map(str.strip, line.strip("|").split("|"))
        if key in rows or state not in {"ABERTO", "EM_CURSO", "ACEITO", "EXTERNO", "EXTERNO/PARCIAL", "EXTERNO/NO_GO"}:
            raise ValueError(f"Linha inválida {key}")
        if (state == "ACEITO" or state.startswith("EXTERNO")) and evidence in {"", "–", "-"}:
            raise ValueError(f"Falta evidência em {key}")
        rows[key] = (title, set() if deps == "–" else set(deps.split(",")), state)
    if set(rows) != {f"{i:02}" for i in range(1, 30)}:
        raise ValueError("Esperados os 29 IDs originais")
    pending = set(rows)
    while pending:
        roots = {k for k in pending if rows[k][1] <= rows.keys() - pending}
        if not roots:
            raise ValueError(f"Ciclo ou referência inválida em {sorted(pending)}")
        pending -= roots
    done = {k for k, (_, _, state) in rows.items() if state == "ACEITO"}
    result = []
    for key, (title, deps, state) in rows.items():
        missing = sorted(deps - done)
        if state == "ACEITO" and missing:
            raise ValueError(f"Reabrir {key}, falta {missing}")
        if key == "29" or state == "ACEITO":
            continue
        if state == "ABERTO":
            state = "AGUARDA " + ",".join(missing) if missing else "PRONTA"
        result.append(f"{key} {state} · {title}")
    if not any(" PRONTA " in row or " EM_CURSO " in row for row in result):
        result.append("29 Revisar matriz e evidências finais")
    return [f"{len(done)}/29 aceites registrados"] + result


if __name__ == "__main__":
    print(*queue(PLAN.read_text(encoding="utf-8")), sep="\n")
