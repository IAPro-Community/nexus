# Revisão final — entrega de prompt inicial e PWA

**Branch:** `release/v1.0.0`  
**SHA de referência:** `dbd4a028` (worktree compartilhada; commits concorrentes posteriores em `agents`/`settings`/`workspace` avançaram `HEAD` para `9508835f`, preservados)  
**Estado:** alterações somente locais; sem commit, push, merge ou deploy.

## Suplemento — rodada 4: experiência completa de desenvolvimento no terminal mobile (2026-12-26T04:33Z)

- **Entregas concluídas (todos os 8 harnesses explícitos + digitação nativa/editor/voz/anexos + leitor simultâneo de rolagem/cópia):**
  - **Backend de anexos de runtime:** `internal/control/web/handlers_runtime_attachments.go` + `handlers_runtime_attachments_test.go` (`POST /api/v1/runtimes/{id}/attachments`, re-encode PNG/JPEG/WEBP, UTF-8 text/code allowlist sem NUL, `0o700`/`0o600` atômico, mutex por runtime `lockRuntimeAttachments`, `MaxBytesError` `413` vs `400`, `RemoveAll()`, limites 12 MiB / 8 MiB imagem / 2 MiB texto / 20 arquivos / 25 MiB por runtime), cabeamento em `internal/control/web/server.go:438-441` (`s.authMiddleware`), helper `uploadRuntimeAttachment` em `web/src/nexus/api.ts:526-558`.
  - **Modularização e 8 perfis explícitos:** `web/src/features/mobile/usePhoneTerminalMission.ts`, `terminalProfiles.ts` + `.test.ts` (**8 harnesses**: `codex`, `claude`, `agy`, `gemini`, `opencode`, `cursor`, `zcode`, `shell`; 91 comandos e 47 atalhos; todas descrições via `mobile.harnessDesc.*` sem texto fixo), `terminalKeys.ts` + `.test.ts` (`DEV_SYMBOLS`, `altSequence`, `shiftEnter` `\x1b\r`, `altLt`/`altGt`, `doubleEsc`, `home`/`end`/`pageUp`/`pageDown`, `eof`/`clearScreen`/`reverseSearch`/`killLine`/`killWord`), `terminalSuggestions.ts` derivado de `findHarnessProfile(provider)`.
  - **Leitor simultâneo de rolagem e cópia (`React.lazy`):** `readTerminalScrollbackLines(term, 500)` em `phoneTerminalViewport.ts`, `scrollbackLines` em `usePhoneTerminal.ts`, `TerminalReadCopySheet.{module.scss,tsx,test.tsx}` (busca, `Copiar tela`, `Últimas 30`, seleção de intervalo com 1 polegar, `.lineBtn` ≥ 44 px) e correção do diálogo fullscreen mobile em `web/src/app/workspace-styles/06-responsive-core.css:173-177` (`inset: 0; top: 0; left: 0; transform: none;`).
  - **Barra de teclas rápidas, Sheet de comandos e anexos no composer:** `TerminalKeyRow.tsx` + `.test.tsx` (`.toolsRow` rolável mantendo `Tab`/`Ctrl`/`Esc`/`Mais`/`Texto`/`Voz` em `320 px`, abas `Navegação`/`Símbolos`/`Harness` com `tablist`/`tabpanel` e `ArrowLeft`/`ArrowRight`), `TerminalCommandSheet.{module.scss,tsx,test.tsx}` (`React.lazy`, seletor explícito de 8 harnesses, botões `Inserir` e `Enviar` em comandos seguros, abas `Comandos`/`Atalhos`/`Skills`/`@Arquivos`, loading separado e reset por `projectId`), `TerminalComposer.tsx` (botão clipe 44×44 px), `PhoneTerminalScreen.tsx` (exclusão mútua `Ctrl`/`Alt`, `clearPendingEsc`, `doubleEsc` 60 ms, `hideKeyboard`, `handleAttach`) e `PhoneTerminal.module.scss` (fix `.typing .primarySlot, .typing .voice { flex: 0 0 auto; }` eliminando sobreposição do microfone sobre `Texto`).
  - **i18n, Product Discovery e E2E:** PT-BR/EN/ES atualizados, `mobile-terminal` em `revision: 10` (`featureAnnouncements.ts` + `.test.ts`), e `web/scripts/e2e-mobile-flow.mjs` ampliado (`Ler e copiar terminal` → `Copiar tela` + Escape, `Símbolos` `Alt + <`/`<`, e filtro `frame.type === 'input'` no mock `socket.send` em `1051-1066` eliminando corrida com `resize` debounced de 120 ms).
- **Verificações rodada 4:**
  - `TestRuntimeAttachmentUpload` (`-race`): **PASS 8/8 (`9.261s`)**; `golangci-lint run --allow-parallel-runners ./internal/control/web`: **PASS (`0 issues.`)**.
  - Prettier, `lint:styles`, `check:styles` (**6/6**, 0 regressões, 77 melhorias de baseline), `tsc --noEmit`, `eslint` (`mobile`, `api.ts`, `featureAnnouncements*`), Vitest (`src/features/mobile`, `i18n.test.ts`, `featureAnnouncements.test.ts`, `featureReveal.test.ts`, `tourTargets.test.ts`): **PASS**.
  - Build budgets: `dist/` **`7826.2 / 8000.0 KB` (2% headroom)**, `bundle.css` **`439.6 / 500.0 KB` (12%)**, `bundle.js` **`185.5 / 220.0 KB` (16%)**, `nex-v2.js` **`247.6 / 270.0 KB` (8%)**, `nex-v2.css` **`46.7 / 50.0 KB` (7%)**.
  - E2Es seriais (`task-1706`, exit 0): `test:e2e:mobile-flow` **PASS 23/23 (`137s`)** e `test:e2e:pwa-lifecycle` **PASS 7/7**.
  - Subagentes somente leitura: `Backend Concurrency & Security Verifier` (**`ZERO CONCRETE DEFECTS REMAIN IN THIS SCOPE.`**) e `Frontend PWA & Docs Verifier` (**`ZERO concrete defects remain across all 6 verified fixes.`**).
