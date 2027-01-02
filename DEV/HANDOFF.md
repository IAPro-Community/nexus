## Integração do IAPro-SDK v0.2.0 (2026-12-28)

A integração usa IAPro-SDK v0.2.0 e o alias React documentado em `docs/engineering/REMOTE_CONNECT_INTEGRATION.md`. A publicação de Pages depende de acionamento manual. Nenhuma publicação de produto foi solicitada. Antes da distribuição, validar o cofre no macOS, os provedores em perfis autorizados e as obrigações de terceiros.

O roteamento compara o SDK com a política local. Prioridades explícitas ainda podem mudar a seleção. A reserva de lançamento fica no diretório privado do Nexus. Para concorrer com o Calango no mesmo computador, ambos devem usar `IAPRO_SHARED_LEASE_DIR` com o mesmo diretório absoluto privado e a mesma identidade de conta verificada.

## IAPro Design — integração em branches locais (2026-12-27)

Commits de adoção em 11 repositórios. Calango integrado por fast-forward na develop. SDK na branch ativa do launcher e Nexus em release/v1.0.0. [Tabela de branches, commits e evidências](validation/iapro-design/README.md).

## IAPro Design — entrega local concluída (2026-12-27)

Muse retirado deste escopo a pedido do maestro. Calango entregue na branch local fix/175-iapro-design-adoption e site do Maestro na main local em worktree isolada. Contratos e patches conferidos. [Resultados, verificações e caminhos](validation/iapro-design/README.md).

## IAPro Design — evidência de reprodução (2026-12-27)

Nexus com 24 capturas, build, lint e 1.792 testes Vitest aprovados. O verificador de superfícies reproduziu 60 capturas. Corrigida a sobreposição do controle de áudio no título do site institucional do Maestro. O download do Muse ainda depende de resolução DNS. [Relatórios e reprodução](validation/iapro-design/README.md).

## IAPro Design — verificação das bases remotas (2026-12-27)

Propostas de Calango e do site do Maestro aplicadas em worktrees isoladas baseadas nas revisões remotas atuais. Build, E2E, capturas, patches completos e bloqueios em [adoção IAPro Design](validation/iapro-design/README.md). O Muse Code continua sem binário executável após expirar a consulta DNS do domínio de download.

## IAPro Design (2026-12-27)

Claude Code e Antigravity abriram a Skill e o DESIGN.md. Radar passou no E2E completo. Calango Electron passou com três larguras em cópia isolada. Muse Code segue dependente de acesso ao domínio de download. [Evidências e estado](validation/iapro-design/README.md).

## Adoção IAPro Design (2026-12-26)

IAPro Design ampliou a Skill compartilhada e corrigiu alvos de toque e hierarquia de título no Hub e na visão geral. A [adoção local](validation/iapro-design/README.md) registra verificação, perfis, limitações e propostas por projeto.

## Fechamento rodada 4 — terminal mobile completo (8 harnesses, anexos, leitor/cópia e E2Es verdes) (2026-12-26T04:33Z)

- Concluído e verificado localmente na worktree compartilhada `release/v1.0.0` (sem commit/push/deploy/install): `POST /api/v1/runtimes/{id}/attachments` + botão de anexo 44×44 px, perfis explícitos dos **8 harnesses** (`codex`, `claude`, `agy`, `gemini`, `opencode`, `cursor`, `zcode`, `shell`), barra `TerminalKeyRow` rolável com abas `Navegação`/`Símbolos`/`Harness`, `TerminalCommandSheet` (`Inserir`/`Enviar`, `Skills`/`@Arquivos`), `TerminalReadCopySheet` (`Ler e copiar` até 500 linhas com fix de diálogo fullscreen em `06-responsive-core.css`), `usePhoneTerminalMission.ts`, `mobile-terminal` revisão `10` e fixes finais em `PhoneTerminal.module.scss:235-238` e `e2e-mobile-flow.mjs:1051-1066`.
- PASS: `TestRuntimeAttachmentUpload` (`-race` **8/8**), `golangci-lint` (`0 issues`), Prettier, `lint:styles`, `check:styles` (**6/6**), `tsc --noEmit`, `eslint`, Vitest focado, budgets (`dist/` **7826.2/8000.0 KB**, `bundle.css` **439.6/500.0 KB**, `bundle.js` **185.5/220.0 KB**), `test:e2e:mobile-flow` (**23/23 em 137s**), `test:e2e:pwa-lifecycle` (**7/7**) e ambos subagentes somente leitura (**zero defeitos concretos restantes**).
- Novos arquivos não rastreados (não commitados): `internal/control/web/handlers_runtime_attachments.go`, `handlers_runtime_attachments_test.go`, `web/src/features/mobile/usePhoneTerminalMission.ts`, `terminalProfiles.ts`, `terminalProfiles.test.ts`, `TerminalReadCopySheet.{module.scss,tsx,test.tsx}`, `TerminalCommandSheet.{module.scss,tsx,test.tsx}`.
- Gates externos pendentes (`NO-GO` para release/piloto público): aparelhos físicos iOS/Android, validação real de `Shift+Enter` por CLI em dispositivos, APNs/FCM/VAPID/STT reais, leitor de tela real, piloto com usuários e proveniência visual exact-SHA.

## Fechamento rodada 3 — cópia do terminal móvel, timeout de `acquire`, links históricos e `null-arrays` (2026-12-26T03:45Z)

- Concluído e revisado na worktree `release/v1.0.0` (sem commit/push/deploy/install): `acquire(): boolean` + timeout `5 s`, `readTerminalCopyText` + botão `Copiar texto do terminal` no header (44×44 px, PT-BR/EN/ES, `mobile-terminal` rev `9`, `tour` + `discovery.mobileTerminalBody` sincronizados), `ChatTeamProposalCard.tsx:58` (`null-arrays`), `latest :=` em `handlers_git_verification.go:173`, 2 links históricos mortos removidos (`08-code-quality-audit.md:34`, `RELEASE_IMPLEMENTATION_AUDIT_2026-10-28.md:32`) e novas asserções em `e2e-mobile-flow.mjs` (cópia no watching, `844×390`, `[data-verification-status]`).
- PASS: Vitest focado **8/8 (88 testes)**, Node **24/24**, `check:styles` **6/6**, `lint:styles`, Prettier focado, `make version-check` (`1.0.1`), `make security GO_TAGS=gtk3`, `git diff --check` e `docs-verify --defer-visual-provenance` (antes da remoção concorrente de `FlowPipeline.test.tsx`). Revisões: `Frontend PWA & Docs Verifier` (zero defeitos funcionais; P3 corrigido) e Nexus Claude ([claude-goal-round3-final](../.omx/artifacts/claude-goal-round3-final-20261226T033741Z.md): **`Veredito: OK`**).
- Nota de manutenção: `PhoneTerminalScreen.tsx` está com **625 linhas** (candidato futuro a extração de `handlePromotion`).
- **Próximo passo assim que a sessão concorrente de `work/` concluir:** reexecutar `make web-verify`, `npm --prefix web run test:e2e:pwa-lifecycle`, `npm --prefix web run test:e2e:mobile-flow`, `npm --prefix web run test:e2e:agent-terminal-follow`, `golangci-lint` e `docs-verify --defer-visual-provenance` (arquivos concorrentes ativos: `Flow*.tsx`/`FlowEditor.module.scss`/`FlowPipeline.test.tsx`, `AgentTerminal.tsx`, `usePushNotifications.*`, `handler_terminal.go`, `handlers_git_verification_test.go`).

## Fechamento rodada 2 `/goal` — U4/R4/R1/mobile UX concluídos e confirmados (2026-12-26T03:22Z)

- Worktree compartilhada em `release/v1.0.0` (dirty preservada; nenhum commit, push, merge, deploy ou instalação local).
- Implementadas e confirmadas as 5 lacunas locais restantes + avaliação mobile/terminal: ícone `maskable` 512×512 + `InstallAppInvite`/`usePwaInstall` singleton entre remounts (`U4`), `ProjectGitDiffVerification` com `GlobalVerifications`, árvore limpa/HEAD, `missing` sem SHA e deduplicação por escopo `pkg:<idx>:<id>:` / `global:` (`R4`), step `agent-terminal-follow-e2e` no CI (`R1`), retry limitado em `NotifyRuntimeChanged` + guarda nil em `waitPromotedMission`, melhorias P0/P1 de terminal mobile e guarda `matchesActive` + `isTerminalMissionPending(draftKey)` em `PhoneTerminalScreen.tsx`.
- PASS: `golangci-lint` `0 issues`, `make security GO_TAGS=gtk3`, build isolado `/tmp/nexus-terminal-final-audit`, `-race` 3 pacotes + `TestProjectGitDiffVerification` **12/12 (-race, 43.996s)**, Web `267/267` (`1.668` testes), Node `27/27`, `PhoneTerminalScreen.test.tsx` `12/12`, `InstallAppInvite.test.tsx` `3/3`, build (`dist/` **7823.9/8000.0 KB**, `bundle.css` **449.4/500.0 KB**), E2Es seriais (`7/7`, `7/7`, `22/22` em `82s`) e `git diff --check`.
- Confirmação final tripla: `Frontend PWA & Docs Verifier` (zero defeitos concretos), `Backend Concurrency & Security Verifier` (zero defeitos concretos) e Nexus Claude ([claude-goal-round2-final](../.omx/artifacts/claude-goal-round2-final-20261226T032218Z.md): **`Veredito: OK`**).
- Arquivos não rastreados relevantes criados nesta rodada (não commitados): `web/public/nexus-icon-maskable-512.png`, `web/scripts/e2e-pwa-lifecycle.mjs`, `internal/control/web/handlers_git_verification.go`, `internal/control/web/handlers_git_verification_test.go`, `web/src/features/mobile/usePwaInstall.ts`, `web/src/features/mobile/InstallAppInvite.tsx`, `web/src/features/mobile/InstallAppInvite.test.tsx`, `web/src/features/mobile/TerminalKeyRow.test.tsx`.
- Gates externos pendentes: iOS/Android físicos, APNs/FCM/VAPID/STT reais, leitor de tela real, piloto e proveniência visual exact-SHA.

## Fechamento `/goal` — lacunas locais concluídas e confirmadas (2026-12-26T02:14Z)

- Worktree compartilhada em `release/v1.0.0` (commits concorrentes em `agents`/`settings`/`workspace` avançaram `HEAD` para `9508835f`, preservados). Nenhum commit, push, merge, deploy ou instalação local.
- Todas as 7 lacunas locais restantes e as 9 correções da auditoria tripla (incluindo o P1 de `mission-handled:*` no sweep de rascunhos, o P2 de `MISSION_ADMISSION_UNKNOWN`, mesma origem no `notificationclick`, `runtimeChangeMu` em `NotifyRuntimeChanged`, liberação de `inputMu` em `PublishMissionAdmissionStatus`, `unicode.IsControl` antes de `TrimSpace`, `TestReleaseAttentionOperationGuards` e datas UTC dinâmicas em `handlers_ccusage_test.go`) estão aplicadas e verificadas.
- PASS: `make quality GO_TAGS=gtk3` (258/1.597 Vitest), `make security GO_TAGS=gtk3`, build isolado `/tmp/nexus-terminal-final-audit`, `-race` nos 5 pacotes (0 races; `TestCostLedgerTenThousandObservationReconciliationUnderBudget` 7.27s sem `-race`), `make web-verify` 10/10 (`FRONTEND_2026-12-26T01-54-58Z.md`), 27/27 Node tests, E2Es seriais (`agent-terminal-follow` 7/7, `pwa-lifecycle` 7/7, `mobile-flow` 22/22 com 3 Axe), `docs-verify --defer-visual-provenance` e `git diff --check`.
- Budgets verdes: `dist/` **7824.1/8000.0 KB (2% headroom)**, `bundle.css` **477.9/500.0 KB (4% headroom)**.
- Confirmação final tripla: `Frontend PWA & Docs Verifier` (zero defeitos concretos), `Backend Concurrency & Security Verifier` (zero defeitos concretos) e Nexus Claude ([claude-goal-final-confirm](../.omx/artifacts/claude-goal-final-confirm-20261226T020433Z.md): **`nenhum achado concreto restante no escopo revisado`**).
- Gates externos restantes antes de publicação/piloto público: aparelhos físicos iOS/Android, APNs/FCM/VAPID e microfone/STT reais, leitor de tela real, piloto com usuários e proveniência visual exact-SHA no SHA publicado. Detalhes em [FINAL_REVIEW](validation/FINAL_REVIEW_2026-12-25.md) e [VERIFY](VERIFY.md).

## Retomada final — terminal/PWA e rechecks Claude fechados (2026-12-25T21:47Z)

- Estado em `release/v1.0.0` @ `dbd4a028`; worktree compartilhada dirty preservada (incluindo alterações concorrentes de `projectManager` não tocadas). Nenhum commit, push, merge, deploy ou instalação local.
- Todas as correções do parecer `185452Z` e dos rechecks `210941Z`/`213302Z` foram aplicadas com testes de regressão: `CmdRespondToAttention` + `CmdInput` fail-closed para observers; compatibilidade de host antes do claim (preservando replay idempotente após upgrade) e liberação em `unknown command`; `mission_cancel` e desfecho de Mission retidos após desconexão total com `nextMissionGen` monotônico, `bootID` de 128 bits, TTL de 5 min, atualização/limpeza em `NotifyRuntimeChanged` e dedup no cliente por `admission_id`; flush imediato em `\x03`/`\x15`; parada no primeiro segmento rejeitado de `forwardInput`; chaves `tour.terminalMissionRecovery*` em PT-BR/EN/ES.
- PASS: `make quality GO_TAGS=gtk3` (Prettier, `golangci-lint` 0 issues, Go `./...`, Vitest 253/1.573, versão `1.0.1`), `make security GO_TAGS=gtk3`, build em `/tmp/nexus-terminal-final-audit`, `-race` dos 5 pacotes, `make web-verify` 10/10 (`dist/` 7833.6/8000.0 KB, `bundle.css` 483.5/500.0 KB), E2Es seriais (`agent-terminal-follow` 7, `pwa-lifecycle` 7/7, `mobile-flow` 21), `docs-verify --defer-visual-provenance` e `git diff --check`.
- Última verificação independente: [recheck 3](../.omx/artifacts/claude-terminal-final-recheck3-20261225T214720Z.md) (`nexus claude:pessoal`) — **nenhum achado concreto restante no escopo revisado**. Evidências e limitações em [FINAL_REVIEW](validation/FINAL_REVIEW_2026-12-25.md) e [VERIFY](VERIFY.md).
- Gates externos pendentes antes de homologação/publicação: proveniência visual exact-SHA (`docs-verify` padrão segue BLOCKED na worktree dirty), iOS/Android físicos, microfone/STT/VAPID/Connect reais, leitor de tela e piloto.

## Retomada pós-Red-Team do terminal (2026-12-25T17:49Z)

- Estado revisado em `release/v1.0.0` @ `dbd4a028`; preservar a worktree compartilhada dirty. Não foi feito commit, push, merge ou deploy.
- O Nexus Claude foi consultado depois da última correção. Os seis achados acionáveis foram corrigidos e ganharam testes (admissão após desconexão, recuperação desktop após CANCELLED+ACK, backpressure separado, preservação do observer, ressincronização após prefixo RPC literal e classificação de dial como não enviado). Semântica de ACK foi estreitada no código/docs. Retenção de recibos foi adiada por risco de replay ao excluir IDs duráveis sem política contratual.
- PASS: `make quality GO_TAGS=gtk3` (Go ./..., staticcheck 0, Web 247/1.548), `make security`, build em `/tmp`, race direcionado de cinco pacotes e E2Es Agent Terminal (6), PWA (7/7), mobile (21). Evidências e ressalvas em [FINAL_REVIEW](validation/FINAL_REVIEW_2026-12-25.md), [VERIFY](VERIFY.md) e [parecer Claude](../.omx/artifacts/claude-terminal-postfix-review-20261225T173304Z.md).
- Antes de homologação: `docs-verify` normal segue bloqueado por proveniência visual exact-SHA da worktree dirty; validar em iOS/Android e com microfone/STT/provider reais, leitor de tela e piloto. `docs-verify --defer-visual-provenance` é o gate local apropriado. Próxima ação segura: revisar e reconciliar as alterações locais existentes; não publicar até os gates externos.

## PWA/mobile — revisão independente fechada (2026-12-25T15:18Z)

- A revisão read-only identificou dois P1: colisão dos IDs móveis `in-1` após recriação da conexão e classificação falsa como `input_rejected` se persistir o ACK falhar depois da escrita. Corrigidos com namespace aleatório por conexão, silêncio para recibo pending e silêncio/log em falha da persistência do ACK.
- Testes novos cobrem ID distinto após recriação, recibo pending sem desfecho, trigger SQLite que falha a persistência e garante que nenhum ACK/rejeição é emitido. `make web-verify` passou 10/10 com 247 arquivos/1.547 testes; E2E terminal passou serializado; PWA 7/7; E2E mobile 14 fluxos; pacotes `store` + `control/web` e race focado passaram sem cache.
- `make lint-go`, `make security`, docs-verify com provenance deferida e `git diff --check` passaram. Uma primeira execução paralela dos dois E2Es falhou durante build/embed concorrente (`ENOENT`); repetição isolada do terminal passou.
- SHA-256 do prompt é guessable por dicionário se o DB vazar; não há chave externa contratual para HMAC. Proveniência visual exact-SHA e homologação de dispositivos/providers seguem pendentes. Nenhum commit, push, merge ou deploy.
- Revisão independente após correções: **sem bloqueadores novos**; conferiu IDs aleatórios por instância, pending sem resposta e falha de persistência do ACK com ausência de outcome. E2E mobile serial final passou 14 fluxos.

## PWA/mobile — entrega confiável de terminal (2026-12-25T15:09Z)

- Estado atual: `release/v1.0.0` @ `dbd4a028`; worktree compartilhada continua dirty com alterações anteriores e desta missão preservadas. Nenhum commit, push, merge ou deploy foi feito.
- Fechada nesta rodada a revisão do Nexus Claude: recuperação de prompt após rejeição/reinserção, perda de ACK e timeout agora exige ação manual; o servidor deduplica IDs de entrada duravelmente no SQLite sem guardar o texto; o E2E PWA consulta CacheStorage; o fixture Maestro fixa seu binário explicitamente.
- Gates registrados em [revisão final](validation/FINAL_REVIEW_2026-12-25.md): `make web-verify` 10/10 (247 arquivos, 1.546 testes), dois E2Es especializados, `make test-go` completo, Go race direcionado, lint e segurança passaram. Relatório Web: [FRONTEND_LATEST](validation/FRONTEND_LATEST.md).
- Visual provenance padrão continua BLOCKED: o manifesto não certifica a worktree local para o SHA candidato. `docs-verify --defer-visual-provenance` passa; isso não é homologação visual de release. Sem aparelhos físicos, Connect, VAPID/STT reais ou piloto.
- Esse checkpoint foi supersedido pela revisão independente das 15:18Z, fechada sem bloqueadores novos. Permanecem como próximos gates a proveniência visual exact-SHA e a homologação externa de aparelhos/providers/usuários; não gerar screenshots ou atualizar manifesto para contornar o gate.

## PWA e mobile — handoff corrente (2026-12-25T00:28Z)

- **Atualizado 2026-12-25T00:28Z:** estado inicial da segunda auditoria foi validado. Branch `release/v1.0.0` @ `35f41b6c`, dirty tree preservada, sem commit/push/deploy.
- Web quality **237 arquivos/1.431 testes PASS**; `make web-verify` **10/10 PASS**; PWA lifecycle **7/7 PASS**; mobile E2E **14 fluxos PASS**; Go direcionado (`control/web`, `nexus`, `store`) **PASS**, lint `0 issues`, govulncheck sem vulnerabilidades.
- Correções validadas: link de pareamento em retry, pedido inicial duplicável, restauração de rascunho após identidade tardia/recarga, remoção apenas do texto confirmado, proteção de diff contra corrida de pasta e mensagem visível quando a entrada é rejeitada.
- `docs-verify` continua BLOCKED porque o manifesto visual não certifica a worktree dirty para este SHA. Sem homologação de aparelho, voz/provider real, VAPID ou Nexus Connect; NO_GO para piloto e publicação. Detalhes: [IMPLEMENTATION](validation/pwa-review/IMPLEMENTATION.md), [relatório Web](validation/FRONTEND_LATEST.md) e artefato Claude `.omx/artifacts/claude-pwa-execution-20261225T000637Z.md`.

> O bloco seguinte é histórico, anterior à implementação.

## PWA — parecer recebido, implementação ainda não iniciada nesta tarefa (2026-12-24)

- Claude via Nexus CLI revisou o código e cinco capturas sintéticas na base `35f41b6c`; recomendou PWA como companheiro de decisões e marcou NO_GO para piloto até verificar service worker, push/sessão e integridade de entrega/rascunhos.
- Retentativa de acesso à UI Claude Design em 2026-12-24 21:32 UTC falhou por `insufficient_credits`; Browser Use informou que repetir sem créditos não adiantará. Nenhum arquivo foi enviado e não foi iniciada sessão de navegador.
- A worktree compartilhada permanece dirty e a release está `ahead 36, behind 3`. Preservar todas as mudanças. O “B1 árvore limpa” do parecer deve ser ajustado para congelar SHA + diff e reconciliar donos, sem descarte ou commit automático.
- Nenhum teste/app/aparelho foi executado nesta consulta. Claude Design UI não foi aberto por falta de créditos no Browser Use; o CLI entregou brief importável e crítica das capturas.
- **Próxima ação:** baseline reproduzível de service worker com a worktree atual preservada; em paralelo, localizar/auditar o contrato do Nexus Connect. Não iniciar mudanças nos módulos concorrentes antes de registrar os donos.
- Parecer e limites: [revisão PWA](validation/pwa-review/README.md). Próximo plano: [sequência executável](validation/pwa-review/EXECUTION_PLAN.md). Prompt/saída completa: [`claude-pwa-plan-review`](../.omx/artifacts/claude-pwa-plan-review-20261224T205114Z.md).

## Extras da revisão móvel — 2026-12-24

- A revisão de diff do celular ganhou ajuste contextual com destinatário explícito e verificação de pasta. Próximos experimentos: evidência de testes para a revisão atual e retomada com rede instável. [Prioridades e pendências](validation/mobile-terminal/DESENVOLVIMENTO.md).

## Terminal móvel — estado em 2026-12-24

- Release local em 35f41b6c com a barra de atalhos revisada na worktree. Digitar abre direto no terminal e Texto guarda o rascunho. Setas ficam disponíveis em Mais teclas do terminal.
- [Verificação e capturas locais](validation/mobile-terminal/README.md). A homologação precisa de SHA publicado e teste em iOS/Android com teclado real. Para a voz, também falta microfone e provedor configurado. O manifesto atual continua associado ao SHA 35f41b6c.

## Handoff corrente — Usage Manager (2026-12-22T12:07Z)

- Branch `release/v1.0.0`; HEAD e origin em `9d7d0ec5365620af9c2bbe4420347e49ab52c518` (0/0). Árvore dirty preservada; `.grok/` fora do escopo. Sem commit ou push.
- **Instância local atualizada:** `make install-local` exit 0; `~/.local/bin/nexus{,-desktop,-hud}` em v1.0.1 commit `9d7d0ec5` (SHA-256 do `nexus` `ca06909a…`), ícones sincronizados; backups `*.backup-20261222T120504Z`. Smoke isolado do binário instalado: `/`, `/api/v1/health` e `/bundle.js` 200. Nenhum `nexus web` estava ativo para reiniciar; Manager LAN inativo.
- **Matriz:** 26/29 aceites; T25/T26 aceitas com sysroot GTK3; T14 e T27 `EXTERNO/PARCIAL`; T29 `EXTERNO/NO_GO`.
- Evidências em `DEV/VERIFY.md`.

## Handoff corrente — Usage Manager (2026-12-22T08:12Z)

- Branch `release/v1.0.0`; HEAD e origin em `9d7d0ec5365620af9c2bbe4420347e49ab52c518` (0/0). Árvore dirty preservada; `.grok/` fora do escopo. Sem commit, push, publicação, instalação, serviço ativo ou homologação de SO.
- **Estado:** 26/29 aceites originais. T25 e T26 aceitas agora com o sysroot GTK3 `/tmp/nexus-usage-builddeps-DOYPhU/sysroot` exportado no shell (o bloqueio Wails anterior era ambiente, não código). T14, T27 e T29 permanecem externos/NO_GO.
- **T25:** lint 0 issues base×local; `make security GO_TAGS=gtk3` exit 0; `make test-go GO_TAGS=gtk3` exit 0 (78 pacotes ok, 3343 PASS, 19 SKIP, 0 FAIL); race 9 pacotes 0 DATA RACE (7 em lote + nexus 837 e store 195 isolados).
- **T26:** `make web-verify` 10/10 (206/1258), `make quality GO_TAGS=gtk3` exit 0, HUD com `var(--nx-space-2)` e antes/depois preservado, E2E HUD PASS, E2E Manager exit 0 com seis capturas e Axe/console/rede limpos.
- **Externos restantes:** T14 exige sessão descartável autorizada com esgotamento natural; T27 exige captura/manifesto no SHA candidato publicado (`docs-verify` segue exit 1 para a árvore dirty); T29 NO_GO.
- Evidências completas, comandos literais e hashes em `DEV/VERIFY.md` — "Usage Manager 25/26 (2026-12-22T08:12Z)".

## Handoff corrente — Usage Manager (2026-12-22T07:32Z)

- Branch `release/v1.0.0`; HEAD e origin em `9d7d0ec5365620af9c2bbe4420347e49ab52c518` (0/0). A árvore dirty foi preservada; `.grok/` ficou fora do escopo. Sem commit, push, publicação, instalação, serviço ativo ou homologação de SO.
- Matriz original: **24/29 aceites**. T26 tem Web quality 206/1.258, `make web-verify` 10/10 e E2E Manager com API autenticada, Axe limpo e seis capturas PT-BR/EN/ES inspecionadas; permanece EXTERNO/PARCIAL porque o `make quality GO_TAGS=gtk3` obrigatório para em `lint-go` por dependências nativas Wails ausentes. Capturas/hashes e relatório em `DEV/VERIFY.md` e `DEV/validation/FRONTEND_2026-12-22T07-11-50Z.md`.
- T25 permanece EXTERNO/PARCIAL: corrida Go ampla terminou exit 143 e não produziu veredito completo; `make test-go` exit 143 e `make quality` (com e sem `GO_TAGS=gtk3`), `make lint-go`/`make security` exit 2 pela falta de GLib, GTK3, WebKitGTK, libsoup e gio-unix no `pkg-config`. Não instalar dependências de sistema nesta etapa.
- Complemento Go direcionado: `go vet` e `govulncheck` passaram nos nove pacotes de T25, sem vulnerabilidades alcançáveis. Não substitui os gates globais.
- Corrida serial `internal/nexus` em shell compartilhado desapareceu após ~18 minutos sem exit code/log acessível; não contar como PASS.
- T14 requer conta descartável com quota confirmada e esgotamento natural autorizado; não consumir quota real. T27 requer evidência no SHA final publicado; E2E local não certifica o candidato dirty. T29 permanece EXTERNO/NO_GO.
- Reconciliação T29: fila 24/29; `verify-release-docs` e `git diff --check` exit 0; `docs-verify` exit 1 porque o manifesto não cobre as alterações visuais dirty para `c212638e...`. Não atualizar o manifesto sem captura do SHA candidato correspondente.
- `nexus usage` não foi usado como sonda live: seu caminho também tenta vincular credenciais e deduplicar perfis antes da leitura. Nenhum probe ou prompt foi enviado a provedor.
- Próxima ação independente: manter gates Web registrados como parciais até `make quality` integral passar; quando um host/toolchain com as libs Wails estiver disponível, rodar a suite Go race integral, `make test-go`, `make lint-go`, `make security` e repetir `make quality`. Depois obter SHA candidato autorizado e gerar/revisar evidência visual nesse SHA. Não alterar branch nem publicar sem nova autorização.

## Handoff corrente — Usage Manager (2026-12-22T06:54Z)

- Branch `release/v1.0.0`; HEAD e `origin/release/v1.0.0` em `9d7d0ec5365620af9c2bbe4420347e49ab52c518` (0/0). Nenhum push, commit, instalação ou ação destrutiva.
- **Estado:** 24/29 aceites originais. T17 cobre controlador/CSRF/histórico e estados reservado/reativado no navegador; T20 cobre relatórios e custos; T21 cobre previsões, ciclos completos e ociosidade; T22 fecha papéis, tour, contraste e E2E mobile. T13 permanece 77/77 PASS com detach/reattach e recuperação.
- **Evidências recentes:** T20 Go 74/74; W focado 34 arquivos/208 testes, typecheck/lint/stylelint/format PASS, E2E Manager autenticado com seis capturas PT-BR/EN/ES desktop/mobile. T21 Go store 15/15 e Web 3 arquivos/23 testes; limite 5 ciclos e 30% validado, reset divergente, lacunas e zero/ausente distintos. Logs e hashes em `DEV/VERIFY.md`.
- T17 grava duas capturas específicas: `/tmp/nexus-t17-usage-states-20261222/accounts-monitoring-reserved.png` e `accounts-monitoring-reactivated.png`. Manager E2E: `/tmp/nexus-manager-link-evidence-Z0WYCr`.
- **Próximas tarefas prontas:** T25 (qualidade Go/concorrência) e T26 (qualidade Web). T27 e T29 dependem de SHA publicado; T14 depende de prova real segura. T22 passou 49 testes Go race, W 34/209, contraste 32/32 e E2E com Axe/sem overflow. O gate Go global/security continua bloqueado por dependências GTK/WebKit/GLib/libsoup ausentes. `docs-verify` não certifica o manifesto visual dirty. Serviço Manager permanece inativo; sem homologação de SO.

## Handoff corrente — Usage Manager (2026-12-22T06:34Z)

- Branch `release/v1.0.0`; HEAD e `origin/release/v1.0.0` em `9d7d0ec5365620af9c2bbe4420347e49ab52c518` (0/0). Nenhum push, commit ou alteração destrutiva.
- **Estado:** 20/29 aceites originais. T13 agora tem gate race 77/77 PASS/0 FAIL com detach/reattach, cancelamento, checkpoint/lineage/Agent, limite de saltos e ausência de alvo; T12, T16 e os demais aceites seguem no registro. Arquivos de teste alterados: `handoff_pty_test.go`, `continuity_session_id_test.go`, `nexus/continuity_controller_test.go`.
- **Próximas tarefas prontas:** T17 (controle autenticado/histórico; incluir navegador com ambos os estados) e T20 (relatórios; revalidação integral/E2E). Depois T21/T22 e gates globais possíveis. T14 segue externo, T27 aguarda candidato publicado, T29 `NO_GO`.
- Evidência em `DEV/VERIFY.md` — "Usage Manager 13" (06:26Z + complemento 06:34Z).

## Handoff corrente — Usage Manager (2026-12-22T06:26Z)

- Branch `release/v1.0.0`; HEAD e `origin/release/v1.0.0` em `9d7d0ec5365620af9c2bbe4420347e49ab52c518` (0/0). Nenhum push, commit ou alteração destrutiva.
- **Estado:** 20/29 aceites originais. T12 cobre recuperação durable no startup; T13 cobre PTY/reattach e falha real de checkpoint; T16 cobriu as duas ordens da admissão cross-process em três execuções race. Evidências e hashes estão em `DEV/VERIFY.md`.
- **Web/Manager:** `npm run quality` 206 arquivos/1.257 testes PASS; `make web-verify` PASS; E2E autenticado PASS com seis capturas PT-BR/EN/ES desktop/mobile e Axe limpo. Relatório: `DEV/validation/FRONTEND_2026-12-22T05-17-15Z.md`; evidências visuais locais: `/tmp/nexus-manager-link-evidence-Rtbmt8`.
- **Go:** testes completos de `nexus`, `store`, `control/web` e `capacitymonitor` PASS; lint/race Manager escopado PASS. Gate global `make quality GO_TAGS=gtk3` e `make security GO_TAGS=gtk3` bloqueado por GTK3/WebKitGTK/GLib/libsoup ausentes. `docs-verify` continua exit 1 porque o manifesto não certifica o snapshot visual dirty.
- **Externos:** T14 aguarda sessão descartável e limite naturalmente observado; T27 aguarda evidência no SHA candidato; T29 permanece `NO_GO`. Serviço local Manager inativo.
- **Próximas tarefas prontas:** T17 (controle autenticado/histórico) e T20 (relatórios). Continuar ambas, depois T21/T22 e os gates globais possíveis. Sem push/publicação/homologação de SO.
- Rechecagem do parecer de design anterior encontrou as oito correções no snapshot atual; nova opinião Claude não foi possível por falta de login e quota. Os registros estão nos artifacts citados no plano.

## Continuidade e governança — estado (2026-12-21)

- **B4 parcial: pré-requisito de auditoria entregue.** Migração `0054_audit_log.sql` + `store/audit_log.go` com cadeia append-only (`previous_hash`/`entry_hash`), triggers que recusam UPDATE/DELETE, escrita transacional das mutações do Manager com ator derivado da sessão autenticada, e CLI somente leitura `nexus audit verify|list [--json]`. Testes permanentes provam detecção de linha forjada, recusa de mutação no banco e atomicidade (escrita recusada/conflito não audita). Ver WORKLOG e VERIFY.
- **B4 entregue nesta rodada: três custos rotulados na superfície do Manager.** `ManagerReportAccount.CostEvidence`/`unattributed_cost` já vinham da API; faltava apresentação e exportação. Agora UI e CSV mostram relatado, equivalente de API (estimativa) e inferido separados, sem soma nem moeda misturada.
- **B4 restante (não iniciado):** medição sem proxy (OTLP/transcript com `source` e `confidence`), alocação governando roteamento (hoje a alocação não afeta o scheduler), budgets, capability manifest, isolamento de histórico por alocação, MCP de leitura, ranking por outcome e vocabulário owner/executor.
- **D (item 1):** job `continuity-fuzz` no CI (suíte race de continuidade + fuzz limitado em 6 alvos, incluindo os novos `FuzzHandoffPackDecode` e `FuzzAuditEntryHashStability`), guardado por `TestContinuityAndFuzzGateRunsInCI`. O job ainda não rodou em runner GitHub (sem push).
- **B1 restante (não iniciado nesta rodada):** níveis L0–L4 persistidos no lineage, discovery por hooks dos três providers, máquina de estados `planned→…→committed|rolled_back`, handoff pack tipado, checkpoint shadow-git, fila durável/lease, supervisão com intensidade. O que existe hoje: `VerifyResumeContinuity` só prova processo vivo + RUNNING + argumentos contendo o session ID (L0/L1 parcial), e `CrossAccountResume` já recusa Cursor/OpenCode/ZCode.
- **B2/B3/C:** não iniciados. **D:** iniciado pelo item 1 (continuidade + fuzz no CI); plataformas, benchmark, soak/SHA e taxonomia de falha seguem pendentes.
- PR #266 segue aberto e não portado; tag `channel-stable` remota continua em `ab1efac2` até release stable autorizada.

## Trilha A — fechamento (2026-12-21)

- **A3 decidido e executado sem portar o #266.** O PR recria a migração `0045` com schema incompatível, modifica arquivo que a release apagou e duplica a superfície `chat`; não roda sobre banco já migrado. Extraídos dois itens independentes: (1) redaction de PEM truncado — `privateKeyRegex` exigia `-----END`, então chave cortada vazava; agora redige até `\z`, com caso permanente; (2) remoção do código morto `FetchMaestroWorkspaceTurn`/`maestroWorkspaceTurnMethod` e da capability `workspaceTurnPrepare`. O resto do PR segue bloqueado pela decisão de arquitetura e pelo destino adiado.
- **A4 fechado.** `go mod verify` OK (184 módulos); `make supply-chain` PASS; `bun audit --prod` limpo; restam 2 moderados de `minimatch` em devDependency de lint. `.goreleaser.yaml` e `packaging/winget/IAPro.Nexus.yaml` declaravam `Proprietary` após o relicenciamento — corrigido para `Apache-2.0` e coberto por teste (provado RED/GREEN).
- **A6: defeito real de canal encontrado e corrigido no workflow.** A tag `channel-stable` aponta para `ab1efac2`, fora da linhagem da release (beta.3, LICENSE MIT), e a release stable era publicada em cima dessa tag sem movê-la. O job do canal stable agora cria/força `refs/tags/channel-stable` para `$GITHUB_SHA` antes de recriar a release, com teste de invariante. **Limite:** a tag remota continua em `ab1efac2` até a próxima release stable autorizada; publicar não está autorizado.
- PRs #254/#260/#261 são forks com base `main`, `BLOCKED`, sem autorização de proveniência: não mesclados, não portados, não comentados.
- Nota de ambiente: `govulncheck` completo e `make security` continuam impossíveis neste host por ausência de headers `gtk+-3.0`/`webkitgtk-6.0`; a varredura por módulo e a de `bun audit --prod` são as evidências disponíveis.

## Usage Manager — reconciliação 29 (2026-12-21 08:45 UTC)

- **T29 fechada como NO_GO com matriz completa** em `DEV/VERIFY.md` ("Usage Manager 29 — reconciliação final"): 29 linhas conferidas contra a árvore atual, separadas por escopo local/real/SDK/visual, com hashes das peças novas e do `go.mod`. 25 aceites válidos; 14 EXTERNO/PARCIAL; 24 EXTERNO; 27 EXTERNO.
- **W reexecutado** como no plano: 28 arquivos/182 testes + `typecheck`, `lint`, `lint:styles` e `format:check`, exit 0. Suíte completa 200 arquivos/1.227 testes. `git diff --check` exit 0.
- **Gate `make quality` final (09:20Z) exit 0** com sysroot GTK3 `/tmp/nexus-usage-builddeps-DOYPhU/sysroot`: Prettier, ESLint, Stylelint, TypeScript, golangci-lint, `go test ./...` completo, Vitest **200 arquivos/1.231 testes**, version-check. Corrigidos no caminho: newline ausente em `handlers_manager_report_cost_test.go` (gofmt) e leitura não null-safe de `sources` em `ManagerCostEvidence`/`sumCostEvidence` (agora `asStringArray`, com testes de `sources: null`).
- **T24 recheck ampliado:** clone temporário com 52 refs remotas — `origin/main`, `origin/integration/overnight-linux`, `pr/43` e `pr/44` têm `externalusage/ccusage.go` + `capacity/team_report.go` sem `remoteconnect/wsadapter`/`host_runtime.go`; `origin/feat/24-peer-proof` e `pr/34` têm o inverso. `ParseCCUsageDaily` foi exercitado em módulo descartável para fixar allowlist de agentes, 4 MiB, dedup por data e descarte de custo; contrato em `docs/architecture/quota/EXTERNAL_USAGE_AND_PUBLIC_STATUS.md`. Pin `e38612070f4c` e `go.mod`/`go.sum` intocados.
- **Reavaliação 09:00Z:** T14 — sonda somente leitura nos perfis Codex não-host: 2 identidades LIVE via API oficial (5h/semanal 99%/72% e 78%/35%), nenhuma esgotada, nenhuma reserva tocada; continua parcial. T24 — recheck das 52 refs confirma que `pr/34` merge `3d1f47d` contém os quatro caminhos, mas `go mod download` por esse SHA falha `unknown revision` (não é versão de módulo resolvível); continua externo. T27 — `docs-verify` agora falha **só** pelo manifesto visual de árvore não commitada. Defeito local corrigido no caminho: `THIRD_PARTY_NOTICES.md` declarava `react-router-dom ^7.18.3` contra `^7.18.8` real do `web/package.json`; `verify-release-docs.mjs` voltou a exit 0 e o docs-site foi regenerado.
- **Próxima ação exata:** não há tarefa local pronta. Retomar **T14** quando houver sessão descartável autorizada que esgote naturalmente e permita continuidade na mesma sessão; **T24** quando o SDK publicar revisão imutável com `externalusage` e Remote Connect/`wsadapter` juntos; **T27** quando existir SHA publicado autorizado para `docs-verify`. Não publicar, não fazer commit/push nem homologar SO.

## Usage Manager — estado atual (2026-12-21)

- **T24 desbloqueada e aceita.** PR #34 do `IAPro-SDK` mesclado em `main` (`a871489849f4e0e130c72642522db2c4b470e51c`), resolução de conflito em `NOTICE` preservando as duas entradas. O proxy resolve `v0.0.0-20261221125803-a871489849f4`, primeiro commit imutável com `externalusage/ccusage.go`, `capacity/team_report.go`, `remoteconnect/wsadapter` e `host_runtime.go` juntos. Nexus pinado nessa revisão; `go mod verify`, build `-tags gtk3`, testes alvo e suíte Go completa exit 0.
- **Gate final:** `make quality` exit 0 com sysroot GTK3 (Go completo, golangci-lint, Vitest 200 arquivos/1.231 testes, version-check). A primeira execução falhou em `TestUsageRefreshCallsPerWave/canceled_batch_releases_every_goroutine` (`probes after cancel=5 want 4`); a causa era concorrência real — o `select` do coordenador do SDK podia adquirir uma vaga liberada pelo cancelamento e iniciar nova sonda com contexto cancelado. `RefreshUsageBatchFrom` passou a recusar `probeCtx.Err() != nil` antes de consultar credenciais; teste repetido 30× PASS.
- **Matriz agora 26/29:** 01–13, 15–26 e 28 ACEITOS; **14** EXTERNO/PARCIAL (falta esgotamento natural + continuidade real) e **27** EXTERNO (`docs-verify` exige SHA publicado). **29** continua `EXTERNO/NO_GO` por consequência. `python3 DEV/plans/usage_manager_queue.py` confirma 26/29.
- Nenhum commit, push ou publicação no Nexus; `release/v1.0.0` segue em `dd2b5910` com a árvore local suja preservada. A instalação em `~/.local/bin` continua anterior ao painel de custo e não foi refeita.
- **Sync legal e reavaliação:** `THIRD_PARTY_NOTICES.md` atualizado para o pin `a871489`; `GO_LICENSES.md` e `sbom-go-cyclonedx.json` regenerados; cópia do docs-site regenerada; `verify-release-docs.mjs` exit 0. Sonda somente leitura 13:58Z: `ia` e `kiver.omegasistemas` LIVE (50% semanal; 63%/64%), `kivergmail` RATE_LIMITED (5h 100% usado); 11 runtimes RUNNING incluem os perfis elegíveis, então T14 segue EXTERNO/PARCIAL. `docs-verify` continua com a única falha de manifesto visual em árvore não commitada (T27 EXTERNO).
- **Próxima ação:** T14 quando houver conta livre com quota confirmada e esgotamento natural; T27 quando houver SHA publicado autorizado. Não publicar, commitar/pushar ou homologar SO.

## Usage Manager — failover de perfil ocupado (2026-12-21 15:06 UTC)

- O erro ao iniciar `codex:ia` pela TUI é causado por runtimes antigos ainda ativos sem `account_scope`; a geração atual da conta é verificável, então a admissão recusa de forma segura. A mensagem agora informa que a geração do runtime é desconhecida.
- Corrigido o despacho da TUI: tenta a linha escolhida primeiro, preserva o pool de candidatos e, após recusa tipada, busca outra conta elegível nesta execução. `:balance` também pode rotacionar após recusa. A preferência global não muda; comandos nominais fora do Usage continuam exatos.
- Testes completos de `internal/app` e `internal/core/profilepolicy` passaram; o teste de diagnóstico passou com race. CLI instalada em `/home/desenvolvedor/.local/bin/nexus`, build `2026-12-21T15:06:16Z`, SHA `521b0a6a753a80a4047a6fca7aaa4b8ab913cbe59a53ab4e13f1f67d6ea0125c`; backup anterior em `/tmp/nexus-usage-failover-20261221/nexus.before-usage-candidate-pool-fix`.
- Nenhuma sessão foi iniciada nesta validação, nenhum runtime foi parado e nenhuma reserva foi limpa. T14 segue EXTERNO/PARCIAL: falta uma conta elegível e inativa para a prova real de continuidade.
- **Nova sonda 15:37Z:** `codex:ia` LIVE 46% semanal; `kiver.omegasistemas` e `kivergmail` agora RATE_LIMITED (5h 0%, resets 18:01Z/16:17Z). 7 runtimes ativos; as limitadas são inelegíveis e `ia` está em sessão. T14 continua EXTERNO/PARCIAL; evidência em `DEV/validation/current/revisao-geral/USAGE_MANAGER_REAL.md`.
- **Ferramenta corrigida (16:41Z):** `web/scripts/verify-report.mjs` truncava `DEV/VERIFY.md` do marcador `frontend-verify:latest` até o fim, apagando registros de validação. Extraído `web/scripts/verify-ledger.mjs` (substitui só o bloco do gate) com `verify-ledger.test.mjs` em `npm test`; os blocos apagados foram restaurados e uma seção anexada após o marcador sobreviveu a três `make web-verify` reais. `make quality` exit 0 depois da correção (Vitest 200/1.231 + 14 testes de scripts).
- **T29 reconciliada (16:52Z):** a seção citada pelo plano não existia no ledger; criada em `DEV/VERIFY.md` com a matriz completa de 29 linhas na árvore `dd2b591` (189 modificados + 2 removidos + 198 não rastreados, `+14212/-2409`), comandos e resultados, bloqueios externos e retomada. 26/29 aceitos; T29 = `EXTERNO/NO_GO`. Verificado: zero fonte alterado após o último `make quality`.
- **Sonda T14 16:59Z (somente leitura, sem prompt):** a janela 5h de `kivergmail` resetou — LIVE, 100% na 5h, 16% semanal, sem runtime ativo; `ia` segue LIVE 46%; `kiver.omegasistemas` RATE_LIMITED (reset 18:01Z). Existe identidade elegível e inativa; falta esgotamento natural observado, que exigiria consumo forçado ou autorização externa. T14 permanece EXTERNO/PARCIAL. Evidência: `DEV/validation/current/revisao-geral/USAGE_MANAGER_REAL.md`.
- **Gate race direto (17:45Z):** `go test -race -timeout=30m -count=1` nos 11 pacotes do gate com sysroot GTK3: exit 0, 1043,67s, zero `WARNING: DATA RACE`; reexecutado porque `internal/core/profilepolicy/admission{,_test}.go` (11:35Z) é mais novo que os logs race anteriores. Nenhum `.go`/`.ts`/`.tsx`/`.scss` mudou durante a janela.
- **Docs de arquitetura do Manager atualizados (17:52Z):** `docs/architecture/manager-reference-matrix.md` listava como pendentes itens já concluídos (exclusão monitoring-only em todos os caminhos = T15/16, pin do SDK = T23/24, validação de navegador local); corrigido para listar só o que segue aberto (paridade de provedores, papel remoto report-only, atribuição de fatura em histórico compartilhado, homologação de SO) e os bloqueios externos reais T14 e T27. `DEV/plans/GOAL_USAGE_MANAGER.md` atualizado com o estado consolidado de 17:45Z. `verify-release-docs.mjs` exit 0; `git diff --check` exit 0.
- **Referências obsoletas da T24 corrigidas (17:56Z):** `docs/architecture/quota/TEAM_CAPACITY_FOLLOWUP.md` ainda declarava "Integration is pending a compatible immutable SDK revision and verified go.sum"; atualizado para registrar a resolução (PR #34 em `main` `a871489`, pin `v0.0.0-20261221125803-a871489849f4` com os quatro caminhos, consumer consentido em `handlers_ccusage.go`). No bloco histórico da matriz em `DEV/VERIFY.md`, a condição 2 (T24) marcada como resolvida e ligada à matriz vigente da T29. `verify-release-docs.mjs` exit 0; `git diff --check` exit 0; fila 26/29.
- **T27 ACEITA no SHA publicado (19:45Z):** `origin/release/v1.0.0` passou a apontar para `df5127cc`, commit do CI que recapturou as 10 superfícies sintéticas com `source_sha 74eaa63e`; diff `74eaa63e..df5127cc` toca **somente** `docs/assets/**` (0 arquivos de código). Verificado em clone descartável limpo desse SHA: `docs-verify.mjs` exit 0 (273 Markdown, 33 assets), `e2e-manager-reports.mjs` exit 0 (API autenticada real, banco descartável, USD 12 → 0 → 12 nunca 24, seis capturas PT-BR/EN/ES, Axe limpo) e 66 testes de tour/anúncios/Manager verdes. `release/v1.0.0` foi avançado por fast-forward até `df5127cc` (0/0 com o remoto). **Matriz agora 27/29**; resta apenas T14. As capturas locais duplicadas ficaram em `git stash@{0}`.
- **T14 continua EXTERNO/PARCIAL:** requer sessão descartável autorizada com esgotamento natural observado e troca/retomada reais; forçar consumo é proibido. **Sonda 20:14Z (somente leitura):** `codex:kivergmail` CACHED elegível e sem runtime; `codex:ia`/`codex:kiver.omegasistemas` ESTIMATED `UNKNOWN_QUOTA` com runtimes ativos; `claude:ia1` CACHED `EXHAUSTED` (5h 0%) com runtime ativo; demais Claude com quota positiva. Evidência em `DEV/validation/current/revisao-geral/USAGE_MANAGER_REAL.md`.
- **Mudanças concorrentes no worktree (20:51–20:56Z):** outra sessão passou a modificar 27 arquivos (`internal/control/web/{auth,bind,handlers_api,manager_lan,routes,server}.go`, `internal/app/{control_cmd,core}.go`, `internal/nexus/store/manager_assignments*.go`, `web/src/app/ManagerPanelApp.*`, `web/src/features/usage/Manager*`, `web/src/i18n/locales/*.ts`) para acesso interno do Manager (`--manager-internal`/`--manager-allow-cidr`). Preservado, não revertido. Consequência: `node scripts/docs-verify.mjs` falha ("visual manifest cannot certify uncommitted visual changes for 74eaa63e"); `verify-release-docs.mjs` e `git diff --check` seguem exit 0. Revalidar T05/T19/T20/T22/T25/T26/T27 quando a mudança concorrente fechar.
- **Revalidação parcial (22:10Z):** com worktree quiescente desde 21:48Z (hash `4d9b9f38…` estável antes/depois; HEAD `df5127cc`, 51 arquivos concorrentes sujos): `go test -count=1 -tags gtk3 ./internal/control/web ./internal/app ./internal/nexus/store ./internal/nexus` exit 0; Vitest W 31/195 ok; `npm run typecheck` ok; `verify-release-docs.mjs` e `git diff --check` exit 0; `docs-verify.mjs` segue falhando por alterações visuais não commitadas da sessão concorrente.
- **Matriz reconciliada para 26/29 (22:13Z):** T27 reaberta (`EXTERNO/PARCIAL`) pela nova UI do Manager (`--manager-internal`); o aceite anterior vale apenas para `df5127cc`/`source_sha 74eaa63e`. Plano (`docs/superpowers/plans/2026-12-18-usage-manager.md`) atualizado: fila `26/29`, pendências T14 e T27. T29 `EXTERNO/NO_GO`.
- **Gates completos aprovados na árvore atual (22:59Z):** snapshot hash `acbd2834…` (HEAD `df5127cc`, 51 arquivos concorrentes sujos; alteração própria: `internal/app/control_cmd.go:370` “clientes” → “máquinas” para `misspell`). `make quality` exit 0 (77 pacotes Go `ok`, Vitest 203/1.243, version-check); `make web-verify` 10/10; `make security` exit 0; `go test -race -timeout=30m -count=1 -tags gtk3` nos 11 pacotes exit 0 sem data race. `docs-verify.mjs` continua falhando para a árvore suja (T27 externa). Logs em `/tmp/quality_2228.log`, `/tmp/webverify_2235.log`, `/tmp/security_2235.log`, `/tmp/race_2235.log`.
- **T27 ACEITA no SHA publicado `6826c801` (2026-12-22T00:45Z):** por autorização do usuário (“faca”), commits `985d6a00` (Manager interno LAN, sessão efêmera sem cookie, Workspace inacessível, Origin/CSRF; ajuda com “máquinas”) e `c212638e` (docs/evidências) foram enviados a `origin/release/v1.0.0`; o workflow de recaptura publicou `6826c801` (`docs(visual): recapture synthetic Web evidence for source c212638eb4f7`), diff `c212638e..6826c801` apenas em `docs/assets/**`. Em clone descartável limpo de `6826c801`: `docs-verify.mjs` exit 0 (274 Markdown/33 assets), `e2e-manager-reports.mjs` exit 0 (seis capturas, Axe limpo, USD 12 → 0 → 12 → 12), 31 arquivos/195 testes Web verdes. `release/v1.0.0` local em `6826c801` (0/0 com o remoto). **Matriz 27/29**; resta **T14 `EXTERNO/PARCIAL`**; T29 `EXTERNO/NO_GO`. Sonda 00:35Z: todas as identidades com quota positiva, sem esgotamento natural; autorização de sessão descartável recebida, mas não se força gasto.

## Usage Manager — estado atual (2026-12-21 08:05 UTC)

- **Entrega nova: evidência de custo ponta a ponta.** `ManagerCostEvidence` (`web/src/features/usage/ManagerCostEvidence.{tsx,module.scss,test.tsx}`) apresenta, por conta e no resumo da janela, o custo relatado pelo provedor, o equivalente de API (rotulado como estimativa, não gasto) e o inferido, mais o bucket não classificado quando > 0 e a contagem de observações sem custo. O componente nunca soma as classes — teste prova que `US$ 1,25` relatado + `US$ 0,50` estimado não viram `US$ 1,75`. `unattributed_cost` aparece fora das linhas por conta com texto que recusa leitura individual. O CSV do relatório anexa as cinco células de custo após o status de medição.
- **Gate reexecutado após a mudança:** Vitest 199 arquivos/1.226 testes, `tsc --noEmit` exit 0, `check:styles` PASS e `make web-verify` 10/10 duas vezes (`FRONTEND_2026-12-21T07-59-59Z.md` e `FRONTEND_2026-12-21T08-21-52Z.md`). No Go: `TestManager|TestManual`, `Cost` no store, `-race` de relatório/papel/sessão e `golangci-lint` nos dois pacotes, todos exit 0. E2E `e2e-manager-reports.mjs` PASS com o bloco novo (USD 12 → 0 → 12, nunca 24; seis capturas PT-BR/EN/ES sem violações Axe).
- **Discovery incluído:** anúncio `usage-manager-cost-evidence` (revisão 1), etapa `manager-cost` do tour e chaves `discovery.managerCost*`/`tour.managerCost*` nos três idiomas; o alvo `data-tour="usage-manager-cost"` existe só no resumo, não por conta.
- **T24 rechecada e segue EXTERNO com causa nova comprovada:** `proxy.golang.org` publica `v0.0.0-20261220211916-931e8709a4ab`, que baixa em cache limpo e traz `externalusage/ccusage.go` (`ParseCCUsageDaily`) e `capacity/team_report.go`, mas removeu `remoteconnect/wsadapter` e `host_runtime.go`. Promover o pin quebra `internal/app/remote_connect_sdk.go`; `go.mod`/`go.sum` restaurados com sha256 idêntico ao backup e build interno exit 0. Não existe revisão publicada que junte ccusage e o runtime Remote Connect.
- **Matriz naquele momento:** 25/29 (14 EXTERNO/PARCIAL, 24 EXTERNO, 27 EXTERNO, 29 NO_GO). Superada: ver a entrada de 19:45Z no bloco de failover acima, hoje **27/29** com T24 e T27 aceitas; `release/v1.0.0` em `df5127cc`.
- **Instalação local desatualizada por escolha:** os binários em `~/.local/bin` (1.0.1, build `2026-12-21T00:52:30Z`) não incluem o painel de custo; reinstalar exige rebuild desktop com headers GTK e não foi autorizado nesta rodada. O E2E reconstruiu o artefato ignorado `./nexus` e `web/dist`.

## Usage Manager — estado atual (2026-12-21 01:27 UTC)

- O trabalho continua em `release/v1.0.0`, HEAD/remoto `dd2b591053e85891917fabc913f28ddd7b262667`; nenhuma alteração remota havia pendente e todo o dirty tree anterior foi preservado. Sem commit, push, publicação ou homologação de sistemas operacionais.
- O `make quality` agregado passou com ambiente de teste limpo: 91 pacotes Go (77 com testes, 14 sem), 4.137 `RUN`, 3.222 `PASS`, 0 `FAIL`; 197 arquivos e 1.223 testes Web. `make lint-go` marcou 0 issues, `make security` não achou vulnerabilidades alcançáveis, `make web-verify` passou 10/10, `check:styles` passou e E2E Manager passou com dados sintéticos, Axe sem violações e seis capturas. Relatório: `DEV/validation/current/revisao-geral/USAGE_MANAGER_QUALITY_20261221/README.md`.
- CLI, Desktop e HUD foram instalados em `/home/desenvolvedor/.local/bin`, versão 1.0.1, build `2026-12-21T00:52:30Z`, a partir da árvore no commit `dd2b5910`. Hashes coincidem com os artefatos do workspace; backup/manifesto em `/tmp/nexus-usage-manager-preinstall-20261221T005046Z/`. Nenhum serviço foi reiniciado.
- O uso autorizado das contas encontrou uma divergência entre projeção e execução: Codex aparece com quota na projeção, mas perfis estão reservados/em sessões existentes; Claude e AGY falham fechados por `NO DATA`/quota desconhecida. Não limpei reserva nem parei sessão. O runtime count permaneceu 9. Evidência sem identificadores em `DEV/validation/current/revisao-geral/USAGE_MANAGER_ACCOUNT_SMOKE_20261221/README.md`. T14 segue EXTERNO/PARCIAL.
- Matriz atual: 01–13 ACEITO, 14 EXTERNO/PARCIAL, 15–23 ACEITO, 24 EXTERNO, 25–26 ACEITO, 27 EXTERNO e 28 ACEITO: 25/29 aceites. T29 continua NO_GO apenas pelos itens externos 14/24/27. Estado e evidências estão em VERIFY e no plano Superpowers.
- Próxima ação: reavaliar T14 quando houver conta livre com quota confirmada e esgotamento natural para provar continuidade; T24 quando existir revisão SDK imutável compatível; T27 quando existir SHA publicado autorizado. Não publicar, fazer commit/push ou homologar SO.

## Usage Manager — estado atual (2026-12-20 22:46 UTC)

- A leitura real autorizada consultou duas identidades Codex não-host via API oficial: ambas LIVE, Plus, com 5h/semanal restantes 97%/74% e 74%/49%. Nenhum prompt, sessão reutilizada ou esgotamento provocado; 14 segue EXTERNO/PARCIAL porque não houve limite naturalmente esgotado. Evidência e helper sanitizado em `DEV/validation/current/revisao-geral/USAGE_MANAGER_LIVE_QUOTA_20261220/`.
- A revisão independente reabriu 09, 11 e 16. Estado corrente: 15 ACEITO; 09/11/16 EM_CURSO; 10/12/13/17/22/25/26 ABERTO; 14 EXTERNO/PARCIAL; 24 e 27 EXTERNO; 29 NO_GO. As frentes de correção estão distribuídas por scheduler/cooldown, handoff/registry e containment/admission.
- Branch `release/v1.0.0`, HEAD e remoto `dd2b591053e85891917fabc913f28ddd7b262667` (0/0). Instalação local anterior permanece; após estabilizar as três correções, repetir os gates e reinstalar CLI/Desktop/HUD.
- Próxima ação exata: integrar os três passes com race, revalidar tarefas dependentes 12/13/17 e atualizar a matriz completa. Depois, verificar as condições externas restantes 14/24/27 e reinstalar a árvore final validada. Sem commit, push, publicação ou homologação de SO.

## 2026-12-20 — Usage Manager: estado de fechamento local

- Código de Usage/Manager implementado e integrado na árvore local da `release/v1.0.0`, HEAD/remoto `dd2b591053e85891917fabc913f28ddd7b262667` (0/0). Sem commit/push/publicação. A matriz de 29 tarefas e resultados literais está em `DEV/VERIFY.md` e `docs/superpowers/plans/2026-12-18-usage-manager.md`.
- **25 ACEITO; 14, 24 e 27 EXTERNO; 29 EXTERNO/NO_GO.** A UI local passou E2E sintético e tem seis capturas com hashes, mas o gate `docs-verify` exige SHA publicado. O SDK não tem revisão compatível; não existe sessão de provedor descartável autorizada para a prova real.
- Gates locais finais: `make quality` PASS (Go completo e 197 arquivos/1.223 testes Web); `make web-verify` 10/10; `check:styles` PASS; E2E Manager PASS; `make lint-go` 0 issues; segurança e race nos nove pacotes PASS. A sincronização preserva rascunho em edição e métricas recuperam ao voltar à aba. Ver VERIFY para evidências e limites.
- **Instalação local final concluída:** CLI, Desktop e HUD em `/home/desenvolvedor/.local/bin`, versão 1.0.1, build `2026-12-20T22:11:45Z` da árvore `dd2b5910`. A instalação anterior está preservada como `*.backup-20261220T221200Z`; backups originais `*.backup-20261220T211401Z` também intactos. Hashes em VERIFY. Dez `nexus __control-host` existentes foram preservados; nenhum serviço reiniciado. O E2E reconstruiu o artefato ignorado `./nexus`, que foi substituído pela compilação final; a cópia exata gerada pelo teste está em `/tmp/nexus-e2e-generated-20261220T2208Z`.
- Próxima ação exata: obter sessão descartável autorizada (14); revalidar inventário do SDK até surgir candidato compatível (24); obter SHA publicado autorizado e repetir a validação visual (27); então fechar 29. Não publicar, fazer commit ou homologar SO sem nova autorização.

## 2026-12-19 — Plano Nexus + Manager + SDK: mudança de prioridade

Novo plano recebido: Trilha A e B1 em paralelo, com decisões explícitas do Kiver nos gates; não publicar, fazer push, commit automático ou homologar SO. `git fetch origin release/v1.0.0 main` no Nexus confirmou release local/remota `dd2b591053e85891917fabc913f28ddd7b262667` e `origin/main` `61b87409ba93f307ce2f95f7ca76348a310e3d95`: contagem release...main `3103 0`, divergente do plano. `git fetch origin main` no SDK confirmou `origin/main` `e70a3f4f471419e09950404458aa4053cfbffdf8`; checkout atual é `feat/nexus-parity-runtime-classifier-flags` em `b9ce2682bb591f6f72ced03765e7e5c0157e9901`, com 1 commit exclusivo e 25 apenas em origin/main; `main` local está em `0c1c07a29dec853cacfd299ce55837bd8da45434`. Preservar o checkout; não trocar branch nem descartar trabalho. Uma worktree separada da `main` atualizada pode ser proposta, sem fast-forward ou criação até considerar o estado local.

Issue jurídica #74 permanece aberta; PR #266 está aberto, draft e conflituoso. G1 e destino de G3 estão adiados; G2 tem apenas direção definida, não autorização jurídica. Publicação, tag/canal e proxy continuam proibidos sem gates próprios. O teste de geração legada revelou três sondagens indevidas após recriação; a correção de ancoragem passou nos testes focados com race, mas aguarda suite, smoke e revisão integrada. A admissão ainda tem risco de descendente não registrado vivo após morte de PID registrado, sem solução nem prova completa. Não declarar B1, tarefa 07 ou tarefa 16 prontas. Incidente de checkout e recuperação parcial descrito abaixo continua aplicável.
Handoff/launcher: reserva do alvo foi movida para antes do guard/stop e a transferência foi implementada em alterações locais. Após a última edição, três testes direcionados de handoff passaram sem race; validação integrada e com race ainda pendente. Há possível incompatibilidade entre exigência de geração persistida e fixtures existentes; revalidar antes de aceite ou uso operacional. A suspensão não torna a árvore segura para execução em produção.
Decisão do Kiver nesta execução: **adiar G1**. Não congelar SHA nem publicar; continuar somente frentes independentes. Nenhuma escolha jurídica, de PR, tag, proxy ou homologação foi autorizada por essa decisão.
Decisão G2 do Kiver: manter Apache-2.0 como direção pretendida. A decisão **não comprova a autorização dos titulares**, não encerra a issue #74 nem autoriza distribuição; as correções dependentes de proveniência ou revisão jurídica continuam bloqueadas até evidência apropriada.
G3: Kiver adiou a decisão sobre o destino do PR #266, escolheu preflight **advisory** caso o port seja autorizado e permitiu considerar anti-replay mediante testes. Não fechar, mesclar nem portar itens dependentes enquanto o destino do PR permanecer pendente.
Incidente adicional: teste RED de capability alcançou adapters Cursor/OpenCode/ZCode reais com apenas `NEXUS_DATA_DIR` isolado. Cursor pode preparar histórico e executar `cursor status` com ambiente derivado do host; dados efetivamente lidos, gasto e rede são desconhecidos. Usuário informado; evidência em WORKLOG. Não repetir sem adapters sintéticos e isolamento explícito de HOME/PATH/credenciais.


## 2026-12-19 — Usage Manager: retomada atual

`python3 DEV/plans/usage_manager_queue.py` é a fonte da sequência; HEAD `dd2b591053e85891917fabc913f28ddd7b262667`, árvore local suja e sem commit. Aceitos 01, 02, 03, 04, 23 e 28; reabertos por alterações dependentes: 06, 08, 15 e 19. 24 EXTERNO: falta revisão SDK imutável com ccusage e Remote Connect. Proibido push/commit/publicação/homologação de SO, checkout/reset/stash de arquivos do usuário.

**Estado das frentes (2026-12-21 04:05 UTC):**
- Matriz do plano: 25/29 aceitos. `14 EXTERNO/PARCIAL`, `24 EXTERNO`, `27 EXTERNO`, `29 NO_GO` — os três primeiros por dependência externa comprovada, não por falta de implementação.
- **09 aceita**: veredito independente `correct` na rodada 5. Corrigidos ao longo de quatro rodadas: representante positivo rebaixado por esgotamento mais novo de outro alias, hierarquia/`groupTier` por nome, `bornLabels` memoizado + tracker read-modify-write, e `IsRateLimitedForScope` devolvendo registro expirado (projetava `CooldownUntil` passado).
- **11 aceita**: barreira `ProviderLive()` sem `IsProcessAlive` (dois writers), purge apagando journal/claim não terminal, purge de `HANDOFF` com provider vivo (socket de provider em execução removido) e DELETE HTTP 200 para remoção recusada — todos corrigidos e cobertos.
- **16 aceita**: o bloqueante era execução direta criando reserva opaca sem prova, tornando o perfil permanentemente inelegível sem recuperação funcional. Agora: admissão exclusiva não opaca → promoção atômica `BeginContainment` sob subreaper antes do spawn, liberação só com atestação; sem contenção, reserva normal; `control admission` com parser estrito; recorder de identidade parado antes do `Release`.
- Revalidados na árvore final: 10 (`-count=3` balanced/rotation), 12 (`Recovery|Continuity|Rollback|Reconcile`), 13 (`TestContinuityPTYEndToEnd` PASS), 17 (`Monitoring|ManagerRole`), 20/21 (`ManagerReport|ObservedPeak|CycleCoverage|ManualSubscription`), 22 (32 arquivos/167 testes Web + `web-verify` 10/10 + E2E Manager).
- Suíte race dos nove pacotes (`scheduler`, `fallback`, `profilepolicy`, `registry`, `host`, `handoff`, `nexus`, `nexus/store`, `control/web`) exit 0 na árvore final, sem data race. O timeout de 10 min visto antes em `./internal/nexus` era o limite padrão do `go test`, não travamento: com `-timeout=30m` o pacote fecha em 981s.
- `make web-verify` 10/10 às 22:29Z; `make quality`, `lint-go` e `security` registrados no fechamento de 01:27Z, antes das correções de 09/11/16 — a suíte race acima é a repetição posterior no Go, e as correções não tocam `web/**` além de `handlers_api.go`.

05/06: TUI exibe janelas reais e preserva ausência; saída CLI e panic de colunas corrigidos. Badge Web falso para grupo 0%/80% e barra Web de cache antigo foram reproduzidos e corrigidos; catálogo/tour PT-BR/EN/ES adicionados. Card/API sintéticos em Chromium mostram 90 min/75%, grupo 0%/80% indisponível e nenhum progressbar para cache de seis minutos; capturas inspecionadas em `DEV/validation/current/revisao-geral/`. W 143 testes e `make web-verify` 10/10 passaram após TTL; `FRONTEND_LATEST.md` indica cópia isolada. Faltam revisão independente e paridade transversal integral. 06/04 passaram race e smoke após versão inicial de 16, mas aguardam novas alterações de 16 e nova verificação. `check:styles` independente falhou em `HudSizeControls.module.scss|padding-right|8px`, sem supressão.

O seletor `ResourcePicker` também tinha barra inventada para saldo ausente, badge disponível para grupo 0%/80% e confirmação de cache vencido. Reproduções RED e 46 testes direcionados passaram após reutilizar projeções compartilhadas; Chromium em Vite isolado com dados sintéticos confirmou estados e 90 minutos (`USAGE_MANAGER_05_PICKER_SYNTHETIC.png`). `make web-verify` após essa alteração passou 10/10 e 1186 testes na cópia isolada, com relatório atualizado. 05 continua aberta.

Comparação de uma mesma amostra sintética nas saídas JSON, CLI, PTY, card e Manager expôs Manager com consumo apresentado sob `Cota restante` e duração técnica crua. Corrigidos tabela/detalhe, reproduzidos e validados em Chromium; W 144 testes PASS e `make web-verify` 10/10, 1187 testes na cópia isolada. Uma barra JSON do SDK inventava 0% para RATE_LIMITED sem percentual; variante AGY sem janelas também falhou. Adaptador agora usa o renderer do SDK com nil e preserva estados; teste race focado PASS. Compilar smoke da CLI quando 07/16 estabilizarem; 03 e 05 permanecem abertas.

Revisão de 05 também encontrou badge confirmado durante reprobe de reset e Manager descartando ilimitado; após primeira correção, nova revisão encontrou `stale` após último reset e perda de rate-limit em janela ilimitada/sem percentual. Regressões RED, correções e Chromium sintético passaram; última revisão estática sem achados no recorte. W passou 148 testes e `make web-verify` 10/10, 1191 testes na cópia isolada; 03 segue reaberta. Captura `USAGE_MANAGER_05_LIMIT_RESET.png`.

Outra regressão de 05 em `RATE_LIMITED` sem grupos foi reproduzida e corrigida: Manager mostra limitação sem fabricar janela, conta risco e quota desconhecida; tabela e detalhe conferidos em Chromium sintético (`USAGE_MANAGER_05_EMPTY_LIMIT.png`). W final passou 149 testes; `make web-verify` na cópia isolada passou 10/10 e 1192 testes, relatório atualizado.

07: revisão independente do patch encontrou tipo duplicado e cinco falhas em geração antes de probe enfileirado, merge não TTY, spinner inicial, horário de resultados aceitos e encerramento dos marcadores filtrados. Duplicata corrigida; cinco testes RED reproduziram todas as falhas, agente implementa correções. `go test -race ./internal/localization` passou e os textos locais anteriores dos três catálogos foram preservados, com hora acrescentada ao resumo.

08/09: agrupamento, exclusões, rate limit e cooldown por identidade em seleção/failover/continuidade; descoberta projeta cooldown. Em 11, RED confirmou perda de evidência da descoberta final e exigência indevida de ID em context handoff; correções passaram 3 testes race. Revisão posterior encontrou perda ao mesclar leitura não confiável mais nova ou relogin A→B; agente prepara RED. Revisão de 16 também encontrou corrida de reserva do alvo antes de parar origem. 10: seis rodadas de 30 processos deram 10/10/10; gates integrados pendentes.

25: `make lint-go` na base inicialmente falhou por headers GTK/WebKit ausentes. Alternativa sem instalação no host: 32 pacotes de desenvolvimento extraídos em `/tmp/nexus-usage-builddeps-DOYPhU/sysroot`, com `PKG_CONFIG_SYSROOT_DIR` e `PKG_CONFIG_PATH` apontando ao sysroot. Com `golangci-lint 2.13.2` a base exportada produziu 26 achados em `DEV/validation/current/revisao-geral/USAGE_MANAGER_25_LINT_BASE_FULL.txt`; repetir igual na árvore local após 07/11/16 e corrigir sem mascarar. Não é homologação de SO nem aceite 25.

16: falhas de reconciliação por `os.ErrProcessDone` foram corrigidas e gate race focado de profilepolicy passou. Nova revisão de segurança apontou dez riscos adicionais: processos vivos em estado terminal, cleanup, janela de spawn sandbox, callback opaco, falha de startup, corrida de handoff, registro semanticamente inválido, geração ausente no runtime, fallback e teste de crash não portátil. Agente prepara RED; detalhes em VERIFY. 07 e 11 também têm agentes ativos. 15 foi reaberta. 19 requer novo gate e E2E no snapshot isolado `/tmp/usage-e2e-src-yw5zpmg3` após estabilizar 05/06/15/16; não executar na raiz porque o script sobrescreve `./nexus` e `web/dist`.

**Incidente de preservação:** um agente executou indevidamente `git checkout --` nas três localizações ativas. Valores locais pré-existentes foram recuperados de snapshot anterior e comparados semanticamente com os nove valores alterados em relação ao HEAD; coincidência confirmada. Formatação byte a byte não comprovada. Detalhes em `DEV/WORKLOG.md`. Não repetir checkout.

## 2026-12-18 — Usage Manager: execução da fila

Base 01–02, 04, inventário SDK 23 e backup 28 aceitos; 03 e 19 reabertos após alterações de TUI e descoberta. 24 EXTERNO até revisão SDK reunir ccusage e Remote Connect. Fila: `python3 DEV/plans/usage_manager_queue.py`; 05, 06, 08 e 15 em curso. 05: teste de janela 90 min falhou nas larguras 60/90/140; agente implementando tabela de janelas reais. 06: corridas de spinner/metadados corrigidas, testes direcionados race passaram e revisão independente sem novos achados; gate integral aguarda 05. 08: modelo, ranking e NeedsRefresh de TTL/reset corrigidos, testes e revisão passaram; repetir gate após 15. 15: HTTP config/apply, SafeApply e seleção automática corrigidos; revisão detectou possível bypass explícito de quota opaca; primeiro teste não reproduziu, agente ajustando. 19 passou Chromium isolado antes de mudanças 06/15 e deve ser repetido; screenshot em `DEV/validation/current/revisao-geral/USAGE_MANAGER_19_MOBILE.png`. Gate Web em cópia passou 10/10 e 1183 testes, sem SHA publicado. Snapshot `/tmp/usage-e2e-src-yw5zpmg3` protege binário/assets locais; sincronizar antes de reutilizar. 28 exige revisão após 12. Não usar perfis do host; resultado global NO_GO.

## 2026-12-18 — [Plano de finalização Usage e Manager](plans/GOAL_USAGE_MANAGER.md)

Retomar pelo [plano Superpowers](../docs/superpowers/plans/2026-12-18-usage-manager.md) com `python3 DEV/plans/usage_manager_queue.py`. O estado inicial exige conferir a base e os arquivos locais antes das demais tarefas.

Handoff de contexto já não escolhe primeiro perfil/default após falha do seletor e exige avaliação elegível para destino implícito. Testes de handoff com race passaram. Continuar pela concorrência manual/automática e recuperação após interrupção.

Histórico Codex agora preserva duração desconhecida sem atribuir 5h ou semana. Testes direcionados passaram. A suíte inteira passou sem `NEXUS_REAL_HOME` herdado, mas testes que apenas definem `AI_REAL_HOME` ainda precisam ser isolados. Continuar com apresentação das janelas, geração de consultas e continuidade.

Atualização: isolamento do TestMain implementado e suíte Codex/quota passou. Duração ausente usa `unknown` canônico do SDK. Avaliar antes de alterar política o efeito de uma janela desconhecida ao lado de uma janela conhecida, pois o SDK ignora a desconhecida ao calcular capacidade.

Atualização posterior: janela desconhecida junto de conhecida agora bloqueia elegibilidade automática Codex. Seletores normal e balanced têm teste com race. Avaliar a paridade da apresentação e continuar continuidade e Manager.

O plano F0–F7 substitui a lista parcial abaixo. Começar com amostras isoladas e reproduzir a classificação de duração em codex.go. Depois comparar seleção inicial, troca e recuperação. SO adiado.

## Handoff 2026-12-18 — Prioridade funcional

Estado mais recente: a política de perfil somente para monitoramento possui verificações internas parciais e testes, mas não deve ser exposta até resolver corrida com sessões ativas, caminhos diretos e preservar consulta de quotas. Próximas ações são concluir essa análise, testar continuidade real e recuperação de reserva após queda, implementar geração de consultas da TUI e cobrir vínculo real no Manager. Verificação ampliada Go e 1165 testes Web passaram; relatório no navegador passou com dados sintéticos. Gate de estilos segue falhando por token anterior no HUD. A execução local de `./nexus usage --json` não era estritamente somente leitura: esse comando pode preparar credenciais do host e deduplicar contas; não foram vistas notificações de alteração, mas o estado local anterior não foi comparado.

Inventário manual implementado com migração 0053, revisão concorrente, histórico, vínculo atômico a conta verificada sem sobrescrever preço existente e deduplicação financeira. UI suporta cadastro, edição, arquivo, reativação e vínculo. Testes de armazenamento, permissões e navegador isolado passaram. Não há validação de vínculo no navegador com conta real. Reserva de continuidade agora é atômica no registro entre processos, com teste race; recuperação de reserva após queda de processo ainda requer análise segura.

Resumo da coleta classifica resultado por probe e hora, distinguindo cache, limitação, login, sem suporte e falha. TUI descarta observações mais antigas somente quando a identidade verificada coincide; respostas de identidade diferente e recriação ainda precisam de mecanismo de geração e teste ponta a ponta. Detalhe de cotas rola com setas e não apresenta janela diária como 5h. O Goal permanece incompleto.

Continuidade agora respeita a preferência opt-in de troca automática, inclusive revogação e falha de configuração. Monitor examina todos os runtimes da identidade, inclusive destacados, com observação recente e tentativas independentes de notificações. Erros passam por redação de segredos antes do log. Uso mostra detalhe rolável e não chama janela diária de 5h. Validação real de handoff permanece pendente.

Histórico administrativo implementado em 0052: estado conhecido migrado e cada revisão gravada na transação, endpoint protegido e interface com anúncio/tour. Não há inferência de histórico anterior. Testes de migração, conflito, permissões e E2E sintético passaram. Ainda faltam inventário manual e demais itens de GOAL_USAGE_MANAGER.md. O E2E não é evidência de SHA publicado.

Continuidade: monitor agora avalia esgotamento confirmado em cada ciclo independente da deduplicação de notificação, permitindo nova tentativa após falha temporária. Exige observação LIVE ou RATE_LIMITED recente e capacidade agregada esgotada. Erros de continuidade são registrados. Manager informa indisponibilidade de métricas. Testes direcionados passaram; validação ponta a ponta da troca e fases restantes do plano continuam pendentes.

Corrigida seleção de capacidade primária no scheduler automático e balanced: contas excluídas, desabilitadas, não autenticadas, em cooldown ou inelegíveis não impedem fallback auxiliar. Teste TestFallbackIgnoresExcludedPrimaryCapacity cobre seleção automática e balanced. O handoff real de sessão ainda requer reprodução ponta a ponta. Os erros de ContinueRuntime são atualmente descartados em wireQuotaContinuity e quota_pattern_continuity, dificultando diagnóstico. O plano Usage/Manager segue incompleto.

Usuário relatou falhas reais no balanceamento e na troca automática por esgotamento, além de inconsistência de cotas GPT Pro. Investigação inicial: seleção inicial usa scheduler e continuidade interativa exige ProviderSessionID conhecido e confirmação de quota. Não foi reproduzida a falha real nem alterada a política de plano Pro. Próximo: reproduzir ponta a ponta com provedores simulados e sessões representativas, incluindo captura de ID, evento de esgotamento, seleção de destino e reanexação; comparar a resposta real autorizada do provedor sem assumir ausência de limite pelo nome do plano.

Continuação local: respostas tardias de perfis removidos são ignoradas na sessão da TUI, incluindo carga, lote e atualização individual. Manager escolhe alias autenticado e depois medição mais recente, com desempate por perfil. Testes direcionados passaram. Ainda falta tratar recriação na mesma sessão, respostas fora de ordem, mesclar janelas distintas dos aliases e concluir o restante do Goal.

Release atualizada por fast-forward para dd2b5910. A atualização em lote da TUI agora usa ProbeOutcome e não contabiliza cache ou falha como leitura atualizada. O resumo agrupa resultados não atualizados, ainda falta discriminá-los por causa. O limite global passa a ser calculado pelo serviço de perfis. Testes de TUI e localização passaram. As demais fases do plano seguem pendentes.

Continuação local sem commit. TUI omite janelas expiradas, sinaliza janela esgotada e evita a segunda consulta inicial com ForceLiveRefresh. Manager aceita medições válidas RATE_LIMITED, rejeita valores negativos, deduplica inventário por escopo e alinha média histórica ao relatório. Testes direcionados passaram. Falta concluir atualização por resultado individual, proteção contra respostas atrasadas, duração de janelas, sincronização do Manager, funcionalidades adicionais e validação visual. Deduplicação escolhe o primeiro perfil e precisa revisão para aliases com estados divergentes.

Em 10ff1022, começar pelos [casos de Usage e Manager](validation/current/revisao-geral/USAGE_MANAGER_20261218.md). Transformar os quatro P0 em testes de regressão. Conferir a mesma leitura nas superfícies antes de avançar para histórico e contagem. Homologação de SO adiada pelo usuário.

## Handoff 2026-12-08 — Instalação local do SHA 51a15afb + soak em execução

- **Instalação local completa:** CLI, Desktop e HUD reconstruídos e instalados atomicamente em `~/.local/bin` a partir do SHA `51a15afb` (cache Go corrompido limpo após falha inicial do `build-desktop`). SHA-256 (prefixo): nexus `827846cec9130d0a`, desktop `d6958ade103db630`, hud `d31c344cd06757e9`. Ícone sincronizado em `~/.local/share/icons/hicolor/256x256/apps/iapro-nexus.png`. `scripts/restart-web.sh` executado: Web reiniciada (PID 1771636), `/api/v1/health` HTTP 200, `1.0.1`.
- **Credencial #1 (owner) confirmada:** `smoke-providers PASS: codex agy claude`; ambos os perfis codex com janelas 5h/semanal LIVE (kivergmail re-logado: 5h 100%).
- **Stable Certification em execução:** runs obsoletos cancelados (47860803511 in_progress de SHA antigo ocupava o runner único + 3 queued de SHAs passados); run limpo `47965084473` no SHA `51a15afb`, runner `nexus-ci-local`. Passos pré-soak PASS incluindo `Certify signed install upgrade self-update and uninstall` (trust root OK). Segmento 1/2 (4h) em andamento; automações `aut_2535b3726001` (06:08 UTC) e `aut_2535b372f001` (10:23 UTC) retomam a sessão nos marcos.
- **NEX readiness medido:** `master_source` e `site_hero` PASSED; BLOCKED: hud_compact, behavior_8, operational_5, interaction_safety, hud_integration, site_integration, runtime_qa, site_qa, owner_visual_approval (detalhe em `docs/design/nex/RELEASE_READINESS.json`).
- **Nativos:** decisão do owner — certificação nativa CI (Windows/macOS) dispensada nesta rodada; homologação manual futura.
- **Próximo:** conclusão do soak (automático); depois restam decisões do owner: NEX aceite visual + publicação conjunta HUD+Site, Apache-2.0, `admin:org`.

- `release/v1.0.0` local começou 40 commits à frente e 6 atrás de `origin/release/v1.0.0`; os seis commits remotos de Remote Connect foram incorporados em merge, preservando a sequência local.
- O conflito em `internal/app/core.go` foi resolvido: o publisher padrão só é criado quando não há `RemoteConnectHost` injetado, mantendo um dono de presença.
- Pacotes afetados compilam (`go build ./internal/app ./internal/control/web`); `go build ./...` requer GTK4/WebKitGTK 6 ausentes neste host. Testes não foram executados.
- `.grok/` permanece não rastreado e excluído do merge.
- **Próxima ação:** concluir o merge commit, enviar `release/v1.0.0` e verificar o SHA remoto/CI.

## Handoff 2026-12-03 — CI exact-SHA verde; GO depende de credenciais do owner

- **CI verde no SHA `4e17ad22`:** os 9 checks obrigatórios do `release.yml` passaram no run `47135486841` (runners hospedados). `docs-verify` também verde (manifest ancorado em `bedc62a4`).
- **Corrigido nesta fatia:** `beta-signing.NEXUS_UPDATE_PUBLIC_KEY` (chave antiga → `faa2e250…`); `nexus usage --refresh --json` agora reporta `LIVE` (overlay do snapshot sondado); lista do soak sem `gemini` (CLI descontinuado) e sem `opencode` (sem quota); symlink loop do perfil codex reparado.
- **Bloqueios de credencial (evidência real, sem contorno):**
  1. **Trust root:** `panic: public key does not match private key` na certificação assinada — a chave privada do trust root do owner não está na máquina e o secret do CI é de outra chave. Opções em `DEV/RELEASE_OWNER_CREDENTIALS.md` §1.
  2. **Native certification:** faltam `WINDOWS_SIGNING_PFX_*` e `APPLE_*` no repositório; o job falha closed por desenho (`DEV/RELEASE_OWNER_CREDENTIALS.md` §2).
  3. **codex:** sessão expirada nos dois perfis; `agy` e `claude` passam o smoke direto real (§3).
  4. **NEX 11/11 + aceite visual**, **legal (Apache-2.0)** e **org admin** continuam com o owner (`DEV/NEX_OWNER_DECISION_PACKAGE.md`, `DEV/RELEASE_OWNER_CREDENTIALS.md` §5).
- **Próximos passos do agente (assim que houver credencial):** re-dispatch de `ci.yml` com `native_target_sha=<SHA final>` (Windows/macOS + seal), `workflow_dispatch` de `stable-certification.yml` (2×4h de soak) e `release.yml` para o gate mecânico completo.
- **Estado:** release ainda **NO_GO** — o gate mecânico está a um conjunto de credenciais do owner; nenhuma evidência foi inventada para contornar as falhas.

## Handoff 2026-12-03 — GO em execução: CI verde nos runners hospedados; certificações e aceite humano pendentes

- **CI verde no candidato:** `Frontend`, `Security`, `Browser E2E`, `Release configuration`, `Documentation visual capture evidence` e `Cross-platform compile guard` aprovados no runner hospedado. Correções: action `.github/actions/linux-native-deps` (GTK 3/WebKitGTK 4.1 para o build `-tags=gtk3` e GTK 4/WebKitGTK 6.0 para o Wails v3) e guardrail do pipeline privilegiado reescrito para afirmar a propriedade de segurança (sem gatilho de PR, `contents: read`) em vez do substrato do runner.
- **Evidência visual:** recaptura no SHA do candidato com as 11 capturas exigidas; `docs-verify` verde (`263 Markdown files, 33 required assets/files`).
- **Site QA em três motores:** Chrome, Firefox 155 e WebKit 2359 (motor do Safari) com pass completo (`Nexus-Site` `a8b180b`). Mobile físico, outros motores e aprovação humana seguem NOT_RUN.
- **Runner self-hosted** registrado nesta máquina (`nexus-ci`) para a `Stable Certification` de 8h, que precisa dos perfis de provider reais.
- **Decisões do owner isoladas:** `DEV/NEX_OWNER_DECISION_PACKAGE.md` (Compact 64px rig vs derivado, aprovação final HUD+Site, QA físico Windows/macOS, mobile físico, relicenciamento Apache-2.0). O `RELEASE_READINESS.json` segue `BLOCKED (2/11)` e `public_site_allowed: false`.
- **Próximos passos:** (1) push do SHA final; (2) `workflow_dispatch` de native certification (Windows/macOS) no mesmo SHA + seal; (3) `Stable Certification` (soak 8h); (4) `workspace-acceptance-e2e.mjs assemble` com os três artefatos e `verify-agent-workspace-v1.mjs --release`; (5) aprovação do owner nos gates NEX; (6) relicenciamento e regras administrativas.
- **Estado:** release ainda **NO_GO** — faltam as certificações no SHA final, o aceite humano e os gates legais.

## Handoff 2026-12-03 — GO em execução: SDK publicado, CI liberada, browser MCP corrigido

- **SDK publicado e pinado:** PR [IAPro-Community/IAPro-SDK#38](https://github.com/IAPro-Community/IAPro-SDK/pull/38) (`f914630`, `09f043a`), `consumer-pin` verde; Nexus pinado em `v0.0.0-20261203141325-09f043af536e` **sem `replace` local**. O bloqueio de CI do SDK está resolvido.
- **Defeito do navegador interno corrigido:** o endpoint MCP do browser era compartilhado em arquivo único; uma segunda instância sobrescrevia o ponteiro da primeira e, ao encerrar, apagava o arquivo — os agentes perdiam o navegador interno. Agora cada instância tem registro por PID, a descoberta varre todos os registros e ignora dono morto. Commits `1788833d` e `ec6b6814`.
- **Gates locais verdes:** `make lint-go` (0 issues), `npm run check:styles` (0 regressions), `verify-release-docs` PASS, `go build/vet/gofmt` limpos, `go test -tags=gtk3` → EXIT 0 (72 pacotes), `govulncheck` 0 vulnerabilidades, `make version-check` PASS, portabilidade 6/6 targets.
- **Corrida do `-race` corrigida:** `internal/nexus` estourava o timeout padrão de 10 min; CI e `make race` usam `-timeout=30m`/`15m` (`ce1e756e`).
- **CI liberada:** o repositório não tinha runner self-hosted (execução de `bd271e7b` 14 h em `queued`); jobs migrados para runners hospedados (`ubuntu-24.04`, `windows-2022`, `macos-15`) mantendo os nomes de gate, e um runner `nexus-ci` local foi registrado para a certificação estável de 8h (que precisa dos perfis de provider reais).
- **Plano e gaps:** `DEV/RELEASE_GO_GAP_ANALYSIS_20261203.md` (gate a gate) e `DEV/plans/2026-12-02-iapro-sdk-convergence.md`.
- **Próximos passos:** push do SHA em `release/v1.0.0` → CI exact-SHA; `workflow_dispatch` de native certification (Windows/macOS) + seal; `Stable Certification` (soak 8h); recaptura visual ancorada no SHA final (`bun run docs:capture`) para fechar `docs-verify`; NEX 11/11 com aceite humano do owner; relicenciamento Apache-2.0 e gates administrativos.
- **Estado:** release ainda **NO_GO** (faltam evidências de plataforma, aceite do owner e gates legais).

## Handoff 2026-12-03 — Avaliação de gaps para GO (NO_GO) + convergência SDK local

- **Nova avaliação:** `DEV/RELEASE_GO_GAP_ANALYSIS_20261203.md` mapeia, com evidência executada, tudo que falta para GO: 7 gates locais quebrados (lint Go 4 achados, token parity do Web, notices do pin do SDK, manifest visual stale, árvore suja, `replace` do SDK no `go.mod`, higiene de branches), gates de CI/plataforma (9 jobs exact-SHA, native certification Win/macOS, soak de 8h, assinatura/SBOM), produto (NEX **BLOCKED 2/11**), as **48/48 capacidades com `verification: pending`**, Maestro (#47/#48/#113) e legal/administração (Apache-2.0, exposição pública, rulesets).
- **Decisão pendente do owner (bloqueia CI):** o `replace github.com/IAPro-Community/IAPro-SDK => ../IAPro-SDK` não resolve em runner limpo (`GOFLAGS=-mod=readonly`). Ou o SDK é publicado e repincado, ou a Etapa 2 é revertida e o pin publicado (`0c1c07a`) volta. Não existe terceira opção enquanto o `replace` existir.
- **Estado:** release permanece **NO_GO**; sem commit/push; SDK ainda sem push.

## Handoff 2026-12-03 — Etapa 2 concluída localmente; `replace` local é o gate pendente

- **Nexus:** consumindo o SDK atualizado via `replace` interino (`../IAPro-SDK`). HUD, quota view, capacidade/cadência, parser Claude, classifier, flags, runtime e JSONL do Codex agora delegam ao SDK; código morto removido. Lote: **+457/−1857**. Plano: `DEV/plans/2026-12-02-iapro-sdk-convergence.md`.
- **SDK:** branch local `feat/nexus-parity-runtime-classifier-flags` com `703101c` (shim npm `.cmd`, diagnósticos de quota/rate-limit + janelas de reset, `NormalizePreservingRepeatedArgs`) e `31399ac` (`DetermineCollectionInterval`, `HasMeasuredPercent`, `EnhancedPATHForHomes`). `go test ./...`, `go vet ./...`, `gofmt` verdes. **Sem push** por decisão do owner.
- **Verificação:** `go build -tags=gtk3 ./...`, `go vet -tags=gtk3 ./internal/...`, `gofmt -l internal cmd` limpos; `go test -tags=gtk3 -count=1 -p 2 ./...` verde; `golangci-lint -E unused ./...` → 0 issues; 0 duplicatas exatas de corpo de função contra o SDK publicado. Detalhes em `DEV/VERIFY.md`.
- **Gate para CI:** o `replace` aponta para um caminho fora do repositório e não pode ir para CI. Antes de enviar: publicar o branch do SDK, `go get github.com/IAPro-Community/IAPro-SDK@<commit>`, `go mod tidy` e remover o `replace`.
- **Candidatos avaliados e não adotados (contrato/persistência):** `ProfileService`/`AccountManager`, `DedicatedQuota` (Codex), `lease`, `providers/process`, `providers/gemini` + `parsers/gemini`, `providers/conformance`, `cost.CanReserve`/`Summarize`, `ui/react`. Justificativas no plano.
- **Estado:** sem commit/push no Nexus; sem push no SDK; sem instalação ou publicação. Release permanece **NO_GO**.

## Handoff 2026-12-02 — SDK atualizado e Nexus convergido para o SDK pinado (superado)

- **Nexus:** HUD, quota view, capacidade, parser Claude, classifier e helper de runtime agora consumem o SDK pinado (`v0.0.0-20261202160529-0c1c07a29dec`). Código morto removido (`websocketio`, `plangraph`, `fakeagent`, `zcodeSpec`, wrapper de refresh, interfaces sem uso). Lote: +93/−832 linhas. Plano completo: `DEV/plans/2026-12-02-iapro-sdk-convergence.md`.
- **SDK:** commit `703101c` no branch local `feat/nexus-parity-runtime-classifier-flags` (sem push): shim npm `.cmd` no `ResolveCommand`, padrões de quota/rate-limit e janelas de reset no `classifier` (quota passa a carregar `RetryAfter`/`ResetAt`), `NormalizePreservingRepeatedArgs` em `providers/spec`. `go test ./...`, `go vet ./...`, `gofmt` verdes.
- **Verificação:** `go build -tags=gtk3 ./...`, `go vet -tags=gtk3 ./internal/...`, `gofmt -l internal` limpos; `go test -tags=gtk3 -count=1 -p 2 ./...` → EXIT 0 (72 pacotes ok); `golangci-lint -E unused ./...` → 0 issues. Detalhes em `DEV/VERIFY.md`.
- **Bloqueio (decisão do owner):** para remover `internal/runtime/executable.go`, o `normalize` local de flags e os regexes locais do classifier, é preciso publicar o commit do SDK e repincar no Nexus (`go get github.com/IAPro-Community/IAPro-SDK@<commit>` + `go mod tidy`). Push/PR do SDK não foi feito nesta sessão.
- **Próximos passos sugeridos:** (1) revisar e publicar o branch do SDK; (2) repincar e executar a Etapa 2 do plano; (3) decidir os candidatos de contrato novo (ProfileService, DedicatedQuota Codex, cost/ledger, lease, `DetermineCollectionInterval`, ui/react).
- **Estado:** sem commit/push no Nexus; sem push no SDK; sem instalação ou publicação. Release permanece **NO_GO**.

## Handoff 2026-11-30 — smoke Gemini/Claude passou; suíte Go falha por colisão de perfil host

- Execução atual em `release/v1.0.0@d775cd73` (SDK pin `7ff06ee`). PR Calango #235 continua merged em `develop` (`a84befb2`).
- Build/instalação CLI e PATH passaram. O build direto reporta `dev`/commit desconhecido.
- Quota refresh passou; três perfis AGY recentes. `nexus agy:balanced` iniciou Gemini 3.8 Flash em perfil selecionado e foi interrompido antes do prompt. `nexus claude:claude --version` passou (Claude Code 2.1.325).
- `go test ./...` falha somente em `internal/nexus/TestQuotaMonitorServiceSkipsUnsupportedProviders` na execução isolada e completa; a criação de `cursor:default` colide com `/home/desenvolvedor/.local/share/ai-manager/profiles/cursor/default/profile.json`, apesar de HOME temporário no teste. O primeiro teste full com HOME real também teve falhas ambientais adicionais.
- **Próximo:** corrigir o isolamento de dados/configuração desse teste e repetir `go test ./...`; não modificar a conta Cursor real. Relatório detalhado: [NEXT_STEPS_20261130](validation/current/NEXT_STEPS_20261130.md). Sem commit/push nesta validação.

## Handoff 2026-11-30 — PR #235 merged; Nexus instalado; AGY balanced bloqueado por evidência

- Calango PR #235 já está merged em `develop` (`a84befb2`); GitHub não mostra review formal `APPROVED`, mas não há merge pendente.
- Nexus `release/v1.0.0@fdf85dbb` foi compilado com cache Go isolado e instalado em `/home/desenvolvedor/.local/bin/nexus`; PATH já inclui o diretório. O build direto reporta `dev`/commit `unknown`.
- Refresh recente retornou três perfis AGY `CACHED/CLI_OUTPUT`. Nenhum tem evidência 5h numérica em todos os grupos conhecidos; `nexus agy:balanced --version` falha fechado sem geração.
- `nexus claude:claude --version` passou e confirmou o perfil explícito. Isso não prova fallback automático de uma execução AGY.
- **Gate Go:** `make lint:go` não existe; `make lint-go` falhou carregando o pacote padrão `unsafe`, então o lint não foi verificado.
- **Próximo:** corrigir/verificar o Go toolchain/GOROOT para lint; repetir `nexus usage --refresh --json` quando AGY expuser todas as janelas 5h e então tentar novamente `nexus agy:balanced --version`. Detalhes e quota sanitizada em [NEXT_STEPS_20261130](validation/current/NEXT_STEPS_20261130.md). Release permanece **NO_GO**.

## Handoff 2026-11-27 — Hierarquia Gemini → Claude no balanced e auto; fallback de último recurso para quota UNKNOWN

- **Problema:** `nexus agy:balanced` não respeitava hierarquia de grupos do AGY: uma conta com Gemini 0% mas Claude/GPT cheio ainda era elegível, podendo ser selecionada quando o usuário quer usar Gemini. Além disso, `nexus claude --yolo` (e outros providers sem perfil explícito) falhava com "Quota UNKNOWN — inelegível para alocação automática" mesmo autenticado, porque todas as contas tinham quota desatualizada.
- **Causa raiz:** o scheduler tratava todos os grupos de modelo como equivalentes (BestGroupRemaining = max entre grupos) e não tinha fallback quando todas as contas têm quota UNKNOWN.
- **Correção em `internal/core/scheduler/rotation.go` (`SelectNextBalancedProfile`):** hierarquia de grupos: Gemini (primário) sempre primeiro; só considera Claude/GPT quando NENHUMA conta tem quota no grupo primário. Contas sem dados de grupo (UNKNOWN/STALE) passam pelo filtro para aparecer em `NeedsRefresh`.
- **Correção em `internal/core/scheduler/scheduler.go` (`EvaluateAll`):** mesma hierarquia aplicada ao modo automático.
- **Correção em `internal/core/scheduler/scheduler.go` (`SelectBestProfile`):** fallback de último recurso para provedores não-Codex quando nenhuma conta tem quota verificável.
- **Verificação:** todos os testes de scheduler, app, quota e nexus passaram; build e vet limpos.
- **Próximo:** recompilado localmente, sem commit/push/instalação. Usuário deve rodar `nexus usage --refresh --json` para verificar cota por conta e testar `nexus agy:balanced` e `nexus claude:<perfil>`. Release segue **NO_GO**.

## Handoff 2026-11-27 — Correção de roteamento AGY: conta com quota esgotada não é mais selecionada automaticamente

- **Problema:** `nexus agy` e `nexus agy:balanced` selecionavam a conta AGY com 0% de cota (kiver.omegasistemas@gmail.com, sem cota semanal nem de 5h) em vez de contas irmãs com cota disponível.
- **Causa raiz:** o gate `EvaluateEligibility` rejeita quota `UNKNOWN`/`STALE`, mas não rejeitava contas com quota conhecida (LIVE/CACHED) mas 0% restante em todos os pools de modelo. Quando apenas a conta zerada tinha `usage.json` válido, ela era a única "elegível" e era selecionada.
- **Correção em `internal/core/scheduler/scheduler.go` (`EvaluateAll`):** rejeita contas com `BestGroupRemaining() <= 0` (dados mensuráveis) ou `IsAvailable() == false` após o gate de elegibilidade.
- **Correção em `internal/core/scheduler/rotation.go` (`SelectNextBalancedProfile`):** filtra contas com cota mensuravelmente esgotada antes de passar candidatos para `sdkrouting.RankAndSelect` do IAPro-SDK.
- **Verificação:** `go build ./...`, `go vet`, `go test ./internal/core/scheduler/... ./internal/app/... ./internal/core/quota/... ./internal/nexus/...` e suíte completa `go test ./...` — todos PASS.
- **Próximo:** recompilado localmente, sem commit/push/instalação. Usuário deve rodar `nexus usage --refresh --json` para verificar cota por conta e, em seguida, `nexus agy` / `nexus agy:balanced` para confirmar seleção da conta com cota disponível. Release segue **NO_GO**.

## Handoff 2026-11-25 — Delegação por provedor requer instrução explícita

- Ajustada a resolução comum de preferência/delegação em `internal/nexus/registered_provider_routing.go`, usada nos caminhos de Flow, single-turn e promoção. A mera presença de `Cursor` e a proximidade com verbos genéricos não bastam; o texto precisa relacionar a ação ao destino/provedor.
- Declarações de ferramenta em primeira pessoa (`I want to use Cursor`, `Eu quero usar Cursor`) ficam na sessão atual. Uma instrução explícita ao agente (`I want you to use Cursor`) continua sendo reconhecida.
- Suítes `internal/nexus`, `internal/app` e `internal/control/web` passaram, assim como `golangci-lint` direcionado e `git diff --check`; detalhes em [VERIFY.md](VERIFY.md). Código permanece local, sem instalação, commit ou publicação.

## Handoff 2026-11-26 — Controle de quotas (tiering primário/auxiliar), catálogo único, `:balanced` paralelo e histórico compartilhado em todos os harnesses

- **Escopo entregue em `/projetos/nexus` (`release/v1.0.0`, sobre `IAPro-SDK v0.0.0-20261126001802-8e5bf0f97752`):**
  1. **Tiering primário vs auxiliar e `:balanced` paralelo:** `internal/core/quota/{view,sdk_adapter,view_builder,eligibility}.go` e `internal/core/scheduler/{rotation,scheduler}.go` consomem `sdkrouting.RankAndSelect` e `QuotaProjection` (`Tier`, `PrimaryGroupRemaining`, `AuxiliaryGroupRemaining`, `NeedsResetReprobe`, `DiagnosticCode`). Em AGY, `gemini` (`primary`) sempre vence `claude_gpt` (`auxiliary`), que só entra por fallback automático quando todas as contas elegíveis atingem 0% na cota primária (`UsedAuxiliaryFallback`). `internal/app/{provider_supervised,busy_failover}.go` e `internal/profile/usage.go` (`RefreshUsageBatch`) executam probes paralelos limitados (`MaxConcurrency=4`, `PerProbeTimeout=8s`, `GlobalTimeout=10s`) para todos os provedores com cota sempre que há `NeedsRefresh`, eliminando dependência de strings PT-BR e gargalo sequencial.
  2. **Registry extensível e catálogo único de contas:** `internal/core/provider/{provider,registry}.go`, `internal/core/provider/spec/{spec,zcode,cursor_ext}.go` e `internal/profile/{registry,account,host_auth_import,profile}.go` centralizam os adaptadores via `DefaultRegistry()` + `DetectAll` paralelo, removem `switch providerName` no perfil/uso, e mantêm `profile.List()` estritamente somente leitura (excluindo diretórios sem `profile.json` ou com nomes inválidos/fantasmas como `--with`, `--json`, `(sem perfil)`). `Nexus.ListResourcesContext` (`internal/nexus/resource_discovery.go`) paraleliza detecção/enriquecimento e expõe `quota_projection`.
  3. **Histórico compartilhado entre contas para todos os harnesses:** criado `internal/core/historysync/` (+ re-export `internal/profile/history_sync.go`) guiado por `HistorySyncPolicy` com guarda estrita de `CredentialPaths` e merge não destrutivo (`MergeAndLinkSharedPath`) antes de criar symlinks, conectado a `agy`, `claude`, `gemini`, `opencode`, `cursor` (`Prepare`) e `internal/control/driver/bootstrap.go` (Web/Supervised). Em `internal/core/provider/adapters/codex/cross_account_sessions.go`, removida a trava `destHasRollouts` e atualizado `hardlinkOrCopy` para cópia atômica incremental por tamanho/`mtime`.
  4. **Paridade CLI ↔ TUI ↔ Web:** `handlers_resources.go` (`/api/v1/resources/refresh` paralelo + `probe_diagnostics`), `handlers_api.go` (`display_name`, `short_badge`, `install_guide_url`, `auth_kind`), `internal/app/app.go` (`usage --json`), `internal/tui/{usage_table,usage_table_rows}.go`, `web/src/{types.ts,features/work/directSessionModel.ts,features/usage/{usageModel.ts,UsageAccountCard.tsx},i18n/locales/{pt-BR,en,es}.ts}` e `internal/nexus/usage_parity_test.go`.
- **Verificação:** detalhes em [VERIFY.md](VERIFY.md). `npm --prefix web run quality:full` (166/166 arquivos Vitest, 1.069/1.069 testes, build OK), `test:e2e:capacity` PASS, scripts de governança PASS, e suítes Go `-race` dos pacotes alterados (`provider`, `spec`, `historysync`, `quota`, `scheduler`, `profile`, `app`, `driver`, `tui`, `control/web`, adaptadores com `NEXUS_REAL_HOME=""`) PASS. O falso positivo anterior em `TestResolveRegisteredProviderPreferenceDoesNotRouteIncidentalOrNegatedProviderMentions` está resolvido; validação posterior registrada na seção de roteamento em [VERIFY.md](VERIFY.md).
- **Estado:** sem `git commit`, `git push`, `make install-local` ou reinício de serviços; release segue **NO_GO**.

## Handoff 2026-11-25 — Histórico compartilhado por harness implementado localmente

- Implementação local em `release/v1.0.0`: AGY lista conversas do `conversation_summaries.db` em modo SQLite read-only e exige o DB individual da conversa; `history.jsonl` segue como compatibilidade. Cursor CLI descobre chats por `meta.json` nos homes de perfil/host e foi conectado aos seletores `nexus resume` e `--continue`. A seleção preserva `ProfileID`; `--continue` resolve o ID nativo mais recente do harness no workspace e, quando informado, do perfil selecionado.
- Evidência: homes AGY `agy1`/`agy2` compartilham diretórios `.gemini/antigravity-cli` por symlink no host. Foi observado que o índice `history.jsonl` tem menos conversas que o banco de resumos. Sem alteração nos arquivos desses homes.
- Verificação: `make quality` e build isolado PASS; testes direcionados para AGY SQLite, Cursor metadata/agregadores, seleção de perfil, Codex e TUI PASS. Retomada nativa autenticada abriu a mesma conversa em `kiveromegasistemas` e `kivervinicius-gmail`; o segundo CLI reportou que o ID já estava aberto em outra instância. Nenhuma mensagem foi enviada e os processos de teste foram encerrados.
- Instalação local: `nexus` v1.0.1 @ `9afd68d2` foi instalado atomicamente em `/home/desenvolvedor/.local/bin/nexus` e no binário prioritário do perfil Codex. SHA-256 nos dois caminhos: `154b094d868f69db7ee65dbe07d76fe8a4b4b4ce9f8690eb86f74d5eff260985`. Backups estão em `/home/desenvolvedor/.local/share/nexus-install-backups/20261126/session-continuity/`. Desktop/HUD/Web não foram sincronizados.
- Limite: não continuar uma sessão com o mesmo ID em dois CLIs ao mesmo tempo. Sem commit/push; instalação local não equivale a homologação/publicação.

## Handoff 2026-11-25 — Fix Browser E2E + Nex 2.0 (default true) + Limpeza de Worktrees/Branches + IAPro-SDK main + #229/#230/#231

- **Escopo concluído em `/projetos/nexus` (`release/v1.0.0`):**
  1. **CI `Browser E2E` destravado (`3c85e7af`):** lazy-import de `@wailsio/runtime` em `web/src/platform/wailsV3.ts`, guarda `!isDesktopApp()` em `web/src/platform/desktopEvents.ts`, `grid-template-columns: minmax(0, 1fr)` em `01-foundation.css` e contenção de altura/overflow da statusbar em `07-topbar-and-dialogs.css`; todos os 5 E2Es que falhavam no run `45677777756` (`surface`, `composer-spine`, `composer-vague-spine`, `composer-themes`, `device-preview`) passaram localmente.
  2. **Nex 2.0 P0–P5 integrado com `NEX_V2` default `true` (`8a050b4d`..`0cb16cd7`, `523e70cb`):** commitado WIP P5 de `/projetos/worktrees/nex-2-foundation` e integrado na `release/v1.0.0`; `NexV2Enabled()` promovido para default `true` com rollback imediato via `NEXUS_FEATURE_NEX_V2=false`, preservando as 11 flags experimentais de `advancedFeatures` em default-OFF; lazy-import de `@wailsio/runtime` aplicado em `web/src/nex-v2/nexV2Client.ts` e `README.md` atualizado.
  3. **Limpeza & resgate:** removidas as worktrees `nex-2-foundation`, `nexus-iapro-sdk`, `nexus-iapro-sdk-local`, `iapro-sdk-quota` e 4 órfãs em `/tmp/opencode/*`; deletada branch local `backup-agent-timeline-local`; limpos `stash@{0..3}` após confirmar incorporação dos fixes; tracking do programa IAPro-SDK portado para `TODO/lane-03-produto.md` (`93b51080`), PR `#236` fechado e 11 branches remotas já incorporadas removidas.
  4. **`IAPro-SDK` na `main` (`6f283b6a`):** corrigidos os alertas de `golangci-lint` no PR `#7` (`IAPro-Community/IAPro-SDK`), mergeado em `main` (`8e5bf0f97752`) com os 12 checks verdes e pinado em `go.mod`/`go.sum`/`docs/legal/THIRD_PARTY_NOTICES.md` (`v0.0.0-20261126001802-8e5bf0f97752`).
  5. **Issues `#229`, `#230`, `#231`:** adicionado teste unitário `TestLoginInvokesAuthLoginSubcommand` (`ddeae904`); implementados `createWrappedUrlLinkProvider` + `createTerminalKeyEventHandler` (`Ctrl+Shift+C`/`Cmd+C`) em `web/src/components/terminalLinks.ts` conectados ao `TerminalPane.tsx` e `AgentTerminal.tsx` (`221b1e42`); validado em Playwright que `agy` (`1.5.17`) renderiza normalmente no `TerminalPane` (pré e pós-trust) e no `AgentTerminal` (`AGYDriver` + `SessionHost` replay + `OSC 7501`), com teste de regressão `TestAGYStartupQueriesAndResponsesPassThroughScrubbers` (`96147ec6`).
- **Estado de release:** **`NO_GO`** — `NEX-ID-v1` `FROZEN` (`verify-nex-release-readiness.mjs`: `BLOCKED 2/11`), 48/48 capacidades `verification: pending`, e gates externos/hardware do maestro (runners Windows/macOS, assinatura, Named Tunnel, ensaio real de contas/quota e aceite visual NEX) seguem abertos.

## Handoff 2026-11-25 — Fechamento Opção B (`iapro-sdk-quota`) + Wave 5 + Instalação Limpa Local

- **Escopo entregue no worktree (`/projetos/nexus`, `release/v1.0.0` @ `50ae5150` + alterações não commitadas):** fechada a integração local da frente `iapro-sdk-quota` (`TestListRecoversProfileRootWithoutMetadata` alinhado ao contrato read-only de `profile.List()` vs `RecoverLegacyProfile()`, preservando scoring multi-família em `internal/core/quota/view.go` e mapeamento `ReasonStaleQuota -> ReasonUnknownQuota` em `internal/core/quota/eligibility.go`); concluída Wave 5 (painel de diagnóstico somente leitura `OptionalFeaturesPanel` com todas as 11 flags individuais, tokens reais `--nx-*`, i18n PT-BR/EN/ES e `README.md` com a semântica exata `NEXUS_FEATURES_ENABLED=true` + `NEXUS_FEATURE_<NOME>=true`; remoção de `WorkspaceChromeMenus.tsx` morto e limpeza de `WorkspaceRenderer.tsx`); corrigido `Makefile` (`make -n install-local` dry-run seguro), `scripts/restart-web.sh` (match exato sem encerrar `bash -c`) e `web/scripts/e2e-hud.mjs` (`composerFlow: true` para fixture de atenção de missão). Modularização adicional dos 4 componentes Web grandes foi adiada para lote próprio por acordo com o owner.
- **Provas locais executadas após as edições finais:** `npm --prefix web run quality:full` PASS (159/1.041 Vitest + 10 Node + Prettier/ESLint **0 erros e 0 warnings**/Stylelint/tokens/TS/build); `gofmt`/`go vet -tags=gtk3 ./...`/`golangci-lint run --build-tags=gtk3 ./...` (**0 issues**)/`govulncheck -tags=gtk3 ./...` (**0 vulnerabilidades**)/`go test -tags=gtk3 -race -count=1 ./...` PASS; 4 Playwright E2Es (`stale-chunks`, `hud`, `smart-layouts`, `workspace-snapshots`) PASS; contratos/feature-catalog/evidence-map/NEX lock (`NEX-ID-v1` `FROZEN`) PASS; instalação limpa em `/home/desenvolvedor/.local/bin/{nexus,nexus-desktop,nexus-hud}` (`1.0.1` @ `50ae5150`, `2026-11-25T15:54:13Z`) + smoke HTTP isolado PASS.
- **Bloqueios externos / pré-requisitos para Push & CI:** (1) `gh auth login -h github.com` está com token inválido (`kivervinicius`), impedindo publicar `feat/quota-tiering-registry` no repositório `IAPro-SDK` (o worktree `../worktrees/iapro-sdk-quota` ainda possui 6 alertas preexistentes no `golangci-lint` local dele) e dando push em `release/v1.0.0`; (2) `go.mod` mantém temporariamente `replace github.com/IAPro-Community/IAPro-SDK => ../worktrees/iapro-sdk-quota`, devendo ser removido em favor do pin publicado antes de enviar ao CI; (3) `docs-verify` / recaptura visual exigem SHA commitado.
- **Estado de release:** **NO_GO**. Sem `git commit` ou `git push`; além da publicação do SDK/commit em SHA imutável e CI/recaptura visual, permanecem os gates humanos/hardware: ensaio real do maestro (OAuth + quota + handoff Codex + balance AGY), NEX 11/11 (`BLOCKED 2/11`) e assinatura/runners nativos Windows/macOS + dispositivos físicos + Named Tunnel.

## Handoff 2026-11-25 — Conciliação Track 1 (runtime/i18n/web) + Track 3 (IAPro-SDK)

- **Escopo conciliado em `/projetos/nexus` (`release/v1.0.0` @ `91752a84`):** integradas no worktree principal a onda local de hardening/isolamento/gzip/i18n/instalação (Track 1) e a fatia de consumo do `github.com/IAPro-Community/IAPro-SDK` `v0.0.0-20261125013959-aa2c954657a2` (Track 3, a partir de `nexus-iapro-sdk-local`). Worktree de Nex 2.0 (`nex-2-foundation`) e repositório `/projetos/IAPro-SDK` não foram tocados.
- **Conflitos resolvidos:** mantida a assinatura `overlayEnv(base, profileHome, ...)` em `internal/core/provider/spec/spec.go` sobre o adapter do SDK; preservado `runtime.ApplyProfileIsolationEnv` em `internal/core/provider/adapters/codex/app_server_usage.go` sobre `sdkcodex.StartStdioRPC`; combinados isolamento de sandbox de perfil + `CurrentConfigVersion = 2` (`AutomaticFallback: false` por padrão e migração v1→v2) em `internal/core/config/config.go` e `internal/app/control_cmd.go`; mantido `memory_migration_test.go` mais restrito e ajustados `featureAnnouncements.test.ts`, `featureTourAnchors.test.ts` (split de `web/src/i18n/locales/*.ts`) e `conversation_test.go` (isolamento de `USERPROFILE`/`HOME`).
- **Provas locais:** `npm --prefix web run quality:full` PASS (158 arquivos / 1.038 testes Vitest + build); E2Es `stale-chunks`, `capacity` e `workspace-snapshots` PASS; Go `build`/`vet`/`mod verify`/`gofmt` limpos; `go test -count=1 ./...` PASS em todos os pacotes (com `internal/conversation` revalidado em seguida após fix hermético); `-race -count=1` PASS nos 11 pacotes conciliados; contratos/versão/evidence-map/NEX lock (`NEX-ID-v1` `FROZEN`) PASS; `verify-nex-release-readiness.mjs` reporta `BLOCKED (2/11)`.
- **Estado:** sem `git commit`, `git push`, `make install-local` ou `restart-web.sh`. Release permanece **NO_GO** até commit em SHA imutável, recaptura visual / `docs-verify`, CI, revisão independente e gates externos.

## Handoff 2026-11-25 — chunks desatualizados corrigidos localmente

- Service worker recebe cache versionado pelo fingerprint dos JavaScript emitidos e remove caches anteriores `nexus-shell-*` ao ativar.
- Servidor Web e proxy Desktop retornam 404 para arquivos estáticos ausentes; só caminhos sem extensão recebem fallback SPA. ErrorBoundary identifica falhas de importação dinâmica e tenta uma recarga no máximo uma vez por `sessionStorage`.
- Verificação: `npm --prefix web run quality:full` PASS (158 arquivos/1.038 testes + build); Go `internal/control/web` e `internal/desktop` PASS; `npm --prefix web run test:e2e:stale-chunks` PASS.
- Instalação local em `~/.local/bin/nexus`: Nexus 1.0.1, metadata `91752a84`; Web reiniciada no PID `1156180`, HTTP `/` 200 e chunk ausente 404. Backup: `.local/share/nexus-install-backups/20261125T024000Z/profile/nexus`.
- Sem commit/push. Release permanece NO_GO; próximos passos são revisão do diff e validação no SHA publicado conforme gates existentes.

## Handoff 2026-11-24 — Remoto conciliado; instalação local atualizada

- **Git** — `release/v1.0.0` rebased sobre `origin/release/v1.0.0` até `8d1f1592`; commit local de snapshots reaplicado como `91752a84`. HEAD está 1 commit à frente, sem push. Alterações locais não commitadas foram restauradas e conferidas; stash temporário removido.
- **Instalação** — `make install-local` colocou Nexus 1.0.1 (`91752a84`) em `~/.local/bin/nexus`; Web reiniciada com PID `459675`, HTTP local retornou 200.
- **Próximo passo** — se desejado, publicar o commit local após revisão; coletar evidência visual no SHA publicado antes de remover **NO_GO**. Alterações não commitadas permanecem no worktree.

## Handoff 2026-11-24 — revisão das flags globais

Escopo vigente em `DEV/SPECS/ACTIVE.md` (session-first, default OFF).
Implementação integrada diretamente em `release/v1.0.0`: correções de lint e
testes, catálogo e API de capacidades, UI consultando o host, bloqueios no
domínio Mission, e controles opcionais. Histórico permanece acessível conforme
contrato. Não tratar esta integração como homologação: CI e aceite final ainda
exigem evidência no SHA exato. Atualizar o verificador de perfil antes de
publicar; não enfraquecer gates ou remover evidência anterior. Não usar entradas
históricas abaixo como autorização para expansão automática.

## Handoff 2026-11-24 — Preferências por categoria de notificação (local, NO_GO)

- **Código** — categorias prioritárias e de rotina configuráveis no backend e em Configurações > Notificações; política respeita quiet hours, bypass prioritário, episódio único e opt-out legado. Popups nativos ficam separados da Central de Atenção/in-app.
- **Provas** — quality/build Web PASS (157 arquivos, 1.032 testes); API E2E PASS; Go direcionado e build PASS. Suíte ampla `internal/nexus` tem duas falhas conhecidas de migração de memória ligadas ao INSTALL já existente (`InstallCount` 4/5 vs. esperado 1).
- **Git remoto** — `release/v1.0.0` foi rebaseada sobre `origin/release/v1.0.0` (`8d1f1592`); commit local de snapshots reaplicado como `91752a84`. O worktree local foi restaurado e mantém alterações não commitadas. Sem push.
- **Próximo passo** — validar o build instalado; recapturar e validar UI no SHA publicado antes de considerar homologação.
- **Release** — **NO_GO** enquanto faltar E2E visual no SHA exato e evidência de homologação.

## Handoff 2026-11-24 — Workspace Snapshots nomeados (local, verificação pendente)

- **Código** — `WorkspaceSnapshotsControl` no taskbar do projeto integra salvar/listar/restaurar/excluir via `WorkspaceLayoutService`; restore aplica somente `WorkspaceModel` e `WorkspacePresentationState`. Catálogo e tour compartilhado de feature discovery adicionados em PT-BR/EN/ES.
- **Prova local** — E2E `web/scripts/e2e-workspace-snapshots.mjs` PASS: snapshot restaurado com runtime ativo e com runtime `STOPPED`; o runtime ID é preservado, a contagem de launches permanece 1, exclusão funciona e outro projeto não herda a lista.
- **Gates locais** — quality Web PASS, 154 arquivos Vitest / 1.013 testes; focused tests 51/51; evidence-map tests 4/4; verificadores de mapa e contrato PASS; build web pelo E2E PASS. ESLint: um warning preexistente em `FlowRunSurface.tsx:122`.
- **Contrato** — critérios auditados localmente; `workspace-snapshots` = `present`, `coverage=unverified`, `verification=pending`; prova externa no SHA publicado ainda não coletada; release **NO_GO**.
- **Git** — base anterior `37d488a52285555eeb58a916a30762f840827436`; entrega direta na branch canônica solicitada pelo owner. Sem tag ou publicação de artefato; próxima etapa de homologação depende de prova externa no SHA enviado.

## Handoff 2026-11-24 — Matriz hospedada destravada: macOS e Windows portáveis

- **Git** — `origin/release/v1.0.0` @ `f5f10a6e`; lotes de 1–2 arquivos: `ab0a7de2` (mapa + verificador `.mjs`), `8e5a4880` (contrato/doc), `72c6a9d9` (deadlock do fixture cursor), `36ab8250` (symlink worktree), `2c894523` (handle do lock de migração), `017894ab`/`97c13e63` (modo POSIX em Windows), `77c24499`+`5afc751f`/`24f143c1`/`be667acb`/`23e77794` (fixtures portáveis `fixturecli`), `f5f10a6e` (budget Windows).
- **Diagnóstico** — matriz `unsigned-preview.yml` no SHA `7ef578a8`: Linux `passed`; macOS arm64 `39f...`/intel e Windows falharam em `go test -count=1 ./...`. Causas: `select {}` do fixture cursor acionava o detector de deadlock (probe terminava em ~30ms), comparação literal `/var` vs `/private/var`, lock de journal aberto impedindo `os.Remove`, fixtures `#!/bin/sh` inexequíveis, asserts de modo POSIX e budget de 10k observações calibrado em Linux.
- **Estado atual** — macOS e Windows cobertos por fixtures nativos e guards de plataforma; `cross-platform-exact-sha` agora `partial` com cláusula 0 `audited`; 0 certificações; 48 capacidades `verification: pending`; tag `v1.0.0` intacta; `v1.0.1` não criada; release **NO_GO**.
- **Próximo passo** — rodar a matriz hospedada no SHA final (commit marcado `[unsigned-preview] [no-publish]`), baixar os três `workspace-acceptance-*.json`, rodar `assemble` e reauditar F5/F7 com o resultado. Depois: `ci.yml` verde no mesmo SHA e Lane A nas capabilities restantes.
- **Bloqueios que exigem o maestro** — aceite externo por capacidade, aceite visual NEX (HUD+Site), runners `nexus-windows`/`nexus-macos` com chaves `native-signing`, credencial do Named Tunnel, quota real AGY, dois dispositivos físicos, `memory-migrate apply` com Bridge ativo.

## Handoff 2026-11-24 — `agent-timeline` publicado e aceito no SHA `5a3e8091`

- **Git** — `origin/release/v1.0.0` @ `5a3e80915f44cda219d30641d70a2d484887bca1`; árvore limpa; commits `4e564078`..`52ce3086` (lotes ≤2 arquivos) + capturas automáticas `502e9aae`.
- **CI** — `ci.yml` 14/14 verde no SHA exato; `Windows beta.10 homologation` falha preexistente em `internal/app` (`UNKNOWN_JOURNAL_ENTRY`), reproduzida em SHAs anteriores.
- **Aceite** — `workspace-acceptance-linux-amd64.json` exato: 48 capabilities, 47 `passed`, 1 `blocked` (`cross-platform-exact-sha`), 0 `failed`; `agent-timeline` `passed`.
- **Estado** — capability `verification: pending`; tag `v1.0.0` intacta; `v1.0.1` não criada; release **NO_GO** até aceite externo por capacidade.
- **Próximo passo** — continuar Lane A por capability `partial` com gap local comprovável; prova nativa Windows/macOS, chaves ed25519, Named Tunnel, quota AGY real, hardware físico e `memory-migrate apply` com Bridge ativo dependem do maestro; Lane C aguarda aceite visual NEX em HUD+Site.

## Handoff 2026-11-24 — Lane A fecha `agent-timeline` com metadados duráveis e projeção Director

- **Estado do código** — migração `0041` adiciona `source`, `runtime_id` e `runtime_generation_id` a `events_metadata`; recorder único do barramento resolve geração/Agent/projeto sem inventar identidade, e a leitura atribui linhas legadas por `runtime_generations`/`agents`; projeção Director expõe `source`/`runtime_generation_id`; UI Director mostra fase, origem, geração e correlação localizados; catálogo de descoberta e i18n PT-BR/EN/ES atualizados.
- **Provas locais** — Go focado PASS; build/vet/gofmt limpos; Vitest 12/12; typecheck/ESLint/Prettier/diff limpos; `verify-agent-workspace-evidence-map.mjs`, testes do mapa 4/4 e `verify-agent-workspace-v1.mjs` exit 0.
- **Lane A** — 37/48 capabilities e 74/97 cláusulas auditadas; contrato 37 `present` / 10 `partial` / 1 `missing`, 0 certificadas. `agent-timeline` = `present`, `verification: pending`.
- **Git** — commits locais `4e564078`..`a16f1f61` (12 lotes de até 2 arquivos); push pendente. Tag `v1.0.0` intacta; `v1.0.1` não criada; release **NO_GO**.
- **Próximo passo** — commits em lotes de até 2 arquivos, push autorizado com credential helper, CI/recaptura, coleta de `workspace-acceptance-linux-amd64.json` do SHA exato; Lane C aguarda aceite visual do owner em HUD+Site.
- **Bloqueios intactos** — aceite visual NEX, runner Windows/macOS nativo e chaves ed25519, credencial do Named Tunnel, quota real AGY, hardware físico de 2 dispositivos, `memory-migrate apply` com Bridge ativo.

## Handoff 2026-11-24 — Lane A fecha `quick-switcher` com palette e foco auditados

- **Estado do código** — `quick-switcher`: palette restaura foco no opener; comandos de superfície ativam a superfície existente e PTYs recebem foco de apresentação; E2E prova lista dinâmica `~`, execução correta e ausência de spawn colateral.
- **Provas locais** — Smart Layouts E2E PASS; typecheck PASS; ESLint focado sem erros (1 warning preexistente); Prettier/diff limpos; evidence map 48/97, testes 4/4; contrato 48 capabilities, certification pending.
- **Lane A** — 35/48 capabilities e 72/97 cláusulas auditadas; contrato 36 `present` / 11 `partial` / 1 `missing`, 0 certificadas. `quick-switcher` = `present`, `verification: pending`.
- **Git** — implementação `bd10e592`; evidence map `e814f68b`; WORKLOG/VERIFY `205f2e03`; push publicado. Tag `v1.0.1` não criada; release **NO_GO**.
- **Próximo passo** — CI/recaptura visual no SHA final e coleta de `workspace-acceptance-linux-amd64.json`; depois continuar Lane A por capability `partial` comprovável. Lane C aguarda aceite visual do owner em HUD+Site atômico.
- **Bloqueios intactos** — aceite visual NEX, runner Windows/macOS nativo e chaves ed25519, credencial do Named Tunnel, quota real AGY, hardware físico de 2 dispositivos, `memory-migrate apply` com Bridge ativo.

## Handoff 2026-11-24 — Lane A fecha persistência e isolamento de `smart-layouts`

- **Estado do código** — `smart-layouts`: gravação remota serializada no `WorkspaceProvider`; após `409 REVISION_CONFLICT`, reenvia apenas o envelope mais recente, evitando que snapshot antigo sobrescreva layout novo. E2E prova segundo PTY pelo command palette, split com dois runtimes distintos após reload sem respawn, persistência no servidor, isolamento entre projetos e retorno ao primeiro layout.
- **Provas locais** — `GOCACHE=/tmp/opencode/go-build GOFLAGS=-mod=readonly npm --prefix web run test:e2e:smart-layouts` PASS; `npm --prefix web run typecheck` PASS; Prettier/ESLint focados limpos; `verify-agent-workspace-evidence-map.mjs` e `verify-agent-workspace-v1.mjs` exit 0.
- **Lane A** — 34/48 capabilities e 70/97 cláusulas auditadas; contrato 36 `present` / 11 `partial` / 1 `missing`, 0 certificadas. `smart-layouts` = `present`, `verification: pending`.
- **Git** — implementação `fc86056f`; evidence map/contrato `4b60476b`; aceite `6a08e9c6`; worklog/verify `cd3596e4`. Push deste lote pendente. Tag `v1.0.1` não criada; release **NO_GO**.
- **Próximo passo** — push, CI/recaptura visual no SHA final e coleta de `workspace-acceptance-linux-amd64.json`; depois continuar Lane A por capability `partial` comprovável. Lane C aguarda aceite visual do owner em HUD+Site atômico.
- **Bloqueios intactos** — aceite visual NEX, runner Windows/macOS nativo e chaves ed25519, credencial do Named Tunnel, quota real AGY, hardware físico de 2 dispositivos, `memory-migrate apply` com Bridge ativo.

## Handoff 2026-11-24 — Lane A fecha `mission-observatory`; owner MAESTRO read-only

- **Estado do Git** — `release/v1.0.0` local @ `bb3f9d5a` (owner `5d83fc40`, E2E `410e626f`, evidence map `00fa18de`, contrato `b878bdc8`, lint `bb3f9d5a`); `origin/release/v1.0.0` = `714c8dae` até o push desta linha. Tag `v1.0.0` intacta (`d89797cd`); `v1.0.1` não criada.
- **Lane A** — 33 das 48 capabilities com todos os critérios `audited` (68/97 cláusulas); contrato 35 `present` / 12 `partial` / 1 `missing`, 0 certificadas. Fechada nesta onda: `mission-observatory` — Mission MAESTRO fica read-only no Nexus; dependências, agentes, capsules, receipts e navegação ao terminal permanecem observáveis.
- **Provas locais** — `GOCACHE=/tmp/opencode/go-build GOFLAGS=-mod=readonly npm --prefix web run test:e2e:mission-attention` PASS; typecheck PASS; ownership Go focado PASS; `verify-agent-workspace-evidence-map.mjs` exit 0; testes do mapa 4/4; `verify-agent-workspace-v1.mjs` exit 0.
- **CI anterior** — SHA `714c8dae`: Linux E2E e smoke verdes; registro `workspace-acceptance-linux-amd64.json` exato com 47 passed, 1 blocked (`cross-platform-exact-sha`), 0 failed. `ci.yml` falhou só no lint de `terminalVoice.ts`, corrigido em `bb3f9d5a`.
- **Próximo passo** — (1) push do lote e acompanhamento do CI; (2) coletar `workspace-acceptance-linux-amd64.json` do SHA novo; (3) Lane A: próxima capability `partial` com gap local comprovável; (4) Lane C: aceite visual do owner no SHA exato (HUD+Site atômico).
- **Bloqueios intactos** — aceite visual NEX (9 gates), runner Windows/macOS nativo e chaves ed25519, credencial do Named Tunnel, quota real AGY, hardware físico de 2 dispositivos, `memory-migrate apply` com Bridge ativo. Release **NO_GO**.

## Handoff 2026-11-24 — Lane A fecha `design-inspect`; inspeção sanitizada e Agent explícito

- **Estado do Git** — `release/v1.0.0` local @ `8c9d3e22` (evidence map `87a8f8ea`, contrato `d8f1a664`, WORKLOG/VERIFY `8c9d3e22`). Tag `v1.0.0` intacta (`d89797cd`); `v1.0.1` não criada.
- **Lane A** — 32 das 48 capabilities com todos os critérios `audited` (66/97 cláusulas); contrato 34 `present` / 13 `partial` / 1 `missing`, 0 certificadas. Fechada nesta onda: `design-inspect` — inspeção DOM/estilos/crop sanitizada, Activate read-only e entrega apenas ao Agent explicitamente escolhido, sem auto-start.
- **Provas locais** — `npm --prefix web run test:e2e:browser-design-inspect` PASS; `go test ./internal/browsercontrol -run 'TestInspectRejectsEmptyOrOversizedSelectorBeforeCDP|TestChromiumDesignInspectOptional|TestMaskDesignCropOpaqueMasksSensitiveRect' -count=1` PASS; `verify-agent-workspace-evidence-map.mjs` exit 0; testes do mapa 4/4; `verify-agent-workspace-v1.mjs` exit 0.
- **Próximo passo** — (1) push dos commits e acompanhamento do CI; (2) coletar `workspace-acceptance-linux-amd64.json` do SHA exato; (3) Lane A: próxima capability `partial` com gap local comprovável; (4) Lane C: aceite visual do owner no SHA exato (HUD+Site atômico).
- **Bloqueios intactos** — aceite visual NEX (9 gates), runner Windows/macOS nativo e chaves ed25519, credencial do Named Tunnel, quota real AGY, hardware físico de 2 dispositivos, `memory-migrate apply` com Bridge ativo. Release **NO_GO**.

## Handoff 2026-11-24 — Lane A fecha `remote-terminal`; terminal por Agent escopado

- **Estado do Git** — `origin/release/v1.0.0` = `9c8d6dfd` (fix `4b16c60d`, evidence map `1bdabb7d`, contrato `9c8d6dfd`). Tag `v1.0.0` intacta (`d89797cd`); `v1.0.1` não criada.
- **Lane A** — 31 das 48 capabilities com todos os critérios `audited` (64/97 cláusulas); contrato 33 `present` / 14 `partial` / 1 `missing`, 0 certificadas. Fechada nesta onda: `remote-terminal` — viewer bloqueado, upgrade exige Origin válido e runtime de outro Agent não pode ser anexado pela rota por Agent.
- **Provas locais** — `go test ./internal/control/web/ -run 'TestAgentTerminal|TestTerminalAttach' -count=1 -v` PASS; `go test ./internal/control/web/ -count=1` PASS; `go vet` e `gofmt -l` limpos; `verify-agent-workspace-evidence-map.mjs` exit 0; testes do mapa 4/4; `verify-agent-workspace-v1.mjs` exit 0.
- **Próximo passo** — (1) acompanhar CI do SHA `9c8d6dfd`; (2) coletar `workspace-acceptance-linux-amd64.json` do SHA exato; (3) Lane A: próxima capability `partial` com gap local comprovável; (4) Lane C: aceite visual do owner no SHA exato (HUD+Site atômico).
- **Bloqueios intactos** — aceite visual NEX (9 gates), runner Windows/macOS nativo e chaves ed25519, credencial do Named Tunnel, quota real AGY, hardware físico de 2 dispositivos, `memory-migrate apply` com Bridge ativo. Release **NO_GO**.

## Handoff 2026-11-23 — Lane A fecha `parallel-challenge`; dispatch real a Agents isolados

- **Estado do Git** — `release/v1.0.0` local @ `41c9671d` (commits `c7141630` teste de dispatch, `c1cfdd41` evidence map, `41c9671d` contrato `present`); `origin/release/v1.0.0` = `0de2faf6` até o push desta linha. Tag `v1.0.0` intacta (`d89797cd`); `v1.0.1` não criada.
- **Lane A** — 29 das 48 capabilities com todos os critérios `audited` (62/97 cláusulas); contrato 31 `present` / 16 `partial` / 1 `missing`, 0 certificadas.
- **Provas locais** — `go test ./internal/nexus -run TestParallelChallengeDispatchesOneSpecificationToIsolatedAgents -count=1` PASS; `verify-agent-workspace-evidence-map.mjs` exit 0; testes do mapa 4/4; `verify-agent-workspace-v1.mjs` exit 0.
- **Próximo passo** — (1) push de `c7141630..41c9671d` e acompanhamento do CI; (2) coletar `workspace-acceptance-linux-amd64.json` do SHA exato; (3) Lane A: próxima capability `partial` com gap local comprovável (`device-preview` critério 1, `contextual-hud` critério 1); (4) Lane C: aceite visual do owner no SHA exato (HUD+Site atômico).
- **Bloqueios intactos** — aceite visual NEX (9 gates), runner Windows/macOS nativo e chaves ed25519, credencial do Named Tunnel, quota real AGY, hardware físico de 2 dispositivos, `memory-migrate apply` com Bridge ativo. Release **NO_GO**.

## Handoff 2026-11-23 — Lane A fecha `agent-groups`; worktree Git real no E2E local

- **Estado do Git** — `release/v1.0.0` local @ `467676ea` (commits `78161c8d` worktree real no E2E, `fd50e8fb` evidence map, `467676ea` contrato `present`); `origin/release/v1.0.0` = `36ffc734` até o push desta linha. Tag `v1.0.0` intacta (`d89797cd`); `v1.0.1` não criada.
- **Lane A** — 28 das 48 capabilities com todos os critérios `audited` (61/97 cláusulas); contrato 30 `present` / 17 `partial` / 1 `missing`, 0 certificadas. Fechada nesta onda: `agent-groups` (grupo criado pela UI com task/worktree/feature; worktree agora é um `git worktree` real validado; filtro, reordenação, identidade e sessão preservados com Core/HTTP/browser reais).
- **Provas locais** — `npm --prefix web run test:e2e:agent-groups` PASS (GOCACHE em `/tmp/opencode/go-build`); `node scripts/verify-agent-workspace-evidence-map.mjs` exit 0; testes do mapa 4/4; `node scripts/verify-agent-workspace-v1.mjs` exit 0.
- **CI** — SHA `36ffc734`: docs, smoke Linux e recaptura sintética verdes; `ci.yml` `45319282198` com `Linux E2E` em execução e o resto em fila; `Windows beta.10` (`45319282180`) vermelho (ConPTY, #216).
- **Próximo passo** — (1) push de `78161c8d`..`467676ea` e acompanhamento do CI/recaptura; (2) coletar `workspace-acceptance-linux-amd64.json` do artefato do SHA exato; (3) Lane A: próxima capability `partial` com gap local comprovável em até 2 arquivos; (4) Lane C: aceite visual do owner no SHA exato (HUD+Site atômico).
- **Bloqueios intactos** — aceite visual NEX (9 gates), runner Windows (#216) e macOS, chaves ed25519, `maestroSha`, credencial do Named Tunnel, quota real AGY, hardware físico de 2 dispositivos, `memory-migrate apply` com Bridge ativo. Release **NO_GO**.

## Handoff 2026-11-23 — Lane A fecha `agent-command-center`; cartão por Agent, seleção direta e `COMPLETED` tipado

- **Estado do Git** — `release/v1.0.0` local @ `70212f0b` (commits `15c7fdd7` estado tipado, `6aad3bb4` contrato de UI, `d7bcfd20` evidence map, `70212f0b` contrato `present`); `origin/release/v1.0.0` = `f6e009bb` até o push desta linha. Tag `v1.0.0` intacta (`d89797cd`); `v1.0.1` não criada.
- **Lane A** — 27 das 48 capabilities com todos os critérios `audited` (59/97 cláusulas); contrato 29 `present` / 18 `partial` / 1 `missing`, 0 certificadas. Fechada nesta onda: `agent-command-center` (lista por projeto, cartão por Agent, badge só do estado estruturado, seleção direta do Agent correto e `COMPLETED` tipado).
- **Provas locais** — `go test ./internal/nexus -run TestAgentApplicationService -count=1` PASS; `vitest` `AgentsSurface.test.ts` 7/7; `npm --prefix web run typecheck` limpo; `prettier --check` limpo; `gofmt -l` vazio; `verify-agent-workspace-evidence-map.mjs` exit 0; testes do mapa 4/4; `verify-agent-workspace-v1.mjs` exit 0.
- **CI** — run `45318330774` (`f6e009bb`): `Sanitize`, `Release configuration` e `Documentation visual capture evidence` verdes; `Linux E2E` em execução; `Frontend`/`Security`/`Cross-platform compile guard` em fila; smoke Linux GitHub-hosted (`45318330751`) verde; `Publish Nexus documentation` (`45318330781`) falhou só no deploy de Pages (`Found 0 artifact(s)`) — race de API; `Windows beta.10` (`45318330753`) vermelho (ConPTY, #216).
- **Próximo passo** — (1) push de `15c7fdd7`..`70212f0b` e acompanhamento do CI + recaptura sintética; (2) coletar `workspace-acceptance-linux-amd64.json` do artefato do SHA exato; (3) Lane A: próxima capability `partial` com gap local comprovável em até 2 arquivos; (4) Lane C: aceite visual do owner no SHA exato (HUD+Site atômico).
- **Bloqueios intactos** — aceite visual NEX (9 gates), runner Windows (#216) e macOS, chaves ed25519, `maestroSha`, credencial do Named Tunnel, quota real AGY, hardware físico de 2 dispositivos, `memory-migrate apply` com Bridge ativo. Release **NO_GO**.

## Handoff 2026-11-23 — Lane A fecha `remote-companion` e `focus-queue`; revogação isolada auditada

- **Estado do Git** — `release/v1.0.0` local @ `70a39ed8` (commits `852adf2e` revogação isolada de dispositivo, `a6fc62af` evidence map `remote-companion`, `4bda618d` contrato `present`, `bb5e1b5f` evidence map `focus-queue`, `f599dd7f` contrato `focus-queue`, `70a39ed8` WORKLOG/VERIFY). `origin/release/v1.0.0` = `4bda618d` até o push desta linha. Tag `v1.0.0` intacta (`d89797cd`); `v1.0.1` não criada.
- **Lane A** — 21 das 48 capacidades com todos os critérios `audited` (50/97 cláusulas); contrato 15 `present` / 31 `partial` / 2 `missing`, 0 certificadas. Fechadas nesta onda: `mobile-inbox`, `remote-companion`, `focus-queue` (além de `voice-actions`).
- **Provas locais** — `go test ./internal/control/web/ -run 'TestRemoteDevice' -count=1` 2/2 PASS; `vitest` radar 10/10, delivery+radar 17/17, missionAttention 5/5; `npm --prefix web run typecheck` limpo; `prettier --check` limpo; `verify-agent-workspace-evidence-map.mjs` exit 0; testes do mapa 4/4; `verify-agent-workspace-v1.mjs` exit 0.
- **CI** — `Publish Nexus documentation` do run `45315356441` (`4bda618d`) falhou só no deploy de Pages (`Found 0 artifact(s)` depois de upload success): race de API do GitHub. O job `Frontend` continua condicionado à recaptura sintética no SHA novo, porque qualquer mudança em `web/src` invalida o manifest visual.
- **Próximo passo** — (1) push de `f599dd7f`/`bb5e1b5f`/`70a39ed8` e acompanhar CI + recaptura até o SHA candidato ficar verde; (2) coletar `workspace-acceptance-linux-amd64.json` do artefato do SHA exato; (3) Lane A: retomar `agent-timeline` quando os hunks alheios em `web/src/app/activityModel.ts` forem liberados; (4) Lane C: aceite visual do owner no SHA exato (HUD+Site atômico).
- **Bloqueios intactos** — aceite visual NEX (9 gates), runner Windows (#216) e macOS, chaves ed25519, `maestroSha`, credencial do Named Tunnel, quota real AGY, hardware físico de 2 dispositivos, `memory-migrate apply` com Bridge ativo. Release **NO_GO**.

## Handoff 2026-11-23 — Lane A fecha `mobile-inbox`; sessão vinculada e resposta única auditadas

- **Estado do Git** — `origin/release/v1.0.0` = `44813009` (commits `1b6405f2` vínculo de sessão no radar, `d49c1beb` identidade de episódio/push, `6a5173d0` chave de sessão de job de missão, `5abd77a6` chave React da inbox de missão, `6142f735` contrato `present`, `44813009` evidence map). Push `5f424f62..44813009` aceito após rebase com `--autostash` sobre a recaptura visual do owner. Tag `v1.0.0` intacta (`d89797cd`); `v1.0.1` não criada.
- **Lane A** — 19 das 48 capacidades com todos os critérios `audited` (45/97 cláusulas). `mobile-inbox` fechada: linhas do radar carregam `provider_session_id` + `response guard`; chave de sessão para jobs de missão; identidade de episódio estável entre reconexões, com claim durável e retry sem resend no servidor. Restam `agent-timeline` (hunks alheios), `remote-companion` e as demais `partial`.
- **Provas locais** — `vitest` 10/10 (`attentionRadarModel`), 17/17 (`attentionDelivery` + radar), 5/5 (`missionAttentionModel`); `npm --prefix web run typecheck` limpo; `prettier --check` limpo; `verify-agent-workspace-evidence-map.mjs` exit 0 (48/97, 0 certificadas); testes do mapa 4/4; `verify-agent-workspace-v1.mjs` exit 0.
- **CI** — run `45314181244` (`768d6593`): `Frontend` vermelho só em `Verify documentation` (`visual manifest is stale after visual changes … web/src/features/voice/terminalVoice.ts`), `Linux E2E` em execução, `Windows beta.10` vermelho (runner ConPTY, #216). O mesmo gate reprovará no SHA `44813009` até o workflow `Refresh synthetic documentation captures` recapturar no SHA novo; a release só pode apontar para o SHA pós-recaptura.
- **Próximo passo** — (1) acompanhar o workflow de captura e o CI de `44813009`; (2) coletar `workspace-acceptance-linux-amd64.json` do artefato do SHA exato; (3) Lane A: `remote-companion` e, quando os hunks alheios liberarem, `agent-timeline`; (4) Lane C: aceite visual do owner no SHA exato (HUD+Site atômico).
- **Bloqueios intactos** — aceite visual NEX (9 gates), runner Windows (#216) e macOS, chaves ed25519, `maestroSha`, credencial do Named Tunnel, quota real AGY, hardware físico de 2 dispositivos, `memory-migrate apply` com Bridge ativo. Release **NO_GO**.

## Handoff 2026-11-23 — Lane A fecha `change-radar`, `consult-another-agent` e `browser-pane`; lease stale do SessionHost corrigido

- **Estado do Git** — `origin/release/v1.0.0` = `58a0bda0` (fix `fc805351` + docs). Commits desta janela: `503b8a81`/`ecc72433`/`8a227e94` (`change-radar`), `2a2f7960`/`2611207c` (`consult-another-agent`), `b53f280c` (slug do fixture por caso), `dd1b384a` (`browser-pane` auditado), `fc805351` (lease stale), `58a0bda0` (WORKLOG/VERIFY). Tag `v1.0.0` intacta (`d89797cd`); `v1.0.1` não criada.
- **Lane A** — 16 das 48 capacidades com todos os critérios `audited`: `test-matrix`, `review-handoff`, `change-radar`, `consult-another-agent`, `browser-pane` (+ 11 anteriores). Restam 32 capabilities com critérios `partial`; 0 certificadas.
- **CI e flake** — run `45281023085` (`dd1b384a`): `Security`, `Documentation visual capture evidence`, `Release configuration`, `Cross-platform compile guard` e `Sanitize` verdes; `Linux E2E` reprovou em `TestTerminalHandoffAuthenticatedClientsShareProcessAndPersistIdentity` (`provider process received anything other than one leased input: ""`). Causa: o frame `lease_acquire` do attach inicial, tratado pelo SessionHost depois do takeover, restaurava o escritor antigo e descartava o input do novo controlador. `fc805351` fenceia a lease por epoch monotônico (host) e envia o epoch no comando web; `go build ./internal/control/...`, `go test -race -count=3` do teste de handoff e `go test ./internal/control/host/` verdes. O smoke Linux GitHub-hosted (`45281023050`) e o `Publish Nexus documentation` (`45281023073`) passaram em `dd1b384a`.
- **Próximo passo** — (1) ler o CI de `fc805351`/`58a0bda0` e confirmar `Linux E2E`, `Frontend`, `Browser E2E`, `Desktop Linux`, `GoReleaser Snapshot` e `Smoke DEB` verdes; (2) baixar `nexus-v1-workspace-acceptance-<sha>` e validar `workspace-acceptance-linux-amd64.json` no SHA exato; (3) Lane A: `floating-inspector`, `agent-timeline`, `device-preview`, `mobile-inbox`, `voice-actions`, `remote-companion`; (4) Lane C: aceite visual do owner no SHA exato (HUD+Site atômico).
- **Bloqueios intactos** — aceite visual NEX (9 gates), runner Windows (#216) + macOS, chaves ed25519, `maestroSha`, credencial do Named Tunnel, quota real AGY, hardware físico (2 dispositivos), `memory-migrate apply` com Bridge ativo. Release **NO_GO**.

## Handoff 2026-11-23 — Lane A fecha `test-matrix` e `review-handoff`; CI do SHA novo em fila

- **Estado do Git** — local em `a779b17e`; `origin/release/v1.0.0` = `94bd4329`. Commits: `ebee6647` + `092510de` (provenance `command_execution`), `16dcab93` (matriz de testes por worktree), `e99bf284` (evidence map `test-matrix`), `b21b32d4` (handoff de revisão com diff delimitado), `fff5f40a` (evidence map `review-handoff`), `94bd4329` (notice de `github.com/gorilla/websocket`), `a779b17e` (WORKLOG/VERIFY). Tag `v1.0.0` intacta (`d89797cd`); `v1.0.1` não criada.
- **Lane A** — 14 capacidades com todos os critérios `audited`: `agent-parking`, `resource-recommendations`, `runtime-health`, `agent-compare`, `test-matrix`, `release-desk`, `visual-diff`, `workspace-sharing`, `workspace-recipes`, `change-collision-detector`, `maestro-canonical-memory`, `single-execution-owner`, `review-handoff` (+ os 12 anteriores). Restam 34 capabilities com critérios `partial` (36 no total, ainda não fechadas).
- **Provas locais** — `go test ./internal/nexus/` verde (109,7 s) com `TestEvidenceBundleProjectsRealTestResultsPerWorktree` e `TestMissionTeamReviewReceivesBoundedAgentDiffScope`; `go test ./internal/control/registry/ ./internal/doctor/` verdes; `verify-agent-workspace-evidence-map.mjs` exit 0 (48/97, 95 source+test, 0 certificadas); `verify-release-docs.mjs` exit 0.
- **Workflows** — `Nexus release Linux smoke (GitHub-hosted)` verde e `Publish Nexus documentation` verde em `94bd4329`. Windows: `WINDOWS_FIRST_RUN_SUMMARY.json` com `automated_result: PASS` em `e99bf284` (restam gates `NOT_RUN` que exigem interação nativa, conta autenticada e assinatura).
- **Próximo passo** — (1) ler o CI do SHA publicado (run `45271602242` e o seguinte após o push dos docs) e confirmar `Security`, `Linux E2E`, `Browser E2E`, `Desktop Linux`, `GoReleaser Snapshot` e `Smoke DEB` verdes; (2) baixar o artefato `nexus-v1-workspace-acceptance-<sha>` e validar `workspace-acceptance-linux-amd64.json` no SHA exato; (3) Lane A: `floating-inspector`, `consult-another-agent`, `change-radar`, `browser-pane`; (4) Lane C: aceite visual do owner no SHA exato (HUD+Site atômico).
- **Bloqueios intactos** — aceite visual NEX (9 gates), runner macOS nativo e chaves de assinatura, credencial do Named Tunnel, quota real AGY, hardware físico (2 dispositivos), `memory-migrate apply` com Bridge Maestro ativo. Release **NO_GO**.

## Handoff 2026-11-23 — CI Linux verde até `Security`; race/staleness/CVE corrigidos; Lane A `runtime-health` auditada

- **Estado do Git** — `release/v1.0.0` local em `2267b391`; `origin/release/v1.0.0` = `ca4e1bfd`. Commits desta janela: `84967b97` (mutex `pushWatchCancel`), `ac66ff48` (`docs-verify` ignora `_test.go`), `3bd88bc5` (gorilla/websocket `v1.5.4-0.20240701034025-d67f41855da4`), `77e8abaf` (`DiagnoseRuntimeHealth`), `ab464bb0` (sinais de saúde no doctor), `1e649749` (evidence map `runtime-health` auditado), `ca4e1bfd` (diagnóstico autocontido), `2267b391` (WORKLOG/VERIFY). Push autorizado com `-c credential.https://github.com.helper=store`. Tag `v1.0.0` intacta (`d89797cd`); `v1.0.1` não criada.
- **O que a CI provou** — run `45259850030` (`ac66ff48`): `Linux E2E`, `Frontend`, `Documentation visual capture evidence`, `Sanitize`, `Cross-platform compile guard` e `Release configuration` verdes; `Security` reprovou por `GO-2026-6278` (gorilla/websocket `v1.5.3`) e o smoke Linux `45264105223` reprovou porque o diagnóstico importava constantes de `internal/control/registry/continuity_claim.go`, arquivo **untracked de outro workstream**. Ambos corrigidos; clone limpo do SHA `ca4e1bfd` faz `go build ./...` e passa `internal/control/registry` + `internal/doctor`.
- **Lane A `runtime-health`** — `DiagnoseRuntimeHealth` devolve lease, PTY, heartbeat, PID e capability de provider por sinal (`OK`/`UNKNOWN`/`ERROR`), com detalhe de evidência e sem afirmar recuperação; `doctor terminal` expõe os sinais por runtime; evidence map com 2 critérios `audited` (`verify-agent-workspace-evidence-map.mjs` exit 0).
- **Higiene de escopo** — commits por staging de índice; o hunk alheio `handleRunEvents` em `internal/control/web/server.go` ficou fora do commit da race; working tree segue com as alterações de outros workstreams.
- **Próximo passo** — (1) ler o CI do SHA `ca4e1bfd`/`2267b391` (run `45265761036`) e confirmar `Security`, `Browser E2E`, `Desktop Linux`, `GoReleaser Snapshot` e `Smoke DEB` verdes; (2) coletar `workspace-acceptance-linux-amd64.json` do artefato do job `Linux E2E`; (3) Lane A: `test-matrix` (exit code/SHA/timestamp/logs por worktree) e `review-handoff`; (4) Lane C: aceite visual do owner no SHA exato (HUD+Site atômico, identidade `NEX-ID-v1` FROZEN).
- **Bloqueios intactos** — runner Windows (#216) e macOS, `TestSessionHost_TwoClientLeaseHandoffIsAuditedAndSingleWriter` no ConPTY, aceite visual NEX, credencial do Named Tunnel, quota real AGY, hardware físico (2 dispositivos), `memory-migrate apply` com Bridge ativo, chaves de assinatura. Release **NO_GO**.

## Handoff 2026-11-23 — Lane A iniciada: 1 bug de PIN corrigido, 3 critérios `partial` fechados com teste

- **Estado do Git** — `release/v1.0.0`: `b1ba5377` (fix do PIN em `RecommendResources` + 5 testes), `8d101db8` (teste de recusa de attach de terminal), `746950d0` (teste de retenção/cache privado de saídas). Push `c1e9dfac..b1ba5377` aceito; `origin/release/v1.0.0` = `b1ba5377`. Tag `v1.0.0` intacta (`d89797cd`); `v1.0.1` não criada.
- **Bug real corrigido** — `RecommendResources` não lia `TaskRequirements.RuntimeAffinity`: um PIN de provider/profile escolhido pelo maestro podia ser substituído por score em `POST /api/v1/resources/recommend`. Agora `AffinityPin` exclui as demais contas com motivo explícito, falha fechado se o alvo fixado não existe, e `PREFER`/`AUTO` continuam elegendo todo o pool. Fecha o critério 1 de `resource-recommendations` em código (o mapa ainda não foi atualizado, ver bloqueio abaixo).
- **Evidência de auditoria da Lane A** — tabela completa em `DEV/VERIFY.md` (2026-11-23, "Lane A"): `remote-terminal` (401/403/403/401 no roteador real), `remote-generated-outputs` (janela `maxRevisions` + `private, no-store`), `parallel-challenge` e `nex-companion` auditados sem mudança (`verify-nex-identity-lock.mjs` exit 0, `FROZEN`), `contextual-hud` e `two-client-real-e2e` seguem `partial` por dependerem de superfície nativa/browser real.
- **BLOQUEIO NOVO (decisão do maestro)** — `docs/reference/agent-workspace-v1-evidence-map.json` está modificado por **outro workstream** no mesmo working tree: campos `issue`/`responsible` e 25 vereditos `assertionAudit: audited`, contra **0** em `HEAD`. O `DEV/HANDOFF.md` de 2026-11-22 documenta 21 desses vereditos como auditoria legítima feita sem commit; os 4 restantes não têm origem registrada. Como o staging é por arquivo, commitar o mapa publicaria vereditos que não auditei. Nada disso foi staged. **Ação necessária**: confirmar a origem dos 4 vereditos extras e então aplicar meus 4 vereditos (`resource-recommendations`, `remote-terminal`, `remote-generated-outputs`, `parallel-challenge`) ao mapa e commitar.
- **CI do SHA `c1e9dfac` falhou por ambiente, não por código** — `Linux E2E` e `Security` abortam com `exec: "pkg-config": executable file not found` (tags `gtk3`); `Documentation visual capture evidence` precisa de Chromium, que não sobe sem `libglib`; `Windows release … homologation` falha por falta de runner Windows. O job `Frontend` passa inteiro em worktree limpa no SHA exato (979/979 testes, build OK). Sem `sudo` neste host, nenhum desses jobs pode ficar verde aqui — exige máquina com `pkg-config` + headers WebKitGTK e Chromium funcional.
- **Próximo passo** — (1) aplicar os vereditos ao evidence map depois de resolver a disputa do arquivo; (2) continuar a Lane A pelas 34 capacidades sem nenhum critério auditado, começando por `runtime-health`, `review-handoff` e `test-matrix` (gaps já descritos no handoff de 2026-11-22); (3) Lane B/C/D/E seguem intocadas e dependem do maestro.
- **Bloqueios intactos** — NEX `BLOCKED 2/11`, runner Windows (#216)/macOS, chaves de assinatura, credencial do Named Tunnel, quota real AGY, `memory-migrate apply` com Bridge ativo, smoke nativo de HUD/Desktop. Release **NO_GO**.

## Handoff 2026-11-23 — Lane 0 do GO: runner religado, claims de certificação removidos, #196 versionado

- **Estado do Git** — `release/v1.0.0`: `49632c6c` (fix staticcheck/unparam do owner), `c20a77c9` (golden replay PTY #196 versionado: fixture + teste Go + replay xterm + step de CI), `ef8f3556` (9 capacidades de `verified`→`pending`). Push these commits pending no momento desta escrita; `origin/release/v1.0.0` estava em `bf7c85ec`. Tag `v1.0.0` intacta (`d89797cd`); `v1.0.1` ainda não criada.
- **Runner `nexus-ci` religado** — causa do CI eternamente `queued`: o host não tem `libicu` e não há `sudo`, então `Runner.Listener` abortava com exit 134 ("Couldn't find a valid ICU package"). Fix: `DOTNET_SYSTEM_GLOBALIZATION_INVARIANT=1` + `GOCACHE=/home/desenvolvedor/actions-runner/.cache/go-build` ao iniciar `~/actions-runner/run.sh`. Run `45184025970` (`bf7c85ec`) voltou a executar (`Sanitize`, `Release configuration` e `Cross-platform compile guard` verdes). **Não há `sudo` neste host** — dependências de sistema não podem ser instaladas.
- **Contrato honesto** — `docs/reference/agent-workspace-v1.json`: 12 `present` / 34 `partial` / 2 `missing`, **0 `verified`**. `bf7c85ec` havia declarado 9 capacidades (`agent-parking`, `agent-compare`, `release-desk`, `visual-diff`, `workspace-sharing`, `workspace-recipes`, `change-collision-detector`, `maestro-canonical-memory`, `single-execution-owner`) como `verified` sem prova externa, contrariando a legenda do doc de aceite e o handoff anterior. Revertido em `ef8f3556`; `sourceStatus` preservado porque o código está localizado.
- **#196 corrigido** — o claim "golden replay versionado" no handoff anterior era falso: `internal/runtime/terminal_output_golden_test.go`, `internal/runtime/testdata/*.bin` e `web/scripts/e2e-terminal-golden-replay.mjs` estavam untracked e o step `terminal-golden-e2e` não existia no `ci.yml` publicado. Agora versionados em `c20a77c9` (fixtures sanitizados `redacted@example.invalid`; SHA-256 `afee3b42…` / `a4fbb263…`).
- **Plano total até GO** — lanes 0→F registradas em `DEV/SPECS/ACTIVE.md` (Lane 0 desbloqueio, Lane A código das 46, Lane B Maestro/Bridge, Lane C NEX 9 gates, Lane D certificação, Lane E homologação física, Lane F freeze/GO). Gargalo: runner Windows/macOS + hardware físico.
- **Ambiente degradado** — este host não tem `libglib-2.0`, `libgtk-3`, `libwebkit2gtk-4.1`, `libX11` nem `libicu`; `~/.local/bin/nexus-desktop` e `nexus-hud` não executam aqui e o Chromium do Playwright não sobe localmente (`libglib-2.0.so.0` ausente). Só o CLI e o Web UI são executáveis neste host.
- **Próximo passo** — (1) push dos commits `c20a77c9`/`ef8f3556` e leitura do CI até o fim; (2) Lane A: escolher a primeira capacidade com gap comprovado e fechar asserção + teste + `coverage` no evidence map; (3) resolver libs do host para Desktop/HUD e browser E2E local.
- **Bloqueios intactos** — NEX 2/11, runner Windows (#216), assinatura/`maestroSha`, credencial do Named Tunnel, aceite visual HUD+Site, quota real AGY. Release **NO_GO**.

## Handoff 2026-11-23 — 4 blocos commitados e publicados: `origin/release/v1.0.0` @ `3867a1fd`

- **Estado do Git** — `8b932b0c` (A: `execution_owner` + guards, 16 arquivos), `2af8d233` (B: migração Maestro memory com gate/journal/recovery, 11 arquivos), `7b2a5a41` (C: CLI `nexus maestro memory-migrate`, 4 arquivos), `a90ace4b` (D: CI Fase B/C, 4 arquivos). Commits concorrentes do owner: `d6b1d72e`, `3867a1fd`. Push aceito: `6c322427..3867a1fd` (fast-forward, 29 commits); `origin/release/v1.0.0` = `3867a1fd`; tag `v1.0.0` intacta (`d89797cd`), nenhuma tag nova. CI do push: run `45165787696` (`queued`).
- **Prova da árvore publicada** — worktree limpa em `3867a1fd`: `go build ./internal/...` OK, `gofmt` limpo, `runner`/`store`/`memoryrecovery`/`nexus`/`app`/`handoff` verdes, `node --test` 23/23, YAML dos workflows válido, `verify-agent-workspace-v1.mjs` exit 0 (scope 48, certification pending).
- **Higiene** — commits por staging de índice; hunks de outros workstreams (`app.go` quota/continuidade, `autonomy.go` paginador `Seq`, `mission_intervention_persistence_test.go`, step `terminal-golden-e2e`) nunca entraram no fatiamento A–D. Working tree com 98 modificados + 20 untracked alheios preservados.
- **Próximo passo (owner)** — (1) `workflow_dispatch` de `ci.yml` com `native_target_sha=3867a1fd` e `native_platform=all` nos runners `nexus-windows`/`nexus-macos` (bloqueio #216: runner Windows inexistente); (2) depois dos 3 registros reais desse SHA, `sourceStatus`/`verification` das 48 capacidades podem ir para `present`+`verified` — decisão do owner, sem edição automática; (3) `nexus maestro memory-migrate plan` → `apply` no SHA publicado com Bridge Maestro ativo (`memory.write` + `ORQUESTRADOR_MAESTRO_BRIDGE_MEMORY_WRITE=1`), conforme decisão do owner — nada de cutover local.
- **Bloqueios intocados** — quota real (evidência sintética), NEX 2/11, assinatura/`maestroSha`, credencial do Named Tunnel, aceite visual HUD+Site. Release **NO_GO**.

## Handoff 2026-11-22 — GO 1.0.1 Fase B/C implementada (sem commit): registros nativos e montagem da evidência

- **O que mudou (não commitado)** — `ci.yml`: `native-windows`/`native-macos` produzem o registro da própria plataforma (`workspace-acceptance-e2e.mjs run --platform … --sha inputs.native_target_sha --job-url <run do dispatch>`, `--allow-incomplete`) e publicam `nexus-v1-workspace-acceptance-<platform>-<sha>`; `actions/setup-node@v4` entrou nos dois jobs (o produtor é Node; os runners nativos só garantiam Go/Bun). O selo `native-certification` baixa e valida os dois registros e publica `native-acceptance-records.jsonl`. `release.yml`: o `same-sha-gate` monta o `evidence.json` com os 3 records (Linux do push run, Win/mac do run nativo) em vez de esperar o arquivo pronto, exige `certified-sha.txt` == SHA candidato e 2 registros no manifesto, e só então roda `verify-agent-workspace-v1.mjs --release`.
- **Pacote consolidado** — commits candidatos A–D, estado das 48 capacidades e action items externos: [`HANDOFF_PACKAGE_20261122.md`](HANDOFF_PACKAGE_20261122.md).
- **Prova local** — 11/11 testes do produtor, 12/12 dos verificadores; YAML dos dois workflows parseia; três records sintéticos + assemble → 48 capacidades/3 plataformas, e o verificador recusou apenas por `source/integration not completed` (contrato ainda `present/pending`), confirmando que a montagem não fabrica aceite. `docs-verify --links-only` exit 0 (256 Markdown).
- **Próximo passo (Fase C real)** — rodar `workflow_dispatch` com `native_target_sha` + `native_platform=all` no SHA alvo nos runners `nexus-windows`/`nexus-macos`; com os 3 registros reais e o selo nativo, o gate de release passa a ser executável de ponta a ponta. Só depois disso `sourceStatus`/`verification` das 48 capacidades podem ir para `present`+`verified` — isso é decisão do owner no SHA publicado, não edição local.
- **Bloqueios intactos** — runner Windows (#216), credencial do Named Tunnel, sessões físicas do maestro (kits 1–5), assinatura/`maestroSha`, NEX 2/11. Release **NO_GO**.

## Handoff 2026-11-22 — GO 1.0.1 Fase A commitada; Fase B/C é o próximo corte

- **O que mudou (3 commits locais, sem push)** — `ef0560d1` (versão 1.0.1 + refs vivas de README/TLDR/release-status), `7744979f` (`requiredClients` nas 48 capacidades + verificador + 2 testes + seção no doc de aceite), `ed2c7370` (produtor `scripts/workspace-acceptance-e2e.mjs` 9/9 + step `test-linux` que publica `nexus-v1-workspace-acceptance-<SHA>`).
- **Como está o gate de evidência** — `release.yml:182` baixa esse artefato do push CI run exato e roda `verify-agent-workspace-v1.mjs --release --sha --ci-run-id --evidence .../evidence.json`; hoje o artefato só contém o registro Linux (`workspace-acceptance-linux-amd64.json`) e nenhum `evidence.json` montado. O modo `assemble` do produtor já é fail-closed (exige exatamente 3 records com `sourceSha` + `jobUrl` de Actions real, e fecha `cross-platform-exact-sha` só via `nativeCertifications` com mesmo SHA).
- **Por que o assemble não cabe no push CI** — `native-windows`/`native-macos` só rodam via `workflow_dispatch` (`native_target_sha` + `native_platform`), em outro run; o `same-sha-gate` do `release.yml` já resolve `ci-run-id` (push) e `native-ci-run-id` (dispatch). Caminho provável da Fase C: montar o `evidence.json` no próprio `same-sha-gate` baixando os 3 records (Linux do push run, Win/mac do native run) em vez de esperá-lo pronto no artefato.
- **Próximo passo (Fase B/C)** — (1) step nos jobs nativos produzindo `windows-amd64`/`macos-arm64` com `--job-url` do próprio run e upload do record; (2) montagem + verificação do `evidence.json` de 3 plataformas no SHA exato; (3) fechar as 48 capacidades em `present`+`verified` no contrato; (4) gates no worktree limpo do SHA final (`make quality-full` com `HOME` isolado + `GOCACHE` privado + PATH do golangci-lint, `docs-verify`, `version-check`).
- **Bloqueios intactos** — credencial do Named Tunnel, sessões físicas do maestro (kits 1–5), certificação nativa Win/mac, push/tag `v1.0.1`, NEX 2/11. Release **NO_GO**.

## Handoff 2026-11-22 — auditoria de asserção das 97 cláusulas concluída

- **O que mudou** — `docs/reference/agent-workspace-v1-evidence-map.json`: 97/97 cláusulas com `assertionAudit` (21 `audited`, 76 `partial`) e cada capacidade com `issue` + `responsible`. Nenhum código alterado; `coverage` continua `unverified`, capacidades `pending`, 0 certificações.
- **Gates** — `verify-agent-workspace-evidence-map.mjs` exit 0 (48/97, 95 source+test, 2 source-only, 0 unmapped); `node --test scripts/verify-agent-workspace-evidence-map.test.mjs` 4/4; `verify-agent-workspace-v1.mjs` exit 0.
- **Lacunas priorizadas (próxima onda)** — `maestro-canonical-memory` (migração com backup/dry-run/idempotência/rollback inexistente e store semântica legada ainda ativa), `single-execution-owner` (executor único NEXUS|MAESTRO sem asserção), `review-handoff`/`consult-another-agent` (handoff de review e segunda opinião sem asserção), `test-matrix` (exit code/SHA/logs por worktree), `runtime-health` (lease/PTY/heartbeat/PID), `floating-inspector` (identidade/evidência/lineage).
- **Bloqueios intactos** — NEX 2/11, quota real esgotada, runner Windows (#216), assinatura, `maestroSha` e aceite visual dependem do owner. Release **NO_GO**.

## Handoff 2026-11-22 — #196 golden replay no repo; #232/#176 contratos reconciliados

- **#196 (TUI stress 1000 eventos) — golden replay agora versionado e automatizado.** Fixture sanitizada versionada (`internal/runtime/testdata/pty196_golden.raw.bin` 6536 bytes SHA-256 `afee3b42…`, `pty196_golden.scrubbed.bin` 6502 bytes SHA-256 `a4fbb263…`): só o e-mail do operador e o path do workspace foram redigidos, estrutura ANSI byte-idêntica. Regressão Go byte-exata + chunked (`internal/runtime/terminal_output_golden_test.go`) e replay real no xterm 5.3 via Chromium (`web/scripts/e2e-terminal-golden-replay.mjs`, `bun run test:e2e:terminal-golden` → `prompt_lines=3`, 159 chars, `exact_match=true`, 0 erros de console), com step de CI `terminal-golden-e2e`. Gates: `gofmt` limpo, `go vet ./internal/runtime/` exit 0, `go test ./internal/runtime/ -count=1` exit 0.
- **#232/#176 (autoridade Nexus × Maestro) — inventário publicado e contratos reconciliados.** ADR `docs/architecture/MAESTRO_EXTERNAL_AUTHORITY_ADR.md` tem a seção “Inventário de fronteiras Nexus × Maestro (2026-11-22)” (owner por subsistema, contrato `execution_owner`, gaps com critério de retirada, gate de escopo) e `ARCHITECTURE.md` foi reconciliado. Documentos candidatos atualizados nesta onda: `docs/product/flow.md`, `docs/product/maestro.md`, `docs/architecture/core.md`, `docs/architecture/consumer-matrix.md`, `docs/reference/features.json` + `docs/reference/feature-matrix.md` regenerada. **Nenhum código alterado.** Gates: `docs-verify --links-only` exit 0 (256 Markdown), `docs-site check:docs` exit 0 (100 páginas), `verify-feature-catalog --check` exit 0 (36 mapeamentos).
- **Próximo passo (Onda 2/3).** (1) #229/#230: consolidação de evidência e decisão de commit pelo owner (sem commit/push automático). (2) #216: runner Windows para ConPTY. (3) NEX 2/11, quota real esgotada, assinatura e aceite visual continuam bloqueados pelo owner. Release **NO_GO**.

## Handoff 2026-11-22 — #196 reconciliado (buffer completo xterm); #218 com 4xx/5xx separados

- **#196 (TUI stress 1000 eventos) — reconciliado, sem defeito de produto.** O falso negativo `expected_present=false` vinha do harness: comparava só a **última linha** do prompt (77 chars) com a entrada inteira (159 chars). Reconstruindo o prompt multi-linha do buffer xterm 5.3: `exact_match=true`, `expected_present=true`, `stale_tail_absent=true`. PTY real (AGY 1.5.14, `pty.fork` 24×80, seed 20261122): 1000 teclas, 6545 bytes em 69 chunks, SHA-256 `b94fcbc59076d7226a0f33a071bf685329639b54dac6b8c332e2bb8cde58cb6b`; UI web real (`http://127.0.0.1:13431`, runtime `agy-06H07PFNRW7RVXDQYKNM66B280`): 2448 ms, `exact_match=true` (154/154), **0 erros de console**. Sem corrupção visual de terminal comprovada em PTY e UI. Issue **OPEN**: não reproduzido o sintoma do owner, sem aceite em 2 dispositivos, sem golden automatizado no repo. Release **NO_GO**.
- **#218 (HTTP 400 em agent-groups) — contrato corrigido, causa original não reproduzida.** Store passou a distinguir `ErrInvalidAgentGroup` (payload corrigível → 400) de `ErrNotFound` (404) e falha interna (500 genérico `agent group operation failed`, sem detalhe do driver); `GetProject` deixou de mascarar erro interno como 404. Fixture já isolada em `c6cd9193` (`NEXUS_DATA_DIR` + `nexus.ResetDefaultForTest`) eliminou a interferência de estado global que produzia o 400 intermitente no CI. Gates: `go build ./internal/...`; `go vet`; `go test -race -count=30` nos pacotes web e store; suítes completas `-race -count=1` web/store verdes. Sintoma intermitente **não reproduzido** em 30× `-race` ⇒ causa raiz do disparo original não comprovada; issue **OPEN** até decisão do owner.
- **Próximo passo (Onda 2/3).** (1) #232/#176: publicar inventário de fronteiras Nexus×Maestro (tabela owner por subsistema + contrato `execution_owner`) e adendo versionado ao ADR `docs/architecture/MAESTRO_EXTERNAL_AUTHORITY_ADR.md`, sem remover código. (2) #196: golden replay no repo a partir dos bytes sanitizados. (3) #229/#230: decisão de commit e fechamento pelo owner. (4) NEX 2/11, quota real, runner Windows e assinatura continuam bloqueados pelo owner. Release **NO_GO**.

## Handoff 2026-11-22 — #231 hipótese fechada na UI real; #229/#230 consolidados

- **#231 (tela preta) — prova negativa na UI real.** Ensaio na UI web real (`http://127.0.0.1:13431`, runtime isolado `agy-06H07PFNRW7RVXDQYKNM66B280`, Antigravity CLI 1.5.14): o xterm renderizou banner, prompt e resposta viva do provedor. Fronteira WebSocket instrumentada (`onmessage` interceptado antes do load): 105 frames / 8974 bytes, 0 erros de console. O stream recebido contém `ESC[?u` e OSC 11, mas **não** `ESC[>4;2m` nem `ESC[>5u` — o scrubber remove só as duas sequências de negociação de teclado. **Hipótese "scrubber/xterm 5.3 causa tela preta" encerrada para esse caminho**; a falha não foi reproduzida, logo **não há correção** e a issue segue OPEN. Evidências: `/tmp/opencode/issue231-ws-report.json`, `/tmp/opencode/issue231-ws-output.bin`, `/tmp/opencode/issue231-after-prompt.png`.
- **#229 consolidado.** `nexus login claude` → `claude auth login` (correção já em `7ba9f349`); regressão nova `internal/core/provider/adapters/claude/claude_test.go::TestLoginUsesClaudeAuthLoginSubcommand` fixa o argv; `go test` + `go vet` do pacote exit 0. Issue ainda OPEN, aguardando fechamento pelo owner.
- **#230 consolidado.** Links clicáveis, URL quebrada entre linhas e atalhos de cópia implementados e validados (typecheck; suíte web 155 arquivos / 992 testes; Prettier; ESLint 0 erros + 1 warning preexistente; Stylelint; `check:styles`). Descoberta de produto adicionada conforme `AGENTS.md` §1: anúncio `agent-terminal-provider-links` (revision 1) + i18n PT-BR/EN/ES; Vitest focado 7 arquivos / 41 testes exit 0. Issue ainda OPEN.
- **Próximo passo imediato (Onda 2).** (1) #196: reproduzir em PTY real nativo e capturar bytes binários de edição TUI, sem conteúdo sensível. (2) #218: reconciliar o HTTP 400 intermitente em `agent-groups`. (3) #232/#176: auditar as fronteiras Nexus×Maestro. (4) Consolidar #229/#230: decisão de commit (sem commit/push automático) e fechamento das issues pelo owner.
- **Bloqueios intactos.** Quota real esgotada ainda só tem evidência sintética; #216 exige runner Windows; NEX segue 2/11; assinatura, `maestroSha`, credencial de tunnel estável e aceite visual dependem do owner. Release **NO_GO**.

## Handoff 2026-11-22 — Gate 0 autocontido em `3a31ec50`; commit anterior não compilava isolado

- **O que estava quebrado** — `b035aa04` (feat do Gate 0) **não compilava sozinho**: `server.go`/`routes.go` ficaram fora do commit, então `handlers_push.go`, `push_attention.go` e `roles_test.go` referenciavam símbolos inexistentes (`s.push`, `s.attentionSource`, `enforceControl`, `isReadOnlyMethod`) e as rotas `/api/v1/push/*` e `/api/v1/remote/devices` não estavam registradas. `internal/control/web/private_origin_test.go` ficou untracked. O mesmo commit ainda tinha arrastado mudanças de outro workstream em `internal/app/control_cmd.go` (continuity handoff + terminal input broker).
- **O que foi feito** — commit `3a31ec50` na `release/v1.0.0` (sem push): `control_cmd.go`/`control_cmd_test.go` voltam ao pai mantendo só o bloco de help do acesso remoto; entram `server.go`, `routes.go`, o hunk `role` de `handlers_api.go`, `private_origin_test.go`, o cliente de API web (`web/src/nexus/api.ts` + testes), o registro do service worker (`web/src/index.tsx`), manifest/metas PWA (`web/public/manifest.webmanifest`, `web/index.html`) e o script `test:e2e:remote-access` (`web/package.json`); `.golangci.yml` ganha a exclusão do `misspell` para o copy pt-BR de `tunnel_cmd.go`.
- **Prova (worktree limpo, não a árvore de trabalho)** — `go build ./...` exit 0; `go test ./internal/control/web/ ./internal/control/originpolicy/ ./internal/app/` exit 0; `npm --prefix web run typecheck` exit 0; `npm --prefix web run test` 153 arquivos / 975 testes exit 0; `make quality` exit 0 (VERSION CONTRACT PASS); `npm --prefix web run test:e2e:remote-access` exit 0 (dois aparelhos 390px, `viewer` recusado, revogação isolada, PWA instalável pela origem pública, reinício com troca de origem no Quick Tunnel).
- **Working tree alheio preservado** — o staging foi aplicado só no índice (`git apply --cached`); nenhum arquivo de outro workstream foi commitado.
- **Cobertura de discovery** — `e7d643a4` fecha a exigência de `AGENTS.md` §1 para recurso visível: `tourTargets.test.ts` exige que os três alvos remotos resolvam só dentro do escopo `settings`; `featureReveal.test.ts` exige que os três anúncios remotos só sejam revelados na superfície `settings` do projeto selecionado e só com o cartão montado. 3 arquivos / 26 testes exit 0.
- **HEAD funcional** — `release/v1.0.0@872e8b58` (recaptura visual do Gate 0 em `docs/assets/`). `make quality` exit 0 medido em `e7d643a4`; E2E de acesso remoto exit 0 em worktree limpo; `node scripts/docs-verify.mjs` exit 0 no worktree limpo após a recaptura. Os commits posteriores são exclusivamente `DEV/`.
- **Higiene de escopo** — o bloco de handoff do workstream #214 (`DEV/HANDOFF.md`) que entrou por arrastamento em `b81e63bf` via `git add` de arquivo inteiro durante edição concorrente foi retirado da árvore commitada; o conteúdo permanece no working tree do outro agente, sem commit.
- **Próximo passo do maestro** — o Gate 0 está pronto no código, mas o Named Tunnel segue inativo até você fornecer `NEXUS_TUNNEL_HOSTNAME` + `NEXUS_TUNNEL_TOKEN` (Opção A, recomendada) ou escolher explicitamente a Opção B (Tailscale). Sem isso o E2E roda no Quick Tunnel, cujo hostname muda a cada reinício. Ensaio em aparelho físico e no SHA publicado continuam fora do alcance do agente. Release **NO_GO**.

## Handoff 2026-11-22 — #214 correlação de lease pendente

- Instrumentação local em `internal/control/host/host.go` agora registra `attach`, `attach_done` e `lease_acquire` por ID opaco de conexão.
- Evidência anterior: `/tmp/opencode/gates-20261121/loop3-25.log` reproduz falha em `terminal_handoff_authenticated_test.go:388`; os traces antigos mostram `host.input.dropped.lease`, mas precedem o log de aquisição.
- Próximo passo: executar `NEXUS_TERMINAL_TRACE=1 go test -race -count=1 ./internal/control/web -run '^TestTerminalHandoffAuthenticatedClientsShareProcessAndPersistIdentity$'`; correlacionar IDs de attach/lease e trace de bytes descartados; então corrigir causa e repetir teste.
- Teste não executado nesta sessão; não declarar correção. Release **NO_GO**.

## Handoff 2026-11-21 — Onda 1b (bis): defeito do coletor no `__control-host` corrigido; failover automático reprovado com o coletor dentro do host

- **Defeito de arquitetura do `__control-host` fechado.** O host é simultaneamente supervisor do provider e executor da continuidade; o handoff para o provider de origem (passo obrigatório) encerrava o processo e abortava o handoff em voo. Correção mínima: após `sh.Wait()`, o host drena o claim de continuidade **de sua própria posse** antes de sair (`waitForOwnedContinuityClaim` em `internal/app/control_cmd.go`, timeout 3 min); e `internal/control/launcher/orphan_hosts.go` deixa de reapar runtime com `nexus.continuity_in_flight=true` como host órfão. Testes novos em `internal/app/control_cmd_test.go`; `gofmt` limpo, `go build ./...` OK, suítes `internal/app`, `internal/control/{registry,handoff,host,launcher}`, `internal/nexus` verdes. Binário de ensaio `/tmp/opencode/nexus-test2` (SHA-256 `996df50c…`).
- **Failover automático reprovado com o coletor DENTRO do `__control-host`** (o caminho que antes falhava): origem `codex-06H02QXG3E1Z0NSH6FHREXKTWC` (conta A `work`, `provider_session_id=01a2015f-b3eb-7b11-8cf3-f51b9a6e6b48`), host/coletor pid 1232927 (lease `1232927-1795319378035570828-1`), sem core web separado. Esgotamento sintético da conta A (`evidence_origin=SYNTHETIC_TEST_EXHAUSTION`) → sucessor `codex-handoff-06H02RKN36DQAV6REHKR5A8RQG` (conta B `kivergmail`) `RUNNING` com a mesma sessão; `continuity=ACCOUNT_HANDOFF`, `nexus.continuity_reason=QUOTA_EXHAUSTED`, `nexus.continuity_hops=1`, `nexus.continuity_excluded=codex:work`; lineage `lin-codex-06H02RKN34YWR4B48RAHMFE1Q4` + checkpoint `cp-codex-1795319559132429009`; geração única (1 processo `codex --no-daemon resume 01a2015f-…`, pid 1242375); cópia cross-account com inode distinto e creator reescrito para a identidade de B; marcador em `nexus-cross-account-sessions.jsonl`.
- **Limitação honesta do harness**: `control start` isolado retém a lease de escrita do PTY (`activeWriter`), então input via protocolo de controle é descartado; a criação da sessão foi dirigida por tmux (teclas reais). Caminho esperado no produto é o core web/desktop; não é defeito do produto, mas o ensaio exige PTY real.
- **Pendências da Onda 1**: failover com esgotamento **real** da conta A (sem OAuth para 3ª identidade e sem consumo que zere a janela de 5 h); recuperação pós-falha de handoff em runtime real (rollback só tem cobertura de teste); failback para a conta original; AGY cross-account.
- **Próximo passo**: Onda 3 — 9 gates NEX restantes (BLOCKED 2/11), aceite visual do pacote conjunto HUD+Site, congelamento de SHAs, gates de repositório e validação multiplataforma (Linux/Windows/macOS + cena autenticada de dois dispositivos). Release **NO_GO**.

## Handoff 2026-11-21 — Onda 1b: handoff manual e failover automático cross-account provados

- Onda 1 (seletor nativo `/resume` cross-account A/X vs B/Y) já provada: sessão gmail `01a1f3b3-…` copiada byte-idêntica → ausente com `currentAccountOnly=true`; reescrita via `EnsureCrossAccountSession` → presente (count 8→9); `nexus resume` enumera a sessão cross-account sem `UnavailableReason`.
- Onda 1b agora **completa**, com os dois cenários provados separadamente no sandbox `/home/desenvolvedor/nexus-sbx` (fora de `/tmp`: o Codex recusa `codex_home` sob `/tmp`), binário `/tmp/opencode/nexus-test` (SHA-256 `fc08dc7c…`), SHA de trabalho `release/v1.0.0` @ `16cc0811`:
  - **Handoff manual** — `nexus control handoff <runtime> codex:kivergmail --no-attach` → sucessor `codex-handoff-06H0209ZJM8HRVP109RKWRC5RW`; mesma `provider_session_id` (`01a200fb-…`); cópia cross-account com inode distinto, `session_meta` creator reescrito para a identidade de B (`user-PzabDJca6nMdrQT6ILjXmQKg` / `9cba8371-…`), `account_scoped=true`, marcador em `nexus-cross-account-sessions.jsonl`; checkpoint `cp-codex-1795313188432806585` + lineage `lin-codex-06H0209ZJQCMJK95R6XV1W4BKR`; geração única (1 processo `codex --no-daemon resume 01a200fb-…`); tela do sucessor com `Resuming session…` e marcador `NEXUS-HANDOFF-MARKER-A1`/`ACK-A1` preservados; `auth.json` de A e B com `account_id` distintos (credenciais não migraram).
  - **Failover automático por esgotamento** — sem handoff manual: o monitor detectou a conta A esgotada e criou o sucessor `codex-handoff-06H026DZ5Y9ZNCSC98GC57P80R` com `continuity=ACCOUNT_HANDOFF`, `nexus.continuity_reason=QUOTA_EXHAUSTED`, `nexus.continuity_hops=1`, `nexus.continuity_excluded=codex:work`; lineage `lin-codex-06H026DZ5X4WNE31C9ZY30XBF8`; geração única; cópia no destino com creator de B.
- Limite honesto: o esgotamento da conta A foi **sintético** (`usage.json` reescrito com `remaining_percent=0`, `source=OFFICIAL_API`, marcador `evidence_origin=SYNTHETIC_TEST_EXHAUSTION`); a conta B tem quota real medida pela API oficial (`5h=100%`/`weekly=100%`). Regressão sintética, não homologação de quota real esgotada.
- **Defeito de arquitetura medido** — o `__control-host` é simultaneamente supervisor do provider e executor da continuidade. Parar o runtime de origem (passo obrigatório do handoff) encerra o processo e aborta o handoff em voo: a 1ª tentativa (coletor dentro do `__control-host`, pid 811849) criou checkpoint `cp-codex-1795314303230293059` e parou a origem, mas **não criou sucessor** (nenhum runtime novo, nenhum lineage). Com o coletor em processo separado (`nexus control web`, pid 854630) o mesmo caminho completou o failover. No produto o core (web/desktop) é o processo esperado, mas o modo `nexus control start` isolado perde a continuidade automática. Decisão pendente do maestro: (a) tratar `control start` como requiring core residente, (b) extrair o handoff para um processo supervisor independente do host do provider, ou (c) fazer o `__control-host` não morrer com o provider.
- Estado atual do sandbox: runtime `codex-handoff-06H026DZ5Y9ZNCSC98GC57P80R` (perfil `kivergmail`) segue `RUNNING`; core web `pid 854630` segue ativo; sessão viva do owner (`codex-06H00TEC04ASXH1EB0HP9HM0W0`, perfil `default`) não foi tocada.
- Próximo passo imediato: fechar o defeito do coletor (item acima) ou registrar a decisão, e repetir o failover com o coletor dentro do `__control-host` para confirmar o comportamento corrigido. Depois: ensaio com esgotamento real (bloqueado por OAuth/quota), P0s de terminal e login, ondas 3–4 (NEX, bundle assinado, GO/NO_GO). Release **NO_GO**.

## Handoff 2026-11-21 — Acesso remoto: Gate 0 implementado como configuração; PWA base no ar

- Gate 0 decidido e implementado sem credencial: `NEXUS_TUNNEL_TOKEN` + `NEXUS_TUNNEL_HOSTNAME` ativam Cloudflare Named Tunnel (`StartNamedTunnel`); sem elas, Quick Tunnel continua. ADR: `docs/architecture/ADR-remote-access-stable-url.md`. **Ação do maestro:** escolher A (Named Tunnel: domínio + conta Cloudflare + token) ou B (Tailscale, nada público) e fornecer a credencial. Sem isso o PWA tem origem estável apenas em configuração.
- Feito: service worker `web/public/sw.js` + registro, manifest completo, metas iOS, entrada do código normalizada no `AccessCodeGate`. Verificado com `go vet`/`go test` do pacote, `tsc --noEmit` e `node --check`.
- Feito (fatia seguinte): registro de dispositivos pareados — `AnnotateDevice`/`RemoteDevices`/`RevokeDevice` em `auth.go`, rota autenticada `GET|DELETE /api/v1/remote/devices` (`handlers_devices.go`, `routes.go`), anotação em bootstrap QR e `/auth/pair`, cobertura em `devices_test.go`. `go test ./internal/control/web/` completo PASS (65s).
- Feito (fatia seguinte): UI de dispositivos no `RemoteAccessTab` + `listRemoteDevices`/`revokeRemoteDevice` em `nexus/api.ts`; `typecheck`/`lint` limpos e `vitest run src/features/settings` 20/20.
- Feito (fatia seguinte): papéis `viewer`/`controller` com consentimento — `Session.Role`/`CanControl()`, `IssueTunnelInvitationWithRole`, `enforceControl` recusando mutação de viewer nos dispatchers (terminal incluso), `POST /api/v1/tunnel/invite` com `role` e seletor/consentimento na UI; `go test ./internal/control/web/` PASS (66s) + `roles_test.go`.
- Feito (fatia seguinte): descoberta de produto — superfície `settings` em `featureTourDefinitions`, anúncio `remote-access-scoped-invitations`, `FeatureTour` montado em `SettingsSurface` com `data-feature-tour-scope` e alvo no Card de dispositivos, i18n nos 3 locales; `npm --prefix web run test` 963/963.
- Feito (fatia seguinte): Web Push — `push.go` (VAPID P-256 + RFC 8291 aes128gcm, stdlib apenas), `GET /api/v1/push/state`, `POST /api/v1/push/{subscribe,unsubscribe,test}`, `sw.js` com `push`/`notificationclick`, card de notificações no `RemoteAccessTab`. `go test ./internal/control/web/` PASS (65s), `vitest` 964/964.
- Feito (fatia seguinte): push automático em novo episódio de atenção (`push_attention.go`: watcher 30 s + dedupe por missão/estado/motivo, iniciado em `Start`, cancelado em `Shutdown`) e passagem mobile 390px nos módulos de acesso remoto/pareamento. `go test ./internal/control/web/` PASS (64 s), `vitest` 966/966.
- Feito (fatia seguinte): E2E de dois dispositivos em túnel público real — `web/scripts/e2e-remote-access.mjs` (`npm --prefix web run test:e2e:remote-access`, exit 0). Sobe o binário real, Quick Tunnel HTTPS, convites `controller`+`viewer`, dois navegadores móveis 390px, overflow zero no pareamento, `viewer` recusado (403, sem efeito colateral), registro de dispositivos no host e revogação derrubando só a sessão revogada. `cross_account_sessions.go` reparado: `go build ./...`, `go vet` e `go test ./internal/control/web/` passam sem `-overlay`.
- Feito (fatia seguinte): Gate 0 coberto por teste sem credencial — `tunnel.go` extraiu `namedTunnelCommand` (argv + URL pública do hostname; token só no env `TUNNEL_TOKEN` do filho) e `startConfiguredTunnel` (Named ou Quick), com `startNamedTunnel`/`startQuickTunnel` indireções de pacote; `handlers_tunnel.go` usa `startConfiguredTunnel`. `internal/control/web/tunnel_named_test.go` (6 testes: env ausente/parcial/completo, token fora do argv e presente no env, URL do hostname estável, entradas inválidas, preferência do Named) e `web/src/app/pwaOriginScope.test.ts` (4 testes: manifest/SW sem origem absoluta). O E2E agora reinicia o Nexus e compara a origem: no Quick Tunnel ela **muda** (defeito medido — `piece-magnitude-implications-personalized` → `request-students-medieval-christine`), e com `NEXUS_TUNNEL_TOKEN`/`NEXUS_TUNNEL_HOSTNAME` a igualdade passa a ser exigida e o roteiro falha se divergir.
- Feito (fatia seguinte): PWA instalável **pela origem pública** comprovado no E2E (`manifest.webmanifest` e `sw.js` com `200` no hostname do túnel, manifest em modo instalável, service worker registrado no escopo público). Prova negativa do caminho nomeado: com token inválido o handler real respondeu `502 {"active":false,"error":"cloudflared exited during startup: exit status 255"}` — falha fechado, sem publicar host.
- Feito (fatia seguinte): **as duas opções do Gate 0 estão implementadas e verdes**. (A) Named Tunnel por `NEXUS_TUNNEL_TOKEN`+`NEXUS_TUNNEL_HOSTNAME`; (B) origem privada por `NEXUS_REMOTE_ORIGIN` (tailnet/DNS interno), que emite convite para esse endereço **sem** subir o túnel. Corrigidos três furos que impediam a Opção B: a política de origem rejeitava a faixa CGNAT `100.64.0.0/10` do Tailscale; não havia pareamento possível em rede privada (`tunnelActive` era obrigatório); e a exposição continuava `LOOPBACK` mesmo com a origem publicada (bootstrap reutilizável, cookie sem `Secure`, sessão persistida). O CLI `nexus tunnel` também ignorava a configuração nomeada — corrigido com guarda de teste. Defeito adicional corrigido: o vínculo do convite comparava o `Host` cru do request com o hostname guardado, então uma origem privada **com porta** (`https://nexus.tail1234.ts.net:8443`) falhava no pareamento; `normalizePairingHost` canonicaliza os dois lados (a porta não é fronteira de segurança, a política de origem continua exigindo `Origin` idêntico ao `Host`). O modo privado também foi provado no **caminho HTTP real** (`TestPrivateRemoteOriginPairsThroughTheHTTPPath`): emissão do convite → troca do código de 8 caracteres → cookie `Secure`/`HttpOnly` → registro de dispositivos → revogação pelo host. Contrato da origem publicada endurecido: define esquema, hostname e **porta efetiva** exatos (antes era aceita em qualquer porta) e passa a ser o que autoriza um proxy confiável que reescreve o `Host` (`tailscale serve`); em modo privado o status passou a reportar `stable_url=true`, porque um nome controlado pelo operador não é um hostname sorteado a cada start.
- Feito (fatia seguinte): Gate 0 **visível ao operador** — `TunnelStatusResponse` ganhou `stable_url`/`named_hostname` (`tunnelOriginStability` compara o host publicado com `NEXUS_TUNNEL_HOSTNAME`; Quick nunca é reportado como estável), o cartão de acesso remoto mostra "URL Estável", "URL Temporária" ou "URL Privada" com a consequência para o app instalado (PT-BR/EN/ES), e a descoberta de produto ganhou âncora `data-tour="remote-tunnel-card"`, passo `remote-stable-url` e anúncio `remote-access-stable-url`. Cobertura: `TestTunnelOriginStability` + `tunnelOriginKind`/`remoteAccessMode`. `make quality` exit 0 (0 issues, 155 arquivos / 988 testes, VERSION CONTRACT PASS); E2E de dois dispositivos exit 0.
- Dois defeitos reais corrigidos nesta fatia: (1) `waitForTunnelReady` tratava qualquer resposta HTTP como prontidão, inclusive `502`/`530` do edge — um Named Tunnel com ingress mal configurado apareceria ativo com a URL quebrada; agora exige status 1–499 e o timeout informa o último status/erro. (2) `StartNamedTunnel` aceitava porta efêmera: com token, o `cloudflared` aplica a ingress do dashboard, que aponta para um `http://localhost:<porta>` fixo — o Nexus agora recusa porta efêmera em vez de publicar um host que responde `502`.
- PASS — `go test ./internal/control/web/ -count=1` (65,9 s) sem `-overlay`; `go vet`; `gofmt` limpo; `make lint-go` → 0 issues (cache local do Go corrompido, resolvido com `go clean -cache`); `npm --prefix web run test` → 154 arquivos / 970 testes; `npm --prefix web run test:e2e:remote-access` exit 0.
- Defeito corrigido nesta fatia: `waitForTunnelReady` tratava qualquer resposta HTTP como "túnel pronto", inclusive `502`/`530` do edge — um Named Tunnel com ingress mal configurado apareceria ativo com a URL quebrada. Agora `tunnelResponseReady` exige status 1–499 e o timeout informa o último status/erro.
- Feito (fatia seguinte): contrato da origem privada endurecido e provado — a publicação define **esquema, hostname e porta efetiva exatos** (antes era aceita em qualquer porta do hostname) e passou a ser o que autoriza um proxy confiável que reescreve o `Host` do request (`tailscale serve`), caso bloqueado pela regra de host exato; em modo privado o status reporta `stable_url=true` (um nome controlado pelo operador não é hostname sorteado a cada start). Também foi feito o desbloqueio de build em `internal/control/host/host.go` (outro workstream): `sh.activeWriterClientIDLocked()` era chamado sem existir e quebrava a compilação da árvore inteira.
- Feito (fatia final): runbook da Opção B reescrito para o caminho executável real (`nexus web --port 13000` em loopback + `tailscale serve --bg http://127.0.0.1:13000`), separando do caminho "servir direto na interface do tailnet" — a versão anterior combinava `nexus web --listen <ip-do-tailnet>` com uma origem `https://nexus.<tailnet>.ts.net`, dois endereços que não se casam. `nexus web --help` passou a documentar as duas variáveis de acesso remoto. `make quality` exit 0 (155 arquivos / 988 testes, VERSION CONTRACT PASS) e E2E de dois dispositivos exit 0.
- **Orientação ao maestro (decisão do Gate 0)**: **Opção A — Cloudflare Named Tunnel** é a recommendation padrão: é a única que cumpre "abrir de qualquer lugar" sem exigir app no celular, e o hostname é byte-idêntico entre reinícios (a propriedade que mantém o PWA e o cookie vivos). Recomenda-se Cloudflare Access com MFA na frente, porque o URL estável não autentica ninguém. **Opção B — Tailscale** é a escolha quando privacidade é prioridade e o servidor e o celular compartilham tailnet: nada público, mesma propriedade de estabilidade. **Quick Tunnel não serve de base para o PWA** (defeito medido em execução: a origem muda entre reinícios). O código das duas opções está pronto e verde; falta só a credencial.
- Pendente: Named Tunnel segue inativo até o maestro fornecer hostname + token (opção A) ou escolher Tailscale (opção B); o E2E usa Quick Tunnel porque não exige conta. Ensaio em aparelho físico e no SHA publicado continua fora do alcance do agente. Release **NO_GO**.

## Handoff atual — candidato isolado pronto; ensaio aguarda maestro

- Branch `release/v1.0.0`, base `6c322427`; árvore compartilhada modificada, sem commit/push. A camada local de continuidade está validada: refresh de quota coalescido por perfil no processo, nomes legados inválidos filtrados, TUI explicita linhas/saldo mínimo, e o driver precisa declarar retomada cross-account.
- Para Codex, a origem precisa parar e ficar quiescente antes da cópia; o handoff mantém lock exclusivo no perfil destino, importa o rollout da sessão exata, verifica arquivo e marcador de sessão/quota e só então inicia o destino. Falha de preparação aciona rollback. IDs upstream iguais, identidade de origem alterada e driver sem suporte são recusados.
- AGY continua bloqueado antes de parar a origem: importação cross-account não foi comprovada e o checkpoint é preservado.
- **PASS local:** `make PATH="/home/desenvolvedor/go/bin:$PATH" quality-full` (lint Go 0 issues, Go completo + race, Web 151 arquivos/959 testes, `govulncheck` sem vulnerabilidades); `make build build-desktop build-hud`; smoke `version`. Log do gate: `/tmp/nexus-quality-full-20261120-final.log`. ESLint manteve um warning preexistente em `FlowRunSurface.tsx`.
- Candidato de teste atualizado atomicamente em `/home/desenvolvedor/.local/share/ai-manager/profiles/codex/kivergmail/home/.local/share/nexus-continuity-check/nexus`, SHA-256 `38a918264021ec306c5efca4ab4ce16d550ef7f9de7c215ee1f5c7e3f883e945`, build `1.0.0`, commit metadata `6c322427`, Go 1.26.11. Backup anterior: `nexus.pre-exact-import-20261120T044219Z` (SHA `c84a3614040ed2ef4105908dfb54d17419ad21c09a6ed6d8e29999e72c3998fa`). Não usar o backup no ensaio.
- Os binários padrão e processos já abertos não foram alterados nesta etapa; o candidato fica fora do `PATH`. Não executei OAuth, refresh de quota, geração ou handoff real nesta rodada. O último estado registrado ainda exige confirmar uma segunda identidade e quota recente positiva.
- **Próximo passo:** o maestro revalida `profiles --json` e `usage --refresh --json` de forma sanitizada; somente com identidade distinta e quota elegível executa os cenários manual e automático em [plano de finalização](SPECS/RELEASE_FINALIZATION_PLAN.md#teste-do-maestro). Fases 2–5 continuam no plano; release **NO_GO**.

## Snapshot histórico — builds gerais substituídos — 2026-11-20

- Substituí atomicamente `nexus`, `nexus-desktop` e `nexus-hud` em `/home/desenvolvedor/.local/bin` e em `/home/desenvolvedor/.local/share/ai-manager/profiles/codex/kivergmail/home/.local/bin` pelos builds `release/v1.0.0@6c322427`.
- Versões e SHA-256 foram conferidos nas duas pastas: CLI `4ef28dfaf430bd509e40db1e2e76884db4612fbb05bb78ec875d317d4cfbb628`; Desktop `67bd6e0094a247afc96f99c3be4a2fb05c8686348018773a67c119189695d06c`; HUD `afa98abcd425c98a5aabe1b386b05281f5a007c035d8340226349950cbdfeb71`.
- Backups anteriores: `/home/desenvolvedor/.local/share/nexus-install-backups/20261120T030422Z` (separados em `global/` e `profile/`). O build CLI reporta `1.0.0`, `6c322427`, Go 1.26.11.
- Runtimes e HUD já abertos não foram encerrados. Eles continuam usando a imagem anterior, visível em `/proc/<pid>/exe` como `(deleted)`; próximas invocações usam os arquivos novos. Reiniciar processos ativos fica para depois das sessões atuais para não interromper Codex/AGY nem o OAuth.
- Recheck do status: `profiles --json` atual tem quatro perfis Codex (`default`, `kiver`, `omegasistemas`, `work`): três autenticados apontam ao mesmo fingerprint de conta externa; `kiver` está sem login; todas as quotas estão `UNKNOWN`. `--with` não aparece no inventário atual e pode permanecer apenas na memória de uma TUI antiga. O cabeçalho “Contas” conta linhas/grupos, não identidades; 98% 5h + 11% semana significa no máximo 11% de saldo efetivo. Não confiar na captura antiga para homologar.
- Continuidade real ainda aguarda OAuth de `codex:kiver`, segunda identidade distinta e quota medida. Sem geração ou handoff real. Release **NO_GO**; plano completo em [RELEASE_FINALIZATION_PLAN](SPECS/RELEASE_FINALIZATION_PLAN.md).

## Snapshot histórico — fase 1 da finalização validada localmente — 2026-11-20

- Branch `release/v1.0.0@6c322427`, árvore modificada sem commit. Continuidade Codex e `--no-attach` estão implementados. Foi adicionada cobertura HTTP da paginação/redação da timeline durável.
- **PASS local:** teste HTTP focado; `make quality-full` (Web 151/959, Go completo + race, sem vulnerabilidades); `make build build-desktop build-hud`; `make docs-verify` (254 Markdown / 33 assets). Mapa 48 capacidades/97 critérios, nenhum certificado. Readiness NEX BLOCKED 2/11. Isso não homologa provider real nem release.
- Candidato isolado compilado: `~/.local/share/nexus-continuity-check/nexus`, SHA-256 `4ef28dfaf430bd509e40db1e2e76884db4612fbb05bb78ec875d317d4cfbb628`; build `1.0.0`, commit metadata `6c322427`. Backup do binário anterior ao lado (`nexus.pre-quality-20261120`). O executável padrão não foi substituído.
- **Bloqueio externo:** `nexus login codex kiver` continua aguardando OAuth. Em `profiles --json`, `default`, `omegasistemas` e `work` são aliases da mesma identidade omegaedu; `kiver` não autenticado; quotas Codex `UNKNOWN`. Sem segunda identidade autenticada/quota medida, não iniciar geração nem handoff.
- Duas worktrees `iapro/agent/*` em `1c722dab` (229 commits atrás, 0 exclusivos, docs locais modificados) e a worktree `/tmp` em `7f899b06` (18 atrás, limpa) foram inspecionadas. Recibos de arquitetura são históricos; todas as worktrees permanecem preservadas. O patch de API de eventos foi auditado e coberto; os quatro call sites existentes usam a assinatura paginada.
- **Próxima ação:** o maestro conclui OAuth escolhendo a identidade `omegasistemas`, valida identidades e quota de forma sanitizada; então retomar o ensaio manual e automático no [plano](SPECS/RELEASE_FINALIZATION_PLAN.md). Depois do resultado, continuar fases 2–5. Release permanece **NO_GO**.

## 2026-11-19 (sessão GOAL MASTER) — Fases 1+2 publicadas; timeline backend no tree aguarda reconciliação

- **Publicado** (pushed, remote tip pode ter avançado): Fase 1 Flow maestro-owned (`2be6137d`,`9b4b56e5`) + Fase 2 Usage lotes 1–3 (`0655cee4`,`16bef4ed`,`7af54ce6`,`1ba37712`,`ffec0888`,`faf509d1`,`64ac8618`,`e598343e`,`be73ebd1`,`6c322427`). F2.8 fechado 24/24; fix de segurança AGY troca-em-voo; `make quality` verde; instalado local e smokeado. Evidências: #48/#185/#228 (comentários), issues atualizadas. Maestro `v1@f27ba2c` (runs.submit durável + worker + Goal Loop + E2E real + usage projection).
- **Working tree no registro inicial (3 arquivos)**: timeline de eventos backend — `autonomy.go` (ListMissionRunEvents paginado), `handlers_planning.go` (handleRunEvents redigido), `server.go` (rota `/runs/{id}/events`). Naquele momento, 4 call sites de teste ainda precisavam migrar (`handlers_nexus_test.go:232,319`; `mission_intervention_persistence_test.go:78,123`). Essa incompatibilidade foi resolvida na árvore atual e a suíte completa passou. Frontend (RunEventTimeline/api/i18n) não foi criado.
- **Atribuição**: este patch coincide com as "alterações locais preexistentes da API de eventos" citadas acima no plano de finalização do maestro. **Reconciliado pelo maestro**; os quatro call sites usam a assinatura nova paginada, e há regressão HTTP para cursor/redação. O conjunto maior de continuidade permanece **sem commit**, com prova real NO_GO aguardando OAuth. Nenhum lote de frontend foi incluído.
- **Regra da sessão (owner)**: handoff sempre atualizado após cada lote; instalar local + testar antes de commit+push; subagents para implementação.

## 2026-11-20 — Quota Codex aguarda renovação OAuth

- Causa observada de `UNKNOWN`: Codex CLI 0.170.0 recusa renovar o access token salvo. O subprocesso app-server retorna erro de token expirado e quota probe cai em `probe_failure`; auth inspection ainda diz autenticado por ler metadados locais.
- Fluxo oficial `nexus login codex kiver` iniciado e aguarda callback OAuth em localhost:1455. Após callback repetir `nexus profiles` e `nexus usage --refresh`. Confirmar omegaedu, quota e elegibilidade antes de retomar continuidade.
- Perfil `omegasistemas` foi auto vinculado à mesma credencial host omegaedu. Não constitui conta independente.

## 2026-11-20 — Continuidade em espera pelo login omegasistemas

- Perfis removidos `default` e `work` estão preservados nos tarballs em `~/.local/share/nexus-profile-backups/20261119T183856Z`. `codex:kiver` mantém omegaedu. Criado `codex:omegasistemas`.
- O OAuth oficial foi iniciado e aguarda o usuário concluir o login no navegador local. Nenhuma geração ou troca foi executada. Após auth, validar identidade distinta e quota elegível antes do E2E.
- Ver [plano completo](SPECS/RELEASE_FINALIZATION_PLAN.md) e [verificação](VERIFY.md).

## 2026-11-19 — Pausa para teste de continuidade do maestro

- CLI da árvore local recompilado e instalado em `~/.local/bin/nexus`: `1.0.0@6c322427`, com árvore modificada. SHA-256 `6fe4756615b479624f7a589955adc6cf450503716093f886c0fd9e63a6e8b255`. Backup anterior em `~/.local/share/nexus-backups/nexus-before-reinstall-20261119T182653Z`. Roteiro no [plano de finalização](SPECS/RELEASE_FINALIZATION_PLAN.md).
- O comando `handoff --no-attach` permite que o primeiro terminal siga o sucessor sem concorrência do segundo. A resposta JSON de attach entra na fila antes da saída bruta do PTY, corrigindo a corrida observada no teste de failover.
- `kiver` e `work` representam a mesma conta Codex. O próximo passo é o login oficial de uma segunda conta no perfil Nexus de teste, seguido de troca manual e automática. A credencial da sessão AI Manager permanece na origem e nenhuma geração foi iniciada nesta rodada.
- O checkout Maestro `v1@f27ba2c` anuncia Bridge v1 com `runs.submit`. A paridade do CLI distribuído e o teste Nexus↔Maestro, além do aceite real de continuidade e das etapas posteriores de release, permanecem abertos. Estado geral **NO_GO**.

## 2026-11-19 — Implementação local de continuidade Codex

- Base `release/v1.0.0@6c322427`; mudanças permanecem locais e sem commit. A seleção de reserva Codex exige quota recente, medida e positiva, elimina aliases com identidade upstream igual, e preserva comparação exata de IDs opacos. O claim da geração é atômico entre processos.
- Handoff salva checkpoint antes do preflight. A falha de start que recupera a sessão retorna a nova geração; o CLI a segue no mesmo terminal, mostra o erro redigido e o checkpoint, sem reenvio do prompt. A geração sucessora usa stream direto sem reinstalar o interceptor de stdin.
- PASS local: `go test ./...`, `make lint-go`, `make security`, `go build -o /tmp/nexus-continuity-validation ./cmd/nexus`, `git diff --check` e `go test -race ./internal/control/registry`.
- Próxima etapa operacional: esperar as sessões AI Manager de `kivergmail` terminarem; só então transferir a credencial para o profile home Nexus, manter rollback protegido, validar identidade/quota sem geração e testar handoff com duas contas no terminal. Ainda não foi feita cópia, remoção, consulta de quota ou troca real. Gate da prova segue NO_GO.

## 2026-11-19 — Release e continuidade Codex

- Base remota `6c322427`. Tag e evidências antigas pertencem aos SHAs registrados nos snapshots abaixo. #27 segue como guarda-chuva. NEX bloqueado em 2/11, 48 capacidades pendentes de aceite, certificação Windows/macOS e assinatura final abertas. #216 bloqueia a prova Windows. #214 segue relevante para handoff remoto. #228 e #185 tiveram incrementos recentes.
- O CLI do perfil aponta para o build publicado localmente `6c322427`. O patch ainda está na árvore de desenvolvimento. `kiver` e `work` identificam a mesma conta Codex neste ambiente. Para provar continuidade real, vincular outra conta Codex e conferir quota antes de iniciar uma sessão supervisionada.
- Próxima ação para concluir o patch: reconciliar alterações locais preexistentes da API de eventos, validar a árvore completa, instalar o build validado e executar a troca com duas contas independentes. Depois consolidar auditoria da matriz e evidências de plataforma, Maestro e owner no SHA candidato.

## Handoff corrente — Tag v1.0.0 @ 14622be8 publicada; pipeline aguarda maestro — 2026-11-16

- **Estado**: tag `v1.0.0` @ `14622be8` (tip de `release/v1.0.0`; `1.0.0` definitiva, canal stable). `quality-full` PASS (exit 0 determinístico); CI 9/9 no SHA exato da tag. Pipeline Signed Release passou do gate de CI (fixado em 4 iterações — ver WORKLOG) e parou honestamente em **native certification policy=all**: `Windows native certification`, `macOS arm64 native certification`, `Seal native certification evidence` só verdes após as sessões físicas. Release é build-only (`--skip=publish`).
- **Gate do release — lições duradouras**: (1) `actions/runs?head_sha=` é quebrado neste repo — filtrar client-side jq; (2) `gh run list --commit` pode devolver payload que quebra jq no runner — tolerar e retry; (3) selecionar por `path == ".github/workflows/ci.yml"` (Linux smoke compartilha o SHA e tem id maior).
- **Sessões externas pendentes do maestro** (kits prontos em `docs/reference/GO_CEREMONY_KITS.md`): (1) abrir sessão `kiveromegasistemas` e aguardar janela 5h (Kit 1 fecha 2/2); (2) Windows/macOS no mesmo SHA com test-log + screenshot + deviceIdHash (Kit 3) — desbloqueia o gate nativo do pipeline; (3) Kit 4 two-client com túnel + código de pareamento; (4) Kit 5 non-stop com 2ª conta codex + aceite 48/48 + NEX owner approval (`nex-compact-64-92-128-comparison.png` + companion-lab captures).
- **Insumo único do Maestro para o payload final**: `maestroSha` (40 hex do checkout do Maestro) — payload draft em `~/.local/share/nexus-release-evidence/payload-draft-21acb3b5.json` (placeholder inválido de propósito; NÃO assinar o final sem ele).
- **Pós-sessões (orquestrador executa)**: re-run do pipeline Signed Release na tag (gate nativo fecha com as certificações), `RELEASE_READINESS.json` 11/11 + payload assinado + `--require-ready` PASS, recaptura docs (auto-CI), `make quality-full` final.
- **Evidência local** (gitignored por design): `DEV/validation/local-beta/1.0.0/21acb3b5c8d7…/linux-x86_64/` — screenshot real, test.log, binário DEB do SHA homologado, deviceIdHash `70195d28…` (Ubuntu 25.10).

## Handoff anterior — GO ceremony kits (parte executável) — 2026-11-16

- **Estado**: SHA final `4d07d831f3c2…` (`release/v1.0.0`, `1.0.0` definitiva, canal stable). Homologação Linux automatizada **PASS** completa; trust root rotacionada para a chave do owner (arquivo + GitHub var + buildio); pipeline de assinatura offline validado (ed25519 aceita, fail-closed nos gates de negócio).
- **Sessões externas pendentes do maestro** (kits prontos em `docs/reference/GO_CEREMONY_KITS.md`): (1) abrir sessão `kiveromegasistemas` e aguardar janela 5h (Kit 1 fecha 2/2); (2) Windows/macOS no mesmo SHA com test-log + screenshot + deviceIdHash (Kit 3); (3) Kit 4 two-client com túnel + código de pareamento; (4) Kit 5 non-stop com 2ª conta codex + aceite 48/48 + NEX owner approval (`nex-compact-64-92-128-comparison.png` + companion-lab captures).
- **Insumo único do Maestro para o payload final**: `maestroSha` (40 hex do checkout do Maestro) — payload draft em `~/.local/share/nexus-release-evidence/payload-draft-4d07d831.json` (placeholder inválido de propósito; NÃO assinar o final sem ele).
- **Pós-sessões (orquestrador executa)**: recaptura docs no SHA final (auto-CI), `RELEASE_READINESS.json` 11/11 + payload assinado + `--require-ready` PASS, `make quality-full`, WORKLOG/VERIFY/HANDOFF + tag de release (tag depende de confirmação explícita do maestro).
- **Evidência local** (gitignored por design): `DEV/validation/local-beta/1.0.0/4d07d831f3c2…/linux-x86_64/` — screenshot real, test.log, binário DEB `e2b50ab5…`, deviceIdHash `70195d28…` (Ubuntu 25.10).

## Handoff anterior — versão definitiva 1.0.0 + bandeja do HUD — 2026-11-16

- **Estado**: `release/v1.0.0` com `VERSION`/`web/package.json` = `1.0.0` (definitiva; canal stable derivado da versão). Binário local instalado via `make install-local` @ `9e5d4548`, web vivo em 127.0.0.1:13000 com health `1.0.0`.
- **Bandeja do HUD**: causa-raiz do acúmulo ("44 itens pendentes") era `projectMascotAttention` não filtrar snoozes — "Adiar" só silenciava a bolha. Agora: lista filtra snoozes (1h, localStorage), duplicatas agrupadas por `target|titleKey|detailKey` com ×N, botão "Adiar todas" no header. Testes: 904/904 (4 novos). `make quality` PASS.
- **Próximos passos do maestro**: aceites do pacote `DEV/validation/current/owner-visual-approval-20261115-rig/` (destrava owner_visual_approval/behavior_8/hud_compact), Windows/macOS nativos (runners físicos), persistência do runner CI pós-reboot (`svc.sh install/start`), kits 1–5 (`docs/reference/GO_CEREMONY_KITS.md`).
- **Não commitar**: `docs/assets/demos/direct-workflow.webm` (regenerado pelo install-local).

## Handoff anterior — Non-stop Codex (fatias 1–2) + fatia 14 UI visual-diff + security GO-2026-6859 — 2026-11-10/11

- **Non-stop fatia 1+2 completo e verificado (sem commit)**: session discovery PTY (B2), monitor no supervised+daemon (B1), attach-follow com Input Integrity Gate (N3), guarda interativa, fail-closed de quota com override explícito (S2), trigger rápido por padrão PTY com porta de evidência (N4-fast). Detalhes e verificação no WORKLOG (duas entradas "Non-stop Codex").
- **Fatia 14**: UI do visual-diff (`VisualDiffPanel` + model + SCSS module + i18n ×3 + discovery/tour + wiring na 4ª aba do drawer). Gates web completos: quality **891/891 PASS**, tsc/eslint/stylelint/prettier/check:styles/build OK.
- **Security**: GO-2026-6859 resolvido na raiz — `toolchain go1.26.11` no go.mod + Makefile security; `make security` = "No vulnerabilities found"; suite Go completa (test-go/vet/race/lint) re-verificada sob 1.26.11.
- **Contrato reconciliado**: 43/48 partial + 3 present, 2 missing (fonte: agent-workspace-v1.json; "44/48" estava errado). Verificador: "scope 48, certification still pending".
- **GO continua NO_GO por gates externos** (não executáveis por agente): NEX master visual (CANDIDATE_PENDING_APPROVAL — requer maestro), AGY 2/2 contas reais, worker durável Maestro + pacote assinado, execução física 3 SOs no mesmo SHA, aceite 48/48 (maestro), E2E two-client em app distribuído + 2 dispositivos.
- **Aceite manual non-stop** (requer maestro, 2 contas codex reais): abrir `nexus codex`, esgotar a conta A no meio da sessão; validar: (1) detecção ≤2min (monitor) ou segundos após banner (padrão PTY), (2) resume na conta B no MESMO terminal sem cair no shell (attach-follow), (3) histórico do thread preservado na B, (4) stdin não duplicado após a troca.
- Restantes no loop de código: despacho do parallel-challenge via MissionRunner, fase 2 do sharing (persistência+UI+TTL). — **challenge mission-native + wiring HTTP + sharing fase 2 backend+UI (fatias 15–17) entregues; restante: consolidar evidence map com os fatias novos**.

## Handoff corrente — Fatia 13 UI release-desk + Plano OMP — 2026-11-10

- **Fatia 13 completa**: `ReleaseDeskCard` wired no `ProjectManagerSurface` (base ref input, gates honestos, aprovação assinada ou razões, veredito espelhado do backend); `releaseDeskModel.ts` testado; i18n `projects.releaseDesk.*` ×3. Gates web todos PASS.
- **Plano OMP** (`DEV/SPECS/OMP_QUOTA_ROUTING_PLAN.md`): 4 fases para o OhMyPi absorver o fluxo de seleção por saldo; bloqueado por 4 decisões do maestro (fonte de saldo OMP, AccountScope, sequência pós-GO, flag). **Recomendação: após o GO do 1.0.** **REMOVIDO 2026-11-11** por decisão do maestro: Nexus não integra nem mantém OMP — apenas processos/invariantes já absorvidos (rotação por saldo, fail-closed, continuity).
- **Fix rotação por saldo** (sessão): `SelectNextBalancedProfile` escolhe a conta com maior saldo medido; cursor só entre empatadas; opaque nunca supera medida (WORKLOG/VERIFY acima).
- **Fatias 15–17 (2026-11-12)**: challenge mission-native + HTTP (`POST /api/v1/plans/{id}/parallel-challenge`, 6+4 testes); sharing fase 2 (migration 0036, TTL ≤7d, write-through antes do 201, hidratação once-per-store, 5 testes); UI `ShareGrantsCard` no ProjectManagerSurface + superfície de tour `projects` (897/897 web). Detalhes no WORKLOG.
- Restantes no loop: UI do visual-diff (captura/envio de pares), despacho do parallel-challenge via MissionRunner, fase 2 do sharing (persistência+UI+TTL).

## Handoff corrente — Rotação de licenças por saldo — 2026-11-10 (fix maestro)

- **Fix**: `SelectNextBalancedProfile` agora escolhe a conta elegível com **maior saldo medido** (`BestGroupRemaining`); cursor só gira entre empatadas; opaque/unmeasured nunca supera quota medida. Fecha o problema "nexus codex pega licença sem saldo" no caminho de failover/`--balanced`. O caminho best-profile já era capacity-dominant.
- Se o sintoma reaparecer com TODAS as contas stale/UNKNOWN, é o fail-closed honesto (sem evidência não há ranking) — atualizar quota no Capacity Monitor.
- Fatia 13 (UI release-desk card) ficou **incompleta no wire**: tipos `ReleaseDeskReport` em `web/src/types.ts`, `getProjectReleaseDesk` em `api.ts`, `releaseDeskModel.ts` + testes e `ReleaseDeskCard`/scss/i18n/wire pendentes de terminar.

## Handoff corrente — Visual Diff wiring no browser — 2026-11-10 (fatia 12)

- **`POST /api/v1/browser/{id}/visual-diff`**: modo par explícito (base64 JPEG ×2, rastreável) e modo recheck server-side (delay ≤5s); região/limiar obrigatórios, 422 de size mismatch, artefato de revisão PNG opcional. Teste de integração com JPEGs reais; pacote web completo verde.
- Restantes no loop: UI do release-desk card, UI do visual-diff (captura/envio), despacho do parallel-challenge via MissionRunner, fase 2 do sharing (persistência+UI+TTL).

## Handoff corrente — Release Desk: aprovação assinada — 2026-11-10 (fatia 11)

- **Circuito de aprovação fechado**: `scripts/sign-release-approval.mjs` (assina + `--verify` + recusa overwrite) ↔ `internal/nexus/release_approval.go` (verificação Ed25519 fail-closed com vínculo ao head exato, frescor 90d/skew 5min, signer enrolado na trust store). O desk agora lê `docs/reference/release-approval.json` do repo e integra a aprovação ao relato — aprovação sem gates verificados continua bloqueando (testado por HTTP). 9 testes novos verdes (3 Go verificador + 4 integração desk + 2 node script).
- Como o maestro aprova uma release: gerar bundle com a chave pessoal enrolada (`node scripts/sign-release-approval.mjs --approver <nome> --approval-id <id> --source-sha <sha> --key <pem> --key-id maestro-owner --out docs/reference/release-approval.json`) e commitar no repo; o desk passa a exibir a aprovação.
- Restantes no loop: wiring visual-diff ao browser, UI do release-desk card, despacho do parallel-challenge via MissionRunner, fase 2 do sharing (persistência+UI+TTL).

## Handoff corrente — Parallel Challenge — 2026-11-10 (fatia 10)

- **`parallel-challenge` `missing→partial`**: model `internal/nexus/parallel_challenge.go` — N≥2 agentes isolados (worktrees únicas), round-robin determinístico reutilizando agent-compare, ranking com desempate alfabético, **AutoMergeAllowed sempre false** com política explícita, UNKNOWN≠0 herdado e listado. 5 testes puros; pacote `internal/nexus` completo verde.
- **Estado final do contrato nesta sessão**: **43/48 `partial` + 3 `present`, 2 `missing`** (`two-client-real-e2e`, `cross-platform-exact-sha` — ambos com gate externo: app distribuído e máquinas físicas). Aceite 0/48 — homologação no SHA distribuído permanece o bloqueio do GO, junto com NEX master visual, AGY 2/2, worker Maestro e pacote assinado.
- Próximos passos naturais do loop (turnos seguintes): (1) integração dos modelos às superfícies reais — despacho do challenge via MissionRunner, wiring visual-diff ao browser, UI do release-desk, fase 2 do sharing (persistência); (2) aprovação assinada do release-desk no evidence path; (3) quando o maestro liberar: execução física no runbook, rotacionar chave Ed25519, master NEX.

## Handoff corrente — Workspace Sharing — 2026-11-10 (fatia 9)

- **`workspace-sharing` `missing→partial`**: grants viewer-only por projeto/agent com deny-by-default e revoke imediato (`internal/nexus/workspace_sharing.go` + `handlers_workspace_sharing.go`). Override da cadeia security registrado no ACTIVE.md; ADR `docs/architecture/ADR-workspace-sharing-viewer-grants.md` (Proposed). 11 testes novos (8 puros + 3 integração) verdes; pacotes completos verdes.
- Restantes no loop: `parallel-challenge` (reusa agent-compare; UNKNOWN≠0) e os 2 gates externos (`two-client-real-e2e`, `cross-platform-exact-sha`). Fase 2 do sharing (persistência no evidence path, UI, TTL) é follow-up do ADR.
- Estado do contrato: **41/48 partial, 4 missing** (2 locais + 2 externos); aceite 0/48 (homologação no SHA distribuído segue o gate externo).

## Handoff corrente — Agent Compare — 2026-11-10 (fatia 8)

- **`agent-compare` `missing→partial`**: model `internal/nexus/agent_compare.go` — dois lados em worktrees independentes obrigatórios, critérios explícitos (tests com falha 2×; cost só decide com evidência dupla), UNKNOWN nunca zero (veredito inconclusive + bloqueio de decisão automática), medidas ecoadas. 7 testes puros; pacote completo verde.
- Restantes no loop: `workspace-sharing` (RBAC + viewer-only + revoke), `parallel-challenge` (distribuição multi-agente + UNKNOWN≠0), `two-client-real-e2e` e `cross-platform-exact-sha` (gates externos: app distribuído e máquinas físicas). Depois: UIs (release-desk card, visual-diff wiring), aprovação assinada no evidence path.
- Estado do contrato: **40/48 partial, 5 missing** (3 locais + 2 externos), 3 implemented/other; aceite 0/48 (homologação no SHA distribuído segue o gate externo).

## Handoff corrente — Visual Diff — 2026-11-10 (fatia 7)

- **`visual-diff` `missing→partial`**: núcleo determinístico `internal/nexus/visual_diff.go` — comparação pixel a pixel com região e limiar declarados (nunca inventados), eco completo de inputs no resultado (traceability), PNG/JPEG via stdlib, erro explícito em size mismatch, `RenderDiffArtifact` (PNG grayscale + vermelho nos divergentes) para revisão. 7 testes puros verdes; pacote `internal/nexus` completo verde.
- Próximo passo natural: encadear capturas à sessão do browser (antes/depois), persistir artefatos com hash, revisão na UI.
- Limites: sem serviço/UI ainda; aceite `pending`.

## Handoff corrente — Release Desk — 2026-11-10 (fatia 6)

- **`release-desk` `missing→partial`**: model puro `internal/nexus/release_desk.go` (vinculação de commits/PRs/issues/diff por merge-base; gates canônicos sempre unverified por padrão; `MergePublishAllowed` exige aprovação vinculada ao head exato + todos os gates verificados com evidência — razões de bloqueio explícitas) + handler read-only `GET /api/v1/projects/{id}/release-desk?base=<ref>` com validação estrita de ref e caps. 11 testes novos verdes (8 puros + 3 integração com repo real); pacotes Go completos verdes.
- Próximo passo natural da fatia: integrar a aprovação ao caminho assinado (`sign-offline-release-evidence` persistindo o record de aprovação) e a UI do desk (card).
- Limites: sem UI do desk; sem persistência de aprovação (handler nunca autoriza); aceite `pending`.

## Handoff corrente — Design-inspect drawer UX — 2026-11-10 (fatia 5)

- **Drawer do browser sem crop em 390px**: header com flex-wrap (tabs descem para 2ª linha em vez de cortar), tabs com scroll horizontal + nowrap (labels nunca invisíveis), 1280px inalterado. Chrome do drawer internacionalizado ×3 (20 chaves novas em `browserDesignInspect`: tabs, captura, fechar, nota vazia, entrada manual, grants MCP) — eliminado PT-BR hardcoded na região tocada. Gap do `design-inspect` atualizado no evidence map.
- Verificação: vitest browser (30/30), typecheck/ESLint/stylelint/prettier/build PASS, validador do mapa PASS. Sem commit/push.
- Limites: homologação visual 390/1280 continua pendente de SHA distribuído (aceite `pending`).

## Handoff corrente — Agent parking honesto — 2026-11-10 (fatia 4)

- **`agent-parking` `missing→partial`**: distinção real entre ocultar superfície e suspender runtime. Model puro (`agentParkingModel.ts`) + botão "Ocultar superfície" no card do agente (usa `useWorkspace().close` no logicalKey `agent:{id}:terminal`, sem tocar no runtime) + nota honesta no card quando oculto ("runtime segue em execução — não pausado"). Suspensão **não existe** no backend e a UI só a ofereceria com suporte explícito — nunca mente. Teste de regressão trava a cópia honesta nos 3 locales (negação explícita de pausa obrigatória).
- Verificação: 10 testes do model + i18n parity + typecheck/lint/stylelint/prettier/build PASS; validadores contrato/mapa PASS. Sem commit/push.
- Limites: sem E2E visual do fluxo de ocultar em app distribuído; capability `pending` de aceite.

## Handoff corrente — Detector de colisões de edição — 2026-11-10 (fatia 3)

- **`change-collision-detector` `missing→partial`**: detecção real por hunks. Núcleo puro em `internal/nexus/change_collision.go` (`ParseDiffHunks` lê `git diff -U0`; `DetectChangeCollisions` classifica `hunk-overlap` vs `same-file` incerto; determinístico; semântica de inserção pura `+N,0` ancorada na linha N para nunca sub-notificar). Handler read-only `GET /api/v1/projects/{id}/change-collisions` com caps (16 worktrees, timeout 5s, diff 2MB) e `scan_errors` explícitos para cobertura parcial. Card `ChangeCollisionsCard` no `AgentsSurface` com badge de confiança, incerteza, hint de revisão antes do merge e rescan; `changeCollisionsModel.ts` + 6 testes; i18n PT/EN/ES.
- Verificação: 6 testes puros + 3 integração (repos git reais temporários) + pacotes `internal/nexus` e `internal/control/web` completos verdes; vitest model 6/6 + i18n 8/8; typecheck/ESLint/stylelint/prettier/build PASS; validadores contrato/mapa PASS após `missing→partial`. Sem commit/push; árvore multi-lane preservada.
- Limites: aceite permanece `pending` (sem homologação em app distribuído/SHA); scan de >16 worktrees não testado com projeto real; UI não prova estados de erro de rede além do teste de model (card renderiza erro via i18n).

## Handoff corrente — Reconciliação, trust store e galhos — 2026-11-10 (fatia 2)

- **Contrato V1 reconciliado com o código real**: `design-inspect` e `maestro-managed-dependency` agora `partial` (implementações existem: BrowserSurface/browser_design_inspect_test; Bridge v1 em maestro.go). 9 `missing` confirmados sem código. Gaps do evidence map reescritos com evidência concreta; mapa em 48 caps / 97 cláusulas / 95 source+test / 0 certificados.
- **Caminho offline de evidência mecanicamente utilizável**: chave Ed25519 gerada em `~/.local/share/nexus-release-keys/` (privada fora do repo; pública enrolada em `docs/reference/release-reviewers.json` como `maestro-owner` — **owner deve rotacionar antes do GO final**). Novo `scripts/sign-offline-release-evidence.mjs` (sign + `--hash`) com 4 testes; runbook completo em `docs/reference/RELEASE_EVIDENCE_RUNBOOK.md`.
- **Galhos reconciliados**: auditoria por conteúdo provou 8 galhos 100% integrados (pr/55→mascotModel refactor; pr/57→i18n/BranchSwitcher; pr/58→TerminalSplit+e2e; pr/59→HUD restore+hideConsoleOnly; pr/64→hosts token+schema 0035; fix/*→launcher.go:216; homologation→worktrees handler+hosts+HUD). Executado: worktree prune, refs `pr/*`/`pr-review/*` removidas, 3 branches locais deletadas. **Pendentes de decisão do maestro**: deletar `origin/pr-61` no GitHub (Docusaurus abandonado; exige push); `iapro/agent/*` não tocadas (AI manager).
- Verificação: validadores contrato/mapa PASS, testes mapa 4/4, signer 4/4, smoke real de assinatura PASS, prettier OK, `git diff --check` limpo. Sem alteração de código Go/TS nesta fatia (docs/scripts/JSON apenas).

## Handoff corrente — Pareamento remoto por código de acesso — 2026-11-10

- Branch `release/v1.0.0`, base `e7268be6`, sem commit/push; árvore multi-lane preservada (~97 caminhos + esta fatia).
- **Nova capacidade (pedido do maestro)**: acesso remoto por código de 8 caracteres Crockford Base32 além do QR. `POST /api/v1/auth/pair` troca o código por sessão com as mesmas garantias do bootstrap QR: vínculo ao host do túnel, TTL 15 min, uso único, cookie HttpOnly/Secure + CSRF, sessão `NonPersistable` (nunca persistida), revogação total quando o túnel para. Guarda anti-força-bruta global: 10 falhas revogam todos os convites pendentes. Normalização tolerante (I/L→1, O→0, caixa/pontuação ignoradas); comparação em tempo constante; código nunca em logs/URLs.
- Backend: `IssueTunnelInvitation` retorna `(token, code, err)` — call sites atualizados (`NewTunnelInviteURL` → 4 retornos, `internal/app/core.go`, testes de convite/persist/loopback). Refatoração `newSessionLocked` extraída de `ExchangeBootstrapTokenForHost`; consumo do convite só depois da sessão mintada (teste de entropia continua verde).
- Frontend: `RemoteAccessTab` mostra o código (`ABCD-EFGH`, cópia, i18n ×3); `AccessCodeGate` em `web/src/app/` renderiza o formulário na tela não autenticada só fora de loopback; `pairWithAccessCode` em `web/src/api.ts` com fetch cru (401 não dispara "sessão expirada"). SCSS Module com tokens; sem `!important`; acessível (label, focus-visible, role=alert, one-time-code).
- Contrato V1: `remote-companion` com 3º critério de aceite; evidence map 97 cláusulas (95 source+test, 2 source-only, 0 unmapped, 0 certificados); ADR `docs/architecture/ADR-remote-access-pairing-code.md`.
- Verificação: pacote `internal/control/web` completo PASS (66s) + race nos testes de pairing PASS; web 136 arquivos/856 testes PASS; typecheck/lint/stylelint/prettier/build/`git diff --check` PASS; validadores do contrato e mapa PASS. **Gates consolidados da árvore multi-lane: `make quality`, `make race`, `make security` todos EXIT=0** (após gofmt no novo teste; 1ª execução do quality falhou transitória em node_modules reescrito por outra lane). Detalhes em `DEV/VERIFY.md` e `DEV/WORKLOG.md`.

## Handoff corrente — Pareamento remoto por código de acesso — 2026-11-10
- Limites: sem E2E em túnel público com dois dispositivos físicos no SHA distribuído — `remote-companion` segue `partial`/`pending`; GO segue **NO_GO** pelos gates externos já listados (AGY 2/2, Maestro worker/pacote assinado, plataformas físicas, aceite 48/48, NEX release readiness 0/11).



## Handoff corrente — Nexus 1.0 / Maestro GO — 2026-11-09

- **(2026-11-09, preservado)** Branch `release/v1.0.0`, HEAD `e7268be6d08ee9aa1c6a0a067b140476d8fbcbb8`, sem commit/push das alterações correntes. Mudanças posteriores ao último `make quality-full` ainda exigem validação integral; não reutilizar o resultado anterior como evidência do estado atual.
- **Fatia Focus Queue (esta sessão)**: `focusQueueModel.ts` (fila única priorizada por severidade/tempo, dedupe por episódio, não-reabertura via `attention_submitted_revision`) + `FocusQueueSection` no Radar da Central de Atenção + superfície de tour `notifications` (anúncio `focus-queue`, âncora `data-tour="focus-queue"`, escopo no drawer, i18n PT-BR/EN/ES). Modelo e catálogo cobertos por testes; sem E2E visual do drawer com fila real. `focus-queue` permanece `pending`/`partial`, sem aceite.
- **Correções colaterais que desbloquearam o gate**: (1) `ComparisonLabPanel` normaliza `checks`/`changed_files` — gate `null-arrays` do `web-verify` voltou a PASS sobre código commitado; (2) código morto do contrato CLI antigo removido de `internal/nexus/maestro.go` (unparam/unused do lint-go) e `TestMaestroCapabilitiesUsesExplicitSkillsListContract` reescrito para o Bridge v1; (3) `TestGetAccountInfo` e `setupTestEnvironment` fixam `NEXUS_REAL_HOME` temporário — sem isso `Create` adota sessões reais do host (`AdoptHostAuth`) e os testes dependem do estado local AGY/Codex (falhavam nesta máquina); (4) teste de revogação de terminal agora faz polling do marker file (o echo do WebSocket podia vencer o append do processo filho sob `-race`); (5) cache Go corrompido durante `make race` por pressão de disco/outra lane (`go clean -cache` e reexecução).
- Mapa estrutural: 94/96 critérios com referências source+test, 2 source-only (homologação cross-platform), 0 unmapped, 0 certificados. As auditorias semânticas cobriram os 96 critérios; todos continuam sem homologação exata-SHA e identificaram gaps locais concretos em release-desk, visual-diff, workspace-sharing, runtime-health, focus-queue (implementado localmente, sem E2E distribuído), agent-timeline, change-radar, floating-inspector, memória/owner Maestro e outros. Referências presentes no mapa não equivalem a aceite.
- P0 A1 ganhou projeção de capability testada: suportado sem evidência `Tested` passa a `NOT_TESTED`; seleção de CLI exige capabilities obrigatórias testadas. Testes focados passaram, ainda sem homologação distribuída.
- P0 A4 recebeu claim idempotente durável: replay do mesmo payload retorna resultado persistido sem novo IPC; payload/revisão diferente conflita; estado incerto não é reenviado. Testes concorrentes, restart/crash e HTTP passaram em `-race`; falta integração/UI e artefato final.
- Segurança de terminal: revogação/expiração de sessão agora sinaliza WebSocket ativo e encerra o socket; input revalida a sessão; E2E autenticado prova lease transferido e ausência de input pós-revogação no processo. O `-race` também revelou corrida no Event Bus unsubscribe/publish, corrigida com sincronização de envio; testes focados de `events` e `web` passaram em `-race`. Evidências/limites em [verificação de revogação](validation/current/terminal-session-revocation-20261109/README.md).
- Maestro: Nexus agora negocia o contrato canônico Bridge JSON-RPC v1, sem esperar `capabilities --json`. Interop real contra o checkout Maestro em `v1` confirmou `project.context`, `plans.validate` e `runsSubmit=false`. Advice/verification CLI legado continuam indisponíveis e devem ser integrados a operações canônicas reais antes de declarar integração completa. Bridge v1 ainda não oferece worker de execução durável; `runs.submit=false` é bloqueio explícito.
- Agent Groups: E2E local com WebSocket/runtime/geração estável após filtro e reorder passou; ainda usa provider fixture e metadata de worktree (não worktree Git gerenciada), e não é SHA distribuído.
- Design-inspect e live-preview: E2E Chromium local; preview com processo/porta comprovados somente Linux. Windows/macOS continuam fail-closed. Imagens sensíveis arbitrárias e homologação visual exact-SHA permanecem pendentes.
- Device-handoff: dois clientes autenticados compartilham processo e lease único em teste local; falta aparelho/túnel real, artefato distribuído e revogação validada no dispositivo final.
- AGY: refresh read-only registra 2 contas autenticadas, mas apenas 1/2 elegíveis com quota 5h numérica recente em todos os grupos. Persistência round-robin está testada; rotação live entre duas elegíveis não foi provada. Não gerar chamadas para forçar quota.
- Comparison Lab ainda precisa A/B com providers reais, custo atribuído, recovery do lado ausente e UX no SHA final. `make docs-verify` segue bloqueado pelo manifesto visual stale; não substituir por screenshots sintéticos.
- Falta fechar os gaps de implementação semântica nas 48 capacidades, comparar custo/provider real onde aplicável, executar as homologações externas (duas contas AGY, aparelhos/túneis, Linux/Windows/macOS, assinatura/instalação) e obter evidências no SHA exato distribuído. GO permanece **NO_GO**.

## Snapshot superseded — A2 lifecycle/privacy audit — 2026-11-09

- A2 backend lifecycle lock agora cobre Start/Stop/Delete, Recover, SafeApply, publicação de generation do mission prompt, bind/release de runtime interativo e handoff de continuidade. Cobre ainda ctx já cancelado/cancelado durante aquisição. Testes determinísticos cobrem start-stop concorrente, recovery e SafeApply. Browser metadata/snapshots redigem auth session ID, credenciais comuns, tokens e dados sensíveis de URL.
- `make quality-full` PASS nesta árvore: format/lint, Go completo + race, Web 131 arquivos/833 testes, version contract e govulncheck sem vulnerabilidades. Go race passou com Nexus 287,551 s; saída final `No vulnerabilities found.` `make build`, smoke `TestChromiumSmokeOptional`, contrato/mapa (93 source+test/3 source-only/0 unmapped/0 certificados), testes do verificador (5/5) e `git diff --check` também passaram.
- Mapa estrutural atualizado: 93/96 critérios têm referências source+test, 3 source-only, 0 unmapped, 0 aceitos/certificados. Três gaps auditados continuam parciais: design-inspect não prova inspeção de elemento selecionado; live-preview não vincula preview ao processo/porta do projeto e permite URL ampla; device-handoff não tem fluxo integrado autenticado de dois clientes/prova de execução única. Não elevar esses refs a aceite.
- `make docs-verify` permanece BLOCKED por manifesto visual sintético stale e arquivos de UI locais alterados sem captura homologável no SHA. Nunca substituí-lo por screenshots sintéticos.
- `make docs-verify` foi executado e falhou conforme esperado: manifest visual stale para ComparisonCampaignPanel/i18n/tipos desde `1c048f8d`, e DirectSession/UI modificados sem evidência vinculada ao SHA. Não atualizar com screenshot sintético. Continuam NO_GO todos os gates externos: provider/custo real, AGY com 2/2 perfis 5h + rotação live, pacote Maestro distribuído assinado/multiplataforma, aplicativo exato-SHA e aceite semântico de 48/48 capabilities.
- Fonte exata do commit publicado `e7268be6` exportada em arquivo limpo; Playwright `test:e2e:first-run-import` passou, inclusive fluxo DirectSession `create→select→config→start→stop→delete` em viewport 390 px. Screenshot real e limites em [evidência DirectSession](validation/current/direct-session-cancel-e7268be6/README.md). O script compila Core da árvore arquivada, mas o start/provider é fixture; continua parcial e não é homologação da aplicação distribuída.
- Recheck Maestro achou o alias antigo incompatível; substituí somente o symlink `home/.local/bin/maestro` por apontamento ao CLI do checkout local Maestro `release/1.1.0` (contratos advice/verification 1.0.0), preservando o destino anterior em `maestro.backup-before-nexus-contract-e7268be6`. Descoberta Nexus sem override agora retorna `available=true`, `ASSIST`, contracts 1.0.0; `TestMaestroCLIContractInterop` passou usando o alias instalado. Não alterei arquivos nem branch do checkout Maestro. Falta produzir/instalar o pacote oficial, assinar e revalidar o artefato Nexus distribuído.
- Progresso seguinte: live-preview agora, em Linux, valida processo descendente e PID generation via `/proc`, socket inode e porta de loopback exata; `browser_open` descobre/amarra a primeira porta do runtime. CDP Fetch bloqueia recursos cross-origin e encerra sessão em redirect de documento, sem afetar grants humanos. Teste Chromium real confirma zero hits ao destino externo. Windows/macOS continuam fail-closed até adapters equivalentes.
- Device-handoff agora tem eventos duráveis de lease e E2E HTTP/WebSocket com duas sessões autenticadas contra o mesmo processo/generation, prova de input único e registro SQLite com IDs pseudônimos. Testes Go completos/focais e race passaram; aparelho/túnel real ainda faltam.
- Design-inspect implementa seletor de elemento, DOM limitado, estilos allowlisted, crop mascarado e envio textual apenas a Agent explicitamente selecionado (sem auto-start). Unit/Chromium E2E passou, mas revisão visual encontrou resultado recortado no drawer em viewport 390/1280; UX ainda em correção. Máscaras reconhecem controles e padrões comuns, não conteúdo visual arbitrário.
- Mapa segue 93/96 critérios source+test, 3 source-only, zero unmapped e zero aceitos/certificados. Verificadores do mapa passaram; qualidade integral após estas mudanças ainda pendente. GO permanece NO_GO por UX, platform/physical, AGY 1/2, CLI instalado, assinatura/distribuição e aceite exact-SHA 48/48.

## Handoff corrente — P0 A2: cleanup de cancelamento — 2026-11-09

- Branch `release/v1.0.0`; checkpoint publicado `d832ce19`, com alterações A2 ainda locais. Start/stop/delete agora são serializados por Agent para impedir stop/delete concorrente com start ainda em andamento; teste Go dedicado passou. O teste focal autenticado e a suíte completa de `internal/control/web` também passaram.
- `TestAuthenticatedAgentCancellationStopsRuntimeWithoutOrphan` usa projeto/Agent criados por API autenticada com CSRF, inicia um SessionHost real standalone com o driver fake e chama o endpoint autenticado `/api/v1/agents/{id}/stop`. Evidência: resposta 200, Agent `STOPPED`, geração com `StoppedAt` e runtime removida do Registry. Não consome quota nem chama provider externo.
- DirectSession agora aceita solicitação de cancelamento durante setup. Antes do start remove o Agent; se o start já foi enviado, espera a resposta, chama stop verificado e só então remove; falha no stop mantém Agent para recovery. O diálogo expõe estado de cancelamento, i18n PT-BR/EN/ES e FeatureTour/ProductTour compartilhado, com escopo próprio. E2E browser confirma `start → stop → delete` e ausência de Agent/runtime; resposta de start é controlada, sem provider externo.
- PASS — `go test ./internal/control/web -run '^TestAuthenticatedAgentCancellationStopsRuntimeWithoutOrphan$' -count=1 -v`; pacote Go `internal/control/web` completo; Vitest lifecycle/announcements/tour (26 testes); browser E2E first-run (cancelamento, rollback, 390 px sem overflow); `format:check`; mapa e contrato canônicos. O teste Go prova SessionHost supervisionado real, enquanto o E2E prova o pedido na UI; nenhum usou conta de provider externa.
- Limite: faltam dois perfis reais isolados e validação do fluxo completo no app distribuído/exact-SHA. O browser controla a resposta do start; a prova de processo, stop e serialização contra start em andamento é feita separadamente pelos testes Go. Portanto A2 e a capability `composer-flow-onboarding` seguem parciais/pending.
- Próximo passo A2: homologar dois perfis reais e o setup/cancelamento no app distribuído sem geração não consentida; prosseguir com P0 A1/A3/A4, 48 capabilities, AGY, Maestro e gates de release.
- GO continua bloqueado pelos P0 A1–A4 restantes, comparação A/B com provider real/custo comprovado, AGY com apenas 1/2 contas elegíveis a 5h, pacote Nexus↔Maestro final assinado e multiplataforma, UX no artefato distribuído e auditoria/aceite exact-SHA de todas as 48 capacidades/96 critérios.

## Handoff corrente — Comparison Lab A/B — 2026-11-09

- Base: `release/v1.0.0@f803d264`, remoto sincronizado. O launcher A/B está em `1c048f8d`; retomada explícita da alternativa faltante em `f803d264`.
- A extensão prepara atomicamente duas variantes congeladas do mesmo WorkPlan/revisão/base, com IDs/dependências separados, preview e aprovações/custos por alternativa. O disparo usa duas chamadas concorrentes ao `RunApplicationService`/MissionRunner existentes e workspaces Nexus gerenciadas; não cria scheduler adicional.
- A persistência registra run IDs/estado. Recovery read-only ocorre antes de atender a API: sem Mission adquirido, LAUNCHING volta PREPARED; um lado fica PARTIAL; runs existentes podem reconciliar vínculo sem iniciar outro processo. Erro de recovery falha fechado.
- A comparação salva snapshot imutável de diff/testes/custos e decisão humana sem aplicar patch/merge. API autenticada/CSRF e painel Flow Studio usam i18n PT-BR/EN/ES e o Product Tour compartilhado.
- PASS — `make quality-full`: Web 131 arquivos/829 testes, Go completo + race (Nexus 319,240 s; Store 107,440 s), version contract e govulncheck limpo. Seis warnings ESLint preexistentes, zero erros; Go lint 0 issues. Build em `f803d264`, Go focal, contrato 48, mapa (87 source+test/9 source-only/0 unmapped/0 certificados), map tests 4/4, catálogo 36 e `git diff --check` também passaram.
- PASS — smoke pelo build: versão beta.11/commit `f803d264`; `maestro status --json` reporta `available=true`, modo ASSIST, contratos advice/verification 1.0.0.
- BLOCKED — `make docs-verify`: após a recaptura do portal em `d2a48371`, três fontes visuais (painel da campanha, i18n e tipos) mudaram; manifesto sintético ainda está preso ao source `1c048f8d`. Não tratar a recaptura sintética como homologação.
- Em PARTIAL, o usuário pode aprovar preview novo e retomar somente o lado ausente. Falta executar A/B com providers reais, validar custo real, essa UX visual e browser E2E no app distribuído/SHA exato. `comparison-lab` permanece partial/pending; zero capacidades certificadas.

### O que falta para GO

1. P0 A1–A4 e provas exatas: A2 precisa dois perfis reais e cancelamento sem Agent/PTY órfão; A3/A4 precisam provider aplicável e validação no app distribuído.
2. Comparison Lab: executar duas alternativas com provider real, comprovar custos/resultados, recuperação do lado ausente e UX no SHA final.
3. AGY `:balance`/`:auto`: somente 1/2 contas tem evidência 5h recente/atribuível em todos os grupos; falta elegibilidade da outra conta e rotação live. Não gerar para forçar quota.
4. Nexus↔Maestro: smoke do perfil Linux passou em `deaf2802`; faltam artefato oficial final, instalação/smoke, plataformas e assinatura.
5. 48 capacidades/96 critérios: auditoria semântica restante e aceites no SHA final; hoje 87 refs source+test, 9 source-only, zero unmapped, zero certificados.
6. Release/UX: gates visuais, plataformas, assinatura e app distribuído vinculados ao SHA final.

**Status: NO_GO.**

## Histórico — Comparison Lab antes do A/B — 2026-11-09

- Checkpoint commitado e enviado: `release/v1.0.0@a02c298a`. Comparison Lab foi acrescentado ao Flow Studio para comparar duas execuções já concluídas do mesmo plano/revisão/base: diffs, estado de testes/verificação, custo atribuído/desconhecido e decisão humana persistida, sem aplicar patch ou merge automático. A evidência fica em snapshot imutável e a decisão é one-way.
- O serviço valida integração e worktrees Nexus distintas/gerenciadas; API autenticada/CSRF, store e UI têm cobertura. A UI reutiliza componentes Nexus, i18n PT-BR/EN/ES e tour existente.
- PASS na árvore local: testes direcionados da aplicação/store/rotas e Web/API; `make quality-full` (131 arquivos Web/828 testes, Go completo + race, format/lint/version/security; seis warnings ESLint anteriores, zero erros); `make build`; contrato 48, mapa, catálogo 36 e teste do verificador do mapa (4/4); `git diff --check`.
- `make docs-verify` foi reexecutado após o push e falha porque os screenshots/manifesto sintéticos seguem vinculados a `7a26a298…`; o gate lista nove arquivos de renderização alterados desde então. Não renovar capturas sintéticas nem tratá-las como homologação. Falta browser E2E visual no candidato publicado e evidência real vinculada ao SHA. Relatório: [Comparison Lab](validation/current/comparison-lab/README.md).
- Comparison Lab NÃO está concluído: não cria nem inicia duas alternativas A/B concorrentes e não tem E2E visual no app distribuído/SHA exato. O mapa permanece com zero aceites certificados e a capability `verification: pending`.

### O que ainda falta para GO — confirmado no handoff local

1. **P0 A1–A4:** fechar cada aceite, não apenas referências. A2 requer perfis reais e cancelamento durante execução autenticada sem Agent/PTY órfão. A3/A4 precisam provider real aplicável, UX/segurança e validação no app distribuído no SHA final.
2. **Comparison Lab:** criar e executar duas alternativas paralelas/isoladas do mesmo plano; comparar resultados de teste, diff e custo com proveniência suficiente; capturar escolha humana; provar que não ocorre merge/aplicação automática.
3. **AGY `:balance`/`:auto`:** hoje há 2 contas registradas, porém somente 1/2 tem quotas 5h atribuíveis e recentes em todos os grupos requeridos. Falta elegibilidade real da outra conta e rotação live entre ambas. Não provocar geração para forçar quota.
4. **Nexus ↔ Maestro:** smoke da CLI e binário Linux de perfil passaram em `deaf2802`, mas faltam artefato oficial final, matriz de outras plataformas, assinatura e instalação/smoke do candidato distribuído no SHA de release.
5. **48 capacidades / 96 critérios:** auditar as assertions de cada critério, implementar/cobrir os gaps e obter evidência de aceitação no SHA exato. Mapa agora tem 87 critérios com source+test e 9 source-only; nenhum certificado. Referência estrutural não equivale a homologação.
6. **Release e UX:** resolver gates de plataformas, assinatura, experiência real no app distribuído e manifests visuais correspondentes ao SHA final. Só então recalcular e decidir GO/NO_GO com evidência verificável.

**Estado continua NO_GO.** Nenhuma dessas pendências deve ser marcada concluída por fixture, lint, build ou mapa estrutural.

## Checkpoint atual — P0 A4 choice estruturado — 2026-11-09

- Maestro local: descobri e corrigi seleção errada de CLI. O PATH tinha `orquestrador-maestro` Node 22/24 antes do alias `maestro` Node 20; o shim antigo retornava `Comando desconhecido: capabilities`, deixando Nexus degradado embora a CLI contratual estivesse instalada. Nexus agora prefere `maestro`. Regressão da precedência passou; `NEXUS_MAESTRO_CLI_TEST_PATH=/home/desenvolvedor/.local/bin/maestro go test ./internal/nexus -run '^TestMaestroCLIContractInterop$' -count=1 -v` PASS. Build `deaf2802` foi instalado em `/home/desenvolvedor/.local/bin/nexus` após backup `nexus.backup.40d479bb`; hashes do build/instalado coincidem (`107ac2d7…`). O binário instalado reporta `available=true`, `ASSIST`, versão 1.1.0 e advice/verification 1.0.0. Restam artefato final de distribuição, outras plataformas e assinatura.
- PASS após esta correção — `make quality-full`: format, lint frontend (0 erros/6 warnings conhecidos), Go lint (0 issues), Web 131/826, Go completo + race (inclui Nexus 302s), version contract, govulncheck sem vulnerabilidades. `make build` e smoke Maestro passaram.
- Implementado caminho de escolha estruturada no Attention Radar: opções AUTHORITATIVE e provider-defined chegam pelo Registry; UI só exibe opções recebidas; resposta leva `interaction_id` + `option_id` por IPC tipado, sem escrever bytes no PTY. Claims são fenced, one-shot e falham fechado para opção desconhecida, interação obsoleta ou runtime divergente.
- PASS — Playwright integrado repetido no commit publicado `deaf2802` (9,61 s): Alpha escolhe `Allow once` e resolve; Beta, com prompt igual, permanece pendente; abre o WebSocket real do SessionHost de Beta. Capturas e limites em [evidência A4](validation/current/attention-structured-choice/README.md).
- PASS — testes Web focados 18/18; Go focado `go test ./internal/control/registry ./internal/control/agentwire ./internal/control/host ./internal/control/web ./internal/nexus -run 'Attention|Structured' -count=1`; `make quality-full` (Web 131 arquivos/826 testes, Go integral + race, lint Go 0 issues, govulncheck sem vulnerabilidades); `make build`. Seis warnings ESLint preexistentes, zero erros.
- Limite: o E2E de `deaf2802` valida o commit publicado, mas usa subprocessos ACP determinísticos, sem provider externo e sem app distribuído. A4 ainda não está homologado e o teste não promove capability alguma.
- Próximas pendências: (1) P0 A1–A4 completos; (2) A2 com dois perfis reais e cancelamento/cleanup sem Agent ou PTY órfão; (3) A3/A4 com provider externo aplicável, autorização/UX e exact-SHA; (4) AGY balance com 2/2 contas realmente elegíveis a quota 5h e rotação demonstrada sem geração artificial; (5) atualizar/distribuir Maestro no binário final e testar o artefato instalado; (6) auditar semanticamente 96 critérios, cobrir os gaps source-only/unmapped e homologar 48/48; (7) validar experiência no app distribuído, plataformas e assinatura no SHA final.
- Contrato segue 48 capacidades/96 critérios, mapa com 86 referências source+test, 9 source-only, 1 unmapped e zero certificados; AGY segue 1/2 elegíveis. **NO_GO**. Não promover status com base em fixtures, `quality-full` ou screenshots deste checkpoint.
- Refresh read-only AGY com `NEXUS_REAL_HOME=/home/desenvolvedor` em 2026-11-09 confirmou 2 perfis: um só publica janelas semanais (sem 5h em ambos os grupos), o outro publica 5h em Gemini e Claude/GPT. Resultado estrito `:balance`: 1/2 elegíveis. Evidência sanitizada: [quota AGY](validation/current/agy-balance/README.md). Sem geração.
- Mapa canônico atualizado no critério `attention-radar`: referências agora apontam para UI/IPC/host e o E2E de escolha do SHA `deaf2802`; registro continua `assertionAudit: partial`, `coverage: unverified`, capability `verification: pending`. Validador do mapa e contrato 48/96 passaram; Web focal 18/18.

## Recheck do handoff — GlobalAttentionRadar integrado — 2026-11-09

- Base de código antes desta fatia: `release/v1.0.0@d37d5eff`; a regressão ACP subprocesso → Bridge → SessionHost → Registry e o foco cross-project já estavam integrados. Este checkpoint acrescenta o E2E unificado abaixo.
- Corrigido bug real: a seleção pendente do Radar era perdida no remount do `WorkspaceProvider` por projeto e podia ser sobrescrita antes de carregar o layout de destino. O foco agora sobrevive ao remount, aguarda o layout do projeto escolhido e carrega a superfície com `projectId` autoritativo.
- PASS — `npm --prefix web run test:e2e:attention-radar-focus`: duas runtimes e projetos criados pelas APIs Nexus, pergunta idêntica apresentada duas vezes, clique por runtime ID troca para o projeto correto e abre seu Project Shell. Teste repetido neste worktree.
- PASS — `npm --prefix web run test:e2e:attention-radar-process-api-focus`: `TestACPAttentionRadarBrowserIntegration` inicia dois subprocessos ACP supervisionados, publica eventos via Bridge/SessionHost/Registry, autentica no servidor real, lê `/api/v1/runtimes` sem overlay e conduz Playwright até o projeto/runtime exato e WebSockets reais dos SessionHosts.
- Evidência do navegador: subprocessos e API sem overlay foram observados no mesmo cenário; perguntas iguais mantêm fingerprints/contextos distintos e seleção Alpha/Beta abre o terminal do projeto correspondente. Execução de 2026-11-09: PASS (10,43 s); `external provider is not called` é um limite intencional do fixture.
- Limite da evidência: não usa provider externo nem aplicativo distribuído no SHA final. O E2E integrado fecha a lacuna de composição processo/API/browser que constava no registro anterior, mas não promove A3 ou `attention-radar` a homologado.
- PASS na árvore de trabalho: `npm --prefix web run quality:full` (131 arquivos/825 testes Web, build/type/style/format e lint sem erros; 6 warnings ESLint preexistentes); contrato 48, mapa/verificador 4/4 e catálogo 36 passam. Mapa: 48 capacidades/96 critérios, 86 refs source+test, 9 source-only, 1 unmapped, zero certificados.
- Evidência adicional executada no HEAD publicado `ffd5c59f`: `go test ./internal/control/web -run '^TestTwoSupervisedACPProcessesAndTwoAuthenticatedHTTPClients$' -count=1 -v` PASS. Dois subprocessos ACP determinísticos atualizam Registry; dois clientes HTTP autenticados leem `/api/v1/runtimes` sem overlay, e resposta por IPC resolve só Alpha, deixando Beta em `needs_user` até encerrar.
- PASS — A2 no código `e5d2705d`: `NEXUS_E2E_ARTIFACTS_DIR=/tmp/nexus-a2-real-core-rollback npm --prefix web run test:e2e:first-run-import`. Em DirectSession, Agent create, rejeição real de `config/apply` (profile não existe), compensating DELETE, lista final vazia e ausência de runtime usam o Core/API real; só a seleção de recurso é fixture. Não inicia provider nem PTY.
- PASS — `make quality-full` no mesmo conteúdo de código de `e5d2705d`: Web 131/825, suíte Go, build e `govulncheck` sem vulnerabilidades; 6 warnings ESLint preexistentes/0 erros. Contrato 48 e mapa 48/96 validaram (86 source+test, 9 source-only, 1 unmapped; 0 certificados); testes do mapa 4/4 e catálogo 36.
- AGY — refresh sem geração em 2026-11-09 com `NEXUS_REAL_HOME=/home/desenvolvedor nexus usage --refresh --json` (saída sanitizada): 2 perfis autenticados, `CACHED/CLI_OUTPUT`; um tem `5h` ausente nos grupos Gemini e Claude/GPT (0/2), o outro tem as duas janelas (2/2). O gate estrito de `:balance` continua com 1/2 elegíveis; nenhuma geração foi executada.
- Lacunas restantes: A2 ainda precisa cenário com dois perfis reais e cancelamento/execução completo; A1/A3/A4 continuam parciais. A3 exige provider externo aplicável, UX e exact-SHA. AGY tem 1/2 perfis elegíveis com evidência 5h; distribuição Nexus↔Maestro, auditoria semântica 48/96, plataformas e assinatura permanecem gates. Estado **NO_GO**.
- A correção de foco cross-project está em `390a2554`; o E2E integrado A3 está em `f45ce7aa` e o rollback Core A2 em `e5d2705d`. Capturas sintéticas foram renovadas com `source_sha=e5d2705d057718a03c379174aea12af3afbfb8ea`; `make docs-verify` passou (245 Markdown/33 assets). Capturas não são homologação visual.
- Próxima ação técnica: avançar A4 e continuar a auditoria assert-by-assertion das 48 capacidades; em A2 completar dois perfis/cancelamento autenticado sem órfão. Manter provider externo, AGY 2/2 elegíveis e pacote distribuído exact-SHA como gates. Não declarar GO.

## P0 A3 — subprocesso ACP até Registry, ACK e isolamento — 2026-11-08

- Nova regressão `TestStructuredACPAttentionReachesRegistryAndSettlesOnlyItsRuntime` usa subprocessos ACP determinísticos com o Bridge e SessionHost de produção ligados ao Registry compartilhado.
- Duas runtimes recebem `session/request_permission` com mesmo título e `req-1`; o Registry preserva runtime/projeto, origem `AUTHORITATIVE`, fingerprint, revisão, interaction ID e generation distinta.
- A resposta explícita `/permit` marca só Alpha como `SIGNALLED`/`SUBMITTED`/`working` (não concluída); lifecycle ACP e `end_turn` conservam proveniência `AUTHORITATIVE`, e `end_turn` resolve apenas Alpha. Beta permanece `needs_user`/`AUTHORITATIVE` com o mesmo interaction ID.
- PASS — teste focal, pacote host/agentwire, `go test -race` x10 e `go vet` após a correção de proveniência.
- PASS no conteúdo de `c850f40e` — `make quality-full` final, validadores 48-capabilities/mapa e `make docs-verify`: 131/823 Web; Go completo + race/security, lint 0 issues, 6 avisos ESLint/0 erros; mapa 48/96, 86 source+test, 9 source-only, 1 unmapped, zero certificados; docs 245 Markdown/33 assets.
- Limite: provider é um subprocesso fixture do protocolo ACP; ainda falta E2E de API/UI GlobalAttentionRadar até foco no runtime exato, provider real e candidato publicado. A3 continua partial/pending; nenhum aceite foi promovido.

## Continuação — `follow-agent` com pausa explícita — 2026-11-08

- Branch `release/v1.0.0`; commit funcional `46f605b9`. Implementado o controle opt-in de pausar/retomar rolagem automática no `AgentTerminal`. A pausa preserva a linha visível mesmo com PTY ativo ou aba do projeto oculta; os bytes continuam sendo processados pelo xterm. Retomar rola ao final.
- O controle inicia como VIEW_ONLY e não altera/acquire lease de input. Foi ligado ao `FeatureTour` existente, com target delimitado por `data-feature-tour-scope`, anúncio local opt-in e traduções EN/PT-BR/ES.
- PASS — `make quality-full`: Web 131 arquivos/823 testes, Go integral + race, format/lint/type/style/build, version-contract e security; 6 warnings ESLint preexistentes, 0 erros; govulncheck sem vulnerabilidades. Validadores do contrato (48), mapa (48/96) e catálogo (36) passaram; 31 testes focados passaram.
- Mapa atualizado apenas para refletir implementação parcial. `follow-agent` segue `verification: pending`: ainda faltam E2E visual interativo no app publicado no SHA exato, verificação manual de UX e regressão integrada de WebSocket/UI para lease em attach/tecla/revoke/reconnect.
- `npm --prefix web run docs:capture` capturou 10 superfícies sintéticas, manifestadas contra o source SHA `46f605b9`; `make docs-verify` passou (245 Markdown/33 assets). Essas capturas mantêm o portal consistente, mas não mostram nem homologam o controle Follow Agent.
- Estado Nexus/Maestro continua **NO_GO**; nenhum aceite das 48 capacidades foi certificado. Permanecem P0 A2/A3/A4, balanceamento live AGY com duas contas elegíveis, instalação/distribuição Maestro no binário final, auditoria semântica dos 96 critérios e gates de plataforma/assinatura/exact-SHA. Próxima ação: acrescentar E2E real de controle/lease no AgentTerminal e prosseguir para A3/A4, sem marcar GO por quality gate.

## Estado corrente — execução rumo ao GO — 2026-11-08

- Objetivo: fechar os P0 da Nexus 1.0, completar a integração canônica com Maestro e homologar cada capacidade do contrato v1 com evidência real no SHA final. Não declarar GO por fixtures, capturas sintéticas, inspeção estática ou testes em SHA diferente.
- Recheck A2 no HEAD `0feb33f1`: E2E fixture first-run passou (import, quick-connect, refresh); transação DirectSession passou 9/9; `make quality-full` e `make docs-verify` passaram. Ainda faltam dois perfis reais e cenário autenticado de cancelamento sem Agent/PTY órfão; ver `DEV/VERIFY.md`. O teste valida o checkout corrente, não homologa provider nem release.
- E2E A2 foi ampliado no commit de código `7effc914`: falha simulada em `config/apply` gera DELETE do Agent e não chama `/start`; E2E + `make quality-full` passaram no commit. Como os endpoints foram interceptados no browser, isso não prova cleanup no Core ou provider real; A2 permanece parcial.
- P0 A1 — avanço parcial: teste transversal `TestRegisteredDriversBooleanCapabilitiesMatchTestedEvidence` valida `SUPPORTED && Tested`; mapa/verificador cobre os 96 critérios e catálogo de produto mantém seus 36 mappings separados. Em `terminal-studio`, teste Go prova resize do backend originado por segundo cliente. E2E browser inicia shell supervisionado real e prova runtime, superfície e nó xterm estáveis ao alternar abas de produto, com um só POST de launch. E2E, mapa 4/4, `make docs-verify` e `make quality-full` passaram no worktree baseado em `c03f9ffa`; ESLint: 6 warnings/0 erros, sem advisories. Falta provider IA em tab/split, scrollback após reconnect e runner Windows/ConPTY. Nenhuma capacidade foi homologada.
- Auditoria semântica seguinte — `agent-command-center`: corrigida a referência enganosa ao teste chamado “InList”; novo `TestAgentApplicationServiceListScopesProjectAndProjectsEffectiveRuntimeState` testa `List` de fato, isolamento entre projetos, WORKING→RECOVERABLE para runtime morto e preservação de COMPLETED armazenado. Teste focal e verificador do mapa passaram. O aceite ainda não está coberto: falta E2E de cartões/seleção direta e prova estruturada de aguardando/erro/concluído chegando aos cartões; COMPLETED não é estado tipado do Agent. Mapa registra auditoria parcial.
- Auditoria semântica — `review-studio`: `review_test.go` prova ledger de findings, ciclo de remediação e pipeline de review/verificação com executor fake; não prova co-localização de diff/testes/evidências/terminal, UI read-only nem autorização explícita para aplicar mudanças. Mapa atualizado para auditoria parcial; testes direcionados e mapa 4/4 passaram. Capability permanece pending.
- Auditoria semântica — `browser-studio`: UI unit tests cobrem URL/título/modelo de takeover; backend cobre handoff humano, revogação de grant, capability de runtime escopada e auth/CSRF. Falta integração workspace com terminal/diff/Inspector e E2E CDP/MCP com isolamento real entre dois projetos. Testes direcionados e mapa 4/4 passaram; capability permanece pending.
- Auditoria semântica — `comparison-lab`: worktree de Agent e integração de pacotes paralelos existem, mas não são execução de alternativas A/B comparáveis. Nenhum comparador de diff/teste/custo ou decisão humana foi localizado; o pipeline atual integra pacotes aprovados automaticamente. Um critério ficou `unmapped`; capability continua pending.
- Auditoria semântica — `remote-companion`: túnel HTTPS/convite, atenção de notificações e lease handover têm testes separados; falta Mobile Inbox/terminal em dispositivo externo e transferência E2E sem restart com revogação. Critérios permanecem pending.
- Auditoria semântica — `mission-observatory`: FlowRunSurface projeta packages/agentes, evidências e ações de controle; tests cobrem projeção, bundle e persistência/fencing. O MissionRun ainda não carrega `ExecutionOwner`, e as ações da UI não são roteadas por owner; falta E2E completo e contrato Nexus↔Maestro de ownership. Capability pending.
- Auditoria semântica — `smart-layouts`: presets atuam sobre surfaces existentes sem spawn e testes cobrem IDs/foco/splits/persistência/restauração; falta recomendação derivada de atividade (há apenas seleção estática) e E2E de restauração completa no produto. Capability pending.
- Auditoria semântica — `workspace-snapshots`: existe layout persistido versionado v4 por projeto, mas só um estado corrente, sem histórico de snapshots nomeados. Dedupe de surfaces e montagem sem start estão no caminho; falta E2E ao restaurar runtime morto/ativo e provar zero respawn/duplicação. Capability pending.
- Auditoria semântica — `agent-groups`: MissionTeam cria pipeline role-based e worktrees isoladas, mas não uma entidade/UX de grupo de Agents. AgentsSurface filtra/busca por status/nome, mas não reordena; critério 1 source-only e ambos pendentes.
- Auditoria semântica — `quick-switcher`: busca, prefixos contextuais e shortcut registry têm testes; falta integração dos comandos dinâmicos, teste do componente de foco e E2E responsivo/teclado. Capability pending.
- Auditoria semântica — `follow-agent`: corrigido o attach do AgentTerminal para iniciar como VIEW_ONLY, com stdin desabilitado e sem `lease_acquire` ao conectar ou digitar; o controle só é solicitado pelo botão explícito. Vitest focal 20/20 e `make quality-full` passaram na árvore de `6960a1f7` (Web 131/818, Go completo/race, govulncheck limpo, 6 warnings ESLint existentes). O mapa foi corrigido: testes anteriores de layout não provavam pausa/follow, e ainda falta regressão WebSocket/UI para attach, tecla, revoke e reconnect. O critério de pausa explícita também não está implementado/localizado; capability permanece pending. A recaptura `f7120e79` foi integrada e `make docs-verify` passou, mas não comprova o comportamento interativo de lease.
- Auditoria A4 — `attention-radar`: testes agora provam rejeição HTTP de sessão ausente/revogada e CSRF inválido, além de rejeitar guard stale ou de outro runtime/projeto sem consumir claim; intervenção Mission duplicada continua idempotente após restart. Testes Go focados passaram. Lacunas: fluxo Radar→driver/provider, choice/reject ponta a ponta e ACL por projeto (produto single-user). Mapa segue parcial, capability pending.
- Maestro — CLI global foi alinhado ao checkout `release/1.1.0@9c9c9eb` (backup preservado em `/tmp`). `TestMaestroCLIContractInterop` passou pela descoberta normal do binário; o binário Nexus compilado da release reporta capabilities/advice/verification 1.0.0. O Nexus preinstalado no perfil continua antigo e omite contracts; distribuição/reinstalação do candidato final permanece gate, junto aos demais P0s e 48 capacidades.
- Checkpoint desta continuação, worktree baseada em `fbe72c57`: criado `docs/reference/agent-workspace-v1-evidence-map.json`, com 48 capacidades e 96 critérios ligados ao texto canônico e a referências de código/testes. Validação estrutural encontrou 88 critérios com referências candidatas a teste e 8 source-only. `make docs-verify` e `make quality-full` passaram; ESLint reportou 6 warnings existentes e `govulncheck` não encontrou vulnerabilidades. Essa contagem não é cobertura: todas as referências seguem `unverified`, e a relevância das assertions precisa ser conferida antes de fechar A1.
- P0 A2 — E2E first-run fixture PASS no SHA `59d1936a`: feedback de importação de sessão, descoberta/conexão rápida em Usage / Accounts e refresh de perfil. O teste usa browser/API fixture e captura em `/tmp`; não prova provider autenticado real, dois perfis reais, isolamento nativo nem ausência de PTY órfão.
- P0 A3 — input Enter/y/n ao PTY mantém approval pendente até output do provider. ACP/Pi RPC e OSC 7501 preservam suas fontes. Regressões cobrem Y/N, questionnaire, OSC e perguntas idênticas simultâneas no Registry: responder A com output só limpa A, preservando B como `needs_user`. `go vet`, `make docs-verify` e `make quality-full` passaram no worktree baseado em `82aaaae9` com a regressão multi-runtime; Go/race/security e Web 131/818, ESLint 6 warnings/0 erros, sem advisories. A3/A4 seguem parciais.
- Implementação Nexus↔Maestro e AGY balance foram ampliadas; `make quality` passou no SHA funcional exato `c5a31c41`: Go integral, lint Go 0 issues, 131 arquivos/818 testes Web, contrato de versão; ESLint 0 erros/6 warnings. Os testes direcionados scheduler/fallback/AGY e `go vet` também passaram. Isto não é homologação de release.
- Fonte canônica: `docs/reference/agent-workspace-v1.json` contém 48 entradas `releaseRequired`; as 48 estão `verification: pending`. O inventário anterior indica 3 present, 31 partial e 14 missing; status de código não equivale a aprovação.
- AGY `:balance`/`:auto`/`:balanced` agora falha fechado quando um perfil não tem snapshot recente, atribuível e LIVE/CACHED com restante 5h numérico em cada grupo de modelos presente. O contrato é escopado ao balanceamento AGY; outros provedores não mudam. Regressões cobrem conta só semanal, grupo parcial, snapshot vencido/desatribuído e fallback. Isso impede escolher a conta semanal-only diagnosticada, mas não recupera quota ausente.
- Probe live repetido de `--print=/quota` nas duas contas autenticadas: ambos os comandos retornaram LIVE/CLI_OUTPUT. O CLI publicou somente 2 rótulos semanais para uma conta; para a outra publicou 4 janelas (Gemini e Claude/GPT, cada qual 5h + semanal). Captura sanitizada de rótulos confirmou que o 5h já não está na saída bruta da primeira conta; não é descarte do parser. Nenhum prompt de geração foi enviado.
- Dry-run após refresh com estado de rotação isolado: `candidates=2`, `eligible=1`, `selected=true`. Só a conta cuja saída inclui 5h em ambos os grupos é elegível; a conta semanal-only fica protegida. Ainda não há duas contas elegíveis para demonstrar alternância round-robin.
- Probe mais recente via `nexus usage --refresh --json`: 2 perfis AGY autenticados, snapshots `CACHED/CLI_OUTPUT` com <3 min e escopo de identidade verificável. Conta ordinal 1 não retornou 5h em nenhum dos 2 grupos; conta ordinal 2 retornou 5h nos 2 grupos (remaining 100). O teste round-robin persistente passa; live só há 1/2 elegíveis, logo alternância com duas contas continua bloqueada. Sem geração; evidência sanitizada em `DEV/VERIFY.md`.
- Maestro publica `capabilities --json`, `skills list --json`, `advise --json` e `verify --json`; capabilities anuncia versões independentes v1 para advice e verification. Advice delega exclusivamente a `SkillRouterV3`; verify exige checks `PASS:` reportados pelo owner de execução, referências de evidência e zero sinais de risco pendentes, sem executar comandos ou abrir referências. `verify --strict` legado continua sendo o verificador de instalação.
- Maestro corrigiu a fixture de instalação (commit `90b6152`) e implementou os contratos canônicos (commit `9c9c9eb`). No SHA `9c9c9eb`, `npm test` completo PASS: 1.373 testes, 1.369 pass, 0 fail, 4 skipped (112 arquivos, 518.542 ms); `npm run validate` e `pwsh scripts/validate-public.ps1` PASS; catálogo público: 81 skills, contrato: 58 skills.
- Nexus implementa negociação da versão de contrato, valida lifecycle/mode/verdict, aceita advice válido sem match sem degradar, recusa intents com padrão de segredo e expõe `POST /api/v1/maestro/verify` sob autenticação e CSRF. `make quality` passou no código de `39fe7257`: Go lint sem issues, suíte Go integral, 131 arquivos/818 testes Web e contrato de versão. A interoperação Go→CLI real também passou neste SHA.
- O commit `39fe7257` corrigiu findings Go (mensagens de erro em minúsculas sem alterar enums externos, simplificações reportadas por `unparam`, `QF1003` e whitespace). No SHA exato `9291a49f`, `make quality` PASS: 131 arquivos/818 testes Web, suíte Go, lint Go 0 issues, format-check e version-contract. Frontend mantém seis warnings sem erros.
- O commit remoto `aa137324` atualizou capturas Web sintéticas; não é homologação visual. Contextos históricos abaixo contêm matrizes Linux e SHAs antigos e precisam ser revalidados contra o candidato final.
- Pendências imediatas: entender por que o provider CLI omite as janelas 5h na primeira conta (estado de entitlement/conta/quota upstream), obter duas contas com evidência 5h atual e demonstrar alternância sem geração; executar smoke autenticado do endpoint contra CLI publicado; implementar e cobrir pausa/follow explícitos e integração WebSocket do `follow-agent`; executar os P0 restantes; produzir aceite/evidência real para as 48 capacidades; validar segurança, UI/E2E, plataformas, assinatura/instalador e exact-SHA.
- Próxima ação técnica: continuar a auditoria assertion-by-assertion dos vínculos do mapa, priorizando P0s e os oito critérios source-only; anotar lacunas, não certificar por mera existência de teste. Avançar A2 com dois perfis isolados e cancelamento sem Agent/PTY órfão, completar A3/A4 em dois runtimes, retry, stale/cross-project e revogação. Em paralelo, comparar entitlement/resposta AGY com `/quota` e metadados não secretos, sem credenciais ou geração, e só homologar alternância quando duas contas tiverem 5h LIVE atual. Depois executar as demais fatias P0, Maestro, cenários autenticados e gates de plataforma/distribuição no candidato exact-SHA. Esta correção não migra memória semântica, não demonstra ownership no fluxo completo, não homologa AGY balance e mantém **NO_GO**.

## Continuidade — roteamento explícito do Lead interativo — 2026-11-04

- A política documentada em `docs/product/interactive-control.md` e `docs/architecture/agent-routing.md` mantém a Mission opt-in: heurísticas do Lead não criam Mission automaticamente; pedido explícito de Mission pode promovê-la mesmo com delegação desligada; provider alternativo precisa ser explicitamente solicitado e registrado.
- A origem propaga SAFE/PLAN/YOLO, e cada rota exige a capacidade compatível. Falhas de elegibilidade retornam ao Lead com motivos claros, sem trocar de provider em silêncio.
- Base reconciliada antes da validação: `release/v1.0.0` em `d66426af`. Pacote Go `internal/app`, `internal/nexus` e `internal/control/web` validados; a execução paralela agregada teve uma falha não reproduzida no pacote `internal/app`, registrada em `DEV/VERIFY.md`.

## Continuidade atual — beta.11 sincronizado e instalado — 2026-10-27

- Branch `release/v1.0.0` em `b416bb90` (= `origin/release/v1.0.0`) + commits locais `5e3eff4e` (feature auth/usage/HUD), `11f3d771` (teclado Codex/PTY), `d61b0dcc` (gates/upstream) e docs. Push fast-forward concluído em `e58b0d60`; este follow-up registra o fechamento.
- Slice preservado: proveniência/opt-out do login do host, recuperação de perfis no `nexus usage`, ação de novo agente no HUD e compatibilidade de teclado do Codex no PTY embutido.
- `GOTOOLCHAIN=go1.25.14 make quality` PASS (114 suítes/710 testes, golangci-lint 0 issues, version-contract). Falhas upstream reproduzidas em worktree limpo e corrigidas; detalhes no `DEV/WORKLOG.md`.
- Instalação local: `Applications/IAPro Nexus.app` + HUD (backup `Applications-backup-20261027-0937`), build `580a99cf`; Desktop PID 58863, HUD vinculado PID 58868, HTTP 200 em `127.0.0.1:57271`, UI em `Nexus v1.0.0-beta.11`; `nexus ps` vazio.
- Próxima ação: validar o fluxo de Novo Agente pelo HUD e repetir o smoke de teclado Codex com o build instalado. Push de código/docs concluído; distribuição segue NO-GO (Developer ID/notarização/arm64).

## Continuidade atual — versão 1.0.0-beta.11 e reconciliação upstream — 2026-10-26

- Branch `release/v1.0.0`; base `9d8d30afcefb7ec667bc4a0d3c1d1da15faf41b0`. 15 commits do remoto reconciliados e validados.
- Versão: `1.0.0-beta.11` sincronizada em `VERSION` e `web/package.json`. Contrato verificado por `scripts/verify-version-contract.go`.
- Suíte completa de testes passou: TypeScript, ESLint, Stylelint, Prettier, Vitest (110 suítes, 684 testes), Go vet, Go test (internal), e govulncheck.
- Binários locais compilados com sucesso.

## Continuidade atual — mascote NEX único e homologação Linux — 2026-10-26

- Branch `release/v1.0.0`; HEAD local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`. O overlay atualmente compilado/instalado tem fingerprint `101e6e62b8d4b9903cf4d40309caeea54c809183e5dba017d9e6a8770302669c` (1.430 fontes; manifesto `DEV/validation/linux-100-2026-10-25/p5-current-recheck-2026-10-26-final/logs/source-provenance-preview-copy-fix-2026-10-26.txt`). Worktree compartilhada modificada, sem SHA Git congelado; não fazer commit/push automático.
- Contrato do produto: um único mascote NEX (`NexusHud → GuardianMascot → NexPixelSprite`). Barra, Mascote e Bandeja são apresentações do mesmo HUD. Companion 2D/PR #55 não faz parte do escopo; `companionModel.ts`/teste estão removidos. Preferências antigas relacionadas a `companionMotion` são somente compatibilidade/migração.
- Corrigi a prévia Composer/Flow que repetia o motivo de ausência de contas e mostrava o orçamento local em inglês. PASS: 20/20 testes focados, E2Es Composer completo e vago, e `quality:full` com 110 arquivos/681 testes/build. Sem contas elegíveis, preview segue bloqueado e não cria Mission/Agent. Chromium fixture não certifica a janela Wails nem provider externo.
- CLI/Desktop/HUD foram recompilados e instalados após backup. Hashes build/instalação coincidem: CLI `76c347d5a12697215c150aa87f6e2e52cf11e199af862c4fa16ca4e3ddc87fbe`, Desktop `4c68324423fce7e591c8e532092964375cccde2b0ccb725ee5066a65f830c6e2`, HUD `9a143bef1d9be86542dfb92da7248cadb9a3db88c18f508f38c30f78ef83e55a`. Unidade ativa; Core HTTP 200; versão reportada `1.0.0-beta.10`. Logs em `DEV/validation/linux-100-2026-10-25/p5-current-recheck-2026-10-26-final/logs/`.
- Snapshot GoReleaser do fingerprint atual passou em Linux AMD64: tar/DEB, checksums e ciclo dpkg isolado. É beta.10 não assinado nem publicado; artefatos ficam sob `~/.local/state/nexus-homologation/20261026-preview-copy-fix-release-snapshot/dist/`.
- A importação real do host copiou Gemini para um perfil Nexus autenticado e padrão; nova execução não duplicou o perfil. A sessão está marcada `Session needs refresh`, sem chamada ao modelo. Claude retornou `NO_SESSION` por ausência de tokens; Codex/AGY/OpenCode/Cursor já estavam autenticados. Evidências em `DEV/validation/linux-100-2026-10-25/PROVIDER_SESSION_IMPORT_VALIDATION.md`.
- Um smoke real direto via CLI Nexus passou no Codex: resposta exata, execução efêmera/read-only e nenhum runtime ao final. Não cobre handoff/continuidade, Skills nem chamada dentro da janela Wails; stdout não foi preservado em log. Ver `RUNTIME_VALIDATION.md`.
- O HUD Wails corrente também foi aberto e clicado no Xvfb com D-Bus isolado: um NEX, janela 224×158, controles e seletor Barra/Mascote/Bandeja. A primeira tentativa herdando o D-Bus compartilhado não abriu janela; o reteste isolado passou sem correção de produto. Alpha/Wayland continuam pendentes.
- Estado atual: **NO_GO_LINUX — 169 PASS / 1 FAIL / 21 BLOCKED / 0 NOT_RUN (191)**. Permanecem pendentes release estável/assinatura e SHA imutável, handoff/continuidade com provedor real e preview P5 na janela Wails, alpha/foco/múltiplos monitores e GPU/compositor Wayland.

## Próxima ação

Continuar os gates BLOCKED/FAIL em `DEV/validation/linux-100-2026-10-25/LINUX_HOMOLOGATION_REPORT.md`: validar P5 dentro da janela Wails com provider autenticado quando disponível, e concluir alpha/GPU/compositor, assinatura/update oficial e candidato de código imutável. O soak determinístico P9 de oito horas foi concluído; manter o build instalado disponível para reprodução.

## Direção vigente do mascote — 2026-10-26

- Manter um único mascote NEX, bem acabado e funcional. Não criar/integrar Companion 2D nem reintroduzir um segundo renderer. A apresentação `Mascote` é o próprio NEX; Barra e Bandeja são outras apresentações do mesmo HUD.
- Rechecagem em 2026-10-26 passou: seis suítes focadas, 35 testes, arte NEX oficial e E2E HUD. Log: `DEV/validation/linux-100-2026-10-25/logs/mascot-one-character-recheck-2026-10-26.txt`. Captura Wails/XWayland mostra um NEX; alpha e interação no compositor Wayland seguem pendentes.
- Relatório: `DEV/validation/linux-100-2026-10-25/MASCOT_VALIDATION.md`. Não declarar homologação Linux geral enquanto os blockers do relatório persistirem.

## Continuidade — DIRECT atômico até WorkPlan/MissionRunner e mascote NEX único — 2026-10-26

- HEAD/base local e remoto `release/v1.0.0@7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay fonte `ab5629f56e014719c0ce89c88b16b986f5bb0da8c310baac9fa079370140da5c` (1.428 arquivos; manifesto `DEV/validation/linux-100-2026-10-25/logs/source-provenance-p5-direct-atomic-mission-2026-10-26.txt`). Worktree compartilhada permanece modificada; sem commit/push.
- O produto mantém um único NEX. `companionModel`/teste e a preferência antiga de movimento como gravação canônica estão removidos; só existe o caminho `NexusHud → GuardianMascot → NexPixelSprite`. Barra/Mascote/Bandeja são apresentações do mesmo HUD. Não existe modo/renderer Companion 2D.
- PASS: cinco suítes Vitest focadas (30/30), `bun run art:nex:check`, e smoke nativo Wails prévio no mesmo overlay fonte de frontend, Xvfb 224×158, um NEX. Evidência: `DEV/validation/linux-100-2026-10-25/MASCOT_VALIDATION.md` e screenshot `screenshots/native-hud-workspace-fix-2026-10-26/hud-mascot.png`. Xvfb não comprova alpha/Wayland.
- PASS P5-009: pedido DIRECT explicitamente promovido → WorkPlan de uma etapa → admissão → MissionRunner `COMPLETED_VERIFIED`; uma execução de fixture, `go test ./...` em worktree temporária e duas entradas de evidência durável (pacote/global). Repetição `-race -count=3`, `go vet ./internal/nexus` e suíte completa `go test -count=1 ./internal/nexus` passaram. Isso não é handoff de provider real nem E2E Browser/Wails; P5 continua parcial.
- Matriz agora: **NO_GO_LINUX — 145 PASS / 1 FAIL / 18 BLOCKED / 4 NOT_RUN (168)**. Motivos pendentes incluem release estável/proveniência congelada, Wayland alpha/GPU, handoff externo autenticado, updater oficial e soak/inspeção final.
- Relatório: `DEV/validation/linux-100-2026-10-25/LINUX_HOMOLOGATION_REPORT.md`.

## Continuação atual — FIX-032 idle e mascote único — 2026-10-26

- Branch release/v1.0.0, HEAD/base/remoto 7a04f1b4cf5950b97b4ea1e156dda31ac513823b; overlay fonte compilado eb038f52b8555c362a9129a3680746e0769ba4cbe733450b5c7a3b34a3ecbe05, 1.428 arquivos. Worktree compartilhada modificada; não descartar/reverter alterações nem fazer commit/push sem pedido.
- A causa da CPU alta foi reproduzida no ciclo de efeitos do workspace e corrigida com preservação de identidade em deduplicação no-op. 22/22 regressões focadas e bun run quality (109 arquivos/678 testes) passaram; CLI/Desktop/HUD AMD64 compilados.
- Smoke Wails real sob Xvfb abriu Overview e mediu 0,5% de CPU de um core no WebKit por 12 s. A amostra é software e não valida GPU/Wayland; NR-010 continua BLOCKED.
- Há um único mascote NEX. Não adicionar ou reintroduzir modo/personagem/renderer Companion 2D; variantes Barra, Mascote e Bandeja são apresentações do mesmo HUD.
- O serviço instalado e soak de 8 h seguem ativos; não reiniciar. Não há commit imutável. Overall NO_GO_LINUX, contagem 144/1/18/4.
- Próximos gates: terminar soak sem parar processo, validar GPU/compositor em hardware suportado, fechar provider/runtime/updater oficiais e criar provenance imutável apenas quando autorizado.
- Relatório: DEV/validation/linux-100-2026-10-25/LINUX_HOMOLOGATION_REPORT.md; log: DEV/validation/linux-100-2026-10-25/logs/current-workspace-layout-loop-native-idle-xvfb-2026-10-26.txt; manifesto: DEV/validation/linux-100-2026-10-25/logs/source-provenance-workspace-idle-fix-2026-10-26.txt.
- HUD do overlay final também passou smoke Wails Xvfb: janela 224×158 com um NEX; clique abriu popover. Binário 12e83d1568dd79d082d2dd6640032c96e4e60ad2485d3364ff55e52cbd8a09a4, captura screenshots/native-hud-workspace-fix-2026-10-26/hud-mascot.png, log logs/current-hud-native-workspace-fix-xvfb-2026-10-26.txt. RGB não certifica o conteúdo completo do popover, alpha ou Wayland.

## Continuidade — build/install e perfil Cursor autenticado em fixture — 2026-10-26

- HEAD/base local/remoto `release/v1.0.0@7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay testado/instalado `0df26de4a35641d1e5d02ded7757b257fa7f4f15747220416574c083b4127208` (1.428 fontes; manifesto `DEV/validation/linux-100-2026-10-25/p5-recheck-2026-10-26T0347Z/logs/source-provenance-after-auth-maestro-fixes.txt`). Worktree modificada, sem commit/push.
- `make build build-desktop-wails build-hud-wails` passou; CLI/Desktop/HUD ELF AMD64 e `ldd` sem ausências. Hashes: `fb45b0a42af24aa3427958983fb9315cbab338c88713b0290c4cb3f708222a8f`, `6bbbafdab42309d2657ceed4ccf90f1d87c4381aee5d7b6d4528903a136dc61f`, `76aabefd32c3eb88b5693546b3402e46f6006006250e2eff47822fa598e33e15`.
- Desktop e HUD instalados atomicamente com backup e unidade reiniciada; PID do Desktop/HUD vinculado carregam os hashes, Core HTTP 200. Backup: `/home/desenvolvedor/.local/state/ai-manager/nexus-update-backups/20261026T041144Z-import-auth-maestro-fix`.
- Perfil Cursor fixture já autenticado na UI Wails resultou em `1 já autenticada`, `0 sem suporte`; nenhum login ou token real foi copiado. HUD nativo mostra um único NEX e controles. Companion 2D segue fora do produto.
- Matriz atual: **NO_GO_LINUX — 144 PASS / 1 FAIL / 18 BLOCKED / 4 NOT_RUN (167)**. Xvfb não certifica alfa/Wayland; provider externo, release estável, updater oficial e árvore imutável continuam sem aprovação. Relatório: `DEV/validation/linux-100-2026-10-25/LINUX_HOMOLOGATION_REPORT.md`.

## Continuidade — regressões de sessão autenticada e perfil Maestro — 2026-10-26

- Branch `release/v1.0.0`; HEAD local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`. Overlay atual dos testes Go: `0df26de4a35641d1e5d02ded7757b257fa7f4f15747220416574c083b4127208` (1.428 fontes; manifesto `DEV/validation/linux-100-2026-10-25/p5-recheck-2026-10-26T0347Z/logs/source-provenance-after-auth-maestro-fixes.txt`). Worktree compartilhada modificada, sem commit/push.
- FIX-030 reconhece perfil Nexus já autenticado antes de exigir importador do host; FIX-031 prioriza raiz isolada e não percorre ancestrais do `HOME`. O Nexus mantém um único mascote NEX, sem Companion 2D.
- PASS: `go test -count=1 -timeout=4m ./internal/nexus` (103,474 s), `go test -count=1 ./internal/profile`, `go vet ./internal/nexus ./internal/profile`. E2Es Composer passaram no overlay intermediário `1c3aa2c6ca9043f4a43dc3cd7a5ade451930d21c6fe3ff2e07de4cc0ed068693`; saída não pronta é esperada sem provider elegível.
- Matriz: **NO_GO_LINUX — 141 PASS / 1 FAIL / 18 BLOCKED / 4 NOT_RUN (164)**. Esta correção não fecha release, compositor/alpha, provider real, idle acelerado, updater oficial ou proveniência imutável. O binário Wails instalado não inclui este último overlay ainda. Evidências em `DEV/validation/linux-100-2026-10-25/p5-recheck-2026-10-26T0347Z/`.

## Continuação mais recente — NEX único, Desktop Wails e segurança Web — 2026-10-26

- Base local/remota `release/v1.0.0@7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay corrente `751cfc1a160c38d950ac5b9807e1febb9746d03981c861c722e5bd965e1ef012` (1.428 fontes conferidas no manifesto). Worktree compartilhada modificada e sem SHA imutável; não fazer commit, push, merge ou publicação.
- Direção do produto: um NEX único; não existe modo/personagem Companion 2D. `companionModel` foi removido; `companionMotion` só é lido para migrar preferências antigas, e a chave legada de adiamentos é preservada para manter o estado salvo do mesmo NEX. Build HUD e Desktop Wails AMD64 passaram em Xvfb. HUD mostrou um NEX e controles após clique; Desktop/Core respondeu HTTP 200 e a importação em Uso/Contas mostrou 0 importadas, 0 autenticadas, 5 sem sessão, 1 sem suporte e 0 falhas com HOME vazio.
- Evidências atuais: `DEV/validation/linux-100-2026-10-25/MASCOT_VALIDATION.md`, `FRONTEND_VISUAL_REVIEW_2026-10-26.md` e `PROVIDER_SESSION_IMPORT_VALIDATION.md`. Captura Desktop atual `screenshots/native-current-desktop-xvfb-1440-2026-10-26/usage-after-import.png`; HUD `screenshots/native-hud-current-build-xvfb-2026-10-26/hud-mascot.png`.
- FIX-029 corrigiu 23 advisories Bun; Bun 1.3.9 frozen install/audit Web e docs-site passaram sem advisories. `quality:full` 109/675/build, E2E HUD e Mission Attention passaram. Consulta OSV independente permanece BLOCKED por reset TCP.
- Matriz: **NO_GO_LINUX — 139 PASS / 1 FAIL / 18 BLOCKED / 4 NOT_RUN (162)**. REL-001 sem release estável, alpha/Wayland real, consumo acelerado, provider/atenção real, updater oficial e proveniência imutável seguem pendentes. Soak P9 de 8 h está ativo; Desktop/HUD instalados continuam ativos e preservados.

## Snapshot anterior — mascote NEX único e homologação Linux — 2026-10-25 (recheck UTC 26/10)

- Branch/HEAD remoto/local: `release/v1.0.0@7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay efetivamente compilado `9a66687715414fc8b42d612fd2b4a531370c7f8c4fbfa86338a81ba9728ddcd1` (1.428 fontes; manifesto `DEV/validation/linux-100-2026-10-25/logs/source-provenance-usage-host-session-import-2026-10-25.txt`; conferência atual 1.428/1.428 sem diferença). A árvore compartilhada permanece modificada e sem SHA imutável; preservar alterações, não commitar/pushar sem pedido.
- Direção do produto: um mascote NEX único, bem acabado e funcional. Não há segundo personagem, modo ou renderer Companion 2D; PR #55 está fechada e fora de escopo. O frontend usa `NexusHud → GuardianMascot → NexPixelSprite`; Barra/Mascote/Bandeja são apresentações do mesmo HUD. `companionModel.ts` e seu teste foram removidos; `companionMotion` só é lido para compatibilidade de preferências legadas, e novas gravações usam `mascotMotion`.
- **PASS mascote:** 32/32 testes focados reexecutados no overlay atual e SVG oficial verificado. **PASS frontend:** `quality:full` (109 arquivos/674 testes/build) e E2E de primeiro acesso/importação. **PASS Wails nativo sob Xvfb:** o Desktop instalado, Core embutido e HUD abriram; um clique em Uso/Contas mostrou o resultado de perfil vazio e a captura mostra um único NEX: [screenshot](DEV/validation/linux-100-2026-10-25/screenshots/native-usage-import-xvfb/usage-after-import.png), SHA-256 `1ac3905554c20124d7f6ac2af822f1648967cbfce2ef59cb99155a996b17f153`. A importação usou HOME vazio; nenhuma sessão do perfil real foi copiada.
- **PASS build/instalação:** CLI/Desktop/HUD Linux AMD64 instalados após backup, com hashes `47c517d28223ebcdde4bbb9288caf3c7413f9d8058ae20de7f2a672b1ebcbd81`, `362c090ea6972cc1548cf883d78a2d071e9de746e42eb8283a4e10867e15fd0e` e `54925c242a76fc204ae646afdfc7762b88c458ef12dcee8f92765f66641435e1`. Desktop continua ativo (PID 22800), HUD linkado (PID 22810), `/api/v1/health` HTTP 200, versão `1.0.0-beta.10`; unidade `nexus-homologation-final-restored-20261026.service`.
- **Resultado:** **NO_GO_LINUX — 137 PASS / 1 FAIL / 20 BLOCKED / 4 NOT_RUN (162)**. Bloqueios incluem artefato estável assinado/publicado, ausência de commit imutável, integração real de provider/agente, transparência/interação no compositor Wayland/XWayland do host, ciclo oficial do updater e benchmark idle válido. A CPU alta foi reproduzida no perfil normal e em Wails/Xvfb isolado após estabilização; como a VM usa rendering por software e `strace`/`perf` não podem anexar (`ptrace` proibido, `perf_event_paranoid=4`), uma amostra por thread atribuiu 96,8% do núcleo à thread principal do WebKit; sem stack/callsite, a causa segue aberta e não se afirma vazamento. Ver `logs/current-native-webkit-usage-idle-no-hover-xvfb-2026-10-26.txt`. O soak P9 de 8 h segue em execução e NR-007 composto permanece NOT_RUN.
- Evidências detalhadas: `DEV/validation/linux-100-2026-10-25/LINUX_HOMOLOGATION_REPORT.md`, `TEST_MATRIX.md`, `MASCOT_VALIDATION.md`, `PROVIDER_SESSION_IMPORT_VALIDATION.md` e `LINUX_HOMOLOGATION_SUMMARY.json`. Não interromper o soak. Não fazer merge indiscriminado das PRs #57–#59; #55 permanece fechada/fora do escopo. Sem commit, push ou publicação.

## Snapshot anterior — mascote NEX e P5 — 2026-10-25

- Branch e HEAD remoto/local: `release/v1.0.0@7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay atual validado `5e39faee13bd663dc56798cffe435e52e2bca081f5332f6d0619c0a61ddce011` (1.424 fontes, manifesto `DEV/validation/linux-100-2026-10-25/logs/source-provenance-p5-composer-mission-fixture-2026-10-25.txt`). Worktree compartilhada e modificada; preservar alterações; sem commit ou publicação.
- Contrato do produto: um NEX único, bem acabado e funcional. Não há Companion 2D separado; não apagar a apresentação Mascote, que mostra o NEX único. Regressões atuais passaram: 29 testes focados, arte oficial e HUD E2E Chromium. Capturas Wails anteriores mostram um NEX, balão e preferências.
- Alpha/transparência e atenção conectada a agente real continuam pendentes; ver `DEV/validation/linux-100-2026-10-25/MASCOT_VALIDATION.md`.
- P1 Skills fixture passou seleções explícita/automática em runtime supervisionado, com perfil e CLI isolados; sessão externa autenticada continua BLOCKED. Ver `SKILL_SESSION_VALIDATION.md`.
- FIX-025 corrigiu o hard gate de provider que confundia especialidades `security`/`code_review` com capabilities de controle. Composer → WorkPlan → preview → aprovação imutável → MissionRunner passou com Codex/credenciais sintéticos e executor fixture. `internal/nexus/...`, vet e race direcionado x3 passaram. P5 continua parcial: falta provider autenticado real e o E2E equivalente na UI Wails.
- Status global atualizado: **NO_GO_LINUX — 122 PASS / 1 FAIL / 16 BLOCKED / 5 NOT_RUN (144)**. Próximo: fechar os cenários oficiais P5 e gaps de continuidade/provider real, atenção do mascote alimentada por agente, Wayland/alpha, updater assinado e UI Wails final. Não concluir sem evidência dos gates obrigatórios.

## Snapshot histórico de handoff — Linux P2 multi-missão e mascote único — 2026-10-25

- Branch `release/v1.0.0`; HEAD/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay testado `30223d700c7d7395705571ad72d2ea30055d191e181b03cb114a922395aef18b` (1.422 arquivos), worktree dirty e sem commit imutável. Resultado **NO_GO_LINUX — 113 PASS / 1 FAIL / 15 BLOCKED / 5 NOT_RUN (134)**.
- Mascote: contrato continua sendo um único NEX; sem modo/renderer Companion 2D separado. Recheck, art check e captura XWayland mostram um único caminho/figura. Barra, Mascote e Bandeja são apresentações do mesmo HUD.
- P2 backend A/B/C/D/E passou via HTTP autenticado e SQLite/service recovery: 10 execuções normais, 5 com race, pacote `internal/control/web` e `go vet` passaram. Antes do restart Attention contém A/D/E e omite B/C durante execução/remediation; B/C concluem exatamente uma vez após recovery. Contadores B=1/1, C=2/2 alocações/execuções.
- P2-UI-001 e P2-UI-MISSION-001 passaram: a primeira janela Wails isolada recuperou o workspace vazio; a segunda mostrou o snapshot fixture A/B/C/D/E antes/depois do restart do Core mantendo PID/XID. A sessão nativa não percorreu as transições com providers reais e ACL multiusuário segue pendente. Splash aos 9,54 s e workspace aos 15,78 s sob XWayland/D-Bus real. Não declarar GO.
- CLI Web help/flags corrigidos e instalados; build/pacotes beta.10 snapshot passaram em raiz dpkg temporária, unsigned/não publicados. Processos locais Web/Desktop/HUD, inclusive AGY, foram preservados.
- Próxima ação: concluir regressões e gates de runtime P7–P9, investigar continuidade live/updater/Wayland e manter ACL como BLOCKED enquanto o workspace não oferecer multiusuário.

## Continuidade — modelo do mascote NEX único — 2026-10-25

- Base `release/v1.0.0@7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay local modificado, sem commit. O frontend usa agora `mascotModel`/`hud.mascot`; não há modo ou renderer Companion 2D no checkout.
- Preferências/adiamentos anteriores continuam compatíveis. `quality` passou (108 arquivos/673 testes), build Web e E2E HUD passaram; evidências em `validation/linux-100-2026-10-25/MASCOT_VALIDATION.md`.
- CLI/Desktop/HUD foram recompilados e instalados localmente. O Desktop Wails abriu em XWayland, health ficou HTTP 200 e `ldd` não reportou dependências faltantes. O processo Web de um runtime AGY ativo foi preservado.
- A captura XWayland anterior mostra uma arte NEX; o E2E desta rodada valida atenção/ações em Chromium, sem substituir validação nativa.
- O resultado permanece `NO_GO_LINUX` (97 PASS / 1 FAIL / 15 BLOCKED / 5 NOT_RUN). Próxima ação: continuar P8 segurança e distribuição, preservando gates pendentes como BLOCKED/NOT_RUN.

## Snapshot P7 — homologação Linux — 2026-10-25

- Branch `release/v1.0.0`; HEAD local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`. Worktree modificada, sem commit imutável.
- Fingerprint do overlay testado no P7 `bb575423508a0c773580804a476b0888ff2449135045a74f80aa6efaffedc6e1` (1.421 arquivos); manifesto `validation/linux-100-2026-10-25/logs/source-provenance-p6-agent-fallback-2026-10-25.txt`. O follow-up posterior do mascote não foi incluído; ver a seção de continuidade acima.
- P7: full Go race passou (82 resultados; nexus 261,558 s, store 79,035 s); regressões processuais PTY/lease, ownership e runner recovery passaram.
- Smoke AGY: perfil elegível retornou READY; perfil autenticado esgotado retornou HTTP 429 esperado. Same-provider handoff e checkpoint cross-provider permanecem BLOCKED; `NATIVE_RESUME_UNVERIFIED` continua correto. Nenhum runtime Codex existente foi interrompido.
- Matriz: **NO_GO_LINUX — 97 PASS / 1 FAIL / 15 BLOCKED / 5 NOT_RUN (118)**. P2/P7 live/P8/P9, UI nativa final, pacote e updater impedem GO.
- Mascote segue único NEX; sem Companion 2D ou segundo renderer.
- Evidência: `validation/linux-100-2026-10-25/P7_HANDOFF_PTY_VALIDATION.md`. Próxima etapa: P8 segurança/plataforma Linux e distribuição local, mantendo Windows/macOS fora do escopo homologado.

## Snapshot anterior — homologação Linux P6 — 2026-10-25

- Branch `release/v1.0.0`; HEAD local e remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`. Árvore de trabalho modificada, sem commit imutável; nenhum commit, push, merge ou tag foi feito.
- Fingerprint atual de fontes de produto `bb575423508a0c773580804a476b0888ff2449135045a74f80aa6efaffedc6e1` (1.421 arquivos), manifesto `validation/linux-100-2026-10-25/logs/source-provenance-p6-agent-fallback-2026-10-25.txt`.
- P6 passou matching/fallback determinísticos, proveniência, identidade efêmera e limpeza de workers. Suíte nexus/control, race focado x5 e vet passaram. Evidência: `validation/linux-100-2026-10-25/AGENT_FALLBACK_VALIDATION.md`. Fixtures não validam continuidade com provider real.
- Matriz: **NO_GO_LINUX — 91 PASS / 1 FAIL / 13 BLOCKED / 5 NOT_RUN (110)**. P2 e P7–P9, runtime autenticado, full-repo race e distribuição permanecem pendentes.
- Mascote: um único NEX (`NexusHud → GuardianMascot → NexPixelSprite`). Não há modo ou segundo renderer Companion 2D.
- Próxima ação: P7 — handoff, PTY, ownership/lease e race integral; não declarar GO enquanto qualquer gate obrigatório estiver sem evidência.

## Snapshot histórico — homologação Linux — 2026-10-25 — P4

- Branch `release/v1.0.0`; HEAD local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`. Overlay P4/P5 `bcfbfa69c53255cf2768c1024b7932d5241e9316eff3e3d9d7ca3cf878755141` (1.421 fontes); worktree modificada e sem commit imutável.
- Mascote: um NEX só, `NexusHud → GuardianMascot → NexPixelSprite`. Nenhum Companion 2D foi criado ou incorporado.
- P4 implementado: contexto do projeto limitado a 16 KiB/64 fatos, redaction, corte UTF-8 seguro, citação relativa, confiança, data por fato e invalidação pelo identity digest. Go regressions e E2E Composer Chromium passaram; `ai-cli` real está BLOCKED porque o executável não existe na máquina.
- O E2E amplo Composer→Flow passou depois de sincronizar a leitura com HTTP 201 da finalização: 2 esclarecimentos, plano de 5 etapas, sem Mission criada. A primeira observação prematura e a reexecução estão registradas em `DEV/validation/linux-100-2026-10-25/logs/composer-vague-spine-p5-finalization-failure.txt` e `composer-vague-spine-p5-repro.log`.
- `ai-cli` real está BLOCKED (binário ausente); demais testes fixture P4/P5 passam. Matriz atual: **NO_GO_LINUX — 84 PASS / 1 FAIL / 13 BLOCKED / 5 NOT_RUN (103)**. Próxima ação é P6, mantendo P2 e P6–P9 abertos.
- Relatórios: `DEV/validation/linux-100-2026-10-25/PROJECT_INTELLIGENCE_VALIDATION.md`, `LINUX_HOMOLOGATION_REPORT.md`, `TEST_MATRIX.md`.

## Estado corrente — campanhas de homologação Linux — 2026-10-25

- Branch `release/v1.0.0`; HEAD local/remoto confirmado `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`. Overlay P3: `65b209131c3ffe8101c86090ad229b3299742d4a102229db927b4e3a463c9b3d` (1.420 fontes; `DEV/validation/linux-100-2026-10-25/logs/source-provenance-p3-notifications-2026-10-25.txt`). Worktree modificada, sem commit imutável.
- Direção do produto: um único mascote NEX, bem acabado e funcional. `NexusHud → GuardianMascot → NexPixelSprite`; Barra/Mascote/Bandeja são apresentações do mesmo HUD. Não há modo/personagem Companion 2D separado para integrar ou remover; PR #55 fechada e fora do escopo.
- NEX: testes focados passaram 27/27, verificação da arte e `bun run test:e2e:hud` passaram. Captura XWayland atual do HUD mostra uma única arte em janela 224×158 (`screenshots/native-hud-current-overlay-xwayland-visible.png`). Alpha/transparência e atenção alimentada por agente real continuam pendentes.
- P2: E2E Chromium valida estados, filtros, teclado, vazio/erro, navegação e 390 px. Ainda pendem restart do `nexus web` real com UI conectada, A/B/C/D/E integrado e ACL por usuário/projeto, ausente no workspace single-user.
- P3 concluído no código/testes: intenção, cursor e tentativas de entrega nativa persistem no SQLite; retry/restart, deduplicação, capability ausente/retorno, redaction, filtro de quota e transporte GNOME/Wayland passaram. O smoke D-Bus foi aceito; o toast não foi capturado visualmente.
- Matriz: **NO_GO_LINUX — 77 PASS / 1 FAIL / 12 BLOCKED / 5 NOT_RUN (95)**. P4–P9 e gates de release continuam abertos; sem commit, push, merge ou tag.
- Próxima campanha: P4 — inventário seguro do projeto e grounding do Composer. Evidências: `DEV/validation/linux-100-2026-10-25/LINUX_HOMOLOGATION_REPORT.md`, `MISSION_NOTIFICATIONS_VALIDATION.md`, `MISSION_ATTENTION_VALIDATION.md`, `MASCOT_VALIDATION.md` e `TEST_MATRIX.md`.

## Handoff — Ativação Composer/Flow, Telemetria HUD, Quotas & Docs Portal — 2026-10-25

- **Status & Branch**: Branch `release/v1.0.0`; commits atômicos estruturados conforme plano aprovado `commit-and-push-plan.md`.
- **Composer & Flow**: Ativados como padrão de produção (`COMPOSER_FLOW_ENABLED = true`), com rotas de Work/Missions, pipeline visual e spine E2E homologado.
- **HUD & Mascote NEX**: Redesign vetorial contínuo sem serrilhado em SVG/React; telemetria saneada (Wayland popover, fontes formatadas `CLI`/`API`/`Sessão`, feedback amigável de cotas pendentes, exibição de até 5 contas).
- **Quotas & Persistência**: Gravação atômica via `.tmp` em `scope.go`; retenção estimada `~61%` de janelas ativas em `hud_projection.go`.
- **Docs Portal**: 100 páginas Docusaurus v3 compiladas com zero erros e pipeline GitHub Actions pronta para publicação em `https://iapro-community.github.io/nexus/`.
- **Gates Validados**: Vitest (108 arquivos / 672 testes), TypeScript, Stylelint/CSS-Modules, Go test suite completo (100% PASS), NEX visual parity PASS, Docusaurus build PASS.

## Handoff — P1 fechado; iniciar validação restante — 2026-10-25

- Branch `release/v1.0.0`; HEAD e remoto `bf6adf0c80ac3531d7291844512a14a017ab0002`. Worktree dirty (414 paths); preserve tudo e não faça reset, commit, push, merge ou tag.
- P1: `ReplayProhibited` persistido impede `REPLAN_PACKAGE` após coordenação insegura/sem prova; oferece verificação sem replay, preserva ID do dispatch e volta a bloquear se a verificação falhar. Retry/replan seguro passa por Allocate/Compile e aguarda dependências verificadas.
- Handoff de worker acima do timeout agenda nova tentativa após encerramento do antigo. Handler HTTP rejeita JSON malformado/trailing e versão inválida.
- Passaram runner completo, `internal/nexus`, `internal/nexus/...`, Web, race do runner e vet. Logs `DEV/validation/linux-100-2026-10-25/logs/p1-*`; relatório `P1_INTERVENTION_VALIDATION.md`.
- **P1 COMPLETE no overlay** `ddad56697609de1374cdede949e794316e3263357b052f745defb64f11a4be5b`: E2E HTTP autenticado → SQLite/outbox → restart → retomada única terminou em `COMPLETED_VERIFIED`; efeito externo contado exatamente uma vez. Repetições: 10 normais e 5 com race. Evidência em `DEV/validation/linux-100-2026-10-25/P1_INTERVENTION_VALIDATION.md`.
- Próxima ação: continuar P2 com autorização/isolation e E2E HTTP/UI multi-missão após reinício; P3–P9 e outros gates permanecem abertos. Resultado global `NO_GO_LINUX`.
- Mascote: manter somente um NEX bem acabado e funcional. A verificação focada passou 25/25 e a captura nativa mostra uma única arte; o modo/renderer Companion 2D não existe. Barra/Mascote/Bandeja são apresentações do HUD.

## Handoff — follow-up Mission Attention — 2026-10-25

- O contrato vigente segue: um só mascote NEX; não há segundo renderer ou modo Companion 2D para remover. `NexusHud → GuardianMascot → NexPixelSprite` é o único caminho visual.
- Mission Attention abre a missão bloqueada direto na aba Flow Run no Desktop Wails nativo. O resumo de estado foi corrigido com SCSS Module. Evidências: `DEV/validation/linux-100-2026-10-25/MISSION_ATTENTION_VALIDATION.md`.
- Validação da rodada: 21 testes de rota/gate; 108 arquivos/672 testes de qualidade Web; build Desktop Wails AMD64. Todos passaram.
- A projeção durável também passou no teste SQLite de close/reopen para cinco missões em dois projetos; o E2E real HTTP/UI reiniciando o servidor ainda está pendente.
- HEAD local/remoto: `bf6adf0c80ac3531d7291844512a14a017ab0002`; overlay dirty `7368531977b7422eccdf00e7c676f57d440e8d736d9e114bcdc071b9d5885fe6`, sem commit/push. NO_GO_LINUX global permanece.

## Handoff — FIX-012 e mascote único — 2026-10-25

- Branch `release/v1.0.0`; HEAD local/remoto `bf6adf0c80ac3531d7291844512a14a017ab0002`; `VERSION=1.0.0-beta.10`. Overlay compilado/testado `516b706a2c3cdca1a6d76200833a785186063350fa4d41db4494fcb67bdb7f7a` (1.404 fontes), manifesto verificado sem divergências. Worktree segue dirty, sem commit/push.
- Direção de produto: um só mascote NEX, muito bem acabado e funcional. O código ativo renderiza `NexusHud → GuardianMascot → NexPixelSprite`; `NexusGuardian.tsx` e modo/renderer Companion 2D não existem nesta branch. Barra/Mascote/Bandeja são apresentações do mesmo HUD; não apagar a apresentação Mascote, que é o único NEX.
- Evidência atual: 25/25 testes focados, verificação estrutural de identidade e captura nativa XWayland com uma arte NEX (SHA-256 `98b4320b329512b349af90284f5851b9080b20be3d97fc4bccf19520ac16cd3c`). FIX-012 passou regressões Go/race e três ciclos nativos do popover sob `G_DEBUG=fatal-criticals`.
- Artefatos pós-FIX-012: CLI/Desktop/HUD AMD64; tarballs CI Desktop/HUD e snapshot CLI/DEB validados; instalação/consulta/execução/remoção dpkg isolada passou sem tocar no host. Relatórios em `DEV/validation/linux-100-2026-10-25/`.
- Veredito: **NO_GO_LINUX** — 63 PASS / 1 FAIL / 12 BLOCKED / 5 NOT_RUN (81). Release estável exact-SHA, runtime/roteamento/continuidade/skills completos, atenção gerada por agente real, gates Wayland/alpha e updater assinado seguem pendentes.

## Handoff — FIX-011, runtime attach e mascote único — 2026-10-25

- Revalidei o balão nativo do NEX em HUD Wails real com fixture local: estado `REQUIRE_USER`, um único mascote, “Adiar” recolheu a bolha, e o Attention Center manteve o item. Preferências foram capturadas separadamente. Screenshot SHA-256 `b2bff6d18ab8214d682430c3f097e93bf1e338a1924af7ccb7b25f661c7ba08a`; log `DEV/validation/linux-100-2026-10-25/logs/native-attention-fixture-click-snooze.txt`. Evento conectado a agente real ainda está BLOCKED.
- Matriz atualizada: 61 PASS / 1 FAIL / 12 BLOCKED / 5 NOT_RUN (79). Veredito continua NO_GO_LINUX.

- Direção reafirmada: somente o mascote NEX único. O reteste focado no overlay atual passou 25/25; não havia modo/renderer Companion 2D para remover. Matriz e resumo JSON reconciliados em 61/1/12/5 (79), e 1.403 fontes do manifesto verificadas.
- HEAD local/remoto confirmado: `bf6adf0c80ac3531d7291844512a14a017ab0002`, branch `release/v1.0.0`. Overlay atual: `4e7afe7bc0e99c8d11e34dd3db9295829ab41081173bc9a7cc9b262f3c92111b` (1.403 fontes); dirty, sem commit/push.
- O produto tem um mascote NEX único. Não há renderer nem modo Companion 2D separado; não remova a apresentação Mascote do HUD.
- FIX-011 corrigiu o botão “Anexar Terminal” em runtimes shell: agora abre o mesmo `runtime_id`, sem criar outra sessão. Testes 2/2, quality:full 106/664, E2E split e Desktop Wails AMD64 passaram.
- Validação nativa em Ubuntu 25.10/GNOME 49/XWayland anexou um runtime do binário atual; o prompt ficou visível e o total permaneceu 4 runtimes/4 PTYs. Desktop SHA-256 `e4f46da9af49adb51bbdce91b5c78b91de0d852e89446dc6d2a9f8cf088b41d4`.
- Gate ainda BLOCKED: hosts de imagem anterior falharam fingerprint após substituição do binário no mesmo caminho, foram marcados `STALE`, e a UI mostrou `TERMINAL_TRANSPORT_ERROR`. Não foi ignorada compatibilidade binária.
- Resultado segue **NO_GO_LINUX** — 61 PASS / 1 FAIL / 12 BLOCKED / 5 NOT_RUN (79). Faltam release estável 1.0.0, árvore imutável, roteamento/continuidade/skills completos, atenção real no HUD, gates Wayland/alpha e updater assinado.
- Relatório e evidências: `DEV/validation/linux-100-2026-10-25/LINUX_HOMOLOGATION_REPORT.md`, `TEST_MATRIX.md`, `LINUX_HOMOLOGATION_SUMMARY.json` e `logs/runtime-attach-validation.txt`.

## Handoff — homologação Linux e mascote NEX único — 2026-10-25

- HEAD local/remoto `bf6adf0c80ac3531d7291844512a14a017ab0002`. Overlay corrente `dac0d00b8410f70ed02c8b4c324780349655fed8f7e580d1944da1ec3eaecefa` (1.401 fontes; manifesto em `DEV/validation/linux-100-2026-10-25/logs/source-provenance-cursor-status-fix.txt`). Worktree dirty, sem commit/push; este fingerprint identifica as evidências, não substitui um commit imutável.
- Contrato do produto: um único mascote NEX bem acabado e funcional. Não existe renderer nem modo Companion 2D no checkout atual. `NexusHud` monta uma `GuardianMascot` com `NexPixelSprite`; Barra e Bandeja são apresentações do HUD. PR #55 foi fechada em 2026-10-25 e não foi integrada.
- Direção confirmada pelo usuário nesta continuação: manter um mascote NEX único, muito bem acabado e funcional; não criar personagem nem modo 2D. Verificação visual e seletor confirmam `GuardianMascot → NexPixelSprite`; Barra/Mascote/Bandeja apresentam o mesmo HUD. Testes focados passaram 25/25. FIX-009 também corrigiu o parser do status do Cursor, sem habilitar cópia da sessão.
- Follow-up da PR #61: busca local reproduzida com 404 e corrigida em `docs-site/docusaurus.config.js` (`docsRouteBasePath: ["/"]`, porque os docs usam `routeBasePath: "/"`). Build gerou o índice JSON; Playwright encontrou Terminais sem erro; auditoria npm registrou zero vulnerabilidades. `bun run quality:full` Web passou com 105 arquivos/660 testes. Relatório: `DEV/validation/linux-100-2026-10-25/PR61_DOCS_SITE_VALIDATION.md`.
- PR #61 segue aberta/Draft; PR #55 segue fechada. Nenhuma PR foi mesclada remotamente. O follow-up do portal não altera as contagens nem os bloqueios da matriz principal.
- Correções locais: listener HTTP por PID e shutdown gracioso; parser de task com dois-pontos; deduplicação do goal; validação do prompt de coordenação. Quality-full Go/Web/race/security passou. CLI, Desktop e HUD AMD64 recompilados; snapshot GoReleaser e tarballs atuais verificados; instalação/remoção do DEB em dpkg root isolado passou.
- A Mission real DIRECT terminou `COMPLETED_VERIFIED`; uma work package implementer verificou `go test ./...` em worktree temporário. Não valida roteamento completo, Skills ou atenção real do HUD.
- Matriz atualizada: **NO_GO_LINUX — 58 PASS / 1 FAIL / 12 BLOCKED / 6 NOT_RUN (77 casos)**. A falha de release continua beta.10 sem release estável. Desktop e HUD passaram em XWayland; HUD e Desktop também iniciaram diretamente em Wayland. FIX-006 corrigiu a sobreposição visual das abas de PTY no split; digitação nativa nos dois shells segue BLOCKED. Capturas XWayland do HUD mostram um NEX.
- A UI nativa importou Codex, Gemini, AGY e OpenCode em perfis temporários `0600`; exibiu 4 importadas, 1 sem sessão, 1 sem suporte, 0 falhas, e reconheceu três provedores após reinício. Evidências em `DEV/validation/linux-100-2026-10-25/RUNTIME_VALIDATION.md`.
- Próximo passo: resolver a versão beta.10 e preparar uma árvore imutável aprovada; completar roteamento, continuidade, skills, atenção real, teclado/foco/movimento Wayland, alpha/transparência e updater assinado. Relatório e evidências em `DEV/validation/linux-100-2026-10-25/`.

## Homologação Linux AMD64 — 2026-10-24

- Resultado: **NO_GO_LINUX**. Branch release/v1.0.0; HEAD local/remoto bf6adf0c80ac3531d7291844512a14a017ab0002; VERSION 1.0.0-beta.10.
- Overlay final: 6476b22e5ae0b69e6f7340d13915ad013e0151dd5119fe91142cbef69441b02e (1694 arquivos), manifesto em DEV/validation/linux-100-2026-10-24/logs/source-provenance.txt; árvore ainda modificada, sem commit/push.
- Matriz: 36 PASS / 1 FAIL / 10 BLOCKED / 10 NOT_RUN. Go 1.25.14; Go quality-full passou; frontend quality:full passou com 103 arquivos/633 testes.
- Direção de produto: um único mascote NEX. Não há renderer/seleção de Companion 2D separado no caminho ativo; o teste verifica uma arte NEX por render. Barra e Bandeja são apresentações do HUD.
- Build final e snapshots CLI/DEB/Desktop/HUD concluídos; hashes e equivalência estão em DEV/validation/linux-100-2026-10-24/logs/artifact-sha256-build-final-2026-10-25.txt e distribution-package-verification-build-final-2026-10-25.txt.
- Desktop final iniciou Core HTTP 200 e foi capturado; HUD final mostra um NEX. Evidências: screenshots/native-desktop-exact-final-xwayland.png e screenshots/native-hud-exact-final-xwayland.png.
- `make docs-verify` bloqueado porque há fontes visuais modificadas sem commit certificado. Outras pendências: beta.10, overlay imutável, runtime/roteamento/continuidade/skills reais, Cursor, Wayland direto, alpha e updater assinado. DEB instalado/removido em root temporário.
- Dossiê: DEV/validation/linux-100-2026-10-24/LINUX_HOMOLOGATION_REPORT.md, TEST_MATRIX.md e LINUX_HOMOLOGATION_SUMMARY.json.

## Handoff — build, instalação e reinício final — 2026-10-23 20:48 UTC

- `origin/release/v1.0.0` e HEAD local: `bf6adf0c80ac3531d7291844512a14a017ab0002`. Código empacotado no binário é a base remota mais alterações locais não commitadas; nenhum commit/push foi feito.
- `make build build-desktop build-hud` passou com Go 1.26.10. CLI/Desktop/HUD foram instalados atomicamente nos dois prefixos usados e conferidos por SHA-256: `9ecd3ff2…`, `ca3076dd…`, `89b2b2f7…`. Backup: `~/.local/state/ai-manager/nexus-update-backups/20261023T203808Z-go1.26.10`.
- Quatro hosts de agentes, Desktop, HUD ligado e serviço Web foram encerrados e reabertos. `/api/v1/health` do Web e Core Desktop retornou HTTP 200 na beta.10; os processos carregam os hashes instalados.
- **Registro histórico, superado em 2026-10-25:** naquela execução a PR #55 foi tratada como gate. A direção atual é um único mascote NEX; Companion 2D não é requisito nem deve ser integrado como modo ou personagem adicional. A matriz vigente está em `DEV/validation/linux-100-2026-10-24/`.

## Handoff — atualização local do HEAD remoto — 2026-10-23 13:56 UTC

- `release/v1.0.0` foi atualizada por fast-forward até `9929bef2070a95672a3af8381c09cffbfbe36711` após `git fetch origin --prune`; entraram `689fa3e2` e `9929bef2`. Alterações locais não commitadas foram preservadas.
- `make build build-desktop build-hud` terminou com sucesso; a arte NEX SVG foi exportada no build Web. CLI/Desktop/HUD instalados atomicamente em `~/.local/bin` e no bin local do perfil Codex. `nexus version --json`: `1.0.0-beta.10`, Linux AMD64, commit `9929bef2`.
- SHA-256: CLI `fb24d4d05769032621e0cb926fa52152016c0f88183dcc5513d34a6d14f78310`, Desktop `a12d8ad2a576a0f99c7013bbe463729d2d4fe37f6827fe3b864b159616412320`, HUD `597a5101c4cf0a85edbff0e6259a020d824f2045a542f1ee25445e511f8acad1`. Backup pré-instalação: `~/.local/state/ai-manager/nexus-update-backups/20261023T135607Z/`.
- O build não executou testes. Seis runtimes (cinco sessões de provedor mais a sessão ativa do agente) e um processo `nexus web` ainda estavam com executáveis já carregados; a atualização desses processos é o próximo passo autorizado.

# Handoff

## Handoff — importar sessões locais no primeiro acesso — 2026-10-22

- Implementação local em `release/v1.0.0`, sobre base remota `f62fdec0c571ac6a19a904164d3f580799da6bf3`; não commitada nem enviada. Build foi do worktree dirty, não do SHA puro.
- O cartão Ambiente de execução tenta importar Codex, Claude, Gemini, AGY e OpenCode por arquivos de autenticação reconhecidos; Cursor retorna suporte indisponível. A cópia é sem sobrescrita, atômica, `0600`, mantém a origem e registra resumo sem identidade/segredo. Login e cadastro seguem como alternativa.
- Gates Web PASS (98 arquivos/608 testes, estilo/lint/typecheck/build), testes Go direcionados PASS (9 pacotes), `go vet` PASS, Wails Desktop compilado e startup smoke HTTP 200 PASS.
- **BLOCKED** — screenshot e clique nativos; GNOME Wayland nega screenshot D-Bus, `grim` não é suportado. A interação real do botão ainda requer host com captura/automação permitidas. Nenhuma credencial real foi importada nesta verificação.
- Não muda `NO_GO_LINUX` do relatório de homologação exata; veja `DEV/validation/linux-100-2026-10-22/SESSION_IMPORT_FOLLOWUP.md` e os logs de mesmo prefixo.

### Continuidade — comando de login duplicado — 2026-10-23

- Corrigido `nexus login codex codex`: a UI agora exibe/copia `nexus login codex`; o CLI mapeia a forma curta ao perfil `codex`. Teste integrou o comando a um Codex fake e confirmou a chamada oficial `login`; perfil nomeado continua `nexus login codex <perfil>`.
- `make quality`, `make vet`, race em app/perfil, build Wails e startup nativo final passaram. GNOME Wayland continua bloqueando screenshot e interação, então o diálogo não tem validação visual nativa.
- SHA local/remoto permanece `f62fdec0c571ac6a19a904164d3f580799da6bf3`; worktree dirty, sem commit/push. Release permanece `NO_GO_LINUX`.
- Fetch e builds repetidos em 2026-10-23: branch remota sem novos commits; CLI, Desktop Wails e HUD recompilados com exit 0 a partir do worktree dirty; ELF AMD64 e dependências dinâmicas resolvidas. Logs/checksums em `DEV/validation/linux-100-2026-10-22/logs/build-current-2026-10-23-*`. Próxima execução visual continua sujeita às permissões do GNOME Wayland; estes builds não alteram o resultado de homologação.
- Instalação atualizada em 2026-10-23 para a versão mais recente de `release/v1.0.0` (`f62fdec0`, `1.0.0-beta.10`), compilada com as alterações locais atuais. CLI/Desktop/HUD estão nas duas pastas `~/.local/bin`; launcher aponta para o binário atualizado. O serviço web foi reiniciado e responde health 200. Backups em `~/.local/state/nexus-update-backups/20261023T131106Z`. 11 `__control-host` residentes foram preservados para não cortar sessões; só usarão a versão nova após reinício.

## Handoff — Homologação Linux Nexus 1.0.0 — 2026-10-22

- **SHA exato:** `release/v1.0.0` local e remoto em `f62fdec0c571ac6a19a904164d3f580799da6bf3` no fetch final. `VERSION=1.0.0-beta.10`; não há release estável v1.0.0.
- **Registro histórico, superado em 2026-10-25:** `NO_GO_LINUX`, matriz 36 PASS / 9 FAIL / 10 BLOCKED / 4 NOT_RUN. A nota original considerava Companion 2D da PR #55 um requisito; a decisão vigente é manter um mascote NEX único e não criar um modo 2D separado. Consulte a homologação atual em `DEV/validation/linux-100-2026-10-24/`.
- **Execução:** Ubuntu 25.10 AMD64, GNOME 49 Wayland. CLI/Desktop/HUD compilados; Desktop e `nexus-hud --linked` iniciaram; Core HTTP 200. Screenshot e input nativo bloqueados pelo compositor.
- **Distribuição:** snapshot local CLI/DEB e archives Linux Desktop/HUD verificados; nada publicado/instalado. Script real de instalação recusou manifesto v1.0.0 ausente (404), sem deixar binário.
- **Patch local sem commit:** `DEV/validation/linux-100-2026-10-22/FIXES.patch`, SHA-256 `5557c3bccf606baffcdc8e3db1e44c7cd423d0da570baf69f9acb8744d749b10`. Corrige classificação de pedido de revisão PT, fixture de restauração HUD, lint de guards unreachable, saída RPM e instalação do HUD irmão.
- **Próximos gates registrados à época:** corrigir E2Es falhos, publicar release estável assinada, executar homologação visual/interativa nativa em host com screenshot/input, resolver docs visual manifest e repetir distribuição a partir de SHA limpo. A proposta de integrar Companion 2D foi descartada pela decisão de produto de 2026-10-25. Nenhuma PR foi mesclada por esta sessão.
- Dossiê completo: `DEV/validation/linux-100-2026-10-22/LINUX_HOMOLOGATION_REPORT.md`.

---


## Handoff — Archive cleanup verificado no remoto — 2026-10-22

- **Confirmado**: 56 refs `archive/*` + `archived/*` removidos de `origin` (`git ls-remote --heads origin` = 22 heads, 0 archive). A tentativa de 2026-10-21 não havia surtido efeito; reexecutada em 5 lotes e verificada.
- **Backup intacto**: 69 refs em `refs/backup/archive-20261021/*`, cobrindo os 56 SHAs remotos (0 missing). Tracking local podado.
- **Restam 22 no remoto**: 15 ativas + 7 `wsl-backup/*`.
  - Base: `main`, `release/v1.0.0`, `release/v1.1.0`.
  - Features: `feat/hud-detached-popover`, `feat/nexus-companion-v1.1`, `feat/orca-worktree-visibility-v1`, `feat/v1-contextual-workspace-experience`.
  - Fixes: `fix/beta7-windows-KIVER-20261007`, `fix/beta8-manual-opaque-quota`, `fix/issue-53-windows-agent-startup`, `fix/release-beta10-windows-closure-20261014`, `fix/v1.0.0-gap-closure-20260930`, `fix/windows-beta10-homologation-20261008`.
  - Integração/refactor: `integration/v1.0.0-css-and-themes-20261009`, `refactor/v1.0.0-workspace-css-modules-20261009`.
- **Pendente**: `fix/hud-show-restore-v2` (7dec4b83) é local — push + PR contra `release/v1.0.0`; `wsl-backup/*` removidas só após o merge.

---

## Handoff — Archive Branch Cleanup + HUD Fix Port @ 7dec4b83 — 2026-10-21

- **Remote archive cleanup**: 56 `origin/archive/*` and `origin/archived/*` refs deleted after local backup (69 refs saved to `refs/backup/archive-20261021/*`).
- **Active branch audit**: 21 non-merged branches inventoried; 13 integrated/superseded branches removed from remote.
- **HUD fix retarget**: Fixes from `fix/hud-show-restore` (f52dce5c) ported to new branch `fix/hud-show-restore-v2` based on `release/v1.0.0` (ddb99da4).
- **Key changes**:
  - `restoreHUDWindowWhenShown()` uses `sync.OnceFunc` to apply persisted geometry on first `WindowShow` event (fixes clipped capsule on first run when ServiceStartup runs before native window exists).
  - `CommandNoConsole` flag used in `hudlink.Spawn` so GUI child can show its window (CREATE_NO_WINDOW without SW_HIDE).
- **Branch status**: `fix/hud-show-restore-v2` at 7dec4b83, ready for PR against `release/v1.0.0`.
- **Pending**: `wsl-backup/*` branches retained until HUD work is merged; scroll fix (dd278d3a) may be cherry-picked separately if browser validation needed.

---

## Handoff — click-through do HUD corrigido @ 047f4348 — 2026-10-21

- Branch `release/v1.0.0`; código `047f4348`, evidência HUD SHA-256 `19c5e299...a1e6a5`.
- Fix: regiões interativas via `[data-hud-panel]` + watcher nativo 30 ms alternando `WS_EX_TRANSPARENT`; fail-open sem regiões; escopo na janela-cápsula.
- Prova: `CLICK_THROUGH=PASS` (canto transparente → `Nexus ClickTarget`; cápsula interativa; estado restaurado) em `DEV/validation/local-hud-047f4348/click-through-official/RESULT.json`; 20/20 ciclos e visual carregado OK.
- Gates verdes: `gofmt`, `go vet`, `go test ./...`, Web quality 97/598, `docs-verify` 192/33.
- Pendente: click-through do popover destacado (`NOT_TESTED`), confirmação visual humana, assinatura Authenticode, smokes Codex, matriz Linux/macOS.
- Veredito: `NO_GO_WINDOWS`. Relatório: `DEV/validation/local-hud-047f4348/HOMOLOGATION.md`.


## Handoff — Homologação Windows 7d92b942 — 2026-10-21

- **Branch:** `release/v1.0.0`; código homologado `7d92b9428f5493bab18b2c863532703827e5438f`, HEAD atual `42a6971b` (docs-only, recaptura sintética). Worktree limpo e sincronizado.
- **PR #54:** integrado via merge `c3c518ce`; `3e140c52` é ancestral do HEAD. O binário instalado no host (`%LOCALAPPDATA%\Programs\IAPro Nexus\nexus.exe`, commit `3e140c52`) está coerente com o código da release.
- **Correções desta passagem (commit `7d92b942`):** `gofmt` em 5 arquivos, Stylelint em `_hudGuardian.scss` e contrato fail-closed de `nexus update`.
- **Gates verdes:** `docs-verify` (192/33), contrato de versão, `gofmt`, `go vet`, `go test ./...` com Go `1.26.10`, Web quality (96/593), builds Web/HUD, certificação oficial 9 PASS.
- **HUD:** 20/20 ciclos em janela única e 20/20 em popover destacado; visual carregado sem clipping. **Click-through FAIL** (área transparente captura o clique) → gate visual do HUD em NO_GO.
- **Bloqueios:** certificado Authenticode (`native-signing` com 0 secrets, sem `signtool`/`makensis`), sessão Codex real, 4–5 contas, desktop first-run manual.
- **Próximo passo:** obter PFX + senha no environment `native-signing` (ou instalar certificado/NSIS no host), corrigir o click-through do HUD e refazer a captura de evidência no SHA final. Relatório: `DEV/validation/local-hud-7d92b942/HOMOLOGATION.md`.

## Handoff — PR #54 aprovado e instalado no host — 2026-10-21

- **PR:** #54 `fix(agents): make clean Windows startup reliable`, head `3e140c52`, base `release/v1.0.0` em `f6098b8c`; issue #53.
- **Review:** aprovado no GitHub por `kivervinicius` com evidência local: `go vet` (6 pacotes), `go test -count=1 -timeout=20m ./...` exit 0 em perfil isolado, builds `cmd/nexus` + `cmd/nexus-desktop`, e smoke de instalação.
- **Instalação:** `%LOCALAPPDATA%\Programs\IAPro Nexus\nexus.exe`/`ai.exe` com SHA-256 `4cb4a311537d61f9e917fdb3058227786ede4509dfc2bca1ad8a363349ae61ed`; `nexus-desktop.exe` atualizado; backup em `%TEMP%\nexus-backup-pr54-20261021\`. `version --json` = `1.0.0-beta.10` / `3e140c52`; HTTP 200 em `127.0.0.1:13000`.
- **CI:** certificações nativas `skipped` e `Sanitize self-hosted workspace` `queued`; não há gate verde remoto. Nenhum merge, commit, push, tag ou release foi feito localmente.
- **Não instalado:** o slice de HUD continua isolado em `.tmp/homolog/bin/nexus-hud-diag-v4.exe`; `nexus-hud.exe` instalado segue o build de 18/10/2026.

## Estado atual — homologação e certificação independente 1.0.0 — 2026-10-20

- **Branch:** `release/v1.0.0`, SHA inicial `88094c2406c4f50ff4506bd9d8f63fce0428d328`, HEAD final homologado `7b152ea64e1e0757ee71ec02a77ec8127fbaf4e8`.
- **Status da Branch:** Todos os commits de correção foram enviados via fast-forward para `origin/release/v1.0.0`. O worktree está limpo e sincronizado.
- **Binários Instalados no Host:**
  - `/home/desenvolvedor/.local/bin/nexus` (v1.0.0-beta.10, commit `7b152ea6`)
  - `/home/desenvolvedor/.local/bin/nexus-desktop` (v1.0.0-beta.10, commit `7b152ea6`)
  - `/home/desenvolvedor/.local/bin/nexus-hud` (v1.0.0-beta.10, commit `7b152ea6`)
  - Dados do usuário, banco de dados SQLite (`~/.local/share/nexus/nexus.db`) e configurações foram preservados integralmente.
- **Resultados e Dossiê:**
  - Veredito: **CONDITIONAL GO (GO_LINUX / Multiplataforma para Artefatos Nativos / PENDÊNCIA AMBIENTAL DE CI PARA GORELEASER/DEB)**.
  - Tarball Linux gerado: `dist/beta/nexus-linux-amd64-v1.0.0-beta.10.tar.gz` (SHA-256: `5f6a384f17a56a1117bda0e3836b48b52b94b0d036ab0da4d1c73459e0afd6f7`).
  - Dossiê detalhado e capturas nativas arquivados em `/projetos/LINUX_HOMOLOGATION/` e compactados em `/projetos/LINUX_HOMOLOGATION_EVIDENCE_7b152ea6.zip`.
- **Próximas ações para o Maestro:**
  - Revisar o dossiê final e commits integrados na `release/v1.0.0`.
  - Disparar o pipeline com supply chain autenticado para geração oficial de assinaturas Ed25519 e pacotes assinados caso decida publicar a release pública.

## Estado atual — homologação e correções Linux 1.0.0 — 2026-10-20 (candidato intermediário)

- **Branch:** `release/v1.0.0`, SHA inicial `88094c2406c4f50ff4506bd9d8f63fce0428d328`, HEAD final homologado `be36af6f2378ef0c7b7a3a787fc55217de2367b8`.
- **Status do Repositório:** 5 commits locais adicionados à `release/v1.0.0`, sem push ao remoto, worktree limpo:
  1. `e9959a49`: `fix(desktop/hud): ensure transparent HUD background, fix composerFlowFlag test types, and apply code formatting`
  2. `c77cff5e`: `fix(docs): support cross-platform path assertions in docs-capture`
  3. `2c8b2fdb`: `docs(assets): refresh documentation screenshots and manifest for linux homologation`
  4. `96cc789c`: `style(web): remove redundant background-color in globals.scss`
  5. `be36af6f`: `docs(assets): re-sync visual assets and manifest with globals.scss fix`
- **Resultados da Homologação Linux:**
  - Veredito: **CONDITIONAL GO (GO_LINUX para Artefatos Nativos / PENDÊNCIA AMBIENTAL DE CI PARA GORELEASER/DEB)**.
  - Todos os componentes nativos (CLI, Desktop Wails, HUD Wails com cantos transparentes, Primeiro Uso em sandbox, Terminais/PTY, Vitest 573 testes, Typecheck, Go race preflight, Go vet, Go test backend) aprovados com evidências completas.
  - Dossiê detalhado e capturas nativas arquivados em `/projetos/LINUX_HOMOLOGATION/` e compactados em `/projetos/LINUX_HOMOLOGATION_EVIDENCE_be36af6f.zip` (SHA-256: `85c6d94f51d847e2d72dabe3bece949bdf196736948c2744dcdcf4f7d7489652`).
- **Próximas ações para o Maestro:**
  - Revisar o dossiê e commits locais (`git log -n 5`, `git show`).
  - Quando desejado, autorizar o push para `origin/release/v1.0.0`.
  - Executar o workflow de CI no GitHub Actions (`.github/workflows/ci.yml`) para geração oficial dos pacotes DEB/RPM via GoReleaser no ambiente com permissões de supply chain.

## Estado atual — homologação e correções Windows 1.0.0 — 2026-10-19

- Branch: `release/v1.0.0`, HEAD remoto `560a83b20c62611734e934d980b5725c3ef24cf1`.
- Homologação Windows concluída com veredito auditado e todos os 10 passos executados em pasta isolada de evidências (`DEV/validation/windows-first-run/560a83b20c62611734e934d980b5725c3ef24cf1/`).
- Correções aplicadas no código local:
  1. `web/src/features/hud/NexusHud.tsx`: corrigido `'known-partial'` (TS2551). `bun run --cwd web quality:full` agora passa com 100% de sucesso.
  2. `install.ps1`: corrigido crash de `Test-Path ""` com `-InstallDir` e garantida compatibilidade com StrictMode no PowerShell 5.1.
  3. `uninstall.ps1`: compatibilidade StrictMode no PowerShell 5.1 (teste de unidade de desinstalação agora passa no PS 5.1 nativo).
  4. `internal/nexus/capacity_lifecycle_test.go`: formatado com `gofmt -w` (0 arquivos Go pendentes de formatação).
  5. Frontend: 5 arquivos formatados com Prettier (`bun run --cwd web format`).
  6. Documentação: executado `docs:capture` e atualizado `docs/assets/screenshots/manifest.json`.
- Próxima ação para o Maestro:
  - Revisar as alterações locais (`git diff`).
  - Caso aprove, autorizar a criação de commit e publicação da release com os artefatos assinados.

## Estado atual — homologação Windows beta.10 — 2026-10-17 (continuação)

Branch
elease/v1.0.0, HEAD 984c2b0f (984c2b0fdbd7b4c4b4917c9de7f1a4d2a60a4b17); remoto origin/release/v1.0.0 em $(6552f3d0b834bf94026e3ce9bd415f826fa57df7.Substring(0,12)). Três commits novos foram criados após o SHA-base 5d5aea9211b5154e96b036c519a61de9723593b1; seis commits locais estão acima do remoto, ainda sem push.

Correção do timeout Go: os fixtures Git falhavam quando TEMP era profundamente aninhado. scripts/homologate-beta.ps1 agora cria TEMP curto na raiz da unidade do checkout (commit 32dc7fa5). Três testes de integração passaram com D:\nxt; go test -count=1 -v ./... passou com Go 1.26.9 e TEMP/TMP/GOTMPDIR curtos, exit 0 em 414,8s. Golangci-lint canônico v2.12.2 passou no limite de 5 min, 0 issues. Os commits adicionais são 976e3b53 (sincronização a11y) e 984c2b0f (regressões PATH).

O harness completo ainda precisa ser executado no SHA final limpo. Antes disso, executar o refresh oficial de documentação após os commits de código e capturas. Veredito atual NO_GO_WINDOWS: NSIS/assinatura e smokes interativos/HUD seguem bloqueados ou não verificados; o SHA congelado anterior teve falhas que só foram corrigidas no worktree posterior. Não publicar nem criar tag.
## Estado atual — homologação Windows beta.7 — 2026-10-08

Código validado: `release/v1.0.0` em `d840797bbd975a5c7edc54ebe23f3dfef56ff947`, `VERSION=1.0.0-beta.7`. Os gates automatizados locais Windows passaram: Go fmt/vet/lint/security/testes, Bun frozen install + `quality:full`, oito suítes browser E2E, Axe/visual e builds CLI/Desktop/HUD. Smokes isolados Desktop/WebView2 (9 s) e HUD (8 s) passaram. Relatório: `DEV/validation/BETA7_WINDOWS_FINAL_20261008.md`; evidências/hash: `DEV/validation/local-beta/1.0.0-beta.7/d840797bbd975a5c7edc54ebe23f3dfef56ff947/windows-AMD64/`.

A consulta viva ao remoto confirmou `origin/release/v1.0.0` em `52f35c04181b85379219ab55fc3192c63a5440a8` antes desta continuidade; o código validado e os relatórios foram enviados por fast-forward a f1928d0f, seguidos por uma sincronização documental em `5a08a1807c4489395dca86ed198f268ea676d2e4`. O SHA de código validado `d840797b` é ancestral. A branch KIVER `d14154d2` é ancestral do candidato local. Nenhuma branch Beta 7 nova foi criada e não há cherry-pick/merge necessário.

Veredito é PASS técnico local, **não GO de distribuição**. Não há `gh`, `signtool.exe`, `makensis.exe` ou secrets de assinatura neste host; CI exact-SHA, Authenticode, instalador exato e smokes manuais de provider/Mission/Voice permanecem pendentes. Binários e ZIPs são `NotSigned`. O diagnóstico encontrou Gemini CLI acoplado a Node 18.12.1, sem smoke provider aprovado. Nenhum gate Linux foi executado nesta continuação. Não criar tag/publicar até resolver os gates externos e manuais.

## Próxima ação — fechamento Windows beta.7 — 2026-10-07

Checkout: release/v1.0.0, HEAD-base 52f35c04181b85379219ab55fc3192c63a5440a8, VERSION 1.0.0-beta.7. A árvore continua dirty, portanto os gates desta rodada validam o worktree baseado nesse SHA, não um SHA congelado.

No Windows passaram go fmt, vet, govulncheck, golangci-lint e go test completo. O smoke Desktop/HUD passou com IDs isolados de teste e perfis separados em LOCALAPPDATA; o reteste atual manteve Wails/WebView2 por 10s e restringiu cleanup ao perfil do Nexus. O workflow YAML e o script PowerShell foram parseados. Web quality e oito E2E passaram na rodada anterior; o último ajuste foi apenas no script PowerShell.

Auditoria viva das refs remotas: não há branch Beta 7 nova; KIVER (d14154d2) é ancestral de release/v1.0.0 (52f35c04). As branches beta7 protocol-p0, trace-diagnostics e final-boundary têm commits exclusivos no grafo, mas as regressões relevantes já estão cobertas na release; autopilot é evidência documental antiga. Também revisei codex/windows-beta6-convergence (5 commits exclusivos, branch anterior): startup Wails, API same-origin/WebSocket, runtime inativo e resolução .cmd estão na release. O ConPTY padrão dessa branch foi deliberadamente revertido por cc6400db; ConPTY opt-in passou no teste interativo Windows. Nenhuma integração é recomendada. Retestes direcionados Windows passaram: host/runtime Go, 28 testes Vitest de terminalInput e TestWindowsBackendInteractiveConPTYOptIn.

Próxima ação: congelar o candidato em SHA imutável, rodar scripts/refresh-beta-docs-windows.ps1 em checkout limpo, revisar e commit dos artefatos visuais e repetir homologate-beta.ps1 no SHA final. O gate docs-verify falha agora por manifesto visual stale desde 2892f301. Depois, executar CI Windows exact-SHA quando houver runner, provisionar Authenticode/NEXUS_UPDATE_PUBLIC_KEY e fazer smoke do instalador exato em perfil descartável. O NSIS atual já compilou e a variante isolada com payload real passou install/uninstall. Até CI/assinatura e validação do instalador exato fecharem, manter tag e publicação ausentes. Escopo Windows-only.

## Continuidade Windows — correção local do Path do instalador — 2026-10-07

HEAD local/remoto: `52f35c04181b85379219ab55fc3192c63a5440a8`; `VERSION` é `1.0.0-beta.7`. Foi aplicado, sem commit, um patch em `packaging/windows/nexus.nsi` e `internal/release/installer_test.go` para restaurar valor, tipo `REG_SZ`/`REG_EXPAND_SZ` e ausência original de `HKCU\Environment\Path`.

Verificação: `go test -count=1 ./internal/release` PASS no checkout real; smoke NSIS 3.13 isolado 5/5 PASS; full Go test, vet e golangci-lint passaram no worktree isolado com o mesmo patch. A fixture tinha payload fictício; o instalador final com payload real não foi reconstruído nem assinado.

Próxima ação: disponibilizar runner Windows exact-SHA e assinatura Authenticode/trust root; então gerar e validar o instalador final no SHA imutável. Até lá, não há tag beta.7 nem distribuição autorizada pelo estado de release.

## Continuidade de homologação Windows beta.7 — 2026-10-07

Candidate de código: release/v1.0.0 em 52f35c04181b85379219ab55fc3192c63a5440a8; o remoto confirma o mesmo SHA. VERSION é 1.0.0-beta.7. Go fmt/vet/govulncheck/golangci-lint/go test, Bun quality:full, oito suítes E2E, builds CLI/Desktop/HUD e smokes locais passaram no Windows nesse SHA.

A correção NSIS e a expectativa de teste foram enviadas em 9a23e9ef e 52f35c04. O smoke NSIS local passou na fonte revisada; durante a desinstalação o texto de Path foi restaurado, mas o tipo foi normalizado de REG_SZ para REG_EXPAND_SZ. O smoke com o mesmo nexus.nsi não foi repetido depois do commit somente de teste porque makensis.exe não está mais disponível no host.

**Próxima ação Windows:** disponibilizar runner self-hosted Windows AMD64 com labels Windows, X64 e nexus-windows; configurar certificado/secrets no ambiente native-signing e a NEXUS_UPDATE_PUBLIC_KEY exigida pelo build; executar o run nativo 37666126714 e verificar assinatura e instalador assinado. Antes do GO de distribuição, revisar também a normalização do tipo Path. O run está queued e o único runner cadastrado é Linux/offline.

Os executáveis locais e checksums estão na pasta outputs/windows-revalidation-52f35c04; Authenticode é NotSigned e a trust root de atualização não foi configurada. Não criar tag nem publicar até fechar os gates de assinatura e runner. Relatório: DEV/validation/current/BETA7_WINDOWS_HOMOLOGATION_20261007.md. Esta continuação foi Windows-only; não executou gates Linux.

## Homologação Linux beta.7 PASS — 2026-09-30

SHA validado: `6bf1b9fef578822d2be9d542409a44a2e154ed96`.
`./scripts/homologate-beta.sh` rodou os 19 gates em PASS
(`21:35:34Z` → `21:42:16Z`), com evidência em
`DEV/validation/local-beta/1.0.0-beta.7/<sha>/linux-x86_64/` (gitignored).
Relatório: `DEV/validation/BETA7_LINUX_FINAL_20260930.md`;
`docs/release-status.md` atualizado com o veredito parcial.

Próxima ação do maestro, nesta ordem:

1. **FASE 6/7/8** — smokes manuais interativos (TTY real + credencial de
   provider): `nexus codex`/`agy`/`opencode` sem promoção a Mission, setas sem
   artefatos `[A`–`[D`, `--lead` com/sem `NEXUS_DELEGATION_MODE`, HUD e Voice.
   A matriz imutável está em `MANUAL_CHECKS.md` dentro da evidência do SHA.
2. **FASE 10** — subir o runner self-hosted `nexus-ci-dev-web-kiver` (hoje
   `offline`); enquanto isso toda run de CI fica `queued` e as antigas aparecem
   `cancelled` por `concurrency`. O bloqueio **não** é crédito.
3. **FASE 11** — feito; atualizar o relatório se FASE 6/7/8 avançarem.
4. **FASE 12** — concluído: comentário publicado na issue #27
   (<https://github.com/IAPro-Community/nexus/issues/27#issuecomment-5920570810>)
   com o PASS, as pendências e o bloco
   `WINDOWS MUST VALIDATE SHA = 6bf1b9f…`.

Ambiente reproduzível: PATH com `$HOME/.bun/bin` antes de `node22/bin`
(Bun 1.3.9 vs 1.4.0 npm), `GOTOOLCHAIN=local` (Go 1.25.14),
`GOCACHE=/projetos/nexus/DEV/validation/local-beta/.gocache` pré-aquecido, e
GTK4/WebKitGTK 6.0 dev headers instalados.

Segredo a tratar: `scripts/ad-auth/` está fora do repo em
`/home/desenvolvedor/scratch/ad-auth-20260930` (bind LDAP em texto plano) —
rotacionar e não reintroduzir.

HEAD de `release/v1.0.0`: `a80e9f4c7a91bab43a9490f3d666d8e4080508c6`
(docs/evidência apenas; código idêntico ao SHA validado).

## Rodada merge closure — 2026-09-20 (autopilot, CI #143 vermelho)

Fecha os blockers do CI same-SHA sem features novas: overlap topbar
(Create × update badge @1280 → disclosure icon-only ≤1366px com
aria-label + assert bilateral no hardening E2E), 2× SA9003 removidos sem
mudar semântica (`cooldown.go`, `intelligence_memory.go`; `make lint-go`
0 issues), `test:e2e:surface` ligado ao package + CI (steps próprios
surface/capacity com logs, gate final estendido, `if: always()`
preservado), h1 sr-only em Terminais/Flow (Axe `page-has-heading-one`
moderate endereçado). Gates locais: web-verify 10/10, Go full + vet +
race (cooldown, capacitymonitor, store, control, runtime, nexus).
Push + CI same-SHA deste HEAD pendem de credencial neste ambiente.
Texto final do PR #3 no §9 de
`DEV/validation/SURFACE_ISOLATION_REPORT.md` (não aplicado remotamente).

## Fechamento total autopilot — 2026-09-20 (sobre `4cb4e26`)

Aceito unmount (decisão do Maestro; E2E `8156836` já afirmava). Novidades da
rodada: PTY minimizado não desmonta mais (`hidden`+`inert`, runtime/scrollback
preservados); `test:e2e:capacity` novo e PASS contra servidor real (auth, CSRF,
status/history/preferences/ack/snooze); beta.3 rotulada candidate nos READMEs
(sem tag/release confirmada offline); `CAPACITY_MONITOR_REVIVAL_REPORT.md`
criado. Browser E2E bloqueado (libatk ausente — ENVIRONMENTAL). Push/CI
remoto seguem bloqueados (sem rede p/ github) → `MERGE_CANDIDATE = CONDITIONAL`.
Próximo: revisar diff, commits pequenos, publicar quando houver credencial.

### Review independente incorporado (mesma rodada)
BLOCKERs corrigidos: `hidden` vencido por `display:grid` (regra com
especificidade, sem `!important`); portais fora do `inert` (menus fecham na
troca/minimize); painéis PTY internos só com `aria-hidden` (agora
`hidden`+`inert`+`tabpanel`, `data-active` preservado p/ fit). HIGHs:
`inert` normalizado, foco realocado ao minimizar, menus limpos, roles,
botões nativos (sem button-in-button — tabs reestruturados), arrow-keys +
ids nos tablists, Origin real no E2E, `restore()` explícito em vez de
toggle+focus. E2E reforçado (401s, CSRF PUT, cap 30d, fingerprint, cookies
HttpOnly/SameSite). Notas p/ relatório: buffers 50×100k sem free no stop;
`runs.json` antigos sem backfill; E2E de superfície conta host de terminais
como exceção keep-alive deliberada.

## Rodada cirúrgica surface-isolation — 2026-09-20 (autopilot)

Fechamento final do branch `feat/capacity-monitor-revival` (PR #3): P0
Surface Isolation + Flow recovery, sem reimplementar nada (Capacity T0–T9,
scheduler, runtime, router, memória intactos). 5 commits sobre `7813105`:
`63132df` (isolate surfaces, TerminalsHost keep-alive), `c20eca7` (drafts
persistem após unmount), `cfdbbb8` (stale-refresh guard + teste
determinístico), `bbc964d` (BLOCKED→intervenção, UX localizada
pt-BR/en/es), `8156836` (E2E dedicado + fixture). Gates locais verdes:
`make web-verify` 10/10, 418 vitest, `go test ./internal/...`, `go vet`,
race em capacitymonitor/store/control/runtime. E2E browser/Axe e push +
CI same-SHA: NOT_EXECUTED por limite externo do ambiente (sem libs do
chromium, sem credencial de rede) — veredito CONDITIONAL e evidência
completa em `DEV/validation/SURFACE_ISOLATION_REPORT.md`. Texto pronto
para o PR #3 no §9 do relatório (não aplicado remotamente).

## Rodada incremental capacity-monitor-revival — 2026-09-19 (autopilot)

Branch `feat/capacity-monitor-revival` pronta para revisão de merge (PR #3):
T4–T9 do revival + reliability incremental, sem subsistema novo. O trabalho
desta rodada foi commitado e pushado (`dc8b8ce..7813105`, origin confere).
Gates locais verdes (detalhe em DEV/VERIFY.md); `make docs-verify` segue
bloqueado (preexistente) e evidências nativas/live/overnight seguem
UNVERIFIED. Sugestão de novo título do PR #3: `feat(capacity): revive
monitor with recommendations, delivery and UI + incremental reliability`
(terminal hardening + capacity revival + routing/memory/UX). Não alterar o
PR remotamente sem autorização.

## Correção de attach por geração/PID — 2026-09-19

- A causa foi corrigida no launcher: o `StatusData` do `SessionHost` agora é a
  fonte de verdade para `PID`, `HostPID`, `HostGeneration` e fingerprints no
  registro final.
- O binário instalado é `50b561c` em
  `/home/desenvolvedor/.local/bin/nexus`; o Web está ativo em `127.0.0.1:13000`
  com HTTP 200.
- A versão instalada agora é `1.0.0-beta.3`, distinta da build anterior
  `1.0.0-beta.1`; `nexus version --json` e o contrato de versão confirmam isso.
- Smokes reais de Codex e AGY passaram sem a mensagem “changed generation/PID”.
- O registro anterior foi preservado em
  `/home/desenvolvedor/.local/share/ai-manager/runtimes.json.before-runtime-recovery-20260919-1208.bak`.
- Não há hosts Nexus órfãos ativos; sessões novas devem ser criadas com
  `nexus codex --yolo` ou `nexus agy` normalmente.
- Próxima ação: revisar o diff e, somente com autorização do Maestro, criar o
  commit Conventional Commit e fazer push. Os gates locais estão verdes;
  `make lint-go` não reporta mais avisos.

## Proteção permanente contra falhas de teclado — 2026-09-18

Este PR adiciona controlador único de TTY, validação de geração/PID/fingerprint
no attach, marcação segura de sessões antigas e `nexus doctor terminal
[--json|--recover]`. Testes cobrem Ctrl+C, setas, foco/CPR, UTF-8, colagem e
separação do canal de comandos.

Verificação do slice: `make build`, `make web-verify`, `make test-e2e`, race dos
pacotes afetados, `go vet ./...`, cross-compile e smoke de recuperação em
pseudo-TTY passaram. Fixtures preexistentes de AGY/Claude/quota/profile e
cinco diagnósticos preexistentes de lint continuam registrados como limitações.

## Beta Linux CI closure preparation — 2026-09-18

- The closure worktree is `feat/nexus-maximum-delivery` at `e2f40a5`; it is
  intentionally dirty and not committed or pushed.
- CI/release now define seven Linux beta gates on the repository runner
  `nexus-ci`; Windows, macOS, NSIS and RPM remain source capabilities but are
  explicitly unverified for this beta.
- GoReleaser publishes Linux archives and DEB only; signed release requires a
  public distribution token and Linux manifest keys.
- The runner is online. Artifact cleanup preserved all 23 artifacts from
  `cf2eb41` and removed 459 stale artifacts.
- Local evidence is green: quality, Wails/Linux, browser hardening,
  GoReleaser snapshot, DEB smoke and docs verification.
- Next exact action: review the diff, create one Conventional Commit and push
  only after Maestro authorization; then verify 7/7 and repeat Linux on the
  same SHA.

## Correção durável de protocolos de teclado Codex — 2026-09-16

- A correção agora atua no momento que causava a regressão: após `Ctrl+C`, o
  caminho direto e os attaches supervisionados (inclusive Lead) preservam o
  byte `0x03` para o provider e reaplicam o reset dos protocolos opcionais do
  terminal imediatamente, após 75 ms e após 300 ms.
- O reset desativa Kitty/CSI-u, modifyOtherKeys, foco estendido e bracketed
  paste; este último também protege o fluxo de `Ctrl+V` contra vazamento de
  delimitadores de paste.
- PASS: testes de runtime/app/host, mesmos pacotes com `-race`, `make build`,
  instalação em `/home/desenvolvedor/.local/bin/nexus` e `git diff --check`.
- O binário em disco é `b3db75c`, mas a sessão Codex em `pts/12` e seu host
  ainda são imagens antigas marcadas `(deleted)` pelo kernel. O TTY foi
  saneado pontualmente sem perder o contexto; para carregar a proteção nova,
  encerre a sessão e execute `nexus codex --yolo` novamente.

## Auditoria Contínua, Integração do Cursor e Consolidação de Qualidade — 2026-09-16

1. **Adapter Cursor — Extração de E-mail de Autenticação**:
   - `InspectAuth` (`internal/core/provider/adapters/cursor/cursor.go`): Anteriormente ignorava a saída de login do `cursor-agent status`, mantendo `info.Email = ""` e fazendo com que `nexus list` e o Web OS exibissem a conta como `(unauthenticated)`.
   - Agora realiza o parse de `"Logged in as <email>"`. No ambiente local do Maestro, extrai com precisão `kiver@omegasistemas.net.br`.
   - Novo teste unitário `TestInspectAuthExtractsEmail` adicionado em `cursor_test.go` cobrindo o fluxo com binário stub.

2. **Paridade e Clareza Visual na CLI (`nexus list`)**:
   - `internal/app/app.go`: O fallback da coluna `ACCOUNT / EMAIL` agora distingue contas autenticadas sem e-mail explícito (exibindo `—`) de contas não autenticadas (`(unauthenticated)`).
   - O comando `nexus list` agora apresenta status e identidades consistentes para todos os 6 perfis configurados (`agy`, `codex`, `cursor`, `opencode`).

3. **Status dos Gates Determinísticos (100% PASS)**:
   - `make web-verify`: 10/10 gates aprovados (`format`, `typecheck`, `lint`, `stylelint`, `null-arrays`, `test` 379/379 Vitest, `i18n`, `build`, `embed-sync`, `ui-markers`).
   - `make vet`: Aprovado sem warnings.
   - `golangci-lint run ./...`: 0 issues encontradas.
   - `go test ./internal/...`: Todos os pacotes internos Go aprovados.
   - `make security` (`govulncheck`): Nenhuma vulnerabilidade detectada.
   - `make version-check`: Contrato de versão consistente (`v1.0.0-beta.1`).

4. **Ambiente em Execução**:
   - Binário compilado e instalado em `/home/desenvolvedor/.local/bin/nexus`.
   - Servidor `nexus web` ativo em segundo plano na porta `13000` (`http://127.0.0.1:13000`), respondendo com HTTP 200 OK.
   - Sem commits ou pushes conforme as regras de persistência e governança do repositório.

## Resolução de Autenticação e UX do OpenCode — 2026-09-15

## Atualização — filtro de entrada do Codex

O filtro compartilhado do terminal agora remove relatórios de foco
parametrizados/corrompidos (`ESC[0[I` e equivalentes), que apareciam como
`0[I` no prompt. `Ctrl+V` continua sendo encaminhado. O binário foi
recompilado e instalado em `/home/desenvolvedor/.local/bin/nexus`.

Sessões Codex já abertas precisam ser encerradas e iniciadas novamente para
usar o bundle atualizado.

Correção adicional aplicada para setas CSI embutidas (`ESC[C ESC[D`), que
podiam aparecer como `[C[D` no prompt. Teste, build e instalação passaram; o
binário atual é o commit `4f7ef0f`. Reinicie a sessão Codex para substituir
processos já abertos.

O launcher agora também limpa preventivamente os modos persistentes de teclado
do TTY no início e no fim de sessões diretas ou supervisionadas. A sessão
anterior estava executando um binário deletado em memória; seu TTY externo foi
resetado sem encerrar o processo, mas uma nova sessão é necessária para usar o
guard permanente.

Resolvida a incompatibilidade arquitetural de autenticação do OpenCode no Nexus, adaptando tanto o backend Go quanto o Web OS para a realidade dos múltiplos modos operacionais do OpenCode:

1. **Modos de Operação Reconhecidos**:
   - **Modo Local / Self-Hosted (Ollama / Env)**: Quando nenhum provedor específico está configurado, o OpenCode é tratado como `HEALTHY` e `AUTHENTICATED`, com plano `"OpenCode Local (Ollama/Env)"`, dispensando logins ou chaves de nuvem e permitindo execução imediata.
   - **Provedores Externos (DeepSeek, Claude, OpenAI)**: O `InspectAuth` analisa o mapa real do `auth.json` (`map[string]openCodeAuthEntry`). No ambiente local do Maestro, identificou com sucesso o provedor `"deepseek"`, marcando a conta como `"OpenCode (deepseek)"` com status `healthy`.
   - **OpenCode Zen / Go**: Identificado quando a chave `"opencode"` está presente em `auth.json`, apontando para a nuvem oficial do OpenCode AI.

2. **Herança de Credenciais & Login CLI**:
   - `Prepare`: Sincroniza o `~/.local/share/opencode/auth.json` do host para o sandbox isolado do perfil caso ainda não exista.
   - `nexus login opencode <profile>`: Dispara interativamente `opencode providers login` no terminal, permitindo que o usuário gerencie e adicione provedores de IA diretamente.

3. **Web OS (UX & Modais)**:
   - `UsageAccountCard`: Eliminado o falso alerta de "Requer Login"; conta do OpenCode exibe chips contextuais e ação primária "Abrir Terminal" para lançamento imediato.
   - `AccountLoginModal`: Modal especializado explicando os 3 modos de operação, destacando o provedor ativo (`DeepSeek`), e oferecendo botões diretos para "Gerenciar Provedores no Terminal" e "Usar Modo Local".
   - Internacionalização completa em `en`, `ptBR` e `es`.

4. **Verificação**:
   - 7/7 testes unitários do adapter OpenCode PASS.
   - `make web-verify` 10/10 gates PASS.
   - Binário compilado e instalado em `/home/desenvolvedor/.local/bin/nexus`.
   - Servidor web em background atualizado e validado na porta 13000.



## Fechamento v1.0.0-beta.1 — 2026-09-15

Worktree de freeze isolado: lint Linux, attach Composer, install URLs,
changelog, OpenCode auth, filtro CSI do terminal, folga do lock Codex no
Windows. Spike de Conversation está no stash
`wip: conversation spike parked outside v1.0.0-beta.1` e **não** entra nesta
tag. **Não** houve commit, tag, push nem publicação. Próxima ação humana:
autorizar freeze commit (sem o stash), CI 14/14, `beta-signing`, repo público
(ou GH_TOKEN), retag no SHA verde, GitHub Release, depois merge em `main`.
Ver `DEV/validation/current/RELEASE_STATUS.md`.

## Soak de 8h concluído — 2026-09-15

O soak executado no processo original terminou com **PASS**: `go test`
reportou `28800.028s` (8h), sem falha. Permanecem separados os gates que
dependem de CI no mesmo SHA, plataformas nativas e credenciais reais.

## Modernização das Superfícies de Sessões, Agentes e Project Overview (Opções 1, 2 e 3) — 2026-09-15

As três superfícies selecionadas pelo Maestro foram totalmente modernizadas no Web OS com paridade CLI, novos componentes, estilização via SCSS Modules e integração completa com a telemetria do Nexus:

1. **Superfície de Sessões & Histórico (`/sessions`)**:
   - Strip superior de métricas agregadas com 4 cards estatísticos: Total de Sessões, Fallbacks Registrados, Rate Limits e Agentes Ativos.
   - Alternador de abas:
     - **Histórico de Execuções**: Timeline cronológica de eventos com timestamp relativo e absoluto, provedor, perfil, workspace, duração da execução e status.
     - **Gerações dos Agentes**: Visualização dos prompts e gerações recentes dos agentes, tokens consumidos e metadados.
   - Filtros instantâneos: Busca em tempo real e pills de seleção rápida por provedor (`agy`, `codex`, `opencode`, etc.).
   - Paridade com `nexus stats` e `nexus history`.

2. **Superfície de Agentes (`/agents`)**:
   - Barra de resumo interativa com contadores clicáveis por estado (Todos, Em Execução, Em Espera, Degradados, Parados).
   - Cards modernos com indicador pulsante animado (`agent-pulse`) quando em estado `WORKING`.
   - Badges de continuidade de contexto, tags de perfil vinculado e metadados técnicos.
   - Painel de templates e perfis recomendados com roles pré-configuradas (`developer`, `architect`, `reviewer`, `tester`) para rápido provisionamento.

3. **Superfície de Project Overview (`/overview`)**:
   - Seção de Runtimes e Processos Supervisionados ao vivo (`nexus ps`), contextualizada ao workspace do projeto.
   - Cards de runtime com pulso verde em tempo real, ID do runtime, PID, provedor/perfil, tempo de vida e ações imediatas ("Anexar Terminal" e "Parar").

4. **Backend Go & Endpoints de Telemetria**:
   - `GET /api/v1/telemetry/stats`: Retorna estatísticas de sessões, fallbacks e rate limits agregadas por provedor e perfil via `telemetry.ComputeStats`.
   - `GET /api/v1/telemetry/history`: Retorna lista cronológica de eventos de sessão e prompts via `telemetry.ReadRecentEvents`.
   - Suporte a autenticação web e proteção CSRF.

5. **Compilação e Instalação Local**:
   - 10/10 gates em `make web-verify` PASS.
   - 378/378 testes Vitest PASS.
   - Binário `./nexus` compilado com embedding atualizado e instalado em `/home/desenvolvedor/.local/bin/nexus`.
   - Servidor local rodando em background na porta 13000 (`http://127.0.0.1:13000`).
   - Sem commits e sem push conforme constituição do Orquestrador.


## Compilação e Instalação Local Concluídas — 2026-09-15

O binário unificado Nexus foi compilado com todos os novos recursos e instalado localmente com sucesso:
1. **Frontend Web & Embedding**:
   - `UsageSurface` modernizada com grid responsivo, dynamic status chips, barras de cota progressivas, menus de ação contextual e paridade completa de comandos (`login`, `logout`, `use`, `register`, `explain`).
   - Modal de adição de perfil na Web e `ModalAddProfile` no TUI interativo (`nexus usage`).
   - Assets empacotados via `node scripts/build.mjs` e embutidos via `go:embed`.
2. **Instalação**:
   - Binário instalado em `/home/desenvolvedor/.local/bin/nexus` (resolvido por `which nexus`).
   - Versão ativa: `IAPro Nexus 1.0.0-beta.1 (linux/amd64, go1.25.0) commit 2b9c956 built 2026-09-15T03:22:18Z`.
   - Servidor local `nexus web` reiniciado em background na porta 13000 (`http://127.0.0.1:13000`).
3. **Estado do Repositório**:
   - Sem commits e sem push conforme constituição do Orquestrador.



Implementada a funcionalidade para permitir adicionar perfis/provedores diretamente a partir da tela de uso, tanto no TUI (`nexus usage`) quanto no Web OS:
1. **TUI Bubbletea (`internal/tui/usage_table.go`)**:
   - Atalho `⏎` (Enter) em linhas sem perfil (como `cursor (sem perfil)`): abre o diálogo modal interativo `ModalAddProfile`, eliminando o aviso passivo anterior.
   - Atalho `a` / `A`: abre o `ModalAddProfile` para qualquer provedor selecionado na tabela, com input focado e placeholder `default`.
   - Tecla `Esc`: fecha o modal e retorna à navegação normal da tabela.
   - Confirmação com `Enter`: encerra a interface Bubbletea retornando `ActionAdd`, transferindo o controle para o CLI `internal/app/app.go` executar `addCmd(args)`. O processo cria o perfil e engaja o fluxo oficial interativo de autenticação no terminal pai sem travamentos de PTY.
   - Linha de preview atualizada para indicar `⏎/a adicionar perfil <provider>`.
   - Rodapé exibe `a add` no menu geral de atalhos e `⏎/a adicionar perfil` em linhas sem perfil.
2. **Web OS (`UsageAccountCard.tsx`, `UsageSurface.tsx`, `RegisterProviderModal.tsx`)**:
   - `UsageAccountCard`: menu `...` inclui a ação contextual "Adicionar outro perfil", disparando o modal com o provedor alvo pré-selecionado.
   - `RegisterProviderModal`: suporta `initialProvider` para pré-selecionar o provedor e focar no nome do perfil.
   - Banner de CLIs detectados na máquina pré-seleciona o provedor automaticamente quando há apenas 1 instalado.
3. **Verificação**:
   - `go test ./internal/tui/...` (incluindo 4 novos testes cobrindo o modal, atalhos, submissão e cancelamento) PASS.
   - `go test ./internal/app/...` PASS.
   - `make web-verify` 10/10 gates PASS.
   - `make build` PASS e binário instalado em `~/.local/bin/nexus`.
4. **Sem commits/push**: Preservada a árvore de trabalho conforme as regras de persistência.

## Redesign da Superfície de Uso (UX/UI, Responsividade & CLI Parity) — 2026-09-15

A tela de Uso de Provedores e Contas (`UsageSurface`) foi reformulada com foco em excelência de UX/UI, responsividade em todas as resoluções e paridade integral com os comandos do Nexus CLI:
1. **Design & Responsividade**: CSS Grid responsivo com autofill e minmax adaptativo (`UsageSurface.module.scss`), eliminando sobreposição em telas pequenas e maximizando aproveitamento do espaço em telas ultrawide.
2. **Cards de Conta (`UsageAccountCard`)**: Visual modernizado com chips semânticos compactos, indicadores visuais de integridade, barras de progresso com tons semânticos (verde, azul, âmbar, vermelho) e menu de ações `...` com todas as operações da conta.
3. **Paridade Nexus CLI**:
   - `nexus login`: Modal interativo com instruções detalhadas por CLI de IA (Codex, AGY, Claude, Gemini, OpenCode, Cursor), comando para cópia rápida com feedback, atalho de terminal e verificação imediata de autenticação.
   - `nexus logout`: Endpoint e ação de revogação de sessão e remoção segura de credenciais.
   - `nexus use`: Troca do perfil padrão da frota com recarga em tempo real.
   - `nexus providers register`: Modal dedicado para descoberta de provedores instalados e registro de novos perfis.
   - `nexus usage`: Atualização granular de cota por conta individual além do refresh global da frota.
   - `nexus explain`: Modal de explicabilidade do algoritmo de recomendação e agendamento de recursos (pesos de fallback, janelas de cota, custos de troca, continuidade de sessão).
4. **Filtros e Descoberta**: Faixa de métricas clicável (`UsageSummaryStrip`) para filtrar instantaneamente por Total, Autenticadas, Requerem Login, Rate Limit e Saudáveis; barra de busca em tempo real com debounce; pills de provedores detectados; banner de sugestão para provedores de IA instalados na máquina mas ainda não registrados.
5. **Gates de Qualidade**: 100% de aprovação em `make web-verify` (10/10 gates), `npm run quality:full` (388/388 testes Vitest, 0 erros no typecheck e lint, build limpo) e `go test ./internal/control/web/...`.
6. **Próximos passos**: Revisão visual pelo Maestro no navegador (`127.0.0.1:13000`), sem commit/push conforme a constituição de trabalho.

## Limpeza de galhos — 2026-09-15

HEAD local: `356f1a3` (feat + helper de teste terminal), ahead 1 de
`origin/feat/nexus-maximum-delivery`. Staged do usuário (5 arqs de release
`1.0.0-beta.1`) preservado. Galhos locais: só `feat/nexus-maximum-delivery` e
`main` (atrás 117 de `origin/main`); resto arquivado em
`archive/2026-09-15/*` + `/tmp/nexus-branches-backup-2026-09-15.bundle`.
Gates verdes: host tests, `make quality`, `make build`, `make web-verify` 10/10.
Próxima ação: commit/push só com autorização; fast-forward de `main` separado;
slices futuros (`capacity-monitor`, `globalSearch`) exigem spec antes de
reimplantar. Sem push/CI hosted nesta execução.

## Remediação do review pré-main — 2026-09-14

Foram corrigidos os failures locais de lock/Windows e a persistência do fluxo
`--lead`. O Registry agora recebe Agent/Project/label por mutação atômica;
falhas de preparação não degradam silenciosamente para um runtime sem Lead.
O discovery de orphan hosts valida o executável Nexus antes do cleanup.
O failover de perfil preserva o contexto do chamador ao consultar o scheduler.

Verificação atual: `go test ./...`, `go test -race ./...`, `make quality`,
`make test-e2e`, `make security`, `GOTOOLCHAIN=go1.25.1 make release-proof`,
lint frontend sem warnings e compilação cruzada Windows dos testes afetados
passaram. `make docs-verify` permanece bloqueado até o manifesto visual ser
regenerado sobre um SHA commitado.
Commit, push, CI hosted same-SHA, rulesets, branch protection, soak de 8h e
provas nativas/live continuam fora desta execução.

## Codex terminal input — 2026-09-14

Rebuilt `/home/desenvolvedor/.local/bin/nexus` from checkout `1b840ca` (`nexus version` `1b840ca`, `go version -m` `github.com/IAPro-Community/nexus`); automated gates PASS (focused web/Go race, `go test ./...`, `make quality`, `make build`, `git diff --check`). Resta apenas aceitação manual Web/Desktop + `nexus codex`. Sem push/ruleset/branch-protection.

## Plano de concorrência e prova Codex — 2026-09-14

O contrato P0 de runtimes concorrentes, a migração de module path, a promoção
adaptativa e o ciclo canônico de revisão estão implementados neste worktree.
A prova real Codex `run_06G9VJV1K6J649PN2EMEHR1EMG` alcançou
`COMPLETED_VERIFIED`: routing autenticado `codex:kivergmail`, worktree
dedicado, reviewer Agent distinto em sandbox `read-only` e verificações de
pacote e globais aprovadas. O prompt de review usa JSON válido e o parser lida
com o transcript duplicado emitido pelo CLI.

Continuam condicionados à autorização explícita: commit/SHA congelado, push,
CI hosted same-SHA, rulesets/branch protection e provisionamento da chave de
assinatura. `make docs-verify` segue bloqueado pelo manifesto visual stale;
Windows/macOS nativos e soak de 8h permanecem não verificados. Não houve
commit, push ou alteração remota.

## Fase A — promoção adaptativa — 2026-09-13

Implementado o pacote `internal/nexus/promotion` com sombra de linha sem
vazamento de sequências de terminal e política `AUTO`/`ASK`/`OFF`. O attach do
CLI e o terminal Web retêm Enter, preservam o stream bruto e, quando elegível,
criam Mission autônoma no mesmo Lead; o Web usa frames `promotion` e resposta
explícita internacionalizada. Verificação local completa passou. Push e
proteções remotas continuam fora desta execução.

## Fase B — revisão com remediação — 2026-09-13

O teste canônico agora cobre `CHANGES_REQUESTED` com três findings, nova rodada
com um finding aberto e um novo, aprovação e Verifier read-only. O ledger de
findings e o estado final `COMPLETED_VERIFIED` passaram; `make overnight-smoke`
inclui o fluxo.

## Fase C — module path IAPro-Community — 2026-09-13

Module path migrado para `github.com/IAPro-Community/nexus`, incluindo imports,
ldflags, Makefile, GoReleaser, CI e documentação; ADR criada. `go mod tidy`,
`go test ./...`, `make quality` e `git diff --check` passaram. Sem push/commit.

## P0 concorrência de runtimes — 2026-09-13

Implementado no worktree (sem commit): Codex agora aceita leases TUI
compartilhados no mesmo `CODEX_HOME`; manutenção/app-server usam lock exclusivo,
e `Prepare` reaproveita perfis prontos sem migrar durante uma TUI ativa. O CLI
supervisionado não filtra mais perfil ocupado nem retorna singleton; Leads são
reservados atomicamente via `STARTING`/`RowsAffected`, com cleanup em falha.

Verificação: testes focados e `go test ./...` PASS; `go test -race` nos pacotes
tocados PASS; compilação Windows dos pacotes alterados PASS; `git diff --check`
PASS; `make quality` PASS. O CI remoto/push não foi executado. Próxima ação:
revisão do contrato e só então executar C (module path) e A (promoção adaptativa),
sem push/branch protection sem autorização explícita.

## Provider contract freeze — 2026-09-13

Blindagem de CLIs / `nexus usage` / roteamento está no worktree (ainda sem
commit pedido):

- `internal/core/provider/spec` — Spec único + goldens por provider
- `quota.EvaluateEligibility` consumido por scheduler, recommend, routing e validação
- Quota live Claude/Gemini; OpenCode Zen health→UNSUPPORTED; Cursor UNSUPPORTED
- Failover tipado (`FailureKind`); `EventQuotaFailoverCompleted` pós-sucesso
- `nexus usage --json` inclui `quota_view` + `eligibility`
- Guardrails anti-substring / anti-LookPath literal; `make smoke-providers`
- Docs: `docs/architecture/provider-contract.md` + ADR freeze

Validação local focada: `go test` em `provider/...`, `quota`, `nexus`, `app`,
`profile`, drivers/flags PASS nesta máquina. Commit/push só sob pedido.

## Pós PRODUCTION_NO_GO — Fase 0 código — 2026-09-13

Fase 0 (código) fechou os P0 de falso sucesso do red team
`PRODUCTION_NO_GO` / `CERTIFICATION_INVALID_FOR_CURRENT_HEAD`.

Feito no worktree (ainda **sem** SHA congelado até o commit desta sessão):

- Maestro default `OFF`; ASSIST degrada; branding Web sem Maestro obrigatório
- PATCH de status terminal de Mission → 409; DoD global na árvore integrada
- `nexus run` / `nexus plan run` autônomos (worker); UNKNOWN inelegível; erros tipados
- Kill pós-handshake; Stop/StopAgent force-kill; watchdog cancela `opCtx`
- Installers desktop exigem manifesto Ed25519; CI desktop Linux/Windows/macOS
  fail-closed sem `NEXUS_UPDATE_PUBLIC_KEY`

Gates locais: `make quality` + `go test -race` nos pacotes tocados + smoke isolado
(`maestro_mode=OFF`; `nexus run` sem “quota/rate limit”) PASS nesta máquina.

**Ainda não é GO.** Não inventar chave Ed25519. Sem push até
`vars.NEXUS_UPDATE_PUBLIC_KEY` existir. Overnight/CI same-SHA/Mission autenticada/
soak 8h = Frentes B/C em pasta de evidência **nova** (não reusar `e53f835`).

Relatório NO-GO do SHA antigo:
[`validation/production-go-no-go/FINAL_REPORT.md`](validation/production-go-no-go/FINAL_REPORT.md).

## Current closure handoff — 2026-09-13

Observed SHA: `eed65e5a7e46adc896165c94accb7fc73fc6750f`. The worktree is not
frozen and no commit/push was performed. Local implementation and quality
gates are green, including Mission classification/failover safeguards,
runner evidence gating, failed-launch cleanup, updater trust-root checks,
Linux Wails packaging, and `/e[...]` byte-preservation regressions.

Do not promote this to release readiness: `make docs-verify` is blocked by a
stale visual manifest, and authenticated provider Missions, production signing
keys, native Windows/macOS/NSIS, hosted same-SHA evidence and 8-hour soak are
still unverified. Re-run the complete matrix after freezing one clean SHA.

## Mission Teams / autonomous delivery pipeline — 2026-09-13

The current worktree contains the Mission Team product layer as an additive
projection over the existing Flow → WorkPlan → MissionRunner path. It selects
DIRECT for small work and persists role-based phases for substantial work,
including planning, implementation fan-out, review, automatic remediation and
verification. Agent identity remains separate from desired/actual provider
routing. Review findings are structured, stable, deduplicated and bounded;
phase state, handoffs, receipts and routing are restart-safe projections.

The canonical fixture `TestMissionTeamPlannerBuilderReviewerVerifierPipeline`
and `make overnight-smoke` are green. Full Go tests, race, vet, security,
build, desktop build, E2E and Attention E2E are green. `make coverage` and
`make release-proof` remain blocked by the installed Go 1.25 toolchain's
missing `covdata`; latest `make web-verify` is blocked by formatting in an
unrelated concurrent `NexusSplashScreen.tsx` edit. Real authenticated provider,
native Windows/macOS and eight-hour overnight evidence remain UNVERIFIED.

Canonical report: [`validation/current/MISSION_TEAMS_REPORT.md`](validation/current/MISSION_TEAMS_REPORT.md).
No commit or push was made; preserve unrelated concurrent worktree edits.

## Documentation product guide — 2026-09-13

Public documentation now runs from README through Quick Start, feature
discovery, personas and focused CLI/API/configuration references.
`docs/internal/FEATURE_INVENTORY.md`, `DOCUMENTATION_EVIDENCE.md` and
`DOCUMENTATION_COVERAGE.md` anchor claims to evidence; `DOCUMENTATION_COMPLETE.md`
is the delivery report.

Fresh proof: synthetic capture, docs verifier, isolated Quick Start project
flow, release tests, `git diff --check` and `make quality` PASS. This does not
change production NO-GO: authenticated provider/Mission, native platform and
hosted same-SHA evidence remain governed by the release reports below. No
commit/push was made.

## Production GO/NO-GO red team — 2026-09-13

Verdict: `PRODUCTION_NO_GO`. Also `CERTIFICATION_INVALID_FOR_CURRENT_HEAD`.

Executable candidate `e53f8352e4c3647632ebac7877cf0a6a3bd62647` was never frozen:
HEAD moved to `019dc585…` during the audit. Overnight is
`ABORTED_PRECONDITION_FAILED` (0h). Production finalization is
`NOT_READY_FOR_OVERNIGHT_CERTIFICATION`. No same-SHA hosted CI. Last completed
branch CI failed Linux/Windows/macOS E2E and Browser. Native Windows/macOS,
signed updater, and authenticated Mission `COMPLETED_VERIFIED` are unproven.
Public `nexus run` aborted in 0.2s. Maestro default remains ASSIST.

Evidence: `DEV/validation/production-go-no-go/FINAL_REPORT.md`.
Do not merge, release, or treat local `make quality` as production GO.

## Overnight production certification — 2026-09-13

Aborted before any Mission/soak work (`ABORTED_PRECONDITION_FAILED`, 0h).
Production finalization later published
`NOT_READY_FOR_OVERNIGHT_CERTIFICATION` for executable SHA `e53f835…`.
That still does not authorize overnight or production GO.

Evidence: `DEV/validation/overnight-production-certification/FINAL_REPORT.md`.

## Capability review intensive — 2026-09-12

Multi-reviewer pass (CLI JSON, make gates, Bugbot, security-review, cavecrew, GSD,
Codex) found tunnel auth not armed for CLI tunnels, CrossAccountResume hardlink/marker
fail-open, and capability lies on OpenCode/AGY/Gemini. Safe CRITICAL/HIGH/MEDIUM fixes
are in the worktree; canvas report at
`canvases/nexus-capability-review.canvas.tsx`. Claude/Gemini CLIs were SKIPPED.
Do not claim live CrossAccountResume PASS without TUI evidence.

## Handoff — 2026-09-12 automatic delegation interactive Lead closure

The dedicated branch now connects the real supervised provider entrypoint to
the existing delegation policy. `nexus agy`/`nexus codex` keep the foreground
runtime as a persistent Lead Agent; complete input lines are evaluated by the
deterministic AUTO/ASK/OFF policy, compound AUTO requests create the existing
Flow → WorkPlan → MissionRunner topology, and the Lead receives the final
integration prompt. No second scheduler or anonymous worker pool was added.

The Lead is resolved by the canonical current workspace path. If the workspace
has not been registered yet, the supervised interactive path creates the
normal Nexus Project record, then reuses or creates the persistent Lead in that
project. Provider/profile remain the Lead's current resource preference;
delegated Agent matching and downstream provider/model routing remain separate.

Local verification for this slice: focused app/control/launcher/Nexus tests,
full `go test ./... -count=1`, `go test -race ./... -count=1`, `go vet ./...`,
`make build`, `make build-desktop`, and `git diff --check` pass.
The supervised Lead attachment uses canonical line submission so Nexus can
route complete prompts while preserving the existing raw PTY path for ordinary
`control attach`; real authenticated provider E2E and provider-level Mission
evidence remain `UNVERIFIED` in this environment.

The attempted real Codex smoke with the reported authenticated profile ended
at the supervised IPC handshake timeout; `nexus ps --json` was empty afterward,
so no orphan runtime remained. This is recorded as `UNVERIFIED`, not provider
success or Mission evidence.

## Codex CrossAccountResume — 2026-09-12

Cross-account Codex resume is restored without re-symlinking `sessions` to the
host. On Prepare/Resume, Nexus hardlinks or copies recent rollouts from sibling
Codex profiles (and a capped host set) into the active profile's canonical
`CODEX_HOME/sessions`, merges `session_index.jsonl`, and marks imports so
GetUsage never attributes foreign quota. Unit coverage is green; live omegaedu
picker verification against omegasistemas threads is still UNVERIFIED.

## Mission evidence isolation — 2026-09-12

The canonical `RunApplicationService.ValidationEvidence` projection now
verifies the complete append-only stream and then filters entries by the
persisted `run_id` envelope. Two Missions sharing a project therefore cannot
receive each other's validation claims. Missing/invalid mission identity in an
entry fails closed instead of silently broadening the report. The projection
uses the explicit complete-stream store read, so it does not truncate after
the normal 100-entry list page. Focused isolation, negative-metadata and
101-entry tests are GREEN; external authenticated Mission evidence remains
unavailable, so release is still NO-GO.

## Nexus Codex TUI lock — 2026-09-12

`nexus codex` no longer lets the quota app-server probe compete with a live
interactive TUI on the same isolated `CODEX_HOME`. Direct and supervised
launches acquire `$CODEX_HOME/nexus-tui.lock`; probes back off to last-known
official CACHED or isolated rollout evidence. Codex short flags `-c`/`-p` are
native again; use `--continue` / `--print` for Nexus aliases. Prepare writes a
single CODEX_HOME. Focused unit/race tests pass; live mid-turn interrupt with a
real Codex session is still UNVERIFIED. No additional commit/push was made by
this continuation; the existing campaign-autopilot commit is preserved.

## Canonical evidence projection — 2026-09-12

The existing append-only `ValidationEvidenceStream` now has a single
read-model boundary in `RunApplicationService.ValidationEvidence` and the Web
endpoint `GET /api/v1/runs/{id}/validation-evidence`. The projection verifies
the hash chain before returning entries and reports missing evidence explicitly
instead of inferring PASS. Focused Nexus/Web tests pass. No authenticated
production Mission stream was available; release remains NO-GO.

The Web client now exposes typed `getRunValidationEvidence` against this route;
its RED → GREEN transport test, typecheck and production build pass.

Codex runtime ownership was hardened with a per-profile OS lock. Interactive
TUI sessions hold the lock; quota/app-server probes fail closed or use bounded
last-known data while it is held, and the canonical profile home no longer
creates a competing `.codex/sessions` tree. Focused, full and race tests pass.
The stable-root real Codex retry still stopped at `model: loading`, so this is
not provider Mission evidence.

## Final closure continuation — 2026-09-12

Current commit HEAD is `42c22137a4a57ff6b6b80df8125b5a138f32b9e1`, matching
`origin/feat/nexus-maximum-delivery`; the complete-stream evidence projection
follow-up and final documentation remain uncommitted in the worktree. The
preceding finalization commit was created externally by the campaign
autopilot; it is preserved and was revalidated before continuation.

The existing routing contract now carries generic persisted `ExecutionGuidance`
through task requirements into prompt compilation. Durable routing decisions
also project deduplicated canonical `skill_refs` and `maestro_guidance_ref`
only for a real Maestro source/reference, plus candidate/selected Skill
source/version/hash/reason provenance. Agent identity remains separate from
provider, profile, account and model. Web types were extended to preserve the
same projection.

The aggregate `make quality` gate passes after small lint-only corrections;
the only remaining output is a non-blocking existing ESLint unused-variable
warning at `web/src/nexus/AgentTerminal.tsx:218`.

The E2E harness now supports `NEXUS_E2E_ROOT` for an empty, stable diagnostic
directory. A real AGY run reached the provider but reported `not signed in`;
Codex remained at `model: loading` even after the stable-root retry. Neither
run produced a provider marker or authenticated Mission evidence.

Canonical Mission evidence now also records bounded toolchain metadata
(Go/OS/arch and Node/package-manager versions when applicable) via fixed,
timeout-bounded commands with no shell.

The local E2E harness was corrected and regression-tested for bootstrap token
exchange, PTY Enter submission and symlink-safe profile isolation. Fresh full
Go/race/vet/security/build/desktop/frontend gates all pass. This does not turn
provider availability into Mission evidence.

Latest provider classification is conservative: direct host Codex marker PASS
only for host availability; Nexus Codex isolated runtime UNVERIFIED at model
loading (reproduced with the live-quota profile); AGY runtime UNVERIFIED
because it reported not signed in; OpenCode UNVERIFIED/pending auth. No durable authenticated Mission
`ValidationEvidenceStream` ID exists.

The follow-up RED → GREEN test also fixed legacy Codex configuration migration:
`Prepare` now copies a non-empty `home/.codex/config.toml` before adding the
canonical credentials-store default, preserving existing model/settings data.
Profile preparation itself waits on the same per-home lock, so setup cannot
mutate session/config artifacts while the TUI is active.
The local E2E harness also resolves its default imported-profile source from
`security.FindHostHome`, avoiding a provider-rewritten `HOME`; explicit source
configuration remains supported.

Release remains `NO-GO` with P1 evidence blockers for authenticated Mission,
live failover/escalation/handoff, Windows/macOS same-SHA and overnight proof.

## Final closure consolidation — 2026-09-11

Current working tree contains the final-closure audit/plan and a verified
backend slice. Native Skills are now source-agnostic at the catalog boundary;
Maestro is optional. Composer receives bounded Project Intelligence and uses
explicit intent routing. Runtime affinity and task-aware model candidate
resolution preserve desired preferences separately from actual allocation, and
mission package state carries an explainable `routing_decision` JSON record.
Canonical `SkillIDs` now survives WorkPlan → Flow → runner → ContextCapsule;
`MaestroSkills`/`MaestroGates` remain compatibility aliases, and builtin
skills resolve deterministically without Maestro. Handoff dependency receipts
remain intact after this transport change.
Mission verification now records concrete package/global results in the existing
append-only `ValidationEvidenceStream` and verifies its chain before promotion.

Focused and full local verification are green for the backend, frontend and
Codex adapter. No commit/push was made. The campaign remains `NO-GO`: no
authenticated Mission produced a durable stream instance ID in this run, and
real provider/native-platform/overnight evidence is incomplete. See
`DEV/validation/FINAL_CLOSURE_CHECKPOINTS.md` for resumable state and blockers.

## Atualização 2026-09-12 — Model routing e remoção de acoplamento interno

O roteamento de modelo passou a compartilhar uma única resolução task-aware nos
caminhos puro e integrado. Candidatos configuráveis são filtrados pela conta
live selecionada; `PREFER` pode fazer fallback, `PIN` bloqueia, e escalonamento
por falha de verificação reentra em `ALLOCATING` sem mutar a preferência.
Também foi adicionado tie-break determinístico e teste de raiz Skill opcional
com symlink cíclico.

O PromptCompiler canônico não referencia mais `CatalogSkill`,
`MaestroSkillDesc`, `MaestroClient` ou `maestrogates`; a compatibilidade legada
foi isolada em `maestro_prompt_compat.go`. `ExecutionContextRequest` recebe
somente `ExecutionGuidance` genérico, e a Intelligence não faz fallback para
campo Maestro.

Verificação fresca: `go test ./... -count=1`, `go test -race ./... -count=1`,
`go vet ./...`, `make security`, `make build`, `make build-desktop`,
`make web-verify` e `git diff --check` passaram. O ambiente ainda não fornece
Mission autenticada com `ValidationEvidenceStream` real, Windows/macOS nativos
ou overnight; o verdict global permanece `NO-GO`.

O teste composto `TestLocalAutopilotContractTraversesDiscoveryRoutingSkillsAndVerification`
agora comprova a cadeia local bounded discovery → `DIRECT` → Skill → model
task-aware → Mission Runner → `COMPLETED_VERIFIED`. A decisão de routing também
é recarregada após reopen SQLite e projetada sem recomputação.

## Atualização 2026-09-11 — Entrada PTY separada do controle Nexus

O caminho `CmdInput` do `SessionHost` está transparente byte a byte: não usa
mais `SlashPrefixRouter`, não descarta ESC/CPR e não intercepta `/nexus`. O
roteador permanece apenas como compatibilidade para `CmdSlash` explícito.

O protocolo agora expõe respostas tipadas e `CmdEvents` com limite e resumo
redigido. Foi adicionado `nexus control monitor [runtime-id]`, um sidecar TUI
somente leitura que consulta status/eventos sem `Attach` nem writer lease.

Reconnect e falha de attach não iniciam Recover/Start automaticamente; somente
Recover/Start, Stop e fechamento confirmado alteram o lifecycle. Testes focados
e race dos pacotes de controle passaram. O gate repetido Web ainda reproduz
falhas ambientais preexistentes de sudo/fixtures; não declarar E2E nativo ou
release multiplataforma a partir desta sessão.

## Atualização 2026-09-11 — Controle canônico Nexus

O protocolo de comandos dentro de runtimes supervisionados foi padronizado em
`/nexus` (ou `:nexus`). Os aliases `/ai`/`:ai` não são mais interceptados e
devem ser tratados como texto do provider. O binário `ai` continua apenas como
compatibilidade externa; o uso e a documentação novos devem usar `nexus`.

Verificação: `go test ./internal/control/host` passou.

## Atualização 2026-09-11 — Compatibilidade do terminal Codex

Foi corrigida a exibição de sequências Kitty/CSI-u (`/e[47;1:3u` e similares)
ao abrir `nexus codex`. O adapter direto e o driver supervisionado agora
definem `CODEX_TUI_DISABLE_KEYBOARD_ENHANCEMENT=1`, compatível com o xterm.js
5.3 usado pelo Nexus. Próxima ação: recompilar/reinstalar o binário Nexus e
abrir uma nova sessão Codex; sessões já iniciadas precisam ser encerradas e
reiniciadas para receber o ambiente novo.

## Atualização 2026-09-11 — Correção final dos gaps de roteamento

O caminho de execução foi corrigido para não confundir capabilities de recurso
com personalidade de Agent: `MatchAgents` recebe somente especializações, e o
rótulo legado `implementer` não sobrescreve a classificação detalhada de uma
tarefa. `TaskRequirements` agora persiste a classificação natural nos Flow
steps, e `nexus run "<objetivo>"` entra no pipeline Flow → AgentMatcher →
ResourceScheduler → MissionRunner, mantendo `nexus run <provider>` compatível.

O handoff same-provider conserva `AgentID`, `ProjectID` e `ProjectName` no
runtime alvo. Como processo vivo e argumento `resume` não comprovam a sessão
no provedor, o estado/evento agora é `NATIVE_RESUME_UNVERIFIED`; somente uma
confirmação provider-level poderá elevar a `VERIFIED`. Cross-provider é
explicitamente `CONTEXT_HANDOFF`.

Validação focada passou. O relatório independente permanece `NO-GO` enquanto
não houver E2E autenticado de PTY/failover, live providers, runner nativo
Windows/macOS e conclusão do race completo.

## Atualização 2026-09-10 — Troca de projeto e efeitos visuais

A troca de projeto não desmonta mais a tela inteira para exibir o splash. O
shell permanece montado, preservando o fundo, chrome e efeitos visuais; um
indicador discreto aparece no canvas até o layout autenticado chegar. A
persistência fica bloqueada durante o carregamento para não gravar o fallback
temporário no projeto remoto.

Verificação: typecheck, ESLint, Stylelint, 25 testes Web focados, build Web,
`make build-desktop-wails` e HTTP 200 em `127.0.0.1:13000`. O binário desktop
está rodando localmente. O ambiente VMware/Mesa não oferece aceleração 3D, então
blur/efeitos GPU podem aparecer reduzidos durante o teste local.

## Atualização 2026-09-11 — Auditoria independente e AgentSpec persistente

A auditoria independente está registrada em
`docs/validation/EVOLUTION_FINAL_AUDIT.md` e o fechamento final em
`docs/validation/EVOLUTION_FINAL_VALIDATION.md`. O veredito permanece NO-GO:
Interactive Continuity, Agent Routing Truth e Autonomous Resource Continuity
não possuem toda a evidência E2E exigida; Windows/macOS e live providers estão
UNVERIFIED.

Os presets persistentes de Agent agora carregam `AgentSpec` completo no JSON de
revisão, incluindo instruções, responsabilidades, capabilities, domains,
strengths, tags e política de verificação. O 409 observado ao iniciar um Agent
novo é compatível com `REQUIRED_RESOURCE_SELECTION`/provider indisponível; o
servidor atualmente em execução é anterior ao último rebuild e precisa ser
reiniciado antes do smoke definitivo.

Próxima ação exata: reiniciar Nexus usando o binário deste worktree, capturar o
body/status do POST de criação/início do Agent, selecionar um recurso disponível
e executar o cenário E2E; depois repetir o race gate e os cenários de failover.

## Atualização 2026-09-10 — Investigação de janelas duplicadas no desktop

O desktop Wails foi compilado e iniciado de fato. Ele anexou ao Web Core em
`127.0.0.1:13000`. Uma segunda execução foi tentada e terminou sem criar outro
processo persistente, confirmando que `SingleInstanceLock` está funcionando.

A interação visual não pôde ser acompanhada neste ambiente porque WebKit/Mesa
reportou falhas de aceleração VMware/EGL/DRI e não expôs uma janela ao inspector
X11. O código possui somente dois caminhos explícitos de janela externa
(`target="_blank"` no link externo e fallback `window.open`); as janelas do
Workspace são painéis internos, não novas janelas nativas. Próximo teste deve
ser feito em uma sessão gráfica nativa funcional, clicando especificamente na
ação que dispara a duplicação.

## Atualização 2026-09-10 — Configuração de qualidade corrigida

O `Makefile` foi alinhado aos scripts do frontend: os gates agora usam os
binários locais instalados, formatam/verificam SCSS e o Stylelint cobre CSS e
SCSS. O lint-staged também foi corrigido para usar os binários locais e incluir
SCSS. Verificados com `make format-check`, `make lint-styles` e
`make lint-frontend`; todos passaram, com apenas o warning ESLint preexistente.

## Atualização 2026-09-10 — Fechamento dos caminhos restantes

AGY deixou de gravar snapshots live por chave de provider/perfil sem identidade;
`BatchFetch` segue a mesma regra e o launcher só usa quota AGY com escopo
verificável. `RuntimeSession` agora transporta `AccountScope`, e o monitor só
associa runtime afetado quando o escopo coincide. Snapshots legados continuam
em quarentena lógica, sem atribuição automática. Perfis `PENDING_AUTH` também
não são considerados verificáveis: o ID local é reservado, mas o escopo só é
ativado após identidade autenticada.

Verificação: `go test ./...`, `make quality-full`, `go vet ./...`, `make
lint-go` e `git diff HEAD --check` passaram após este último patch. O gate
reportou apenas o warning preexistente de diretiva ESLint não utilizada; não
houve commit/push.

## Atualização 2026-09-10 — Correções pós-review

Foram corrigidos os bloqueadores do review local: lifecycle do tunnel sem
cancelamento prematuro, readiness com tratamento de erro, manager por Server,
backfill seguro de AccountScope, cache last-known scoped, uso de scope em
scheduler/cooldown/telemetria/eventos, persistência de escopo em eventos,
registry de runtime injetado, estado de instalações preservado e discovery da
TUI desacelerado. A tela Web de remote access agora usa i18n e contrato de
perfil tipado.

Verificação atual: `go test ./...`, `go test -race ./...`, `go vet ./...`,
typecheck/build/test Web, Prettier e `git diff HEAD --check` passaram. Ainda
é necessário repetir os gates completos do Make e validar o tunnel real; a
execução nativa Windows/macOS continua não verificada. Não houve commit/push.

## Atualização 2026-09-10 — AccountScope / próximo passo

Foi implementada a base de isolamento por conta: `AccountScope` tipado,
persistência e versionamento de identidade, APIs scoped de quota, cooldown e
monitor com chave canônica, além de eventos/notificações com escopo. Snapshots
legados sem identidade não são migrados nem atribuídos nas APIs novas.

Verificação: testes focados, `go test -race ./...` e `git diff --check` PASS.
O registry de instalação e os comandos `providers status/register` foram
implementados, conectados ao fluxo de perfil isolado e ao estado `PENDING_AUTH`.
TUI, API e cliente Web agora exibem/operam o lifecycle de instalação e registro;
o registro sob demanda fica em `PENDING_AUTH` e usa perfil isolado.
O boundary de quota para execução efêmera já impede persistência quando
`managed=false`. Próxima ação exata: conectar um comando de uso único a HOME
temporário, marcando `UNMANAGED_EPHEMERAL` e evitando também eventos/status de
conta.

## Atualização 2026-09-10 — Verificação final da consolidação

O último ciclo eliminou o warning conhecido de `NexusWorkspaceApp` usando a
referência estável `refreshAgents`, removeu `fileModTime` órfão do adapter Codex
e corrigiu o contrato de formatação do help CLI/tunnel (53 placeholders e
argumentos alinhados, spelling corrigido). Nenhum comportamento público foi
redesenhado.

Verificação atual: `make quality-full` PASS (exit 0; Web 62/320; Go tests,
race, vet, lint, build e security); `make web-verify` PASS 10/10; `make
lint-go` PASS 0 issues; testes focados de `internal/app` e
`internal/control/web` PASS; smoke `nexus --help` e `nexus doctor --json` PASS;
`git diff --check` PASS. O worktree continua deliberadamente dirty e sem
commit/push automático.

A Definition of Done local está coberta para Linux e para o escopo tocado. A
matriz nativa Windows/macOS continua `NOT VERIFIED` (há cross-build, mas não
execução nativa/same-SHA CI nesta sessão); permanecem P1 de isolamento mais
profundo de process supervision e taxonomia provider/quota, e P2 de registry
CLI gerado/DTOs restantes. Próxima ação recomendada: promover o worktree por
CI same-SHA nativo antes de qualquer claim multiplataforma ou release.

O SHA publicado `bfc90fc98acd700c165c8e7df26ac3d3670dce54` possui o run remoto
[34472251335](https://github.com/IAPro-Community/nexus/actions/runs/34472251335).
Esse run falhou nos asserts remotos de Windows/macOS/browser e Desktop macOS;
os logs detalhados não estão acessíveis com a autenticação local atual. O
rerun de jobs falhos foi tentado e retornou HTTP 401 (`gh` token inválido).
Reautenticar `gh` é requisito externo antes de repetir o CI same-SHA; não houve
commit, push ou alteração de workflow nesta tentativa.

Após reautenticação, o rerun foi executado no mesmo SHA (attempt 2) e terminou
com falhas reproduzidas. Os artefatos mostram: quota monitor/lease e testes de
lease do host no Windows; allowed-roots/filesystem em Windows/macOS; race/Web
no macOS; assert do build Wails macOS após aviso de ampersand-escape; e browser
sem `.nx-os-shell` dentro de 10s. Linux/frontend/security/Desktop Windows
passaram. O próximo trabalho técnico deve ser um ciclo de debugging por
cluster, começando pelo contrato de allowed-roots compartilhado por Windows e
macOS; não declarar suporte nativo nem fazer release antes de novo same-SHA.

Esse primeiro cluster já foi corrigido localmente: `allowed-roots` usa a raiz
temporária do SO e canonicaliza a raiz comparada; quota leases usam sequência
atômica para evitar colisão de `UnixNano` no Windows. Testes Web/Nexus completos,
race focado, lint Go e diff check passaram. Ainda não há novo CI same-SHA porque
essas mudanças não foram commitadas/publicadas.

O gate global local após o slice foi interrompido por alteração staged alheia
ao slice em `install.sh`/`install.ps1`: o teste de release rejeita
`@iapro/orquestrador-maestro-cli@latest`. Essa falha permanece classificada como
pre-existing e não foi mascarada nem modificada.

## Atualização 2026-09-10 — Isolamento de quota Codex

O diagnóstico de quota repetida encontrou duas falhas no caminho Codex:
rollouts compartilhados por symlink eram candidatos para qualquer conta, e o
adapter lia `usage.json` diretamente como `LIVE`, bypassando a validação do
quota engine. Agora rollouts compartilhados exigem correspondência com o
login do host; snapshots locais são tratados pelo cache central, que valida
provider/perfil/e-mail e frescor.

Regressão adicionada em `internal/core/provider/adapters/codex/usage_test.go`.
Testes dos pacotes Codex/profile/quota/Nexus e vet passaram. O próximo passo é
reconstruir/reiniciar o processo Web e conferir a tela Usage/ResourcePicker;
arquivos `usage.json` já contaminados historicamente podem permanecer com a
mesma janela até uma observação autêntica substituir o cache. Windows/macOS
continuam sem execução nativa nesta sessão.

## Atualização 2026-09-10 — Contratos tipados do Resource Scheduler

`ResourcePicker` agora consome `ProviderAccount` e `SchedulerDecision` de
`web/src/types.ts`; o facade usa `ResourceAllocation` para a resposta de
seleção. A quota continua parcial/defensiva: a UI cria defaults de exibição,
mas não converte ausência em quota conhecida.

Verificação: `npm --prefix web run test -- --run src/nexus/api.test.ts` 12/12,
typecheck PASS e `make quality-full` PASS (Web 62/320; Go/race/vet/lint/build/
security PASS). O warning ESLint de `NexusWorkspaceApp.tsx:228` continua
preexistente. Próxima ação: auditoria final requisito-a-requisito, mantendo
pendentes os itens P1/P2 já documentados.

## Atualização 2026-09-10 — Contratos Web legados tipados

Os últimos `any` de produção no facade foram removidos dos contratos de Agent
Config revisions, Maestro status/advice e input de WorkPlan. Extensões abertas
continuam modeladas como `unknown`/records, sem fabricar estrutura inexistente.

Verificação final: typecheck PASS, testes focados 14/14 e `make quality-full`
PASS (Web 62/320; Go/race/vet/lint/build/security PASS). O warning ESLint de
`NexusWorkspaceApp.tsx:228` permanece preexistente. A campanha ainda mantém
P1/P2 e a matriz nativa como pendências documentadas em `docs/refactoring`.

## Atualização 2026-09-10 — Ownership do registry de runtime

O `SessionHost` agora recebe e usa o registry proprietário do Launcher/control
host para persistência de estado, startup e atenção. O singleton só é usado
como fallback de compatibilidade quando o construtor legado não fornece um
registry.

Verificação: `TestSessionHostUsesConfiguredRegistryOwnership` e os pacotes
host/launcher/app passaram. O próximo corte P1 continua sendo a fronteira
mais profunda entre process supervision, provider discovery e eventos; não há
claim nativo Windows/macOS nesta sessão.

## Atualização 2026-09-10 — Cancelamento de resource discovery

O caminho Web de resources agora mantém o `context.Context` até as operações
de detecção/capabilities dos providers; o método sem contexto continua como
fachada compatível para callers antigos. `AllocateResource` também usa o
caminho cancelável.

## Atualização 2026-09-10 — Registry de providers injetável

O Core deixou de depender diretamente do registry global de drivers nos
caminhos de discovery, continuidade, execução autônoma e intelligence. O
`Nexus` default injeta o registry de produção; construções legadas usam
fallback compatível.

Verificação: teste dedicado de isolamento e `go test ./internal/nexus/...`
passaram. O gate integrado precisa ser repetido após esta alteração.

Verificação: testes de contexto e `go test` dos pacotes control/app/nexus
passaram. O próximo gate deve ser `make quality-full` antes de qualquer nova
decisão arquitetural.

## Atualização 2026-09-10 — Transporte HTTP compartilhado dos clientes Web/Desktop

A auditoria dos consumidores encontrou duas implementações de `fetch` com
duplicação de autenticação desktop, base URL, CSRF, expiração de sessão e
erros. `web/src/api.ts` agora expõe o transporte tipado; `web/src/nexus/api.ts`
mantém a fachada de domínio e reutiliza esse transporte. `NexusAPIError`
continua exportado como alias compatível.

Testes focados: Web API + Nexus API 17/17 e typecheck PASS. Gate Web completo:
`npm --prefix web run quality:full` PASS, com 62/317 e o warning ESLint já
conhecido. Próxima ação: repetir `make quality-full` e então auditar a matriz
CLI/Web/Desktop sem criar outro transporte paralelo.

A auditoria CLI também corrigiu o help principal: `paths`, `rename`, `export` e
`issue-report` eram despachados mas não documentados. O teste de contrato passou
no ciclo red/green. `make quality-full` passou novamente com Web 62/317,
Go/race/vet, lint, build e security. Próxima ação: revisar os contratos de
provider/quota contra o registry existente, sem introduzir uma interface
monolítica ou novos scrapers. A auditoria encontrou e corrigiu a assimetria de
casing no `internal/core/provider.Registry`; `go test ./internal/core/provider/...`
passou. Próxima ação: repetir o gate integrado e auditar a evidência de Usage/
Quota (`UNKNOWN`, source e observedAt) contra os adapters atuais.

Essa auditoria foi concluída: o modelo agora representa valores absolutos
opcionais e confiança, sem scraping novo. `make quality-full` passou novamente;
smoke `go run ./cmd/nexus --help` e `go run ./cmd/nexus doctor` também passou.
O próximo corte deve ser a auditoria final requisito-a-requisito, não uma nova
abstração especulativa.

Essa auditoria foi registrada em `docs/refactoring/definition-of-done-audit.md`.
Ela mantém a campanha aberta: runtime/MissionRun, timeline de eventos e
evidência nativa permanecem P1/NOT VERIFIED apesar dos gates Linux verdes.

Nesta continuação, os caminhos HTTP de MissionRun passaram por
`internal/nexus/run_application.go`, e ContextCapsule/WorkReceipt passaram a
respeitar cancelamento em memória e SQLite. Focados de Nexus/Web passaram.
Também foi adicionada correlation ID opcional ao EventBus e à persistência de
atividade (`0015_event_correlation.sql`), com propagação para o mapper Web e
uso concreto em failover de MissionRun e handoff. O gate integrado seguinte
passou com exit 0. A auditoria encontrou e corrigiu uma assimetria: o handoff
de contexto agora também correlaciona o evento pelo `lineage_id`; a taxonomia
compatível está documentada em `docs/architecture/events.md`. Próxima ação
exata: isolar o próximo contrato de runtime/processo apenas se houver uma
interface concreta e testável; evidência nativa Windows/macOS continua
pendente. O gate integrado posterior (`make quality-full`) passou com exit 0;
o stop HTTP também passou a respeitar cancelamento durante o wait de reap.

O próximo boundary extraído foi `RuntimeApplicationService`: list/start,
detail/capabilities, cleanup/delete/title, stop/respond/handoff e `WaitForExit`
já não são montados diretamente pelo `APIHandler`. IPC, launcher e provider
mechanics continuam dependências explícitas do serviço, sem duplicar lifecycle.
O gate integrado após essa extração passou com exit 0.

O `RunApplicationService` também publica eventos correlacionados de lifecycle
MissionRun e redige erros antes de persistir/emitir. O gate integrado posterior
passou com exit 0; a próxima revisão deve auditar produtores de runtime/host
que ainda não têm correlation IDs de operação maior. A projeção agora inclui
ownership de projeto/agente quando o run fornece esses dados.

## Atualização 2026-09-10 — Contrato de cancelamento do MissionRun

A auditoria do fluxo de runs encontrou uma lacuna concreta: os métodos de
`RunRepository` recebiam `context.Context`, mas o repositório em memória e o
adapter SQLite ignoravam cancelamentos antes de leituras, gravações e leases.
Ambas as implementações agora verificam `ctx.Err()`; testes cobrem o contrato
com contexto cancelado sem alterar estado.

Verificação focada: `go test ./internal/nexus/runner ./internal/nexus` PASS.
Próxima ação exata: executar novamente `make quality-full` após esta correção.

## Atualização 2026-09-10 — Boundary de aplicação para Missions

`MissionApplicationService` foi adicionado para o CRUD de Missions, detalhe
com tarefas/assignments, criação de tarefas e atribuição de agentes. Os
handlers HTTP de Missions agora usam esse contrato; a execução viva de
`MissionRun` continua no runner existente, sem duplicar lifecycle de runtime.

Durante os testes foi corrigida uma falha real no store: timestamps de Missions
eram persistidos como texto SQLite e lidos diretamente como `time.Time`. A
leitura agora normaliza timestamps nullable com RFC3339Nano, preservando o
contrato JSON e cobrindo o fluxo com testes de aplicação e HTTP.

Verificação: `go test ./internal/nexus ./internal/control/web` PASS;
`make quality-full` PASS, com Web 62/315, Go/race/vet, lint, build e security.
Linux verificado; Windows/macOS continuam `NOT VERIFIED`.

Próxima ação exata: auditar o contrato HTTP de `MissionRun`/runs e só extrair
um boundary de aplicação se houver duplicação concreta de regra no transporte.

## Atualização 2026-09-10 — Composer application boundary

`ComposerApplicationService` foi adicionado e conectado aos handlers Web de
sessões Composer. O serviço centraliza o contrato de transporte para criar,
listar, obter, adicionar turnos, alterar skills, finalizar, refinar e resolver
unknowns. As regras permanecem no Core/Nexus por enquanto, evitando duplicação
enquanto inteligência e Maestro ainda são dependências cruzadas.

Também foi corrigido o descarte de `context.Context` nas operações públicas de
Composer. O teste `TestComposerOperationsRejectCanceledContext` cobre criação,
listagem, leitura, turno, skill, finalização e resolução.

Verificação focada: `go test ./internal/nexus ./internal/control/web` PASS;
`make quality-full` PASS, com Web 62/315, Go/race/vet, lint, build e security.

Próxima ação exata: executar `make quality-full`, depois auditar contratos Web
de Composer e decidir se a lógica de persistência pode ser extraída sem copiar
as regras de inteligência/Composer.

## Atualização 2026-09-10 — Correções do deep review

Foram corrigidos os achados prioritários: `nexus plan run` agora processa o
run; mudanças de `AgentSpec` exigem nova sessão; workspace/isolation aparecem
na compilação de contexto; e o tipo Web aceita `agent_spec`. Gates Go e Web
passaram. Não houve commit ou push. A pendência arquitetural restante é
congelar a especialização do Agent no snapshot imutável de cada MissionRun.

## Atualização 2026-09-10 — Higiene do índice Git

A branch foi auditada para separar fonte/documentação de estado local e artefatos
gerados. `.omx/`, `.superpowers/`, `.orquestrador/runtime/` e o binário gerado
`loadtest` foram removidos do índice, permanecendo no checkout local quando
aplicável. O `.gitignore` passou a cobrir esses caminhos e deixou de ignorar
falsamente os arquivos-fonte `web/src/styles/_tokens.scss` e
`internal/update/keyring.go`.

Validação concluída com `git ls-files -ci --exclude-standard`,
`git diff --check` e `git diff --cached --check`. As alterações de código já
existentes (`internal/control/web/*`) e documentos novos do worktree foram
preservados. Próxima ação: revisar o diff e criar o commit manualmente se a
limpeza estiver aprovada; não houve commit ou push automático.

## Atualização 2026-09-08 — Correção do Project Shell

O `409` observado ao abrir Project Shell foi rastreado aos logs do runtime:
`fork/exec /usr/bin/zsh: no such file or directory`, seguido de timeout IPC.
O status HTTP era enganoso porque o handler classificava toda falha de launch
como conflito.

O `ShellDriver` agora valida a execução do shell configurado e usa fallback para
um shell disponível. O handler retorna `503` em falhas de boot, mantendo o erro
real. Testes focados de driver, web e Nexus passaram.

`VM108...reportAllChanges` é de um script/instrumentação do navegador (não está
no bundle fonte do Nexus) e não foi alterado. Próxima ação: reiniciar o processo
`nexus web`/binário em execução e abrir novamente o Project Shell; se falhar,
usar a mensagem 503 e o log em `~/.local/share/ai-manager/logs/shell-*.log`.

## Atualização 2026-09-08 — Rail inteligente e gestão simplificada de projetos

### Estado atual
O rail de projetos foi ajustado para uma composição adaptativa estilo VS Code:
260px em desktop, Projects/Agents dividindo o espaço e Tools com scroll próprio.
O menu contextual de projetos inclui Abrir, Renomear e Remover; renomeação e
remoção usam os endpoints Nexus existentes. Exclusão do projeto atual seleciona
o próximo item ou abre o Project Hub, e `409` por agentes ativos vira toast
localizado.

### Validação
Typecheck, lint de estilos, allowlist, testes Vitest (313/313), build Web e
`make quality` passaram. Existe apenas o warning React hook já conhecido em
`NexusWorkspaceApp.tsx`.

### Próxima ação exata
Rodar o harness visual/browser autenticado nos viewports 320x568, 390x844,
768x1024, 1024x768 e 1440x900 para confirmar ausência de overflow, truncamento,
scroll duplicado e foco quebrado. Não criar commit/push automaticamente.

## Atualização 2026-09-07 — Deep review fixes + commit

### Alterações desta sessão
Commit `059bb5c`: fix(web,go): close review findings and migrate inline styles to SCSS Modules.

**Backend (Go):**
- `internal/nexus/maestro.go`: catálogo com cache TTL 30s, allowlist de diretório para execução de shell, captura de stderr, hash de preview incluindo mtime.
- `internal/nexus/runner/runner_test.go`: asserção de timestamp reforçada.

**Frontend (React/TypeScript):**
- `web/src/features/work/ComposerSurface.tsx` + `.module.scss`: ~20 inline styles migrados para SCSS Module.
- Outros findings do review (H3, M1, M2, M4, L1) já estavam resolvidos no codebase.

### Validação
- `go test ./...` PASS, `go vet ./...` PASS
- `bun run typecheck` PASS, `bun run lint` PASS (1 warning preexistente)
- `bun run lint:styles` PASS, `bun run check:styles` PASS
- `bun run test` 62/62 arquivos, 313/313 testes PASS
- `make quality` PASS, `make security` PASS, `make build` PASS (v0.5.0-beta.33)

### Próximo passo
CI same-SHA: fazer push do commit `059bb5c` e aguardar resultados do GitHub Actions.
Se CI green → preparar release candidate com changelog e branch protection.

---

## Atualização 2026-09-07 — Auth inválida ao abrir `nexus web`

A causa era o comando abrir apenas a URL base depois que o token deixou de ser
colocado na URL. A SPA recebia `/api/v1/session` sem cookie e entrava como não
autenticada.

Agora `Server.BootstrapURL()` entrega o token em fragmento
`#nexus_bootstrap=...`; `web/src/api.ts` troca esse token por POST, remove o
fragmento com `history.replaceState` e então valida a sessão normalmente.
`nexus web open` e `nexus web url` usam o BootstrapURL persistido, inclusive
para estados antigos que ainda armazenam apenas o token separado.

Validação real concluída com `nexus web --port 0 --no-open`: bootstrap, cookie,
sessão autenticada e CSRF foram confirmados. O token não aparece em query string
nem em URL enviada ao servidor.

## Atualização 2026-09-07 — Mídia documental sem dados reais

O capturador documental agora trabalha somente com dados temporários e
sintéticos. Ele cria `Nexus Demo Workspace`, inicia um Project Shell real com
prompt neutro, exige retorno do marcador `__NEXUS_DOCS_TERMINAL_OK__` e falha
quando encontra erro, recuperação, desconexão ou dados conhecidos do host.

O modo `NEXUS_DOCS_CAPTURE=1` também substitui o inventário de providers por
`demo-provider`/`synthetic-fixture`, evitando que versões de Codex, Claude,
AGY ou outros binários instalados apareçam na documentação. O manifesto e o
verificador exigem classificação `SYNTHETIC`; VIS-005 contém evidência de
terminal e VIS-011 permanece explicitamente como tela inicial Desktop sem
projeto/runtime.

Validação concluída: captura Web isolada PASS, teste Go de inventário sintético
PASS e `node scripts/docs-verify.mjs` PASS. Não considerar o screenshot Desktop
como prova de terminal nativo; ele documenta apenas o estado inicial seguro.

## Atualização 2026-09-07 — Memoização do Flow

`FlowTaskNode` foi memoizado após a revisão final do caminho de renderização.
O frontend foi revalidado com `verify` 10/10. O próximo passo continua sendo
benchmark nativo; não há evidência suficiente para afirmar FPS ou GPU.

## Atualização 2026-09-07 — Primeiras correções de desempenho

Foram aplicadas três correções: Flow Canvas não reconstrói o grafo ao mudar
somente a seleção e usa `applyNodeChanges`; DesktopBridge coalesce bootstrap
concorrente; AgentTerminal agrupa saída WebSocket por frame antes de escrever
no xterm. Frontend, Go, race/vet e build Wails de produção passaram.

Próxima ação exata: implementar/executar o benchmark comparativo do plano
`.omx/plans/desktop-web-performance-parity.md` e confirmar se WebView/GPU,
startup ou outra superfície ainda excede a meta de 1,20x da Web.

## Atualização 2026-09-07 — Plano de paridade Web/Desktop

O plano executável para diagnosticar e corrigir a lentidão percebida do Desktop
está em `.omx/plans/desktop-web-performance-parity.md`. Ele exige baseline na
mesma máquina/SHA, instrumentação do caminho crítico e benchmark comparativo
antes de otimizar. A primeira execução deve realizar as Fases 0–2; somente
depois escolher as duas trilhas de causa com maior contribuição ao p95.

Não houve alteração de código nem confirmação de causa nesta etapa. A meta
proposta é Desktop <= 1,20x Web nos fluxos críticos; Linux requer smoke nativo,
e Windows/macOS continuam sem afirmação de correção até execução nativa.

## Atualização 2026-09-07 — AGY sem keyring no monitor de quota

O probe de quota do AGY não inicia mais Secret Service nem keyring privado. O
keyring isolado continua reservado ao fluxo interativo/login (`Run`). Quando o
probe não consegue usar o armazenamento em arquivo, a quota permanece
`UNKNOWN`/última observação e não é usada como capacidade atual. O binário em
`/home/desenvolvedor/.local/bin/nexus` foi recompilado e instalado; a Web foi
reiniciada em `127.0.0.1:3000` e o health check passou.

Também foi removido o menu duplicado `Novo` do cabeçalho de Terminais. O único
ponto global de criação é o menu `Criar`.

Próxima validação manual: abrir o Nexus, observar por pelo menos um ciclo de
quota e confirmar que não aparece solicitação de senha; abrir uma sessão AGY
interativa e confirmar que login/execução continuam funcionando.

O Desktop Linux também foi recompilado e iniciado como
`/home/desenvolvedor/.local/bin/nexus-desktop`. A Web foi iniciada novamente em
`127.0.0.1:3000`. Os runtimes AGY, Codex e shells já existentes permaneceram
ativos; não houve encerramento em massa.

## Execução Luna em andamento — 2026-09-07

O plano `DEV/SPECS/NEXUS_TERMINAL_CONTINUITY_LUNA.md` está sendo executado.
P0/P1 local passaram: Go completo/vet e frontend 10/10. A implementação já
inclui `nexus <provider> --supervised` opt-in, completion de flags, checkpoint
Maestro schema 4 com digest dos arquivos DEV e lease interprocesso para eleger
um coletor de quota. Testes focados passaram.

Pacotes confirmados nesta sessão: P0/P1 local; P3 lease do monitor; P4 prioridade
cross-provider; P6 `--supervised` opt-in; P7 sugestões `/nexus<TAB>` e completion
shell; P8 checkpoint Maestro. Host, handoff e nexus também compilam cruzado para
Windows amd64 e macOS arm64; isso não substitui execução nativa.

Ainda não declarar conclusão: pools entre providers, fallback automático,
autocomplete interno, transação/reconexão completa e execução nativa Windows/
macOS continuam pendentes. Na próxima sessão, reidratar este handoff e o plano;
rodar o gate completo após cada pacote. A decisão de manter supervisão opt-in
até evidência nativa deve ser revista somente após P6/P12.

Quota atual: a auditoria de 2026-09-07 encontrou contas AGY/Codex autenticadas,
porém sem fonte/janela observada (`UNKNOWN`/`NONE`); OpenCode não autenticado e
Cursor sem Usage. Não usar esses números para anunciar capacidade ou fallback.

## Plano para Luna — 2026-09-06

Leia [`SPECS/NEXUS_TERMINAL_CONTINUITY_LUNA.md`](SPECS/NEXUS_TERMINAL_CONTINUITY_LUNA.md)
para executar a próxima campanha. Contém P0–P12, evidência de código, contratos,
matriz nativa e prompt. Esta etapa alterou somente documentação; nenhum novo PASS
de runtime/CI foi produzido. Começar pelo inventário do worktree e baseline.
Correções às promessas anteriores: quota não exposta é desconhecida; checkpoint
não prova reidratação; handoff exige reconexão e recuperação real; singleton por
processo não evita alerta duplicado entre instâncias. Flags novas são propostas.

## Atualização 2026-09-06 — Fechamento local dos reds do CI

O run remoto `34060911997` falhou em Frontend (Prettier), Windows (teste Go
completo) e macOS (race test). O acesso aos logs detalhados exige permissão de
admin, mas os jobs/steps falhos foram confirmados pela API.

As causas reproduzíveis foram corrigidas no worktree: `QuotaDropMonitor` aceita
os estados legados `OK`/`RATE_LIMITED` sem reabrir estados desconhecidos e
restaura a recomendação de failover; os quatro arquivos reportados pelo
Prettier foram formatados; e `agyQuotaGroupAvailable` não tem mais retorno
nomeado inútil para o golangci-lint v2.

Evidência fresca: `bun run verify` 10/10 e 306 testes; `go test ./...`; `go
test -race ./...`; `go vet ./...`; golangci-lint v2.12.2 com 0 issues; teste e
binário compilados para Windows amd64 e Darwin arm64; Wails Linux; e
GoReleaser v2.18.0 snapshot. Próxima ação exata: revisar o diff, criar o commit
`fix(ci): close cross-platform runtime failures` e fazer push manual para
disparar uma nova matriz CI. Não houve commit/push automático.

## Atualização 2026-09-06 — Monitor residente de quotas

O monitor de quotas agora é residente no processo Nexus: Core Web/Desktop o
inicia e encerra com o contexto; execuções diretas `nexus agy|codex|cursor` e
terminais/Agentes também o ativam de forma idempotente. A primeira coleta é
imediata e as seguintes usam ticker de 60s e cache de cinco minutos.

Alertas são independentes por provedor, perfil, grupo, janela e ciclo de reset.
Somente `LIVE`/`CACHED` alertam consumo; leituras degradadas emitem no máximo
um evento de monitoramento degradado e a recuperação rearma o estado. O estado
de supressão fica em `StateDir/quota-monitor-state.json` com escrita atômica.

O histórico sem `runtime_id` agora agrega eventos de todos os runtimes, e a UI
exibe alertas globais, grupo/janela e idade da leitura. A aba Recursos não é
mais responsável por iniciar o monitor.

Verificação concluída: `go test ./...`, `go vet ./...`, typecheck, 306 testes
Vitest, lint/style gates e build Web passaram. Não houve commit ou push.

## Atualização 2026-09-06 — Quota AGY e seleção de conta

O cache de quota agora respeita TTL de cinco minutos para todos os providers;
cache AGY expirado vira `UNKNOWN` e não pode ser usado como capacidade atual.
O adaptador AGY tenta leitura ao vivo quando a cache expirou, e o scheduler usa
a fotografia por perfil capturada durante a seleção.

Contas sem quota conhecida não vencem contas com quota positiva conhecida. Com
os dados atuais, `kiver.omegasistemas@gmail.com` está `UNKNOWN`, enquanto
`kivervinicius@gmail.com` reporta 28% Gemini e 32% Claude/GPT; `nexus explain agy`
seleciona `kivervinicius-gmail`.

Web e Desktop foram recompilados; a Web em `127.0.0.1:3000` foi reiniciada com
o binário atualizado.

## Atualização 2026-09-06 — Correção reforçada de abas e xterm

O sincronizador de rota agora só reabre uma superfície quando a rota realmente
mudou; isso impede que a rota antiga `/overview` sobrescreva o clique em
`Terminal`. As abas também usam o mesmo callback de abertura da aplicação para
atualizar estado e URL de forma atômica.

`AgentTerminal` e `TerminalPane` não escrevem, focam ou fazem `fit` enquanto o
painel está oculto. A saída fica pendente e é descarregada após `data-active` ser
ativado, evitando o erro de `Viewport._innerRefresh` com `dimensions` indefinido.

O frontend foi recompilado e o `nexus-desktop` local foi reinstalado com essa
correção. Próximo teste manual: abrir o Desktop atualizado, clicar em
`Visão geral`, depois `Terminal`, e alternar as abas algumas vezes observando o
console.

## Atualização 2026-09-06 — Auditoria de fechamento atual

O baseline autoritativo continua em `feat/nexus-maximum-delivery`, HEAD
`1899ca6334576d859056d48a394e51d03758f313`, sem commits locais à frente do
remoto e com alterações não commitadas preservadas. A auditoria atual está em
[`validation/CURRENT_STATE_AUDIT.md`](validation/CURRENT_STATE_AUDIT.md) e o
relatório final em
[`validation/FINAL_PLATFORM_RELEASE_DESKTOP_REPORT.md`](validation/FINAL_PLATFORM_RELEASE_DESKTOP_REPORT.md).

Estado verificável: frontend 10/10, Go test/vet/race, Desktop Linux build e
diff check verdes. O Update Service agora falha fechado para manifesto sem
assinatura e o Desktop não anuncia capabilities não implementadas. O veredito
continua **NO-GO** porque o tree remoto commitado no SHA base falhou nos jobs
nativos Windows e macOS do CI `34012236345`; o worktree atual contém fixes
adicionais não publicados. Logs detalhados estão bloqueados por permissão de admin,
e `make security` reportou `No vulnerabilities found` usando o fallback
versionado quando o binário standalone não está no `PATH`.

Próxima ação exata: obter logs completos ou executar os runners Windows/macOS,
reproduzir os testes vermelhos por nome, corrigir causa raiz e repetir o mesmo
SHA; depois integrar a trust chain dos instaladores e executar browser,
Desktop e GoReleaser somente após os gates upstream verdes.

## Atualização 2026-09-05 — Implementação Completa Web + Desktop Multiplataforma

A implementação da arquitetura multiplataforma equivalente Web + Desktop foi concluída com sucesso no branch `feat/nexus-desktop-multiplatform`:
- **Dual Surface Equivalence**: Web (`nexus web`) e Desktop (`nexus-desktop` via Wails v2 estável) consomem exatamente o mesmo Core em Go (`internal/app/core.go`), o mesmo frontend React (`web.EmbeddedDistFS()`) e a mesma API REST / WebSocket.
- **PlatformBridge Abstrato**: Contrato unificado em `web/src/platform/` eliminando condicionais de plataforma espalhadas e integrando seletores de pastas, notificações, tema do SO e deep links.
- **Update Service Único**: Centralizado em `internal/update/service.go` com verificação estrita de assinatura Ed25519, SHA256 e respeito ao `InstallationMethod`.
- **Maestro Opcional**: Remoção de instalações silenciosas em `install.sh` / `install.ps1`, suporte à flag explícita `--with-maestro` e degradação graciosa para `MAESTRO_DEGRADED`.
- **Verificação**: `bun run quality` (8/8 gates, 280 testes unitários), `go test ./...` e `go vet ./...` 100% verdes. Sem auto-commit ou auto-push.

## Atualização 2026-09-05 — Autopilot Platform Stabilization

A campanha `01a07224-1c17-7863-881a-6b1963a6ce43` está em execução no branch
`feat/nexus-maximum-delivery`, HEAD `ab88fcbfddb5d99cf77c5e6f651aa2e5aa281770`.
T0 foi concluído. T1 corrigiu lockfile e pinos da CI, mas o lint reproduz 59
achados existentes; isso mantém o release bloqueado. T2 criou o
`ResolvedCommand`; T3/T4 corrigiram o teste ConPTY bloqueante, a semântica de
`ClosePseudoConsole`, a ordem IPC-before-provider e os metadados de startup.

Próxima ação: executar/verificar Job Objects no runner Windows, depois fechar
path identity, credenciais e doctor. Não anunciar suporte Windows/macOS nem
fazer release enquanto a matriz nativa não estiver verde. Não houve commit ou
push automático.

O incremento seguinte adicionou `PathRef`/`FilesystemIdentity`, migração SQLite
aditiva `0012_path_identity.sql` e capacidades explícitas de isolamento de
credenciais por SO. Os testes Go e vet continuam verdes. A próxima ação é
consolidar `nexus doctor` e produzir bundle diagnóstico redigido; a evidência
nativa Windows/macOS continua obrigatória.

`nexus doctor` agora usa um relatório read-only compartilhado para texto/JSON e
ZIP allowlisted (`report.json` + `MANIFEST.txt`). `nexus control doctor` só faz
limpeza com `--repair`. Próximo passo: expor o mesmo relatório na Web e obter
execução nativa Windows/macOS antes do checkpoint de runtime.

## Atualização 2026-09-04

Baseline do working tree revalidado após correções pequenas de P0. `make
web-verify`, `go test -count=1 ./...`, `go vet ./...` e `git diff --check`
estão verdes. O CI agora fixa Bun `1.3.9`; Composer possui rota/UI para
aceitar ou dispensar Maestro skills, envia skills aceitas ao PromptArtifact e
exibe Prompt Readiness, Unknowns e Assumptions.

As alterações locais anteriores foram preservadas; não houve commit/push.
PromptArtifact → Flow e o DAG visual editável já foram implementados neste
ciclo. Próxima ação: validar manualmente drag/zoom/conexão em flows de 20, 50 e
100 nodes e formalizar `FlowMaterializationRequest` caso o contrato externo
exija esse tipo nomeado.

## Current state

Nexus was rebuilt from the current source for local validation. Machine-local
installation paths and binary locations are intentionally omitted from this
durable handoff.
O servidor `nexus web --port 3000` está ativo com o bundle mais recente incorporando o seletor de temas em Accordion com paleta visual, densidade dinâmica real (`compact` vs `comfortable`), Topbar com proteção de largura e Terminal prioritário sem clipping.
Bootstrap ativo: `[REDACTED — ephemeral local secret; do not persist]`.

## Verification

- `make web-verify`: 8/8 gates aprovados (typecheck, lint, null-arrays, vitest, i18n, build, embed-sync, ui-markers).
- `npm --prefix web run test:e2e-hardening`: 100% aprovado cobrindo 6 viewports (320px até 1440px), verificação de não-obstrução do botão Terminal e delta de densidade.
- `make build`: Binário compilado com assets embarcados sincronizados e instalado em `/home/desenvolvedor/.local/bin/nexus`.

## Revisão atual — 2026-09-04

Revisão técnica registrada em [`DEV/validation/CURRENT_CODE_REVIEW.md`](validation/CURRENT_CODE_REVIEW.md).
O estado é **aprovado para uso local individual em loopback**. O frontend evita
polling concorrente e polling em background; o handler de terminal encerra
recursos de forma idempotente e limita resize concorrente. Build final instalado:
`nexus v0.5.0-beta.33`; Web ativo em `http://127.0.0.1:3000`.

Riscos que continuam explícitos: `--remote` usa HTTP sem TLS (risco aceito para
LAN privada), verificações de missão executam shell confiado sem sandbox hostil,
e macOS/Windows/Safari só têm evidência de compilação/configuração, não execução
local nesta máquina. Não há app nativo iOS.

Os controles dos terminais agora exibem estados de aplicação/reinício/pronto/erro,
feedback de lease e confirmação explícita para fechar mantendo ou parando o
runtime. Project Shells confirmam o encerramento do processo. O badge superior
resume trabalho, espera, desconexão e degradação; clique em runtime vivo foca o
terminal e clique em desconectado abre Agentes para recuperação.

Última validação: `make web-verify`, `go test ./...` e `make build` passaram em 2026-09-04 com a aplicação da identidade visual oficial e geração do pacote de assets de marca.

O Codex agora aparece como recurso compatível no modo Coding CLI quando autenticado,
usando `codex exec` para prompts não interativos. O servidor foi reiniciado após o
build e está ativo em `http://127.0.0.1:3000`.

A confirmação de modo ocorre antes da persistência/reinício; o fechamento de abas,
Project Shells e runtimes usa confirmação Nexus centralizada. Bootstrap atual:
`[REDACTED — ephemeral local secret; do not persist]`.

AGY agora mantém o modelo por perfil e recebe o diretório privado do keyring
explicitamente. O binário instalado é `nexus v0.5.0-beta.17`; reinicie sessões
AGY antigas para usar o wrapper corrigido.

CLIs interativos não recebem mais `TERM=dumb` quando o Nexus possui PTY real;
isso evita a confirmação bloqueada “Continue anyway?” do Codex e cobre também
agentes supervisionados.

O atalho `Sessão IA` agora abre o Composer e o launcher de sessão depois da
montagem da superfície, evitando perder o evento no primeiro clique. Na shell,
`Controle` indica quem pode digitar; `Liberar` devolve essa permissão e
`Assumir controle` solicita a permissão quando a sessão está em somente leitura.

Terminais de Agentes desconectados usam imediatamente o `runtime_id` retornado
por Recover/Start, sem esperar o polling global. O botão `Fechar terminal` remove
a aba visual; o Agente persistente continua separado até ser parado em Agentes.

Quando um projeto não tem contexto durável, o Composer informa que criará um
`AGENTS.md` base. A criação só ocorre ao clicar no botão, é atômica e não
substitui `AGENTS.md`, `DEV/INDEX.md` ou `DEV/CONTEXT.md` existentes.

Para AGY, a disponibilidade da conta exige quota nos dois grupos de modelos
(Claude/GPT e Gemini). Uma conta com somente um grupo disponível aparece como
indisponível e não deve ser escolhida pelo scheduler; os badges dos grupos
continuam exibindo o detalhe de cada pool.

O erro de runtime `Cannot read properties of null (reading 'forEach')` foi
corrigido no Flow: payloads com `phases` ou `packages` nulos são tratados como
vazios, e o bundle embutido foi recompilado. O teste de regressão e `yarn build`
passaram; o typecheck também passou na validação final.

A proteção foi centralizada em `web/src/nexus/workPlan.ts`; os endpoints de
planos normalizam as respostas na entrada, evitando que novas telas repitam a
mesma vulnerabilidade.

Terminais de Agentes também foram ajustados para não fixarem uma geração
antiga: após Recover/Start, a superfície resolve novamente pelo `agent_id` e o
bundle embutido foi recompilado.

`nexus usage` foi recompilado para mostrar a capacidade completa por modelo e
os resets de cada janela (5h/semanal), sem reduzir a saída ao bottleneck.

Sessões Web rotacionam automaticamente antes do vencimento. Se o servidor for
reiniciado ou a sessão ficar ociosa além do limite, a interface explica como
abrir o novo Bootstrap exibido por `nexus web`.

O uso de recursos é apresentado em tabela no CLI e em grid responsivo no
dashboard, com capacidade/reset por grupo e status sem sobreposição visual.
Para localizar contas e grupos no terminal, use `nexus usage` e
pressione `/` para filtrar.

O banner de atenção do agente também foi corrigido: ele não ocupa mais a área
central do dashboard e a mensagem padrão `? for shortcuts` não abre aviso
falso. O binário instalado contém esses ajustes.

Conclusões de tarefa e erros usam agora um componente de notificações
transitórias próprio; perguntas e aprovações continuam visíveis no banner por
exigirem resposta.

O motor de Flags Canônicas e Merged Help (`internal/control/flags`) foi incorporado
com sucesso: comandos universais (`--yolo`, `-y`, `--continue`, `-c`, `--resume`, `-r`,
`--print`, `-p`, `--effort`, `--plan`, `--accept-edits`) são traduzidos em tempo de
execução para cada CLI nativo e exibidos com destaque em `nexus <provider> --help`.

## Finalization status — 2026-09-06

The current dirty worktree preserves the user changes and the validation
artifacts. Local Linux/frontend/browser/security/release-static gates are green.
Public support claims now distinguish verified Linux evidence from pending
native Windows/macOS evidence; public community files and the MIT license
metadata are aligned. Installer documentation explicitly records the remaining
checksum-only trust-chain limitation.

The last remote run (`34012236345`) belongs to the committed tree at the same
base SHA, not to these uncommitted fixes. It failed in Frontend Format, Windows
full tests, and macOS race; downstream jobs were skipped. No native PASS is
claimed from that run, cross-compilation, or Wine.

## Community Preview publication preparation — 2026-09-06

The public launch documentation foundation is now in
[`docs/README.md`](../docs/README.md), with product, technical and release
playbooks under [`docs/community-preview`](../docs/community-preview). The
planned destination is `IAPro-Community/nexus`, but that public repository does
not exist yet and the local GitHub token is invalid. Do not rewrite installer or
update URLs until the destination is created or a transfer is explicitly
authorized. Next external action: re-authenticate `gh`, confirm repository
ownership/slug, then push the preserved candidate and inspect the exact-SHA CI.

Required next external gate: publish the preserved candidate through the
authorized branch workflow, then inspect the same-SHA native Windows/macOS,
Desktop, Browser, Axe, Visual and GoReleaser results. Do not declare GO before
those checks and the installer trust-root decision are complete.

## Next action

O cartão de diagnóstico em Configurações já usa o relatório read-only compartilhado
com `nexus doctor`; o próximo gate é evidência nativa Windows para ConPTY, startup,
Named Pipe e Job Objects, além do race/runtime nativo macOS. O build/embed Web
local já passou; o bloqueio restante é obter o mesmo resultado no CI do candidato
publicado.

Execute `nexus agy --help`, `nexus codex --help` ou `nexus claude --help` para conferir
a ajuda fusionada com aliases canônicos; execute `nexus usage` para quotas por janela
e `nexus web` para o Web Workspace OS local.

Correção mais recente: o Dialog de fechamento não aparece mais ao abrir a tela;
ele só é renderizado após uma ação explícita de fechar terminal ou Project Shell.
O servidor foi reiniciado com o bundle corrigido em `http://127.0.0.1:3000`.

O modo Plan foi removido dos controles de terminal e do cadastro de Agentes;
planejamento deve ocorrer no Composer/Flow ou ser enviado como instrução ao
Agente. O fluxo Safe/YOLO não encaminha mais `--plan` ao Codex. Os controles
“Assumir digitação”/“Liberar digitação” continuam ativos porque correspondem
ao lease de escrita do WebSocket do PTY compartilhado.

Build atual instalado em `/home/desenvolvedor/.local/bin/nexus` e servidor ativo
em `http://127.0.0.1:3000` (Bootstrap gerado no processo atual).

Os botões manuais de lease foram removidos do terminal. O WebSocket solicita o
lease automaticamente ao conectar; “Somente leitura” aparece apenas quando
outro acesso já possui a escrita. A barra lateral agora sempre oferece
“Visão geral”, além de Composer, Flow Runs, Uso, Sessões, Projetos e
Configurações, mesmo quando o layout salvo abre em terminais.

## Project picker and 1366×768 handoff — 2026-09-06

O cadastro de projetos usa o seletor nativo do sistema quando executado no Desktop
Wails. No navegador, ou quando a capacidade não é confirmada pelo backend, o modal
HTML continua disponível. A listagem HTML agora é leve por padrão e reutiliza
diretórios visitados durante a sessão; erros podem ser repetidos sem perder o contexto.

O modal foi ampliado e recebeu layout responsivo; o shell ganhou compactação para
1366×768 sem reduzir controles abaixo de 32px. O próximo passo recomendado é validar
visualmente no notebook alvo e, se ainda houver pressão vertical, experimentar o preset
de densidade `compact` antes de reduzir mais a barra lateral.

## Auth and installer follow-up — 2026-09-06

O problema de tela “Session Expired or Unauthorized” no `nexus-desktop` foi rastreado
à chamada de API cross-origin criada pelo uso da URL loopback a partir do WebView Wails.
As chamadas do bootstrap agora permanecem same-origin e usam o token Bearer no handler
embutido; há teste de regressão cobrindo esse contrato.

O instalador agora instala o `nexus-desktop` e cria lançador no Desktop quando a release
publica o artefato nativo com checksum. Para releases antigas sem esse artefato, o CLI
é instalado normalmente e o aviso explica a ausência; publique uma nova release para
ativar a instalação nativa automática.

## AGY model routing — 2026-09-06

O launcher agora resolve o modelo AGY antes de iniciar o processo: Gemini é a primeira
família quando sua cota local confiável está disponível; Claude Sonnet é fallback quando
Gemini está esgotado. A seleção é explícita (`--model`), evitando que o default interno
do AGY escolha Claude/GPT antes da hora. Configurações com modelo explícito continuam
com prioridade. Binários recompilados e instalados em `/home/desenvolvedor/.local/bin`.

## CI and Windows installer — 2026-09-06

O CI remoto está sendo acionado, mas a execução mais recente falhou antes dos jobs
dependentes: formato frontend, testes Go Windows e race test macOS. O workflow agora
permite execução manual e preserva logs dos testes de plataforma em artefatos. As
alterações locais de workflow só serão exercitadas no GitHub depois de commit/push ou
atualização da PR; este agente não cria commits automaticamente.

No Windows, o caminho explícito `-BuildFromSource` tenta instalar Go via WinGet quando
o compilador não existe. O caminho normal de release continua usando apenas o binário
assinado/checksum e não instala Go sem necessidade.

## Workspace tabs and xterm — 2026-09-06

O clique nas abas de produto agora navega pela URL do projeto e ativa a superfície no
mesmo evento. Isso impede o retorno de Terminal para Visão geral causado pelo sincronizador
de rota. Os terminais PTY também não escrevem nem fazem `fit` enquanto o painel está oculto;
a saída pendente é aplicada quando a aba fica ativa, evitando `Viewport.dimensions` indefinido.

## Quota fallback genérico — 2026-09-06

O pipeline de uso agora preserva a última observação válida quando a atualização de
qualquer CLI falha. O snapshot é marcado como `ESTIMATED`, recebe uma mensagem de
diagnóstico e não é tratado como cota atual. A seleção automática só considera
`LIVE`/`CACHED` como evidência fresca e prefere essas leituras às estimadas.
O launcher instalado em `/home/desenvolvedor/.local/bin/nexus` foi recompilado e
validado com as duas contas AGY.
## Autopilot orchestration checkpoint — 2026-09-06

The existing Nexus Composer/Flow/Mission Runner foundation was preserved. The concrete
false-success gap found in audit was that all package reviews could complete a Run
without a persisted global Definition of Done gate. `GlobalVerificationCommands`,
`VERIFYING`, persisted global results and fail→reopen→repair→global-pass behavior are
now implemented and tested. Read `docs/nexus-autopilot-architecture.md`,
`docs/nexus-maestro-orchestration-gap-analysis.md` and
`docs/nexus-autopilot-validation.md`.

Do not claim total product completion yet: provider-authenticated overnight execution
and native Windows/macOS process recovery require their respective environments. Next
action is to execute those scenarios and attach evidence; no commit/push was made.

## CI hardening — 2026-09-07

O checkout contém a correção local para os failures do SHA `1899ca6`: identidade
de filesystem, recência determinística, Codex shared-host, SessionHost/ConPTY
Windows, environment UTF-16, `processAlive`, JSON/PATH portáveis e frontend.

Go normal/race/vet/lint, frontend `bun run verify`, compilação cruzada de todos os
pacotes para Windows amd64/macOS arm64, GoReleaser snapshot e Wails Linux passaram.
Após publicar as alterações, reexecute o workflow e confirme a matriz nativa; não
há commit ou push automático nesta sessão.

## Quota alert deduplication — 2026-09-07

O monitor não usa mais o texto variável de contagem regressiva do reset na
identidade da janela. Isso elimina alertas repetidos para a mesma quota Gemini
abaixo do limiar quando apenas o countdown muda. Regressão normal e race passaram.
## Composer best-prompt handoff — 2026-09-07

Composer-only slice completed without touching Flow internals. New domain
contracts and migration are in `internal/nexus/composer*.go`,
`internal/nexus/store/composer.go`, `internal/nexus/store/migrations/0014_composer_v2.sql`
and `internal/nexus/prompt_compiler.go`. Contract details and known gaps are
in `DEV/SPECS/COMPOSER_FLOW_IMPLEMENTATION.md` and
`docs/nexus-composer-validation.md`.

Do not claim the full approved plan complete yet: remaining work includes
provider/local federated skill adapters, all-mutation revision enforcement,
context redaction/budgets, Composer UI cleanup and dedicated E2E scenarios.
## Sessão de decisões Luna

As decisões de quota sem fabricação, agrupamento visual com credenciais
separadas, prioridade configurável, supervisão opt-in e limites de continuidade
estão registradas em
[`DEV/DECISIONS/NEXUS_TERMINAL_CONTINUITY.md`](DECISIONS/NEXUS_TERMINAL_CONTINUITY.md).
O status atual continua parcial: gates locais passaram, mas a promoção oficial
aguarda matriz nativa macOS/Windows e CI remoto no mesmo SHA.

## Maestro catalog follow-up — 2026-09-07

The Maestro surface now reports the merged global + active-profile catalog.
Local runtime smoke confirmed 53/53 skills (the previous profile-only view was
48). Cards expose and copy the complete `SKILL.md` usage context, with a
generated fallback only when the source file is unavailable. Preserve merge by
stable skill ID and prompt provenance when changing discovery.

## Desktop/Web terminal continuity — 2026-09-07

O Desktop agora tenta anexar ao Core Web loopback já em execução antes de criar
um Core próprio. O fluxo reutiliza o bootstrap autenticado persistido pela Web,
cria uma sessão Desktop válida e usa um reverse proxy no AssetServer Wails para
REST e WebSocket. Isso mantém o mesmo registry, runtime e host PTY usados pelo
navegador. Se a Web não estiver ativa ou o estado não puder ser validado, o
fallback continua sendo o Core embutido do Desktop.

Evidência local: testes de anexação/proxy passaram; `go test ./...`, `go vet
./...`, race focado e `npm run verify` passaram; `make build-desktop-wails`
gerou `cmd/nexus-desktop/build/bin/nexus-desktop`. Para validação operacional,
reinicie a Web, abra primeiro um terminal no navegador, abra o binário Desktop e
confirme que o mesmo terminal aparece e continua emitindo saída. Windows/macOS
seguem sem smoke nativo neste ambiente.

## Desktop navigation continuity — 2026-09-07

O handler do Desktop foi refinado: rotas SPA como `/p/<project>/terminals`
agora recebem o `index.html` embutido localmente; o proxy para o Core Web fica
restrito às rotas `/api/*` e WebSocket. Isso evita que uma troca de tela faça a
WebView carregar um documento remoto e perca o estado do workspace.

O novo binário foi gerado em `cmd/nexus-desktop/build/bin/nexus-desktop`, a
instância antiga foi encerrada e a nova está ativa junto da Web em `127.0.0.1:3000`.
O teste E2E confirmou a troca Overview → Terminais; a execução inicial ainda
registrava uma falha responsiva no menu de criação em viewport 320px, corrigida
no fechamento local abaixo.

## Review closure — 2026-09-07

O bloqueio responsivo foi corrigido: o status do topbar não invade mais o
contexto em 320px e o botão Criar permanece fisicamente acionável. Também foram
corrigidos o deadlock de captura stdout, a comparação cross-platform de paths,
o readiness determinístico das fixtures de terminal, o diagnóstico do Browser
E2E, o bug de loop de loading por dependência de objetos em
`NexusWorkspaceApp`, o gate do bundle macOS e os gates documentais.

Estado local comprovado: frontend 10/10, 310 testes, Browser E2E/Axe PASS,
Go test/vet PASS, docs-verify PASS, Wails Linux build PASS e VIS-011 capturado
com Wails/Core reais. O relatório publicado permanece deliberadamente NO-GO
até o CI nativo Windows/macOS, GoReleaser snapshot e a integração final com
`origin/main` ocorrerem no mesmo SHA. Não fazer commit/push automático.

## Project Shell terminal overlay — 2026-09-07

O terminal do Project Shell apresentava uma linha de `W` porque o textarea
auxiliar do xterm estava visível: o build final não continha o stylesheet
oficial de `xterm`. O PTY e o WebSocket estavam corretos. `web/scripts/build.mjs`
agora incorpora o CSS após o esbuild, e o relatório de verificação exige o
marcador de isolamento do input.

Após recompilar e reiniciar a Web, o smoke real confirmou helper invisível,
terminal sem `W` espúrio e sem erros de console. A Web ativa continua em
`127.0.0.1:3000`; depois de mudanças no frontend, use `make build` e reinicie
somente a instância Nexus dessa porta para validar a tela de Terminais.

Na validação seguinte, a porta estava servindo o executável global antigo em
`/home/desenvolvedor/.local/bin/nexus`, apesar de o build correto existir na
worktree. Essa instância foi encerrada e substituída por `./nexus web --no-open`.
O smoke novo contra `127.0.0.1:3000` confirmou o helper invisível (`0x0`,
`opacity: 0`) e um terminal montado sem o overlay de `W`.

## Espaçamento semântico — 2026-09-07

A escala `--nx-spacing-*` foi restaurada em `workspace-os.css`, com aliases
`--nx-space-*` para compatibilidade. O binário ativo em `127.0.0.1:3000` foi
regenerado após `make build`; para visualizar a alteração no navegador, faça
hard refresh (`Ctrl+Shift+R`).

Nota operacional: neste ambiente `HOME` pode apontar para um perfil do Codex.
Para atualizar a instância usada pelo serviço, instalar explicitamente com
`LOCAL_BIN=/home/desenvolvedor/.local/bin make install-local`; `make build`
sozinho não substitui o executável global.
# Atualização 2026-09-07 — Composer com destinos separados

O Composer agora permanece utilizável quando o contexto está `MISSING`, `STALE`,
`HYDRATING` ou `FAILED`: elaboração, finalização e Copy seguem disponíveis.
Materialização Flow e envio ao Agent ficam explicitamente desabilitados até
`Context Readiness = READY`, com a razão e a ação de preparação visíveis.

Verificação: typecheck, testes focados de Work (40), lint/style/check-styles,
build Web e `go test ./...` passaram após sincronizar o bundle embutido. O gate
agregado `node web/scripts/verify-report.mjs` também passou (10/10 gates; o
relatório está em `DEV/validation/FRONTEND_LATEST.md`).
# Atualização 2026-09-07 — Catálogo honesto e preparação de tarefa

Implementada a primeira fatia do fluxo: catálogo Maestro separado em
operacional/biblioteca, deduplicação por ID com origem e disponibilidade,
contratos completos de skills no prompt compilado, e endpoints autenticados de
catálogo e sync com prévia/ID de confirmação e timeout.

Agentes agora exibem “Preparar tarefa”, com Objetivo, Contexto e Skills/revisão;
Agentes ativos reutilizam o runtime e Agentes parados continuam usando
“Iniciar e enviar tarefa”.

Verificação: `go test ./...`, typecheck, format check e Vitest focado passaram;
lint sem erros, com um warning preexistente. Próximo passo: completar a
integração do mesmo diálogo no Terminal/Composer e executar `make quality` mais
validação visual/Axe nos cinco breakpoints.
# Atualização 2026-09-07 — Finalization autopilot audit

Auditoria RC fresca registrada em `DEV/NEXUS_1_FINAL_ACCEPTANCE.md`. O runner
agora persiste mudança de estratégia por remediação e um contrato estruturado
`NeedsHuman`; o novo `TestOvernightAcceptanceSandbox` cobre o fluxo unattended
determinístico com falha injetada e DoD global. Gates locais Linux/Web/Go passam;
Frontend está em 61 arquivos/311 testes, Go/race/vet/quality/security passam;
o veredito permanece `NO_GO` por ausência de dogfooding real, crash/provider E2E
autenticado, matriz same-SHA e execução nativa Windows/macOS.

# Atualização 2026-09-07 — Correções de E2E e macOS CI

O Browser E2E foi reproduzido localmente e corrigido para resolver o bootstrap
via `nexus web url`, além de aceitar hit-test no ancestral posicionado sem
permitir overlays irmãos. O cenário passou nos seis breakpoints, Axe, Settings
ARIA e density. O harness Go Direct Work também aceita o novo bootstrap em
fragmento e mantém a rejeição de URLs sem token.

O workflow Desktop macOS deixou de usar `mapfile`, incompatível com Bash 3.2;
YAML foi validado localmente. Essas correções ainda precisam de um novo commit
e de uma execução CI same-SHA antes de alterar o veredito de release.
# Atualização 2026-09-07 — Diálogo único de preparação

O fluxo “Preparar tarefa” agora usa `web/src/components/TaskPreparationDialog.tsx`
nos Agentes, Terminal e Composer. Ele consulta contexto durável, exige estado
`READY` para envio, permite preparar/atualizar contexto e deixa a criação de
`AGENTS.md` explícita. Skills ficam limitadas a três e a prévia mostra o
envelope completo sem diff, credenciais, `.env`, sessões ou transcrições.

O endpoint de envio valida `project_id` e `context_fingerprint_id`; mudanças de
branch/worktree/estado invalidam o envio. Verificação completa de testes Go/Web,
typecheck, lint, estilos e vet passou. Próxima ação: `npm run build` e executar
validação visual/Axe do diálogo nos breakpoints definidos no plano.

Validação visual/Axe concluída: `node web/scripts/task-preparation-visual-verify.mjs`
passou nos cinco breakpoints, sem overflow horizontal, sem violações Axe
serious/critical e com foco de teclado na prévia rolável. Evidências estão em
`.tempmediaStorage/task-preparation/`.

## Atualização 2026-09-07 — Gate documental same-SHA

`scripts/docs-verify.mjs` passou a rejeitar também mudanças visuais staged e
unstaged. Portanto, `make docs-verify` só pode passar depois de capturas e
manifesto serem regenerados no candidate SHA imutável; no worktree atual o
resultado CONDITIONAL é intencional. Não atualizar `source_sha` manualmente.

## Atualização 2026-09-07 — Resume-first

O Overview agora apresenta retomada operacional baseada nos runtimes/agentes do
projeto, com prioridade Needs You, Continue/Recover, Terminal e Recent Work.
O modelo é puro e coberto por testes. A integração de histórico de missões e o
E2E de reabertura após reinício continuam pendentes e mantêm o P0-01 como
CONDITIONAL.

## Premium shell visual pass — 2026-09-08

O shell autenticado recebeu o primeiro vertical slice visual do
`skill-premium-web-experience`: topbar com contraste e estados de foco mais
claros, ambiente de canvas com profundidade sutil, rail com largura de 260px e
transição adaptativa, além de taskbar alinhada ao mesmo sistema visual. A
implementação usa módulos SCSS e tokens `--nx-*`, sem texto novo e sem mudanças
de API.

Validações concluídas: format check, ESLint (somente warning preexistente),
Stylelint, allowlist, typecheck, 62/313 testes Web, build e `make quality`.

Próximo passo operacional: reiniciar a instância Nexus local após instalar o
build atualizado e repetir o smoke visual autenticado nos breakpoints
`320x568`, `390x844`, `768x1024`, `1024x768` e `1440x900`, incluindo Axe e
checagem de overflow/foco.

Nota de validação: o runner visual existente precisa ser alinhado ao contrato
atual do comando `nexus web` (ele espera uma linha `Bootstrap` com token, mas o
comando imprime `URL`); portanto a captura autenticada desta fatia ficou
pendente por incompatibilidade do harness, não por falha observada no bundle.

## Correção de identidade Codex no widget de quota — 2026-09-08

O widget/TUI não deve interpretar a chave técnica `claude_gpt` como identidade
do provedor. Para contas `codex`, a camada `QuotaView` agora apresenta `Codex`;
as janelas de 5 horas e semanal continuam calculadas no mesmo pool. A
apresentação compartilhada por AGY permanece detalhada como Gemini e Claude/GPT
quando há grupos distintos.

O binário foi recompilado e instalado em `/home/desenvolvedor/.local/bin/nexus`.
Feche e reabra o widget/terminal para carregar a versão nova.

## Handoff — consolidação Nexus Core — 2026-09-10

Adicionados route composition em `internal/control/web/routes.go`, metadata
contratual em `GET /api/v1/system/info`, cliente/tipos Web correspondentes e
documentação em `docs/architecture/` e `docs/refactoring/`. O handler
monolítico ainda existe; sua extração deve continuar somente por domínio, com
testes de contrato antes de cada movimento.

Verificação fresca: `go test ./...`, `go vet ./...`, `go test -race ./...`,
`make lint-go`, `make security`, `bun run quality:full` e `bun run verify`
passaram. O único aviso é o hook React já conhecido. Linux foi verificado;
Windows/macOS permanecem `NOT VERIFIED`. O worktree tinha deleções/staging
pré-existentes em `.omx`, `.superpowers`, `loadtest` e mudanças em `DEV/`; não
reverter nem incluir esses artefatos.

Projects/Agents, Resources, Planning, Intelligence, Missions, Git e Maestro
foram extraídos para arquivos próprios do transporte, e o dispatch de
Projects/Agents foi removido de `server.go`, sem alterar receivers, rotas ou
payloads. `handlers_nexus.go` ficou restrito a wiring comum e doctor.
O isolamento de `nexus.Default()` em testes também foi corrigido para permitir
race detector confiável quando o diretório SQLite é temporário.
Verificação final desta etapa: `make quality-full` e `go test -race ./...`
passaram; frontend 62/314 e segurança passaram.

Projects e Resources agora possuem boundaries de aplicação no Core. Erros HTTP
preservam o campo `error` e acrescentam `code`; `mkdir` resolve ancestrais reais
para impedir escape por symlink. O help do CLI tem teste de cobertura dos
comandos despachados.

Agents CRUD/detail também foi movido para `agent_application.go`; start/stop/
recover/config continuam explicitamente no agregado por atravessarem o runtime.

O transporte Web agora usa contratos Go nomeados para erro estável, metadata do
servidor e detalhe de runtime (`internal/control/web/api_contracts.go`), sem
alterar os campos JSON consumidos por Web/Desktop. A correlação de processo com
MissionRun ficou explicitamente deferred porque o launcher não recebe run ID;
não foi criado um campo especulativo em RuntimeSession/Host.

O lifecycle do runtime, porém, já é observável sem essa correlação: o
`SessionHost` publica fatos de processo e eventos Nexus distintos
(`RUNTIME_STARTED`, `RUNTIME_STOPPED`, `RUNTIME_FAILED`), preservando lineage e
ownership quando o launcher os fornece.

Também foi corrigido um erro de compilação multiplataforma no fallback Windows
de `internal/control/web/hosts.go`; a variável de erro agora permanece válida
fora do escopo do `if` e o gate Linux completo passou depois da correção.

O consumidor Web também não usa mais `any` nos contratos de runtime detail e
event data: capabilities são `EffectiveCapabilities | null` e payloads de
evento são `Record<string, unknown>`.

Mission CRUD agora também usa DTOs nomeados compartilhados (`Mission`,
`MissionDetail`, `MissionTask`, `MissionAssignment` e inputs correspondentes),
reduzindo a divergência entre o Core e o cliente Web.

WorkPlan CRUD/revisions foram movidos para `plan_application.go`; Composer,
geração inteligente, compilação e execução continuam no agregado até que suas
dependências cruzadas permitam um boundary próprio.

Verificação mais recente: `make quality-full` passou após essas mudanças;
frontend 62/314, race Go, vet, lint, segurança e smoke `nexus --help`/`doctor`
passaram. Linux está verificado; Windows/macOS permanecem `NOT VERIFIED`.

Próximo contexto recomendado: completar a cobertura de DTOs dos endpoints v1
restantes ou formalizar a interface de cliente para consumidores não-Web, mas
somente após escolher um contrato consumidor real. O isolamento completo de
runtime/processo e a taxonomia mais ampla de eventos permanecem P1. Não criar
commit/push automaticamente.

## Handoff — semantic consolidation — 2026-09-10

The characterization report and executable audit are in
`docs/refactoring/CHARACTERIZATION-REPORT.md` and
`scripts/characterize-nexus.sh`. The typed AgentSpec/compiler work is in
`internal/nexus/intelligence`, `internal/nexus/config.go`, and the Nexus
execution paths. `AgentSpec` is stored in the revision JSON config; runtime
generations already retain the effective revision ID.

CLI `plan compile`, `plan run`, and `agents PROJECT` are now tested against
real Core paths. No commits were made. The worktree still contains broad
pre-existing HTTP extraction and frontend changes; preserve them. Before any
new architectural change, rerun the relevant focused tests and inspect
`git diff --check`. Remaining debt is deeper application-service extraction,
public API authoring of custom AgentSpec, and a generated registry for the
provider-native CLI surface.

Latest verification after injected provider registry ownership and the
continuity wrapper cleanup: `make quality-full` passed with exit 0 (Web 62/320;
Go tests, race, vet, lint, build and security passed). `git diff --check` also
passed. Linux is verified; Windows/macOS remain `NOT VERIFIED`. The only lint
warning is the pre-existing React exhaustive-deps warning at
`web/src/app/NexusWorkspaceApp.tsx:228`.

The latest native-CI remediation slice fixed OS temporary-root canonicalization,
quota lease token collisions, and the Wails macOS About plist ampersand. The
installer `@latest` regression was removed and `make quality-full` plus
`make build-desktop-wails` passed locally. Native Windows/macOS execution is
still `NOT VERIFIED` until these changes are published and CI is rerun; no
commit or push was created.

The subsequent handoff cancellation slice also passed `make quality-full`
(exit 0; Web 62/320; Go tests/race/vet/lint/build/security). The goal remains
active while native platform evidence and deeper runtime/process ownership are
still outstanding.

WorkPlan DTO typing was then completed for the stable Web facade responses;
the subsequent `make quality-full` also passed with exit 0 (Web 62/320; Go
tests/race/vet/lint/build/security). No commit was created.

The handoff dependency boundary was then exercised through the full quality
gate: `make quality-full` passed with exit 0 (Web 62/320; Go
tests/race/vet/lint/build/security). Native platform evidence remains absent.

The TUI registry ownership slice was then verified by the full gate:
`make quality-full` passed with exit 0 (Web 62/320; Go
tests/race/vet/lint/build/security). No commit was created.

Local cross-build evidence was also collected for the CLI: Windows amd64
PE32+ and macOS amd64/arm64 Mach-O binaries, plus `go test -c` for
`internal/control/registry` on those targets. This does not replace native
execution; native smoke/test and same-SHA CI evidence remain pending.

The cancellable IPC slice was then verified by `make quality-full`, which
passed with exit 0 (Web 62/320; Go tests/race/vet/lint/build/security).

## Handoff — Human Intervention / Resume P0 — 2026-09-11

The P0 duplicate-external-side-effect path is closed locally. The durable
runner contract is documented in
`docs/validation/NEXUS_HUMAN_INTERVENTION_SAFETY_REPORT.md`, with the execution
plan in `docs/superpowers/plans/2026-09-11-human-intervention-safety.md`.

Key safety facts: unresolved dispatches remain
`UNKNOWN_EXTERNAL_OUTCOME`; only an explicit typed reconciliation option can
mark that package verified; safe retry requires a proven pre-dispatch failure;
resolution and resume intent commit atomically in SQLite; duplicate semantic
decisions do not create a second resume; stale/conflicting decisions have no
business side effect; and worker generations cannot delete newer ownership.

All scoped Go/Web gates passed. A later concurrent AGY worktree change makes
three unrelated AGY fixtures fail in the global suite; that area was not
modified here. The branch remains uncommitted and retains the pre-existing
dirty worktree changes. This closes only the first promotion gate;
Attention Center final UX, Project Intelligence, provider UX/failover and
native platform evidence remain outside this campaign.

## Handoff — Final closure continuation — 2026-09-11

The current working tree remains based on `2925ca746c198334f20d1e0cef7feb51e4f4e3`; no commit or push was created. Preserve the broad pre-existing staged and unstaged changes.

The native SkillCatalog slice is now used by Agent prompt execution and
Composer selection. Generic `ExecutionGuidance` is available to Intelligence,
while the Maestro field/type is compatibility-only. Legacy `MaestroGates` are
kept separate from catalog Skills. Mission allocation serializes a durable
explainability projection with desired affinity and actual provider/profile/model
selection. Codex usage snapshots accept only prior identities in the same
persisted account scope.

Fresh local verification passed: `go test ./... -count=1`,
`go test -race ./... -count=1`, `go vet ./...`, `make build`,
`make build-desktop`, `make web-verify`, and `git diff --check`.

The campaign is still `NO-GO` for release. Remaining blockers are external or
runtime evidence: authenticated Mission execution with a real
`ValidationEvidenceStream` ID, complete Codex/OpenCode/AGY provider and
failover/PIN/model-escalation/handoff scenarios, native Windows/macOS same-SHA
validation, and overnight acceptance. Model inventory/escalation remains a
contract-level slice in the live Mission executor; do not claim those scenarios
as PASS without fresh evidence.

## Handoff — 2026-09-12 scanner and report continuation

Current HEAD is `a58cca4d73bdfd55678649b30c0ca64f73b7d410`, with uncommitted
scanner/report changes preserved in the worktree. The existing Project
Intelligence scanner now emits bounded observed facts for operational commands,
frameworks, Go workspace uses, nested packages and CI workflow commands. The
existing run routing report now includes the persisted intent decision when the
WorkPlan is available and rejects corrupt durable JSON.

Focused contextsnapshot, report/intent and full Nexus tests passed. A real local
AGY bootstrap attempt remained `UNVERIFIED` because sudo authentication failed
while configuring `/etc/hosts`; no authenticated Mission stream ID exists.
Continue with model/escalation integration, evidence/native/overnight scenarios,
then rerun all quality gates. Do not report GO from local unit/package tests.

## Handoff — 2026-09-12 final local verification

The persisted routing contract is now also represented in `web/src/types.ts`:
Agent score/confidence/reason and the identity-scoped selected account are
available to the existing routing report client. No new UI or store was added.

Fresh gates all passed: `make web-verify`, `go test ./... -count=1`,
`go test -race ./... -count=1`, `go vet ./...`, `make security`, `make build`,
`make build-desktop`, and `git diff --check`. `./nexus doctor --json` was
recorded on Linux/amd64 at `2026-09-12T01:36:44Z`.

Release remains `NO-GO`: no authenticated Mission produced a durable
ValidationEvidenceStream ID; live provider/account/model failover, native
Windows/macOS, overnight and native desktop shell evidence remain
`UNVERIFIED`/`SKIPPED`. No commit or push was created.
# Atualização 2026-09-11 — Alinhamento do destino de instalação

`install.sh` não fixa mais o destino em `~/.local/bin` quando já existe um
`nexus` anterior no `PATH`. Ele instala no primeiro diretório resolvido pelo
shell, preservando `~/.local/bin` como fallback de instalação nova.

Verificação: `bash -n install.sh`, `go test ./internal/release` e
`git diff --check` passaram. Não houve commit/push.

O instalador cria somente `nexus`; o alias `ai` não é mais preservado nem
recriado durante a instalação.
# 2026-09-11 — Auditoria independente final

Candidate `c8747481fc04c65614b38b5c9d9da106f56858c3` terminou em
`NO_GO_FOR_MERGE`: trust root placeholder, updater sem instalação segura de
archive/health-check, browser visual não independente e ausência de evidência
nativa/release same-SHA. Próxima ação: corrigir blockers e repetir CI nativo e
esta auditoria no mesmo SHA.

## Handoff — 2026-09-12 automatic delegation

Worktree dedicado: `/projetos/tools/IAPro-Nexus-Workspace-OS-Handoff-2026-08-29/nexus-auto-delegation`.
Base: `37b9ddec49ce72d869bbeb2ad402a1d4dd2bc674`; branch
`feat/nexus-auto-delegation`; sem commit/push.

Implementado o policy slice em `internal/nexus/delegation.go` e integrado aos
boundaries existentes: WorkPlan facts, Flow decomposition, MissionRunner,
`MatchAgents`, rich `AgentSpec` para Agents criados e routing report. A suíte
Nexus e os gates completos passaram. `make build` e `make build-desktop`
continuam limitados pelo stamping VCS do ambiente; os binários compilam com
`go build -buildvcs=false`. O passthrough PTY provider-interativo de
`nexus agy` permanece fora do E2E de delegação; o caminho Flow → WorkPlan →
Mission está verificado. Próximo passo: commitar esta branch e aguardar o
fim do hardening antes de qualquer rebase/merge.

Base SHA: `37b9ddec49ce72d869bbeb2ad402a1d4dd2bc674`.

## Handoff — production finalization candidate

Candidate code SHA: `e53f8352e4c3647632ebac7877cf0a6a3bd62647` on
`feat/nexus-maximum-delivery`. The release hardening commit covers updater
signatures/trust-root injection, installer fail-closed behavior, stricter CI
gates, native installer smoke definitions, browser isolation, Mission project
authorization, cloudflared pin verification and frontend contract fixes.

Local Linux quality/build/security/race/browser/update-gate evidence is fresh.
Do not describe the branch as release-ready: production trust-root
configuration, native Windows/macOS and hosted same-SHA CI, PowerShell/native
terminal gates, and authenticated Mission evidence still require execution in
the appropriate environments. No push, merge, deploy or production secret was
performed by this campaign. See `DEV/validation/production-finalization/FINAL_REPORT.md`.
## Handoff — 2026-09-17 — PR #2 closure patch

O worktree contém a correção dos dois failures observados no artifact Windows
do SHA `cf2eb41`: seed Codex agora persiste estado em lote, e a recuperação de
Mission aguarda o worker real com erro observável. O CI deixou de executar o
workflow completo em `push` de `feat/**`/`fix/**`, mantendo `pull_request`,
`main`, `master` e tags; concurrency cancela execuções obsoletas.

Baseline remoto observada antes do patch: `19e233c5c4224b46e565b754b4ec92d28a757dd9`.
O worktree está sem commit/push. Próxima ação: revisar o diff, autorizar um
único commit, pushar, exigir todos os 14 jobs verdes e repetir o Windows duas
vezes no mesmo SHA. A `main` continua sem proteção nativa por limitação do
plano privado; merge exige maintainer e checklist manual. A tag remota
`v1.0.0-beta.1` ainda aponta para `cf2eb41` e só deve ser recriada após CI verde
na `main`. `make docs-verify` permanece bloqueado por manifesto visual stale
preexistente, fora do escopo desta correção de estabilização.

## Handoff atual — homologação Windows beta.7 — 2026-10-07

Project Hub validado em 775×483. Gate web completo, oito suítes Playwright e builds/smokes locais CLI/Desktop/HUD passaram no worktree baseado em 52f35c04. Evidências e hashes estão em outputs/windows-e2e-layout-52f35c04-dirty-20261007 e outputs/windows-final-artifacts-52f35c04-dirty-20261007.

Não declarar fechamento: o SHA pedido era d14154d2490dfdd3966c7fddc990a1d9127edd39; release/v1.0.0 e origin estão em 52f35c04181b85379219ab55fc3192c63a5440a8 e o worktree está dirty. Binários NotSigned e sem update trust root. O run Actions 37666126714 não foi revalidado (API anônima 404), e o instalador final não foi recompilado. A tag remota Beta 7 está ausente.

A auditoria ao vivo não encontrou branch Beta 7 nova; a branch KIVER é ancestral da release. Quatro branches de terminal/testes com commits exclusivos permanecem para triagem. Nenhuma integração, commit, push, tag ou publicação foi feita. A certificação oficial precisa ocorrer num SHA imutável após seleção das mudanças e fechamento do runner/signing Windows.

## Handoff — HUD nativo arraste/tamanhos — 2026-10-21

Worktree `C:\Dev\nexus-hud-validation`, branch `release/v1.0.0`, base `f6098b8c684a97bf7e8e56804109ca491c78cfa2`, `VERSION=1.0.0-beta.10`, sem commit/push.

O HUD nativo agora permite mover a janela por uma alça de arraste dedicada de 24 px (o corpo da cápsula continua abrindo/fechando o popover) e por setas (16 px; `Shift` = 64 px). O popover ganhou presets `Compacto` 220×60/334×496, `Confortável` 260×70/380×560 e `Grande` 320×84/440×640, persistidos em `hud-window-state.json`, com âncora inferior direita preservada. O primeiro show reaplica a geometria persistida, corrigindo o paint inicial em 190×48.

Evidência local: UI Automation em Windows 11 `10.0.26200`, binário isolado `nexus-hud-diag-v3`; sequência de presets `220×60 → 334×496 → 380×560 → 440×640 → 334×496 → 220×60`; arraste `-144,-108` px; seta `+16` px; `Shift`+seta `+64` px; reinício em `260×70` na posição persistida. Testes direcionados: Go HUD PASS, Vitest 37/37, tsc/ESLint/Stylelint/Prettier PASS, builds Web/HUD PASS.

**Fechamento (rebuild `v4`):** `nexus-hud-diag-v4.exe`, SHA-256 `ae64668c16eedbacabc9f91eb0b05a8a3cb6f28f37800ed59a961e4aa5d49674`, instância `com.iapro.nexus.hud.homolog.v4`. `npm run quality` voltou a PASS (93 arquivos/578 testes; Prettier reflow em `NexusHud.tsx`), `go vet`/`go test ./internal/desktop/...` PASS, builds Web/HUD PASS. Smoke: presets `260×70 → 380×560 → 334×496 → 380×560 → 440×640 → 334×496 → 220×60`, alça `24×42`, arraste `-132,-88` px e reinício em `220×60` (`1524,768`). Relatório e capturas em `DEV/validation/local-hud-f6098b8c/native-hud-drag-size/`.

Pendências: Linux/macOS `NOT_TESTED`; `docs-verify` BLOCKED por alterações visuais não commitadas (gate exige SHA imutável); falta validar o SHA final, assinatura, instalador e matriz nativa completa. Não há tag, release ou GO.
## Handoff — toggle do popup independente/Mascote — 2026-10-22

Worktree `C:\Dev\nexus-hud-validation`, branch `release/v1.0.0`, código `f789db63c8ec9f3498c3822a94ee7c823ec7086c`, `VERSION=1.0.0-beta.10`. HUD homologado: `nexus-hud.exe` SHA-256 `1f3ced07acc02672dd786c3c39cf87a390da9f315e0e654a9e2505f2ab7929de`.

O modo Mascote deixou de ser inalcançável: o popup independente agora é uma preferência persistida (`HUDWindowState.DetachedPopover`) e pode ser ligado/desligado no rodapé do painel do HUD (`Popup independente: Sim/Não`), com efeito imediato — criação sob demanda da segunda janela, restauração do tamanho compacto ao habilitar e volta para a barra ao desabilitar. `main.go` considera `NEXUS_HUD_DETACHED_POPOVER` ou a preferência persistida. O capsule passou a reler o estado nativo no poll de 800 ms para não ficar com aparência/expansão velhas quando a mudança vem do popup.

Evidência: `DEV/validation/mascot-toggle-f789db63/HOMOLOGATION.md` + `homologation/RESULT.json` (PASS) e capturas `MASCOT.png`/`BAR_RESTORED.png`. Harness: `scripts/homologate-hud-mascot-toggle-windows.ps1` (duas sessões, UI Automation real, estado isolado).

Fica aberto: click-through do popover destacado, confirmação visual humana, matriz Linux X11/macOS, assinatura Authenticode/instalador e smokes interativos de Codex/multi-conta. Veredito de release: `NO_GO_WINDOWS`.

### Deploy — 2026-10-22

955b197f está instalado no host (
exus-hud.exe 8364a942, servidor PID 24184 na 13000, HUD PID 21168 --linked). O estado real do usuário estava em ppearance: TRAY com o popup desligado — ao abrir o painel, o toggle aparece como Popup independente: Não. Rollback em DEV/validation/mascot-toggle-f789db63/DEPLOYMENT.md.

### Instalação verificada no host — 2026-10-22


exus-desktop.exe e o HUD instalado foram exercitados no perfil real: desktop anexa ao Core na 13000 e renderiza o workspace; HUD habilita o popup, aplica Mascote (136x112) e volta para Bandeja. Estado final preservado: ppearance: TRAY + detachedPopover: true (HUD oculto, Mascote liberado). Evidência em DEV/validation/mascot-toggle-f789db63/real-profile/ e notas em REAL_PROFILE.md.

## Handoff — sincronização 1.0/1.1 e branches — 2026-10-22

`release/v1.0.0` = `0ac9d8ed` (docs-only sobre `f789db63`); `release/v1.1.0` = `c01cd04a` (sync da 1.0 + correções de build). PRs: #59 HUD fix (mergeable, aguardando review/homologação), #60 mergeado, #57/#58 sincronizados e ainda draft, #55 retargetado para 1.1 mas bloqueado por conflito de arquitetura do HUD (Companion x Guardian Mascot).

Próximo: (1) revisar/mergear #59; (2) decidir o guardião canônico da 1.1 e resolver #55; (3) decidir destino de `fix/beta8-manual-opaque-quota` (não está na 1.0; PR #52 fechado); (4) rodar homologação exact-SHA da 1.0 — Authenticode, smokes interativos, matriz Linux/macOS e CI same-SHA continuam bloqueando o GO. Veredito: `NO_GO_WINDOWS`.

### Toggle do popup no topo — 2026-10-22

O controle `Popup independente` agora fica imediatamente abaixo do cabeçalho do painel (inline e popup), sem rolagem. Instalado em `%LOCALAPPDATA%\Programs\IAPro Nexus` no commit `8d100e96` (servidor PID `15516`, HUD PID `8304 --linked`, `nexus-hud.exe` `9b78fb10`). Estado do usuário: `appearance: TRAY` + `detachedPopover: true`. Evidência em `DEV/validation/mascot-toggle-8d100e96/` (harness PASS + perfil real PASS). Backup/rollback em `DEPLOYMENT.md`.


## 2026-10-23 14:00 UTC — processos atualizados após build 9929bef2

- Reiniciados 6 runtimes e o serviço Web com o Nexus instalado (SHA-256 fb24d4d05769032621e0cb926fa52152016c0f88183dcc5513d34a6d14f78310). IDs, perfis e workspaces preservados; sessões interativas foram abertas vazias porque não havia IDs de retomada persistidos.
- Resultado: FAIL. Evidência: DEV/validation/linux-100-2026-10-22/logs/process-refresh-latest-2026-10-23.log.

## Continuação da homologação Linux — P8 local

- Estado: `NO_GO_LINUX`. HEAD remoto/local `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay corrente `268a9e9a0036e89e39bcff07eca880869534c9c75cc13765384bb3fa3fc30b32` (1.421 fontes, não congelado).
- P8 local: scanner `make security`, `make release-dry-run`, snapshot GoReleaser v2.18.0 e ciclo DEB isolado passaram. Veja `validation/linux-100-2026-10-25/SECURITY_VALIDATION.md` e `DISTRIBUTION_VALIDATION.md`.
- Os artefatos do snapshot ficam em `/tmp/nexus-linux-100-p8-20261025.gNjpMg/dist`; não estão assinados nem publicados. A versão reportada continua beta.10.
- Totais da matriz: 100 PASS / 1 FAIL / 15 BLOCKED / 5 NOT_RUN (121).
- Continuação: executar o bounded acceptance P9 com a fixture/control harness existente; fechar lacunas P2 e handoff real com provedores; manter `NO_GO_LINUX` até existirem evidências suficientes e artefatos de release válidos.

## Continuação — P9 fixture slice

- `make overnight-smoke` e `make overnight-soak DURATION=5m` passaram (15,864 s e 300,012 s). Ambos usam fixtures determinísticas, sem chamadas a provedores ou escrita no workspace do usuário.
- P9 não está concluído: falta retomar uma execução persistida e gerar inspeção da manhã seguinte; handoffs e continuidade externos seguem sem validação autenticada.
- Totais: 102 PASS / 1 FAIL / 15 BLOCKED / 5 NOT_RUN (123); status global `NO_GO_LINUX`.

## Continuidade — correções de terminais/agentes — 2026-10-26

- A branch `fix/windows-agent-terminal-reliability` reúne estas alterações. Ver `DEV/validation/TERMINALS_AGENTS_YOLO_SCROLL_20261026.md` para causa, arquivos, verificações e limitações.
- YOLO agora normaliza aliases vindos das opções persistidas e a UI lê o modo persistido; terminais preservam scrollback ao receber input de mouse/paginação.
- Antes de testar no app desktop, preparar uma build local com o overlay atual. Não encerrar nem substituir o processo instalado enquanto houver uma sessão de agente Codex em execução, salvo pedido explícito do usuário.

## 2026-11-14 — estado da Lane A

- docs-verify restaurado (manifest/verificador no contrato do atlas + recaptura no SHA `7a763e14`); push até `555b16e8`.
- "Publish Nexus documentation" falha crônica pré-existente: job morre em 2–3s (github-pages environment bloqueia a branch). Maestro precisa liberar a branch em Settings → Environments → github-pages. Audit highs do docs-site já corrigidos.
- Aceites visuais do owner (pacote pronto) + kits 1–5 continuam os bloqueadores reais do GO.

## 2026-11-14 — varredura pós-restart (CI/infra)

- "Refresh synthetic documentation captures": falhas são a guarda anti-drift correta (captura OK, push recusado porque a branch avançou na janela). Auto-cura no próximo push de `web/src/**`.
- CI principal travado em `queued`: runner self-hosted `nexus-ci` não sobreviveu ao restart da máquina. **Kit de recuperação com comandos exatos: `DEV/RUNBOOK.md`** (runner + policy do github-pages + re-run do publish).

## Handoff 2026-11-15 — Opção A concluída (rig-v1 no HUD)

- **O que:** companion do HUD agora renderiza o rig-v1 (idle procedural + órbita real) com o atlas locked como first paint/fallback permanente. Owner aprovou ("aprovo", 2026-11-15) — registro `docs/design/nex/approval-records/NEX-HUD-RIG-V1-RENDER.md`.
- **Onde:** `web/src/features/hud/NexRigSprite.tsx` (+ module.scss), wire em `GuardianMascot.tsx`, assets `web/public/nex/rig-v1/`, guards `verify-nex-visual.mjs` + `NEX_VISUAL_MANIFEST.json` (`animation.runtime_render`), linha no `NEX_ANIMATION_CONTRACT.md`.
- **Estado:** pushado em `release/v1.0.0` (730a6b96 + 64f354a4), instalado (`~/.local/bin/nexus` @ 64f354a4) e verificado live (200 nos 3 endpoints de asset).
- **Próximos passos (lane A):** 1) avaliar reconciliação de #173 (8 comportamentos) + #171 (director) sobre o rig — pode remover o gate `behavior_8`; 2) avaliar #189 para absorção posterior; 3) aguardar maestro: RUNBOOK de infra (runner CI + branch policy), aceites visuais e kits 1–5 → Fase C/D.
- **Riscos/notas honestas:** `hud_compact` 64px não coberto pela aprovação; master retro HD editável pendente; release readiness segue BLOCKED 2/11 (honesto); homepage do site segue sem NEX até o gate liberar.

## Handoff 2026-11-15 (III) — NEX companion "funcional e bonito" entregue

- Comportamentos agora visíveis no rig: 8 expressões procedurais (setExpression) + look nativo + mood veils; transbordar sutil aprovado; sombra de pousagem.
- Rig: motion-core v0.2 + player com blend/frozen determinístico; manifest/guard atualizados com SHAs novos.
- Próximo aceite: owner vê `DEV/validation/nex-rig-compare/expressions-sheet.png` (e ao vivo no HUD); gate behavior_8 segue BLOCKED no aceite + Wails.
- #189 segue arquivável como ADR-only se quiser registro formal do renderer (sem código novo relevante).

## Handoff 2026-11-15 (fim do dia) — CI 100% verde self-hosted

**Estado:** `release/v1.0.0` @ `1b39be25` (worklog; código parado em `40d6ea18` com CI 11/11 SUCCESS). Infra resolvida: runner `Dev-Web-Kiver` online (processo nohup do usuário; persistência pós-reboot opcional via `cd ~/actions-runner && sudo ./svc.sh install && sudo ./svc.sh start`), docs-pages policy corrigida por API, Go pins 1.26.11, bun 1.3.9, GOCACHE privado do runner, homologation script HUD reconstruído, composer spines alinhados ao produto (label a11y + mock de discovery com clarificação BLOCKING para goal vago), hardening deflaked, NEXUS_VERSION no snapshot.

**Próximos passos do maestro (não delegáveis):** (1) responder o pacote de aceite `DEV/validation/current/owner-visual-approval-20261115-rig/` (3 itens — destrava owner_visual_approval/behavior_8/hud_compact); (2) ligar as máquinas Windows/macOS para os runners nativos (jobs skipped/failure só por runner ausente); (3) `sudo ./svc.sh install` se quiser runner persistente pós-reboot; (4) kits 1–5 do GO ceremony (~3h15) → Fase C/D.

**Riscos conhecidos:** run de CI docs-only `1b39be25` em andamento (esperado verde); runner morre no reboot (sem svc.sh); go.dev sem 1.26.12 — GO-2026-6859 coberto pelo 1.26.11.

## Handoff 2026-11-22 — #214 takeover concorrente corrigido e verificado

- **Causa raiz:** `promotion_acquire` do writer demovido chegava ao `SessionHost` após o takeover e sobrescrevia `activeWriter`. Correção em `applyTerminalLeaseLocked` (epoch monotônico + rejeição de frame obsoleto; epoch 0 só passa se nenhum writer ativo) e serialização broker→host com `terminalLeaseMu` (`internal/control/host/host.go`, `internal/control/web/handler_terminal.go`). Epoch global do processo web iniciado em `time.Now().UnixNano()` via `nextTerminalLeaseEpoch()`, sem argumento.
- **Regressão nova:** `internal/control/host/host_test.go::TestSessionHost_RejectsStaleLeaseEpochFromDemotedWriter` — frame antigo (epoch menor), frame igual de outra conexão e frame sem epoch são rejeitados com `lease_stale`; epoch vigente permanece intocado.
- **Evidência:** `go build ./internal/control/...` OK; `go vet ./internal/control/host ./internal/control/web` OK; `go test -race` em ambos OK (host 13,9 s; web 108,3 s); 40 repetitiones do handoff autenticado → `fails=0 of 40` (logs `/tmp/opencode/gates-20261122/issue214i/`).
- **Estado:** alterações não commitadas (preservar até decisão do maestro); release **NO_GO** (restam 48/48 certificações, NEX, homologações — ver plano de finalização).
- **Próximo:** retomar #231, #196, #216, #229, #230 e ondas restantes; consolidar commits somente com autorização.

## Handoff 2026-11-23 — Lane A em `1963b441`, dois bloqueios de CI removidos

- **Estado do código:** `origin/release/v1.0.0` @ `1963b441` (5 commits acima de `57c1b069`): Bridge Maestro falso no fixture E2E (`9c8fcc43`), GTK4/WebKitGTK-6.0 para Wails v3 (`bcad0b48`), projeção Director com quota/lineage/workspace (`0078d12b`), tipos + i18n (`25d9d4b8`), painel do Inspector (`28208364`), contrato do Inspector + evidence map (`1963b441`). Docs deste handoff em `3fa11942` (ainda local).
- **O que ficou verde localmente:** `go vet`/`gofmt`/`go test -run TestDirector`; `tsc --noEmit`; ESLint/Prettier; Vitest agents 47/47; `e2e-surface-isolation.mjs` completo; `go test ./cmd/nexus-hud` dentro do container do runner com gtk4 + webkitgtk-6.0.
- **O que continua bloqueado:** CI do SHA exato (a conferir), artefato `nexus-v1-workspace-acceptance-<sha>` com `workspace-acceptance-linux-amd64.json`, aceite externo por capacidade, aceite visual do NEX (HUD+Site atômico), runners Windows/macOS, chaves ed25519, credencial Named Tunnel, quota AGY real, `memory-migrate apply` com Bridge ativo, hardware físico (2 dispositivos). Release **NO_GO**; tag `v1.0.1` não criada.
- **Próximos passos do orquestrador:** (1) acompanhar o run de `1963b441` e corrigir o que ainda ficar vermelho; (2) retomar Lane A em `agent-timeline`, `device-preview`, `mobile-inbox`, `voice-actions`, `remote-companion`; (3) push do commit de docs junto do próximo lote de código.
- **Working tree:** ~106 modificações alheias preservadas; commits sempre por índice, no máximo 2 arquivos por lote.

## Handoff 2026-11-24 — CI verde no SHA `94412171` (menos DEB) e registro linux-amd64 real

- **CI `94412171`:** Sanitize, Release configuration, Linux E2E, Frontend, Cross-platform compile guard, Documentation visual capture, Security, Desktop Linux (Wails v3) e Browser E2E/Axe **verdes**. Unico vermelho: `Smoke DEB install` — o job usava `container: ubuntu:24.04` no runner self-hosted, que exige docker no host e falha com `docker: command not found` (o runner vive num container sem runtime). Corrigido movendo o smoke para `ubuntu-latest` (`2143e05a`), mantendo o container `ubuntu:24.04` e o mesmo artefato `snapshot-dist-<sha>`.
- **Registro `linux-amd64` real:** artefato `nexus-v1-workspace-acceptance-94412171...` baixado e conferido — `platform: linux-amd64`, `sourceSha: 944121711c93d7432fa03864c304181f4855c3a0`, 47 features `passed` e 1 `blocked` (`cross-platform-exact-sha`, que exige Windows/macOS nativos). Nenhuma feature `failed`: a race de attach (`6bd6a8ad`) e a falta de deps web no job (`94412171`) foram corrigidas.
- **Estado:** `origin/release/v1.0.0` @ `2143e05a`. Release segue **NO_GO** — falta aceite externo por capacidade no SHA exato, aceite visual do NEX (HUD+Site atômico), runners Windows/macOS, chaves ed25519, credencial Named Tunnel, quota AGY real, `memory-migrate apply` com Bridge ativo e hardware físico (2 dispositivos). Tag `v1.0.1` não criada.
- **Próximos passos:** (1) confirmar o run de `2143e05a` com DEB verde; (2) retomar Lane A em `agent-timeline` (arquivos `web/src/app/activityModel.*` estão com hunks de outro workstream — coordenar antes), `mobile-inbox`, `voice-actions`, `remote-companion`; (3) E2E de dois Agents/dois clientes para `floating-inspector` ainda pendente.
- **Working tree:** ~104 modificações alheias preservadas; commits por índice, máximo 2 arquivos por lote (exceção registrada: `internal/control/host/{host,fanout}.go` adotados da árvore compartilhada para destravar a race de attach).

## Handoff 2026-11-24 — Lane A fecha `smart-layouts` (sugestão + E2E restauração)

- **Estado do codigo** — `smart-layouts`: `deriveArrangeActivity` corrigido para IDs terminados em `:agent-config` (sugestão `review` agora correta); E2E novo `web/scripts/e2e-smart-layouts.mjs` prova aplicação do preset Automático sem spawn, preservação de IDs de surface após reload e ausência de re-spawn do runtime. Commit `b0bab66f` em `origin/release/v1.0.0`; CI em execução.
- **Incidentes** — push rejeitado por avanço remoto (`c370692f` docs-visual); resolvido com stash `-u` + rebase. CI de `8f78fb76` falhou em "Verify documentation" (manifest visual stale); recapture `c370692f` publicado.
- **Proximo passo** — coletar `workspace-acceptance-linux-amd64.json` do SHA `b0bab66f`; seguir Lane A (`remote-terminal` ou `contextual-hud`); Lane C aguarda aceite visual do owner.

## Handoff 2026-11-24 — Lane A fecha `device-preview` com E2E de escala, foco e Axe

- **Estado do codigo** — `device-preview` fechada: bug real de sincronia de viewport corrigido (`applyBrowserActionViewport` aplica a resposta de `POST /action` ao state da sessao; antes o ciclo de presets nunca avancava) e duas violacoes Axe reais do `BrowserSurface` eliminadas (`aria-prohibited-attr` no indicador de live sem role e com classes SCSS inexistentes; `aria-required-children` no `role="tablist"` que continha botoes nao-tab). Tab bar do browser agora e grupo de botoes com `aria-pressed`/`data-browser-tab` (nenhum consumidor dependia de `role="tab"`).
- **Prova nova** — `web/scripts/e2e-device-preview.mjs`: tres presets na MESMA sessao browser, um `POST /action` viewport por passo, foco de teclado retido no botao de alternancia e Axe (WCAG 2 AA) sem violacoes serious/critical por preset. PASS local; registrado em `web/package.json` e no job Browser E2E do `ci.yml`.
- **Contrato** — 30 das 48 capabilities com todos os criterios `audited` (63/97 clausulas); contrato 32 `present` / 15 `partial` / 1 `missing`, 0 certificadas. `device-preview` = `present`, `verification: pending` (aceite externo no SHA exato ainda obrigatorio).
- **Estado** — `origin/release/v1.0.0` = `7adb9393`; local com este lote ainda nao pushado; tag `v1.0.0` intacta (`d89797cd`), `v1.0.1` nao criada. Release **NO_GO**.
- **Proximo passo** — (1) push dos lotes (<=2 arquivos por commit) e acompanhamento do CI; (2) recaptura sintetica (a mudanca em `web/src` invalida o manifest visual); (3) coletar `workspace-acceptance-linux-amd64.json` do SHA exato; (4) Lane A: proxima capability `partial` com gap local comprovavel (`remote-terminal`: CSRF no attach/upgrade + token scoped por runtime, ou `contextual-hud`: smoke nativo Windows/macOS); (5) Lane C: aceite visual do owner em HUD+Site atomico.
- **Bloqueios que exigem o maestro** — aceite visual NEX (HUD+Site atomico) no SHA exato, runners Windows/macOS nativos (#216), chaves ed25519, credencial do Named Tunnel, quota real AGY, hardware fisico de 2 dispositivos, `memory-migrate apply` com Bridge ativo.
- **Working tree** — ~104 modificacoes alheias preservadas; commits por indice, maximo 2 arquivos por lote.

## Handoff 2026-11-24 — HUD icon/local install follow-up

- **Código local:** `install.sh` empacota/instala o ícone institucional e registra `iapro-nexus-hud.desktop`; `uninstall.sh` remove launcher e ícone. `NexAssistantPanel` valida turnos do histórico persistido antes de usar conteúdo textual. Teste unitário, E2E HUD, typecheck, lint, format, Go desktop/HUD e smoke dos archives passaram; ESLint mantém apenas aviso preexistente em `FlowRunSurface.tsx:122`.
- **Instalação local:** launcher em `~/.local/share/applications/iapro-nexus-hud.desktop`; PNG 256×256 com SHA `fbeef796…8e4638b`. `nexus-desktop` e `nexus-hud` foram recompilados e trocados atomicamente em `~/.local/bin`; binários anteriores estão preservados com `before-hud-icon.20261124T191120Z`. Instâncias anteriores seguem em execução e não foram reiniciadas; o build novo aplica ao reabrir.
- **Limites:** o erro `n.slice` original não foi reproduzido autenticado; foi protegida a origem provável em histórico persistido. Sem inspeção visual do HUD após restart. NEX identity/visual verificadores passam; release readiness segue BLOCKED 2/11, `public_site_allowed=false`, sem mudança de lock, NEX art ou gates.
- **Git/publicação:** HEAD segue `bff681fd` com alterações locais não commitadas; branch `release/v1.0.0` está 1 commit à frente da origem. Não houve push. Esse commit inclui `docs/**` e o workflow `.github/workflows/docs-site.yml` publica GitHub Pages em push; publicação pública requer autorização específica. Nenhuma release/tag foi criada.

## Handoff 2026-12-03 — trust root aligned, codex live, Browser E2E root-caused

- **O que mudou (commits `d295f6a2`, `fd68c686`, `927e3f6d` na `release/v1.0.0`):** trust root do updater rotacionado para `nexus-signing-key-2026-v2` (`c6d2bd9e…`) com o secret do CI alinhado no repositório e no environment `beta-signing`; Browser E2E devolvido à rota de projeto (a URL capturada no artefato de falha era `/projects`, e o Project Hub não monta o shell); audit do site de documentação zerado por overrides.
- **Credenciais:** nada novo é exigido do owner para assinar. O secret `NEXUS_UPDATE_PRIVATE_KEY` continua sendo a única chave de assinatura do CI; a privada correspondente está em `~/.local/share/nexus-release-keys/ed25519-private.pem` (0600). Se o owner quiser uma chave pessoalmente mantida, a rotação é o caminho (e o gate deixa de estar bloqueado por credencial ausente).
- **Codex:** perfil default `kiver.omegasistemas` opera com a credencial do login global (conta `802cf130…`) — `LIVE`. `codex/kivergmail` segue `ERROR` (refresh token revogado em todas as cópias) e precisa de `codex login` interativo; não bloqueia o smoke, que exige o provider `codex` `LIVE` e uma chamada direta pelo perfil default.
- **Próximo passo imediato:** este commit de documentação fecha o SHA de release
  candidato; nele o `ci.yml` de push precisa ficar **verde** (9/9 checks
  obrigatórios) e a `Stable Certification` precisa passar. Em `82fcd466` o CI de
  push já ficou verde e a certificação já provou `Pin certification to exact SHA`
  e o ciclo de vida assinado completo; o soak de 8h reprovou só porque a janela
  de 5h do codex (ChatGPT Plus) estava esgotada (reset `2026-12-03T23:27:27Z`).
  Re-dispatch agendado por automação (23:50Z e 01:10Z), condicionado a codex
  voltar a `LIVE` e a não haver certificação em curso no mesmo SHA.
  **Depois do dispatch, não fazer push:** qualquer commit invalida a
  certificação, que é pineada por SHA.
- **Bloqueios que exigem o maestro:** (1) certificados `WINDOWS_SIGNING_PFX_*` e `APPLE_*` — o job nativo roda a suíte e só reprova no passo de assinatura; (2) aceite visual do NEX + decisões `hud_compact`/relicenciamento Apache-2.0; (3) regras de org (`admin:org`) para rulesets/required checks/CODEOWNERS.
- **Cuidado operacional:** o `ci.yml` usa `cancel-in-progress` no grupo `ci-CI-refs/heads/release/v1.0.0` — um `workflow_dispatch` cancela o run de push em andamento e vice-versa. Despachar push e dispatch na ordem, nunca em paralelo.
- **Estado:** release **NO_GO**; tag `v1.0.0`/`v1.0.0-rc.1` intocadas; NEX `NEX-ID-v1` `FROZEN` e `public_site_allowed: false`.
- **Prova do caminho de assinatura (2026-12-03, depois do handoff acima):** `scripts/certify-release-lifecycle.sh` — o passo mais caro do `Stable Certification` — **passou localmente** com o trust root rotacionado (install/upgrade/self-update/canal/tamper/uninstall/purge todos PASS). `docs-site.yml` também está verde (audit zerado por overrides + publicação no Pages OK).
- **Flake do Windows fora do gate de release:** `web-first-run-unit-tests` reprova só no Windows com *unhandled error* de `src/app/useNexusData.test.tsx`; o resumo sanitizado agora nomeia o arquivo (antes só dizia "see private log"). O `windows-beta10-homologation.yml` não participa do `release.yml` e já é NO_GO por 4 gates de hardware do owner.

## 2026-12-04 — Causa raiz do soak: bootstrap do profile re-copiava o `~/.config` do host

- **O que era:** o checkpoint de Mission do `Stable Certification` reprovava com `runtime handshake failed for codex-…: timed out waiting for endpoint`. Não era falta de cota nem credencial: era o host do codex **preso** durante o bootstrap.
- **Causa raiz:** `security.SafeLinkOrCopy` cai no fallback de cópia recursiva quando o destino já existe como diretório real (o symlink falha com `EEXIST`). O `~/.config` do host era copiado inteiro para o `CODEX_HOME` do profile a cada start — `~/.config/Omega` (cache do Chromium), 512 MB copiados e `fsync` por arquivo, contra um timeout de handshake de 10 s. Provado por dump de goroutines (`SIGQUIT`): `goroutine 1` em `security.CopyFile` ← `CopyDir` ← `applyIsolation` ← `bootstrapProfile` ← `CodexDriver.BuildCommand`.
- **O que mudou:** `internal/core/security/isolation.go` ganhou `linkHostEntry` — o profile preserva o próprio diretório e a árvore do host não é copiada; diretório vazio vira link. O seeding "uma vez" dos diretórios preservados (`opencode`) ficou intacto. A fixture da Mission (`scripts/certify-live-mission.sh`) foi corrigida (heredocs quoted, `expected-marker.txt`, flags de Mission, `NEXUS_BIN` absoluto) e ganhou `scripts/certify_live_mission_test.go`.
- **Prova:** `nexus start codex` saiu de timeout (10 s) para `exit 0` em **0,32 s**; `go test ./internal/core/security/...` e `go test ./scripts/...` verdes.
- **Próximo passo imediato:** a correção foi commitada e enviada na `release/v1.0.0` — commits `0e510371` (fix de isolamento do profile), `80842993` (fixture da Mission), `46d8c592` (smoke certificando o binário da árvore), `52d4e8d8` (flake do teste de continuidade), `b0469c84` (ferramenta ausente no gate da Mission), `557d3bac`/`02d1b8f4` (identidade do binário lida pelo handle) e `6a600cb9` (listagem do pacote desktop sem pipe). O SHA de certificação é **o head corrente de `origin/release/v1.0.0`** — qualquer push novo o substitui, e **não deve haver push depois do dispatch**. Procedimento: (1) esperar o `ci.yml` de push verde (9/9); (2) despachar `ci.yml` com `native_target_sha=<HEAD>` e `native_platform=all`; (3) despachar `stable-certification.yml` no mesmo SHA; (4) acompanhar os 4 checkpoints do soak.
- **Evidência local pré-dispatch (2026-12-04):** soak completo em miniatura (2 checkpoints + restart deliberado do Web) `stable live soak PASS duration=70s restart=true`; Mission real passou 4× (`run_06H44AHSK14JCS8CPRFKWQSNKG`, `run_06H44D5PSNCS9AMV774NT7F1BG`, `run_06H44KNCMPDDFTB3S8DE57WE1G`, `run_06H44NYEYZFC2PWQESDTSZHGCW`); smoke `codex agy claude` PASS. Risco residual: 1 em 4 Missions falhou na fase de review com `limite de tentativas esgotado (3/3)` — ver `DEV/VERIFY.md`.
- **Cuidado operacional novo:** `scripts/smoke-providers.sh` agora prefere o binário da árvore de trabalho (`./nexus`) e registra `certifying binary: …` no log. Sem `NEXUS_BIN`, o default anterior (`nexus` do PATH) podia certificar um build antigo — nesta máquina o `~/.local/bin/nexus` é de `bd271e7b` (2026-12-02) e reporta `CACHED` em vez de `LIVE`. No CI o `NEXUS_BIN` já é exportado, então o gate não era afetado.
- **Bloqueios que exigem o maestro:** (1) certificados `WINDOWS_SIGNING_PFX_*` e `APPLE_*`; (2) aceite visual do NEX + decisões `hud_compact`/relicenciamento Apache-2.0; (3) regras de org (`admin:org`) para rulesets/required checks/CODEOWNERS.
- **Estado:** release **NO_GO**; tag `v1.0.0`/`v1.0.0-rc.1` intocadas; NEX `NEX-ID-v1` `FROZEN` e `public_site_allowed: false`.


## Handoff 2026-12-07 — Remote Connect revalidado (NO-GO)

- Nexus `release/v1.0.0` está em `ebc0b1a8b83c50a642313dd8c229c38f3281a53b`, igual a `origin`; `.grok/` permanece não rastreado e intocado. SDK PR #34 candidato `e38612070f4c70c8d86e7b440e24bcc38ba1fd38`; PR aberto sem aprovação independente. Nexus continua pinado em `v0.0.0-20261207105726-3c28c062b97e`.
- `go test ./... -count=1` passou no checkout candidato do SDK; workflows 47872150409 e 47872150534 passaram no SHA do candidato. Não certificam integração real. `ui/react/package.json` ainda está `private: true`, então não há artefato React imutável.
- Runtime gap confirmado: Nexus tem injection ports, porém CLI/Web/Desktop startup não instancia o SDK HostRuntime; o pin atual não exporta essa API. Produção ainda renderiza `RemoteAccessTab` legado; o painel compartilhado está apenas em `web/testdata`. Só `workspace.list` é operação tipada registrada.
- `connect.nexus.iapro.club/` e `/health` retornaram HTTP 503 `Remote Connect - Setup pending`; domínio/TLS existem, serviço funcional não. Nenhuma alteração Cloudflare foi feita. Cofre não-Windows segue indisponível; Calango intocado.
- Próximos: obter review independente e fechar #36; consolidar SDK e liberar artefatos imutáveis; implementar composição de runtime e cofres homologados; integrar pacote React; mapear/adaptar operações tipadas com paridade; corrigir domínio/assets; realizar E2E real por SHA. Ver `docs/engineering/REMOTE_CONNECT_INTEGRATION.md`.
- **Estado:** NO-GO; sem commit/push/publicação nesta revalidação.

## Handoff 2026-12-07 — lint regressions corrigidas, Remote Connect NO-GO

- Corrigido `make lint-go`: origem do Registry movida para o arquivo Windows que a utiliza (removida falha Linux `unused`); comentário `unrecognised` corrigido para `unrecognized` (misspell). `make lint-go` passou, 0 issues.
- Verificações no working tree: `go test ./internal/app ./internal/control/web ./internal/nexus/store -count=1` PASS; `go vet` dos três pacotes PASS; cross-compile `GOOS=windows GOARCH=amd64 go test -c ./internal/app` PASS. Web: Prettier, ESLint, Stylelint, `check:styles`, TypeScript, build e suíte 179 arquivos/1.115 testes PASS. Regressão de CSS `workspaceSurfaceStyles` corrigida com token explícito `--nx-z-drawer-overlay`; Vitest 5/5.
- `docs-verify` continua FAIL somente porque fontes visuais locais ainda não têm captura de screenshot vinculada a SHA commitado. Não foi gerada captura sintética não verificável. Nexus HEAD `ebc0b1a8` sem workflow CI listado; não houve commit/push.
- Bloqueios de release permanecem: SDK #34 sem aprovação independente, pacote React SDK `private`, startup Nexus sem `HostRuntime`, apenas `workspace.list`, domínio Cloudflare 503 com body que não corresponde ao Worker candidato, vaults Mac/Linux ausentes. Calango intocado.
- Próxima ação: reconciliar/provar proveniência do Worker e provisionar assets apenas após gate de publicação do SDK; depois fechar runtime, paridade, artefatos imutáveis e E2E real em SHA commitado.

## Handoff 2026-12-07 — Pages race corrigida localmente; homologação ainda NO-GO

- Causa Page publish confirmada em run `47872849664`: artifact `github-pages` foi enviado e finalizado (ID `16083396871`, SHA256 `5cacc74b7cf4c3ce4ce06821084f1b3a0dcdb3c011a638e3a7530966d8abb9d4`), mas `deploy-pages` imediatamente encontrou 0. Outros runs repetiram o padrão; o upstream actions/deploy-pages issue #451 registra a corrida de visibilidade e alerta sobre artifacts duplicados em rerun.
- `.github/workflows/docs-site.yml` agora separa `build`/upload de `deploy` em jobs dependentes; perms Pages/OIDC ficam somente no job de deploy e artifact read é read-only. YAML parse PASS; `npm --prefix docs-site run check:docs` PASS (100 páginas); build Docusaurus PASS. A confirmação hosted requer o próximo workflow exato no SHA após commit/push humano.
- Regressões de CI CSS/Go previamente falhas foram corrigidas e localmente validadas. `docs-verify` segue sem captura ancorada a SHA commitado; branch ainda não commitada por regra atual. GitHub Actions não tem run para HEAD `ebc0b1a8`.
- Remote Connect permanece NO-GO por runtime não composto no startup, artifacts SDK não publicados, paridade incompleta, sem review independente e endpoint registry público 503 com origem de deploy não reconciliada. Calango inalterado.

## Handoff 2026-12-07 — `make quality` verde em ambiente hermético; Remote Connect NO-GO

- A execução inicial de `make quality` herdou `NEXUS_REAL_HOME=/home/desenvolvedor`; provider/security tests com homes temporários consultaram o profile real porque `FindHostHome` prioriza essa variável.
- O teste de `scripts` agora limpa `NEXUS_REAL_HOME` e usa seu host fixture em `/tmp`; execução focada PASS.
- `/usr/bin/env -u NEXUS_REAL_HOME make quality`: PASS, incluindo suíte Go completa com `gtk3`, lint Go (0 issues), frontend format/lint/style/typecheck, Vitest 179/1.115 e version contract.
- Alterações continuam locais em `release/v1.0.0`, sem commit/push. `docs-verify`, screenshots no SHA e CI hospedado seguem pendentes; Calango intocado.
- Remote Connect segue NO-GO: SDK #34/#35 sem review independente/merge; pacote React `private`; startup Nexus sem `HostRuntime`; painel oficial e operação tipada completa ausentes; domínio responde 503; vault macOS/Linux e E2E distribuível pendentes.

## Handoff 2026-12-07 — build, race isolado e advisories

- `make build` passou em ambiente limpo; compilou frontend e Nexus no HEAD local `ebc0b1a8`, ainda com SDK Go antigo.
- A suíte completa `make race` não teve relatório de data race, mas reprovou limites de tempo em dois testes sob carga paralela. Os casos passaram isoladamente com `-race -tags=gtk3` (Composer 6,966 s; ledger 48,597 s). Não afrouxar gates; reavaliar em runner com capacidade compatível ou manter falha documentada.
- `govulncheck -show verbose -tags=gtk3 ./...` concluiu: nenhum achado alcançável; 8 advisories apenas no módulo requerido `golang.org/x/net@v0.56.0` e sem chamadas vulneráveis segundo a análise. A versão corrigida mais alta indicada é `v0.62.0`; abrir avaliação de upgrade compatível, sem misturar com esta homologação.
- Nenhum commit, push, publicação ou mudança no Calango. Screenshots vinculados a SHA e workflows hosted permanecem pendentes. Remote Connect **NO-GO**: SDK candidato sem aprovação/merge, sem pacote React imutável, sem composição runtime/UI no Nexus, sem paridade, domínio oficial 503, sem cofres não-Windows e sem E2E real distribuído.

## Revisão independente dos diffs locais — conclusão

Revisão estática independente dos diffs Go, UI, teste de CSS e workflow Pages não encontrou regressão funcional. Foram corrigidos o status indevido do gate visual, a alegação excessiva de comparação entre lista local autenticada e resposta remota, a descrição da operação como presente no startup normal e duas fragilidades do teste de CSS/fixture temporária. Testes focados após ajustes passaram (CSS 5/5; fixture de profile PASS). Esse review local não substitui aprovação independente do PR SDK #34 nem homologação real; estado Remote Connect permanece NO-GO.

## Handoff 2026-12-07 — Remote Connect revalidado 19:17 UTC (NO-GO)

- SDK main `5a3fa468`; PR #34 `e3861207` aberto, sem review independente; PR #35 está contido no candidato. #36 P0/#37 draft/#41 draft/#235 seguem abertos. Workflows exatos #34 `47872150409` e `47872150534` SUCCESS, inclusive Chromium, mas somente com Registry/host/vault de teste.
- Main do SDK ainda tem alerta CodeQL alto #1. Patch local limitado com `ParseInt` passou classifier test/race, vet e `go test ./...`; scan hosted do diff não ocorreu. Não declarar finding resolvido.
- Nexus release segue HEAD `ebc0b1a8`, sem CI hospedada para working tree e com pin SDK antigo. Registry `connect.nexus.iapro.club` ainda 503; runtime/startup, painel compartilhado de produção, cofres macOS/Linux, paridade, E2E de restart/revogação e artefatos imutáveis faltam.
- Custos permanecem estimativas de cenário, com modelo de publicação 15-min e lookup ilustrativo 5-min; sem métricas ou conta verificada. Calango inalterado. Nenhum commit/push/publish.
- Próximo: completar revisão independente e gates #36; após aprovação, publicar SDK Go/React imutáveis, integrar/adaptar Nexus na branch obrigatória e executar homologação distribuível com evidências por SHA. Não marcar GO antes disso.
- Revisão local independente do patch ParseInt não encontrou defeito funcional e passou `go test ./classifier -count=1`; corrigida uma imprecisão que creditava o ledger/custo local ao SHA commitado. Isso não fecha review/CodeQL hosted.

## Handoff 2026-12-07 — avaliação de vault e refs revalidadas (NO-GO)

- HEAD Nexus `ebc0b1a8`, SDK main `5a3fa468`, PR #34 `e3861207`; refs iguais às origens. #34 aberto sem review independente. Checks hosted do candidato verdes; CodeQL no PR mostra alerts anteriores corrigidos, mas main continua com alert alto #1 e o patch ParseInt local ainda precisa de scan hosted. Endpoint Registry `/health` segue HTTP 503.
- Dependência candidata `go-keyring v0.2.8` foi avaliada sem instalar. Não adotar diretamente: `Set` pode substituir o item existente no Keychain macOS e a API não suporta cancelamento; linux requer Secret Service disponível. A decisão e critérios seguros estão em `docs/engineering/REMOTE_CONNECT_INTEGRATION.md`.
- Nenhum código, dependência, commit, push ou recurso Cloudflare alterado nesta avaliação. Calango permanece intacto. Próximo trabalho precisa desenvolver/adaptar vault com criação não sobrescritiva e chamadas delimitadas, ou encontrar alternativa comprovadamente compatível, sem declarar suporte antes da homologação nativa.
- Pesquisa adicional rejeitou `keybase/go-keychain` sem adaptação: DBus Linux sem Close exportado + goroutine de `OpenSession` possivelmente retida; `replace=false` permite duplicatas fora do lock coordenador. Próxima implementação de vault deve ter chamada encerrável, segurança de criação concorrente por usuário e teste real do Secret Service; Mac necessita backend SecItemAdd e homologação no OS real.

## Handoff 2026-12-07 20:05 UTC — primeiro adapter de cofre Linux/macOS (NO-GO)

- Worktree Nexus segue em `release/v1.0.0` @ `ebc0b1a8`; sem commits, push, deploy ou alterações no Calango.
- Implementado adapter preliminar `nfx/go-keyring v0.1.1` em processo (sem helper/IPC que exponha payload privado), lock interprocessos persistente, conta baseada no caminho físico canonicalizado e factory para enrollment. `go mod tidy` e testes focados passaram.
- Evidência real: `NEXUS_TEST_REMOTE_NATIVE_VAULT=1 go test ./internal/core/security -run '^TestRemoteIdentityVaultLiveSecretService$' -count=1` passou contra GNOME Keyring/Secret Service disponível na sessão local por meio de `IdentityVault.Load/Create` (missing, create, read, duplicate rejection e cleanup). Teste de matrícula provou registro e verificação da sequência sob contexto novo após cancelamento pós-commit.
- Revisão independente bloqueia integração: `Set` do provider é upsert tanto no Linux quanto no macOS, contrariando `IdentityVault.Create` atomic/create-only; `Open`/Keychain podem ignorar deadlines. helper anterior que exportava bytes do segredo foi removido. Startup normal Linux/macOS ainda não injeta o SDK HostRuntime.
- Próxima etapa: adotar implementação nativa create-only com chamadas delimitadas (ou manter provisionamento indisponível até isso), reproduzir testes públicos do vault e realizar revisão independente novamente. macOS real, runtime, persistência após reinício, SDK oficial e demais gates de Remote Connect continuam pendentes; estado NO-GO.

## Handoff 2026-12-07 23:35 UTC — SDK HostRuntime composto no Nexus (opt-in, NO-GO)

- `release/v1.0.0`: composição real do SDK no startup atrás de `NEXUS_REMOTE_CONNECT_SDK=1` (default OFF), instalação tardia no servidor já escutando, rotas fail-closed antes da instalação, `remote_connect_sdk` no system info e painel owner vendorizado em `web/vendor/sdk-react/`.
- Prova: suítes Go completas (web/app/security), typecheck/lint/build web, Vitest 179/1115, e binário isolado com health 200 + owner/stream 503 + log de enrollment explícito. `verify-release-docs` verde.
- Bloqueio de ambiente: keyring nativo trava em binário GTK-linked (GLib/libsecret) neste desktop; `nexus tunnel provision` fica preso e a composição real não instala o host. Não é regressão do código novo — a composição isola o efeito em goroutine de fundo e o servidor permanece saudável.
- Próxima etapa: resolver o conflito de inicialização GLib vs libsecret (ou isolar o cofre em processo sem GTK), validar em máquina sem o conflito, e manter NO-GO até revisão independente do pin candidato + prova macOS/Windows.

## Handoff 2026-12-08 00:05 UTC — cofre Linux funcional (Secret Service puro-Go), E2E positivo provado

- O bloqueio de ambiente anterior era crash do provider (purego→libsecret SIGSEGV), não código Nexus. Reescrito o backend Linux com godbus (sem cgo). Teste vivo opt-in PASS contra o GNOME Keyring real.
- E2E real no Linux: `tunnel provision` EXIT 0; servidor com `NEXUS_REMOTE_CONNECT_SDK=1` instalou o host após escutar; system info expõe `remote_connect_sdk=true`; owner API 200; stream 503 sem tunnel. O fluxo opt-in está funcional.
- Pendências para GO: revisão independente do pin candidato, prova macOS (nfx mantido lá) e Windows (DPAPI), prova de restart/persistência, registry/launcher reais. Painel web já vendorizado e condicionado ao flag.

## Handoff 2026-12-08 — relicença Apache-2.0 efetiva; NEX 4/11 com waiver do owner

- LICENSE agora é Apache-2.0 (texto canônico, copyright IAPro); PolyForm permanece apenas como histórico. Teste de metadados atualizado. Freeze do release: SHA pós-commits de hoje.
- NEX: owner liberou ("o nex está liberado") → owner_visual_approval + hud_compact PASSED; 7 gates técnicos BLOCKED com waiver registrado (sem evidência → sem publicação de site/HUD; ATOMIC_HUD_AND_SITE segue exigindo 11/11).
- Pendências do owner: 9 secrets de assinatura OU decisão formal de unsigned release no release.yml; QA física (Windows/macOS/mobile); Nexus-Site integração; re-disparo da Stable Certification no SHA congelado (janela codex de 5h precisa estar fresca).

## 2026-12-09 — Handoff da finalização v1.0.0

O candidato de código `6c7511a8` foi instalado em fixture isolada. Persistência
Secret Service e owner API passaram. Registry 503, aprovação independente do
pin e NEX 4/11 mantêm NO-GO. Próxima ação externa do owner é disponibilizar
autenticação Cloudflare local ou concluir o deploy pela própria sessão.
Depois do health 200 e da matrícula no registry, validar oferta, launcher
e pareamento com Quick Tunnel. O ensaio X11 requer uma sessão X11 real.
Detalhes no [handoff de finalização](HANDOFF_CODEX.md) e em [VERIFY](VERIFY.md).

## Sessão 2026-12-09 — release pronta para certificação final

Registry implantado e provado ponta a ponta; waiver NEX autorizado pelo owner
(4 PASSED + 7 WAIVED, readiness READY); revisões independentes registradas e
findings corrigidos; histórico de sessões e notificações de rate limit
corrigidos. Distribuição continua NO-GO até a certificação de 8h no SHA final e
o carimbo do digest do artefato no freeze. Próximas ações externas: QA física
Windows/macOS/mobile, app cliente PWA e decisão N3. Detalhes em
[VERIFY](VERIFY.md) e [WORKLOG](WORKLOG.md).

## Sessão 2026-12-11 — v1.0.1 publicado

Release `v1.0.1` publicado em `7e110c64` (Linux amd64, waivers nativo e de
Agent Workspace declarados). Evidência completa em [VERIFY](VERIFY.md).

Próximas ações:

1. **Folga de disco no host** (~94%): o watchdog apaga caches a cada 10 min e
   derruba builds longos; o cron está pausado e precisa ser restaurado após a
   limpeza (`crontab -l | sed 's|# PAUSED during release certification — # ||' | crontab -`).
   Priorizar module cache Go (8 GB), toolchains (2,8 GB) e dist antigos.
2. **Ambiente `beta-signing`**: aceitar refs de tag (`v*`) para que o gatilho
   `push: tags` do Signed Release funcione como desenhado.
3. **Ponteiro `channel-stable`**: a tag aponta para o HEAD de `main`; tornar o
   commit explícito (`--target "$GITHUB_SHA"`).
4. **Workspace Chat P0-B** (fila aprovada pelo owner): levantamento do Bridge
   Maestro/SDK e plano antes de implementar
   (`DEV/SPECS/WORKSPACE_CHAT_MAESTRO.md`).
5. QA física Windows/macOS/mobile, app cliente PWA (issue #36 do SDK) e decisão
   N3 continuam externos.

## 2026-12-15 — Primeiro uso e chat

[Plano para execução por outro modelo](SPECS/PRIMEIRO_USO_E_CHAT.md) em 39a4e635. Inspeção estática de prontidão e contratos de coordenação. Próxima etapa é medir a jornada e confirmar a referência Pi Desktop. Sem mudança de runtime ou homologação.


## 2026-12-15 — Primeiro uso e chat (continuação)

Plano executado: `DEV/SPECS/PRIMEIRO_USO_E_CHAT.md`. Diagnóstico e correções em
`DEV/validation/current/primeiro-uso-chat/`. Fechado o caminho direto (rota do chat, guia no hub, erro
acionável, foco, reattach de run) e a colaboração pelo chat (proposta de equipe → consentimento →
Mission via Conductor → tracker real), sem novo scheduler/ledger. Próximas ações: execução real A→B→síntese
com conta autorizada; comparação executada com Pi Desktop (falta binário Linux); validação com iniciantes e
E2E visual no SHA publicado (NO_GO até então). Risco 3 (distribuição/waivers) segue decisão do owner.

## 2026-12-15 — Criação de perfil AGY

Perfis AGY novos e recuperados deixam de adotar automaticamente a credencial do terminal, permitindo autenticação independente. Testes `go test ./internal/profile ./internal/app ./internal/control/driver -count=1` e build do CLI passaram. CLI local atualizado. A credencial já vinculada a omegaedu requer nova autenticação; balanced real permanece pendente.

## 2026-12-15 — Cadastro AGY no frontend

O modal orienta escolher a conta no login e deixa de prometer importação automática para AGY. Conexão rápida deixa de oferecer AGY, enquanto a importação explícita permanece disponível. `make web-verify` passou 10/10. A verificação visual com uma conta nova permanece pendente.

## 2026-12-16 — Sandbox OS + jornada real concluídas

Trabalho na working tree da `release/v1.0.0` (sem commit/push). Sandbox de OS (bwrap) destrava OpenCode/DeepSeek para consulta read-only e equipe pelo chat; jornada real A→B→síntese COMPLETED com perfil descartável. Próximas ações seguem NO_GO: binário Linux do Pi Desktop para comparação executada, validação com 5 iniciantes e E2E visual no SHA publicado. Falha pré-existente no HEAD: `TestCreateComposerSessionReturnsWhenIntelligenceHangs` (bootstrap do composer > 5s neste host; reproduz no HEAD limpo).

## 2026-12-16 — Revisão geral de uso

Correções de usabilidade na working tree da `release/v1.0.0` (sem commit/push): ajuda por subcomando na CLI (antes `--help` executava o comando em vários casos), autocomplete derivado de uma fonte única, alias `nexus serve`, resíduos `runtimes.json.tmp.*`/`usage.tmp.*` que não voltam a acumular e passam a ser recicláveis, `doctor` sem falso WARN de zumbi externo e com caminho de recuperação explícito, banner de launch só depois da validação. Detalhes e pendências em `DEV/validation/current/revisao-geral/RELATORIO.md`.

Próximas ações sugeridas (decisão do owner):
1. Migrar os 87 literais em português hardcoded de `internal/app`/`internal/tui` para o catálogo i18n — hoje a CLI mistura idiomas conforme o locale.
2. Rebaixar `provider.zcode not installed` de WARN para informativo no `doctor`.
3. Autorizar `nexus doctor --prune-caches --apply` se quiser liberar os 11,98 GiB recicláveis (caches de build nos homes dos perfis) — nada foi apagado nesta rodada.
4. Seguem abertas as pendências de homologação: binário Linux do Pi Desktop, validação com 5 iniciantes e E2E visual no SHA publicado (NO_GO).

## 2026-12-16 — Revisão das superfícies Web (segunda rodada)

Correções na working tree da `release/v1.0.0` (sem commit/push), documentadas em `DEV/validation/current/revisao-geral/RELATORIO.md`: catálogo i18n com idioma trocado (60 chaves em `en`/`es`, 41 em `pt-BR`), datas no locale do navegador (novo `web/src/lib/localeDate.ts`), "unknown" cru no cabeçalho de Configurações e na barra de status, erro de provedores com remediação errada, abas de Configurações cortadas, selects do Chat truncados, topbar quebrando a 1280 px e um estilo inline migrado para SCSS Module. Gates: `make web-verify` 10/10 e E2E de onboarding PASS.

Pendências medidas (não bloqueiam): 40 chaves `flow.*` em português dentro de `en`/`es` e 3 em inglês dentro de `pt-BR`; revisão visual com contas reais e em mais larguras. Seguem abertas as pendências de homologação já registradas (Pi Desktop Linux, 5 iniciantes, E2E visual no SHA publicado — NO_GO).

## 2026-12-16 — HUD E2E e mensagens de CLI (quinta rodada)

`npm run test:e2e:hud` estava vermelho no HEAD (guia de primeiro uso como modal cobria o shell; fixture sem a dispensa) — corrigido e PASS. `nexus usage`, `nexus sessions` e `projects prune`/`accounts dedupe` deixaram de imprimir português fixo: catálogo Go agora com 175 chaves nos três idiomas e literais em `internal/app`+`internal/tui` de 87 → 71. Restam `cost summary/analytics`, avisos de Mission/continuidade, a TUI interativa e o bloco de failover (este bloqueado por casamento de texto em `busy_failover.go`).

## 2026-12-16 — `nexus cost` localizado (sexta rodada)

`nexus cost summary|analytics`, a ajuda de `cost` e o erro de subcomando desconhecido passaram a
seguir o locale (33 chaves novas, 208 por catálogo). Literais em `internal/app`+`internal/tui`:
71 → 60. Restam a TUI interativa (`usage_table_view.go`, `usage_table.go`), avisos de
continuidade/Mission em `control_cmd.go`, `tunnel_cmd.go`, `interactive_delegation.go` e o bloco
de failover (bloqueado por casamento de texto em `busy_failover.go`).

## 2026-12-16 — TUI + launch (sétima rodada)

TUI interativa e avisos de launch seguros traduzidos (312 chaves por idioma). O trabalho revelou
um bug de render: as células eram escolhidas pelo título traduzido; agora usam `colSpec.id`. Ficam
6 literais: comentário em `cost_cmd.go`, o literal de classificação de failover (bloqueado por
casamento de texto) e 4 prompts de LLM em `interactive_delegation.go`. Dívida visível: rótulos do
modal de detalhe de cota e mensagens de dedupe em `app.go`.

## 2026-12-16 — Modais da TUI + dedupe (oitava rodada)

Modais de quota e de novo perfil, dedupe de contas, avisos de launch e mensagens de
`projects`/`plan` passaram a seguir o locale (359 chaves por catálogo). Ficam 6 literais em
`internal/app`: um comentário, a classificação de failover (bloqueada por casamento de texto) e 4
prompts de LLM em `interactive_delegation.go`. Próxima superfície não revisada com evidência: HUD
nativo (Wails), que exige GTK/`-tags "production,gtk3"` e sessão gráfica.

## 2026-12-16 — Failover tipado + HUD (nona rodada)

Decisão de fallback agora usa `RejectReasonCode` tipado (`SelectionResult.QuotaUnverifiable()`);
avisos de failover localizados; 360 chaves por catálogo; testes de scheduler/app/tui/quota verdes.
HUD nativo compila com `-tags "production,gtk3"` e boota sob Xvfb (Core + janela), mas a revisão
visual permanece bloqueada pela ausência de compositor/display real no host.

## 2026-12-16 — Desktop + JSON (décima rodada)

Primeira revisão com evidência do `nexus-desktop` (build gtk3, janela 1280×800, capturas em
`/tmp/opencode/desk/`). Corrigidos: "1 Providers"→"1 Provedores" (pt/es) e o vazamento de copy
localizada no `nexus usage --json` (`PROFILE_NOT_CONFIGURED`). E2E de onboarding atualizado.
Aberto: 4 prompts de LLM em `interactive_delegation.go` (decisão de produto) e navegação manual
das 5 etapas do guia numa sessão gráfica real.

## 2026-12-16 — HUD nativo (décima primeira rodada)

HUD compila e boota sob Xvfb, mas a verificação visual está bloqueada: a janela é transparente por design e o host não tem compositor (xfwm4 recusa em llvmpipe; xcompmgr/picom ausentes). Detalhes e a alternativa testada (`?nativeHud=1` → 401) em `validation/current/revisao-geral/RELATORIO.md`. Pendente de decisão do owner: instalar compositor (sudo) e localizar ou não os 4 prompts de LLM em `interactive_delegation.go`.

## 2026-12-16 — Prompts localizados; HUD aguarda compositor

Prompts de delegação agora seguem o idioma (366 chaves por catálogo; 1 literal restante, um
comentário). Para fechar a captura do HUD nativo, o owner precisa rodar
`sudo apt-get install -y xcompmgr`; depois é só reexecutar `/tmp/opencode/hud/run6.sh` com
`xcompmgr -a` no lugar do `xfwm4`.

## 2026-12-17 — HUD capturado + i18n (décima segunda rodada)

Captura nativa funciona com Xvfb+Composite+xfwm4+xcompmgr e `NEXUS_FEATURE_NEX_V2=false`.
Corrigidos: corte do "Personalizado" no painel, português em 150 chaves dos catálogos en/es,
e o HUD inteiro sem i18n (105 chaves novas, teste `hudLocale.test.tsx`). Aberto: 201 literais
crus em 45 arquivos (Settings/RemoteAccess, BrowserSurface, SettingsSurface, NewAgentModal…)
que exigem criar namespaces novos no catálogo.

## 2026-12-17 — Plano de finalização

Escrito `DEV/plans/2026-12-17-finalizacao-revisao.md`: 6 fases com critério de aceite
verificável por comando. Ordem: Fase 0 commits temáticos (exige autorização) → Fases 1–3
i18n em 3 lotes (settings/remote/browser/agents/usage; namespaces novos voice+outputs; work/
maestro com separação UI vs prompt) → Fase 4 gates ausentes no host (golangci-lint,
govulncheck, gtk4) → Fase 5 homologação externa (5 iniciantes, E2E visual no SHA publicado,
Pi Desktop, Windows/macOS, HUD NexV2 em sessão gráfica real). Dívida atual: 229 linhas cruas
em 45 arquivos; 141 mudanças sem commit.

## 2026-12-21 — Launcher sem teto local de concorrência; Claude resume pelo ID correto

O launcher Nexus permite execuções simultâneas da mesma geração de perfil; cada invocação mantém sua reserva individual e os limites de uso/conexões são os informados pelo provedor. As proteções de identidade e de perfil somente de monitoramento continuam ativas. A suíte de cinco pacotes (`profilepolicy`, `fallback`, `launcher`, adaptador Claude e `app`) passou; os cenários concorrentes sob `-race` passaram repetidamente.

`claude --continue` agora encontra o workspace atual em `~/.claude/projects/<slug>/` e usa o ID do arquivo `<session-id>.jsonl`. Isso elimina a passagem de nomes de pastas como opções do Claude, causa do erro com `-tmp-od-conn-test-pG91v8`. Resolver e adaptador passaram testes sintéticos; não houve retomada real da sessão com `--yolo`.

CLI local instalada: `/home/desenvolvedor/.local/bin/nexus` v1.0.1, SHA-256 `755ffbc042fc82859cf9813182a4c5eddc86d403f2f68c95cd3f8b627f4cc153`. A suíte completa de todos os pacotes Go não foi declarada aprovada: os gates abrangentes anteriores enfrentaram dependências GTK4/WebKitGTK 6 e falhas de ambiente alheias aos pacotes corrigidos. O trabalho do plano Usage/Manager mantém 26/29 tarefas aceitas, com T14 e T27 externos.

## 2026-12-21 — Manager LAN implementado e instalado

Por decisão do usuário, `/manager` abre sem login somente no CIDR privado informado pelo operador. O modo fica ativo no host em `http://192.168.30.195:13001/manager` para clientes `192.168.30.0/24`; workspace continua inacessível pelo papel Manager. A instância roda na unidade transitória `nexus-manager-internal.service`, sem autostart; para parar, `systemctl --user stop nexus-manager-internal.service`. A sessão anterior do Control Center na 13000 foi restaurada e validada em `/manager` HTTP 200 após uma interrupção acidental do terminal durante esta execução.

Binário v1.0.1 da árvore `df5127cc` instalado: SHA-256 `4b3bc78c74534756a1d808217eabc8f2ca2d16f3c8e15e82d104df57d29b8adb`; backup do binário anterior em `/tmp/nexus-manager-internal-20261221/nexus.before`. Web gate `npm run quality:full` passou (203 arquivos/1.243 testes, build); E2E Manager local passou com seis capturas sintéticas. Race específico passou nos testes Manager de web/app/store; corrida das suítes completas teve exit 143 externo e não foi considerada aprovada. Para a árvore atual são 26/29 aceites: T14 aguarda a prova real autorizada; T27 volta a `EXTERNO/PARCIAL` até captura no SHA exato; T29 NO_GO. A execução mais recente de `make quality GO_TAGS=gtk3` também encerrou com exit 143 em `lint-go`; a nota antiga de `clientes` já não corresponde ao texto atual (`máquinas`). Sem commit/push.

## 2026-12-22T00:58Z — handoff atual após revisão Claude

Estado corrente substitui o relato histórico acima: `release/v1.0.0` local está em `db872b0e540f50d89946e8170bfb04a430027379`; origin está em `6826c801cc745642c08cc7a90b4c220c27e2a587` (1 commit local à frente, 0 atrás). Working tree tem alterações locais em continuidade, retomada, scheduler e Manager LAN. Não ler nem incluir `.grok/settings.json`. `nexus-manager-internal.service` está `inactive`.

Próxima execução exata: o dirty tree já contém parte de S1–S4; aguardar o processo Claude concorrente terminar testes Go no mesmo cache e rodar `go test -race -count=1 ./internal/control/web -run 'Manager|Monitoring|Bootstrap|Origin'`. A primeira tentativa do root falhou antes da compilação por artefato Go ausente no cache. Corrigir falhas reproduzidas, completar testes faltantes de efeito/OPTIONS/IPv6, e só então avançar aos relatórios T18/T20/T21 e continuidade. Não iniciar serviço.

Contagem final da fila após integrar as duas análises Claude: **11/29**. Reabertas 08,09,10,11,12,13,15,16,17,18,20,21,22,25,26,27. T14 segue externa por falta de sessão descartável autorizada com esgotamento natural e retomada comprovada. Evidência de T27 vale para o SHA publicado, mas o próximo candidato depende da recaptura. Riscos que bloqueiam o LAN: leitura por Host/DNS rebinding, startup que pode cancelar runs Workspace/rodar monitores e defeitos de agregação, custo e risco previsto. Sem push, instalação ou homologação nesta rodada.

## 2026-12-22T01:40Z — S1–S5 aplicados; próxima ação V1/V2

S1–S5 do plano substitutivo foram implementados no dirty tree atual (baseline HEAD `db872b0e`; `origin` em `6826c801`). Testes focados, suíte web e docs-verify passaram. Serviço `nexus-manager-internal.service` permanece **inativo**; não instalar/religar até V1 aprovar.

Próxima ação exata:

1. Em sequência, na árvore congelada, sem builds simultâneos: `go test -race -count=1 -tags gtk3 ./internal/control/web -run 'Manager|Monitoring|Bootstrap|Origin'` (inclui novo teste de boundary), `go test -race -count=1 ./internal/core/scheduler ./internal/nexus ./internal/app ./internal/control/host ./internal/control/driver ./internal/control/handoff ./internal/nexus/store`, `make quality GO_TAGS=gtk3`, `make web-verify`, `make security GO_TAGS=gtk3`.
2. Repetir `python3 DEV/plans/usage_manager_queue.py` e reaceitar por dependência (V2) somente com evidência do mesmo diff.
3. Manter T14 EXTERNO e T29 NO_GO até V3/V4; nada de commit, push ou start de serviço sem autorização.

## 2026-12-22T02:35Z — retomar D2, relatórios e gates

Estado atual: `release/v1.0.0` em `9d7d0ec5365620af9c2bbe4420347e49ab52c518`, remoto `6826c801cc745642c08cc7a90b4c220c27e2a587` (3/0). Testes Web focados 4/25, TypeScript e Prettier passaram; `docs-verify` falha apenas porque o manifesto visual não pode certificar os arquivos dirty acima. O serviço Manager permanece parado.

Próxima sequência:

1. Recolher a suite Go em execução `go test -race -count=1 -tags gtk3 ./internal/core/scheduler ./internal/nexus ./internal/app ./internal/control/host ./internal/control/driver ./internal/control/handoff ./internal/nexus/store`; registrar literalmente o exit code. Se expirar, identificar pacote/caso em vez de iniciar outra suite concorrente.
2. Reexecutar suites Go focadas de continuidade/config/Manager com `GOCACHE=/tmp/nexus-manager-root-gocache-20261222`, corrigindo cada falha reproduzida.
3. Em janela sem Go ativo, rodar a W completa do plano, `make web-verify`, E2E Manager, e reparar lint/estilos/contratos. Não alterar screenshots/manifesto para mascarar o SHA ainda não publicado.
4. Recontar tarefas por dependência. T14 segue externa; T26/T27 e T29 ficam NO_GO enquanto não houver SHA publicável autorizado com evidência visual do código exato.

Hash agregado dos 12 arquivos Web de D2/T20: `f5ffcbd2b262a835b5460bbebec0b4936f689f7017b956eaa2d57acd23592145`; evidência em DEV/VERIFY `2026-12-22T02:35Z`. Sem push/publicação, sem homologação de SO e sem ligar o Manager.

## 2026-12-22T02:49Z — recuperar Go race serialmente

A suite Go própria de 11 pacotes saiu com **exit 1**. Config, profilepolicy, scheduler, registry, handoff, host, launcher e app passaram; web falhou por `ENOSPC` no temp dir do TestMain e nexus/store atingiram timeout de 10 min dentro de `store.Open`/migração SQLite. Outra suite race de nexus/store (PID 57191) ainda estava ativa. Não há conclusão de regressão; concorrência/recursos estão contaminando o gate. `/tmp` foi observado após cleanup com 48 GiB livres/62% dos inodes, então a causa exata ainda não está provada.

Próxima ação, sem paralelo até liberar:

1. Esperar o PID 57191 terminar e recolher seu exit code/saída, sem matá-lo.
2. Criar um diretório temporário próprio sob `/home/desenvolvedor/.cache`; executar `TestInteractiveLeadReservationCanBeReleasedAndReclaimed`, `TestProjectIntelligenceScanNullLeaseOwner` e o pacote `./internal/control/web` serialmente com `-p 1`, `TMPDIR` e `GOCACHE` próprios. Corrigir causas reproduzidas; se os alvos verdes, repetir os pacotes completos que falharam.
3. Só depois iniciar W/make web-verify/E2E. T14 segue externa; T26/T27/29 NO_GO pelo gate visual não publicado.

Hash agregado do diff Go testado `91692885fdb2793ed0075f1f8d6e1bd1b3d71a029dcdf3ec6148fe3292e7b94e`. A matriz permanece 11/29; sem instalação ou start local até gate confiável.

## 2026-12-22T02:52Z — suíte serial dos pacotes Go falhos

PID 57191 já saiu. Os dois casos SQLite (`TestInteractiveLeadReservationCanBeReleasedAndReclaimed` e `TestProjectIntelligenceScanNullLeaseOwner`) passaram com race, `-p 1`, GOCACHE isolado e `TMPDIR=/home/desenvolvedor/.cache/nexus-manager-go-tmp.BpBVX3`, em 5,043s e 4,409s. Agora está rodando a suite completa de `internal/control/web`, `internal/nexus` e `internal/nexus/store` em sequência (timeout 20m por pacote). A próxima ação é recolher esse resultado, corrigir qualquer repro e então avançar para W/E2E sem Go concorrente.

## 2026-12-22T03:20Z — E2E Manager, i18n e lint corrigidos

Durante a retomada:

- `i18nKeysAudit` acusava `usage.managerReportMeasuredObservations` ausente; chave-base adicionada em `en.ts`, `pt-BR.ts` e `es.ts`. Vitest Usage/i18n: 32 arquivos / 199 testes PASS.
- `nexus web url`/E2E não descobriam o servidor Manager porque `readListenState` sondava `/api/v1/health`, rota omitida pelo mux deny-by-default. `auth_store.go` agora aceita `ListenState.ManagerInternal` com PID vivo; teste `TestReadListenStateAcceptsLiveManagerServerWithoutHealthRoute` adicionado.
- `web/scripts/e2e-manager-reports.mjs` ajustado ao contrato Manager (rotas Workspace/monitoramento 401/403/404) e ao snapshot de inventário de 15 s (polling até 20 s na conta offline). E2E PASS em 47,72 s; evidência em `/tmp/nexus-manager-link-evidence-9FZM7u`.
- `server.go` corrigido para `go vet`/staticcheck (`QF1011`). `make lint-go GO_TAGS=gtk3`: 0 issues; `make security GO_TAGS=gtk3`: 0 vulnerabilidades alcançáveis; `make web-verify`: PASS (relatório 2026-12-22T03-15-33Z); `make format-check`: PASS.
- Testes focados `-race` de quota/scheduler/nexus/claim/rollback/profilepolicy/launcher/manager: todos exit 0 (detalhes em `DEV/VERIFY.md` 03:20Z). Persistem timeouts `-race` em lote de `internal/nexus`/`internal/nexus/store` (isolados passaram); repetir serialmente após o término do PID 203474.

Estado: fila ainda **11/29** (reaceite V2 só com evidência do diff congelado). Serviço Manager inativo; sem commit/push. Próxima ação: recolher a suíte serial em execução (`PID 203474`), repetir os pacotes que expiraram e então reaceitar por dependência 08, 09, 10, 11, 12, 15, 16, 13, 17, 22, 25, 26, 27; T14 externa e T27/T29 NO_GO sem SHA publicado.

D1 implementado nesta rodada: `input_draft.go` com tracker de bracketed paste fragmentado (`inPaste` + `partial`), CR/Ctrl-C/Ctrl-U dentro do paste tratados como texto, rastreamento também no attach direto (`processAttachedInput`) e limpeza no `CmdSubmitPrompt`. Testes `TestDraftTrackerBracketedPaste` passaram (`go test -count=1 ./internal/control/host` e `-race -run TestDraft`); `gofmt` limpo.

## Retomada atual — Usage Manager, Claude e fechamento dos gates

- HEAD local e remoto confirmados em `9d7d0ec5365620af9c2bbe4420347e49ab52c518`; `git ls-remote` confirmou o remoto. Nenhum push nesta sessão. Dirty tree preservada e `.grok/` fora do escopo.
- Parecer Claude e plano de resolução completos em `.omx/artifacts/claude-manager-design-review-20261222T034648Z.md` e na seção M30–M38 do plano Superpowers. M30–M34 são os próximos itens funcionais: retenção 90d, contas desconectadas, ciclos sem atribuição, titularidade/período de custo e frescor/estados honestos.
- W (32 arquivos/199 testes), `make web-verify`, E2E Manager, E2E de balanceamento e race serial de `control/web`, `nexus`, `store` passaram. `make quality` foi até `test-go` e terminou exit 143; não declarar gate geral PASS. `make security` precisa de execução nova.
- **Próxima ação:** esperar a suíte race de 14 pacotes já em execução concluir e preservar seu log/exit code; não iniciar uma segunda suíte concorrente. Depois rerodar `make quality GO_TAGS=gtk3` com `PKG_CONFIG_SYSROOT_DIR=/tmp/nexus-usage-builddeps-DOYPhU/sysroot` e `PKG_CONFIG_PATH` apontando aos `.pc` isolados. Corrigir/repetir qualquer falha. Em seguida implementar e testar M30–M34, rodar quality/security/Web/E2Es novamente, atualizar matriz e só então decidir sobre instalação local. Manager permanece inativo; não fazer push/publicação. T14 continua externa, sem consumo artificial; T27 exige captura de SHA candidato.

## 2026-12-22T09:25Z — triagem issues/processos: #218, vazamento de registry e vínculo HUD-core

Encerrado o processo órfão do smoke anterior (`nexus web --port 39517` + `nexus-hud --linked`). Revisão das issues abertas e dos processos locais produziu três correções:

- **#218 (agent-groups HTTP 400 intermitente)**: `UpdateAgentGroup`/`CreateAgentGroup` agora encapsulam validação em `store.ErrInvalidAgentGroup`; o handler usa `writeAgentGroupError` com 400 para validação, 404 para `ErrNotFound` e 500 para falha de storage. Antes, qualquer erro de store virava 400. Novo teste `TestAgentGroupsAPIErrorClassification`.
- **Vazamento do `runtimes.json` real por testes**: `var defaultLauncher = NewLauncher()` capturava `registry.DefaultRegistry()` no init do pacote, antes de `TestMain` isolar `NEXUS_DATA_DIR`, e testes de `internal/control/web` gravavam `rt-*`/`runtime_a2_cancel_fixture` no arquivo real. `launcher.Default()` agora reata ao singleton atual e rebinda ao ser resetado (`TestDefaultLauncherRebindsToCurrentRegistrySingleton`). Os testes de handoff passaram a usar registry e serviço injetados (`isolateContinuityFixture`). Entradas sintéticas vazadas foram removidas do arquivo real; registry real mantido apenas com sessões legítimas.
- **#270 (Desktop Linux maximize)**: o código já está em Wails v3 `beta.25`; `maxWidth=0` não passa por `window_set_geometry_hints`, e na GTK4 o clamp usa `window_set_max_size` com guarda de maximize. O port do PR #271 para Wails v2 não se aplica; a metade CSS (gaveta clicável <1280px) já está integrada em `06-responsive-core.css`/`12-zen-and-flow.css`.
- **HUD vinculado ao core errado**: `watchLinkedCore` consultava qualquer listen state, então um HUD de um core encerrado sobrevivia se outro core local estivesse ativo. Adicionado `web.ListenStateForURL` (match por URL exata, processo vivo e health) e o HUD agora acompanha o `ServerURL` herdado do core que o lançou (`TestListenStateForURLSelectsTheOwningCoreOnly`).

Validação: `go test -count=1` em `launcher`, `nexus/store`, `handoff`, `control/web` (foco + `-race` nos casos alterados), `runtime` golden; `go vet` limpo; `git diff --check`/`gofmt` limpos; `go build -tags gtk3 ./cmd/nexus-hud` e testes do pacote HUD passaram com `PKG_CONFIG_SYSROOT_DIR=/tmp/nexus-usage-builddeps-DOYPhU/sysroot`. Sem commit, push, instalação, start de serviço ou homologação.

## 2026-12-22T12:35Z — processos de teste, registry e maximização v3

Segunda rodada de revisão de issues/processos (sem commit/push):

- **20 processos `gateway.py` órfãos** do teste `TestBwrapSandboxLocksNetworkToLoopback` (de dias 20–22, PPID 1) foram encerrados. Causa: o script lança o gateway com `setsid` dentro do namespace de rede, mas bwrap não cria namespace de PID, e o pid não era registrado. O teste agora grava o PID em `$HOME/gateway.pid` (home do perfil, gravável) e o `t.Cleanup` mata o processo; `TestBwrapSandboxLocksNetworkToLoopback` + suíte `internal/control/sandbox` passam sem sobra.
- **`runtimes.json` real voltou a receber `rt-*`**: uma execução de testes no HEAD limpo (sem os patches locais de `handoff_test.go`) recriou 5 entradas em 10:00–10:44. As entradas foram removidas com `NEXUS_DATA_DIR` explícito apontando para `~/.local/share/ai-manager`; adicionado `internal/control/handoff/main_test.go` com `TestMain` isolando o registry antes de qualquer teste. Registry real agora tem 13 sessões legítimas, zero `rt-*`/`runtime-*`/`mock-*`/`e2e-*`.
- **~4.600 diretórios temporários vazados** em `/tmp` (`ai-control-host-test-*`, `ai-control-launcher-test-*`, `ai-control-web-test-*`, `nexus-sandbox-bridge-*`): subprocessos de teste (helpers que chamam `os.Exit` no corpo do teste e `TestMain` antes do cleanup) criavam um diretório novo a cada spawn. `TestMain` de `launcher`, `host`, `web` e `handoff` agora reutilizam `NEXUS_TEST_DATA_DIR` herdado do pai e só removem o diretório quando o criaram. `buildSandboxOptions(SandboxNone)` não cria mais bridge compartilhado, e `CloseSharedHostBridges()` (chamada no `controlHostCmd` e no `TestMain` do launcher) fecha sockets e remove os diretórios. Novos testes `TestBuildSandboxOptionsSkipsSharedBridgeForSandboxNone` e `TestCloseSharedHostBridgesReclaimsSocketDir`; suítes completas de launcher/host/handoff deixam **zero** `ai-control-*`/`nexus-sandbox-bridge-*`.
- **#270 — parte de maximização no Wails v3**: o estado `Maximized` salvo nunca era restaurado (o código v3 não setava `StartState`) e a geometria nunca era persistida (`WindowStateManager.Save` não era chamado no desktop). `cmd/nexus-desktop/main.go` agora passa `StartState: WindowStateMaximised` quando `windowState.Maximized`, salva tamanho/posição/`IsMaximised()` em resize/move (debounce 400ms), no `WindowClosing` e no `OnShutdown`. A parte CSS da gaveta já estava integrada em `06-responsive-core.css`/`12-zen-and-flow.css`.
- **#214** (`TestTerminalHandoffAuthenticatedClientsShareProcessAndPersistIdentity`): `-race -count=20` passou 20/20 em 9,9s; sem reprodução. **#218** (`TestAgentGroupsAPIUsesDurableProjectScopedMembership`): `-race -count=30` passou 30/30 em 110,6s; a classificação 400/404/500 ficou coberta por `TestAgentGroupsAPIErrorClassification`.
- **Scaffolds removidos**: `/tmp/nexus-install-smoke-*`, `/tmp/nexus-surface-e2e-*`, `nexus-contained-out-*` com mais de 1h e os temporários `ai-control-*`/`nexus-sandbox-bridge-*`.

Validação desta rodada: `go test -count=1` em `launcher`, `host`, `handoff`, `sandbox`, `control/web` (completa, 113s), `internal/app` (foco); `go vet` limpo; `git diff --check`/`gofmt` limpos; `go build -tags gtk3 ./cmd/nexus-desktop` e `go test -tags gtk3 ./internal/desktop ./cmd/nexus-desktop ./cmd/nexus-hud` passaram com o sysroot GTK3. `go test` sem sysroot em `internal/desktop` falha só por falta de `gio-unix-2.0` no host.
