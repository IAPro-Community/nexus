# Gate G0 Report — Phase P0 (NEX-00)

- **Baseline SHA:** `8d1f1592ce8c4b12afa66585232ff2d09bd41d93`
- **Platform Tested:** Linux (`x86_64`, Ubuntu 25.10, kernel `6.17.0-23-generic`, GNOME Wayland + XWayland `:0`, WebKitGTK `2.52.3`, GTK3 `3.24.50`, VMware SVGA II Adapter, 8 cores / 60 GiB RAM)
- **Verdict:** **PASS (Linux Foundation)** / **BLOCKED (`Windows`, `macOS` — no native test hardware on this host)** / **BLOCKED (`e2e-hud`, `e2e-companion-lab` baseline regression recorded)**

## Gate G0 Checklist

| Criterion | Status | Evidence |
|---|---|---|
| Reconcile source & branches without mutating dirty `/projetos/nexus` | **PASS** | `BASELINE.md` §2; `/projetos/nexus` `git status --short` preserved untouched; isolated worktree `/projetos/worktrees/nex-2-foundation` created |
| Identify installed binary/version/OS/compositor/WebKit/DPI | **PASS** | `BASELINE.md` §1 (`nexus` 1.0.1 `bff681fd`, `nexus-hud` 1.0.1 `bff681fd`, Wails `v3.0.0-beta.25`, WebKitGTK `2.52.3`, GTK3 `3.24.50`, GNOME Wayland) |
| Reproduce Linux HUD memory/clipping/motion/race defects | **PASS** | Live `nexus-hud` process tree measured at `~728 MiB` RSS / `~447 MiB` PSS (`WebKitWebProcess` `~354 MiB` PSS); code-level races and `SetHUDBubbleVisible` resize mutations documented in `BASELINE.md` §4 |
| Produce Capability Ledger | **PASS** | `CAPABILITY_LEDGER.md` covers all 17 domains with decisions, owners, callers, files, and tests |
| Feature flag default OFF + mutual exclusion + rollback contract | **PASS** | `FeatureNexV2` and `NexV2Enabled` in `internal/nexus/feature_flags.go`, the desktop gate in `internal/desktop/nex_v2_mode.go`, and focused unit tests |
| Baseline unit tests & visual lock verification | **PASS** | Go unit/race tests PASS; `npm --prefix web run typecheck` PASS; Web HUD Vitest 16/16 files (97 tests) + node-test 8/8 PASS; `verify-nex-identity-lock.mjs` PASS (`FROZEN`) |
| Baseline Playwright HUD E2E (`e2e-hud`, `e2e-companion-lab`) | **FAIL (Baseline)** | Both fail on `8d1f1592` because `NexusHud.tsx:171` gates `getAttention()` behind `COMPOSER_FLOW_ENABLED` (default OFF); captures archived in `e2e-hud/` & `companion-lab/` |
| Native Windows & macOS validation | **BLOCKED / UNVERIFIED** | No physical Windows or macOS machine available on this Linux host |

## Remediation & Next Step
1. Hand back for Gate G0 plan review (`enter_plan_mode`).
2. Proceed to **P1 (NEX-01)**: build the lightweight Wails v3 HUD entrypoint (`DEV` / `NEX_V2` flagged) isolating avatar bounds and animation clock from Workspace OS and fixing the 60 FPS / bubble-resize / startup-race defects.
3. **Resolved during P2/P3 parity work.** `NexusHud.tsx` now fetches `getAttention()` from `refresh` independently of `COMPOSER_FLOW_ENABLED`; that flag gates only the `currentMission` projection. The baseline failure remains historical, while P3 Guardian E2E evidence records authenticated Attention data and zero page, console, or request errors in `p3-guardian/summary.json`.

The `e2e-hud` and `e2e-companion-lab` failures above describe the original baseline SHA `8d1f1592`, not the current P2/P3 implementation. The later passing evidence does not change that historical result.

---

# Gate G1 Report — Phase P1 (NEX-01)

- **P0 Commit SHA:** `fb22bbb777f5cb26eb83954373706664823ae569`
- **Platform Tested:** Linux (`x86_64`, Ubuntu 25.10, Chromium Playwright lab + isolated `Xvfb :97` / `dbus-run-session` native GTK3/WebKitGTK `2.52.3` run)
- **Verdict:** **PASS (Linux Lab & ADR)** / **BLOCKED (`Windows`, `macOS` native hardware)** / **BLOCKED (`owner_visual_approval` in `RELEASE_READINESS.json`)**

## Gate G1 Checklist

| Criterion | Status | Evidence |
|---|---|---|
| Single selected runtime & reproducible ADR | **PASS** | `RENDERER_ADR.md` selects Wails v3 isolated `/nex-v2.html` entrypoint (`7.8 KB` minified CSS, `264.4 KB` JS, zero Workspace chunks/SW); Qt Quick/QML evaluated and deferred |
| Approved locked `NEX-ID-v1` artwork & fallback | **PASS** | `NexRigCanvas` renders `/nex/hybrid-v1/` layers with `/nex/hud-32bit/nex-idle-atlas-128.png` fallback; `verify-nex-identity-lock.mjs` PASS (`FROZEN`); `export-nex-art.test.mjs` PASS |
| Zero clipping over all motions / presets / DPIs | **PASS** | `nexEnvelope.test.ts` sweeps 9 expressions × 24 time samples × orbit blends × presets (`128`/`160`/`192`) × DPI (`1`–`2`); `e2e-nex-v2-lab.mjs` verifies `edgeClip=0` across all 5 moods |
| Zero movement-driven window resize | **PASS** | Fixed square viewport presets in `nex_v2_geometry.go` + `MinWidth==MaxWidth` in `nex_v2.go`; `e2e-nex-v2-lab.mjs` measured `resizeCountDelta=0` |
| Motion contract (5 moods, 8 behaviors, single clock, reduced-motion pause) | **PASS** | `nexBehaviorState.test.ts`, `nexMotionClock.test.ts`, and `p1-lab/p1-lab-metrics.json` (`155ms` paint, `20 FPS` idle, `16.8ms` p95 interactive, `0` stutters `>100ms`, `0` frames under reduced-motion) |
| Baseline benchmark budgets / documented exception | **PASS (with exception)** | `WebKitWebProcess` PSS dropped `353.6 MiB -> 202.9 MiB` (`-43%`); Linux WebKitGTK platform baseline exception (`> 60 MiB`) explicitly documented in `RENDERER_ADR.md` |
| Native Windows/macOS & final owner visual approval | **BLOCKED** | No physical Windows/macOS devices on this Linux host; `RELEASE_READINESS.json` stays `BLOCKED (2/11)` |

---

# Gate G2 Report — Phase P2 (NEX-02)

- **P1 Commit SHA:** `f80151e758c4a8237898a78d4c88b9acb57037d9`
- **Platform Tested:** Linux (`x86_64`, Ubuntu 25.10, Go `-race` unit tests + Chromium Playwright fixture server against `bin/nexus`)
- **Verdict:** **PASS (Linux Presence & 100-Cycle Stability)** / **BLOCKED (`Windows`, `macOS` native hardware)** / **PENDING (`72h soak` before R1 promotion)**

## Gate G2 Checklist