- **Novos arquivos não rastreados (não commitados):** `internal/control/web/handlers_runtime_attachments.go`, `handlers_runtime_attachments_test.go`, `web/src/features/mobile/usePhoneTerminalMission.ts`, `terminalProfiles.ts`, `terminalProfiles.test.ts`, `TerminalReadCopySheet.{module.scss,tsx,test.tsx}`, `TerminalCommandSheet.{module.scss,tsx,test.tsx}`.

## Suplemento — rodada 3: cópia do terminal móvel, timeout de `acquire`, links históricos e `null-arrays` (2026-12-26T03:45Z)

- **Entregas concluídas:**
  - `web/src/features/mobile/phoneTerminalConnection.ts`: `acquire(): boolean` retorna `this.transmit({ type: 'lease_acquire' })`.
  - `web/src/features/mobile/phoneTerminalViewport.ts` + `.test.ts`: helper puro `readTerminalCopyText(term)` (seleção ativa ou linhas visíveis, juntando `isWrapped` e aparando vazias finais; 8/8 testes PASS).
  - `web/src/features/mobile/usePhoneTerminal.ts`: propaga o retorno booleano de `acquire` e expõe `copyText`.
  - `web/src/features/mobile/PhoneTerminalScreen.tsx` + `.test.tsx`: `ACQUIRE_TIMEOUT_MS = 5_000` (limpo no unmount/mudança de estado), checagem de `terminal.acquire()` antes de travar o botão `Digitar`, ação `Copiar texto do terminal` no header (44×44 px, em `watching` e `typing`) com feedback de vazio/sucesso/erro (**15/15 PASS**). *Justificativa técnica de tamanho (`AGENTS.md`):* `PhoneTerminalScreen.tsx` está com **625 linhas** nesta árvore suja — registrado como candidato futuro a extração do hook `handlePromotion`, evitado agora para não introduzir risco sobre edições concorrentes.
  - i18n PT-BR/EN/ES (`web/src/i18n/locales/{pt-BR,en,es}.ts`): chaves `copyTerminal`, `copiedTerminal`, `copyEmpty`, `copyFailed`, atualização de `tour.mobileTerminalBody` e `discovery.mobileTerminalBody` (P3 apontado pelo `Frontend PWA & Docs Verifier` e corrigido).
  - `web/src/features/work/featureAnnouncements.ts` + `.test.ts`: `mobile-terminal` atualizado para `revision: 9` (**15/15 PASS**).
  - `web/scripts/e2e-mobile-flow.mjs`: novas asserções para cópia no modo `watching`, viewport paisagem `844×390` (`rows >= 6`, sem scroll lateral, alvos ≥ 44 px) e presença de `[data-verification-status]` no diff review.
  - `web/src/features/chat/ChatTeamProposalCard.tsx:58`: ajuste mínimo `step.dependencies?.length ?? 0` que destravou `null-arrays` no `make web-verify`.
  - `docs/product-review/08-code-quality-audit.md:34` e `docs/strategy/RELEASE_IMPLEMENTATION_AUDIT_2026-10-28.md:32`: 2 links mortos para `ComposerConversation.tsx` e `ComposerInspector.tsx` substituídos por `(removido)` — `docs-verify --defer-visual-provenance` voltou a **PASS exit 0** (325 Markdown, 33 assets) antes da remoção concorrente de `FlowPipeline.test.tsx`.
  - `internal/control/web/handlers_git_verification.go:173`: correção pontual `latest := make(...)` no refactor concorrente de fingerprint.
- **Revisões independentes rodada 3:**
  - `Frontend PWA & Docs Verifier`: **zero defeitos funcionais**; P3 em `discovery.mobileTerminalBody` corrigido nos 3 idiomas.
  - Nexus Claude ([claude-goal-round3-final](../../.omx/artifacts/claude-goal-round3-final-20261226T033741Z.md)): **`Veredito: OK`** nos 9 itens.
- **Gates rodada 3:**
  - **PASS:** Vitest focado **8/8 arquivos (88/88 testes)**; Node scripts **24/24**; `check:styles` **6/6 (0 regressões, 55 melhorias de baseline)**; `lint:styles`; Prettier focado nos arquivos da rodada; `make version-check` (`1.0.1`); `make security GO_TAGS=gtk3` (`No vulnerabilities found`); `git diff --check`; `make web-verify` rodou `typecheck`/`lint`/`stylelint`/`null-arrays`/`test`/`i18n`/`build`/`embed-sync`/`ui-markers` **PASS** (antes das edições concorrentes abaixo); `docs-verify --defer-visual-provenance` **PASS exit 0** (325 Markdown, 33 assets) logo após o fix dos 2 links históricos.
  - **Bloqueados por edições concorrentes em andamento (não tocadas):** `web build` / `tsc` / E2Es (`FlowDraftEditor.tsx` e 6 outros `Flow*.tsx` importando `./FlowEditor.module.scss` ausente); `format` global (`AgentTerminal.tsx`); `usePushNotifications.test.tsx` (`Uint8Array` vs `ArrayBuffer`); `golangci-lint` (2 sugestões `QF1001` em `handler_terminal.go`); `handlers_git_verification_test.go` (2 subtestes após edição concorrente às `23:42:45`); e `docs-verify` posterior (`FlowPipeline.test.tsx` ausente em `evidence-map`).

## Suplemento — rodada 2 `/goal`: 5 lacunas restantes + avaliação mobile/terminal + auditoria tripla (2026-12-26T03:22Z)

