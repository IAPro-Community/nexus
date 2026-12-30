# NEX release closeout — 30/12/2026

**Veredito:** `NO-GO`; readiness permanece `BLOCKED`, NEX público desabilitado.  
**Candidato local avaliado:** `release/v1.0.0` / `2d384108d6e06afb7ffefdf6a8a3f843fdf3fcd6`.  
**Estado remoto:** o remoto ainda não contém os commits locais de correção/validação; não houve push, tag ou publicação.

## Avaliação atual

| Área | Resultado no SHA local | Efeito |
|---|---|---|
| P2 Presence | PASS: 100 ciclos, 204 toggles, lazy load/offline, zero erros | Evidência Web exata em `DEV/validation/nex-2/2d384108/p2-presence/` |
| P3 Guardian | PASS: 401/401 sem auth, 200/200 autenticado, Privacy Mode, revisão 1, freshness `FRESH`, zero erros | Evidência Web exata em `DEV/validation/nex-2/2d384108/p3-guardian/` |
| Build HUD Linux | PASS: build Web e build GTK3 amd64 com toolchain Go 1.26.12 | Digest registrado; o host não recebeu pacotes de sistema |
| Wayland real | PARTIAL: processo vivo 8 s; superfície Wayland configurada e commits enviados, sem erro de protocolo | Não prova renderização revisada, clique, popup, transparência ou click-through |
| Sonda Wayland headless | BLOCKED 0/20: cliente GTK de fundo não recebeu o clique de calibração antes de o HUD iniciar | Não é falha funcional observada no HUD; o harness não alcançou a execução do HUD |
| Soak 72 h | FAIL no SHA antigo `3c94036f`, após ~24 h: 15 writes interceptados | Não há endpoint nos artefatos para diagnóstico; nova soak será necessária no candidato congelado |
| CI atualizado | Configuração local inclui P2/P3 com artefatos únicos por SHA/run | Ainda sem run remoto para o SHA local |

O relatório detalhado e as evidências estão em [EVIDENCE.md](../2d384108/EVIDENCE.md). O estado histórico de 29/12 está preservado em `release-closeout-20261229/STATUS.md`.

## Gates ainda abertos

- A matriz nativa completa de NEX não passou. O smoke Wayland não cobre revisão visual, sombra, click-through, drag, popup, foco, oclusão, DPI nem hotplug.
- Linux X11 real, Windows e macOS não têm evidência do candidato local; QA físico do Site segue pendente.
- `RELEASE_READINESS.json` continua `BLOCKED` (4 `PASSED` + 7 `WAIVED_BY_OWNER`), `public_site_allowed=false` e `replace_hud_allowed=false`. Aprovação e `reference_commit` permanecem vinculados a SHA histórico, não a `2d384108`.
- A soak que falhou era de outro SHA e não pode ser reaproveitada. Ainda faltam congelar o candidato final e completar uma execução de 72 horas.
- Os testes P2/P3 foram executados localmente; o workflow que agora os executa precisa passar em CI no SHA publicado antes de valer como evidência remota.

## Alterações desta reavaliação

- O runner Wayland agora lê uma linha de resultado marcada e não confunde mensagens de serviços GNOME/D-Bus com o JSON do teste. O teste focado cobre ruído de stdout e rejeita resposta ausente/duplicada.
- O workflow de browser agora executa os E2Es P2/P3 em diretórios isolados por SHA/run e envia resumos, capturas e logs como artefato.
- Os resumos e capturas P2/P3 desta avaliação foram copiados para o repositório. Os estados de readiness não foram promovidos.
- As alterações locais preexistentes em `internal/nexus/sandbox_session.go` e `internal/nexus/sandbox_session_args_test.go` foram preservadas e ficaram fora dos commits desta avaliação.