| Criterion | Status | Evidence |
|---|---|---|
| Go lifecycle supervisor, tray menu & state isolation | **PASS** | `internal/desktop/nex_v2_lifecycle.go`, `nex_v2_controller.go`, `cmd/nexus-hud/nex_v2.go`; persists `nex-v2-state.json` without mutating `hud-window-state.json`; `go test -tags=gtk3 -race -count=1 ./internal/desktop/... ./cmd/nexus-hud/...` PASS |
| Bounded native surface transitions (`panelOpen` / `compactBar` / `preset`) | **PASS** | `ResolveNexV2SurfaceRect` + `TestNexV2ControllerSurfaceRectTransitions` + `TestNexV2WindowOptionsFixedBoundsAndTransparentChrome` PASS (`440x540` panel, `360x56` compact bar, fixed square preset collapsed) |
| Lazy panel code-splitting & latency budgets | **PASS** | `web/scripts/build.mjs` emits `dist/nex-v2-chunks/NexInteractionPanel-MMPEGD4W.js` (`6.5kb`); `e2e-nex-v2-presence.mjs` verified `initialPanelChunks: 0`, `postOpenPanelChunks: 1`, `panelOpenColdMs: 13.5` (`<= 1500ms`), `panelOpenWarmMs: 0.9` (`<= 500ms`) |
| 3-tab panel, separate settings, avatar-hidden compact bar & DND | **PASS** | `NexInteractionPanel` (`Chat` \| `Resources` \| `Attention` tabs + `ArrowLeft`/`ArrowRight`/`Escape` focus restore), `NexSettingsDrawer`, `NexCompactBar`, `NexNotificationBubble`; verified in `NexPresenceApp.test.tsx` (6 tests) & Playwright |
| Honest `UNKNOWN`/`STALE` quota & Core-offline handling | **PASS** | Missing quotas show `UNKNOWN` (never `0%`); HTTP `503` renders `[data-nex-offline-banner]` and switches avatar mood to `offline` |
| 100-cycle stability without errors or geometry drift | **PASS** | `e2e-nex-v2-presence.mjs` executed 100 cycles (`204` panel toggles, tabs, settings, hide/show avatar, compact bar, DND): `pageErrors: 0`, `consoleErrors: 0`, `requestFailures: 0`, avatar stayed `160x160` |
| 72h continuous desktop soak | **PENDING_BEFORE_R1_PROMOTION** | Not executed in single-session P2 gate; required before R1 promotion |
| Native Windows & macOS validation | **BLOCKED** | No physical Windows or macOS hardware on this Linux host |

---

# Gate G3 Report — Phase P3 (NEX-03) & Slice R1 (Foundation + Guardian)

- **P2 Commit SHA:** `ec012135`
- **Platform Tested:** Linux (`x86_64`, Ubuntu 25.10, Go `-race` test suites + Chromium Playwright against `bin/nexus`)
- **Verdict:** **PASS (Linux Foundation + Guardian Parity, Zero LLM Required)** / **BLOCKED (`Windows`, `macOS` native hardware)** / **PENDING (`72h soak` before R1 promotion; Legacy retirement remains blocked until P8)**

## Gate G3 & Slice R1 Checklist

| Criterion | Status | Evidence |
|---|---|---|
| Canonical read-only Model Catalog Watch (no external CLI probes) | **PASS** | `internal/nexus/model_catalog_watch.go` + `_test.go` (`ADDED`, `REMOVED`, `DEPRECATED`, `DEFAULT_CHANGED`, `UNKNOWN_SOURCE`, idempotent re-observation, persistence reload, `UNKNOWN`/`STALE`/`FRESH`, `-race` PASS) |
| Cursor-indexed event stream, fingerprint dedupe & notification policy | **PASS** | `internal/nexus/nex_event_stream.go` + `_test.go` (`Since(cursor)` replay & `ReplayTruncated`, DND/quiet-hours suppression, burst cap, `-race` PASS) |
| Authenticated HTTP endpoints (`/api/v1/nex/events`, `/api/v1/nex/models/watch`) & Privacy Mode persistence | **PASS** | `internal/control/web/handlers_nex_stream.go`, `handlers_nex_stream_test.go`, `routes.go`; `internal/desktop/nex_v2_controller.go` `SetPrivacyMode`; `e2e-nex-v2-guardian.mjs` confirms `401` unauth / `200` auth |
| Multi-window quotas, resets, honest `UNKNOWN`/`STALE`, Cost evidence & unified Attention parity without LLM | **PASS** | `NexResourcesTab`, `NexAttentionTab`, `NexSettingsDrawer`, `NexNotificationBubble`, `NexPresenceApp`; `NexGuardianParity.test.tsx` (21/21 Vitest files, 113 tests + 8 node-tests PASS) |
| Guardian Playwright E2E + no regression in P1 Lab or P2 100-cycle suite | **PASS** | `e2e-nex-v2-lab.mjs` PASS (`670ms` load, `328.9ms` paint); `e2e-nex-v2-presence.mjs` 100-cycle PASS (`5.9ms` cold, `1.1ms` warm, `0` errors); `e2e-nex-v2-guardian.mjs` PASS (`privacyMode=true`, `eventRevision=1`, `FRESH`, `0` errors) |
| 72h continuous desktop soak & native Windows/macOS QA | **PENDING / BLOCKED** | Windows/macOS hardware unavailable (`BLOCKED`); 72h soak required prior to Slice R1 opt-in promotion; legacy HUD remains untouched until P8 |

---

# Gate G4 Report — Phase P4 (NEX-04)

- **P4 Commit SHA:** `4e0a3afe`
- **Platform Tested:** Linux (`x86_64`, Ubuntu 25.10, Go `-race` + Chromium Playwright against rebuilt `./nexus`)
- **Verdict:** **PASS (Linux Assistant, `@personal` Memory & Spend Guard)** / **BLOCKED (`Windows`, `macOS` native hardware)**

## Gate G4 Checklist

| Criterion | Status | Evidence |
|---|---|---|
| Bounded assistant context & fail-closed spend guard | **PASS** | `internal/nexus/nex_assistant_context.go`, `nex_spend_guard.go` + `_test.go` (`TestBuildNexContextSummary`, `TestEvaluateNexSpendGuard` `-race` PASS) |
| Isolated `@personal` memory store & authenticated endpoints | **PASS** | `internal/nexus/nex_personal_memory.go`, `internal/control/web/handlers_nex_memory.go`, `handlers_nex_assistant.go`, `routes.go` (`/api/v1/nex/memory` `401` unauth, CRUD + reload persistence verified in Go `-race` & `e2e-nex-v2-assistant.mjs`) |
| Durable chat & personal memory UI in `NexChatTab` | **PASS** | `web/src/nex-v2/NexChatTab.tsx`, `NexChatTab.module.scss`, `nexV2Client.ts`, `i18n.ts`; `e2e-nex-v2-assistant.mjs` verifies reload persistence (`durableChatVerified: true`, `personalMemoryCrudVerified: true`) |

---

# Gate G5 Report — Phase P5 (NEX-05) & Slice R2 (Assistant + Audited Actions)

- **P5 Commit SHA:** `pending-commit` (over P4 `4e0a3afe`)
- **Platform Tested:** Linux (`x86_64`, Ubuntu 25.10, Go `-race` + Vitest/node-test + Chromium Playwright against rebuilt `./nexus`)
- **Verdict:** **PASS (Linux Slice R2 Assistant + Audited Actions)** / **BLOCKED (`Windows`, `macOS` native hardware)** / **DEFERRED (`Legacy HUD retirement` until P8)**

## Gate G5 & Slice R2 Checklist