Implementadas as 5 lacunas locais restantes (`U4` ícone maskable + guia de instalação PWA, `R4` verificação estruturada vinculada ao diff, `R1` `agent-terminal-follow-e2e` no CI, endurecimento de concorrência/nil em `broker.go` e `promotion.go`, e `U6`/melhorias P0/P1 de UX do terminal mobile), auditadas por dois subagentes somente leitura e pelo Nexus Claude (`claude:pessoal`), corrigidas e reconfirmadas.

- **Auditoria intermediária rodada 2:** [claude-goal-round2-confirm](../../.omx/artifacts/claude-goal-round2-confirm-20261226T031131Z.md) (2 High + 2 Medium) + 1 P1 do `Frontend PWA & Docs Verifier`.
- **Recheck pós-correção:** [claude-goal-round2-recheck](../../.omx/artifacts/claude-goal-round2-recheck-20261226T032016Z.md) convergiu com o `Backend Concurrency & Security Verifier` na colisão de chave entre pacotes em `collectLatestVerifications` (corrigida com escopo `pkg:<idx>:<id>:` / `global:` e remoção de `latestVerificationEntry.order`).
- **Confirmação final tripla (rodada 2):**
  - `Frontend PWA & Docs Verifier`: **zero defeitos concretos restantes** (`PhoneTerminalScreen.tsx` e `usePwaInstall.ts`).
  - `Backend Concurrency & Security Verifier`: **zero defeitos concretos restantes** (`handlers_git.go`, `handlers_git_verification.go`, `handlers_git_verification_test.go`).
  - Nexus Claude ([claude-goal-round2-final](../../.omx/artifacts/claude-goal-round2-final-20261226T032218Z.md)): **`Veredito: OK`**.

| Entrega / Correção rodada 2 | Arquivo(s) | Evidência |
| --- | --- | --- |
| U4 — ícone `maskable` dedicado (512×512) + guia de instalação PWA singleton entre remounts | `web/public/nexus-icon-maskable-512.png`, `web/public/manifest.webmanifest`, `web/scripts/service-worker-build-id.mjs`, `web/src/features/mobile/usePwaInstall.ts`, `InstallAppInvite.tsx`, `InstallAppInvite.test.tsx` | `ensureStoreInitialized()` + `resetPwaInstallStoreForTest()`, captura `beforeinstallprompt` entre remounts, `InstallAppInvite.test.tsx` **3/3 PASS**, Node tests **27/27** |
| R4 — verificação estruturada no diff (com `GlobalVerifications`, árvore limpa/HEAD, `missing` sem SHA, deduplicação por escopo de pacote/global) | `internal/control/web/handlers_git.go`, `handlers_git_verification.go`, `handlers_git_verification_test.go`, `web/src/typeDefs/workspace.ts`, `web/src/features/agents/PhoneDiffReview.tsx` + `.test.tsx` | `TestProjectGitDiffVerification` **12/12 PASS (-race, 43.996s)** incluindo multipacote, `GlobalVerifications`, retentativa, árvore suja e SHA vazio → `missing`; `golangci-lint` **0 issues** |
| R1 — CI `agent-terminal-follow-e2e` | `.github/workflows/ci.yml` | Step e asserção de resultado final adicionados |
| Concorrência / nil-safety em `broker.go` e `promotion.go` | `internal/control/web/broker.go`, `broker_host_lease_test.go`, `promotion.go` | Retry limitado em `NotifyRuntimeChanged`, barreiras determinísticas por canal, guarda `n == nil || accepted == nil` em `waitPromotedMission` |
| U6 & P0/P1 mobile/terminal + guarda `alreadyHandled` | `PhoneTerminalScreen.tsx` + `.test.tsx`, `TerminalKeyRow.tsx` + `.test.tsx`, `phoneTerminalViewport.ts`, `usePhoneTerminal.ts`, `PhoneTerminal.module.scss`, `AgentInboxRow.tsx`, `PhoneDiffAsk.tsx`, `terminalSuggestions.ts`, `featureAnnouncements.ts`, `locales/{pt-BR,en,es}.ts` | `^C` 1-tap no editor, `retryNow`, `acquiring`, `jump-bottom`, `clearDraft`, `TAP_DEADZONE_PX = 8`, `matchesActive` + `isTerminalMissionPending(draftKey)` em `alreadyHandled`; `PhoneTerminalScreen.test.tsx` **12/12 PASS** |

### Validação rodada 2 (2026-12-26)

| Gate | Resultado |
| --- | --- |
| `make lint-go GO_TAGS=gtk3` (rodada 2 completa) + `golangci-lint run --allow-parallel-runners ./internal/control/web` (pós-fix multipacote) | **PASS** — `0 issues` |
| `make security GO_TAGS=gtk3` + build isolado `/tmp/nexus-terminal-final-audit` | **PASS** — `No vulnerabilities found`, `go1.26.12`, contrato versão `1.0.1` |
| `go test -race -count=1 ./internal/control/web ./internal/control/host ./internal/control/protocol` (rodada 2) | **PASS** (`503.153s` / `7.650s` / `3.568s`, 0 races) |
| `go test -race -v ./internal/control/web -run '^TestProjectGitDiffVerification$'` (pós-fix multipacote) | **PASS 12/12** (`43.996s`, 0 races) |
| Web checks (rodada 2 completa: `tsc --noEmit`, `eslint src`, `stylelint`, `check:styles`, Node `27/27`, Vitest `267/267` arquivos / `1.668` testes) | **PASS** |
| Build Web final (orçamentos) | **PASS** — `dist/` **7823.9 / 8000.0 KB (2% headroom)**, `bundle.css` **449.4 / 500.0 KB (10% headroom)**, `bundle.js` `185.5 / 220.0 KB`, `nex-v2.js` `247.6 / 270.0 KB`, `nex-v2.css` `46.7 / 50.0 KB` |
| E2Es seriais (`agent-terminal-follow` `7/7`, `pwa-lifecycle` `7/7`, `mobile-flow` `22/22` em `82s` pós-fix SHA vazio) | **PASS** (inclui 3 auditorias Axe na rodada 2) |
| `git diff --check` | **PASS** |

