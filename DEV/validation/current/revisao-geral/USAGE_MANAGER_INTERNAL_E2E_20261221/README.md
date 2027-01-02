# Manager interno — evidência E2E local

Data: 2026-12-21. Branch: `release/v1.0.0`. Base `df5127cc` com alterações locais ainda não commitadas. Esta evidência corresponde à árvore local; não certifica um SHA publicado.

Comando: `cd web && node scripts/e2e-manager-reports.mjs`.

Resultado: PASS. O Chromium usou API real, banco SQLite descartável e conta sintética verificada. O fluxo cobriu atribuição, assinatura e vínculo, revisão concorrente, falha de gravação, recarga, histórico e CSV. A reconciliação de valores foi USD 12 → 0 → 12 → 12, sem duplicar para USD 24. A sessão Manager interna não emitiu cookie reutilizável, as rotas Workspace foram recusadas, e o navegador terminou sem violações Axe nem erros de console/rede.

Capturas sintéticas da visão executiva:

- `manager-pt-BR-desktop.png` e `manager-pt-BR-390x844.png`
- `manager-en-desktop.png` e `manager-en-390x844.png`
- `manager-es-desktop.png` e `manager-es-390x844.png`

As capturas não contêm contas reais. O teste do binário instalado e da interface real na rede local está registrado em `DEV/VERIFY.md`.