| Criterion | Status | Evidence |
|---|---|---|
| Allowlisted typed action registry, single-use confirmation & redacted receipts | **PASS** | `internal/nexus/nex_actions.go` + `_test.go` (6 allowlisted actions, `shell`/`exec`/`push`/`deploy`/`delete_repo`/`paid_fallback` forbidden, single-use `Confirm`, `security.Redact`, disk reload persistence; `-race` PASS) |
| Authenticated HTTP endpoints & canonical owner routing | **PASS** | `internal/control/web/handlers_nex_actions.go` + `_test.go`, `handlers_nexus.go`, `routes.go` (`/api/v1/nex/actions`, `/propose`, `/confirm`; `401` unauth, `403` missing CSRF / forbidden action, `UNAVAILABLE` honest delegation; `-race` PASS) |
| Audited receipts UI (`NexReceiptsPanel`) & proposal wiring (`NexChatTab`) | **PASS** | `web/src/nex-v2/NexReceiptsPanel.tsx`, `NexReceiptsPanel.module.scss`, `NexChatTab.tsx`, `NexChatTab.module.scss`, `NexAssistantActions.test.tsx`; Privacy Mode masks summaries (`•••`) |
| Web formatting, lint, stylelint, style allowlist, typecheck, unit tests & bundle build | **PASS** | `format:check`, `lint`, `lint:styles`, `check:styles`, `typecheck`, `test` (`159/159` Vitest files / `1032` tests + node-tests), `build` (`dist/nex-v2.js` `220.5kb`, lazy `NexInteractionPanel-*.js` `17.5kb`, `nex-v2.css` `7.8kb`) |
| Go `-race` test suites | **PASS (Scoped)** | `go test -tags=gtk3 -race -count=1` PASS on `./internal/control/web/...`, `./internal/desktop/...`, `./cmd/nexus-hud/...`, all `./internal/nexus/...` subpackages, and targeted `TestNex|TestModelCatalog|TestHUD|TestEvaluateNexSpendGuard` in `./internal/nexus`. Full `./internal/nexus` has 7 pre-existing non-P5 failures (`5` `seedCodexExecutionFixture` tests hitting `error obtaining VCS status: exit status 128` in worktree without `-buildvcs=false`, and `2` `memory_migration_test.go` tests seeing `InstallCount` `4`/`5` vs `1` on this host) |
| Playwright E2E (`p4-p5-assistant`, `p3-guardian`, `p2-presence` 100-cycle) | **PASS** | `e2e-nex-v2-assistant.mjs` PASS (`receiptsVerified: 4`, `privacyMaskingVerified: true`, `0` errors); `e2e-nex-v2-guardian.mjs` PASS (`authEventsStatus: 200`, `authWatchStatus: 200`, `privacyMode: true`, `FRESH`, `0` errors); `e2e-nex-v2-presence.mjs` PASS (`initialPanelChunks: 0`, `postOpenPanelChunks: 1`, `panelOpenColdMs: 4`, `panelOpenWarmMs: 1`, `100` cycles / `204` toggles, `0` errors) |
| Native Windows/macOS QA & Legacy HUD retirement | **BLOCKED / DEFERRED** | Windows/macOS native hardware unavailable (`BLOCKED`); legacy HUD remains untouched until P8 |

---

# Revalidação NEX P0–P3 — `release/v1.0.0` (29/12/2026)

- **Código Research isolado:** `428708661bebb9082be6d48e2f51da517d8826c8`
- **Estado do gate conjunto HUD + Site:** **BLOCKED** (`RELEASE_READINESS.json` preservado em 4 `PASSED`, 7 `WAIVED_BY_OWNER`; `public_site_allowed=false`, `replace_hud_allowed=false`)
- **Estado do soak de 72h:** **RUNNING desde 2026-12-29T06:07Z**; build SHA `428708661bebb9082be6d48e2f51da517d8826c8`, `requiredSeconds=259200`; artefatos em `/home/desenvolvedor/.local/share/nexus-validation/nex-soak-72h-428708661bebb9082be6d48e2f51da517d8826c8-20261229T060346Z/artifacts`. Sem PASS enquanto não completar e passar análise.

| Critério revalidado | Estado | Evidência / limite |
|---|---|---|
| P0 Nex 2.0 default-off | **PASS (unidade)** | Commit `5718f0cf`; `go test -race ./internal/nexus -run '^(TestNexV2EnabledDefaultsOffAndRequiresExplicitOptIn|TestNexV2SettingsCannotBypassGlobalOptIn)$' -count=1` e teste por arquivo de `nex_v2_mode.go` passaram. O pacote completo `internal/desktop` não compilou no host por falta de GTK4/WebKitGTK 6/GLib/libsoup. |
| P3 Guardian Attention independente de Flow | **PASS** | Commit `25bdcddb`; `vitest run src/features/hud/NexusHud.resilience.test.tsx` passou (6/6), além da suíte web completa. |
| Research: consentimento, sessão limpa e P2P | **PASS (Linux Chromium)** | Preview só expõe URL e ticket; uma leitura consentida abre Chromium descartável sem cookies, formulário ou login. WebRTC/P2P, cache e Service Workers são bloqueados antes dos scripts. Leitura, cancelamento, expiração e falha encerram a sessão. |
| Research: SSRF, DNS rebinding e rota | **PASS (testes focados)** | Proxy local valida todos os IPs DNS, fixa o IP público aprovado, limita portas a 80/443 e rejeita HTTP/CONNECT privado antes de discar. Fixture real Chromium TLS/CONNECT confirmou a rota do proxy da sessão. |
| Web Research | **PASS local** | `npm --prefix web run verify`: 324 arquivos, 2.217 testes e verificações de formatação, tipos, lint, styles, i18n, build e embed. E2E passou em seis larguras; capturas sintéticas locais não são homologação publicada. |
| Go Research | **PASS focado** | Testes `-race` de Browser e control/web, fixture Chromium, `go vet` focado e build de `cmd/nexus`. |
| CPU do NEX em idle | **FOLLOW-UP (fora do critério numérico da P1)** | Captura pareada de 30 s no Chromium headless após 20 s de aquecimento: página vazia `renderer=0,500%`, NEX em idle `renderer=21,095%` e `GPU=9,398%`, movimento reduzido `renderer=0,900%` e `GPU=0,033%` de um core. A diferença acompanha o caminho animado neste Chromium; isso não mede Wails/WebKitGTK. O soak de 72 h agrega processos Chromium e não separa tipos. O gate G1 define 20 FPS e estabilidade, sem orçamento numérico de CPU. Evidência e scripts ficam apenas neste host: `/home/desenvolvedor/.local/share/nexus-validation/nex-soak-72h-428708661bebb9082be6d48e2f51da517d8826c8-20261229T060346Z/artifacts/cpu-review/RESULTS.json`. |
| Manifesto visual e `docs-verify` | **BLOCKED** | Manifesto ainda aponta ao SHA visual anterior e não certifica alterações visuais locais. `docs-verify --defer-visual-provenance` passou. Não há recaptura oficial neste registro. |
| Homologação nativa Windows/macOS, aceite visual do owner e publicação | **BLOCKED** | Exige dispositivos nativos, evidências visuais do candidato imutável e aceite explícito do owner. O gate `--require-ready` continua falhando deliberadamente. |

O runner combinado grava e exige a duração solicitada: `498b104d` impede que um relatório de 8 horas satisfaça a janela de 72 horas. A execução está ativa e o resumo permanece `PARTIAL`; o resultado ainda não é PASS.

O comentário do clock não promete mais um teto de 1% sem evidência. O intervalo ocioso permanece em 20 FPS; o perfil JavaScript de 12 s teve 10.645 amostras, `drawImage` acumulou 51 ms e o perfil permaneceu `idle` por 11,41 s. A maior diferença observável ficou fora do JavaScript amostrado, nos processos renderer/GPU. Não houve alteração de movimento ou arte. O gate G1 mantém o critério já definido e não exige um teto numérico de CPU; este resultado fica como follow-up para uma medição no renderer Wails/WebKitGTK. As capturas sintéticas cobriram 320, 390, 768, 1024, 1280 e 1440 px, estados idle e painel aberto; os 12 pares before/after têm hashes iguais. Resultados, capturas e scripts estão somente no diretório local acima, fora do repositório.

## Atualização do candidato final — `ea2edefc279c7dcdbb08d73f25288ac90fd839f4`