**Ressalva de repositório fora de escopo:** `node scripts/docs-verify.mjs --defer-visual-provenance` acusa apenas 2 links quebrados (`ComposerConversation.tsx` e `ComposerInspector.tsx`) removidos por sessão concorrente em `work/`. **Gates externos restantes (`NO-GO` para release/piloto público):** aparelhos físicos iOS/Android, APNs/FCM/VAPID e microfone/STT reais, leitor de tela real, piloto com usuários e proveniência visual exact-SHA.

## Suplemento — fechamento `/goal`: 7 lacunas locais + 9 correções da auditoria tripla (2026-12-26T02:14Z)

Todas as lacunas implementáveis localmente de [EXECUTION_PLAN](pwa-review/EXECUTION_PLAN.md), desta revisão e do `recheck 3` foram implementadas, auditadas por dois subagentes somente leitura e pelo Nexus Claude (`claude:pessoal`), corrigidas e reconfirmadas.

- **Auditoria anterior (Fase B):** [claude-goal-final-verify](../../.omx/artifacts/claude-goal-final-verify-20261226T005428Z.md) convergiu com os subagentes no P1 de `sweepExpiredTerminalDrafts` sobre `mission-handled:*` e no P2 de `MISSION_ADMISSION_UNKNOWN`.
- **Confirmação final tripla (pós-correção):**
  - `Frontend PWA & Docs Verifier`: **zero defeitos concretos restantes** no escopo frontend/PWA/docs.
  - `Backend Concurrency & Security Verifier`: **zero defeitos concretos restantes** no escopo backend.
  - Nexus Claude ([claude-goal-final-confirm](../../.omx/artifacts/claude-goal-final-confirm-20261226T020433Z.md)): **`nenhum achado concreto restante no escopo revisado`**. Ressalvas não bloqueantes: `time.Sleep(25ms)` no teste `broker_host_lease_test.go` e janela estreita não reproduzida se o estado do agente for removido e recriado durante `NotifyRuntimeChanged` (`current != state`).

| Correção final | Arquivo(s) | Evidência |
| --- | --- | --- |
| P1 — `sweepExpiredTerminalDrafts` sobrescrevia `mission-handled:*` como rascunho legado | `web/src/features/mobile/terminalDraft.ts`, `terminalDraft.test.tsx` | Ramo explícito para `HANDLED_MISSION_PREFIX` preserva arrays válidos e remove entradas malformadas/vazias; teste simula recarga (`vi.resetModules()`) |
| P2 — `BLOCKED` + `MISSION_ADMISSION_UNKNOWN` gravava dedup permanente | `web/src/features/mobile/PhoneTerminalScreen.tsx`, `PhoneTerminalScreen.test.tsx`, `web/src/nexus/AgentTerminal.tsx` | `isSettledOutcome` exclui `MISSION_ADMISSION_UNKNOWN`; teste cobre `MISSION_ADMISSION_UNKNOWN` → `PROMOTED` com mesmo `admissionId` |
| P3 — documentação de armazenamento local do endpoint Web Push | `docs/product/remote-access.md` | Esclarece indexação por hash e omissão em logs vs. persistência local em `push.json` apenas para entrega |
| P3 — `notificationclick` garante mesma origem + cobertura ampliada do SW | `web/public/sw.js`, `web/scripts/service-worker-push.node-test.mjs` | Valida `parsedTarget.origin === self.location.origin` com fallback para `/`, preserva query/hash em `nexus:open-route`; testes de URL cross-origin, cliente oculto e ausência de `applicationServerKey` (3/3) |
| P3 — limpeza de `missionOutcomes`/`missionMeta` sob `state.runtimeChangeMu` | `internal/control/web/broker.go` | `NotifyRuntimeChanged` serializa limpeza e atualização sob `state.runtimeChangeMu` (inclusive `!ok` e `current != state`) |
| P3 — teste determinístico de desfecho zero-conexões + troca de runtime | `internal/control/web/broker_host_lease_test.go` | Substituiu loop de 1 s por verificação sob `runtimeChangeMu` e limpeza de desfecho `rt-3` antes de `rt-4` |
| P3 — não segurar `inputMu` durante `PublishMissionAdmissionStatus` | `internal/control/web/handler_terminal.go` | Libera `inputMu` em `startPromotion` e `processTerminalInput`, limpa `pendingPromotion` antes de `startPromotion` em `answerPromotion` e chama `requestCancel(false)` antes de liberar |
| P3 — rejeitar caracteres de controle em `NEXUS_VAPID_SUBJECT` + testes de guarda em `ReleaseAttentionOperation` | `internal/control/web/push.go`, `push_test.go`, `internal/nexus/runtime_attention_retry_test.go` | `unicode.IsControl` checado antes de `TrimSpace` (`\x07`, `\x0bcontact`, `\x0b`); `TestReleaseAttentionOperationGuards` cobre `Submitted`, `Uncertain`, `Digest`, `Expectation` e `Pending` |
| Virada UTC — datas fixas em `TestCCUsageConsentAndDeduplication` | `internal/control/web/handlers_ccusage_test.go` | Datas dinâmicas UTC (`-3d`, `-2d`) dentro de `?days=7` e fora de `?days=1` |

### Validação final (2026-12-26)

| Gate | Resultado |
| --- | --- |
| `make quality GO_TAGS=gtk3` (sysroot GTK3) | **PASS** — Prettier limpo, `golangci-lint` 0 issues, `go test ./...`, Vitest **258/258 arquivos (1.597 testes)**, contrato de versão `1.0.1` |
| `make security GO_TAGS=gtk3` | **PASS** — `No vulnerabilities found` |
| Build isolado `/tmp/nexus-terminal-final-audit` | **PASS** — `IAPro Nexus dev (linux/amd64, go1.26.12)` |
| `go test -race -count=1` (5 pacotes) | **PASS sem races** — `web` (`497.8s`), `host` (`16.2s`), `protocol` (`3.6s`), `nexus` (`1124.4s`); em `store` houve 0 races e `TestCostLedgerTenThousandObservationReconciliationUnderBudget` estourou apenas o orçamento wall-clock não-race sob `-race` (`1m22s` vs `1m0s`), passando **7.27s** sem `-race` |
| `make web-verify` | **PASS 10/10** — [FRONTEND_2026-12-26T01-54-58Z](FRONTEND_2026-12-26T01-54-58Z.md) (`dist/` **7824.1/8000.0 KB (2% headroom)**, `bundle.css` **477.9/500.0 KB (4% headroom)**, `bundle.js` 185.5/220.0 KB, `nex-v2.js` 247.6/270.0 KB, `nex-v2.css` 46.7/50.0 KB no build final E2E) |
| Node tests (incl. SW push) | **PASS 27/27** |
| E2E Agent Terminal | **PASS 7/7** |
| E2E PWA lifecycle | **PASS 7/7** |
| E2E mobile flow (incl. 3 auditorias Axe) | **PASS 22/22** em `93s` — inbox `390×844`, terminal `320×400` (exclui `.xterm-helper-textarea` e medidor offscreen `body > div[style*="top: -50000px"]` do xterm) e diff review + ask form `390×844` |
| `docs-verify --defer-visual-provenance` + `git diff --check` | **PASS** — 325 Markdown, 33 assets; `docs-verify` padrão segue **BLOCKED** por proveniência visual exact-SHA em worktree dirty |

**Gates externos restantes (`NO-GO` para release/piloto público):** aparelhos físicos iOS/Android, entrega real APNs/FCM/VAPID e microfone/STT reais, leitor de tela real, piloto com usuários e proveniência visual exact-SHA no SHA publicado.

## Suplemento — fechamento da revisão final e três rodadas de recheck via Nexus Claude (2026-12-25T21:47Z)

Retomada da sessão interrompida em `release/v1.0.0` @ `dbd4a028` (worktree compartilhada dirty preservada). Os achados de [claude-terminal-final-review](../../.omx/artifacts/claude-terminal-final-review-20261225T185452Z.md) e dos rechecks subsequentes ([recheck 1](../../.omx/artifacts/claude-terminal-final-recheck-20261225T210941Z.md), [recheck 2](../../.omx/artifacts/claude-terminal-final-recheck2-20261225T213302Z.md) e [recheck 3](../../.omx/artifacts/claude-terminal-final-recheck3-20261225T214720Z.md)) foram tratados e verificados. Veredito final do Claude em `recheck 3`: **nenhum achado concreto restante no escopo revisado**.

| Achado | Origem | Disposição | Evidência |
| --- | --- | --- | --- |
| Resposta de atenção descartada como enviada / `CmdInput` sem lease | `185452Z` (P1) + qualidade local | **Corrigido:** `CmdRespondToAttention` entrega respostas validadas sem roubar o lease; `CmdInput` sem `RequireLease` recusa outro writer e observers anexados (`sh.terminalObservers[conn]`, mesmo com `activeWriter == nil`) com `LEASE_NOT_HELD` e propaga erro de escrita. | `control_rpc.go:439`, `host_test.go:741`, `TestObserverAttachDoesNotClaimTheImplicitHostLease` |
| Reconexão durante admissão de Mission sem cancelamento nem desfecho | `185452Z` (P2) + race `-count=20` | **Corrigido:** broker compartilha estado/desfecho e `mission_cancel` entre conexões; `SetMissionAdmissionCancel` e `Ctrl+C` publicam `MISSION_ADMISSION_CANCEL_REQUESTED` antes de `cancel()`; `PublishMissionAdmissionStatus` impede sobrescrever desfecho terminal ou rebaixar `CANCEL_REQUESTED`; helper `terminalAdmissionWebSocketPair` aguarda `Writer(agentID)`. | `broker.go`, `handler_terminal.go`, `TestTerminalMissionAdmissionCanBeCancelledFromAnotherConnection` (20/20 `-race`) |
| Prefixo RPC literal retinha `Ctrl+C`/`Ctrl+U` | `185452Z` (P3) | **Corrigido:** flush imediato em `\x03`/`\x15` no parser attached. | `control_rpc.go:217`, `control_rpc_stream_test.go` |
| `forwardInput` continuava após falha de segmento | `185452Z` (P3) | **Corrigido:** laços param no primeiro segmento rejeitado, alinhados ao ADR. | `handler_terminal.go`, `ADR-20261225-TERMINAL-PROMPT-DELIVERY.md` |
| Chaves `tour.*` ausentes para `mission-admission-recovery` | qualidade local | **Corrigido:** `featureTourDefinitions.ts` usa `tour.terminalMissionRecovery*` com traduções PT-BR/EN/ES, preservando `discovery.*` em `featureAnnouncements.ts`. | `featureTour.test.ts`, `featureTourAnchors.test.ts`, `featureAnnouncements.test.ts` |
| Desfecho perdido se último cliente desconecta antes do fim da admissão | `recheck 1` (P2-1) | **Corrigido:** `nextMissionGen` monotônico global e `missionMeta`/`missionOutcomes` fora de `b.agents`, retendo o desfecho após `EndMissionAdmission` com 0 conexões. | `TestBrokerRetainsMissionOutcomeAcrossFullDisconnectAndReplaysOnReconnect` |
| Desfecho antigo reaplicado em toda conexão nova | `recheck 1` (P2-2) | **Corrigido:** TTL de 5 min em `missionOutcomes`, limpeza em `NotifyRuntimeChanged`, `SetRuntimeID` antes do replay, `admission_id` único e dedup persistida/limitada no celular e desktop. | `TestBrokerClearsAndExpiresRetainedMissionOutcome`, `PhoneTerminalScreen.test.tsx`, `agentTerminalModel.test.ts` |
| `RespondToAttention` consumia revisão em host legado (`unknown command`) | `recheck 1` (P3) | **Corrigido:** `ValidateHostBinaryCompatibility` antes do claim, `ReleaseAttentionOperation` apenas para claim `Pending` em `unknown command`, HTTP `409` sem fallback para `CmdInput`. | `TestAttentionResponseLeavesRevisionAvailableOnUnknownCommandHost`, `TestAttentionResponseRejectsIncompatibleHostBinaryBeforeClaim` |
| `admission_id` colidia após reinício do servidor | `recheck 2` (P2-A) | **Corrigido:** `ensureBootIDLocked()` gera `bootID` aleatório de 128 bits (`crypto/rand`) por broker dentro de `b.mu.Lock()`, formando `mission-<bootID>-<gen>`. | `TestBrokerAdmissionIDIsUniqueAcrossBrokerRestarts` |
| Troca de runtime durante admissão ativa filtrava o desfecho | `recheck 2` (P2-B) | **Corrigido:** `NotifyRuntimeChanged` atualiza `missionMeta[agentID].runtimeID = newRuntimeID` nos dois blocos com lock enquanto há admissão ativa. | `TestBrokerDeliversMissionOutcomeAfterRuntimeChangeDuringAdmission` |
| Checagem de binário quebrava repetição idempotente após upgrade | `recheck 2` (P3) | **Corrigido:** `ValidateHostBinaryCompatibility` movido para dentro de `if sess.AttentionSubmittedRevision != expected.Revision`. | `TestAttentionResponseIdempotentReplaySucceedsAfterHostBinaryUpgrade` |