Esta seção supersede o SHA e o estado de soak registrados acima. Os commits de correção nesta release são `8f48ca6c` (nega o bloco IPv6 dummy), `f1dbcfa5` (pausa animação fora da viewport), `e361a062` (nega IPv6 site-local legado), `ea2edefc` (allowlist conservadora dos 34 prefixos GUA alocados) e `fb13e2d3` (egress Research IPv4-only). A tabela de alocações foi comparada com o registro oficial da [IANA Global Unicast Address Space](https://www.iana.org/assignments/ipv6-unicast-address-assignments); blocos reservados pelo IETF são negados conforme o [registro IANA de espaço IPv6](https://www.iana.org/assignments/ipv6-address-space). O bloco `fec0::/10` foi excluído conforme [RFC 3879](https://www.rfc-editor.org/rfc/rfc3879). O proxy consulta apenas registros A e rejeita IPv6 literal ou resposta IPv6 antes do dial, fechando a tradução por Pref64/NAT64 customizado sem depender de descoberta de interface. Consequência: sites exclusivamente IPv6 não estão acessíveis pelo Research. Esta é uma guarda interna de segurança de egress, sem nova interface ou tour de recurso; por isso não altera o catálogo de anúncios.

| Critério revalidado no candidato final | Estado | Evidência / limite |
|---|---|---|
| P0 default-off | **PASS (focado)** | `go test -race ./internal/nexus -run '^(TestNexV2EnabledDefaultsOffAndRequiresExplicitOptIn\|TestNexV2SettingsCannotBypassGlobalOptIn)$' -count=1` passou. |
| Research egress e SSRF | **PASS (focado)** | Testes `-race` cobrem proxy, IPv4 público, literal IPv6, resposta IPv6, dummy, site-local, alocações GUA, DNS misto/rebinding e fixture Chromium. IPv6 literal e qualquer resposta IPv6 são negados antes do dial; `LookupNetIP("ip4", host)` evita DNS64 sintetizado em consultas AAAA. `go vet ./internal/browsercontrol` e `go build -trimpath -buildvcs=false ./cmd/nexus` passaram. Sites somente IPv6 ficam indisponíveis pelo Research. |
| P1: movimento fora da viewport | **PASS (Chromium)** | E2E no candidato de código `fb13e2d3`: `coldNavigationToPaintMs=337`, `rigFirstPaintMs=165.9`, `idleTargetFps=20`, `p95FrameMs=16.8`, `reducedMotionFramesDelta=0`, `offscreenFramesDelta=0`, `viewportResumeFramesDelta=1`. Isso mede viewport do browser, não oclusão de janela nativa Wails/WebKitGTK. |
| P2: presença e split lazy | **PASS (Chromium)** | E2E do candidato `fb13e2d3`: 100 ciclos / 204 toggles, `initialPanelChunks=0`, `postOpenPanelChunks=1`, `panelOpenColdMs=5.6`, `panelOpenWarmMs=9.4`, banner offline verificado e zero erros de página, console ou requisição. |
| P3: Guardian e Model Watch | **PASS (Chromium)** | E2E do candidato `fb13e2d3`: autenticação de eventos/watch `200`, Privacy Mode ativo, revisão `1`, watch `FRESH` e zero erros. |
| Build e suíte Web | **PASS com limite de invocação** | `npm run build` passou no archive limpo. O `npm run verify` produziu relatório **PASS 10/10** em `e361a062`; `web/` não mudou entre `e361a062` e `fb13e2d3`. O wrapper terminou com código `143` depois de gravar o relatório, então seu código de saída não é alegado como zero. |
| Inspeção visual local | **PASS (local)** | 12 capturas (idle e painel) em 320×568, 390×844, 768×1024, 1024×768, 1280×800 e 1440×900; avatar permaneceu centralizado em 160×160, sem clipping observado. São capturas sintéticas locais, não homologação publicada; nenhuma arte ou identidade foi alterada. |
| Soak contínua 72h | **RUNNING / PARTIAL** | Execução ativa do candidato de código `fb13e2d3` começou em `2026-12-29T07:43:35.678Z`, exige `259200` s. Artefatos: `/home/desenvolvedor/.local/share/nexus-validation/nex-soak-72h-fb13e2d3-20261229T074329Z/artifacts`; hash do binário e processo em `runner-info.json` no mesmo diretório da execução. |
| Windows/macOS e gate conjunto HUD + Site | **BLOCKED** | Não há hardware nativo disponível. `RELEASE_READINESS.json` segue inalterado em BLOCKED: 4 `PASSED`, 7 `WAIVED_BY_OWNER`, `public_site_allowed=false` e `replace_hud_allowed=false`. Sem homologação ou publicação. |

A soak de `42870866…` foi encerrada parcial e desatualizada após 79 amostras idle, um ciclo de reconexão e zero falhas inesperadas/writes; `failedOfflinePolls=1` era a queda controlada esperada. A soak de `ea2edefc` foi encerrada após 7 amostras idle e zero writes/falhas inesperadas porque o egress mudou no commit `fb13e2d3`. Ambas foram preservadas como incompletas. A tentativa destacada inicial de `ea2edefc`, encerrada após o primeiro ciclo, também foi preservada. Só a execução de `fb13e2d3` conta para a nova janela de 72 horas.

## Candidato P0–P3 final — `750dc2cde5a6bf3824db16ab5885335480d0e9d3`

Esta seção supersede os estados de candidato e soak anteriores. O código está na `release/v1.0.0`; o SHA de código e binário é `750dc2cde5a6bf3824db16ab5885335480d0e9d3`. Commits desta rodada: `95b7c1fe` (default-off e dedupe limitada), `8216aa1c` (DNS absoluto para Research), `ccff1454` (tray/autostart), `0f5e4163` e `7575a99b` (atalho/capacidade), `664a03fa` (segmentos responsivos), `bbf8140b` (atalho e lifecycle), `0152d309` (isolamento do lab) e `750dc2cd` (correção de reentrada no hibernate). Os arquivos de código foram validados de um archive limpo do SHA; os demais arquivos sujos no checkout não entraram nesses commits.

| Critério | Estado | Evidência / limite |
|---|---|---|
| P0: NEX V2 default-off | **PASS (focado)** | Testes `-race` cobrem opt-in explícito, isolamento do gate global, impossibilidade de ativar pelo endpoint de settings e dedupe limitada do event stream (`internal/nexus`). |
| Research: SSRF/DNS/consentimento | **PASS (Linux Chromium)** | Resolução IPv4 absoluta, hostnames FQDN com ponto final, bloqueio de destinos privados/rebinding, pinning e fixture Chromium/TLS/CONNECT; proxy/security e fixture passaram com `-race`. IPv6-only continua indisponível pelo Research por política de egress. |
| P1: movimento/reduced motion | **PASS (Chromium)** | `e2e-nex-v2-lab.mjs`: cold navigation `309ms`, first paint `168.4ms`, alvo `20 FPS`, p95 `16.8ms`, zero frames reduced-motion/offscreen e uma retomada de viewport. |
| P2: presença, ciclo de janela e hotkey | **PASS (Linux server-tag + Chromium)** | E2E de presença: 100 ciclos/204 toggles, lazy panel `0` antes/`1` depois, `5.6ms` cold e `6.4ms` warm, banner offline e zero erros. Go cobre autostart opt-in, tray, DND/pausa, show repetido, isolamento do lab, estado transiente no hibernate e fallback por plataforma. O atalho agora é `CmdOrCtrl+Alt+Shift+N`; a janela reconcilia a cada `WindowShow` posterior sem duplicar o restore inicial. A topologia nativa em hotplug segue limitada pela API pública do Wails v3; DPI change e `SystemDidWake` reconciliam. |
| P3: Guardian/Model Watch | **PASS (Chromium)** | Eventos e watch retornam `401` sem autenticação e `200` autenticados; Privacy Mode ativo, revisão `1`, watch `FRESH` e zero erros de página/console/requisição. |
| Web quality e build | **PASS** | `npm run quality`: 320 arquivos Vitest e 2.206 testes, além de format, ESLint, Stylelint, TypeScript e allowlist; executado no `bbf8140b`, cujo diretório `web/` é idêntico ao final. `npm run build` passou no archive limpo do SHA final. Orçamento ficou em `7.881,9/8.000 KB`, `nex-v2.css` `49,2/50 KB` e NEX startup `404,5/410 KB`, dentro dos limites com pouca folga. |
| Go focused + build | **PASS** | Go `-race` em P0/event stream, Research proxy/Chromium e autostart/tray; `CGO_ENABLED=0 -tags server` em `internal/desktop` e `cmd/nexus-hud`; `go vet ./internal/browsercontrol`; `go build -trimpath -buildvcs=false ./cmd/nexus` no archive final. |
| Gate geral `make quality GO_TAGS=server` | **BLOCKED (host)** | Parou no `golangci-lint`/typecheck de `cmd/nexus-desktop`: faltam `glib-2.0`, `gobject-2.0`, GTK4, WebKitGTK 6, `gio-unix-2.0` e libsoup-3.0 no `pkg-config`. Etapas posteriores do gate geral não rodaram; os gates Web e Go focados acima continuam com seus resultados próprios. |
| Inspeção visual responsiva local | **PASS (local)** | Capturas de configurações em `320×568`, `390×844`, `768×1024`, `1024×768`, `1280×800` e `1440×900`, com estados top/bottom em `/home/desenvolvedor/.local/share/nexus-validation/nex-750dc2cd-settings`. Todos tiveram largura de documento igual ao viewport, sem colisão dos segmentos de notificação; aviso do hotkey visível após scroll. Evidência local não é homologação publicada. |
| Product Discovery | **INTERNAL / SEM ANÚNCIO** | NEX V2 continua experimental, default-off e bloqueado para promoção pública; a cópia de capacidade do atalho e a correção de responsividade pertencem a essa superfície interna. O catálogo `featureAnnouncements.ts` permanece sem anúncio para não revelar/promover funcionalidade ainda bloqueada. |
| Soak contínua 72h | **RUNNING / PARTIAL** | Iniciada em `2026-12-29T09:25:55.797Z`, `requiredSeconds=259200`, source SHA exato `750dc2cde5a6bf3824db16ab5885335480d0e9d3`, unit `nex-soak-72h-750dc2cd.service`, PID `2731076`. Artefatos e metadados em `/home/desenvolvedor/.local/share/nexus-validation/nex-soak-72h-750dc2cde5a6bf3824db16ab5885335480d0e9d3-20261229T092554Z/`; o resumo confirma `PARTIAL`, zero writes e zero falhas inesperadas. Ainda não há PASS. |
| Wails nativo, Windows/macOS e publicação conjunta | **BLOCKED** | Build Wails nativo indisponível neste host por falta de GTK4/WebKitGTK 6/GLib/libsoup; Windows/macOS não têm hardware de QA. `RELEASE_READINESS.json` segue inalterado em `BLOCKED`, 4 `PASSED` + 7 `WAIVED_BY_OWNER`, `public_site_allowed=false`, `replace_hud_allowed=false`. Sem homologação ou publicação. |

O ajuste responsivo usa SCSS Module e tokens existentes. Nenhuma arte, identidade ou superfície pública foi alterada. O lock permanece `NEX-ID-v1 FROZEN`; os verificadores de visual/identidade passaram, mas não substituem inspeção nativa nem os 11 gates de publicação.

A execução anterior do mesmo candidato, iniciada às `08:55:44.413Z`, terminou **FAIL** às `08:58:48Z` por fechamento do alvo CDP/browser na amostra: 3 samples idle (`180121` ms), zero writes e zero falhas inesperadas. Ela está preservada e não conta para a janela atual. A nova unidade persistente e seus logs ficam no diretório de artefatos indicado na tabela; a aprovação da soak depende de `259200` segundos completos e análise final.

## Revalidação final do candidato P0–P3 — `9d6e685aad2607b6b6a27e33bb272ceed6e61c5a`

Este candidato supersede o SHA e o estado de soak da seção `750dc2cd` acima. O commit `9d6e685a` só ajusta mensagens de erro e simplifica uma expressão para satisfazer `staticcheck`; o comportamento P0–P3 anterior não foi alterado. A árvore isolada usada para validar e construir estava limpa nesse SHA; as alterações não relacionadas do checkout principal não entraram no binário.

| Gate | Estado | Evidência / limite |
|---|---|---|
| `make quality GO_TAGS=server` | **PASS** | Executado na imagem local `nexus-native-check:latest` com libs nativas presentes. Formatação, ESLint, Stylelint, TypeScript, `golangci-lint` (`0 issues`), testes Go completos, Vitest (`320/320` arquivos, `2206/2206` testes) e `version-check` passaram. O `test-go` exercitou `bwrap` com sucesso no container privilegiado; isso não é validação do namespace não privilegiado do host. |
| `make quality-full GO_TAGS=server` | **PASS** | Código de saída `0`; inclui o gate anterior, `go test -race -timeout=30m ./...` e `govulncheck`. O race detector passou em todos os pacotes, incluindo `internal/control/web` (`819.330s`), `internal/nexus` (`1307.622s`) e `internal/nexus/store` (`946.056s`); `govulncheck`: `No vulnerabilities found.` |
| Build do candidato | **PASS** | `npm --prefix web run build` e `go build -tags=server -trimpath -buildvcs=false` passaram. Orçamento Web: `7881.9/8000 KB`; CSS NEX `49.2/50 KB`; startup NEX `404.5/410 KB`. O binário identifica commit `9d6e685a`; SHA-256 `77192152f33e3b69618ad3562fcdc51f809ef27eb4f861b397c09fbe00f6a7a7`. `dist/nex-v2.js`: `6e5d1c49446f8d1740f852e7eeac401b2e2a8c3b271e386c9959ebfc8abfac08`; bundle `index.html`: `ca130c5d03b9def3a789d2cf33bb5fdd4fa5595cd2e2fe095ab2a60e577dcb7b`. |
| Verificadores NEX | **PASS (estrutural / integridade)** | `verify-nex-visual.mjs` passou em paridade estrutural; `verify-nex-identity-lock.mjs` confirmou `NEX-ID-v1 FROZEN`, com aviso de que o master retro HD ainda está pendente. Isso não substitui inspeção visual/nativa. `verify-nex-release-readiness.mjs` mantém BLOCKED; `--require-ready` falhou como esperado. |
| Soak antiga `750dc2cd` | **CANCELLED / INCOMPLETE** | Encerrada deliberadamente após o SHA ser supersedido. O resumo bruto termina `FAIL` porque a amostra CDP recebeu `Target page, context or browser has been closed` durante o stop; a nota de encerramento classifica corretamente a execução como cancelada, não como falha do candidato. Antes do stop: 48 amostras, `2881635 ms`, zero writes, zero falhas inesperadas e zero polls offline falhos. Artefatos preservados em `/home/desenvolvedor/.local/share/nexus-validation/nex-soak-72h-750dc2cde5a6bf3824db16ab5885335480d0e9d3-20261229T092554Z/`. |
| Smoke combinado do SHA atual | **PASS** | `NEX_SOAK_SECONDS=25`, 3 ciclos; verificou carregamento do bundle, painel, coleta de métricas e pausa/reconexão controlada. O smoke não conta para a janela de promoção. |
| Soak de 72 h no SHA atual | **RUNNING / PARTIAL** | Unidade persistente `nex-soak-72h-9d6e685a.service`, iniciada em `2026-12-29T10:39:27.304Z`, exige `259200` s e usa o binário/dist do SHA exato. Artefatos: `/home/desenvolvedor/.local/share/nexus-validation/nex-soak-72h-9d6e685aad2607b6b6a27e33bb272ceed6e61c5a-20261229T1039Z/artifacts`. Não há PASS até completar a duração e a análise final. |
| Wails nativo, QA Windows/macOS e publicação HUD + Site | **BLOCKED** | A janela validada é Chromium/Linux; Wails/WebKitGTK em uso real e hardware Windows/macOS continuam sem evidência. `RELEASE_READINESS.json` permanece em 4 `PASSED` + 7 `WAIVED_BY_OWNER`, e o gate `--require-ready` falha. Nenhuma homologação ou publicação está autorizada. |

Logs do quality gate e build ficam no host em `/tmp/nex-quality-full-9d6e685a.log` e `/tmp/nex-build-9d6e685a.log`; não são capturas de homologação publicada. O soak é a única validação longa ainda em andamento.

## Follow-up de segurança de sessões NEX — `3c94036fc1f6e376a58285032b00dba68a0d0fc8`

Este candidato supersede o código e a soak de `9d6e685a`. O commit `3c94036f` removeu mudanças de presença por headers em GET `/api/v1/hud` e `/api/v1/nex/events`; a presença agora é reportada somente pelo POST autenticado `/api/v1/nex/hub-status`. As rotas de memória `@personal` e conversas salvas, listas e exports NEX exigem `Session.CanControl()`. Owner local e controller continuam autorizados; viewer e manager recebem 403. Testes incluem headers falsificados, DND, marcadores privados e rotas padrão/nomeadas.

| Verificação no SHA `3c94036f` | Estado | Evidência / limite |
|---|---|---|
| P0: default-off e Research consent/SSRF | **PASS (Go `-race`, worktree limpo)** | No SHA exato, testes cobrem NEX V2 default-off/opt-in explícito, veto do gate global, consentimento Research, validação de ranges IPv6, negação antes do dial, resolução absoluta, pinning e proteção contra DNS rebinding. |
| Testes de rota Go | **PASS (worktree limpo)** | `go test ./internal/control/web -run 'Test(ReadOnlyNexGetsIgnoreSpoofedHubHeaders\|NexPersonalMemoryRouteRequiresController\|NexConversationRoutesRequireController\|NexCompatibilityRouteProtection\|NexCompatibilityNamedRoutes\|NexMemoryEndpointAuthCSRFAndRedaction)' -count=1`. A suíte completa do pacote também passou no checkout compartilhado (`164.530s`), que continha outras alterações locais fora deste commit. |
| Web quality e build | **PASS (worktree limpo)** | `npm --prefix web run quality:full`: format, ESLint, Stylelint, allowlist, TypeScript, 320 arquivos Vitest / 2.207 testes, Node tests e build. Limites: `7881.7/8000 KB`; NEX CSS `49.2/50 KB`; NEX startup `404.3/410 KB`. |
| Smoke combinado | **PASS** | Binário e bundle exatos do SHA, `NEX_SOAK_SECONDS=25`, 3 ciclos, zero erros e zero domain writes. Binário SHA-256 `4edf83f6049b54fb5b93cb536c02a6114e31a166f6f86b769959574dedf4a105`; `nex-v2.js` `dbd2949d4a7a518f1fca3ae67d4c1355920d28a744b7c2896ca7b09fb35398f8`. |
| Wails GTK3 no Linux | **PASS (smoke Xvfb parcial)** | Build `production,gtk3` do SHA exato iniciou o Core; a janela abriu em `160×160`, clique a expandiu para `440×620`, e o painel/NEX renderizaram sem erro GTK crítico. Binário SHA-256 `1630855ce512231328989e8824d2d7f4fd5a323fd5acf5a45ec51b40c3afa82b`. Evidências portáveis em `DEV/validation/nex-2/8d1f1592/native-linux-xvfb/`; origem também em `/home/desenvolvedor/.local/share/nexus-validation/nex-soak-72h-3c94036fc1f6e376a58285032b00dba68a0d0fc8-20261229T1107Z/artifacts/native-linux-xvfb/`. Sem compositor, a captura da cápsula transparente fica preta; essa execução não certifica alpha, Wayland, foco, oclusão nem hotplug. |
| E2E P1 no SHA atual | **PASS (Chromium)** | `coldNavigationToPaintMs=427`, `rigFirstPaintMs=205.8`, `idleTargetFps=20`, `p95FrameMs=16.8`, zero frames com reduced motion ou fora da viewport, uma retomada de viewport e zero clipping nos cinco estados. Métricas/capturas versionadas em `DEV/validation/nex-2/8d1f1592/p1-lab/`; origem em `/home/desenvolvedor/.local/share/nexus-validation/nex-soak-72h-3c94036fc1f6e376a58285032b00dba68a0d0fc8-20261229T1107Z/artifacts/e2e-p1/`. |
| E2E P2 no SHA atual | **PASS (Chromium)** | 100 ciclos / 204 toggles; `initialPanelChunks=0`, `postOpenPanelChunks=1`, abertura `5.5ms` fria / `6.4ms` quente, banner offline verificado e zero erros de página, console ou requisição. Resumo/capturas versionados em `DEV/validation/nex-2/8d1f1592/p2-presence/`; origem em `/home/desenvolvedor/.local/share/nexus-validation/nex-soak-72h-3c94036fc1f6e376a58285032b00dba68a0d0fc8-20261229T1107Z/artifacts/e2e-p2/`. |
| E2E P3 no SHA atual | **PASS (Chromium)** | Eventos/watch autenticados `200`, Privacy Mode ativo, revisão `1`, Model Watch `FRESH` e zero erros. Resumo/capturas versionados em `DEV/validation/nex-2/8d1f1592/p3-guardian/`; origem em `/home/desenvolvedor/.local/share/nexus-validation/nex-soak-72h-3c94036fc1f6e376a58285032b00dba68a0d0fc8-20261229T1107Z/artifacts/e2e-p3/`. |
| Espelho e build do Nexus-Site | **PASS (guard fechado; mirror source integrity corrigida)** | Correção pública Site: commits `09e7321` e `21b7f8e`; HEAD base `0caa70844cce1d87dcbeb2d4056ff59b10d59549`. O `NexShowcase`, sua âncora e quatro SVGs antigos foram removidos do layout público; o guard examina fontes/saída, detecta cópias byte-a-byte dos quatro SVGs por hash e exige `robots=noindex` única e ativa em `<head>` para isentar cada saída demo. Build/Pages (43 rotas), `check:content`, `verify-pages-preview` (34 rotas bilíngues) e verificação do output passaram antes da correção de integridade do espelho; a matriz Chrome PT/EN em seis larguras (12 combinações) não mostra overflow, `#nex`, artwork ou erros. No commit Site `2e47f62ab58e51200fcaadc0e8970afbf617c1d0`, o SHA de origem foi corrigido para o commit real `5f0afbab3bb475aacf56fc7b62ac727de20f979f`; snapshot canônico byte-a-byte é vinculado ao blob Git `88e6fa13b5db7276516b60cc5453fe17cfbf3afc` e SHA-256 `d4f48bb3db2886d4c84fd515d4edf747c34d21c048c4078ac12a1c9b08bbf02b`. Guard testa o snapshot e compara todos os 11 gates/evidências; os workflows foram configurados para fazer checkout do Nexus na branch pinada e verificar ancestralidade/objeto/blob. Testes de publicação 12/12, verificação cruzada local e guard de output passaram; `--require-ready` falha como esperado. Evidência pública anterior em `DEV/validation/nex-2/8d1f1592/site-publication-gate/`; QA do `/nex-lab` continua separada.
| Verificadores de identidade | **PASS (estrutural)** | `verify-nex-visual.mjs` e `verify-nex-identity-lock.mjs` passaram. Nenhum master ou sprite foi alterado. |
| Soak 72h do SHA exato | **RUNNING / PARTIAL** | Execução final sem carga concorrente sob unit `nex-soak-72h-3c94036f-final.service`, PID `3870054`, iniciada em `2026-12-29T11:24:21.665Z`; exige `259200` s e termina no máximo em `2027-01-01T11:24:21.665Z`. Artefatos e `runner-info.json`: `/home/desenvolvedor/.local/share/nexus-validation/nex-soak-72h-3c94036fc1f6e376a58285032b00dba68a0d0fc8-20261229T1123Z/`. Verificação `2026-12-29T14:30:06.046Z`: 185 amostras / `11005802 ms` idle, 4738 API reads, 1394 polls por rota (3 rotas), 5 hub-status posts, zero domain writes/falhas inesperadas, 3 polls falhos durante quedas offline simuladas, zero notificações repetidas. Três recibos de wake inalterados; recibo final ainda não verificado. Ainda sem PASS. |
| Wayland/oclusão e QA Windows/macOS | **PENDING / BLOCKED** | A execução nativa foi somente Xvfb, sem compositor real; oclusão da janela e hardware Windows/macOS não foram validados. |
| Gate conjunto HUD + Site e aceite visual atual | **BLOCKED** | `verify-nex-release-readiness.mjs --require-ready` falhou como esperado: continuam 4 `PASSED` e 7 `WAIVED_BY_OWNER`. A revisão visual do owner e a homologação nativa/hardware no SHA release seguem pendentes. `public_site_allowed=false` e `replace_hud_allowed=false`. |

A execução de `9d6e685a` foi encerrada manualmente como **CANCELLED_INCOMPLETE** ao ser supersedida; seu relatório bruto termina `FAIL` por causa do stop controlado, mas tinha 27 amostras, zero writes, zero falhas inesperadas e zero polls offline falhos. A anotação de encerramento está em `/home/desenvolvedor/.local/share/nexus-validation/nex-soak-72h-9d6e685aad2607b6b6a27e33bb272ceed6e61c5a-20261229T1039Z/logs/manual-stop-note.json`. Não conta como PASS nem como falha do candidato.

A primeira execução 72h do próprio SHA `3c94036f` também foi encerrada como **CANCELLED_INCOMPLETE** depois de 14 amostras idle (`840497 ms`), zero writes, zero falhas inesperadas e zero polls offline falhos, para executar os E2Es P1–P3 sem carga concorrente. Não conta como PASS. A unidade `nex-soak-72h-3c94036f-final.service` é a única execução longa ativa e iniciou uma janela nova; o estado atual foi confirmado ativo em `systemd --user`. O resumo e hashes são preservados fora do repositório em `/home/desenvolvedor/.local/share/nexus-validation/nex-soak-72h-3c94036fc1f6e376a58285032b00dba68a0d0fc8-20261229T1123Z/`.


## Hardening posterior no checkout — 2026-12-29 (fora do candidato da soak)

O snapshot de código avaliado é `1d37f27f0f3e2cc08cf482b6fd2c32a4cd166ea2`; o candidato imutável da soak continua `3c94036fc1f6e376a58285032b00dba68a0d0fc8`. Os testes abaixo cobrem o checkout novo e não alteram retroativamente a evidência da soak:

| Área | Alteração e evidência local | Limite |
|---|---|---|
| Sessões remotas e consentimento | dde87920 exige HTTPS verificável para emitir/rotacionar resume; bootstrap/pair recusam HTTP remoto antes de consumir convite, preservando loopback e proxy TLS local. Erros SQLite de revogação chegam como 503. Testes focados de bootstrap, pair, proxy, Tailscale e revogação passaram em internal/control/web; fixtures HTTPS/loopback estão no commit de teste 879dffa0. | Sem -race ou quality gate completo no HEAD durante a soak. |
| Perfis Chromium | 808b8f75 reserva perfis persistentes atomicamente, recusa reuso concorrente, restringe diretórios a 0700 e mantém NEX Research descartável. O commit `4ab14be8` acrescenta lock compartilhado entre processos Core em Unix/Windows, rejeita symlink/arquivo especial, mantém a reserva durante a sessão, preserva marcadores `Singleton*` para o próprio Chromium e falha fechado se não conseguir remover `DevToolsActivePort` antigo. Testes focados normais e `-race`, `go vet` e compilação de teste para Windows amd64/macOS arm64 passaram. | Sem inicializar Chromium, build nativo ou quality gate geral; não homologa o HUD nem valida a soak. |
| Restauração Workspace | 7dc2b097 mantém auto-restore desligado sem opt-in salvo ou se storage falha; restauração manual segue disponível. Atualizados PT/EN/ES e revisão 2 do anúncio existente. 4 arquivos Vitest / 63 testes, Prettier e git diff --check passaram. | Sem captura visual ou build nesta correção comportamental; Settings precisa de inspeção visual antes da entrega. |
| Manifesto Site | Site commit 2e47f62ab58e51200fcaadc0e8970afbf617c1d0 corrige o SHA inexistente e liga mirror ao snapshot canônico; testes 12/12, verificação cruzada local e guard de output passaram. --require-ready continua falhando. | A matriz visual existente é da homepage sem NEX; não aprova o laboratório nem muda o gate conjunto. |

As alterações posteriores ainda exigem quality gate do HEAD e evidência de soak de um candidato que as inclua antes de qualquer promoção. RELEASE_READINESS.json permanece em 4 PASSED + 7 WAIVED_BY_OWNER, public false; o NEX continua não homologado e não publicado.

## Fechamento fail-closed de matriz nativa — 2026-12-29

O agregador `scripts/verify-hud-native-evidence.py` agora exige relatórios separados para Windows, Linux X11, Linux Wayland e macOS, todos vinculados ao mesmo SHA, com ciclos, capturas, revisão visual/interação e atestado binário. A suíte `scripts/test_hud_native_evidence.py` passou em 9 testes; uma regressão confirma que evidência completa das outras três plataformas sem Wayland continua `INCONCLUSIVE`. O procedimento e os limites estão em `docs/product/hud-native-visual-homologation.md`.

Isso fecha um falso caminho local de `GO`, mas não produz homologação Wayland: o script GNOME headless só confirma IDs de launchers/janelas, não clique, hit regions, transparência ou oclusão. Nenhuma evidência gráfica foi criada. `runtime_qa` e a publicação conjunta continuam BLOCKED; o resultado local do agregador não foi tratado como evidência do SHA da soak ou do HEAD.

Os probes gráficos Linux X11, macOS e Windows também passaram a recusar worktrees com mudanças staged/unstaged ou fontes não rastreadas. A pasta de evidência só é ignorada quando é uma subpasta estrita sem caminhos rastreados sob ela. A suíte isolada do guard passou em 7 testes; `bash -n`, compilação sintática Python e parse de PowerShell passaram. O CI agora executa as duas suítes focadas; o workflow YAML foi validado localmente. Revisão independente não encontrou bypass. Nenhum probe GUI foi executado, e a evidência que vier a ser produzida ainda precisa de atestado exato do binário e revisão humana. O host está em Wayland, mas só foi localizado um HUD já em execução e nenhum par de executáveis com proveniência do SHA candidato; a validação interativa não foi iniciada.

### Checkpoint 2026-12-29T15:17Z — probe Wayland implementado, runtime pendente

O runner `scripts/homologate-hud-native-wayland.py` e seus testes exercitam os contratos da sessão GNOME 50 privada sem iniciar GUI. O commit da implementação e dos testes é `432d4753d4a14f28c281ffd32489fb3c887fb138`; a árvore limpa foi confirmada nesse SHA e os testes focados foram repetidos após o commit. O runner exige `HEAD` completo/limpo e binário executável, mantém os processos na sessão privada do D-Bus, limita evidência a diretório 0700 e grava o JSON sem substituir relatórios existentes. O ciclo de popup destacado só conta fechamento quando resta a cápsula original, com app ID e geometria iguais. Timeout, falha de limpeza/mount e chamada do entry point interno sem o marcador do controlador falham fechados. O marcador evita uso acidental; não é uma fronteira de segurança contra o mesmo usuário. O console identifica o resultado como funcional e ainda exige atestado do build no SHA exato e revisão visual manual.

O agregador passa a exigir, especificamente para Linux Wayland, recibo de clique de fundo com pelo menos um ponto válido e contagem crescente; recibo ausente mantém `INCONCLUSIVE` e falha confirmada resulta em `NO_GO`. O CI executa os testes do runner.

Validações locais do checkout: runner Wayland **15/15**, agregador nativo **11/11**, guard de árvore **7/7**, controlador **6/6**, sintaxe JS da extensão, parse do workflow YAML, `git diff --check` e `docs-verify --defer-visual-provenance` (331 Markdown/33 itens) passaram. Não foram iniciados GNOME, HUD, cliente GTK, navegador ou build. Esses resultados são cobertura de código, não homologação Wayland.

A unidade de soak `nex-soak-72h-3c94036f-final.service` continua sendo do SHA antigo `3c94036f` e permanece parcial; este trabalho não altera seus processos e não a promove como evidência do novo HEAD. A homologação funcional em runtime precisa ocorrer num checkout/build limpo do SHA candidato, seguida por revisão visual e atestado. Windows/macOS não estão disponíveis neste ambiente. `RELEASE_READINESS.json` permanece BLOCKED (4 `PASSED` + 7 `WAIVED_BY_OWNER`, site/HUD não autorizados). Sem publicação. A mudança é reversível por revert do commit; não altera versão, migrações, segredos ou artefatos distribuídos.

### Checkpoint 2026-12-29T15:29Z — preflight do ambiente Wayland

No HEAD `f79debf78c2047f0edc16f402bad8793e10a786e`, a árvore está limpa, mas o preflight para build nativo não está disponível: `pkg-config` não encontra `gtk+-3.0`, `webkit2gtk-4.0`, `webkit2gtk-4.1`, GTK4, WebKitGTK 6, GLib, `gio-unix-2.0`, libsoup 3 ou AppIndicator. O binário existente em `cmd/nexus-hud/build/bin/nexus-hud` tem mtime de 2026-11-24, hash SHA-256 `c24778a3cd2df679c477a6617497a342a5878f068bd14a490e0a1a0f3d0a97b2`, tags `production,gtk3` e foi compilado com `-buildvcs=false`; ele não prova relação com o candidato atual. Nenhum build ou processo gráfico foi iniciado.

O serviço da soak antiga ainda consta ativo (PID `3870054`) para `3c94036f`; sua evidência permanece parcial e não certifica o HEAD atual. O usuário só dispõe de Linux Wayland, então a matriz física Windows/macOS continua sem cobertura disponível. A execução atual do probe ainda requer um ambiente que produza o HUD do SHA candidato e depois revisão visual/atestado; o gate agregado continua inconclusivo e o gate conjunto continua BLOCKED.

### Checkpoint 2026-12-29T15:40Z — caminho de build Wayland viável, ainda sem execução

Nova inspeção confirmou que `nexus-native-check:latest` tem GTK3 3.24.41, WebKitGTK 4.1 2.52.6, GTK4 4.14.5 e libsoup, mas não Go/Node/Bun, GNOME Shell ou PyGObject. O host tem Go 1.26.12, Node 22.17.0, Bun 1.3.9, `web/node_modules`, GNOME Shell 50.1, GTK4/PyGObject e runtime GTK3/WebKitGTK 4.1/Soup. `ldd` no HUD instalado atual não encontrou bibliotecas dinâmicas ausentes; esse binário antigo não representa o candidato.

O caminho de execução não precisa de um launcher Docker: gerar os assets Web no host, montar um checkout limpo e o toolchain Go/GOMODCACHE do host na imagem para compilar `production,gtk3` em um diretório temporário, e executar esse binário diretamente no host pelo runner Wayland existente. O processo direto preserva o PID que Mutter reporta. A viabilidade foi avaliada sem build; não prova que o compile ou 20 ciclos passarão. A soak antiga segue ativa para `3c94036f`; nenhum compositor ou HUD foi iniciado.

No SHA `cdf835b9f13fc375f8c9fa93f3b510fae7145968`, `go list -tags=production,gtk3 ./cmd/nexus-hud` passou dentro da imagem, com checkout/Go module cache montados somente para leitura, cache de build em tmpfs e rede desativada. Isso valida resolução do pacote e parte da combinação de toolchain/dependências; não compila, linka nem executa o HUD. O `.CgoPkgConfig` do pacote principal saiu vazio, então a compatibilidade real com GTK/WebKit permanece dependente do build completo.

### Checkpoint 2026-12-29T15:44Z — disponibilidade confirmada

O usuário confirmou que **só Linux Wayland está disponível**; Windows e macOS não podem ser homologados nesta sessão. A unidade `nex-soak-72h-3c94036f-final.service` segue ativa e pertence ao SHA `3c94036fc1f6e376a58285032b00dba68a0d0fc8`, não ao HEAD da release (`da9e94bce930a32e62e090b3f4350b6b1082475f`). O resumo de `2026-12-29T15:44:13.069Z` continua **PARTIAL**: 259 amostras idle (`15399228 ms`), 6628 API reads, 1950 polls em cada uma das três rotas, 9 posts de presença, 4 recibos de wake inalterados, zero domain writes, zero falhas inesperadas e 4 falhas esperadas durante checagens offline. O recibo final ainda não passou pela verificação. A janela requerida termina em `2027-01-01T11:24:21.665Z`.

Esta confirmação não produz evidência nativa para o SHA atual. Manter a soak intacta e, depois de sua janela/análise, gerar o binário de um checkout limpo do candidato final e executar o probe Wayland com esse binário, preservando recibo e capturas para revisão. O runner pode contribuir para `runtime_qa` e fornecer evidência limitada de `interaction_safety` e `hud_integration`; sozinho não fecha gates, pois não cobre todos os hit regions, arrasto, DPI/acessibilidade, oclusão/hotplug nem as outras plataformas. A matriz agregada segue exigindo Windows, Linux X11, Linux Wayland e macOS no mesmo SHA com atestado e revisão. O manifesto continua em 4 `PASSED` + 7 `WAIVED_BY_OWNER`, com `public_site_allowed=false` e `replace_hud_allowed=false`.

### Checkpoint 2026-12-29T15:55Z — regressão unitária no HEAD, sem GUI

No código do HEAD `dd658eac`, passaram os testes unitários NEX sem iniciar Chromium: consentimento, expiração de grant, URL segura, IP público, recursos de frame, vínculo de consentimento e guards em `internal/browsercontrol`/`internal/control/web`; também passaram os dois testes de default-off/opt-in em `internal/nexus`. A suíte Vitest `web/src/nex-v2` passou em 35 arquivos/376 testes. As suítes do probe Wayland/agregador/guard/controlador passaram em 15/11/7/6 testes. Estes resultados não são build nativo, E2E real, nem nova homologação visual e não validam a soak em outro SHA.

### Checkpoint 2026-12-29T15:58Z — limitação de toolchain do host

A tentativa de executar localmente os testes Go de NEX desktop (`go test ./internal/desktop -run 'NexV2|ResolveNexV2Lifecycle'`) não compilou: o host não possui metadados `pkg-config` para GTK4/WebKitGTK 6, GLib e libsoup exigidos pelo Wails v3. Nenhum teste desktop foi executado. A unidade da soak segue ativa no SHA `3c94036f`; o último resumo disponível (`15:58:20.884Z`) permanece PARTIAL, com 273 amostras idle, 6988 leituras API, 2056 polls em cada rota, 9 posts de presença, zero writes, zero falhas inesperadas e quatro falhas esperadas nas checagens offline. Nenhum compositor, HUD ou navegador adicional foi iniciado.

### Reauditoria P0–P3 no HEAD `524934a9` — 2026-12-29

No SHA exato `524934a975d6f151852d80e85ac2d3924751525f`, os testes unitários P0 de Research/consentimento e default-off/opt-in de NEX passaram sem iniciar Chromium. Três auditorias independentes read-only (P0/P1 segurança, P2/P3 produto e 11 gates) não encontraram novo gap de implementação que pudesse ser corrigido durante a soak. P2/P3 continuam com evidência funcional no candidato `3c94036f`; isso não promove o resultado para o SHA atual.

A matriz de gates classifica `master_source`, `site_hero` e `hud_compact` como aprovados no conteúdo dos assets, mas não como atestados do pacote atual. `behavior_8`, `operational_5`, `interaction_safety`, `hud_integration`, `site_integration`, `runtime_qa` e `site_qa` permanecem parciais/waived sem prova completa no SHA corrente; `owner_visual_approval` continua vinculado a `1b588fdf`. Próximas ações são E2E comportamental/segurança no candidato final, build + prova Wayland real e revisão visual do binário exato, além da matriz Linux X11/Windows/macOS quando esses ambientes estiverem disponíveis. `RELEASE_READINESS.json` permanece BLOCKED, sem Site ou HUD público.

### Reexecução de testes unitários UI e P0 — HEAD `41cc65b8`

Na raiz correta `web/`, `vitest run src/nex-v2 src/features/hud` passou em 54 arquivos/486 testes. Os testes P0 Research/consentimento em `internal/browsercontrol` e `internal/control/web` e os testes default-off/opt-in de `internal/nexus` também passaram com `-race`. Isso cobre unitariamente os estados NEX e as guardas P0 no HEAD, sem iniciar Chromium. Não substitui os E2E do navegador, os 20 ciclos do HUD nativo ou a revisão visual no SHA final.

### Gate estático e suíte Web completos — HEAD `c3e2d58f`

`format:check`, `lint:styles`, `check:styles` e `typecheck` passaram; `lint` terminou com zero erros e um warning existente em `BrowserSurface.tsx:921` (`session` ausente nas dependências do `useEffect`). `npm --prefix web run test` passou nos 47 testes Node e em 325 arquivos/2225 testes Vitest. Nenhum build de bundle, Chromium, compositor ou HUD foi executado. Logo, os gates estáticos e unitários Web estão verdes, mas build e validação runtime continuam separados e pendentes.

No mesmo HEAD, `go vet ./internal/browsercontrol ./internal/control/web ./internal/nexus ./cmd/nexus` passou. Uma tentativa de executar o pacote inteiro `go test -race ./internal/nexus -count=1` foi interrompida após o binário de testes usar cerca de 72% de um core por mais de 50 segundos durante a soak; ela não produziu resultado e não é contada. As seleções focadas com `-race` registradas acima continuam passando. A soak não foi interrompida.

`node scripts/verify-nex-visual.mjs` passou em paridade estrutural, e `node scripts/verify-nex-identity-lock.mjs` confirmou `FROZEN`. O próprio verificador informa que a referência binária selecionada não está versionada e que o master pixel-art de produção segue pendente; portanto, esses resultados validam integridade do lock, não substituem o master editável nem a revisão visual final.