### Validação final após todas as correções

| Gate | Resultado |
| --- | --- |
| `make quality GO_TAGS=gtk3` (sysroot GTK3) | **PASS** — Prettier limpo, `golangci-lint` 0 issues, `go test ./...`, Vitest **253/253 arquivos (1.573 testes)**, contrato de versão `1.0.1` |
| `make security GO_TAGS=gtk3` | **PASS** — `No vulnerabilities found` |
| Build isolado `/tmp/nexus-terminal-final-audit` | **PASS** — `go1.26.12`, sem instalação local |
| Go `-race` direcionado (`web`, `host`, `protocol`, `nexus`, `store`) | **PASS** — zero `DATA RACE` (`web` 29.0s, `host` 1.7s, `protocol` 1.0s, `nexus` 29.4s, `store` 7.8s) |
| `make web-verify` | **PASS 10/10** — [FRONTEND_2026-12-25T21-41-31Z](FRONTEND_2026-12-25T21-41-31Z.md) (`dist/` 7833.6/8000.0 KB, `bundle.css` 483.5/500.0 KB, `bundle.js` 185.5/220.0 KB, `nex-v2.js` 247.6/270.0 KB, `nex-v2.css` 46.7/50.0 KB) |
| E2E Agent Terminal | **PASS** — 7 checks |
| E2E PWA lifecycle | **PASS 7/7** |
| E2E mobile flow | **PASS** — 21 checks (reexecutado isolado em 76s após timeout de margem de 12s sob carga no passo `slow Mission admission`) |
| `docs-verify --defer-visual-provenance` | **PASS** — 325 Markdown e 33 assets; `docs-verify` padrão segue **BLOCKED** por proveniência visual exact-SHA da worktree dirty |
| `git diff --check` | **PASS** |

Limitações reais registradas no `recheck 3`: Claude não executou testes/build/race; não revisou o frontend completo nesta última passada; duas janelas estreitas não reproduzidas permanecem documentadas (entre os dois locks de `NotifyRuntimeChanged` e entre `EndMissionAdmission` e publicação do desfecho). Validações externas (iOS/Android físicos, microfone/STT/VAPID/Connect reais, leitor de tela, piloto e proveniência visual exact-SHA) seguem pendentes: release/piloto permanece **NO-GO**.

## Suplemento — red-team pós-correção via Nexus Claude (2026-12-25T17:47Z)

O Nexus Claude releu o estado atual e identificou um P1, dois P2 e cinco P3. O parecer completo, prompt e saída literal estão em [claude-terminal-postfix-review](../../.omx/artifacts/claude-terminal-postfix-review-20261225T173304Z.md).

| Achado | Disposição | Evidência |
| --- | --- | --- |
| Desconexão cancelava admissão depois de limpar a linha | **Corrigido:** contexto de admissão tem timeout próprio e sobrevive à desconexão comum; cancelamento explícito/revogação continuam ativos. | `TestTerminalMissionAdmissionSurvivesWebSocketDisconnect` |
| ACK depois de `CANCELLED` apagava o prompt de recuperação desktop | **Corrigido:** recibo vira `acknowledged`, mas o texto de recuperação continua até reinserção ou descarte. | `shouldClearInitialPromptRecoveryOnAck` e teste unitário do modelo |
| Escrita WebSocket lenta bloqueava a leitura de respostas RPC | **Corrigido:** fila limitada de 128 frames e writer separado; overflow fecha o stream para permitir replay do histórico. | `TestTerminalOutputBackpressureDoesNotBlockControlResponseDispatch`, `TestTerminalOutputQueueStopsWhenBackpressureExceedsBound` |
| Observer podia readquirir lease implícito após acquire/release explícito | **Corrigido:** identidade observer é mantida durante o ciclo de lease da conexão. | `TestObserverAttachDoesNotClaimTheImplicitHostLease` |
| Texto literal começando com prefixo RPC podia engolir request seguinte | **Corrigido:** parser do host ressincroniza no marcador seguinte e preserva o prefixo digitado como entrada do PTY. | `TestAttachedStreamResynchronizesAfterTypedRPCPrefix` |
| Falha antes de conectar ao runtime virava `DELIVERY_UNKNOWN` | **Corrigido:** `ErrPromptNotSent` separa falha de dial de falha ambígua após conexão. | `TestSubmitPromptDialFailureIsKnownNotSent`, `TestAskAgentDistinguishesKnownNotSentFromAmbiguousSubmitFailure` |
| ACK descrito como se provasse processamento pelo provider | **Corrigido no contrato:** confirma aceitação/consumo pelo pipeline Nexus, não execução pelo PTY/provider. | comentários em `handler_terminal.go` e `terminal_input_receipts.go`; ADR atualizado |
| Retenção dos recibos duráveis não tem prazo | **Adiado com justificativa:** apagar recibos pode permitir replay de um ID antigo. Exige contrato de retenção, política de replay e medição de crescimento; não apagar dados automaticamente nesta rodada. | decisão registrada no ADR |

### Validação após estas correções

| Gate | Resultado |
| --- | --- |
| `make quality GO_TAGS=gtk3` com sysroot GTK disponível | **PASS** — Go `./...`, `staticcheck` 0 issues, format/lint/typecheck, 247 arquivos e 1.548 testes Web, contrato de versão |
| `make security GO_TAGS=gtk3` | **PASS** — `No vulnerabilities found` |
| Build Go em `/tmp/nexus-terminal-postfix-audit` e `--version` | **PASS** — `go1.26.12`, sem instalação local |
| Go race direcionado (`web`, `host`, `protocol`, `nexus`, `store`) | **PASS** — testes de Mission, lease, parser, recibos e envio; não equivale a race integral do repositório |
| E2E Agent Terminal | **PASS** — seis checks |
| E2E PWA lifecycle | **PASS 7/7** |
| E2E mobile flow | **PASS** — 21 checks, incluindo terminal lento, cancelamento e recuperação de Mission |
| `docs-verify --defer-visual-provenance` | **PASS** — 325 Markdown e 33 assets; docs-verify padrão **BLOCKED** por manifesto visual stale e mudanças locais sem certificação exact-SHA |
| `git diff --check` | **PASS** |

Os E2Es foram executados serialmente porque compartilham `web/dist` e o embed gerado. Nenhuma mudança foi commitada, enviada, mesclada ou publicada. Proveniência visual exact-SHA continua **BLOCKED**; o E2E mobile usa Chromium e ditado simulado, sem aparelho físico, microfone/STT real, usuário piloto ou confirmação de adoção.

## Resultado

A revisão do Nexus Claude encontrou defeitos reproduzíveis na recuperação de prompt e no teste de cache PWA; uma revisão independente encontrou mais dois riscos P1 de entrega móvel. Sete achados/correções desta rodada estão cobertos. O servidor reserva IDs duravelmente no SQLite antes de escrever no PTY. O banco não salva o prompt em texto, mas o digest SHA-256 ainda pode ser comparado contra palpites se o banco for copiado; ele não deve ser tratado como anonimização.

## Mudanças

1. **Prompt reinserido:** `AgentTerminal.tsx` marca o recibo automático como `discarded` quando a pessoa passa a usar o texto recuperado no terminal, e a superfície remove os campos iniciais do layout. O texto inserido segue como entrada manual sem ID automático.
2. **ACK perdido:** `AgentTerminal.tsx` mostra recuperação imediatamente na queda do WebSocket; sem ACK, timeout de 10 segundos mostra a mesma recuperação. ACK recebido limpa o timer. Nenhum caminho faz replay automático.
3. **Deduplicação entre navegadores:** `0059_terminal_input_receipts.sql`, `terminal_input_receipts.go` e `handler_terminal.go` reservam `(agent_id, input_id)` antes da escrita. Só `input_ack` persistido muda o estado. Payload diferente com o mesmo ID é rejeitado; o banco não guarda o texto do prompt.
4. **Teste PWA:** `e2e-pwa-lifecycle.mjs` consulta CacheStorage diretamente. O E2E confirma o lazy chunk antigo no CacheStorage antes de instalar a nova versão.
5. **Isolamento de teste Go:** `TestMaestroAdmission` em `maestro_admission_test.go` fixa `NEXUS_MAESTRO_BIN` no fixture sintético para que um CLI instalado no host não substitua o binário de teste.
6. **P1 — ID móvel após reload:** `phoneTerminalConnection.ts` gera namespace criptográfico de 128 bits com `crypto.getRandomValues` e acrescenta contador local. Um novo componente/reload não reutiliza `in-1` nem recebe ACK de entrada anterior.
7. **P1 — resultado de escrita ambígua:** recibo duplicado `pending` não recebe `input_rejected`; o celular termina `unconfirmed` e conserva o texto. Se o PTY recebeu bytes mas SQLite falha ao atualizar para `acknowledged`, `handler_terminal.go` registra o erro e não envia nenhum outcome. Não há retry automático.

## Validação

| Gate | Resultado | Evidência |
| --- | --- | --- |
| Web: format, TypeScript, ESLint, Stylelint, arrays nulos, testes, i18n, build, embed e markers | **PASS 10/10**; 247 arquivos e 1547 testes Vitest | [FRONTEND_LATEST](FRONTEND_LATEST.md) |
| E2E Agent Terminal | **PASS**; prompt rejeitado e reinserido, perda de ACK, timeout, reconexão e prompt inicial sem replay | `npm --prefix web run test:e2e:agent-terminal-follow` |
| E2E PWA lifecycle | **PASS 7/7**; cenário de segunda aba lê CacheStorage diretamente | `npm --prefix web run test:e2e:pwa-lifecycle` |
| E2E terminal móvel | **PASS 14 fluxos**; digitação direta, editor, ditado simulado, draft, prompt de Mission, erro preservado e jornada de revisão no mobile | `npm --prefix web run test:e2e:mobile-flow` |
| Go completo (estado anterior à última delta) | **PASS** com `make test-go`, `gtk3` e HOME/XDG temporários | `/tmp/nexus-test-go-final-confirmed-20261225.log` e `.status` (status 0) |
| Go `store` + `control/web` sem cache, após última delta | **PASS** | `go test ./internal/nexus/store ./internal/control/web -count=1` |
| Race das reservas e outcomes, após última delta | **PASS** | `go test -race -p 1 -timeout=5m ./internal/nexus/store ./internal/control/web -run 'TestTerminalInputReceipt|TestTerminalHub(InputReceipt|WithholdsOutcome|ReceiptClaim)' -count=1` |
| Teste Go de falha do ACK persistente e política de claims | **PASS** | `TestTerminalHubWithholdsOutcomeWhenAckPersistenceFails`, `TestTerminalHubReceiptClaimOutcomesAreConservative` |
| Unidade móvel: ID novo por instância | **PASS** | `src/features/mobile/phoneTerminalConnection.test.ts` |
| `make lint-go` | **PASS**, zero issues, com sysroot GTK3 temporário | `PKG_CONFIG_SYSROOT_DIR=/tmp/nexus-usage-builddeps-DOYPhU/sysroot` e `PKG_CONFIG_PATH` em `usr/lib/x86_64-linux-gnu/pkgconfig:usr/share/pkgconfig` |
| `make security` | **PASS**, nenhuma vulnerabilidade encontrada | executado com o mesmo sysroot GTK3 temporário |
| Documentação sem certificação visual | **PASS**, 325 Markdown e 33 assets | `node scripts/docs-verify.mjs --defer-visual-provenance` |
| Proveniência visual padrão | **BLOCKED** | `node scripts/docs-verify.mjs` informa manifesto visual desatualizado para mudanças locais associadas a `35f41b6c`; não foi inventada captura nem SHA |

O relatório Web atualizado de 15:24Z passou build e embed-sync. O budget global fica em 7842,7/8000 KB e CSS em 493,8/500 KB; `bundle.js` 185,5/220 KB, `nex-v2.js` 247,6/270 KB e `nex-v2.css` 46,7/50 KB. A margem global e CSS é curta e deve ser acompanhada.

## Limites e riscos restantes

- A suíte Go completa passou sem race detector. Uma tentativa anterior de race amplo, com timeout padrão de 10 minutos, expirou em pacotes não relacionados. Os testes race específicos desta alteração passaram; não declaro a suíte race integral validada.
- Chrome/Playwright validou os fluxos automatizados; ditado foi simulado no E2E. Não houve homologação em aparelhos iOS/Android, leitor de tela, microfone/STT real, VAPID real, Nexus Connect real ou piloto com usuários.
- O gate de proveniência visual segue bloqueado porque a worktree já contém alterações visuais locais sem manifesto certificável para o SHA. O artefato visual deve ser produzido e aprovado no SHA exato antes de publicação.
- A consulta adicional ao Claude sobre o desenho da deduplicação terminou sem resposta após o Nexus reportar quota não confirmada e limite de turnos. A implementação foi revisada no código e verificada por testes locais; a limitação consta no artefato Claude.
- O E2E terminal inicialmente falhou quando foi executado em paralelo com o E2E PWA: ambos reconstruíram `web/dist` e o embed compartilhado, causando `ENOENT`. PWA passou e o E2E terminal passou ao ser repetido sozinho; não classificar a primeira falha como regressão funcional.
- Digest SHA-256 não é anonimização. Com cópia do banco, prompts curtos/previsíveis podem ser testados por dicionário offline; um HMAC exigiria chave estável fora do mesmo banco e não há contrato de chave instalado para isso.
- A revisão independente final foi repetida após as correções e não encontrou bloqueadores novos; verificou o namespace aleatório de 128 bits por conexão, pending sem resposta e falha de persistência do ACK sem outcome frame.

## Veredito

- **Technical readiness local:** **CONDITIONAL GO** — build, testes funcionais críticos, lint e security passaram; a proveniência visual e o race integral seguem pendentes.
- **Product readiness:** **NEEDS VALIDATION** — validação técnica não substitui teste em aparelhos, providers reais ou usuários.
- **Direção estratégica:** **REFINE** — manter a proposta atual e continuar reduzindo risco de entrega e recuperação. Não há evidência nesta revisão para pivot ou reescrita.
- **Release/piloto:** **NO-GO por enquanto** até resolver o gate visual do SHA exato e concluir homologações externas necessárias.

## Como repetir os gates centrais

```bash
make web-verify
npm --prefix web run test:e2e:agent-terminal-follow
npm --prefix web run test:e2e:pwa-lifecycle
go test ./internal/nexus/store ./internal/control/web -count=1
go test -race -p 1 -timeout=5m ./internal/nexus/store ./internal/control/web -run 'TestTerminalInputReceipt|TestTerminalHubInputReceipt' -count=1
```

Lint, security e `make test-go` devem usar o sysroot GTK3 temporário existente em `/tmp/nexus-usage-builddeps-DOYPhU/sysroot`; não instalar dependências de sistema como parte da repetição.
