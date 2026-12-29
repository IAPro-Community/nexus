## Integração do IAPro-SDK v0.2.0 (2026-12-28)

Com `GOWORK=off`, passaram as suítes Go de runtime, aplicação, web, scheduler e telemetria e a verificação com `-race` de Codex, handoff, runner, runtime e launcher. O build cruzado Windows do terminal e runtime passou. Os quatro testes de regressão e os testes de sandbox foram exercitados. A matriz de capacidade cobre 100 pares e há teste específico de divergência de prioridade.

Na web passaram `bun install --frozen-lockfile`, `npm run quality` (1.850 testes Vitest), `bun run build` e `docker build --target web .`. Em Linux com GTK 4.14.5 e WebKitGTK 2.52.6 passaram os builds de produção desktop e HUD e `go vet ./...`. A cópia isolada com migrações adicionais passou após resolver a colisão do marcador 0071. Nenhuma credencial de provedor real foi utilizada.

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

Veja os relatórios [da adoção IAPro Design](validation/iapro-design/README.md). Piloto visual Nexus, E2E de hardening e testes da Skill passaram. O estado do gate completo consta no relatório da adoção.

## 2026-12-26T04:33Z — rodada 4 (terminal mobile: 8 harnesses, anexos, leitor/cópia e E2Es seriais)

- **Backend:** `TestRuntimeAttachmentUpload` (`-race`) → **PASS 8/8 (`9.261s`)**; `golangci-lint run --allow-parallel-runners ./internal/control/web` → **PASS (`0 issues.`)**.
- **Web estático e unitários:** Prettier (`PhoneTerminal.module.scss`, mobile, locales, `06-responsive-core.css`), `lint:styles`, `check:styles` (**6/6**, 0 regressões, 77 melhorias de baseline), `tsc --noEmit`, `eslint` (`mobile`, `api.ts`, `featureAnnouncements*`), Vitest (`src/features/mobile`, `i18n.test.ts`, `featureAnnouncements.test.ts`, `featureReveal.test.ts`, `tourTargets.test.ts`) → **PASS**.
- **Build budgets:** `dist/` **7826.2 / 8000.0 KB (2% headroom)**, `bundle.css` **439.6 / 500.0 KB (12%)**, `bundle.js` **185.5 / 220.0 KB (16%)**, `nex-v2.js` **247.6 / 270.0 KB (8%)**, `nex-v2.css` **46.7 / 50.0 KB (7%)**.
- **E2Es seriais (`task-1706`, exit 0):** `npm --prefix web run test:e2e:mobile-flow` → **PASS 23/23 (`137s`)** (após `.typing .primarySlot, .typing .voice { flex: 0 0 auto; }` em `PhoneTerminal.module.scss` e filtro `frame.type === 'input'` no mock `socket.send` em `e2e-mobile-flow.mjs:1051-1066`); `npm --prefix web run test:e2e:pwa-lifecycle` → **PASS 7/7**.
- **Subagentes somente leitura:** `Backend Concurrency & Security Verifier` (`ZERO CONCRETE DEFECTS REMAIN IN THIS SCOPE.`) e `Frontend PWA & Docs Verifier` (`ZERO concrete defects remain across all 6 verified fixes.`).
- **8 harnesses explícitos (`terminalProfiles.ts`):** `codex`, `claude`, `agy`, `gemini`, `opencode`, `cursor`, `zcode`, `shell` (91 comandos, 47 atalhos, descrições i18n `mobile.harnessDesc.*`).
- **Arquivos não rastreados (não commitados):** `internal/control/web/handlers_runtime_attachments.go`, `handlers_runtime_attachments_test.go`, `web/src/features/mobile/usePhoneTerminalMission.ts`, `terminalProfiles.ts`, `terminalProfiles.test.ts`, `TerminalReadCopySheet.{module.scss,tsx,test.tsx}`, `TerminalCommandSheet.{module.scss,tsx,test.tsx}`.
- **Gates externos ainda pendentes:** aparelhos físicos iOS/Android, testes reais de `Shift+Enter` por CLI em dispositivos, APNs/FCM/VAPID/STT reais, leitor de tela real, piloto com usuários e proveniência visual exact-SHA.

## 2026-12-26T03:45Z — rodada 3 (cópia do terminal móvel, timeout de `acquire`, links históricos e `null-arrays`)

- **PASS:** Vitest focado **8/8 arquivos (88/88 testes)** (`phoneTerminalViewport.test.ts` 8/8, `PhoneTerminalScreen.test.tsx` 15/15, `TerminalKeyRow.test.tsx` 2/2, `InstallAppInvite.test.tsx` 3/3, `PhoneDiffReview.test.tsx` 8/8, `featureAnnouncements.test.ts` 15/15, `featureReveal.test.ts` 21/21, `tourTargets.test.ts` 16/16); Node scripts **24/24** (`web/scripts/*.node-test.mjs`); `check:styles` **6/6 (0 regressões)**; `lint:styles` **PASS**; Prettier focado **PASS**; `make version-check` **PASS (`1.0.1`)**; `make security GO_TAGS=gtk3` **PASS (`No vulnerabilities found`)**; `git diff --check` **PASS**.
- **`make web-verify` (antes das edições concorrentes de `work/` e `AgentTerminal.tsx`):** `null-arrays` corrigido em `ChatTeamProposalCard.tsx:58` → **PASS** (`typecheck`, `lint`, `stylelint`, `null-arrays`, `test`, `i18n`, `build`, `embed-sync`, `ui-markers` **PASS**; único fail foi `format` em `AgentTerminal.tsx` concorrente).
- **`docs-verify --defer-visual-provenance`:** **PASS exit 0** (325 Markdown, 33 assets) após corrigir os 2 links mortos (`08-code-quality-audit.md:34` e `RELEASE_IMPLEMENTATION_AUDIT_2026-10-28.md:32`). Posteriormente passou a acusar apenas `FlowPipeline.test.tsx` removido por sessão concorrente em `work/`.
- **Revisões independentes:** `Frontend PWA & Docs Verifier` (**zero defeitos funcionais**; P3 `discovery.mobileTerminalBody` corrigido nos 3 idiomas) e Nexus Claude ([claude-goal-round3-final](../.omx/artifacts/claude-goal-round3-final-20261226T033741Z.md): **`Veredito: OK`**).
- **Bloqueios concorrentes externos (não tocados):** `FlowDraftEditor.tsx` + 6 `Flow*.tsx` (`./FlowEditor.module.scss` ausente quebrando `web build`/`tsc`/E2Es), `AgentTerminal.tsx` (Prettier), `usePushNotifications.test.tsx` (`Uint8Array` vs `ArrayBuffer`), `handler_terminal.go` (2 `QF1001`) e `handlers_git_verification_test.go` (editado às `23:42:45`, 2 subtestes divergentes). Reexecutar `web build`, `test:e2e:pwa-lifecycle`, `test:e2e:mobile-flow` e `docs-verify` assim que a sessão concorrente de `work/` concluir.

## 2026-12-26T03:22Z — rodada 2 `/goal` (5 lacunas locais + avaliação mobile/terminal + auditoria tripla)

- `make lint-go GO_TAGS=gtk3` (rodada 2) e `golangci-lint run --allow-parallel-runners ./internal/control/web` (pós-fix multipacote) → **PASS** (`0 issues`); `make security GO_TAGS=gtk3` → **PASS** (`No vulnerabilities found`); versão `1.0.1`; build isolado `/tmp/nexus-terminal-final-audit` (`go1.26.12`) → **PASS**.
- `go test -race -count=1 ./internal/control/web ./internal/control/host ./internal/control/protocol` (rodada 2) → **PASS** (`503.153s` / `7.650s` / `3.568s`, 0 races).
- `go test -race -v ./internal/control/web -run '^TestProjectGitDiffVerification$'` (pós-fix multipacote + SHA vazio → `missing` + `GlobalVerifications`) → **PASS 12/12** (`43.996s`, 0 races).
- Web rodada 2: `tsc --noEmit`, `eslint src`, `stylelint`, `check:styles` → **PASS**; Node tests → **PASS 27/27**; Vitest → **PASS 267/267 arquivos (1.668 testes)**. Pós-correções: `PhoneTerminalScreen.test.tsx` **12/12 PASS**, `InstallAppInvite.test.tsx` **3/3 PASS**.
- Web build final → **PASS**: `dist/` **7823.9 / 8000.0 KB (2% headroom)**, `bundle.css` **449.4 / 500.0 KB (10% headroom)**, `bundle.js` **185.5 / 220.0 KB**, `nex-v2.js` **247.6 / 270.0 KB**, `nex-v2.css` **46.7 / 50.0 KB**.
- E2Es seriais: `test:e2e:agent-terminal-follow` → **PASS 7/7**; `test:e2e:pwa-lifecycle` → **PASS 7/7**; `test:e2e:mobile-flow` → **PASS 22/22 (82s)** após o ajuste `commitSHA == ""` → `missing` (inclui 3 auditorias Axe na rodada 2). `git diff --check` → **PASS**.
- Confirmação final tripla: `Frontend PWA & Docs Verifier` (**zero defeitos concretos restantes**), `Backend Concurrency & Security Verifier` (**zero defeitos concretos restantes**), e Nexus Claude ([claude-goal-round2-recheck](../.omx/artifacts/claude-goal-round2-recheck-20261226T032016Z.md) → [claude-goal-round2-final](../.omx/artifacts/claude-goal-round2-final-20261226T032218Z.md): **`Veredito: OK`**). Auditoria intermediária: [claude-goal-round2-confirm](../.omx/artifacts/claude-goal-round2-confirm-20261226T031131Z.md).
- Branch `release/v1.0.0` (worktree compartilhada dirty preservada; nenhum commit, push, merge, deploy ou instalação local). Detalhes em [FINAL_REVIEW](validation/FINAL_REVIEW_2026-12-25.md).

## 2026-12-26T02:14Z — fechamento `/goal` (7 lacunas locais + 9 correções da auditoria tripla)

- `PATH="/home/desenvolvedor/go/bin:$PATH" PKG_CONFIG_SYSROOT_DIR=/tmp/nexus-usage-builddeps-DOYPhU/sysroot PKG_CONFIG_PATH=... make quality GO_TAGS=gtk3` → **PASS** (Prettier limpo, `golangci-lint` 0 issues, `go test ./...`, Vitest **258/258 arquivos / 1.597 testes**, contrato de versão `1.0.1`).
- `make security GO_TAGS=gtk3` → **PASS** (`No vulnerabilities found`). Build isolado `/tmp/nexus-terminal-final-audit` (`go1.26.12`) → **PASS** (sem instalação local).
- `go test -race -count=1`: `internal/control/web` **PASS (497.832s)**, `internal/control/host` **PASS (16.190s)**, `internal/control/protocol` **PASS (3.565s)**, `internal/nexus` **PASS (1124.352s)**, `internal/nexus/store` zero races (única falha foi o orçamento wall-clock não-race de `TestCostLedgerTenThousandObservationReconciliationUnderBudget` em `1m22s` vs `1m0s` sob `-race`; sem `-race`, **PASS em 7.27s**).
- `make web-verify` → **PASS 10/10** ([FRONTEND_2026-12-26T01-54-58Z](validation/FRONTEND_2026-12-26T01-54-58Z.md)). Build final E2E: `dist/` **7824.1/8000.0 KB (2% headroom)**, `bundle.css` **477.9/500.0 KB (4% headroom)**, `bundle.js` **185.5/220.0 KB**, `nex-v2.js` **247.6/270.0 KB**, `nex-v2.css` **46.7/50.0 KB**.
- Node tests (`service-worker-push.node-test.mjs` incluído) → **PASS 27/27**.
- E2Es seriais: `test:e2e:agent-terminal-follow` → **PASS 7/7**; `test:e2e:pwa-lifecycle` → **PASS 7/7**; `test:e2e:mobile-flow` → **PASS 22/22 (93s)** incluindo 3 auditorias Axe (inbox `390×844`, terminal `320×400`, diff review + ask form `390×844`).
- `node scripts/docs-verify.mjs --defer-visual-provenance` → **PASS** (325 Markdown, 33 assets); `git diff --check` → **PASS**. `docs-verify` padrão segue **BLOCKED** por proveniência visual exact-SHA em worktree dirty.
- Confirmação final tripla: `Frontend PWA & Docs Verifier` (**zero defeitos concretos restantes**), `Backend Concurrency & Security Verifier` (**zero defeitos concretos restantes**), e Nexus Claude ([claude-goal-final-confirm](../.omx/artifacts/claude-goal-final-confirm-20261226T020433Z.md): **`nenhum achado concreto restante no escopo revisado`**). Auditoria anterior: [claude-goal-final-verify](../.omx/artifacts/claude-goal-final-verify-20261226T005428Z.md).
- Branch `release/v1.0.0` (commits concorrentes avançaram `HEAD` para `9508835f`, preservados); nenhum commit, push, merge, deploy ou instalação local. Detalhes em [FINAL_REVIEW](validation/FINAL_REVIEW_2026-12-25.md).

## 2026-12-25T21:47Z — fechamento da sessão de terminal e três rechecks Nexus Claude

- `PATH="/home/desenvolvedor/go/bin:$PATH" PKG_CONFIG_SYSROOT_DIR=/tmp/nexus-usage-builddeps-DOYPhU/sysroot PKG_CONFIG_PATH=... make quality GO_TAGS=gtk3` → **PASS**; Prettier limpo, `golangci-lint` 0 issues, `go test ./...` verde, Vitest **253/253 arquivos (1.573 testes)** e contrato de versão `1.0.1`.
- `make security GO_TAGS=gtk3` → **PASS** (`No vulnerabilities found`). Build isolado `/tmp/nexus-terminal-final-audit` (`go1.26.12`) → **PASS** (sem instalação local).
- `go test -race -p 1 ./internal/control/web ./internal/control/host ./internal/control/protocol ./internal/nexus ./internal/nexus/store -run 'TestTerminalMissionAdmission|TestTerminalOutput|TestObserverAttach|TestAttachedStream|TestAttachedTerminalControl|TestTerminalHub|TestTerminalInputReceipt|TestAskAgent|TestSubmitPrompt|TestRespondToAttention|TestAttention|TestBroker|TestHost' -count=1 -timeout=8m` → **PASS** nos cinco pacotes (`web` 29.0s, `host` 1.7s, `protocol` 1.0s, `nexus` 29.4s, `store` 7.8s). Testes focados novos `-race` (P2-A, P2-B, P3) → **PASS**. Estresse anterior `-race -count=20` em `TestTerminalMissionAdmissionCanBeCancelledFromAnotherConnection` / `TestBrokerReplaysActiveMissionAdmissionAndCancellationAfterReconnect` → **20/20 PASS**.
- `make web-verify` → **PASS 10/10** ([FRONTEND_2026-12-25T21-41-31Z](validation/FRONTEND_2026-12-25T21-41-31Z.md)); `dist/` **7833.6/8000.0 KB (2% headroom)**, `bundle.css` **483.5/500.0 KB (3% headroom)**, `bundle.js` **185.5/220.0 KB**, `nex-v2.js` **247.6/270.0 KB**, `nex-v2.css` **46.7/50.0 KB**.
- E2Es seriais: `test:e2e:agent-terminal-follow` → **PASS (7 checks)**; `test:e2e:pwa-lifecycle` → **PASS (7/7)**; `test:e2e:mobile-flow` → **PASS (21 checks, 76s)** após reexecução isolada (na execução em lote houve falha de margem no timer simulado de 12s em `slow Mission admission`).
- `node scripts/docs-verify.mjs --defer-visual-provenance` → **PASS** (325 Markdown, 33 assets); `git diff --check` → **PASS**. `docs-verify` padrão segue **BLOCKED** pela proveniência visual exact-SHA em worktree dirty.
- Verificação adversarial somente leitura via `nexus claude:pessoal`: [recheck 1](../.omx/artifacts/claude-terminal-final-recheck-20261225T210941Z.md) → [recheck 2](../.omx/artifacts/claude-terminal-final-recheck2-20261225T213302Z.md) → [recheck 3](../.omx/artifacts/claude-terminal-final-recheck3-20261225T214720Z.md) (**nenhum achado concreto restante no escopo revisado**).
- Branch `release/v1.0.0` @ `dbd4a028`, worktree dirty preservada; nenhum commit, push, merge, deploy ou instalação local. Detalhes em [FINAL_REVIEW](validation/FINAL_REVIEW_2026-12-25.md).

## 2026-12-25T17:47Z — red-team terminal pós-correção

- `PKG_CONFIG_SYSROOT_DIR=/tmp/nexus-usage-builddeps-DOYPhU/sysroot PKG_CONFIG_PATH=... make quality GO_TAGS=gtk3` → **PASS**; Go `./...`, staticcheck 0, Web 247 arquivos/1.548 Vitest e contrato de versão.
- `make security GO_TAGS=gtk3` → **PASS**, sem vulnerabilidades. `go build -tags=gtk3 -trimpath -buildvcs=false -o /tmp/nexus-terminal-postfix-audit ./cmd/nexus` e `/tmp/nexus-terminal-postfix-audit --version` → **PASS**.
- `go test -race -p 1 ./internal/control/web ./internal/control/host ./internal/control/protocol ./internal/nexus ./internal/nexus/store -run 'TestTerminalMissionAdmission|TestTerminalOutput|TestObserverAttach|TestAttachedStreamResynchronizesAfterTypedRPCPrefix|TestAttachedStreamDropsMalformedControlRequest|TestAttachedTerminalControl|TestTerminalHub|TestTerminalInputReceipt|TestAskAgentDistinguishesKnownNotSent|TestSubmitPromptDialFailure' -count=1 -timeout=6m` → **PASS** nos cinco pacotes. Race integral do repositório não foi executado.
- E2E serial: `npm --prefix web run test:e2e:agent-terminal-follow` → **PASS, seis checks**; `test:e2e:pwa-lifecycle` → **PASS 7/7**; `test:e2e:mobile-flow` → **PASS, 21 checks**. Builds respeitaram budget 7842,8/8000 KB e CSS 493,8/500 KB.
- `node scripts/docs-verify.mjs --defer-visual-provenance` → **PASS**, 325 Markdown e 33 assets; `git diff --check` → **PASS**. A verificação padrão → **BLOCKED**: manifest visual stale e não certifica alterações visuais locais para `35f41b6c`; nenhuma captura/SHA foi inventada.
- Ver [revisão final suplementada](validation/FINAL_REVIEW_2026-12-25.md) e [parecer Claude integral](../.omx/artifacts/claude-terminal-postfix-review-20261225T173304Z.md).
- Branch `release/v1.0.0` @ `dbd4a028`, worktree dirty anterior preservada; nenhum commit/push/merge/deploy. Proveniência visual exact-SHA, aparelhos, voz/STT real, usuário piloto e adoção permanecem não validados.

## Verificação anterior — 2026-12-25T15:18Z

`make web-verify` → **PASS 10/10**, 247 arquivos/1.547 Vitest; [relatório](validation/FRONTEND_LATEST.md).
- `npm --prefix web run test:e2e:agent-terminal-follow` → **PASS** sem execução E2E concorrente; `npm --prefix web run test:e2e:pwa-lifecycle` → **PASS 7/7**. A tentativa terminal concorrente falhou copiando build/embed compartilhado (`ENOENT`) e passou ao repetir serialmente.
- `npm --prefix web run test:e2e:mobile-flow` → **PASS, 14 fluxos**, incluindo 320×400, digitação direta, editor opcional, ditado simulado, rascunho preservado após rejeição e recuperação de Mission.
- `go test ./internal/nexus/store ./internal/control/web -count=1` → **PASS**, sem cache; race `go test -race -p 1 -timeout=5m ./internal/nexus/store ./internal/control/web -run 'TestTerminalInputReceipt|TestTerminalHub(InputReceipt|WithholdsOutcome|ReceiptClaim)' -count=1` → **PASS**.
- `make lint-go` → **PASS**, 0 issues; `make security` → **PASS**, sem vulnerabilidades; `docs-verify --defer-visual-provenance` e `git diff --check` → **PASS**. Docs verify padrão continua **BLOCKED** por proveniência visual stale. SHA-256 do conteúdo pode ser dictionary-tested depois de DB leak. Sem aparelho/provider/piloto.
- A suíte completa `make test-go` passou antes desta última delta; após os ajustes, os dois pacotes tocados completos e o race direcionado foram reexecutados. Full-repo race não validado.
- Ver [FINAL_REVIEW](validation/FINAL_REVIEW_2026-12-25.md).

## Revisão de entrega segura do prompt/PWA — 2026-12-25T15:09Z

- `make web-verify` → **PASS 10/10**, 247 arquivos / 1.546 testes; detalhes e orçamento por artefato em [FRONTEND_LATEST](validation/FRONTEND_LATEST.md).
- `npm --prefix web run test:e2e:agent-terminal-follow` → **PASS** (recuperação por rejeição/reinserção, desconexão antes de ACK e timeout sem replay). `npm --prefix web run test:e2e:pwa-lifecycle` → **PASS 7/7**, incluindo verificação direta de CacheStorage.
- `make test-go` → **PASS**, execução completa com GTK sysroot e HOME/XDG temporários; status 0 em `/tmp/nexus-test-go-final-confirmed-20261225.status` e log correspondente. `go test ./internal/nexus/store ./internal/control/web -count=1` → **PASS**.
- Testes race direcionados para recibos/hub → **PASS**. `make lint-go` → **PASS**, 0 issues; `make security` → **PASS**, sem vulnerabilidades, ambos com o sysroot GTK existente em `/tmp/nexus-usage-builddeps-DOYPhU/sysroot`.
- `node scripts/docs-verify.mjs --defer-visual-provenance` → **PASS**. `node scripts/docs-verify.mjs` → **BLOCKED** por proveniência visual desatualizada em worktree dirty; não foi contornado. Full Go race não validado (tentativa ampla expirou anteriormente em pacotes não relacionados); nenhuma homologação física ou de provider real.
- Decisão: gates técnicos locais relevantes PASS, mas `Technical Readiness` permanece CONDITIONAL GO e release/piloto NO-GO até evidência visual exact-SHA e homologações externas. Veja [relatório completo](validation/FINAL_REVIEW_2026-12-25.md).

## PWA e mobile — verificação final (2026-12-25T00:28Z)

- `TMPDIR=/home/desenvolvedor/.cache/nexus-pwa-review-tmp npm --prefix web run quality` → **exit 0**, 237 arquivos/1.431 testes. Executado novamente após acrescentar feedback localizado para entrada rejeitada.
- `TMPDIR=/home/desenvolvedor/.cache/nexus-pwa-review-tmp node web/scripts/e2e-pwa-lifecycle.mjs` → **exit 0**, 7/7 cenários (offline, 530, rede versus sessão, CSS-only, atualização/rollback, abas e precache parcial).
- `TMPDIR=/home/desenvolvedor/.cache/nexus-pwa-review-tmp NEXUS_E2E_ARTIFACTS_DIR=/home/desenvolvedor/.cache/nexus-pwa-review-evidence/mobile-flow-final node web/scripts/e2e-mobile-flow.mjs` → **exit 0**, 14 fluxos: 24 combinações de lista, resposta, terminal 320×400, digitação direta, Tab, editor, autocomplete, ditado simulado, rejeição com rascunho preservado, reconexão, commit explícito, diff e seleção de agente.
- `TMPDIR=/home/desenvolvedor/.cache/nexus-pwa-review-tmp make web-verify` → **exit 0**, 10/10, relatório [FRONTEND_LATEST](validation/FRONTEND_LATEST.md) em 00:24:40Z; build e embed-sync passaram.
- `TMPDIR=/home/desenvolvedor/.cache/nexus-pwa-review-tmp go test ./internal/control/web ./internal/nexus ./internal/nexus/store` → **exit 0**; pacote `store` veio do cache Go. `/home/desenvolvedor/go/bin/golangci-lint run ./internal/control/web ./internal/nexus ./internal/nexus/store` → **0 issues**; `/home/desenvolvedor/go/bin/govulncheck -tags=gtk3 ./internal/control/web ./internal/nexus ./internal/nexus/store` → **No vulnerabilities found**.
- Capturas finais de atalhos em 320×400, editor/sugestões e pedido de ajuste inspecionadas; as ações principais permanecem visíveis, e o E2E não encontrou scroll lateral. Capturas do run final ficaram no cache, fora do repositório.
- `node scripts/docs-verify.mjs` → **exit 1/BLOCKED**: manifest visual não certifica mudanças dirty para `35f41b6c`. Nenhuma captura ou SHA de release foi inventado/alterado para contornar.
- Build: 7.987,8/8.000 KB; CSS 499,5/500 KB. Risco de quase esgotar o orçamento. Capturas finais E2E foram gravadas em `/home/desenvolvedor/.cache/nexus-pwa-review-evidence/`, não incluídas no repositório; captura anterior `after-terminal-direct.png` contém caminho e hostname locais.
- Gate `make quality` global segue **não aprovado** por dependências nativas Wails e execução global anterior interrompida. Sem teste em aparelhos, Connect, voz/STT real, VAPID ou piloto. Ver [IMPLEMENTATION](validation/pwa-review/IMPLEMENTATION.md).

## PWA e mobile — verificação da segunda auditoria (estado anterior, 2026-12-25T00:06Z)

- `git diff --check` → **exit 0**, sem saída.
- **BLOCKED (permissão da sessão, comando não iniciado, sem exit code):** `npm --prefix web exec -- vitest run --root web …` (três arquivos de regressão), `npm --prefix web run test`, `go test ./internal/control/web ./internal/nexus/store`. Lint, typecheck, formatação, build, E2E e gates globais não foram tentados depois disso.
- Evidência anterior conferida: [FRONTEND_LATEST](validation/FRONTEND_LATEST.md) registra 10/10 às 23:40:13Z com 235 arquivos/**1.421** testes. A contagem 1.422 vem de um `quality` posterior, relatado sem log próprio. As capturas do E2E móvel são de 23:49Z. Tudo isso é anterior às correções desta rodada.
- Capturas existentes inspecionadas (320×400: atalhos e sugestões; 390: digitação direta e pedido de ajuste): sem corte ou sobreposição. Não cobrem o código novo.

## PWA e mobile — implementação local (2026-12-24)

- Comandos e resultados em [IMPLEMENTATION](validation/pwa-review/IMPLEMENTATION.md). O bloco abaixo é histórico, anterior à implementação.

## PWA — consulta Claude e revisão estática (2026-12-24)

- `nexus claude --print --permission-mode plan --allowedTools Read Glob Grep --max-turns 8 --no-session-persistence ...` → **exit 0**. O prompt limitou a análise a leitura e pediu que não fossem executados testes/comandos nem feitas alterações.
- Validado manualmente no código: cache/versionamento em `web/public/sw.js` e `web/scripts/build.mjs`; indicador local de push em `web/src/shared/usePushNotifications.ts`; `socket.send` e limpeza de rascunho em `web/src/features/mobile/phoneTerminalConnection.ts` e `PhoneTerminalScreen.tsx`; draft do ajuste em `PhoneDiffAsk.tsx`. Isso confirma referências estáticas, não reproduz efeitos de runtime.
- As cinco capturas fornecidas foram copiadas para `validation/pwa-review/evidence/`; hashes em `SHA256SUMS`.
- `sha256sum -c DEV/validation/pwa-review/evidence/SHA256SUMS` → **5/5 OK**; `git diff --check -- DEV` → **PASS**. O plano executável e o brief de Claude Design foram arquivados, mas não executados.
- Claude não executou app, testes, túnel ou dispositivo. Claude Design UI: **BLOCKED** — tentativa e retentativa Browser Use (2026-12-24 21:32 UTC) retornaram `insufficient_credits`; a segunda resposta declarou que outra tentativa sem créditos não ajudará. Nenhuma sessão iniciou ou arquivo foi enviado. Sem mudança de código; gates de build/lint/teste não foram rodados porque esta rodada produziu somente o plano/review.
- Status estratégico do parecer: **NO_GO para piloto remoto** até reprodução e correção/refutação dos P0. Detalhes em [revisão PWA](validation/pwa-review/README.md), [plano executável](validation/pwa-review/EXECUTION_PLAN.md) e [resposta integral](../.omx/artifacts/claude-pwa-plan-review-20261224T205114Z.md).

## Extras da revisão móvel — 2026-12-24

- Build, 54 testes focados e o gate Web (10/10) passaram. O gate documental só certifica capturas para um SHA sem mudanças visuais locais. E2E em Chromium passou com destinatário ausente, troca de agente sem misturar rascunho, envio explícito, Git real e falha para pasta não registrada sem recorrer à pasta principal. [Captura](validation/mobile-terminal/pedir-ajuste.png).

## 2026-12-24 — Terminal móvel e atalhos

- Base local 35f41b6c, com alterações de barra na worktree. [make web-verify](validation/FRONTEND_LATEST.md) passou 10/10. Build, lint, Stylelint, allowlist de estilos, typecheck, formatação e 127 testes focados passaram. O CSS ficou em 499,4 KB do limite de 500 KB.
- Playwright passou a jornada móvel, com 24 combinações na lista, Bash real e ações de toque em 320 × 400. O áudio e o provedor foram simulados. [Critérios e capturas](validation/mobile-terminal/README.md).
- No commit 35f41b6c limpo passaram make quality com 1.402 testes Web, vet, govulncheck, bun audit, builds Linux e quatro jornadas E2E. A checagem documental passou para o manifesto daquele SHA. Com as alterações visuais locais da nova barra, make docs-verify exige evidência do próximo SHA autorizado.

## Atualização da instância local — binários 2026-12-22T12:07Z

- Pedido: "atualize a instancia local". Backups preservados em `~/.local/bin/nexus{,-desktop,-hud}.backup-20261222T120504Z`.
- `make install-local` — **exit 0** (log `/tmp/nexus-install-local-20261222T1205.log`): rebuild Web (bundle budget ok), CLI v1.0.1 `9d7d0ec5`, Desktop e HUD compilados com `production,gtk3` e sincronizados atomicamente em `~/.local/bin`; ícones sincronizados em `~/.local/share/icons/hicolor/256x256/apps/`. Nenhum `nexus web` estava em execução; `scripts/restart-web.sh` reportou "No running 'nexus web' process found — skipping restart." Serviço `nexus-manager-internal.service` permaneceu inativo.
- Hashes SHA-256 instalados (= artefatos da raiz): `nexus` `ca06909a9454bf7ae8ea85c0504408a16b21d52a30afad1d2e77a428e96859c9`; `nexus-desktop` `1ec890b2374b039e85cf2b59d2c5d958a5f681d26162f229da0186d0a366221d`; `nexus-hud` `84d9130fe1802957a6e2541cad7f72e42876a21bc36a9f3859a8df1ddb8beaf2`. `nexus version` → `1.0.1 (linux/amd64, go1.26.12) commit 9d7d0ec5 built 2026-12-22T12:06:10Z`.
- Smoke isolado com o binário instalado e diretórios descartáveis: `GET /` **200**, `/api/v1/health` **200** `{"status":"ok","version":"1.0.1"}`, `/bundle.js` **200** 185139 bytes.
- Sem commit, push, publicação, homologação de SO ou alteração de perfis/credenciais. Matriz do plano inalterada em 26/29.

## Usage Manager 25/26 — Qualidade Go, Web e integração (2026-12-22T08:12Z)

**Ambiente:** branch `release/v1.0.0`; HEAD e `origin/release/v1.0.0` em `9d7d0ec5365620af9c2bbe4420347e49ab52c518` (0/0); árvore dirty preservada. Sysroot GTK3 `/tmp/nexus-usage-builddeps-DOYPhU/sysroot` exportado no shell (`PKG_CONFIG_SYSROOT_DIR`, `PKG_CONFIG_PATH`, `CGO_CFLAGS`, `CGO_LDFLAGS`, `GOFLAGS=-tags=gtk3`): gtk+-3.0 3.24.52, webkit2gtk-4.1 2.52.6, glib-2.0 2.88.0, libsoup-3.0 3.6.6. O exit 2 registrado em 07:16Z/07:32Z era ambiente sem esse sysroot no shell, não dependência ausente no código; nenhuma dependência foi instalada no host.

### T25 — QUALIDADE GO E CONCORRÊNCIA: ACEITO

- **Lint base × local:** `git archive HEAD` em `/tmp/nexus-t25-base-export` e árvore local, ambos com `golangci-lint 2.13.2` e `GOFLAGS=-tags=gtk3` — **0 issues** em cada (`/tmp/nexus-t25-lint-base.txt` e `/tmp/nexus-t25-lint-local.txt`, SHA-256 idêntico `e92606b0bf483111dff0a120c315ea165821348f31365020e2468a0059095c47`). Os 26 achados históricos pertenciam ao snapshot `dd2b5910` e não se reproduzem em HEAD nem no diff.
- **G — race:** `go test -json -race -count=1 -tags gtk3 ./internal/core/scheduler ./internal/core/fallback ./internal/core/profilepolicy ./internal/control/registry ./internal/control/host ./internal/control/handoff ./internal/nexus ./internal/nexus/store ./internal/control/web` → 7 pacotes PASS no lote (`1747` eventos PASS, `0` FAIL; `scheduler`, `fallback`, `profilepolicy`, `registry`, `host`, `handoff`, `web`); `internal/nexus` e `internal/nexus/store` estouraram 10m no lote paralelo em `store.Open`/migrate (fsync/parse SQLite sob contenção, 0 falhas de asserção) e passaram isoladamente com `-p 1` e `TMPDIR` persistente: `internal/nexus` **exit 0**, `837` PASS (`/tmp/nexus-t25-nexus-race.json`); `internal/nexus/store` **exit 0**, `195` PASS (`/tmp/nexus-t25-store-race.json`). **0 DATA RACE** nos três logs.
- **G — make test-go:** `make test-go GO_TAGS=gtk3` → **exit 0**; `78` pacotes `ok`, `14` sem testes, `4302` RUN, `3343` PASS, `19` SKIP, `0` FAIL (`/tmp/nexus-t25-test-go.txt`).
- **G — make lint-go:** `make lint-go GO_TAGS=gtk3` → **exit 0**, `0 issues`.
- **Segurança:** `make security GO_TAGS=gtk3` → **exit 0**, 0 vulnerabilidades alcançáveis; 10 achados em módulos sem caminho de chamada (`/tmp/nexus-t25-security.txt`).
- **Discriminação:** os 26 achados anteriores eram de base antiga; não há regressão. Os 19 SKIP são do baseline da suíte (não introduzidos por esta tarefa). Os timeouts em dois pacotes foram contenção de lote paralelo, comprovada por reprovação isolada verde; nenhuma supressão ou alteração de baseline.
- SHA-256 dos logs: race-lote `b2b215c24fdcd5b74f3f11172140757225422969ba9388c0948f8a27e97fc6e0`; nexus `954d1eeeb516c4e48c24dfc2299fad9ee69e6dd4542b0a1bc371d4414e3c78ba`; store `0a3724548c6e9eaef8382c91cae5ec9da1b31a663361b48cf8dafae3930f1579`; test-go `bb00de02a1837e712e9a00b54691f59c714417ad9a6542db1462840cbd2e6b64`; lint `e92606b0bf483111dff0a120c315ea165821348f31365020e2468a0059095c47`; security `4aa68e18356e3fe8bf210cd455eb0f0a0a986975c38ddae9c0e5335b0894c025`.

### T26 — QUALIDADE WEB E INTEGRAÇÃO: ACEITO

- `npm --prefix web run check:styles` — **exit 0**: 6 testes Node, allowlist de CSS, workspace e paridade de tokens (`483` literais aceitos, `0` regressões).
- W: `./node_modules/.bin/vitest run src/features/usage src/i18n src/features/work/featureAnnouncements.test.ts src/features/work/featureReveal.test.ts src/app/tour/tourTargets.test.ts` — **exit 0**, 34 arquivos/209 testes PASS.
- `npm --prefix web run typecheck`, `lint`, `lint:styles`, `format:check` — **exit 0** cada.
- `make web-verify` — **exit 0**, 10/10 gates (format, typecheck, lint, Stylelint, null-arrays, Vitest 206 arquivos/1258 testes, i18n, build, embed-sync, UI markers); relatório `DEV/validation/FRONTEND_2026-12-22T07-59-28Z.md` = `FRONTEND_LATEST.md`, SHA-256 `ea3dd3b9802b12a238e0667b1a9449fb03cad2376ed7b19c5f5663e2c08bf931`; `web/dist` e `internal/control/web/embedded` idênticos.
- `make quality GO_TAGS=gtk3` — **exit 0** (format, lint, stylelint, typecheck, lint-go 0 issues, suite Go completa, Vitest 206/1258, version-check 1.0.1); log `/tmp/nexus-t26-quality.log` SHA-256 `3eb4fdd1ccf1dc35440a0a750544aac5d6e19564cd9694702017bccf4166c9e9`.
- **HUD:** `web/src/features/hud/HudSizeControls.module.scss` já contém `padding-right: var(--nx-space-2)` (`--nx-space-2: var(--nx-spacing-2)` = 8px em `01-foundation.css`), sem entrada no baseline de tokens; arquivo SHA-256 `a627c409a55f66b917e4984cae2e155ef1b7879e4550e2a1dcc63f6c6af01bff`; baseline `ffccdb711252bf745a13902d4547f6dfcdf4ff15ca657534d832fb0cdf8eed80`. Capturas antes (`/tmp/nexus-t26-hud-before`, do run anterior de 16/12) e depois (`/tmp/nexus-t26-hud-after`, E2E atual): arte NEX equivalente, sem regressão visual; `Nexus HUD Web E2E: PASS`.
- **E2E Manager:** `node web/scripts/e2e-manager-reports.mjs` — **exit 0**. API autenticada e SQLite descartável; USD 12 → 0 → 12 → 12 sem duplicar custo, conflito/rebase, concorrência de vínculo, conta offline, revisão obsoleta, falha injetada, histórico/DB/CSV consistentes, nenhuma telemetria inventada; Axe, console e rede limpos; seis capturas PT-BR/EN/ES desktop e 390×844 em `/tmp/nexus-t25-tmp/nexus-manager-link-evidence-pzZ0Mt`; capturas inspecionadas (PT-BR desktop e mobile) sem overflow horizontal.
- SHA-256 das capturas Manager: PT-BR desktop `c751e19548ede52782a1938d124403a1a892533e6ea33a1e84b600829c24db9d`, mobile `40f3161fda45727d438269d58d5916765cd987da5793bfe551492bfa6920bd42`; EN desktop `69e0ddd4f1e5ad12e44b9a8d6a80cd264b90953174d177d3eb77e718e8e6cac7`, mobile `d8ee26d02cf5ed0994ebe81f1efc955415f9c68633ad592bb85518aa7cfa8db3`; ES desktop `65ae10ef3afa61735240606f5084bf8bb176bbe6f73c3c030d1c3dbce5a7a75f`, mobile `3c4da894bb25932e30d28b0d2ccb4374242c694a41ec4db793a0ae8e5a6121e9`. Logs: `node web/scripts/e2e-manager-reports.mjs` SHA-256 `f65e6637ed0c1d95150df9788eec866c31723bfc47430add0b3905ce5a1a2474`; `node web/scripts/e2e-hud.mjs` SHA-256 `b07c194e0556aee8238431d47b55ee6957e71614712ba61d4cba20bef89df393`.

### Estado após T25/T26

- **26/29 aceitos.** Permanecem externos: T14 (sessão descartável autorizada com esgotamento natural), T27 (manifesto/captura no SHA candidato publicado; `docs-verify` segue exit 1 para a árvore dirty) e T29 `EXTERNO/NO_GO`.
- Sem commit, push, publicação, instalação, serviço ativo ou homologação de SO.

## Usage Manager 29 — reconciliação após T25/T26 (2026-12-22T08:14Z)

- `python3 DEV/plans/usage_manager_queue.py` → **26/29 aceites**. Aceitos os 01–13, 15–26 e 28; externos T14 `EXTERNO/PARCIAL` e T27 `EXTERNO/PARCIAL`; T29 `EXTERNO/NO_GO`.
- `node scripts/verify-release-docs.mjs` → **exit 0** ("release source/documentation manifest checks passed"); `git diff --check` → **exit 0**.
- `node scripts/docs-verify.mjs` → **exit 1**: o manifesto visual não certifica as alterações locais dirty para `source_sha c212638e...` (mesma recusa de antes; capturas locais novas não equivalem a evidência de SHA publicado). Nenhum manifesto foi alterado para contornar.
- T14 sem nova prova real: não houve sessão descartável autorizada nem esgotamento natural; `nexus usage` não foi usado como sonda porque vincula credencial/deduplica perfis. T27 aguarda candidato autorizado com captura/recusa correspondente no CI.
- T29 permanece `EXTERNO/NO_GO`; conclusão integral não declarada. Sem commit, push, publicação, instalação, serviço ativo ou homologação de SO.


## Usage Manager — retomada 2026-12-22T06:54Z

- Branch e remotos locais: `release/v1.0.0`, `HEAD == origin/release/v1.0.0 == 9d7d0ec5365620af9c2bbe4420347e49ab52c518` (0/0). A árvore compartilhada permanece dirty. `.grok/` não foi lido, enumerado ou incluído em hash.
- Estado da fila: `python3 DEV/plans/usage_manager_queue.py` → 24/29 aceites; T08–T13, T15–T18 e T20–T22 estão aceitas com gates registrados. M30–M38 têm aceites suplementares locais, sem alterar a matriz original.
- Rechecagem do review independente: oito achados antigos não se reproduzem no código atual; evidência relacionada em `managerReportModel.test.ts`, `ManagerAccountsPanel.sync.test.tsx`, `ManagerPanelApp.test.tsx`, `api.test.ts` e `internal/nexus/store/manager_assignments_test.go`. O pacote Web passou em `npm run quality` (206 arquivos/1.257 testes) e `make web-verify`; o E2E Manager passou com seis capturas, Axe limpo e inspeção desktop/mobile. Os pacotes Go `nexus`, `store`, `control/web` e `capacitymonitor` passaram; race focado e lint escopado passaram.
- `node scripts/docs-verify.mjs` → **exit 1**: o manifesto não certifica alterações visuais dirty de `ManagerPanelApp`, painéis Manager, modelos, locais, API e tipos para o SHA `c212638eb4f705dbc842e71868ae873d4720d37a`. Esta falha não é resolvida sem evidência visual para o candidato exato.
- Claude direto respondeu `Not logged in`; `nexus claude --print` recusou seleção por `NO DATA` em todos os perfis. Nenhuma nova resposta Claude foi produzida. Parecer anterior e tentativa estão em `.omx/artifacts/claude-manager-design-review-20261222T034648Z.md` e `.omx/artifacts/claude-manager-continuation-20261222T0528Z.md`.
- O race Go abrangente com seleção de scheduler/continuidade/Manager encerrou sem exit code/output observável e não conta como PASS. Os gates focados listados abaixo têm resultados diretos. `make quality GO_TAGS=gtk3` e `make security GO_TAGS=gtk3` continuam bloqueados por libs nativas Wails ausentes (glib, GTK3, WebKitGTK, libsoup). Não foram instaladas dependências.
- T14 segue EXTERNO/PARCIAL; T27 segue bloqueada no candidato publicado; T29 NO_GO. Serviço `nexus-manager-internal.service` inativo; sem push, publicação, instalação ou homologação de SO.

## Usage Manager 25/26 — gates Web atuais e bloqueio do gate Go agregado (2026-12-22T07:16Z)

**Base observada:** branch `release/v1.0.0`, `HEAD == origin/release/v1.0.0 == 9d7d0ec5365620af9c2bbe4420347e49ab52c518` (0/0); worktree dirty compartilhada. Não commitado, publicado, instalado nem iniciado serviço.

### T26 — resultado Web parcial, sem aceite integral

- `cd web && npm run quality` — **exit 0**. `check:styles` e paridade de tokens passaram (6 checks Node de arquitetura/token, allowlist, workspace e paridade); Prettier, ESLint, Stylelint e `tsc --noEmit` passaram; testes Node **14/14**, Vitest **206 arquivos / 1.258 testes**. Evidência do comando: sessão de execução desta retomada, 2026-12-22.
- `make web-verify` — **exit 0**, **10/10** gates: format, typecheck, lint, Stylelint, null-safe arrays, testes, i18n, build, embed-sync e UI markers. Relatório `DEV/validation/FRONTEND_2026-12-22T07-11-50Z.md`, SHA-256 `bd6275ad1f80e8ff7dcb82d370426f9d1f3d9ceeb8cb050d7f73e109554ecbae`.
- `NEXUS_E2E_ARTIFACTS_DIR=/tmp/nexus-t26-manager-final-20261222 node web/scripts/e2e-manager-reports.mjs` — **exit 0**. API autenticada e fixture SQLite descartável; conciliação USD 12 → 0 → 12 → 12, conflito/rebase e concorrência de vínculo, conta offline, revisão obsoleta, falha de gravação injetada, histórico/DB/CSV consistentes e nenhuma telemetria inventada. Axe, console e requests sem falhas. Seis capturas foram inspecionadas visualmente, sem overflow horizontal, para PT-BR/EN/ES desktop e 390×844 mobile em `/tmp/nexus-manager-link-evidence-UnbZao`.
- SHA-256 de `web/scripts/e2e-manager-reports.mjs`: `15f906bd359b59ecd8d6c74be7864eb49130715cd261085dfdc75da62ccf913b`. Capturas: PT-BR desktop `b404f0268f2a5202415b43ecc31c9574705c865f5b9624f77cac4ef0478c23a9`, mobile `40f3161fda45727d438269d58d5916765cd987da5793bfe551492bfa6920bd42`; EN desktop `69e0ddd4f1e5ad12e44b9a8d6a80cd264b90953174d177d3eb77e718e8e6cac7`, mobile `d8ee26d02cf5ed0994ebe81f1efc955415f9c68633ad592bb85518aa7cfa8db3`; ES desktop `65ae10ef3afa61735240606f5084bf8bb176bbe6f73c3c030d1c3dbce5a7a75f`, mobile `3c4da894bb25932e30d28b0d2ccb4374242c694a41ec4db793a0ae8e5a6121e9`.
- O critério integral T26 inclui `make quality`. Tanto `make quality` quanto `make quality GO_TAGS=gtk3` — **exit 2** em `lint-go`: `pkg-config` não encontra `glib-2.0`, `gobject-2.0`, `gtk+-3.0`, `webkit2gtk-4.1`, `gio-unix-2.0` e `libsoup-3.0` necessários a Wails. O gate agregado não chegou a test-go. Não foram instaladas dependências do sistema. T26 fica **EXTERNO/PARCIAL**, apesar dos gates Web/E2E verdes.

### T25 — Go integral sem resultado aprovado

- Tentativa ampla: `go test -json -race -count=1 -tags=gtk3 ./internal/core/scheduler ./internal/core/fallback ./internal/core/profilepolicy ./internal/control/registry ./internal/control/host ./internal/control/handoff ./internal/nexus ./internal/nexus/store ./internal/control/web` — sessão terminou **exit 143**; `/tmp/nexus-t25-go-race-full.json` está incompleto. Scheduler, fallback, profilepolicy, registry, host e handoff têm resultados de pacote PASS; `internal/nexus`, `internal/nexus/store` e `internal/control/web` não têm evento terminal de pacote e o log para no meio de testes. Portanto, esse comando **não** é gate PASS.
- Foi observada outra execução em shell compartilhado: `go test -json -race -count=1 -p 1 -tags gtk3 -timeout 20m ./internal/nexus`. O processo e o binário de teste desapareceram depois de cerca de 18 minutos sem resultado acessível nesta sessão (sem exit code nem log); ela **não** foi usada como PASS. Nenhum processo Go T25 permanece ativo sob esta sessão.
- `make test-go GO_TAGS=gtk3` terminou **exit 143**, sem resumo global de sucesso. `make lint-go GO_TAGS=gtk3` e `make security GO_TAGS=gtk3` terminaram **exit 2** ao carregar os imports Wails pela mesma ausência de pacotes pkg-config. O `make quality` acima confirma a falha atual em `lint-go`.
- Complemento focado (2026-12-22T07:37Z): `go vet -tags=gtk3 ./internal/core/scheduler ./internal/core/fallback ./internal/core/profilepolicy ./internal/control/registry ./internal/control/host ./internal/control/handoff ./internal/nexus ./internal/nexus/store ./internal/control/web` — **exit 0**. `GOTOOLCHAIN=auto go run golang.org/x/vuln/cmd/govulncheck@v1.7.0 -tags=gtk3` nos mesmos nove pacotes — **exit 0**, zero vulnerabilidades alcançáveis; o scanner reportou 10 módulos com achados não alcançáveis pelo código selecionado. Isso não substitui o gate `make security ./...` que não carrega Wails.
- O trabalho específico aceito para T08–T13, T15–T18 e T20–T22 mantém evidência nos registros correspondentes. Isso não substitui o critério T25 de suite Go integral e security com saída 0. T25 fica **EXTERNO/PARCIAL**; retomada requer ambiente com as dependências Wails disponíveis e execução completa da race suite, test-go, lint-go e security.
- `node scripts/verify-release-docs.mjs` — **exit 0** (manifesto de fontes/documentação consistente). A consulta live `nexus usage` não foi acionada: `usageCmd` chama `EnsureHostCredential` e `DeduplicateAccounts` antes de exibir dados, mesmo sem `--refresh`; não é uma leitura passiva e poderia alterar vínculo/deduplicar perfis. Nenhum probe ou prompt a provedor foi enviado nesta retomada.

`git diff --check` — **exit 0**. T27 segue sem evidência visual certificável para o candidato dirty; a execução E2E local não equivale a evidência no SHA publicado.

## Usage Manager 29 — reconciliação da rodada (2026-12-22T07:32Z)

- `python3 DEV/plans/usage_manager_queue.py` — **24/29 aceites**. Aceites mantidos somente para IDs com evidência própria; T14, T25, T26 e T27 são EXTERNO/PARCIAL; T29 fica EXTERNO/NO_GO.
- `node scripts/verify-release-docs.mjs` — **exit 0**. `git diff --check` — **exit 0**.
- `node scripts/docs-verify.mjs` — **exit 1**: visual manifest não certifica as alterações locais em `ManagerPanelApp`, painéis Manager, modelos, anúncios, locales, API e tipos para `source_sha c212638e...`. A captura E2E local de 07:16Z não é evidência do SHA publicado. Nenhum manifesto foi alterado para contornar a recusa.
- T14 continua sem execução de provider nesta retomada: `nexus usage` foi inspecionado no código e faz `EnsureHostCredential` e `DeduplicateAccounts` antes da leitura; nenhum probe ou prompt foi enviado e não se fabricou prova de exaustão. Retomar somente com método passivo aprovado ou sessão descartável autorizada e quota naturalmente esgotada.
- T25/T26: gates Web/E2E locais passaram, porém os critérios integrais não podem receber aceite enquanto o host não fornecer dependências Wails e os comandos Go agregados não retornarem 0. T27 requer SHA candidato autorizado e captura/manifesto correspondente. T29 permanece NO_GO até esses critérios externos e T14 serem resolvidos.
- Sem commit, push, publicação, instalação, alteração de serviço ou homologação de SO nesta rodada.
- Complemento 07:37Z: o vet e o `govulncheck` escopados a nove pacotes do T25 passaram; o estado 24/29 e os bloqueios integrais não mudam. Depois, uma corrida serial `internal/nexus` em shell compartilhado desapareceu após ~18 minutos sem saída acessível e não conta como validação.

## Usage Manager 22 — papéis, descoberta e acessibilidade (2026-12-22T06:54Z)

- Go: `go test -json -race -count=1 -tags=gtk3 ./internal/control/web -run 'Manager|Monitoring'` — **exit 0**, 49/49 eventos de teste PASS, 0 FAIL. Incluiu boundary por Host/CIDR/IPv6, bloqueio antes de CORS/preflight, nenhuma chamada ao handler interno em rejeição, matriz de papéis/allowlist, bootstrap Manager interno sem cookie reutilizável, mutações same-origin+CSRF e rotas Monitoring.
- Web: W `./node_modules/.bin/vitest run src/features/usage src/i18n src/features/work/featureAnnouncements.test.ts src/features/work/featureReveal.test.ts src/app/tour/tourTargets.test.ts` — **exit 0**, 34 arquivos/209 testes PASS. Contraste `./node_modules/.bin/vitest run src/design-system/theme/theme.test.ts` — **exit 0**, 32/32; o gate percorre todos os presets registrados, sem contagem fixa.
- E2E: `node web/scripts/e2e-manager-reports.mjs` — **exit 0**; API autenticada com papel Manager, tentativa de escrita privilegiada negada sem alteração no inventário, tours/localização, Axe limpo e `document.scrollWidth <= window.innerWidth` em mobile de 390px para PT-BR/EN/ES. Sem erros de console/rede. Capturas inspecionadas em `/tmp/nexus-manager-link-evidence-OlsE0P`.
- Capturas: PT-BR desktop/mobile `521f520be1e85888bf02f5c7de222e933f3975498ce1864f08a482d908cc07c8` / `40f3161fda45727d438269d58d5916765cd987da5793bfe551492bfa6920bd42`; EN desktop/mobile `69e0ddd4f1e5ad12e44b9a8d6a80cd264b90953174d177d3eb77e718e8e6cac7` / `d8ee26d02cf5ed0994ebe81f1efc955415f9c68633ad592bb85518aa7cfa8db3`; ES desktop/mobile `65ae10ef3afa61735240606f5084bf8bb176bbe6f73c3c030d1c3dbce5a7a75f` / `3c4da894bb25932e30d28b0d2ccb4374242c694a41ec4db793a0ae8e5a6121e9`.
- SHA-256: `manager_role_test.go` `0b0ea860b557769855f97a6cf9a3e0e9b4fe7c2e47e067edb64913a4c5fb6bd6`; `server.go` `8d7f7979ab83e4253cf448014116c8cb857fe09807cd753796bd777f7cd5ab74`; `manager_lan_boundary_test.go` `75a8f97660a27fb54e50a0a2b5ad00b27f4f7e10fc6694945703f905667409e9`; `featureAnnouncements.ts` `1271edd5aa9058253d74777ff3426b5a7fc5dcfb2f5ceb73c09975cebf4d9f74`; `featureAnnouncements.test.ts` `d73184cf30655944e062376857a5bb3075de189d57afa67be68a492da1d28c25`; `featureReveal.test.ts` `548d04e9c38676ccdf97beaa7207e2c96aeff83bf95b12d4d8b13b13b3ca62af`; `tourTargets.test.ts` `f57311e0947ee7419119677242947b5b6efc79946b3f48cc3af33ff5467dab8e`; `locales/pt-BR.ts` `1e26661a87141bfa57b61dd0264c22661833543b6b578d2454a8e9287f59a7aa`; `locales/en.ts` `c2b4d441fc0e5bd349f69a6e052e8d2540544f794f034960ed1c0a9f68ddb823`; `locales/es.ts` `dc08466bf56ec864e76a0b750adc8d55bc94fa26eb2e870390c668327012536c`; E2E `e2e-manager-reports.mjs` `15f906bd359b59ecd8d6c74be7864eb49130715cd261085dfdc75da62ccf913b`.

## Usage Manager 21 — previsão e ociosidade (2026-12-22T06:46Z)

- Gate Go: `go test -json -count=1 -tags=gtk3 ./internal/nexus/store -run 'Manager|Coverage'` — **exit 0**, 15 eventos de teste PASS, 0 FAIL. Log JSON: `/tmp/nexus-t21-coverage-current.json`. `TestManagerCycleCoverage` confirma 4 ciclos sem sinal, 5 a exatamente 30% sem sinal, reset partido e ciclo incompleto sem sinal, 5 ciclos completos a 29% com sinal, e zero observado diferente de ausência; `TestManagerCycleCoverageMergesAliasBuckets` mantém uma célula conservadora por trecho.
- W focal: `npm exec -- vitest run src/features/usage/managerReportModel.test.ts src/features/usage/ManagerReportsPanel.cost.test.tsx src/features/usage/ManagerOverviewPanel.test.tsx` — **exit 0**, 3 arquivos/23 testes PASS. Testes cobrem média apenas de ciclos completos, sinal de grupo sem somar ciclos de contas distintas, ausência diferente de zero e projeção com confiança identificada. O W de 34 arquivos/208 testes e typecheck/lint/stylelint/format passaram em T20 no mesmo snapshot; E2E Manager atual também cobriu projeção até o reset.
- Regra conferida: só ciclos concluídos com reset/duração conhecidos e quatro trechos observados contam; troca de reset não combina amostras; sinal exige pelo menos cinco ciclos completos com média estritamente abaixo de 30%. Mapa de calor expõe lacunas e legenda; nenhuma previsão altera plano ou alocação.
- SHA-256: `store/manager_metrics.go` `c0c8ba4962ae0de76da1023c35cc9004c8305e07fe2b49e65231f974b472f569`; `store/manager_metrics_test.go` `17cb60a7d5039f3ce8f09736564c2d865bb82f9e20820f50a5582fff400c5816`; `store/manager_report.go` `0d1c8a3387fef88455def966ced12780549f9221eec86340af8ef2c5e9d9e94c`; `store/manager_report_test.go` `7c8ec7f6d25adbcefa2ab8472670f966fbcc9d7a238483f717da049a55dc968a`; `managerReportModel.ts` `7168b4d99b5c2d0e0baca85a59353d2f1052ac0b6367724983008d6e59378343`; `managerReportModel.test.ts` `6208d3fd3f29b0954b841de01af0ac8b4deefb0b659f3901de0baecfaa184c30`; `ManagerCycleHeatmap.tsx` `c997e5d3b2dbaa0a2f1491bf46afc9d638cbe0c61d3f6b47d6ddcb633241cb0a`; `ManagerReportsPanel.tsx` `e173a618a73b39c49a02e96b4aac8f240f69fa2312b2735130dcd73ecd69658e`; `ManagerOverviewPanel.tsx` `75780f6d271a9280d39ac129c23bf6405bdc55419fc026110acf2deb9b8cc002`; `ManagerOverviewPanel.test.tsx` `f78d59b07c3478670246ef27b876ae0ada045371539a43ecc1240084554add70`.

## Usage Manager 20 — relatórios de pessoa, equipe e provedor (2026-12-22T06:44Z)

- Gate Go: `go test -json -count=1 -tags=gtk3 ./internal/nexus/store ./internal/control/web -run 'Manager|Manual'` — **exit 0**, 74/74 eventos de teste PASS e 0 FAIL; pacotes `store` e `control/web` passaram. JSON coletado em `/tmp/nexus-t20-manager-current.json`.
- Casos efetivamente selecionados: `TestManagerReportWindowsSeparatesDimensionsAndDeduplicatesAliases`, `TestManagerReportSeparatesCostEvidenceAndAttribution`, `TestManagerReportWithoutCostEvidenceStaysUnknown`, contas offline e histórico sem atribuição, alias/ciclo, moeda, vínculos e assinaturas manuais, concorrência e falha entre gravações. O modelo/UI cobre custo uma vez por conta/janela, moeda e ausente versus zero.
- W: `./node_modules/.bin/vitest run src/features/usage src/i18n src/features/work/featureAnnouncements.test.ts src/features/work/featureReveal.test.ts src/app/tour/tourTargets.test.ts` — **exit 0**, 34 arquivos/208 testes PASS. `npm run typecheck`, `npm run lint`, `npm run lint:styles` e `npm run format:check` — exit 0.
- Navegador: `node web/scripts/e2e-manager-reports.mjs` — **exit 0**. API autenticada, banco SQLite descartável e CSV reconciliados; custo USD 12 → 0 → 12 → 12 sem duplicação, conta offline, conflitos/falha de escrita e histórico cobertos. Seis capturas PT-BR/EN/ES desktop/mobile sem erros de console/rede e Axe sem violações: `/tmp/nexus-manager-link-evidence-Z0WYCr`.
- SHA-256: `handlers_manager_report.go` `685e9e9db305058e15430fe38d64e7cffe98f488398934e90de7d8628ba7c5ab`; `handlers_manager_report_cost_test.go` `abfef20717288874c3c0d09c8b496e3e40712c011dbe6898deff09d8395337ee`; `handlers_manager_subscriptions_test.go` `25f4b7f70b53c453e36eade4af31135657efb962de6046c42d67ce694acdcc3c`; `store/manager_history.go` `d4d971a7216f7c85ad1223034309dfd5529b8cd4d378f03d1c89a54ee2c38e54`; `store/cost.go` `9a5e68c714359ee8d058737e8126cb06d990bd9684defc90bce6cb896f8e04b7`; `ManagerReportsPanel.tsx` `e173a618a73b39c49a02e96b4aac8f240f69fa2312b2735130dcd73ecd69658e`; `ManagerReportsPanel.cost.test.tsx` `aa1a1571239efeeb4ab9814d2f724ba0459a199ea1656a94543c19836b998bc0`; `ManagerReportGroups.tsx` `acbf69c9b9baf2e74f36ad706f50f70099ac0e5b80b3fa33aea65e312e4ffc3c`; `ManagerReportGroups.test.tsx` `a3231f8c0687a379a977c9e5d95e11638b67fc179a5a8477fc3559f901bf1d26`; `managerReportModel.ts` `7168b4d99b5c2d0e0baca85a59353d2f1052ac0b6367724983008d6e59378343`; `managerReportModel.test.ts` `6208d3fd3f29b0954b841de01af0ac8b4deefb0b659f3901de0baecfaa184c30`.

## Usage Manager 17 — controle autenticado e histórico (2026-12-22T06:40Z)

- Separação de execução da correção manual já presente: o handler `handleProfileMonitoring` aceita GET/PUT em `/api/v1/profiles/monitoring`, exige sessão `CanControl()`, CSRF via middleware de auth, valida revisão esperada, persiste revisão/histórico com ator e instante, retorna 409 com estado atual e proíbe Manager/Viewer.
- Go: `go test -json -race -count=1 -tags=gtk3 ./internal/control/web -run 'Monitoring|ManagerRole'` — **exit 0**, 7 eventos PASS, 0 FAIL. Cobre `TestMonitoringControllerOnlyPersistsRevisionAndHistory` (anônimo 401, sem CSRF 403, controller 200 com revisão/histórico, conflito 409 com estado atual, GET de histórico), `TestMonitoringControllerOnlyRejectsManagerViewerAndUnknownMethods`, `TestAgentConfigApplyRefusesMonitoringOnlyProfile` e três testes de `ManagerRole`/allowlist.
- Web: `cd web && ./node_modules/.bin/vitest run src/features/usage src/i18n src/features/work/featureAnnouncements.test.ts src/features/work/featureReveal.test.ts src/app/tour/tourTargets.test.ts` — **exit 0**, 34 arquivos/208 testes PASS. `npm run typecheck`, `npm run lint`, `npm run lint:styles` e `npm run format:check` — todos exit 0.
- E2E de navegador: `node web/scripts/e2e-onboarding-accounts.mjs` — **exit 0**, "Accounts balancing + onboarding E2E: PASS"; o fluxo novo reserva o perfil `codex:work`, verifica o badge "Somente monitoramento" e a ausência de "Abrir terminal", confirma "Permitir execução" com aviso de sessão ativa, recarrega a lista e verifica o retorno ao estado executável; requisições PUT conferidas com revisões 0 e 1. Capturas inspecionadas: `/tmp/nexus-t17-usage-states-20261222/accounts-monitoring-reserved.png` e `accounts-monitoring-reactivated.png`; SHA-256 `9a2cb12634e6da35345e1b2a6e4ee8d6e61099b46674386cdeab4b6e92971089` e `15d3deacfef7aa85924116799443b6a235e4eb9ed3ed5cdb844c86e85514cc26`.
- SHA-256: `e2e-onboarding-accounts.mjs` `e5bdad46a8298d766d0be611fd470f73f0304834fcf530052a00f0653da0c942`; `handlers_profile_monitoring.go` `f9797f1146ef315169af561769ad5d6edfb60e696cdc718a8217d5dd2c42d82e`; `handlers_profile_monitoring_test.go` `49423db62bb4410024db79b09d9ac2c7d56e58087dfaf57bb75707790f4aeb80`; `manager_role_test.go` `0b0ea860b557769855f97a6cf9a3e0e9b4fe7c2e47e067edb64913a4c5fb6bd6`; `handlers_manager_history.go` `4095a0c352b38d9a6ec29312df607b458ec565eb1f225332c68f94804695f740`; `handlers_manager_history_test.go` `5b28657927d7ca42387d5c751561df940518b4cb6f2fdf9ff697b7a5ef098eae`; `UsageAccountCard.tsx` `3344bdc49e81defccdc76dd9677513d76344defc3ed8585ecd7825d45be9b873`; `UsageAccountCard.test.tsx` `7b4d56eebb0407683ef378535c82238baf3637e90ff513f7dc8c8ade11c23896`; `UsageSurface.tsx` `b7a4c2f88a8559fa20200dad539794b202f17e9546a371bbda818969a836339d`.

## Usage Manager 16 — corrida de admissão com lançamento (2026-12-22T06:17Z)

- HEAD base/remoto `9d7d0ec5365620af9c2bbe4420347e49ab52c518`; árvore compartilhada preservada. O código de admissão já estava implementado no dirty diff; esta rodada revalidou o critério no estado atual sem alterar produto.
- `go test -json -race -count=3 -tags=gtk3 ./internal/core/profilepolicy ./internal/control/launcher ./internal/profile -run 'Admission|Monitoring|Recreated'` — **exit 0**; 339 eventos de teste PASS (incluindo subtestes nas três repetições), 0 FAIL. Pacotes: profile 5.543s, launcher 27.303s, profilepolicy 96.864s; repetição idêntica anterior também PASS.
- Critérios cobertos: `TestMonitoringAdmissionAcrossProcesses` prova as duas ordens da corrida entre processo de lançamento e ativação (`activation wins` recusa admissão sem iniciar worker; `reserved launch blocks activation` com uma única vitória), que sessão/runtime ativo não é encerrado e que reinício mantém o bloqueio enquanto o holder vive; `TestMonitoringAdmissionReconciliation` e casos de leitura corrompida provam falha fechada (`ErrAdmissionUnavailable`) e reconciliação apenas após morte provada. `TestMonitoringAdmissionSurvivesRename`, `TestMonitoringAdmissionBlocksRecreatedGeneration` e `TestMonitoringRecreatedGenerationBlockedByHandedOffRuntime` cobrem rename/remoção/recriação com geração; `TestMonitoringExecutionProcessCounter` confirma contador de processo de trabalho zero sob marcador.
- SHA-256: `profilepolicy/admission.go` `e3ce6c154024e26c7234268fcf3be52ec8ff1f1fdaff832dfbdb5a2858e3f224`; `profilepolicy/monitoring.go` `79526b1adb9f9075e368d8d39b61345d540cd30f0a9f187fe9279c5bbd074a5a`; `launcher/launcher.go` `98a5ad56d85ae47555a10c0134b9289c4d0174b7ea4d874cd5c0948df65e7d6e`; `launcher/admission_process_test.go` `3a1fcd2e56afaef15f3f7ae2663e3e5cb9c774c884b3286f0489d6e8801229be`; `profile/admission_generation_test.go` `3f42d4900a5f0f8ebe74bc810cbf306d605c5f47454a35abf00b3b028137b9e7`; `profile/admission_regression_test.go` `8565888e6bc4cf1c7ee2393f45ca6ca330d7532c758b35fa6ba2e8b7e6cad2d8`.
## Usage Manager 12 — recuperação após interrupção (2026-12-22T06:12Z)

- Causa reavaliada: o código já executava `ReconcilePendingContinuities()` ao construir `RuntimeApplicationService`, usado por `NewAPIHandler` durante a inicialização da API, e `handoff.Service.reserveContinuity()` reconcilia uma operação pendente antes de tentar novamente. A lacuna era a ausência de regressão que cobrisse essa composição; não foi duplicado o mecanismo.
- Adicionado `TestRuntimeApplicationServiceReconcilesContinuityOnStartup`: prepara journal e claim em arquivo, reabre o registry para simular restart, constrói o serviço de runtime e prova abandono apenas em `PREPARED` com owner/fonte comprovadamente mortos, liberação da reserva, ausência de novo launch e segunda inicialização idempotente.
- Gate: `go test -json -race -count=1 -tags=gtk3 ./internal/control/registry ./internal/control/handoff ./internal/nexus -run 'Recovery|Continuity|Rollback'` — **exit 0**, 87 testes selecionados (incluindo subtestes), 0 FAIL. Pacotes: registry 1.271s, handoff 1.323s, nexus 38.565s. Cobriu operação durável, recuperação após restart, sucessor vivo adotado uma vez, owner vivo preservado, PID reutilizado, journal inválido, interrupção pré-lançamento e ambiguidade após a fronteira de launch.
- SHA-256: `internal/nexus/runtime_application.go` `b1f61da756d4f5cf089dc0d80426ca0ce223b16244a3028e45f840b44d2ae2b2`; `internal/nexus/runtime_application_test.go` `0178bf8ac8fb250ebb75955822f67be2fbb360ad5c16818d33a552dc00d93ad9`; `internal/control/registry/continuity_recovery.go` `4f0b3eb8343184919339ae8e7f2f97ee32a457b54aaa66086e448b2c209dbd44`; `internal/control/registry/continuity_recovery_test.go` `e9f8b86d7ff53229493b9a66daba2fea6f915fcef572e861f351a51f544d05a1`; `internal/control/handoff/service.go` `152eb99941fcf4979cb1de73114d1066c96b22b1dc9c8ae6a78dce222bb38665`.
- Resultado e log JSON sanitizado local: `/tmp/nexus-t12-recovery-startup.json`. `git diff --check` passou depois da alteração.

## Usage Manager 16 — admissão concorrente e mudança de política (2026-12-22T06:17Z)

- A revisão confirmou que `AdmitExecutionWithOptions()` e `updateMonitoringPolicy()` usam `usagegen.WithLock`; a política só é ativada após revalidar registros de sessão, reservas pendentes e estado persistido. Registros opacos não são liberados por tempo ou apenas pelo desaparecimento de um PID filho registrado.
- Gate literal: `go test -json -race -count=3 -tags=gtk3 ./internal/core/profilepolicy ./internal/control/launcher ./internal/profile -run 'Admission|Monitoring|Recreated'` — **exit 0**, 339 eventos de teste PASS e 0 FAIL em três execuções; profilepolicy 96.839s, launcher 27.405s e profile 5.620s. `TestMonitoringAdmissionAcrossProcesses`, `TestMonitoringAdmissionActivation`, rename/recreate e read-failure foram selecionados.
- Evidência de concorrência: quando o lançamento reserva primeiro, ativação falha e nenhum marker é escrito; quando ativação vence, o launcher não inicia worker. Runtime ativo permanece intacto. Restart mantém a reserva enquanto owner está vivo e reconcilia após morte provada. Estado inválido falha fechado. Descendente opaco continua bloqueado sem atestado de containment, incluindo janela de crash do supervisor.
- SHA-256: `profilepolicy/admission.go` `e3ce6c154024e26c7234268fcf3be52ec8ff1f1fdaff832dfbdb5a2858e3f224`; `profilepolicy/admission_test.go` `979fd1f870aac0682bfec9278d2e0d420b62672a38555b3e8662b9d71d31870c`; `profilepolicy/monitoring.go` `79526b1adb9f9075e368d8d39b61345d540cd30f0a9f187fe9279c5bbd074a5a`; `launcher/admission_process_test.go` `3a1fcd2e56afaef15f3f7ae2663e3e5cb9c774c884b3286f0489d6e8801229be`; `launcher/launcher.go` `98a5ad56d85ae47555a10c0134b9289c4d0174b7ea4d874cd5c0948df65e7d6e`; `profile/admission_regression_test.go` `8565888e6bc4cf1c7ee2393f45ca6ca330d7532c758b35fa6ba2e8b7e6cad2d8`; `profile/admission_generation_test.go` `3f42d4900a5f0f8ebe74bc810cbf306d605c5f47454a35abf00b3b028137b9e7`.
- Resultado e log JSON sanitizado local: `/tmp/nexus-t16-admission-race.json`. `git diff --check` passou.

## Usage Manager 13 — PTY integrado e recuperação (2026-12-22T06:26Z)

- Gate integrado: `go test -json -race -count=1 -tags=gtk3 ./internal/control/host ./internal/control/handoff ./internal/control/web ./internal/nexus -run 'Continuity|TerminalHandoff|Discover|Rollback'` — **exit 0**, 72/72 eventos PASS, 0 FAIL. Pacotes: host 1.176s, handoff 1.326s, web 4.661s, nexus 43.423s. `TestContinuityPTYEndToEnd` selecionado: origem PTY encerra antes do sucessor escrever, descoberta tardia conclui, registry reinicia antes de metadados finais, sucessor vivo é adotado idempotentemente, cliente reconecta e entrada volta uma vez; ficam dois runtimes, sem origem viva.
- Corrigido falso teste de persistência: `TestAccountHandoff_CheckpointFailureAborts` antes enviava para perfil inexistente e falhava em preflight. Agora faz o alvo sintético estar autenticado e cria um arquivo no caminho `checkpoints`, provocando falha verdadeira em `SaveCheckpoint`; confirma erro de persistência, zero launch, origem RUNNING e claim/journal inexistentes/liberados.
- Complemento: `go test -json -race -count=1 -tags=gtk3 ./internal/control/handoff -run 'CheckpointFailure|Cancellation'` — **exit 0**, 2/2 eventos PASS (`TestAccountHandoff_CheckpointFailureAborts`, `TestWaitForProcessStopHonorsCancellation`). O conjunto integrado também seleciona rollback, revogação, limite de saltos, falta de alvo, descoberta e terminal autenticado.
- SHA-256: `handoff/handoff_pty_test.go` `378cb9c46c8e37587b3945c23bfd3f89035ad85a65837ecd6a467b5e7d120a5f`; `handoff/handoff_test.go` `be59a0684ae62609a5fc96903492163b646d97f040e81b4dad0290bfa63ca903`; `handoff/process_wait_test.go` `fc53970cd9dfabd7c27a219968150db6aaea02fdb94efa28ab71cfc6120f6bc7`; `handoff/continuity_claim_test.go` `1f08a8eb69f5e4cafb1bf21d9931946ca8cf94382d2eb0ac4b97e440146645c4`; `registry/continuity_recovery_test.go` `e9f8b86d7ff53229493b9a66daba2fea6f915fcef572e861f351a51f544d05a1`; `host/session_discovery_test.go` `29dbc3e432bcfc95a439b5811d3c59bb4e86c62a79e8edb712b29b1107c50804`; `web/terminal_handoff_authenticated_test.go` `4065ddcad15c3df09e17aab4c851ccfa2e32370a768deecdad1978386605b507`; `nexus/continuity_controller_test.go` `49d1d4b4b0e7862e3d852f96980bf27ca26d8232dac4bbdeb5cc5b32113a25af`.
- Complemento de cobertura T13 (2026-12-22T06:34Z): novos casos `TestContinuityCancellationPreservesOriginBeforeTargetStart`, `TestContinuityCancellationPreservesOriginAndLeavesRecoveryExplicit`, `TestContinuityContextHandoffPersistsCheckpointAndAgentIdentity`, `TestContinuityHopLimitRefusesBeforeStop` e `TestContinuityWithoutTargetPreservesOrigin`; `TestContinuityPTYEndToEnd` agora também executa detach/reattach sem matar o PTY e verifica checkpoint, lineage e Agent/projeto. Reexecução do gate `go test -json -race -count=1 -tags=gtk3 ./internal/control/host ./internal/control/handoff ./internal/control/web ./internal/nexus -run 'Continuity|TerminalHandoff|Discover|Rollback'` — **exit 0**, 77 eventos PASS, 0 FAIL; host 1.195s, handoff 1.396s, web 4.588s, nexus 49.372s. `TestAccountHandoff_CheckpointFailureAborts` isolado com `-race` — 1 PASS, 0 FAIL. Logs: `/tmp/nexus-t13-pty-race.json`. Hashes atuais: `handoff_pty_test.go` `b466daf2c6a8a457d3ff10e92cdf0becbdf3fe6fbafce05a2cd1810b90f56c5e`; `continuity_session_id_test.go` `d7570358345ee1c9aee436d7dcc7570706b4efa526f2c233e8f0a255a92ba5c2`; `nexus/continuity_controller_test.go` `aa2789100722709b4c82cd6cd8d69e6739c6ded9252ff253a6f8a7792977ed21`; `registry/continuity_recovery.go` `4f0b3eb8343184919339ae8e7f2f97ee32a457b54aaa66086e448b2c209dbd44`.
- Logs JSON: `/tmp/nexus-t13-pty-race-final.json`, `/tmp/nexus-t13-handoff-aux-final.json`. `git diff --check` passou.

## Usage Manager 08 — elegibilidade comum (2026-12-22T05:53Z)

- HEAD base/remoto `9d7d0ec5365620af9c2bbe4420347e49ab52c518`; alterações locais preservadas. Gates específicos reexecutados após encerrar o race amplo que estava ativo, com saída coletada diretamente nesta sessão.
- `go test -json -race -count=1 -tags=gtk3 ./internal/core/quota ./internal/core/scheduler ./internal/nexus -run 'Eligibility|Balanced|Continuity|Fallback'` — **exit 0**; 78 testes principais distintos, 108 eventos PASS incluindo subtestes, 0 FAIL. Pacotes: quota 1.055s, scheduler 4.535s, nexus 48.348s.
- Aceite observado: seleção comum, balanceada e continuidade concordam para Codex semanal elegível/esgotado, AGY 5h e AGY semanal isolada; também recusam fonte desconhecida e preservam o grupo do modelo original. `TestContinuityAndLaunchEligibilityParity`, `TestContinuityAndLaunchEligibilityParityForModel` e gates de elegibilidade/balance/fallback estavam efetivamente selecionados.
- SHA-256: `quota/eligibility.go` `e3ee8d5b5a1294f058edb693f0df015cabb16185b1e49a045fd6f80d8f11aed7`; `scheduler/rotation.go` `cbaf3b0cabab1deb74abccf36d8a54ca453e3a7356f83215e288243f275b9d90`; `scheduler/scheduler.go` `0cfda9ee205b3433a67408e25a77d0dc8fb746add3b1ad3909637695272d7bb3`; `scheduler/aliases.go` `fd02606da3fb507529b00055236e04b92c02d949fcd604eb7e5ed01a3f94fd9d`; `nexus/continuity_controller.go` `9bbb99410e4c26157bfe133d95fd3d23ce3bedf7bfa11f21c83248227dbfdbd2`; `continuity_eligibility_parity_test.go` `a796aa6902d10a5a9448fa295f02fd898ceb9310a50b86b10639425e7d781038`.

## Usage Manager 15 — política em todas as entradas (2026-12-22T05:53Z)

- `go test -json -race -count=1 -tags=gtk3 ./internal/core/profilepolicy ./internal/core/fallback ./internal/control/driver ./internal/control/launcher ./internal/app ./internal/nexus -run 'Monitoring|ExecutionPolicy'` — **exit 0**; 49 testes principais distintos, 103 eventos PASS incluindo subtestes, 0 FAIL. Pacotes: driver 1.389s, app 1.184s, fallback 4.420s, launcher 10.036s, profilepolicy 32.929s, nexus 33.780s.
- Os casos selecionados cobrem a matriz de entradas, política reservada, leitura de quota permitida, seleção explícita separada, execução recusada e preservação da origem. A corrida de admissão interprocesso continua pertencendo a T16 e não é aceita por este resultado.
- SHA-256: `profilepolicy/monitoring.go` `79526b1adb9f9075e368d8d39b61345d540cd30f0a9f187fe9279c5bbd074a5a`; `profilepolicy/monitoring_test.go` `3f7ce09a849c2d7508f0a517054416e5a470695d7701b30e2163220dc5270e4e`; `profilepolicy/admission.go` `e3ce6c154024e26c7234268fcf3be52ec8ff1f1fdaff832dfbdb5a2858e3f224`; `fallback/fallback.go` `4a5affa9867c6e5ae188c3070b09c8ac97bdafdd941c6cc7bc45a5cdc844006b`; `driver/driver.go` `58ba1924991a0e8268d6b62b70b802cef39e8f774c4578e1c06c7cb34607cca1`; `launcher/launcher.go` `98a5ad56d85ae47555a10c0134b9289c4d0174b7ea4d874cd5c0948df65e7d6e`; `launcher/sandbox_command.go` `c125bac17e31e70b17f16fa9f27e4ec3611293d203092c44f4a8eb15907ee3df`; `app/control_cmd.go` `bc2d376050ef36425df55b03f84fc9feb7733dcd0900bf39d56221dfa7734796`.

## Usage Manager 18 — inventário, aliases e sincronização (2026-12-22T05:53Z)

- `go test -json -count=1 -tags=gtk3 ./internal/nexus/store -run Manager` — **exit 0**; 15/15 eventos de teste PASS em `internal/nexus/store` (3.958s). `npm --prefix web exec -- vitest run src/features/usage/managerAccountsModel.test.ts src/features/usage/ManagerAccountsPanel.sync.test.tsx` — **exit 0**, 2 arquivos/24 testes PASS em 4.41s.
- Os casos provam deduplicação de duas aliases para uma cobrança, fusão de janelas complementares sem colapsar resets, preferência pela medição válida mais nova, limites de ciclos/atribuição e edição simultânea de pessoa/equipe com conflito de revisão e preservação do rascunho. `TestManagerObservedPeakSeparatesCyclesAndAssignments`, `TestManagerObservedPeakCollapsesAliasSamplesPerBucket`, `TestManagerCycleCoverageMergesAliasBuckets` e testes Web de `managerSync`/`rebaseManagerDraft` passaram.
- A evidência W geral deste snapshot também passou: `npm run quality` (206 arquivos/1.257 testes), `make web-verify` (relatório `DEV/validation/FRONTEND_2026-12-22T05-17-15Z.md`) e `node web/scripts/e2e-manager-reports.mjs` (seis capturas PT-BR/EN/ES desktop/mobile, Axe sem violações, sem erro de console/rede). Esses gates não aceitam T20–T22 automaticamente.
- SHA-256: `managerAccountsModel.ts` `20fd921ea8021e9c824d9c3db143baf6f20f54493de08a471096ee7c270337a7`; `managerAccountsModel.test.ts` `284e6ed95722af86d4b35f7dc9a25b9f4e36a4c7c42a66c72a424a2daec59ecd`; `ManagerAccountsPanel.tsx` `27c81f01408643d5f649e8394e6395734405eacd40444530401b3acdf7c9df85`; `ManagerAccountsPanel.sync.test.tsx` `a88fcc5b9127521b40f5cc604aefcc4f9a7f3d539e08df6d14e6d7179fa6f787`; `store/manager_metrics.go` `c0c8ba4962ae0de76da1023c35cc9004c8305e07fe2b49e65231f974b472f569`; `store/manager_metrics_test.go` `17cb60a7d5039f3ce8f09736564c2d865bb82f9e20820f50a5582fff400c5816`.

## Usage Manager 09 — aliases, exclusão e cooldown (2026-12-22T05:57Z)

- `go test -json -race -count=1 -tags=gtk3 ./internal/core/scheduler ./internal/nexus -run 'Alias|Rotation|Continuity|Balanced'` — **exit 0**; 90 testes principais distintos, 118 eventos PASS incluindo subtestes, 0 FAIL. Pacotes scheduler 4.609s e nexus 35.970s.
- Revisão do snapshot confirmou agrupamento antes do ranking pela identidade verificada, representante elegível/recente, propagação de exclusão e cooldown por escopo, mudança de representante sem repetir identidade, binding obsoleto sem suplantar observação nova e novos bloqueios finais no salto de continuidade. Nenhum merge por e-mail de identidade não verificada.
- SHA-256: `scheduler/aliases.go` `fd02606da3fb507529b00055236e04b92c02d949fcd604eb7e5ed01a3f94fd9d`; `scheduler/rotation.go` `cbaf3b0cabab1deb74abccf36d8a54ca453e3a7356f83215e288243f275b9d90`; `scheduler/scheduler.go` `0cfda9ee205b3433a67408e25a77d0dc8fb746add3b1ad3909637695272d7bb3`; `alias_identity_test.go` `3bb95e54383d863990490fd5784debde2f158618d8d8b4e1d28023285c6151fa`; `alias_regression_test.go` `0fe06b3af1073cc00d2e335edadb2b9714bac4300e6f78d8fddb5e8561287616`; `rotation_identity_scope_test.go` `bdf3ede47652b5d46d86fbfeed0b9c75a6c1aca44b6847da4a2112be4136b8b3`; `cooldown/cooldown.go` `479a7e839445907851eb601f3b4d866320dd426a304ce9a4b484b326d07c3187`; `nexus/continuity_controller.go` `9bbb99410e4c26157bfe133d95fd3d23ce3bedf7bfa11f21c83248227dbfdbd2`; `continuity_alias_identity_test.go` `e45ed17ddc5288ed65e94ab1d9fd845a17a95a6dd3f1bd22fed8cf8f86433b93`; `continuity_lineage_cooldown_test.go` `e32836de48711e0e75ec2f1732046f77fc508b8cdb2e71cedf35c9d1111e78eb`; `continuity_final_revalidation_test.go` `f4ffc40eb61812b0bc9deb9b7db5f474c49949bf9a07e0c6cb6435f085085ce2`.

## Usage Manager 10 — distribuição concorrente e reinício (2026-12-22T06:01Z)

- `go test -json -race -count=3 -tags=gtk3 ./internal/core/scheduler -run 'Balanced|Rotation'` — **exit 0**; 23 testes principais distintos, 93 eventos PASS incluindo subtestes, 0 FAIL; pacote scheduler 10.929s.
- `TestBalancedDistributionAcrossProcesses` sincronizou 30 processos por barreira, cada um com seletor recém-criado e cursor persistido; em cada uma das duas rodadas houve `a:10 b:10 c:10`. O comando repetiu esse cenário três vezes e as seis rodadas ficaram 10/10/10. A mesma seleção cobriu empate com conta ocupada; a suíte filtrada cobriu também prioridade por saldo, cache stale e estado totalmente esgotado/próximo reset.
- SHA-256: `scheduler/rotation.go` `cbaf3b0cabab1deb74abccf36d8a54ca453e3a7356f83215e288243f275b9d90`; `scheduler/scheduler.go` `0cfda9ee205b3433a67408e25a77d0dc8fb746add3b1ad3909637695272d7bb3`; `rotation_process_test.go` `2abd00b89ced39cbc40d058f33f8726bb8cb70f99712199fe2d7ed889f970100`; `session_load_test.go` `f9abd8ae847d49534d48bda3fc1108fd4a001283d058095e601c0fb7073d5d7d`; `rotation_exhausted_test.go` `f4814d8ab46d3cf676a9194a7c8ff1f8fe6d0df3ae0703f46ca4cf5972cab9ad`; `scheduler_test.go` `f86684e2a8ef374893865620b51dfe491159066f7f4108596e4296a36130b5ed`.

## Usage Manager 11 — titularidade única da troca (2026-12-22T06:05Z)

- `go test -json -race -count=1 -tags=gtk3 ./internal/control/registry ./internal/control/handoff ./internal/nexus -run 'Claim|Handoff|Continuity|QuotaMonitor'` — **exit 0**; 127 testes principais distintos, 171 eventos PASS incluindo subtestes, 0 FAIL. registry 1.376s, handoff 22.044s, nexus 51.822s.
- `TestManualAndAutomaticHandoffSingleOwner` e `TestManualAndAutomaticHandoffCrossProcess` exercitam atores manual/terminal/monitor na mesma reserva em processos/registros concorrentes; um titular vence. `ClaimContinuity` e `ReleaseContinuity` mantêm token/razão e não deixam token estrangeiro liberar; guardas de revogação, erro de leitura, destino recusado e falha preservam a origem. As fixtures usam launcher que falha caso um provider real seja iniciado.
- SHA-256: `registry/continuity_claim.go` `e67a6e2f4ba15eb5649b6c8f3faacf17a04e371d087bc985a47faf64f1aa8d55`; `registry/continuity_claim_test.go` `f1aa6a465bc5aa21c143784097f19a5fb1e32328061763923152304b6ef74c6a`; `handoff/continuity.go` `e47205aeb1fc3ab0401481a62875053d12f221aef649f771b52de587bdca9fd9`; `handoff/continuity_claim_test.go` `1f08a8eb69f5e4cafb1bf21d9931946ca8cf94382d2eb0ac4b97e440146645c4`; `handoff/continuity_rollback_test.go` `124b158442b073588cc64fd0f55634619d82c95a9b349dbf95f4048bc1b2153c`; `nexus/continuity_controller.go` `9bbb99410e4c26157bfe133d95fd3d23ce3bedf7bfa11f21c83248227dbfdbd2`; `nexus/continuity_guard_test.go` `c4565f0229c1e8f398ea2c3bb9dee32a5323b2a8e27a6f8485bb143a469cc194`; `nexus/continuity_alias_identity_test.go` `e45ed17ddc5288ed65e94ab1d9fd845a17a95a6dd3f1bd22fed8cf8f86433b93`.

## B4/D — sessão Manager e gate de continuidade/fuzz (2026-12-21)

- **Reprodução (RED):** `go test -count=1 ./internal/control/web -run TestManagerRoleIsConfinedToManagerAllowlist` falhou com `403 {"error":"manager session: this device cannot change the workspace"}` em `POST /api/v1/session/logout` e `POST /api/v1/session/rotate`. Um dispositivo remoto Manager não conseguia encerrar a própria sessão.
- **Correção:** `managerWriteAllowed` aceita exatamente `/api/v1/session/logout` e `/api/v1/session/rotate`; o path já era permitido e a rotação preserva `Role` (`auth.RotateSession` copia `previous.Role`). Nenhuma outra rota ganhou escrita.
- **GREEN:** `go test -count=1 ./internal/control/web -run 'TestManagerRole|TestSessionRotate|TestSessionLogout|TestUnknownRemoteRole'` → PASS (5 testes).
- **Fuzzers novos:** `FuzzHandoffPackDecode` (decoder do pack) e `FuzzAuditEntryHashStability` (hash da cadeia). `go test -fuzz=FuzzAuditEntryHashStability -fuzztime=10s ./internal/nexus/store` → 174.910 execuções, PASS; `pack_fuzz_test.go` idem por 10 s, sem achado. Seeds rodam como testes normais (`go test -run 'Fuzz'`) → PASS em handoff e store.
- **Gate de CI:** job `continuity-fuzz` em `.github/workflows/ci.yml` (suíte race de continuidade + 6 alvos de fuzz com 15 s). `TestContinuityAndFuzzGateRunsInCI` provou RED (sem o job) e GREEN; `yaml.safe_load` → job presente.
- **Limite:** o job não rodou no runner do GitHub nesta sessão (sem push). `golangci-lint run ./internal/control/handoff ./internal/nexus/store` → 0 issues.
- **Allowlist exata (endurecimento):** `managerAllowedPaths` virou um set com match exato em vez de `HasPrefix` — antes, uma rota futura irmã de qualquer prefixo permitido herdaria acesso a um dispositivo restrito sem revisão. O teste cobre oito rotas "quase-permitidas" (`/api/v1/resources/refresh`, `/api/v1/manager/report/extra`, `/api/v1/session/extra`, ...); todas 403.
- **UI de saída do painel:** `ManagerPanelApp` ganhou "Encerrar sessão" (`ManagerPanelApp.tsx`, `web/src/api.ts` `logoutSession`). Retorna `false` e mostra alerta quando o servidor não confirma; o logout local ocorre sempre. `ManagerPanelApp.test.tsx` cobre clique e falha de confirmação (2 testes). `make web-verify` → PASS 10/10, 198 arquivos/1.225 testes (`DEV/validation/FRONTEND_LATEST.md`); `eslint`, `stylelint`, `prettier --check`, `tsc --noEmit` e `check:styles` limpos.
- **Race:** `go test -race -count=1 ./internal/control/registry ./internal/nexus ./internal/control/handoff ./internal/control/host -run 'Continuity|Handoff|Recovery|Resume|Rollback|Reconcile|Proof|Pack'` → os quatro pacotes PASS (22,2s / 1,3s / 4,6s / 76,1s) depois da correção. `go test -count=1 ./internal/control/web -run 'TestManager|TestSession|TestAudit|TestManual|TestSubscription'` → PASS.
- **Pendência explícita do item 9:** homologação mobile do painel (viewport < 720px) não foi executada nesta sessão; o layout mobile existente (`padding` reduzido em `@media (width <= 720px)`) não foi validado visualmente.

## B1/B3 — prova de continuidade e paridade SDK (2026-12-21)

**B1 implementado e testado (prova local até L1).**

- `internal/control/handoff/proof.go`: `ProofLevel` L0–L4, `AssessResumeProof`, `SessionBinding`, `ContinuityProof`, `TranscriptPrefixHash`.
- RED real: `HistoryVerified: true` sem `TurnCount`/`PrefixHash` promovia a L2. Corrigido; `TestAssessResumeProofLevels` cobre L1/L2/L4 e os dois casos de histórico insuficiente.
- `TestAssessResumeProofStopsAtFirstFailure`: processo parado → NONE; args de resume apontando outra sessão → L0; PID morto → NONE; sessão nula → NONE.
- `TestInferredBindingNeverAllowsAutomaticSwitch`: L4 com binding `inferred` continua recusando troca automática.
- `Registry.UpdateProviderSessionBinding` + `TestUpdateProviderSessionBindingPersistsConfidence`: persiste `confirmed`/`inferred` e origem; confiança desconhecida é recusada sem alterar o session ID.
- `TestContinuityRefusesInferredSessionBinding`: `ContinueRuntime` recusa binding `inferred`; origem permanece `RUNNING` e sem `nexus.continuity_operation`.
- `TestAccountHandoffRecordsProofLevelAndSDKPhase` (handoff real, launcher sintético): sucessor com `nexus.continuity_proof=L1`, `nexus.sdk_handoff_phase=TARGET_STARTING`, `continuity=NATIVE_RESUME_UNVERIFIED`; lineage com `ProofLevel=L1` e `BindingConfidence=confirmed`.
- `TestAccountHandoffNeverClaimsSDKVerified`: o caminho local nunca grava `VERIFIED`/`COMPLETED` na fase SDK.
- `pack.go` + `pack_test.go`: round-trip com hash estável, recusa de pack sem objetivo/contraditório/fora de faixa, `TestSummary` marcando `NOT VERIFIED` e "no executable gate", render curto com constraints.
- `TestCheckpointCarriesUnverifiedPack`, `TestKickoffPromptCarriesTypedPack`: checkpoint sempre carrega o pack e o kickoff inclui objetivo e `must_not`.

**B1 NÃO provado (bloqueio externo).** Prova ≥ L2 por provider exige conta viva, limite naturalmente esgotado e reconhecimento do provider. Não executado. Também ausentes: discovery por hooks, canary semântico, checkpoint shadow-git, fila durável com lease, supervisão com intensidade.

**B3 — pin do SDK mantido com causa comprovada.**

- `go mod tidy` com `-modfile` apontando para `e70a3f4` (origin/main) falha: `internal/app/remote_connect_sdk.go` importa `remoteconnect/wsadapter`, ausente na main e presente só em `feat/24-peer-proof` (onde vive o pin `e386120`).
- Símbolos usados pelo Nexus e ausentes na main: `NewHostRuntime`, `NewOwnerHandler`, `NewOperationRouter`, `NewOwnerApprovalQueue` (0 arquivos). Presentes no pin.
- Consequência: subir o pin exigiria reescrever o Remote Connect; não é atualização de dependência.
- `sdk_parity.go` + testes: tabela completa dos 15 estados locais, cada divergência classificada e explicada, `LOCAL_ONLY` recusado explicitamente, `SDKCompletionPhase` exigindo L2 + binding confirmado.
- Achado de paridade: `NATIVE_RESUME_UNVERIFIED → COMPLETED` é recusado pela máquina do SDK (`ProviderConfirmed` obrigatório). O código local declarava `COMPLETED`; agora o sucessor expõe a fase real `TARGET_STARTING`.
- Suíte: `go test -count=1 ./internal/control/handoff ./internal/control/registry ./internal/control/host ./internal/nexus` → ok (27,2 s / 10,2 s / 1,9 s / 220,8 s). `golangci-lint` nos quatro pacotes → 0 issues.

## B4 — ledger de auditoria append-only (2026-12-21)

- Reprodução do risco: não existia registro de decisões administrativas; escritas do Manager gravavam apenas o estado final e o histórico de revisões, sem cadeia verificável.
- Implementação: `internal/nexus/store/migrations/0054_audit_log.sql`, `internal/nexus/store/audit_log.go` (`AppendAuditEntry`, `appendAuditTx`, `ListAuditEntries`, `VerifyAuditChain`, `repairAuditLogSchema`), triggers `audit_log_no_update`/`audit_log_no_delete` recusando UPDATE/DELETE.
- Auditoria de escrita: `PutManagerAssignment`, `PutManualSubscription` e `LinkManualSubscription` anexam entrada na mesma transação. Handlers de Manager passam `store.WithAuditActor` derivado da sessão autenticada (`session:<id> role=<role>`), e não de campo do corpo.
- CLI: `nexus audit verify [--json]` e `nexus audit list [--limit N] [--json]`; `help.cmd.audit` em pt-BR/en/es.
- Testes: `go test -count=1 ./internal/nexus/store` (48,8 s) PASS; `go test -count=1 ./internal/nexus/store -run 'Audit'` PASS; `go test -count=1 ./internal/control/web -run 'Manager|Manual|Subscription|Assignment'` PASS; `go test -count=1 ./internal/app -run 'Audit|Help|Completion'` PASS.
- Prova de adulteração: `audit verify` diante de sequência inserida diretamente no SQLite reporta `BROKEN at sequence 4` e sai 1; `--json` traz `"ok": false` e o número da sequência. Testes permanentes `TestAuditChainDetectsForgedEntry` e `TestAuditVerifyCmdFailsOnBrokenChain`.
- Prova de atomicidade: testes permanentes confirmam que escrita recusada (`ErrInvalidManagerAssignment`) e conflito de CAS não deixam entrada de auditoria.
- Smoke CLI com `NEXUS_DATA_DIR` temporário: `audit verify` em cadeia vazia, `audit list`, `help audit` em pt-BR. `golangci-lint run ./internal/nexus/store ./internal/app ./internal/control/web` → 0 issues.
- Limites: integridade local sem ancoragem externa; identidade de ator é o ID de sessão, não uma pessoa nomeada; `make security`/`govulncheck` completos continuam bloqueados por cgo ausente neste host.

## A3/A4/A6 — decisão do #266, metadados e canal stable (2026-12-21)

**A3 (PR #266): decisão de não portar como unidade, com dois itens extraídos.**

- Reprodução do vazamento: teste temporário em `internal/core/security` provou que `Redact` devolvia `-----BEGIN RSA PRIVATE KEY-----\nMIIEow...` intacto quando o bloco não era fechado. Causa: `privateKeyRegex` exigia `-----END`.
- Correção: alternativa `\z` no fim do grupo, redigindo até o fim do texto. Evidência: caso `Truncated Private Key` em `internal/core/security/security_test.go`; `go test ./internal/core/security` → PASS; caso de bloco fechado preservado.
- Código morto removido: `internal/control/handoff/maestro_workspace_turn.go`, `maestro_workspace_turn_test.go` e a capability `workspaceTurnPrepare`. `go test ./internal/control/handoff` → PASS (17,1 s).
- Não portado (bloqueado por decisão de arquitetura e por schema): migração `0045` do PR, `store/workspace_chat.go`, admissão/RPC de turno, transporte ACP conversacional, `WorkspaceChatSurface` e as rotas `/send`/`/state`/`/turns/{id}`.

**A4 (dependências e metadados).**

- `go mod verify` → `all modules verified`; grafo com 184 módulos.
- `make supply-chain` → PASS (licenças PASS, SBOM PASS 183 componentes, `govulncheck` símbolo SKIP por cgo ausente, módulo PASS, `bun audit` high+ PASS, lockfile PASS).
- `bun audit --prod` → `No vulnerabilities found`; os 2 moderados restantes (`minimatch`, GHSA-g3hv-75wg-m249 e GHSA-c859-jr93-m5j4) são devDependency de `eslint`/`typescript-eslint`.
- `license: Proprietary` → `Apache-2.0` em `.goreleaser.yaml` e `packaging/winget/IAPro.Nexus.yaml`. `TestPublicLicenseMetadataMatchesLicenseFile` estendido para varrer os dois manifests; provado RED (falha nomeando `.goreleaser.yaml`) e GREEN.

**A6 (canal de release).**

- Tag `channel-stable` = `ab1efac2` (não ancestral da release; `VERSION 1.0.0-beta.3`; `LICENSE` MIT), enquanto a release publica o canal stable em cima dessa tag. Correção no workflow: `refs/tags/channel-stable` é criada ou forçada para `$GITHUB_SHA` antes de `gh release create`.
- `TestStableChannelPointerMovesTag` verifica ordem (movimento antes da release) e `force=true`; PASS. No HEAD o passo não continha `refs/tags/${TAG}` (0 ocorrências) contra 2 na árvore atual.
- YAML do workflow validado com `yaml.safe_load`.
- **Limite declarado:** mover a tag remota e republicar a release exige execução do workflow; publicação não está autorizada. A tag remota continua em `ab1efac2` até a próxima release stable autorizada.
- PRs #254/#260/#261: fork, base `main`, `BLOCKED`, sem autorização de proveniência registrada; não mesclados nem portados.

## A5 — segurança da cadeia de suprimentos (2026-12-21 04:40 UTC)

**Estado: gate implementado e verde; a lacuna restante é ambiental e está declarada, não escondida.**

- `scripts/supply-chain-check.sh` (alvo `make supply-chain`) executa: `go mod verify`; inventário de licenças estrito; prova de reprodutibilidade do SBOM; `govulncheck` com queda explícita de símbolo para módulo; `bun audit --audit-level=high`; e confirma que `web/bun.lock` está rastreado. Cada check imprime PASS/FAIL/SKIP — nenhum skip é contado como aprovação.
- Saída atual: `go mod verify` PASS; licenças PASS (41 Go / 576 Web, 0 REVIEW); SBOM PASS (183 componentes, bytes idênticos); `govulncheck` símbolo SKIP e módulo PASS; `bun audit` high+ PASS; lockfile PASS. Exit 0 com a ressalva "PASS com verificações não executáveis neste ambiente".
- Por que o scan de símbolo é SKIP: `internal/desktop` importa `gtk+-3.0`/`webkit2gtk-4.1` via cgo e o host não tem os headers. O `-scan=module` precisa ser executado com `-C internal/runtime`, porque o modo módulo rejeita padrões de pacote. Tentativas com `./...`, `./internal/core` e diretório raiz falharam por motivos distintos e estão registradas como erro de invocação, não como ausência de vulnerabilidade.
- Advisories Web: antes 8 (2 críticos). Corrigidos `react-router`/`react-router-dom` 7.18.3 → 7.18.8 e, por `overrides`, `vite` ^7.3.8, `cross-spawn` ^7.1.0 e `semver` ^7.8.6. Restam 2 moderados de `minimatch` em `eslint`/`typescript-eslint` — devDependency, sem caminho no bundle distribuído. Não há correção compatível sem subir a cadeia de lint; registrado como risco residual, não como falha do gate high+.
- Regressão após as trocas: `make web-verify` 10/10 e `node web/scripts/e2e-manager-reports.mjs` PASS. Um `bun update` amplo (161 pacotes, React 19.3, Radix) foi descartado e os arquivos restaurados do HEAD antes de aplicar só o patch de segurança.
- Fora do escopo executável aqui: assinatura/verificação de artefatos publicados, provenance/attestation de build e scan de imagem de container — dependem de publicação, que segue não autorizada.

## A2 — licenças, NOTICE e SBOM (2026-12-21 04:30 UTC)

**Estado: implementado e verificado localmente; a auditoria jurídica final continua externa.**

- Novos artefatos: `NOTICE` na raiz (atribuição do projeto + ponteiros para os avisos), `docs/legal/GO_LICENSES.md` e `docs/legal/WEB_LICENSES.md` (inventários gerados), e `scripts/gen-license-inventory.py`.
- O gerador lê a licença do arquivo publicado no diretório de cada módulo Go do grafo de build (`go list -deps ./...`) e o campo `license` de cada pacote instalado em `web/node_modules` (inclui transitivas; manifests internos de pacote como `benchmarks/` são descartados). Classifica por marcadores SPDX conhecidos e marca `REVIEW` para copyleft, ausente, ilegível ou desconhecido. `--strict` sai com erro se restar qualquer `REVIEW`.
- Resultado atual: Go 41 componentes / 0 para revisão; Web 576 componentes / 0 para revisão. `make licenses-check` exit 0. Falsos positivos corrigidos durante a implementação: `coder/websocket` (ISC redigido sem "and/or"), `qrcode-generator` e `benchmarks` (manifests internos lidos como dependências).
- SBOM: `scripts/gen-sbom-go.sh` agora é reprodutível — o `serialNumber` deriva de SHA-256 do conjunto de componentes e `SOURCE_DATE_EPOCH` fixa o `metadata.timestamp`. Duas execuções no mesmo grafo produzem bytes idênticos (`cmp` ok), 183 componentes, serial `urn:uuid:ce94a99c-98e3-6a8a-e672-63b8bb5ca8ac`, timestamp `2026-12-21T00:00:00Z`. `go mod verify`: all modules verified.
- CI: job `licenses` em `.github/workflows/ci.yml` (check estrito + `go mod verify` + prova de reprodutibilidade do SBOM). `make licenses` regenera; `make licenses-check` valida. YAML validado com `yaml.safe_load`.
- Vulnerabilidades: `govulncheck` completo não roda neste host porque `internal/desktop` exige `gtk+-3.0`/`webkit2gtk-4.1` via cgo; `-scan=module` a partir de pacotes sem cgo reportou "No vulnerabilities found" no grafo de módulos. O gate oficial (`make security`) continua bloqueado pelo mesmo motivo ambiental já registrado em 25, não por achado novo.
- Dependências Web: `bun audit` apontou 8 advisories (2 críticos). Corrigidos `react-router`/`react-router-dom` (7.18.3 → 7.18.8, XSS/prototype pollution/DoS) e, via `overrides` no `web/package.json`, `vite` ^7.3.8, `cross-spawn` ^7.1.0 e `semver` ^7.8.6. Restam 2 moderados de `minimatch` em cadeia de lint (`eslint`/`typescript-eslint`), ferramenta de desenvolvimento, sem caminho de execução no artefato distribuído.
- Regressão após a atualização: `make web-verify` 10/10 PASS (04:21Z) e `node web/scripts/e2e-manager-reports.mjs` PASS (28.9s, banco descartável, Axe sem violações, seis capturas). `make licenses-check` regenerado após a troca: 0 REVIEW.
- Limite explícito: nenhum destes artefatos é parecer jurídico. Permanecem fora de escopo a confirmação de titularidade dos direitos, revisão de assets/fontes e a decisão sobre contribuições — exatamente as pendências da issue #74.

## Usage Manager 25 — suíte race integral da árvore final (2026-12-21 04:05 UTC)

- `go test -race -timeout=30m -count=1 ./internal/core/scheduler ./internal/core/fallback ./internal/core/profilepolicy ./internal/control/registry ./internal/control/host ./internal/control/handoff ./internal/nexus ./internal/nexus/store ./internal/control/web` exit 0 nos nove pacotes, sem data race: 4.8 / 10.7 / 34.1 / 11.7 / 15.2 / 19.7 / 981.1 / 640.0 / 344.4s. Wall time 995s.
- Isso é a repetição na árvore corrigida após as revisões de 09/11/16, e não a execução anterior registrada em `make quality` (que também passou, mas antes destas correções).
- `make web-verify` na árvore corrente: 10/10 gates PASS às 22:29Z (format, typecheck, lint, stylelint, null-arrays, test, i18n, build, embed-sync, ui-markers), após a mudança de 18 e antes das de 09/11/16 — que não tocam `web/**` exceto `handlers_api.go` (coberto pelo gate Go acima).

## Usage Manager 16 — fechamento após revisões (2026-12-21 03:45 UTC)

### 16 — aceita (veredito independente `correct` na rodada 4)

- Defeito bloqueante corrigido: `internal/core/fallback/fallback.go` admitia `OpaqueChildren: true` sem token de contenção; `Release` nunca libera reserva opaca sem prova e `ClearAdmission`/`PreviewClearAdmission` recusam, então toda execução direta (`nexus codex`, `nexus claude`, ...) deixava o perfil permanentemente inelegível, sem comando de recuperação funcional — violava o próprio aceite de 16.
- Correção (três rodadas): admissão direta com `AdmissionOptions{Exclusive: true}` não opaca, atribuída ao dono; em plataforma com contenção o runtime promove atomicamente com `BeginContainment(token)` antes do spawn (subreaper, stdio herdado, drain/attestation, `AbortContainmentBeforeStart` apenas antes do início) e libera só com atestação verificada; sem contenção, reserva normal liberada ao fim e pela morte do dono (testes `!linux` reescritos para o contrato real); `Exclusive` recusa segundo escritor, inclusive no mesmo processo; `recordPublishedProviderIdentity` virou recorder com `stop()` antes do `Release` (limite 2s + leitura final) e `RecordExecutionProcessIfPending` não ressuscita reserva liberada; mensagens apontam `control admission --list --verify` e `--clear <id> --confirm`, nunca JSON privado; `containmentNeverStartedAfterOwnerExit` exige marker comprovadamente ausente para `ProveNeverStarted`, marker presente/ambíguo exige atestação; parser `--clear` estrito (hex32, `--clear=<id>`, flags ao redor, erro de uso para posicional extra/flag desconhecida/duplicação/vazio); sandbox contido com `Exclusive: true` (simétrico ao direto), provado em ambos os sentidos.
- Gates: `go test -race -count=1 ./internal/core/profilepolicy ./internal/runtime ./internal/core/fallback ./internal/control/launcher ./internal/app ./internal/core/containment` exit 0 (34.1/6.6/10.7/22.4/130.3/46.8s); `-count=3 ./internal/core/profilepolicy ./internal/control/launcher ./internal/profile -run 'Admission|Monitoring|Recreated'` exit 0 (97.0/27.7/5.6s); suítes completas `launcher` (22.2s) e `app` (101.7s) exit 0; `go vet` limpo nos cinco pacotes e `GOOS=darwin/windows go vet ./internal/runtime` exit 0.
- SHA-256: `profilepolicy/monitoring.go` `79526b1adb9f9075e368d8d39b61345d540cd30f0a9f187fe9279c5bbd074a5a`; `profilepolicy/admission.go` `ac57f0ac27d9b8c00b959612f7ce59568abff8de525c6ff37429e4b90513275e`; `runtime/runtime.go` `c471fcd77ae923f8f63779997e6cee9268092572d751c3a6a42b6089f15c33df`; `launcher/sandbox_contained_linux.go` `27e60df681c1e6f6869a026405c1daa4f8b172ca646ff174b23ba52f1bb8601d`; `app/control_cmd.go` `91f81c5dbf97a89f29bd1896a0d0d9815fb89bee798e5c7613293ab340b81529`; `fallback/fallback.go` `49f9e10cafaf8c5caca76fbb1c3518f5d617b72ad3e319a69b1cd48053829a65`; `containment/supervisor_linux.go` `90ad1756cdfd6f0b88ec329c4a0832046a89628b37346760eb6f01c9defa5829`.
- Limites documentados: prova de vazio depende do supervisor (morte sem atestação mantém bloqueio com recuperação por operador); smoke do caminho direto usa o binário de teste como provedor (sem TTY real); `Admission.Pending` documentado com divergência de comentário (P3, sem caminho de produção que reutilize a mesma `*Admission` após handoff); `go build ./...` segue falhando por GTK/webkit ausentes no ambiente (pré-existente).

### Revalidações dependentes de 09/11/16 (2026-12-21 03:45 UTC)

- **10**: `go test -race -count=3 ./internal/core/scheduler -run 'Balanced|Rotation'` exit 0 (10.5s) — distribuição concorrente, cursor por identidade e seleção pós-reescrita.
- **12**: `go test -race -count=1 ./internal/control/registry ./internal/control/handoff ./internal/nexus -run 'Recovery|Continuity|Rollback|Reconcile'` exit 0 (1.2/1.3/36.0s) e `-race -count=3 ./internal/control/registry -run 'Reconcile|Recovery'` exit 0 — segunda passada idempotente, PID reutilizado e recusa por ambiguidade.
- **13**: `go test -race -count=1 ./internal/control/handoff -run 'PTY|Pty|Pseudoterminal'` com `TestContinuityPTYEndToEnd` PASS (0.15s), incluindo retomada e espera do runtime.
- **17**: `go test -race -count=1 ./internal/control/web -run 'Monitoring|ManagerRole'` exit 0 (4.2s).
- **20/21**: `go test -race -count=1 ./internal/nexus/store ./internal/control/web -run 'ManagerReport|ManagerObservedPeak|ManagerCycleCoverage|ManualSubscription|ManagerSubscription'` exit 0 (41.8/17.5s).
- **22**: `./node_modules/.bin/vitest run src/features/work src/features/usage/ManagerReportGroups.test.tsx src/features/usage/managerReportModel.test.ts src/features/usage/ManagerAccountsPanel.reveal.test.tsx` — 32 arquivos/167 testes PASS; `make web-verify` 10/10 às 22:29Z e E2E Manager na execução de 19.

## Usage Manager 09 e 11 — fechamento após revisões (2026-12-21 03:20 UTC)

### 09 — aceita (veredito independente `correct`)

- Defeitos reais corrigidos ao longo de quatro rodadas: (1) `representativeEvaluations` substituía o representante eleito por `exhausted[key]` sem revalidar, rebaixando alias elegível com binding e sumindo com o positivo de `Evaluations`/`NeedsRefresh`; (2) hierarquia e `groupTier`/`anyPrimaryUsable` eram por nome, permitindo cooldown de um alias suprimir identidade auxiliar saudável; (3) `bornLabels` memoizado e `NewTracker()` por chamada com save read-modify-write perdiam cooldown entre hops; (4) `IsRateLimitedForScope` devolvia registro expirado, e a descoberta projetava `CooldownUntil` passado, bloqueando identidade.
- Estado final: `identityObservations` centraliza agrupamento por `AccountScope.Key` e leitura mais recente (cooldown/disabled/excluído/não autenticado não decidem tier); reducer escreve o assento por valor e preserva esgotamento estritamente mais novo, binding e refresh por identidade; segunda passada com `representativeExclusions` e `NeedsRefresh` unido das duas passadas restrito a identidades sobreviventes; `continuityAccountEligible` exige `Authenticated` como o guard; cooldown de linhagem só estende prazos, pseudonimizado por `continuityScopeKey`, aplicado na origem, sessão reclamada, guard e label de nascimento; tracker serializa escrita com mutex + lock de arquivo e substitui o JSON atomicamente; `IsRateLimited*` devolve `nil` para expirado e a descoberta exige deadline futuro.
- Gates: `go test -race -count=1 ./internal/core/cooldown ./internal/core/scheduler ./internal/nexus -run 'Expired|Concurrent|Alias|Rotation|Continuity|Balanced|Hierarchy|Eligibility|Representative|SelectableRecovery|Cooldown|Refresh|Discovery'` exit 0 (2.1/4.7/37.2s); `-race -count=3 ./internal/core/cooldown -run 'Expired|Concurrent'` exit 0; `-race -count=1 ./internal/core/scheduler ./internal/nexus -run 'Alias|Rotation|Continuity|Balanced|Hierarchy|Eligibility'` exit 0 (4.7/23.6s).
- SHA-256: `scheduler/aliases.go` `fd02606da3fb507529b00055236e04b92c02d949fcd604eb7e5ed01a3f94fd9d`; `scheduler/scheduler.go` `88729082c21d4d5f51b2bd7114f44b7a04117ce2d73e24dda1fe80f9a91725de`; `scheduler/rotation.go` `a0e52725ec495518df05362bade62e75a5ca9ad4c3560db5927571fae13fb027`; `cooldown/cooldown.go` `479a7e839445907851eb601f3b4d866320dd426a304ce9a4b484b326d07c3187`; `nexus/continuity_controller.go` `0255d6088336dc13435d100d3688553c28b7a73b2f9b0766032534c6591795b9`; `nexus/resource_discovery.go` `6b982ccba00995fca6fefe0250b7cc168e62741bfc01348f9222c828dcb17d18`.
- Observação não relacionada: `go test ./internal/nexus` integral estourou 10m em `TestMissionFailoverCostObservationAttributionFollowsExecutingRuntime`, que usa fixture CLI e espera PTY/session discovery sem tocar scheduler/cooldown (falhas anteriores registradas neste arquivo). É flake pré-existente de host/PTY, não regressão de 09.

### 11 — aceita (correções verificadas; revisão final em andamento)

- Defeitos reais corrigidos: barreira de stop do account handoff relaxada para `ProviderLive()` sem `IsProcessAlive`, aceitando PID vivo com geração deslocada como morto; `PurgeInactive`/`Delete` apagavam linha com journal/claim de continuidade não terminal; `PurgeInactive` passou a elegir `HANDOFF` mas não checava provider vivo, apagando linha e socket de provider em execução; DELETE HTTP respondia 200 para remoção recusada.
- Estado final: `sourceMayStillWrite` usa `IsProcessAliveWithGeneration` quando `ProviderGeneration != 0` e união conservadora sem geração; `PurgeInactive` bloqueia `HostLive`, journal não terminal, reativação para outro estado ativo e `HANDOFF` com `ProviderLive()`; `Delete` recusa com `ErrContinuityRecoveryRequired`; `handlers_api.go` mapeia para 409 com código estável `CONTINUITY_RECOVERY_REQUIRED` (500 outros, 200 só em sucesso).
- Gates: `go test -race -count=1 ./internal/control/registry ./internal/control/handoff ./internal/control/web -run 'Claim|Handoff|Continuity|Recovery|Purge|Delete|Purg|RuntimeDetail'` exit 0 (1.4/12.0/29.9s); `-race -count=3` em `PurgeInactiveKeepsHandoffOriginWithLiveProvider`, `PurgeInactiveIgnoresRecycledProviderPID`, `PurgeInactiveReclaimsSettledHandoffOrigin` exit 0; `-run 'Recovery|Continuity|Rollback|Reconcile'` nos três pacotes exit 0.
- SHA-256: `handoff/account.go` `2c81619e63053d6b8023803d7cfcaf4d55bbd0957ff47f50cae949808cd6bdc0`; `registry/cleanup.go` `cdcf1fbbe5aa50f9eaea5b8bbd602f190908aebece57a8ad23d06d12f92cc47f`; `registry/registry.go` `64f27499e12acb2468fc998b6b336dc15e20ddc630f6de4da4575dba88c05ed7`; `registry/continuity_recovery.go` `4f0b3eb8343184919339ae8e7f2f97ee32a457b54aaa66086e448b2c209dbd44`; `web/handlers_api.go` `22df8c117385614a5ec2467809b08b39ae8f6c606d24012cc50d2d0f44c4ed69`.
- Limite registrado: `context.go`/`continuity_recovery.go` mantêm `ProviderLive() || IsProcessAlive(PID)`; revisão concluiu que isso não abre dois writers (contexto inicia processo novo e sobre-bloquear é seguro).

## Usage Manager — verificação local e contas (2026-12-21 01:27 UTC)

Branch `release/v1.0.0`; `HEAD`, `origin/release/v1.0.0` e `git ls-remote origin refs/heads/release/v1.0.0` retornam `dd2b591053e85891917fabc913f28ddd7b262667`. Nenhuma diferença remota para baixar; o worktree anterior foi preservado.

Inventário de status dos arquivos da árvore compartilhada: [USAGE_MANAGER_WORKTREE_FILES_20261221.md](validation/current/revisao-geral/USAGE_MANAGER_WORKTREE_FILES_20261221.md). Ele inclui alterações anteriores a esta última validação e exclui a entrada `.grok/**`; o conteúdo desse caminho não foi lido.

- O `make quality` oficial passou com GTK3: 91 pacotes (77 com testes e 14 sem), 4.137 linhas `=== RUN`, 3.222 `--- PASS`, 0 `--- FAIL`; 197 arquivos/1.223 testes Web. `make lint-go`: 0 issues. `make security`: sem vulnerabilidades alcançáveis. Relatório em `validation/current/revisao-geral/USAGE_MANAGER_QUALITY_20261221/README.md`.
- Testes de regressão com race para scheduler/balanceamento, cooldown, registry/handoff, continuidade, containment/admission, app e Manager passaram. Foram ainda compilados `windows/amd64` e `darwin/arm64` para as áreas alteradas; isso é compilação, sem homologação de SO.
- `make web-verify`: 10/10 gates, 197 arquivos e 1.223 testes; relatório [FRONTEND_LATEST](validation/FRONTEND_LATEST.md). `npm --prefix web run check:styles` passou. `node web/scripts/e2e-manager-reports.mjs` passou em banco descartável com conta sintética, Axe sem violações e seis capturas PT-BR/EN/ES para desktop/mobile: [relatório e capturas](validation/current/revisao-geral/USAGE_MANAGER_E2E_20261220/README.md).
- O primeiro `make quality` agregado foi interrompido (exit 143), após `NEXUS_REAL_HOME` herdado vencer `AI_REAL_HOME` nos testes de isolamento. Não conta como aprovação. Os quatro pacotes afetados passaram após remover variáveis de home/perfil apenas do processo de teste. O `make quality` limpo concluiu com exit 0; relatório em `validation/current/revisao-geral/USAGE_MANAGER_QUALITY_20261221/README.md` e log `/tmp/nexus-usage-manager-quality-final-20261221T0114Z.log`.
- `python3 DEV/plans/usage_manager_queue.py`: PASS, `25/29 aceites registrados`; permanecem 14 EXTERNO/PARCIAL, 24 EXTERNO e 27 EXTERNO, seguidos por revisão de 29. O parser agora aceita explicitamente os estados externos parciais/NO_GO.
- Rechecagem SDK read-only em bare repo temporário: `main` `931e8709` tem `externalusage/ccusage.go` e `capacity/team_report.go`, mas não `remoteconnect/host_runtime.go`/`wsadapter`; o head `7168451d` tem o conjunto Remote Connect. O merge ref `3d1f47df` contém os quatro caminhos, mas `go mod download` por SHA em módulo descartável falha `unknown revision`; PR #34 segue aberto. Evidência detalhada em `docs/architecture/quota/TEAM_CAPACITY_FOLLOWUP.md`; T24 continua EXTERNO.
- A instalação local CLI/Desktop/HUD 1.0.1 foi validada por versão, hashes iguais aos artefatos do workspace e `ldd` sem dependências ausentes. Evidência e backup: [USAGE_MANAGER_ACCOUNT_SMOKE_20261221](validation/current/revisao-geral/USAGE_MANAGER_ACCOUNT_SMOKE_20261221/README.md).
- Smoke autorizado em contas: as três projeções Codex positivas estavam reservadas ou com sessão ativa; Claude/AGY retornaram quota não confirmada. O runtime count permaneceu 9; nenhuma sessão/reserva foi limpa e nenhuma chamada final retornou o marcador. T14 permanece EXTERNO/PARCIAL, sem esgotamento natural nem continuação real.

## Atualização Usage Manager 14 — leitura real de quota (2026-12-20 22:46 UTC)

O usuário autorizou usar contas já disponíveis no Nexus. Foram executados `go run ./internal/usageprobe_live_20261220` e `go run ./DEV/validation/current/revisao-geral/USAGE_MANAGER_LIVE_QUOTA_20261220/read_only_quota_probe.go` (ambos exit 0; helper SHA-256 `104b3fdbdd96938cf6bea23675ef6ad41337cfc9f190372cf4d2b874db7050a3`). A rotina usa `profile.RefreshUsageBatch`, exclui a identidade do CLI host, consulta identidades distintas e suprime logs que poderiam expor rótulos. A fonte foi preservada como `.go.txt`, fora do conjunto de pacotes Go. Relatório sanitizado: `DEV/validation/current/revisao-geral/USAGE_MANAGER_LIVE_QUOTA_20261220/README.md`.

- O adapter Codex declarou `CrossAccountResume=true`; duas identidades autenticadas, distintas e fora da conta host foram encontradas.
- Ambas responderam `LIVE / OFFICIAL_API`, plano ChatGPT Plus. Identidade A: 5h 97% restante, semanal 74%. Identidade B: 5h 74% restante, semanal 49%.
- A consulta não iniciou processo de conversa nem enviou prompt. As duas contas têm quota positiva; não foi observado esgotamento natural e nenhuma troca/retomada real ocorreu. Nenhum crédito foi deliberadamente consumido. `profile.RefreshUsageBatch` pode persistir o snapshot de quota e preencher escopo de identidade local.
- **Estado 14: EXTERNO/PARCIAL**, não aceito. Para retomar, precisa haver limite naturalmente esgotado numa sessão descartável autorizada e testar a troca/retomada no mesmo provedor. Não gastar saldo para fabricar o evento.

## Correção de estado após revisões independentes (2026-12-20 22:35 UTC)

O bloco "fechamento local" abaixo foi escrito antes das revisões independentes de 09, 11 e 16 e **não vale** para essas três tarefas. Revisões somente leitura, após os gates verdes, reprovaram:

- **09** — `internal/core/scheduler/aliases.go:132-141` substitui o representante eleito por `betterAlias` com `exhausted[key]` sem revalidar, podendo rebaixar um alias elegível com binding efetivo por causa de leitura de esgotamento mais nova de outro alias da mesma identidade; e `scheduler.go:132-144` reavalia só os representantes, de modo que o positivo rebaixado sai de `Evaluations` e de `NeedsRefresh`. Também `successorLabels`/`bornLabels` memoizado e `NewTracker()` por chamada com `save()` read-modify-write sem lock podem perder cooldown entre hops. Correção em curso (fix agent).
- **11** — `internal/control/handoff/account.go:227` usa `source.ProviderLive()` sem `|| registry.IsProcessAlive(source.PID)`, aceitando PID vivo com geração deslocada >10s como morto e permitindo dois writers; `PurgeInactive`/`Delete` removem linha inativa com `nexus.continuity_operation`/`continuity_claim` não terminal, apagando o journal que `ReconcileContinuity` exige manter. Correção em curso.
- **16** — `internal/core/fallback/fallback.go:126` admite `OpaqueChildren: true` sem token de contenção; `Release` nunca libera reserva opaca sem prova e `ClearAdmission`/`PreviewClearAdmission` recusam, então toda execução direta (`nexus codex`, ...) deixa o perfil permanentemente inelegível sem comando de recuperação que funcione. Correção em curso (contenção no caminho direto + fallback sem opaco onde não há suporte + parsing de `control admission`).

Consequência: 09, 11 e 16 estão EM_CURSO; 10, 12, 13, 17, 22, 25 e 26 voltaram para ABERTO por dependência. A matriz integral permanece NO_GO por 14, 24 e 27 e pelos bloqueios técnicos. Os gates citados no bloco abaixo (suíte, race, web-verify, E2E) continuam válidos como execução, mas não como aceite final dos itens reabertos.

Registro também: a instalação em `/home/desenvolvedor/.local/bin` descrita abaixo ocorreu em sessão anterior com backups datados; não foi revertida nem repetida aqui. Nenhum push, commit, publicação ou homologação foi feito.

## Usage Manager — fechamento local (2026-12-20 22:10 UTC)

**Estado:** implementação local validada; plano integral **NO_GO** por quatro dependências externas comprovadas. Branch `release/v1.0.0`; HEAD e `origin/release/v1.0.0` são `dd2b591053e85891917fabc913f28ddd7b262667` (`git rev-list --left-right --count`: `0 0`). A árvore de trabalho permanece sem commit e foi preservada integralmente. Nenhum push, publicação, homologação de SO, reset, checkout ou limpeza foi feito.

### Matriz consolidada das 29 tarefas (2026-12-21)

| ID | Estado | Evidência/razão |
|---:|---|---|
| 01 | ACEITO | HEAD/remoto, inventário e `git diff --check`; base em 02 |
| 02 | ACEITO | Fixture descartável com relógio, identidades, banco e adaptadores sintéticos |
| 03 | ACEITO | Matriz reproduzível; lacunas remanescentes ligadas a 14, 24 e 27 |
| 04 | ACEITO | Codex preserva duração/estado e distingue ausente de zero; testes sintéticos |
| 05 | ACEITO | JSON/TUI/Web/Manager, janelas reais e projeções; Gates Go/Web e E2E |
| 06 | ACEITO | Geração, identidade, cache e respostas tardias; race em profile/TUI |
| 07 | ACEITO | Uma sondagem por perfil elegível; ondas 4/4/1, timeout/cancelamento e resumo |
| 08 | ACEITO | Elegibilidade alinhada em scheduler, balanced e continuidade; race |
| 09 | ACEITO | Alias representante, `NeedsRefresh` e cooldown por linhagem revalidados com regressões e race |
| 10 | ACEITO | Distribuição concorrente e cursor persistido após reinício; testes de scheduler passaram |
| 11 | ACEITO | PID vivo bloqueia troca duplicada; journal não terminal retido; registry/handoff com race passaram |
| 12 | ACEITO | Reconciliação/reabertura de operação interrompida e idempotência cobertas nos testes de continuidade |
| 13 | ACEITO | PTY com provider sintético, checkpoint, retomada e rollback passaram; sem prova com conta real |
| 14 | EXTERNO/PARCIAL | Sonda somente leitura 2026-12-21T15:37Z: `codex:ia` LIVE 46% semanal; `codex:kiver.omegasistemas` e `codex:kivergmail` RATE_LIMITED (5h 0%, resets 18:01Z/16:17Z). 7 runtimes RUNNING, incluindo três de `codex:ia`; as duas identidades naturalmente limitadas são inelegíveis e a única Codex elegível está em sessão. Sem esgotamento natural em conta livre nem continuidade real |
| 15 | ACEITO | Política de monitoramento aplicada a entradas e lançamentos; coleta de quota preservada |
| 16 | ACEITO | Caminho direto contido, reserva opaca e recuperação por prova cobertos; Linux race e cross-compile passam |
| 17 | ACEITO | Rotas autenticadas, papéis e histórico revalidados após correção da admissão |
| 18 | ACEITO | Deduplicação de aliases, cobertura por ciclo, sincronização e revisão |
| 19 | ACEITO | Chromium/API real + SQLite descartável: criar, editar, arquivar, restaurar, vincular, CSV e rollback |
| 20 | ACEITO | Relatórios por pessoa/equipe/provedor, períodos, custos, moeda e CSV |
| 21 | ACEITO | Média de pico exige ciclo coberto; previsão e insuficiência explícita |
| 22 | ACEITO | Papéis, tour PT-BR/EN/ES, teclado e E2E Axe; zero violações e erros de console/rede |
| 23 | ACEITO | Inventário imutável de aproximadamente 400 revisões; pin mantido, incompatibilidade documentada |
| 24 | ACEITO | SDK PR #34 mesclado em `main` (`a871489`); pin `v0.0.0-20261221125803-a871489849f4` reúne ccusage + Remote Connect; handler consentido, dedup, idempotência e limites testados; `go mod verify`, testes alvo, suíte Go completa e `make quality` rc=0 |
| 25 | ACEITO | `make quality`: 91 pacotes, 4.137 RUN, 3.222 PASS, 0 FAIL; lint 0 issues, security sem vulnerabilidades alcançáveis e race direcionado PASS |
| 26 | ACEITO | `make quality` exit 0; `make web-verify` 10/10, `check:styles` e E2E Manager PASS; 197 arquivos/1.223 testes Web |
| 27 | EXTERNO | Seis capturas locais preservadas; docs-verify exige SHA publicado correspondente |
| 28 | ACEITO | Backup WAL, migrações 0052/0053, reabertura e restauração em banco descartável |
| 29 | EXTERNO/NO_GO | 01–13/15–26/28 aceitos; 14 (prova real) e 27 (SHA publicado) continuam externos, então não há aceite integral |

### Evidências de validação

- `make quality`: PASS no ambiente de teste limpo, com GTK3. Go: 91 pacotes (77 com testes, 14 sem), 4.137 `RUN`, 3.222 `PASS`, 0 falhas; Vitest: 197 arquivos e 1.223 testes. Relatório: `DEV/validation/current/revisao-geral/USAGE_MANAGER_QUALITY_20261221/README.md`.
- `go test -race -timeout=30m -count=1 ./internal/core/scheduler ./internal/core/fallback ./internal/core/profilepolicy ./internal/control/registry ./internal/control/host ./internal/control/handoff ./internal/nexus ./internal/nexus/store ./internal/control/web`: PASS em todos os nove pacotes, sem data race.
- `make lint-go`: PASS, 0 issues. `make security`: PASS, zero vulnerabilidades alcançáveis no código; o scanner reportou dez vulnerabilidades em módulos sem caminho de chamada alcançável.
- `make web-verify`: PASS, 10/10 gates; 197 arquivos de teste e 1.223 testes, gerado em `2026-12-20T22:06:18Z`. Prettier, TypeScript, ESLint, Stylelint, arrays nulos, i18n, build/embed e marcadores de UI passaram. `npm --prefix web run check:styles`: PASS; 6 testes auxiliares, arquitetura SCSS Modules, workspace e token parity (483 literais aceitos, 0 regressões).
- `node web/scripts/e2e-manager-reports.mjs`: PASS após as correções finais de sincronização e recuperação de métricas, com API autenticada, SQLite descartável, identidades sintéticas, concorrência/rebase, offline, revisão obsoleta, falha injetada, histórico e CSV. Seis capturas PT-BR/EN/ES × desktop/mobile; Axe sem violações e sem erros inesperados de console/rede. Isso valida o fluxo com dados sintéticos, não conta de provedor real.
- `make format-check`, `git diff --check` e `make version-check`: PASS. Versão Nexus 1.0.1; runtime Wails 3.0.0-beta.25.
- Capturas mais recentes e hashes: `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261220T2206Z/README.md` e `SHA256SUMS` (cópias do E2E em `/tmp/nexus-manager-link-evidence-2acppT`). PT-BR desktop `b5e862bf1b8fb7136b092ac912472b63bbe3767f4ff78e0d349da92ced5f457d`; PT-BR mobile `ac5755e7c41fc1372e9473d88008b723fa5967247b7ef6ba17d71487781bc65e`; EN/ES também estão no manifesto. Desktop e mobile PT-BR foram inspecionados visualmente.
- `node scripts/docs-verify.mjs`: **exit 1 / NO_GO** na última execução. O manifesto visual está ancorado no SHA publicado `10ff1022ca0a44fc946389e4fd43083c4d7c5cbd` e lista 20 arquivos Web alterados localmente; não pode certificar a árvore atual. Não foi criado SHA nem publicada alteração para contornar esse gate.

### Instalação local

Instalação local atômica em `/home/desenvolvedor/.local/bin` após `make quality`, no commit `dd2b5910`. `nexus version --json` confirmou 1.0.1, commit `dd2b5910`, build `2026-12-21T00:52:30Z`. Manifesto e cópias pré-instalação em `/tmp/nexus-usage-manager-preinstall-20261221T005046Z/`.

| Binário | SHA-256 instalado | Backup da instalação anterior | SHA-256 anterior |
|---|---|---|---|
| `nexus` | `e9bed10472d7007ee34c5ed6283c32576acf94289f87500135d4c665bfcba510` | `nexus.backup-20261221T005046Z` | `c6d6c5dbb647593ed72d18e07138c7f520d36a3e5186271da412cfd7afa7fb9f` |
| `nexus-desktop` | `7eb34fc0a9669f0aeb101e38fa61663914a2cec80984d217a95f9273806ca82d` | `nexus-desktop.backup-20261221T005046Z` | `86f2426b571d90e338da65edacdcbc889fede3e1932264f9dfd0c2a811af5973` |
| `nexus-hud` | `4ead407aa045b9a5bc308521659067ae2dba5058186565f592a5395d968e04a3` | `nexus-hud.backup-20261221T005046Z` | `c38cb03690370324ae4c399e8221d46a284620a010a5fbf63e6b6adeb10e69b7` |

Os backups anteriores continuam preservados. A instalação não reiniciou serviços nem tocou nos executáveis de perfis sombra; `nexus`, Desktop e HUD instalados têm SHA idêntico aos artefatos do workspace e `ldd` não lista dependências ausentes. O runtime count existente ficou em 9.

**Artefato de E2E:** o helper do teste reconstruiu o binário ignorado `./nexus` sem metadados de release e atualizou `web/dist`. A saída exata do helper foi reconstruída sem alterar a raiz e preservada em `/tmp/nexus-e2e-generated-20261220T2208Z` (SHA-256 `771361eb992acef0bac64345a7fee4ac0deb49c03d2a2c24afc7cd00b81fa751`). `./nexus` agora é a mesma compilação final instalada acima, e `web/dist` contém o bundle final. Nenhum arquivo-fonte rastreado foi sobrescrito; o binário ignorado anterior ao E2E não tinha snapshot/hash prévio no registro.

### Condições concretas de retomada

1. 14: aguardar conta livre e quota confirmada, depois provar esgotamento natural e continuação na mesma sessão. As leituras oficiais anteriores encontraram duas identidades Codex positivas; o smoke anterior ao rebuild respondeu. Após instalar o build final, Codex estava reservado/ativo e Claude/AGY falharam fechados por quota não confirmada. Não limpar reservas nem gastar crédito deliberadamente; ver relatório sanitizado de conta.
2. 24: **resolvido em 2026-12-21** — PR #34 mesclado em `main` (`a871489`), pin `v0.0.0-20261221125803-a871489849f4` com os quatro módulos; importação consentida, build limpo e Remote Connect validados. T24 passou a `ACEITO`.
3. 27: quando existir SHA imutável publicado e autorizado que contenha esta árvore, repetir captura e `docs-verify` nesse SHA.
4. Depois das evidências, atualizar 29 e recalcular a matriz; até lá, o estado integral permanece NO_GO. **Matriz vigente:** ver "Usage Manager 29 — reconciliação final da rodada — 2026-12-21T16:52Z" no fim deste arquivo (26/29 aceites; 14 EXTERNO/PARCIAL, 27 EXTERNO, 29 EXTERNO/NO_GO).

## Usage Manager 08 — revalidação final após 09 (2026-12-20)

- HEAD `dd2b591053e85891917fabc913f28ddd7b262667`, árvore local suja. `go test -race -count=1 ./internal/core/quota ./internal/core/scheduler ./internal/nexus -run 'Eligibility|Balanced|Continuity|Fallback'` exit 0 (1.0s/4.1s/46.0s). Mantém-se válido o gate estendido com `./internal/app` e `Alias|Rotation` registrado em 2026-12-19 (quatro pacotes, exit 0).
- SHA-256 atuais: `quota/eligibility.go` `e3ee8d5b5a1294f058edb693f0df015cabb16185b1e49a045fd6f80d8f11aed7`; `scheduler/scheduler.go` `014a05ab7486ffa9b5d94267100eae185ebbcb47df833639974a961353434901`; `scheduler/rotation.go` `7b3597541f2a22ba2bef2b2008d3389dc8352eecc21b08be6b72da29835e799a`; `scheduler/aliases.go` `1cc0eb316ede9a6a97b8fce82cd9c0543c0cbec5a3f3504754ff4a77b06dc08e`; `nexus/continuity_controller.go` `ac50467c6f2c9cafba29b300572141e37ee7f3774ea92113744fe5e19ffddbea`; `nexus/scheduler.go` `c87b88f841eafad5db75ed42c971fdbb03a525b6fe97b53d5b56901e840dfac1`; `nexus/resource_discovery.go` `67bf88ccfd731c2f889b359f5004569dd03331cf20dc1c5ee375b4e3eaed3016`.
- Veredito de revisão independente anterior (2026-12-19) continua aplicável: os três caminhos concordam, diferenças de ordenação documentadas em `docs/architecture/resource-routing.md`. A mudança de 09 na hierarquia e no cooldown foi exercitada pelos mesmos testes de elegibilidade/continuidade acima. Sem provedor real (14). 08 aceita nos critérios do plano.

## Usage Manager 07 — coleta única e resumo (2026-12-20)

- Causa raiz comprovada contra `git show HEAD:internal/tui/usage_table.go`: `loadQuotasCmdOpts` sondava ao vivo (`--refresh` chamava `RefreshUsageSnapshot` para todo perfil; sem `--refresh`, `codexNeedsAutoRefresh && claimCodexAutoRefresh` também sondava) **e** o `Update` inicial despachava `refreshAllCmd` → `RefreshUsageBatch`, gerando dois probes por perfil em todos os nove perfis.
- Correção verificada na árvore: `loadQuotasCmdOpts` ficou cache-only (`GetQuotaView`, `forceLive` inerte) em 4 workers com `captureProfileGeneration`; a única coleta ao vivo é `refreshAllCmd`, que filtra perfis inexistentes, captura geração no despacho e usa `RefreshUsageBatchFrom(ctx, eligible, generations, MaxConcurrency: 4)`; `RefreshUsageBatchFrom` revalida `generation.Superseded` antes de cada probe (`supersededSnapshot`); `loadUsageSnapshotFor` revalida antes de ler credenciais; persistência via `usagegen.Guard`/`saveUsageForScopeCurrent` (`ErrUsageGenerationSuperseded`).
- GREEN: `go test -race -count=1 ./internal/profile ./internal/tui ./internal/localization` exit 0 (9.5s/2.4s/1.1s, 236 testes no modo verboso). `TestUsageRefreshCallsPerWave` PASS nos sete subtestes: 1 chamada por perfil nos 9 com e sem `--refresh`, `p9` removido antes da coleta com 0 probes, ondas 4/4/1 com `peakActive=4`, cancelamento sem goroutine ativa, timeout `ProbeTimeout`, resumo igual ao total aceito. `-count=3` no teste de ondas: `ok 2.673s`, sem flakiness.
- Locales: `tui.usage.refreshSummary`, `refreshSummaryNoObservation`, `loadingBackground`, `removeFailed/Success/Title/Warning` e `confirmYesNo` existem uma vez em pt-BR/en/es. Instrumentação de onda em `internal/tui/usage_refresh_wave_test.go` (`waveProvider.calls/active/maxActive`, barreira `started`/`release`).
- Limite: o RED não é reproduzível na árvore atual (correção já presente); a causa foi comprovada no código do HEAD, não por desfazer trabalho de terceiros. 07 aceita pelos critérios do plano na árvore atual.

## Usage Manager 19 — vínculo financeiro revalidado (2026-12-20)

- Gate: `go test -race -count=1 ./internal/nexus/store ./internal/control/web -run 'ManualSubscription|ManagerSubscription' -v` exit 0. `store` 6/6 testes PASS (23.8s), `web` 5/5 + 5/5 subtestes PASS (14.6s), race sem relatos.
- E2E: `node scripts/e2e-manager-reports.mjs` em cópia descartável `/tmp/nexus-task19-142329` (raiz excluindo `.git`, `DEV`, `web/dist`, `web/node_modules`, `embedded`), Chromium headless isolado, servidor real e banco descartável: exit 0 em 25.5s. Relato do script: `PASS Manager link: real authenticated API, synthetic verified account, disposable DB, USD 12.00 -> 0 -> 12.00 -> 12.00 (never 24.00), drawer conflict/rebase, link concurrency, existing price, offline account, reload, stale revision, injected write failure, history/DB/CSV agreement, no fabricated telemetry and six drawer-closed Manager screenshots across PT-BR/EN/ES desktop/mobile with no Axe violations or browser console/request failures.` Evidência em `/tmp/nexus-manager-link-evidence-xHz1Z0` (6 PNGs 59–104 KB).
- Aceite conferido no script: total 0 ao arquivar (linha 521) e ausência de 12,00/24,00 (523–524); 12 ao reativar (544); 12 após vincular com revisão 6 e projeção anual US$ 144 (551–583); falha injetada entre gravações mantém declaração arquivada, vínculo vazio, revisão 1 e zero assignments (797–836), com retry subindo o total corretamente; `capacity_pace_samples`/`cost_observations`/`capacity_observations` zero para os quatro escopos sintéticos (934–944); CSV contra `financeRowsOf` (953–971). Snapshot: script `5bf7ccc1…`, `ManagerAccountsPanel.tsx 4fa2362e…`, `ManagerManualSubscriptions.tsx 5308157f…`, `handlers_manager_report.go 19f2ff59…`, `handlers_manager_subscriptions.go f8d5550d…`, `manager_manual_subscriptions.go a4e06637…`.
- Falhas transitórias durante a apuração, não presentes no snapshot testado: `aliases.go:98 declared and not used: index` (agente 09 em edição); `ReferenceError: hasQuotaEvidence is not defined` em snapshot intermediário de `ManagerAccountsPanel.tsx` que derrubava `/manager` no ErrorBoundary; script comparando `entry.person` com a pessoa declarada enquanto o conflito de drawer gravava `Rascunho local`; `clearStorage: true` impedindo persistir o locale. As quatro foram sanadas no código atual.
- Limite: prova em cópia descartável e banco sintético, não em SHA publicado nem com dados do usuário. 19 aceita nos critérios do plano.

## Usage Manager 06 e 15 — revalidação após 04/16 (2026-12-20)

- HEAD `dd2b591053e85891917fabc913f28ddd7b262667`, árvore local suja. `go test -race -count=1 ./internal/profile ./internal/tui` exit 0 (9.0s/2.3s). `go test -race -count=1 ./internal/core/profilepolicy ./internal/core/fallback ./internal/control/driver ./internal/control/launcher ./internal/app ./internal/nexus -run 'Monitoring|ExecutionPolicy'` exit 0 (32.6/4.2/1.3/9.8/1.1/29.8s). Complemento anterior no mesmo estado funcional: gate integral em 04 e `PendingAdmission, ClearAdmission, Preview` passaram nos pacotes respectivos; smoke de geração descrito em VERIFY (ancoragem e recusa após substituição).
- SHA-256 atuais: `profile/usage.go` `f12d14f2f665d5272f0afe75adf68a6544db1a00ca08be27e03a40486d3a182a`; `profile/profile.go` `5507bcb7cfbd4c2e14f09c572fa1de7b2b6b551ce962c0d9526e1ebee152910e`; `usagegen/scope.go` `2b93132074061bce85ddb4156b2c8266263c4c5829ca5dc1bd0d410641b41db4`; `tui/usage_table.go` `1b2541c493bd98717f7d083096465a7fb5a9bafaaa6c1d7be08447fd2daa1abe`; `tui/usage_table_remove.go` `c002dabbad41ef66ef7a1fd3b39bf89c6ea87122fab4ed57040ae9da12a73c29`; `profilepolicy/monitoring.go` `523e7fe5208a7efc2cf01dfd4f40e084d16e2a886e0f87a0f4b31112a829cec8`; `profilepolicy/admission.go` `874e7e9301146cf8d7a057dc7f6c33f436da4e916ec57af1c5fbc6b8bece82e5`; `fallback/fallback.go` `c56392230d755650bce99dd6dcdcc9572f0a64e6748665b490fa3dcd3449d2ea`; `launcher/launcher.go` `efe69813ca0868ad2bb5a8c6f2dc158f7d9b05bae9c97dbf126845339fee46ab`.
- Escopo: 06 coberto por testes de exclusão/recriação, login, rename, escopo estável, lote parcial, respostas antigas, spinner manual, reabertura do cache e concorrência multi-processo (registro 2026-12-19), agora repetidos com a geração de 04. 15 coberto pela matriz de execução e admissão; esta revalidação mantém falha fechada. Não há evidência de smoke de provedor real (14). Seu aceite depende também de 16 e 07 não regredirem; registrado como revalidação, não como aceite.

## Usage Manager 03 — matriz revalidada após 04 (2026-12-20)

- HEAD `dd2b591053e85891917fabc913f28ddd7b262667`, árvore local não commitada. `go test -count=1 ./internal/tui ./internal/core/quota` exit 0 (0.5s/0.01s, 119 e 68 eventos PASS na execução anterior `-json`). `./node_modules/.bin/vitest run src/features/usage/managerAccountsModel.test.ts src/features/usage/usageModel.test.ts` em `web/`: 2 arquivos, 38 testes, exit 0. A primeira tentativa falhou com `exec 127` por ausência de `node` no PATH isolado, reposta incluindo `/home/desenvolvedor/.local/bin`.
- SHA-256: fixture `internal/testutil/usage_fixture.go` `08f9764d1ec9aa075df39ae8f9ba4e94c93b78f565ebb956ad89d0b0387ce838`; amostra `testdata/usage-manager.json` `68490d64af82a0bab80bba178aea4bcf50972f478efe20c81a2f0a0701ea7989`; `tui/usage_table.go` `1b2541c493bd98717f7d083096465a7fb5a9bafaaa6c1d7be08447fd2daa1abe`; `tui/usage_table_view.go` `46ce3093d2c0edbd6b681b1b800c19b78c362ca155d4babd2905b780817dc038`; `tui/usage_table_test.go` `f6949078762072072779f8c2858804be336034251e27634ff47bdf98607a4f18`; `managerAccountsModel.ts` `bff316d897e9f4c340dc119a201f5bf6ad9c3bafe1c8a98f7e178e30bc909deb`; `usageModel.ts` `a17a4326fd7df69fd77fe4f699bcb7e06048e71b20bcfe2e34544007d722b5ae`; matriz `USAGE_MANAGER_20261218.md` `335b1448b6c4a56b2e2b176641b6395d9dd578b05bf1db3d912a825f581e0c18`.
- Cobertura: TUI Go e modelos Web consomem a amostra sintética compartilhada; a matriz mantém lacunas vinculadas às tarefas donas e não é prova de paridade ponta a ponta (05/18/22). 03 aceita somente como matriz reproduzível; encadeamento visual e paridade transversal continuam pendentes.

## Usage Manager 04 — correções da revisão independente (2026-12-20)

- Revisão independente (somente leitura) apontou cinco achados e o passe anterior foi reprovado. RED executado pelo coordenador (exit 1, 8 falhas previstas): `go test -count=1 ./internal/core/usagegen ./internal/profile ./internal/core/provider/adapters/codex ./internal/core/quota -run 'TestPersist|TestCaptureUsageGeneration|TestCodexPartial|TestCodexRefresh|TestAppServerMissing|TestCodexUnscored'`.
- Correções: `usagegen.Persist` passou a exigir o mesmo contrato de `Guard` (registro durável + `profile.json` + escopo) sem exceção para raiz legada; rollouts Codex marcam HIGH (todas as janelas medidas), MEDIUM (parcial) e LOW (nenhuma) e a quarentena de cache ambíguo só alcança marcador ausente/UNKNOWN; quarentena também aplicada ao resultado fresco do refresh; leitura oficial sem `windowDurationMins` normaliza para `unknown` via payload bruto; registro legado com `account_id` e `identity_version` vazio recebe versão estável; gate Codex distingue duração desconhecida com medição (bloqueia) de janela sem medição (não veta a medida).
- Verde: `go test -race -count=1 ./internal/core/usagegen ./internal/profile ./internal/core/provider/adapters/codex ./internal/core/quota` exit 0 (3.2s/8.7s/8.4s/1.1s). Consumidores: `go test -race -count=1 ./internal/core/scheduler ./internal/nexus ./internal/app -run 'Eligibility|Balanced|Continuity|Fallback|BusyFailover|RequestedModel|Monitoring'` exit 0. Gate integral `./internal/core/containment ./internal/core/profilepolicy ./internal/control/launcher ./internal/app ./internal/tui` exit 0 (45.6/34.0/20.0/114.6/2.4s).
- SHA-256 (árvore atual): `usagegen/scope.go` `2b93132074061bce85ddb4156b2c8266263c4c5829ca5dc1bd0d410641b41db4`; `profile/usage.go` `f12d14f2f665d5272f0afe75adf68a6544db1a00ca08be27e03a40486d3a182a`; `codex/codex.go` `222f747570a2da56eecb4da2f011e2f08a8955dd1357989345865a905e51da95`; `codex/app_server_usage.go` `e0a969408c5a3c4409a5e17d68e9453e2e23453ee38edca226cf0e3f7aadb87e`; `quota/eligibility.go` `e3ee8d5b5a1294f058edb693f0df015cabb16185b1e49a045fd6f80d8f11aed7`.
- Restrição: leitura com provedor real continua dependente da tarefa 14; correção de import de `fmt` em `app_server_usage.go` foi feita pelo coordenador após edição concorrente. Falta revisão independente do passe corrigido antes de aceitar 04; dependentes 05/08/09/15/19 seguem exigindo nova revalidação.

## Usage Manager — validação de frentes após correções recentes

- `go test -race -count=1 ./internal/core/provider/adapters/codex ./internal/core/quota` exit 0.
- `go test -race -count=1 ./internal/core/quota ./internal/core/scheduler ./internal/nexus -run 'Eligibility|Balanced|Continuity|Fallback'` exit 0.
- `go test -race -count=1 ./internal/core/scheduler ./internal/nexus -run 'Alias|Rotation|Continuity|Balanced'` exit 0.
- `go test -race -count=3 ./internal/core/scheduler -run 'Balanced|Rotation'` exit 0.
- `go test -race -count=1 ./internal/control/registry ./internal/control/handoff ./internal/nexus -run 'Claim|Handoff|Continuity|QuotaMonitor'` exit 0.
- `go test -race -count=1 ./internal/core/profilepolicy ./internal/core/fallback ./internal/control/driver ./internal/control/launcher ./internal/app ./internal/nexus -run 'Monitoring|ExecutionPolicy'`: o primeiro gate expôs fixtures com ordem ou isolamento inadequados e falha de compilação do app. Após correções, `./internal/app` passou isoladamente; os demais pacotes passaram nos gates separados acima e abaixo. O comando completo não foi repetido após todas as edições.
- `go test -race -count=3 ./internal/core/profilepolicy ./internal/control/launcher ./internal/profile -run 'Admission|Monitoring|Recreated'` exit 0. Esses resultados não aceitam automaticamente 15/16 porque a contenção/integração segue em alteração.
- `go test -race -count=1 ./internal/core/containment` exit 0 após a correção do supervisor e descritores herdados; o teste de vazamento (`TestSupervisorReleasesOutputStream`) passou e o pacote concluiu sem o timeout anterior. Cobertura apenas da primitiva e verificação Linux; não prova ainda integração ou sandbox/fallback.
- `go test -race ./internal/control/web -run 'Test(WorkspaceChatPromotion|ChatPromotion|ChatTeamPersist|InsertSettingIfAbsent)' -count=1` exit 0 (64.6s), com ambiente limpo (`env -i`, HOME temporário, PATH de ferramentas Go) após isolamento da fixture Maestro. A revisão independente encontrou e confirmou corrigidas 3 falhas; permanece a limitação de não provar processos distintos nem contar chamadas ao provider.
- Após a correção de contenção/integração, `go test -race -count=1 ./internal/core/containment ./internal/core/profilepolicy ./internal/control/launcher ./internal/app` exit 0 (46.8s / 33.9s / 19.6s / 101.7s). O teste de failover do app foi corrigido: o perfil fantasma `kiver` não existe em disco e o novo contrato de geração exige raiz registrada; fixture agora cria `profile.json` temporário. Gate de `go test -race -count=1 ./internal/app` passou isoladamente. Ainda falta revisão independente da correção de contenção, testes de regressão dos novos branches P1/P2 e validação de 15/16 no plano.
- Evidência complementar (2026-12-20, HEAD `dd2b591053e85891917fabc913f28ddd7b262667`, árvore local suja): `go test -race -count=1 ./internal/core/provider/adapters/codex ./internal/core/quota ./internal/profile` exit 0 (8.1s/1.1s/8.9s). `go test -race -count=1 ./internal/app` exit 0 (101.3s) após a correção do fixture de failover. SHA-256 de apoio: `profile/usage.go` `dee140b97ad3549b0d75744be0485d6bb01859e43cb333e3c65a88ff565d7396`; `codex.go` `bd7a3ae081d6066d00dfa8161e432c6cb1ff1dac98603ffbc17a855e782790fb`; `quota/eligibility.go` `eb1bcf2ba5f82c00402e837f598a56efa75961692225994b247e0b5940bced56`; `scheduler/rotation.go` `5d3fa4fd1c28c7f5944b036ab49c97aa83c72612f70e4fec6575b9ca2703d254`; `scheduler/scheduler.go` `b175414f962fa026d11c851f93766a37d78cb343eb41d2c9d09e40014c50134b`; `scheduler/aliases.go` `d86080fe3697eebd8491c02f2334620103f52bd3f3280c354f169c62fc71888b`.

## B1 — recusa de resume entre contas sem capability

- O primeiro RED alcançou adapters reais com isolamento incompleto; incidente e incerteza registrados em WORKLOG. Não reutilizar esse comando sem fixture isolada.
- Após substituir os adapters do teste por wrappers que preservam apenas a capability e implementam autenticação sintética, e isolar HOME, PATH e diretórios Nexus, o RED falhou para Cursor/OpenCode/ZCode por ausência da recusa de capability. Após checagem no handoff, `go test -race -count=1 ./internal/control/handoff -run '^TestAccountHandoffRejectsProvidersWithoutCrossAccountResume$'` passou.
- Smoke `go run` com ambiente limpo e registro de runtime sintético confirmou recusa antes de autenticação e preservação da origem; script temporário removido. Essa checagem não comprova resume nem níveis L1–L4.

- Geração legada: smoke `go run` com diretório temporário e metadados sintéticos confirmou ancoragem da geração original e recusa após substituição do diretório; script temporário removido. A primeira tentativa de smoke falhou porque a fixture não incluía `profile.json`, revelando que a captura podia tentar inicializar metadado em raiz não registrada; foi adicionada guarda e regressão `TestUsageGenerationDoesNotInitializeUnregisteredRoot`. Quatro testes focados de geração passaram com race. Não comprovam providers reais.

- Identity staleness fixed beyond batch: `TestUsageBatchDoesNotRewriteReplacementIdentity` RED showed a stale inspection rewriting the replacement record; `TestUsageReadDoesNotRewriteReplacementIdentity` RED showed `GetUsageSnapshot` could do the same; `TestPersistUsageReturnsUnknownForReplacedGeneration` RED showed the persist guard error was discarded while a LIVE snapshot was returned. After fixing, `go test -race -count=1 ./internal/profile` focused selection (7 tests) exit 0.


## Integração — geração, admissão e aprovação

- Após a ancoragem de metadado de geração legada antes do dispatch, `go test -race ./internal/profile -run 'TestUsageBatchRefusesLegacyGenerationRecreatedBeforeProbe|TestUsageBatchProbesUnchangedLegacyGeneration' -count=1` exit 0. Houve uma tentativa intermediária que não compilou por variável não usada, corrigida antes desse resultado.
- `go test -race -count=1 ./internal/profile ./internal/tui`: TUI passou, profile falhou em dois testes de admissão. Em um, fixture mantinha o processo vivo após marcar STOPPED; passou após usar filho próprio, fechá-lo e fazer reap: `go test -race -count=1 ./internal/profile -run '^TestMonitoringRenameRefusedWhileRuntimeActive$'`. No outro, handoff gravou PID zero e tornou inválido o registro persistido; correção em andamento.
- RED `go test -race -count=1 -v ./internal/core/profilepolicy -run '^TestMonitoringOpaqueDescendantScopeKeepsBlockAfterRecordedChildDies$'`: exit 1, Release liberou reserva com descendente não registrado ainda vivo. Correção em andamento; nenhum aceite de B1 ou 16.
- RED de aprovação foi iniciado e interrompido antes de termos provado isolamento completo do ambiente e dos provedores. Não há resultado utilizável nem afirmação de que os cenários de aprovação chegaram a executar. A fixture está sob revisão para garantir ausência de acesso a credenciais ou CLIs reais.

## Plano A4 — limite de resposta Intelligence

- RED: `go test ./internal/nexus/intelligence -run '^TestOpenAIProviderRejectsOversizedResponses$' -count=1` exit 1: resposta JSON acima de 2 MiB era aceita com HTTP 200; com HTTP 502 todo o corpo era incorporado ao erro.
- Após limitar leitura a 2 MiB + 1 byte e rejeitar excesso: `go test -race -count=1 ./internal/nexus/intelligence` exit 0; `gofmt -d` nos dois arquivos Go não produziu diferenças. Smoke por `go run` com servidor HTTP sintético local exercitou `AnalyzeIntent`: resposta normal aceita, resposta superdimensionada rejeitada. Script temporário criado para o smoke foi removido. Contrato documentado em `docs/architecture/providers.md`. Isso valida apenas este recorte de A4.
- `go test ./internal/profile/ -run 'TestUsageBatchRefusesLegacyGenerationRecreatedBeforeProbe|TestUsageBatchProbesUnchangedLegacyGeneration' -count=1` exit 1: três variantes de perfil legado recriado sondaram a geração nova; a contraprova de perfil não recriado não falhou. Correção definitiva pendente; não aceitar tarefa 07.

## Novo plano — pré-requisitos e divergências verificados

- `git fetch origin release/v1.0.0 main` no Nexus e `git fetch origin main` no SDK: sucesso, sem merge ou push. Nexus: `HEAD` e `origin/release/v1.0.0` em `dd2b591053e85891917fabc913f28ddd7b262667`; `origin/main` em `61b87409ba93f307ce2f95f7ca76348a310e3d95`; `git rev-list --left-right --count origin/release/v1.0.0...origin/main` = `3103 0`, não 3103/13. SDK: `origin/main` em `e70a3f4f471419e09950404458aa4053cfbffdf8`; checkout em branch de feature em `b9ce2682bb591f6f72ced03765e7e5c0157e9901`, `HEAD...origin/main` = `1 25`, `main` local em `0c1c07a29dec853cacfd299ce55837bd8da45434`.
- Consulta ao GitHub: [issue #74](https://github.com/IAPro-Community/nexus/issues/74) aberta; [PR #266](https://github.com/IAPro-Community/nexus/pull/266) aberto, draft e `DIRTY`. Isso não verifica CI, autorização jurídica nem prontidão de publicação.
- Nenhum teste integral da árvore atual foi executado; há correção de admissão incompleta e teste adicional de geração legada que falhou, conforme registrado acima. Resultados anteriores abaixo não comprovam o estado completo atual.

## Usage Manager 16 — handoff sem geração e filho opaco

- `go test -count=1 -v ./internal/core/profilepolicy -run 'TestMonitoringHandoffRefusesWhenProfileGenerationDisappeared|TestMonitoringOpaqueCrashBeforeRecordingKeepsBlock|TestMonitoringOpaqueReleaseKeepsBlockForUnrecordedLiveChild'` exit 1: handoff aceitou raiz de perfil removida e Release liberou reserva apesar de filho não registrado vivo; cenário de queda opaca antes de registrar passou. As demais fixtures de descendentes estão sendo ajustadas antes da execução porque usavam PID file sem conferir identidade e pipes herdados. Correções de segurança em andamento.
- Após correção, os três testes acima mais `TestMonitoringAdmissionActivation` passaram com `-race`; a fixture da sessão ativa agora usa filho próprio, verifica que a recusa não o encerra e só libera após morte e reap. `TestMonitoringDirectExecutionKeepsBlockForSurvivingDescendant` também passou com processo diretamente supervisionado. Persistem teste e solução para outro descendente não registrado quando um PID registrado já morreu e para sandbox; 16 segue aberta.

## Usage Manager 16 — primeiro gate após endurecimento

- `go test -race -count=1 -v ./internal/core/profilepolicy -run 'Admission|Monitoring|ProcessGone'` exit 1: o único subteste com falha marcou sessão STOPPED mas manteve o PID vivo, contradizendo o novo requisito de provar término. Ajuste da fixture com processo filho próprio e reap solicitado. Os demais cenários selecionados passaram, inclusive estados terminais com PID vivo, registro inválido e opacidade após PID registrado morrer. Ainda faltam REDs para callback que retorna com descendente vivo, janela spawn→registro e perfil removido antes do handoff; não aceitar 16.

## Usage Manager 07 — correções direcionadas

- Após corrigir propagação de `requestedAt`, `go test -race -count=1 -v ./internal/tui -run 'TestUsageRefreshCallsPerWave|TestUsageBatchRevalidatesGenerationBeforeQueuedProbe|TestNonTTYRefreshDropsReplacedGroupRows|TestUsageInitialLiveQueryKeepsSpinnerUntilBatch|TestUsageRefreshSummaryUsesAcceptedObservations|TestRefreshAllFinalizesFilteredProfiles'` exit 0: 6 testes principais e todos os subcasos passaram. O implementador sinalizou risco remanescente de perfil legado sem AccountID recriado entre despacho e recaptura; regressão adicional solicitada. Gate integral, smoke e nova revisão pendentes.

## Usage Manager 11/16 — corrida entre monitoring e handoff

- `go test -count=1 -v ./internal/control/handoff -run 'TestContextHandoffOwnsTargetBeforeGuard|TestContextHandoffOwnsTargetDuringLaunch|TestContextHandoffPreservesOriginWhenTargetAlreadyReserved'` exit 1: duas falhas reproduziram ativação indevida do modo monitoring no alvo durante o guard e já durante o lançamento, após parada da origem. O controle com alvo previamente reservado preservou a origem. Correção em coordenação entre handoff e launcher: reservar antes do stop e transferir ownership ao runtime, com validação de identidade/geração.

## Usage Manager 07 — primeira integração da correção

- `go test -race -count=1 -v ./internal/tui -run 'TestUsageRefreshCallsPerWave|TestUsageBatchRevalidatesGenerationBeforeQueuedProbe|TestNonTTYRefreshDropsReplacedGroupRows|TestUsageInitialLiveQueryKeepsSpinnerUntilBatch|TestUsageRefreshSummaryUsesAcceptedObservations|TestRefreshAllFinalizesFilteredProfiles'` exit 1 sem testes: `accountsRefreshedMsg` não tinha `requestedAt` usado em duas linhas. Correção da propagação solicitada; não confundir com falha comportamental nem aceitar 07.

## Usage Manager 11 — gate integrado parcial

- Revisão independente não encontrou novos defeitos no merge de identidade/confiança/cooldown após a última correção. `go test -race -count=1 ./internal/control/registry ./internal/control/handoff ./internal/nexus -run 'Claim|Handoff|Continuity|QuotaMonitor' -json`: exit 0, 16/27/53 eventos PASS de teste respectivamente, incluindo subtestes. Ainda falta reproduzir e corrigir a corrida de ativação de monitoring entre a verificação do alvo e a parada da origem; 11 permanece aberta e o gate deverá ser repetido após essa integração.

## Usage Manager 11 — cooldown reduzido reproduzido

- `go test -count=1 -v ./internal/nexus -run TestContinuityMergeKeepsLongerCooldownWhenFinalQuotaWins` exit 1: cooldown inicial de 3h virou ~10min quando a quota final mais recente venceu. Primeira tentativa não compilou por import não usado na fixture, corrigido antes da reprodução.
- Corrigido para preservar o máximo dos prazos independentemente da quota escolhida. `go test -race -count=1 -v ./internal/nexus -run 'TestContinuityMergeKeepsLongerCooldownWhenFinalQuotaWins|TestContinuityMergeKeepsBlockAgainstUnverifiedRecovery|TestContinuityMergeKeepsPriorIdentityEvidenceAcrossRelogin|TestContinuitySuccessorPersistsFinalRevalidation'` passou 5 testes. Ainda falta revisão da correção, gate integrado e reserva do alvo.

## Usage Manager 25 — alternativa de toolchain isolada

- Para investigar a falha GTK/WebKit sem alterar o sistema nem homologar SO, `apt-get -s install --no-install-recommends` identificou 32 pacotes de desenvolvimento ausentes. Os 32 `.deb` foram baixados e extraídos apenas em `/tmp/nexus-usage-builddeps-DOYPhU/sysroot`; `pkg-config` encontrou os módulos com `PKG_CONFIG_SYSROOT_DIR`/`PKG_CONFIG_PATH` isolados. Nenhum pacote foi instalado no host.
- `make lint-go` repetido na base exportada com o sysroot isolado executou a análise e retornou exit 2 com 26 achados: 16 misspell, 3 staticcheck, 2 copyloopvar, 2 unparam, 1 ineffassign, 1 unused e 1 whitespace. Saída integral em `DEV/validation/current/revisao-geral/USAGE_MANAGER_25_LINT_BASE_FULL.txt`. Repetir com exatamente a mesma ferramenta/ambiente na árvore local após estabilização; não é homologação de SO nem aceite 25.

## Usage Manager 11 — revisão adicional de cooldown

- Revisão independente confirmou a separação por escopo e confiança, mas apontou que a mesclagem pode reduzir o cooldown quando uma quota final mais recente vence e seu prazo é menor que o inicial. Regressão RED solicitada; 11 continua aberta.

## Usage Manager 11 — correção de merge e cooldown

- Após corrigir a mesclagem por identidade e confiança, o race ainda falhou para o relogin A→B: cooldown fazia `accountEligibility` retornar antes de registrar exaustão comprovada de A. Separada a verificação da quota do cooldown, mantendo a exclusão de perfis somente-monitoramento. `go test -race -count=1 -v ./internal/nexus -run 'TestContinuityMergeKeepsBlockAgainstUnverifiedRecovery|TestContinuityMergeKeepsPriorIdentityEvidenceAcrossRelogin|TestContinuitySuccessorPersistsFinalRevalidation'` passou os 4 testes. Gate completo, nova revisão e reserva do alvo antes de parar a origem continuam pendentes.

## Usage Manager 05 — limite sem qualquer janela

- `ManagerAccountsPanel.test.tsx` reproduziu que `RATE_LIMITED` com `model_groups=[]` aparecia apenas como quota desconhecida, sem risco nem aviso (exit 1). Corrigida indicação no inventário e no detalhe sem inventar janela: 3 arquivos/47 testes e TypeScript passaram. Chromium/Vite isolado com fixture sintética mostrou `Limitado, sem percentual`, risco=1, sem quota=1 e nenhum progressbar; detalhe aberto confirmou o aviso. Captura `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_EMPTY_LIMIT.png`, SHA-256 `370c2053722c0fa44274e423d5a427bad22a4ff532fced8efe3ed04134545af7`. W: 21 arquivos/149 testes e checks PASS; `make web-verify` isolado: 10/10 PASS, 192 arquivos/1192 testes.

## Usage Manager 11 — reprodução de evidências perdidas na mesclagem

- `go test -count=1 -v ./internal/nexus -run 'TestContinuityMergeKeepsBlockAgainstUnverifiedRecovery|TestContinuityMergeKeepsPriorIdentityEvidenceAcrossRelogin'` exit 1, dois testes: leitura ESTIMATED mais nova apagou bloqueio anterior; relogin A→B apagou cooldown de A. Correção em andamento.

## Usage Manager 16 — revisão de segurança adicional

- Revisão independente somente leitura apontou dez cenários ainda não demonstrados por teste: estados terminais com processos vivos; cleanup/purga de registro enquanto provider sobrevive; crash entre spawn sandbox e registro de PID; callback opaco com descendentes não rastreados; falha de startup liberando reserva apesar de stop incerto; corrida entre verificação do alvo e parada da origem no handoff; registro de runtimes semanticamente inválido; perda de geração em chamadas sem AccountScope; fallback automático desabilitado por replay inseguro; e teste Unix que pressupõe identidade de processo não disponível no macOS. Achados estáticos ainda exigem reprodução, diagnóstico e correção; 16, 15 e 11 não podem ser aceitas com base nos testes direcionados anteriores.

## Usage Manager 11 — revisão da mesclagem final

- Revisão independente encontrou duas perdas adicionais em `continuityMergeAccounts`: uma leitura posterior ERROR/UNKNOWN/ESTIMATED pode apagar esgotamento anterior sem evidência confiável de recuperação; relogin do mesmo perfil de identidade A para B pode apagar bloqueio de A e transferir cooldown para B. Testes RED adicionais estão sendo preparados; o gate direcionado anterior não cobre esses cenários, portanto 11 continua aberta.

## Usage Manager 04 — adaptador revalidado

- Após a integração inicial de 16, `go test -race -count=1 ./internal/core/provider/adapters/codex -json` exit 0, 89 eventos PASS de teste incluindo subtestes. O pacote `internal/profile` ainda depende da finalização de 07; 04 permanece aberta até gate completo, smoke e revisão da integração.

## Usage Manager 11/16 — correções direcionadas

- 16: falhas de reconciliação tinham causa em `os.FindProcess`/pidfd no Go 1.26: processo já colhido retorna `os.ErrProcessDone`, não somente ESRCH. Tratado como morto comprovado; EPERM continua vivo e erros desconhecidos mantêm bloqueio. `go test -race -count=1 -v ./internal/core/profilepolicy -run 'Admission|Monitoring|Recreated'` passou, inclusive novo teste com filho colhido, STOPPING e duas reconciliações automáticas. Gate multiprocessos integral e revisão de segurança ainda pendentes.
- 11: `go test -race -count=1 -v ./internal/control/handoff ./internal/nexus -run 'TestContextHandoffDoesNotRequireProviderSessionID|TestContinuitySuccessorPersistsFinalRevalidation'` passou 3 testes após corrigir ID somente no handoff nativo e carregar evidências da redescoberta final. Gate integral e revisão independente de integração ainda pendentes.

## Usage Manager 07/11/16 — gates após compilação inicial

- 07: `go test -count=1 -v ./internal/tui -run 'TestUsageRefreshCallsPerWave|TestUsageBatchRevalidatesGenerationBeforeQueuedProbe|TestNonTTYRefreshDropsReplacedGroupRows|TestUsageInitialLiveQueryKeepsSpinnerUntilBatch|TestUsageRefreshSummaryUsesAcceptedObservations|TestRefreshAllFinalizesFilteredProfiles'` exit 1. As cinco regressões falharam como esperado: 9 probes em vez de 4 e cache gravado em gerações recriadas; grupo antigo duplicado; spinner interrompido; hora de resultado rejeitado/inventada; marcadores presos. `TestUsageRefreshCallsPerWave` passou nos subcasos. Correções em andamento.
- 11: `go test -count=1 -v ./internal/control/handoff ./internal/nexus -run 'TestContextHandoffDoesNotRequireProviderSessionID|TestContinuitySuccessorPersistsFinalRevalidation'` exit 1, três testes falharam respectivamente por ID nativo exigido e perda de cooldown/esgotamento da descoberta final. Correções em andamento.
- 16: `go test -race -count=1 -v ./internal/core/profilepolicy -run 'Admission|Monitoring|Recreated'` exit 1: quatro falhas em reconciliação automática/explicita de holder comprovadamente morto e sessão STOPPING com host morto; validação estrutural, bloqueio de sessão viva e demais testes selecionados passaram. Causa em investigação; não aceitar 16.

## Usage Manager 04 — revalidação bloqueada por integração em curso

- `go test -race -count=1 ./internal/core/provider/adapters/codex -json`: exit 1, zero testes selecionados porque a dependência transitiva `internal/runtime/runtime.go` estava em edição e referia `config` ainda não importado nas linhas 92/437/491. Não é falha demonstrada do adaptador. Repetir após agente 16 entregar árvore compilável; 04 permanece aberta.

## Usage Manager 11 — regressões adicionais preparadas

- `internal/nexus/continuity_final_revalidation_test.go` cobre cooldown/esgotamento da terceira identidade surgindo entre descoberta e guard; `internal/control/handoff/continuity_session_id_test.go` cobre context handoff sem ID nativo e mantém recusa no handoff nativo. Testes escritos, ainda não executados por causa da edição incompleta de 16. Não são prova de reprodução nem aceite.

## Usage Manager 05 — limites e último reset

- Nova revisão reproduziu `stale` persistente depois de expirar a última janela (Vitest exit 1) e perda de `RATE_LIMITED` em janela ilimitada e em janela sem percentual (2 falhas). Correções reavaliam o pool remanescente após cada reset e transportam limitação independentemente de percentual/ilimitado. O Manager conta limitação como risco, conserva quota desconhecida quando não há medida e não desenha barra inventada; testes direcionados passaram 46/46 antes do ajuste visual final.
- Chromium/Vite isolado com componentes reais e dados sintéticos mostrou `stale → unknown` no último reset, duas contas limitadas em risco, apenas uma sem quota e zero barras no Manager; o rótulo foi ajustado no grid após inspeção visual. Captura `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_LIMIT_RESET.png`, SHA-256 `8fa6ce3f63948f954842111fe8455b9244d0fbebeed4943910d40012536b8b51`. Nova revisão estática não encontrou outros defeitos nesse recorte. W: 21 arquivos/148 testes e checks PASS; `make web-verify` na cópia isolada: 10/10 PASS, 192 arquivos/1191 testes, relatório `DEV/validation/FRONTEND_LATEST.md`.

## Usage Manager 05 — reprobe e ilimitado explícito

- Revisão independente apontou confirmação indevida quando `needs_reset_reprobe=true` e outro pool permanecia utilizável, além de Manager classificar janela ilimitada como desconhecida. `vitest run src/features/usage/usageModel.test.ts src/features/usage/ManagerAccountsPanel.test.tsx` reproduziu ambos (exit 1, 2 falhas); após correções, três arquivos/44 testes e TypeScript passaram. A janela ilimitada é representada como `remaining:null`, excluída de cálculos percentuais de risco e exibida sem barra.
- Chromium/Vite isolado com componentes reais e dados sintéticos mostrou conta `OBSERVAÇÃO DESATUALIZADA`, grupo expirado indisponível e grupo independente 80% disponível; Manager mostrou `Sem limite`, zero contas desconhecidas/risco e nenhuma barra, inclusive no detalhe aberto. Captura inspecionada `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_UNLIMITED_REPROBE.png`, SHA-256 `4c6cdf807f84d10eb154cd26756cc63337ef0292b731714250c4cb68a59ad540`. Gates posteriores constam no registro acima. Não é integração de provedor real nem SHA publicado.

## Usage Manager 07 — regressões preparadas após revisão

- Duplicata de `accountsRefreshedMsg` removida e `profileKey` definida. `internal/tui/usage_refresh_regressions_test.go` prepara cenários de geração recriada entre ondas, merge não TTY de grupos, spinner inicial, hora de resultados aceitos e finalização de perfis filtrados. Ainda não executados: `profilepolicy` está em edição na tarefa 16. Não tratar os testes preparados como reproduções ou aceite.

## Usage Manager 25 — baseline de lint parcial

- `git archive HEAD` foi extraído em `/tmp/nexus-usage-lint-base-hSZcbj`; `make lint-go` com `golangci-lint 2.13.2` e HOME isolado falhou na base, exit 2, antes da análise completa: `pkg-config` não encontra glib-2.0, gobject-2.0, gtk+-3.0, webkit2gtk-4.1 e libsoup-3.0 exigidos pelo Wails. `pkg-config --modversion glib-2.0 gtk+-3.0 webkit2gtk-4.1` também falhou. Não foram instalados pacotes nem realizada homologação de SO. A comparação alternativa nos pacotes Go não desktop está parcialmente medida e não substitui o gate integral.
- Primeira tentativa de lint parcial retornou exit 7 porque `internal/core/profilepolicy` não existe no HEAD exportado. Nova medição usa apenas pacotes presentes na base; o mesmo conjunto deverá ser executado na árvore local e o pacote novo avaliado separadamente.
- Baseline parcial: `golangci-lint run ./internal/core/scheduler ./internal/core/fallback ./internal/control/registry ./internal/control/host ./internal/control/handoff ./internal/nexus ./internal/nexus/store ./internal/control/web ./internal/tui ./internal/profile ./internal/core/quota` na base exportada, exit 1, 23 achados (16 misspell, 2 staticcheck, 2 unparam, 1 ineffassign, 1 unused, 1 whitespace), saída `DEV/validation/current/revisao-geral/USAGE_MANAGER_25_LINT_BASE.txt`. É subconjunto, não comparável diretamente aos 26 achados históricos nem ao `make lint-go` integral. Repetir o mesmo comando na árvore local após compilação e avaliar `profilepolicy` novo separadamente.

## Usage Manager 07 — revisão independente bloqueou aceite

- Revisão somente leitura identificou compilação quebrada por tipo duplicado e cinco falhas: geração não revalidada antes de probe enfileirado após recriação; mescla não TTY mantém linhas antigas de grupos; spinner inicial termina antes da consulta; hora do resumo inclui resultados rejeitados ou é inventada sem medição; perfis removidos filtrados deixam marcadores de refresh presos. Regressões e correções foram atribuídas; não aceitar 07 pelo patch inicial nem pelo teste de localização isolado.

## Usage Manager 07 — revisão parcial dos catálogos

- Após patch do agente, `go test -race -count=1 ./internal/localization -json` exit 0, 5 eventos PASS de teste. Comparação semântica com snapshot pré-incidente: os três idiomas mantêm intactas `quotaScrollHelp` e `refreshResult`; `refreshSummary` preserva o texto anterior como prefixo e acrescenta somente a hora localizada. Testes de profile/TUI e revisão da coleta ainda pendentes; a árvore Go depende de 16.

## Usage Manager 11 — segunda revisão independente

- Revisão somente leitura encontrou dois defeitos no fluxo normal: evidências novas observadas na redescoberta final não são propagadas ao sucessor, permitindo perder bloqueio de terceiro alias após o perfil relator desaparecer; e o helper compartilhado exige `ProviderSessionID` também no context handoff, que inicia nova sessão sem retomada nativa. Testes RED e correções em preparação; 11 continua aberta. Os `Register` ignorados após início do sucessor pertencem à recuperação de estados parciais de 12 e devem ser tratados ali.

## Usage Manager 05 — smoke da projeção corrigida

- Programa Go descartável chamou `quota.BuildQuotaView` com Codex `RATE_LIMITED` e janela semanal sem percentual: exit 0, JSON projetou `kind=unknown`, `status=RATE_LIMITED`, `bar="[ LIMITED  ]"` e `available=false`, sem barra de 0%. O campo numérico legado do SDK permanece `remaining:0`; ausência é distinguida pelo `kind=unknown` e pela ausência de `remaining_percent` no snapshot, não por nulidade nesse campo. O smoke não substitui nova execução da CLI compilada após integração.

## Usage Manager 11 — revalidação parcial do registro

- Após as correções dos quatro achados de revisão, `go test -race -count=1 ./internal/control/registry -run 'Claim|Handoff|Continuity|QuotaMonitor' -json` exit 0, 16 eventos PASS de teste. Handoff/Nexus e revisão independente ainda pendentes; `profilepolicy` está em edição pela tarefa 16, portanto não se pode inferir o gate integrado nem o aceite.

## Usage Manager 05 — durações diária e mensal na CLI

- Em outro cache sintético isolado, `nexus usage --json` preservou `daily=70%` e `monthly=40%`; `nexus usage` sem TTY exibiu `24H ~70%`, `30D ~40%` e `ESTIMADA`, ambos exit 0. Elegibilidade foi recusada por evidência estimada. O binário precede alterações em 07/16 e o cenário ainda não comprova paridade visual entre todas as superfícies.

## Usage Manager 19 — revalidação parcial

- `go test -race -count=1 ./internal/nexus/store ./internal/control/web -run 'ManualSubscription|ManagerSubscription' -json`: exit 1; store passou com 6 eventos PASS de teste, mas `control/web` não compilou porque o agente 16 estava substituindo `profilepolicy.processAlive` (`undefined: processAlive` em duas linhas). Não é regressão conclusiva de 19; aguardar 16 finalizar e repetir o gate e o E2E completo no snapshot isolado.

## Usage Manager 05 — barra JSON sem medição

- A mesma CLI isolada com `RATE_LIMITED` e percentual nulo devolveu janela `unknown`, mas `quota_view.model_groups[].windows[].bar` continha `[░░░░░░░░░░]  0%`; a tabela real corretamente mostrava `Limited, no percentage`. O SDK preserva o status de limite, porém formata o zero interno da ausência como medição. `TestUnmeasuredLimitedWindowDoesNotInventBar` reproduziu o defeito; um caso AGY sem janelas também inventou barra vazia. O adaptador Nexus agora usa `RenderProgressBar` do SDK com percentual nil, preservando `LIMITED`, `ERROR` e outros estados, sem alterar zero realmente medido. `go test -race -count=1 ./internal/core/quota -run 'Unmeasured|Eligibility|Projection' -v` passou, incluindo grupos intercalados.
- A matriz 03 foi reaberta porque a projeção compartilhada mudou; 04/08 já estavam reabertas. O smoke acima usou binário anterior à correção; falta compilar e exercitar novamente quando o código Go dos agentes estabilizar.

## Usage Manager 05 — mesma amostra na CLI, TUI, card e Manager

- Reprodução real com perfil/cache Codex sintético e HOME/DATA/CONFIG/STATE isolados: `nexus usage --json` exit 0 devolveu `fetched_at=2026-12-19T15:24:07.432385Z`, 90 min/75%, 5h/0%, semanal/80% e elegibilidade `true` para grupo independente. A mesma amostra em `nexus usage` não TTY mostrou 90MIN/75% e grupo 5h/0% + 7D/80% `EXHAUSTED`; PTY 120×30 confirmou os três percentuais, 90MIN e exaustão, exit 0. Binário isolado foi compilado antes das mudanças posteriores em 07/16.
- O JSON dessa CLI alimentou componentes reais em Chromium/Vite isolado, com relógio fixado um segundo após a amostra e APIs administrativas sintéticas. Antes da correção, Manager mostrava `25%` e `100%` sob `COTA RESTANTE` e expunha `window_90m`. `ManagerAccountsPanel.test.tsx` reproduziu a duração crua; após correção, 3 arquivos/42 testes PASS. Card e tabela expandida mostram 75%, 0%, 80%; detalhe aberto mostra os mesmos valores e `aria-valuenow` 75/0/80. Capturas inspecionadas: `USAGE_MANAGER_05_SHARED_SYNTHETIC.png` SHA-256 `4eb698555b56905a88a340c75dd13133ecfd220382de307070bd0af24fb67115`, `USAGE_MANAGER_05_MANAGER_DETAIL_SYNTHETIC.png` `aa2966d982b0322896a026d54bb6af5269cfb263f4aaef67a7bd92db601562d3`. Não é API administrativa real, SHA publicado ou prova de toda a matriz.
- W após alteração do Manager: 21 arquivos/144 testes PASS; TypeScript, ESLint, Stylelint e Prettier PASS. `make web-verify` repetido na cópia isolada: 10/10 PASS, 192 arquivos/1187 testes; relatório `DEV/validation/FRONTEND_LATEST.md` atualizado com limites do snapshot. Revisão independente e demais cenários transversais permanecem pendentes.

## Usage Manager 07 — reprodução de coleta duplicada

- `go test ./internal/tui -run TestUsageRefreshCallsPerWave -count=1 -v`: exit 1 comportamental. Os nove perfis sintéticos receberam dois probes cada no início, tanto com quanto sem `--refresh`; casos de ondas, cancelamento, timeout, remoção e resumo passaram nesse estado inicial. Primeira tentativa falhou apenas por registro duplicado de provider na fixture e foi corrigida antes da reprodução. Correção de produto em andamento; ainda não há aceite.

## Usage Manager 05 — seletor de recursos (2026-12-19)

- Regressão de componente em `ResourcePicker.test.tsx` reproduziu grupo com 5h 0% + semanal 80% como `Disponível` (exit 1). Outra regressão reproduziu conta LIVE com amostra de seis minutos como `confirmed` (exit 1). O seletor agora usa a projeção compartilhada de janela/capacidade/idade; preserva saldo ausente, duração de 90 min e leitura expirada. `vitest` direcionado: 3 arquivos/46 testes PASS; `npm run typecheck`: PASS.
- Chromium headless carregou o componente real via Vite em cópia isolada com resposta sintética, não com API real: grupo 0%/80% indisponível, janela ausente `Sem medição`, 90 min/75% disponível, amostra antiga `OBSERVAÇÃO DESATUALIZADA` e zero barras. Captura inspecionada `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_PICKER_SYNTHETIC.png`, SHA-256 `a490bba3d4a2c8a812c67cb20a9974c2a2540b6d081573036cfb1a0d88c6e173`. O teste não representa SHA publicado, integração de seletor com diálogo ou provedor real.
- `make web-verify` na cópia isolada após essa alteração: 10/10 PASS, 192 arquivos/1186 testes; relatório `DEV/validation/FRONTEND_LATEST.md` com ressalva de snapshot sem Git e sem afirmar sincronização do checkout original. `check:styles` não integra esse gate. 05 continua aberta até revisão e comparação transversal integral.

## Usage Manager 11/16 — reproduções de revisão (2026-12-19)

- `go test -race -count=1 -v ./internal/control/handoff ./internal/nexus -run '^TestContinuityHandoffFailsClosedOnAuthoritativeReadError$|^TestContinuityValidateTargetRejectsAliasBlockInInventory$|^TestQuotaContinuityEvidenceRejectsReloginIdentityMismatch$'`: exit 1, três testes falharam pelos motivos de segurança esperados. Registro corrompido passou pela revalidação e só abortou no gate de processo vivo; alias recém-esgotado foi ignorado; quota da identidade B confirmou continuidade de sessão A. Processo de teste descartável permaneceu vivo; correções em andamento.
- `go test -race -count=1 -v` nos testes de regressão de 16 em profilepolicy/profile/launcher/zcode: exit 1. Reproduzidos ativação durante STOPPING, rename com runtime/reserva ativa, geração recriada com runtime anterior, reserva ausente em sandbox, seis estados JSON estruturalmente inválidos aceitos, falha de reconciliação automática, EPERM interpretado como morte e provider filho vivo não protegido após queda do pai. `TestMonitoringDirectExecutionCrashKeepsBlockWhileOpaqueChildPossible` executado separadamente também falhou: a reserva foi descartada sem prova de ausência de descendentes. Testes usam apenas diretórios e processos descartáveis; solução em andamento.

## Usage Manager 03 — revalidação da matriz após badge e TTL (2026-12-19 14:36 UTC)

- HEAD `dd2b591053e85891917fabc913f28ddd7b262667`, árvore local não commitada. `go test -json -count=1 ./internal/tui ./internal/core/quota`: exit 0, 119/68 eventos PASS incluindo subtestes. `./node_modules/.bin/vitest run src/features/usage/managerAccountsModel.test.ts src/features/usage/usageModel.test.ts` em `web/`: exit 0, 2 arquivos/37 testes. Matriz foi atualizada com card 0%/80% indisponível, janela de 90 min e geração comprovada; itens pendentes continuam vinculados a tarefas próprias.
- SHA-256 `tui/usage_table.go` `b013f965328b9f3fdc6dc04def8646c333ee6468c779982c241a16f49ea4791d`; `usageModel.ts` `f049efefa4585dd64ec0737dec022f3eb6aa7da6c77320718a96851e1e19db3a`; `usageModel.test.ts` `851754798b6a241e1db2da4dc018704b2ac3beca7b0e38e4c8fe80e5779414bb`; matriz `a5a8fc3b768e7ef0c778e2f15c25b70553e0e84e957b3b1a1a97430b3cb4d53f`. Alterações futuras em 07/16 exigem revalidar o que for afetado.

## Usage Manager 05 — expiração de observação na Web

- `usageModel.test.ts` reproduziu falha para CACHED de uma hora: `projectUsageWindow` devolvia `measured/80%` apesar de a evidência ter vencido; exit 1, 1 falha em 26 testes. A projeção agora recebe `fetched_at`, distingue ausente, expirada e limitação explícita, e o card deixa de renderizar barra ou badge de capacidade para observação antiga; repetição passou 26 testes. CLI real, sem TTY, foi exercitada com cache sintético de seis minutos e mostrou `~80%` e `ESTIMADA`, sem barra.
- W após essa correção: 21 arquivos/143 testes PASS, TypeScript, ESLint, Stylelint e Prettier PASS. `make web-verify` na cópia isolada: 10/10 PASS, relatório atualizado em `DEV/validation/FRONTEND_LATEST.md`, sem afirmar SHA publicado ou bundle sincronizado na árvore original. As capturas anteriores foram substituídas como evidência atual pelas capturas de TTL registradas abaixo; os arquivos antigos foram preservados.
- A mesma CLI compilada antes das mudanças de admissão foi exercitada em PTY de 120×30 com perfil e cache Codex sintéticos de seis minutos: saída observada `~80% · ?`, `ESTIMADA` e `6m ago`, sem barra; `q` encerrou com exit 0. Prova é do binário isolado usado, não da árvore após a tarefa 16 nem de provedor real.
- Chromium headless com servidor/API reais em cópia isolada após a correção de TTL: mesma conta sintética mostrou 90 min/75% e grupo 5h 0% + semanal 80% indisponível; após envelhecer apenas a fixture para seis minutos e recarregar, mostrou `OBSERVAÇÃO DESATUALIZADA`, `Leitura expirada` e zero elementos `progressbar`. Capturas inspecionadas: `USAGE_MANAGER_05_TTL_DESKTOP.png` SHA-256 `6985b644d2b848af0fe7405807497023fbabcecf0afed9030efc98627d75601d`, `USAGE_MANAGER_05_TTL_MOBILE.png` `dee0bb4b8b09810f69fd659729bda2efe7d21e3cea153b8fcf29498da572c743`, `USAGE_MANAGER_05_TTL_STALE.png` `4b5c62aba92f084ed8474bb4f8d1e1d607c13d8ed25d42060fc6da95186873d6`, em `DEV/validation/current/revisao-geral/`. Não é evidência de SHA publicado ou de provedor real.

## Usage Manager 16 — revisão independente encontrou bloqueios

Gate focado após implementação inicial passou com race nos pacotes profilepolicy, fallback, launcher e profile, incluindo os dois sentidos multiprocesso; isso não satisfaz o aceite. Revisão independente encontrou dez falhas acionáveis: reconciliação não acionada em produção; STOPPING não bloqueia; rename com runtime ativo perde associação; crash entre mover reservas e renomear deixa nome antigo desprotegido; recriação após handoff ignora runtime de geração antiga; sandbox direto não reserva; `null`/`{}` e registros estruturalmente inválidos são aceitos como estado vazio; EPERM é interpretado como morte; tokens lógicos do host não são identidade real de nascimento; e execução direta não registra filho que pode sobreviver ao pai. Correções e reproduções RED em andamento; 16 continua EM_CURSO e 04/06/15 foram reabertas. Não alegar segurança até reproduzir e corrigir cada caso.

## Usage Manager 11 — integração inicial ainda incorreta

Primeiro gate não compilou por import, tipo de origem e conversão de enum; correções mecânicas aplicadas. Na repetição registry e handoff passaram, mas Nexus falhou em `TestQuotaContinuityEvidenceConfirmedReadsPersistedSnapshot`: fixture sem escopo verificável não comprova quota persistida. Revisão independente encontrou quatro falhas: revalidação ignora outros aliases do destino, `Registry.Get` pode devolver cache após erro de leitura, evidência de exaustão não compara identidade da sessão e rate-limit de alias não sobrevive ao desaparecimento do perfil entre saltos. Correções/reproduções solicitadas; 11, 08 e 09 permanecem abertas.

## Usage Manager 05 — navegador e descoberta, parcial (2026-12-19)

- Chromium headless descartável, servidor Nexus e perfis sintéticos em `/tmp`, binário e bundle construídos na cópia `/tmp/usage-e2e-src-yw5zpmg3`: API autenticada devolveu `CACHED/OFFICIAL_API`, janela de 90 min/75% em grupo independente e 5h 0% + semanal 80% no outro. Card real mostrou `Limite de 90 minutos`, `75%`, grupo `DISPONÍVEL` para a janela independente e `INDISPONÍVEL` para 0%/80%. Capturas inspecionadas: `DEV/validation/current/revisao-geral/USAGE_MANAGER_05_DESKTOP.png` SHA-256 `6985b644d2b848af0fe7405807497023fbabcecf0afed9030efc98627d75601d`; `.../USAGE_MANAGER_05_MOBILE.png` `dee0bb4b8b09810f69fd659729bda2efe7d21e3cea153b8fcf29498da572c743`. A amostra Pro é sintética, não prova quota real nem SHA publicado. Primeira tentativa revelou fixture de conta incompatível e rota incorreta; corrigidas apenas na fixture antes do PASS.
- Catálogo e tour compartilhados agora incluem `usage-observed-windows` com alvo da lista e textos PT-BR/EN/ES. W integral na raiz: Vitest 21 arquivos/142 testes PASS; typecheck, ESLint, Stylelint e Prettier exit 0. `make web-verify` na cópia após sincronizar Web: 10/10 PASS, relatório `DEV/validation/FRONTEND_LATEST.md` publicado com ressalva da cópia sem Git. Gate não valida SHA publicado, nem inclui `check:styles` independente.
- Evidência é de card Web e API de uma amostra; falta comparação completa da matriz compartilhada também em CLI, TUI e Manager no mesmo instante, além de revisão independente. 05 permanece aberta.

## Usage Manager 16 — corrida de admissão reproduzida, parcial

- `go test -race -count=1 -v ./internal/core/profilepolicy ./internal/core/fallback ./internal/control/launcher ./internal/profile -run 'MonitoringAdmission|Admission'`: exit 1. Com os caminhos atuais, ativação de monitoramento retornou sucesso durante sessão ativa e durante execução direta; em subprocessos reais, ativação venceu durante janela de lançamento reservado. Teste da ordem inversa passou. Essas falhas são reprodução comportamental.
- As demais falhas exibiram `monitoring admission: implementation pending` de stub transitório criado para compilar a futura API de teste; não são prova independente da corrida. O stub deve ser removido pela implementação definitiva antes de qualquer aceite. Casos de processo vivo/morto, identidade além de PID, estado corrompido e renomeação ainda precisam passar sem o stub.

## Usage Manager 10 — distribuição, evidência parcial (2026-12-19 13:10 UTC)

- `TestBalancedAllExhaustedReportsNextReset` reproduziu exit 1: com duas contas sintéticas em 0%, o seletor dizia `no candidate profiles configured` e ocultava o próximo reset conhecido. O caminho sem seleção agora preserva avaliações e informa o primeiro reset futuro medido de janela zerada; teste direcionado com race passou. `TestBalancedStaleLeaderIsRefreshedNotSelected` e `TestBalancedSelectionPrefersMostAvailableAccount` também passaram: 85% antigo não supera 10% atual e solicita refresh; 85% atual vence 10%.
- `go test -race -json -count=3 ./internal/core/scheduler -run 'Balanced|Rotation'`: exit 0, 81 eventos de teste PASS incluindo subtestes. Em cada repetição, duas rodadas de 30 processos reais iniciados por barreira, com reabertura entre processos e cursor persistido, produziram `a:10 b:10 c:10` (seis rodadas). Teste sequencial preexistente exige volta completa antes da repetição. Não foi observada concentração em saldos iguais e frescos; nenhuma reserva de capacidade foi adotada. 10 depende do aceite de 09 e ainda exige revisão independente, hashes e reconciliação do gate após alterações futuras.

## Usage Manager 05 — badge de grupo divergente, parcial

- Comparação da amostra comum revelou que o card Web usava `some` para marcar um grupo disponível: 5h medida em 0% e semanal em 80% apareciam como disponíveis, embora o requisito e a TUI bloqueiem o grupo. O teste anterior afirmava incorretamente `true`. Ajustada a expectativa ao contrato; `./node_modules/.bin/vitest run src/features/usage/usageModel.test.ts` em `web/`: exit 1, 1 falha/25 testes, `expected true to be false`.
- `groupHasCapacity` agora exige que todas as janelas conhecidas sejam válidas e não bloqueadas; ausência, expiração, zero ou limitação explícita não viram badge disponível. O card passa o status da conta. Repetição do mesmo comando: exit 0, 25 testes; navegador real, revisão independente e gate W ainda pendentes. 03 reaberta porque seu mapa de superfícies mudou.

## Usage Manager 11 — disputa de reserva reproduzida, parcial

- `go test -race -count=1 -v ./internal/control/registry ./internal/control/handoff -run '^TestContinuityReleaseRequiresOwnerToken$|^TestContinuityClaimRefusalPreservesOrigin$|^TestManualAndAutomaticHandoffSingleOwner$'`: exit 1; testes de token e recusa no registro passaram, mas o handoff manual ignorou a reserva já tomada pelo monitor e avançou até o gate de preflight. O subteste seguinte sofreu panic por fechamento duplo de canal da fixture, cuja correção foi solicitada; não é evidência de produto. As duas instâncias testadas compartilham o mesmo arquivo, mas estão no mesmo processo; prova multiprocesso real ainda exigida.

## Usage Manager 09 — cooldown e evidência por alias, parcial (2026-12-19)

- Revisão de aceite identificou mais regressões reproduzíveis: exaustão recente em A era sobreposta por saldo positivo antigo de alias nos três caminhos; terceiro alias UNKNOWN apagava a exaustão; hierarquia primária contaminada pelo alias antigo escondia capacidade auxiliar; binding antigo escondia recuperação positiva mais recente. Cada caso falhou antes da correção e passou em `go test -race -count=1 -v ./internal/core/scheduler -run 'Alias|FreshExhaustion'`; revisão independente confirmou as correções então existentes. Geração 06 e outros gates não substituem a validação de 09.
- `TestContinuityCooldownExcludesAllVerifiedAliases` falhou escolhendo alias de conta em cooldown. `TestDiscoveredCooldownAffectsContinuitySelection` falhou porque descoberta real não projetava cooldown persistido; correção carrega o tracker, projeta fim do cooldown e propaga hashes e prazo entre saltos, removendo-os após expiração. Ambos passaram com race; teste de cooldown também passou nos seletores automático e balanced.
- `TestFreshRateLimitBlocksOlderPositiveAlias` e `TestContinuityFreshRateLimitBlocksOlderAlias` falharam antes da correção: rate limit recente era contornado por alias positivo mais antigo. Ambos passaram com race após preservar essa evidência sem inventar percentual; observação positiva posterior pode prevalecer. Essas últimas mudanças exigem revisão independente e repetição dos gates 08, 09 e 15. 15 foi reaberta porque sua descoberta foi alterada.

## Usage Manager 09 — regressões de empate e persistência de cooldown (2026-12-20)

- `TestRepresentativeKeepsBoundPositiveWhenExhaustionTimestampTies` reproduziu a perda do representante positivo vinculado quando a exaustão de outro alias tinha `FetchedAt` igual. A pós-seleção agora deixa exaustão prevalecer apenas se ela for estritamente mais recente; `TestEqualTimestampExhaustionDoesNotOverrideBoundPositiveAlias` cobre também a seleção automática. A regressão preserva o caso oposto já coberto: exaustão estritamente mais recente bloqueia positivo antigo.
- `TestCooldownConcurrentProcessesPreserveRecords` usa dois subprocessos Go iniciados por barreira e trackers carregados antes da escrita; antes do lock, uma gravação era perdida. Após serializar o read-modify-write com lock interprocesso e rename atômico, ambos os escopos permanecem em disco. `TestExistingTrackerRefreshesDurableCooldownForSchedulerAndLineage` confirma que `IsRateLimitedForScope` e `ListActive` leem uma gravação durável feita por outra instância.
- `go test -race -count=1 ./internal/core/cooldown ./internal/core/scheduler`: exit 0 nos dois pacotes. `go test -race -count=1 ./internal/core/cooldown ./internal/core/scheduler ./internal/nexus -run 'Cooldown|Alias|Representative|Continuity'`: exit 0 nos três pacotes; inclui os subprocessos e testes direcionados de continuidade.
- A suspeita anterior de perda de `NeedsRefresh` em `scheduler.go` não se reproduziu e não exigiu alteração: `allEvals` é preservado e o refresh é reaplicado quando a identidade continua representada; `TestAliasUnknownCannotEraseNewerExhaustion` confirma o escopo de refresh nos caminhos automático e balanced. Gate integrado 08/09/15 e revisão independente final ainda pendentes.

## Usage Manager 06 — geração e persistência revalidadas (2026-12-19 11:46 UTC)

- HEAD `dd2b591053e85891917fabc913f28ddd7b262667`, árvore local não commitada. `go test -race -json -count=1 ./internal/profile ./internal/tui ./internal/core/usagegen`: exit 0; 69, 119 e 9 eventos PASS de testes, respectivamente, incluindo subtestes. Coberturas incluem exclusão/recriação, login, rename, escopo estável, lote parcial, respostas antigas, spinner manual, reabertura do cache e concorrência entre processos. Revisão independente não encontrou novo defeito concreto.
- Smoke executou programa temporário contra APIs reais em data/config/HOME descartáveis e provider sintético `agy`, sem processo externo: cria perfil, persiste cota sintética, remove e recria somente perfil descartável, tenta gravação tardia e reabre cache; exit 0, `generation_changed=true late_write_rejected=true reopened_old_cache=false`. Não prova comportamento de binários antigos que não cooperam com o lock nem homologação de SO.
- SHA-256: `profile/profile.go` `1dae6871575728fa115e943c5c864efd5391f56810726c3c9305ed3e26c9a086`; `profile/usage.go` `3d2ed7ea2f4d33a465357cd7cbcfa524fea7ecd9d8adc81ad79374f942094802`; `usagegen/scope.go` `0806639470035ca0f46458bd9b2f61c5329cd57cf551afa4263d3ddb2c2ae467`; locks Unix `5b18b0ded899f225946211f9de148810fd5cc03f5798b4c1d8da0158eaf8b54e`, Windows `954b9cdcd3c4683e96c411b18f7dc3fa84f1f14793ec1e063f1c68fe02325ba2`; `tui/usage_table.go` `b013f965328b9f3fdc6dc04def8646c333ee6468c779982c241a16f49ea4791d`; `tui/usage_generation_test.go` `dad0285ea826f3be502925e958b828f9064dbaa3dee10c8bc1da59eb00465505`.

## Usage Manager 03 — matriz revalidada após TUI (2026-12-19 11:43 UTC)

- HEAD `dd2b591053e85891917fabc913f28ddd7b262667`, alterações locais sem commit. `go test -json -count=1 ./internal/tui ./internal/core/quota`: exit 0; 119 e 68 eventos PASS de teste, incluindo subtestes. `./node_modules/.bin/vitest run src/features/usage/managerAccountsModel.test.ts src/features/usage/usageModel.test.ts` em `web/`: exit 0, 2 arquivos e 36 testes. TUI Go e modelos Web usam a amostra sintética compartilhada; a matriz mantém lacunas associadas às tarefas donas e não é prova de paridade ponta a ponta.
- SHA-256: fixture `68490d64af82a0bab80bba178aea4bcf50972f478efe20c81a2f0a0701ea7989`; `usage_table.go` `b013f965328b9f3fdc6dc04def8646c333ee6468c779982c241a16f49ea4791d`; `usage_table_view.go` `46ce3093d2c0edbd6b681b1b800c19b78c362ca155d4babd2905b780817dc038`; `usage_table_test.go` `f6949078762072072779f8c2858804be336034251e27634ff47bdf98607a4f18`; testes Web `f83d1b13b7c76de5a89d715d909542f0d7372257afcc5885202c4385e85754aa` e `5578ba60cacb77c0edb59c49977ef413f4aaef572090682bf793acbd5e4f19a2`; matriz `fd0034af0d96799b5aa5c28de3516a963d5ceb70a4470becc57ddfc712082e58`.

## Usage Manager 05 — CLI/TUI, evidência parcial (2026-12-19)

- Revisão independente identificou dois defeitos adicionais. `go test -count=1 -v ./internal/tui -run '^TestPrintUsageTableNonTTYOutputIsClean$|^TestSetAccountRowsGrowsWindowColumnsWithoutPanic$'`: exit 1, dois testes efetivos; saída não TTY continha formatos literais e `%!(EXTRA...)`, refresh de zero janelas para 90 min causava panic de índice. Corrigidos construção do formato e atualização conjunta de colunas/linhas. Repetição com `-race` mais cenários de janelas/validade: exit 0, 5 testes principais e 3 subtestes; revisão estática independente não encontrou regressão adicional.
- `go build -o /tmp/usage-cli-smoke-ipilrdud/nexus ./cmd/nexus`: exit 0. Execução real `nexus usage` sem TTY em HOME, data/config/state e real-home temporários, PATH `/usr/bin:/bin`: exit 0, cabeçalho e estado sem perfis exibidos, sem artefato `%!`. Execução da mesma CLI em pseudoterminal temporário, tecla `q`: exit 0; tela Accounts exibida. Não houve uso de conta ou provedor real; o smoke sem perfis não prova janelas 90 min end-to-end.
- Seguem pendentes comparação integral do JSON compartilhado em CLI/TUI/card/Manager/elegibilidade, gate integral W atualizado e revisão dos produtos associados; 05 não aceita.

## Usage Manager 08 — revalidação após 09 (2026-12-19 11:28 UTC)

- HEAD `dd2b591053e85891917fabc913f28ddd7b262667`, árvore local não commitada. `go test -race -json -count=1 ./internal/core/quota ./internal/core/scheduler ./internal/nexus -run 'Eligibility|Balanced|Continuity|Fallback'`: exit 0; 19, 24 e 34 eventos de teste aprovados, respectivamente (incluem subtestes). Gate estendido `go test -race -count=1 ./internal/core/quota ./internal/core/scheduler ./internal/nexus ./internal/app -run 'Eligibility|Balanced|Continuity|Fallback|Alias|Rotation'`: exit 0, quatro pacotes.
- SHA-256: quota/eligibility.go `eb1bcf2ba5f82c00402e837f598a56efa75961692225994b247e0b5940bced56`; scheduler/scheduler.go `f18ee326a9ccf048c4345f53b73103ed79327195c4e3124c8d9bf8c9beb8024a`; scheduler/rotation.go `0f64cd3bde37296195dd77ceff0566f70612cd5f228bf070a84ae02c4af20f99`; scheduler/aliases.go `216263c18c6a5f4110f78e8bfded051e3042b2741a21e032df84082eb3f96bee`; nexus/continuity_controller.go `7cfbaf113706f9d1a1ec68a53b06871182baf3309679a4f2c6a593d1bdf4ab30`; app/busy_failover.go `4601d5cb747ab66e7afc2aecde27e624c9c54c2e9a812f339dc75201031c1f2f`.

## Usage Manager 09 — aliases, parcial

- `go test -count=1 -v ./internal/core/scheduler -run '^TestRotationCountsVerifiedAccountOnce$'`: exit 1; seleção balanced em quatro chamadas distribuiu identidades `[A A B A]` e exclusão de perfil não propagou ao alias em automático nem balanced. Após agrupar escopos verificados e expandir exclusões, regressão passou com race.
- `go test -count=1 -v ./internal/nexus -run '^TestContinuityExcludesPreviouslyAttemptedAliases$'`: exit 1; após salto, alias de identidade já tentada foi escolhido. Continuidade agora propaga hash do escopo verificado entre saltos e resolve nomes legados contra contas atuais, sem inferir identidade por email. Repetição com race passou, inclusive quando perfil original desaparece.
- `go test -race -count=1 -v ./internal/core/scheduler ./internal/nexus -run '^TestRotationCountsVerifiedAccountOnce$|^TestAliasRepresentativePrefersEligibleAndFresh$|^TestUnverifiedSameEmailDoesNotMergeProfiles$|^TestContinuityExcludesPreviouslyAttemptedAliases$'`: exit 0, 4 testes principais e 3 subtestes. Falta gate integrado, auditoria de representatividade/preferências e revisão independente. 08 reaberta pela alteração dos seletores.
- Revisão independente encontrou três regressões em 09: perda de `NeedsRefresh` diante de alias desabilitado, repetição da identidade quando troca o representante e binding abaixo do piso prevalecendo no agrupamento. `go test -count=1 -v ./internal/core/scheduler -run '^TestAliasRefreshPreferredOverDisabledRepresentative$|^TestAliasRotationKeepsIdentityWhenRepresentativeChanges$|^TestAliasIgnoredBindingDoesNotOverrideFreshRepresentative$'`: os três falharam antes das correções. Mesmo comando com `-race` após correção: três passaram. Cursor agora persiste também o escopo sob lock, para traduzir identidade ao representante atual; falta revisão final e gate integrado.

## Usage Manager 08 — elegibilidade comum (2026-12-19 11:10 UTC)

- HEAD `dd2b591053e85891917fabc913f28ddd7b262667`, árvore modificada. SHA-256 `quota/eligibility.go` `eb1bcf2ba5f82c00402e837f598a56efa75961692225994b247e0b5940bced56`; `quota/model_requirement.go` `d697e8141b84be58f9ed0f23f7bd00e4c1a65d309af6576c86a1281994dd4907`; `scheduler.go` `11300ba929678c7b0d42f87ec62ff0730c7ee78eecb9c1aaa5c5985c107a113f`; `rotation.go` `bf401e6a7e9adf40f61ec6e1240e2c082c8e81fac8a3e9c353e37b6d96cefcc3`; `fallback.go` `457b2f4d607930846cd346a5b01c919c276b746b66084a92935d4949048be7e8`; `continuity_controller.go` `e0be7684e26b6bb8f6586c6e273f3392f51589cba7b7c474b26fa01f7188d169`.
- `go test -race -count=1 ./internal/core/quota ./internal/core/scheduler ./internal/nexus -run 'Eligibility|Balanced|Continuity|Fallback'`: exit 0 nos três pacotes. Repetição `-json` sem race: 19/23/33 eventos PASS incluindo subtestes. `go test -race -count=1 ./internal/app ./internal/core/fallback -run 'RequestedModel|Fallback'`: exit 0. Testes específicos cobrem Codex semanal 80%, esgotamento, política AGY 5h, modelo Gemini/Claude, ranking por grupo, stale e reset pendente; seleção explícita segue caminho separado.
- Revisão independente confirmou correções de grupo, binding, TargetModel e NeedsRefresh; diferenças intencionais de ordenação estão documentadas em `docs/architecture/resource-routing.md`. Sem teste com provider real; 14 permanece pendente. Alterações futuras de 09/11/16 exigem revalidar os caminhos afetados.

## Usage Manager 15 — política nas entradas (2026-12-19 11:06 UTC)

- HEAD `dd2b591053e85891917fabc913f28ddd7b262667`, árvore modificada. SHA-256 `profilepolicy/monitoring.go` `6c1e6b6e30b39119337b5ddfc363217ba52dfd9fe9f0dca53e090409aafa0ca3`; `launcher.go` `19463a9620bd26cd26cbfb5972a750e597f25d679479c960951259ad67724409`; `sandbox_run.go` `5768ea4e7f5387bd0860610191dfa04a5d4107779cba84cb1ed6382fcaac7387`; `resource_discovery.go` `c7954ef4459be399e548b01085ec10e6ec8d8a77f2cf3ede02edd64feab28bbf`; `eligibility_bridge.go` `4dc89e75f21d7a79f101ddb2a36f13f2bfdae38340c286f613e71991f94a7d93`; `config.go` `cd8730502d41b5fb83d79b97f6e9c55524cb3cfd1827cd2c67deebb4afbc2988`.
- `go test -race -json -count=1 ./internal/core/profilepolicy ./internal/core/fallback ./internal/control/driver ./internal/control/launcher ./internal/app ./internal/nexus -run 'Monitoring|ExecutionPolicy'`: exit 0; 8/4/5/9/5/12 eventos de testes aprovados incluindo subtestes. `TestHandoffRechecksMonitoringBeforeStoppingSource` passou nos dois modos; `TestMonitoringExecutionProcessCounter` observou zero subprocessos com marcador normal/symlink e um após desativação; `TestMonitoringProfileCanRefreshUsage` leu quota sintética. Testes HTTP 409 e SafeApply preservando origem passaram. Revisão independente final não encontrou outro bypass determinístico nesse escopo.
- O marcador é por perfil; aliases permanecem independentes. A corrida entre ativação e lançamento **não está resolvida por este aceite**: tarefa 16 e exposição de controle 17 permanecem bloqueadas até proteção interprocesso e revalidação próprias.

## Usage Manager 15 — matriz ampliada, parcial

- Revisão independente final não encontrou novo bypass determinístico após separar `MonitoringOnly` da disponibilidade; não cobre corrida da tarefa 16. `go test -race -json -count=1 ./internal/core/profilepolicy ./internal/core/fallback ./internal/control/driver ./internal/control/launcher ./internal/nexus -run 'Monitoring|ExecutionPolicy'`: exit 0, 8/4/5/9/12 eventos PASS respectivamente, incluindo subtestes. Pacote `internal/app` do gate previsto aguarda TUI 05 compilável.
- `TestExplicitSelectionGateIsIndependentOfAvailability` passou com race após correção, incluindo reservado UNKNOWN/UNSUPPORTED/medido e não reservado explícito/automático; primeiro build da repetição falhou por import `testing` ausente, corrigido. Testes HTTP e de seleção também passaram.

## Usage Manager 15 — exclusão de seleção monitorada, parcial

- `go test -race -count=1 -v ./internal/nexus ./internal/control/web -run '^TestMonitoringOnlyProfileStaysVisibleButNeverSelected$|^TestMonitoringOnlyAllocationKeepsAllowedAlternative$|^TestSafeApplyRefusesMonitoringOnlyProfileAndPreservesOrigin$|^TestMonitoringReservedFailsClosedOnUnreadablePolicy$|^TestAgentConfigApplyRefusesMonitoringOnlyProfile$'`: exit 0, 5 testes. Marcador preexistente mantém conta visível para quota, impede seleção e aplicação, preserva origem e permite alternativa; HTTP retorna 409. A primeira repetição falhou porque fixture não vinculava cache ao AccountScope e, corretamente, aparecia ESTIMATED; corrigido seed sintético e repetido. Revisão independente final e gate integral 15 pendentes.
- Revisão final apontou que seleção explícita pode transformar quota opaca de perfil reservado em disponível. O primeiro teste proposto `go test -count=1 -v ./internal/nexus -run '^TestExplicitSelectionNeverRecommendsReservedProfile$'` passou antes de qualquer correção; portanto não reproduziu o caso. Responsável ajusta o cenário para atingir exatamente UNKNOWN/UNSUPPORTED sem janelas.
- `go test -count=1 -v ./internal/nexus -run '^TestExplicitSelectionGateIsIndependentOfAvailability$'`: exit 1, 1 teste e 2 subtestes. Com conta Claude sintética e quota UNKNOWN/UNSUPPORTED, perfil reservado foi marcado elegível no caminho explícito. A fixture anterior Codex mascarava o defeito pelo gate de janela unknown; correção independente da disponibilidade em implementação.

## Usage Manager 05/06 — TUI após revisão

- `go test -count=1 -v ./internal/tui -run '^TestUsageObservedWindowsAcrossWidths$'`: exit 1, 1 teste com 3 subtestes; janela medida de 90 minutos/75% ausente nas larguras 60, 90 e 140, tabela mostra colunas fixas 5h/semana. Correção de 05 ainda pendente.
- `go test -race -count=1 -v ./internal/tui -run '^TestUsageManualRefreshSurvivesPoll|^TestProfileReadGeneration|^TestUsageReLoginInFlight|^TestUsageRejectedLoadKeepsAccountMetadata$|^TestUsageAcceptedLoadAppliesRowsAndMetadataTogether$|^TestUsagePartialLoadKeepsRejectedMetadata$|^TestUsageRecreatedProfile|^TestUsageLateResponse|^TestUsageBatch|^TestUsageAcceptsNewIdentity'`: exit 0, 14 testes principais e 3 subtestes. Não é o gate integral `./internal/profile ./internal/tui`, bloqueado pela regressão vermelha de 05; revisão adicional em curso.

## Usage Manager 15 — integração da revisão, parcial

- `go test -race -count=1 -v ./internal/nexus ./internal/control/web -run '^TestMonitoringOnlyProfileStaysVisibleButNeverSelected$|^TestMonitoringOnlyAllocationKeepsAllowedAlternative$|^TestSafeApplyRefusesMonitoringOnlyProfileAndPreservesOrigin$|^TestMonitoringReservedFailsClosedOnUnreadablePolicy$|^TestAgentConfigApplyRefusesMonitoringOnlyProfile$'`: exit 1. Quatro testes passaram: alocação, SafeApply sem parar origem, política ilegível e HTTP 409. `TestMonitoringOnlyProfileStaysVisibleButNeverSelected` falhou porque a alternativa sintética tinha quota `ESTIMATED`/inelegível; causa da fixture ainda sob investigação. Não se declara paridade ou aceite.

## Usage Manager 06 — criação com geração corrompida

- `go test -count=1 -v ./internal/profile -run '^TestProfileCreationRejectsCorruptGeneration$'`: exit 1, criação e recuperação aceitavam `account-scope.json` inválido e registravam perfil sem geração. Corrigido para falhar antes de gravar `profile.json`, preservar o registro inválido e propagar erro de leitura/registro vazio em `usagegen.ScopeWithin`.
- `go test -race -count=1 ./internal/core/usagegen ./internal/profile`: exit 0 nos dois pacotes; perfil corrompido não é registrado. Tarefas 04 e 19 reabertas para revalidar os caminhos dependentes após essa alteração; 06 ainda depende das correções TUI em andamento.
- Revalidação 04 após a alteração: `go test -race -count=1 ./internal/core/provider/adapters/codex ./internal/core/quota ./internal/profile`: exit 0 nos três pacotes. SHA-256 `profile/profile.go` `1dae6871575728fa115e943c5c864efd5391f56810726c3c9305ed3e26c9a086`, `usagegen/scope.go` `0806639470035ca0f46458bd9b2f61c5329cd57cf551afa4263d3ddb2c2ae467`, `profile/usage.go` `3d2ed7ea2f4d33a465357cd7cbcfa524fea7ecd9d8adc81ad79374f942094802`, `quota/model_requirement.go` `d697e8141b84be58f9ed0f23f7bd00e4c1a65d309af6576c86a1281994dd4907`; evidências Codex sintéticas anteriores permanecem válidas.

## Usage Manager 06/15 — revisão independente, pendente

- Revisão de 06 identificou três corridas TUI: polling pode tornar spinner manual permanente; comparação de geração omite `IdentityVersion`; carga antiga atualiza metadados mesmo quando rejeita linhas. Fase vermelha confirmou spinner e metadados; teste de IdentityVersion passou porque a correção entrou antes da execução. Correções em implementação.
- Revisão de 15 identificou dois bypasses determinísticos com marcador preexistente: validação/aplicação de configuração pode persistir perfil monitorado ou parar origem antes da rejeição; seleção de continuidade pode preferir perfil monitorado e ignorar alternativa elegível. Não confundir com corrida de admissão da tarefa 16. Correções e testes em implementação.
- `go test -count=1 -v ./internal/nexus ./internal/control/web -run '^TestMonitoringOnlyProfileStaysVisibleButNeverSelected$|^TestMonitoringOnlyAllocationKeepsAllowedAlternative$|^TestSafeApplyRefusesMonitoringOnlyProfileAndPreservesOrigin$|^TestMonitoringReservedFailsClosedOnUnreadablePolicy$|^TestAgentConfigApplyRefusesMonitoringOnlyProfile$'`: exit 1. O teste HTTP reproduziu 200 indevido e persistência, quando deveria recusar com 409. Testes Nexus novos não compilaram por uso de retorno inexistente em `drivers.Register` e helper ainda indefinido; responsável corrigindo.
- 05: adicionada regressão `internal/tui/usage_observed_window_test.go` para janela de 90 minutos em larguras 60/90/140. Inicialmente o nome terminava em `_windows_test.go`, portanto Go não selecionou o teste em Linux; renomeado e ainda não executado enquanto 06 edita TUI. Tabela atual usa colunas fixas 5h/semana; não aceitar paridade até reproduzir e corrigir.

## Usage Manager 08 — correção de grupo e revisão, parcial

- Regressão `TestContinuityAndLaunchEligibilityParityForModel` inicialmente falhou: automático/balanced selecionavam Gemini esgotado por capacidade Claude, enquanto continuidade recusava. Requisito de modelo foi propagado à seleção de lançamento/fallback e compartilhado com continuidade; `TestLaunchRespectsRequestedModelQuota`, `TestFallbackRespectsRequestedModelQuota` e paridade passaram com race, incluindo Claude disponível e Gemini esgotado.
- Revisão independente encontrou ranking pela família errada e perda de refresh em quota antiga. `TestModelRankingUsesRequestedGroup` falhou em ambos seletores; `TestBalancedModelSelectionRefreshesStaleExhaustion` falhou; `TestModelEligibilityPreservesNeedsRefreshForMissingGroup` falhou em ambos. Corrigidos score/binding no grupo solicitado, `TargetModel` do SDK e preservação de `NeedsRefresh`; os três testes passaram com race.
- Gate `go test -race -count=1 ./internal/core/quota ./internal/core/scheduler ./internal/core/fallback ./internal/app ./internal/nexus -run 'Eligibility|Balanced|Continuity|Fallback|RequestedModel|ModelRanking'`: exit 0 nos cinco pacotes. Uma tentativa intermediária falhou em 3 testes AGY por perder motivo próprio de janela 5h; preservada regra sem requisito de modelo e gate repetido com sucesso. Nova revisão independente pendente; 08 segue EM_CURSO.
- Revisão adicional encontrou `NeedsResetReprobe` perdido em quota ainda dentro do TTL, mas com janela semanal já expirada. `TestModelSelectionRefreshesRolledOverWindow` falhou em automático e balanced; após preservar o sinal antes da rejeição, passou nos dois com race. Revisor independente confirmou correção dos três achados no escopo relido; gate e hashes finais ainda precisam ser repetidos após a integração concorrente da tarefa 15.

## Usage Manager 19 — vínculo financeiro no navegador (2026-12-19 06:52 UTC)

- HEAD `dd2b591053e85891917fabc913f28ddd7b262667`, árvore modificada. SHA-256: E2E `f932ff7443f17a173495648215afc0db3d9c286b55cef9cbdc070562d6b4433b`; componente `5308157f837892a1575273f03c82ba300a74d857818bf0184e96070651ba09ca`; testes store `39368d2b8d71b774d8225bd31fa87a1ac67d44b7dece96261516991345284134`; testes HTTP `93320e78b87ce37666f80a1cfdab77a977cdfdc37dcefd0cf488cbaacc530f02`.
- `node web/scripts/e2e-manager-reports.mjs`: exit 0, 1 cenário integrado no Chromium descartável e servidor real em cópia isolada. API autenticada, quatro identidades Codex sintéticas verificadas, banco temporário, criação/edição/arquivo/reativação/vínculo, concorrência, conflito de preço/revisão, falha entre gravações, conta offline, recarga, histórico e CSV. Total USD 12 → 0 → 12 → 12, nunca 24; sem telemetria fabricada. A primeira tentativa falhou por seletor de rótulo de renovação; corrigidos nomes acessíveis e repetido. Captura móvel inspecionada `DEV/validation/current/revisao-geral/USAGE_MANAGER_19_MOBILE.png`, SHA-256 `e1a7c05c3e596a115c699faca696c34eb0b02e0ec83029377bfd745d12a11d58`.
- Store e HTTP com race passaram conforme registro parcial abaixo; HTTP repetido após formatação, exit 0. `make web-verify` na cópia: exit 0, 10/10; Vitest integral repetido na cópia: 191 arquivos/1183 testes PASS. A primeira cópia omitia `docs/design/nex/identity-lock.json` e falhou um teste; incluído somente esse fixture e repetido. Relatório publicado em `DEV/validation/FRONTEND_LATEST.md` identifica a cópia sem metadados Git. Não é evidência de SHA publicado nem homologação visual final.

## Usage Manager 08 — divergência de modelo reproduzida

- Após atualizar fixtures, `go test -count=1 ./internal/core/scheduler ./internal/nexus`: exit 0. Um teste adicional `TestContinuityAndLaunchEligibilityParityForModel` reproduziu falha real: AGY com Gemini 0% e Claude 80%, sessão exigindo Gemini, resultou em automático=true, balanced=true e continuidade=false (`go test -count=1 -v ./internal/nexus -run '^TestContinuityAndLaunchEligibilityParityForModel$'`, exit 1).
- Causa: `SelectBestProfile` e `SelectNextBalancedProfile` não recebem modelo exigido; continuidade já recebe `RuntimeSession.Model`. É necessário propagar explicitamente o requisito aos seletores e às entradas de lançamento, sem rejeitar o grupo auxiliar quando o modelo correspondente for solicitado. Teste permanece vermelho; não aceitar 08.

## Usage Manager 06/19 — revisão e navegador, parcial

- Revisão de 06 reproduziu `TestReadGenerationFailsClosedWhenLockUnavailable`: exit 1, leitura prosseguia sem lock quando o arquivo de lock era indisponível. Corrigido fail-closed, inclusive erro de leitura de `profile.json`. `go test -race -count=1 ./internal/core/provider/adapters/codex ./internal/core/quota ./internal/profile ./internal/tui ./internal/core/usagegen`: exit 0 nos cinco pacotes após a correção. O lock é consultivo e processos antigos não cooperantes exigem avaliação; não afirmar cobertura integral até revisão dos caminhos e persistência.
- `node web/scripts/e2e-manager-reports.mjs` em cópia descartável `/tmp/usage-e2e-src-yw5zpmg3`: build Web e binário concluídos na cópia, servidor e Chromium isolados iniciaram; exit 1 por timeout do seletor de renovação na linha 226. Não foi executado contra os dados, binário ou navegador do usuário. Responsável 19 investigando; vínculo no navegador ainda não comprovado.

## Usage Manager 03/04 — revalidação após geração (2026-12-19 04:48 UTC)

- HEAD `dd2b591053e85891917fabc913f28ddd7b262667`; SHA-256 `profile/usage.go` `3d2ed7ea2f4d33a465357cd7cbcfa524fea7ecd9d8adc81ad79374f942094802`, `quota/quota.go` `9661fd4e5dc8a5869d8fb538cc8cbcec207fd0c3dca4e50d65a5cf2f7eeeef93`, `usagegen/scope.go` `489f5e362c474a1120e1d9999d7178f7b43f74d4e7efc09a92372955fa219af7`, `tui/usage_table.go` `e5cb68c2cde8313c2594d8b4aa82c70d6fc1952c45b7226f3db6b7c41e573ce4`; hashes dos dois arquivos Codex permanecem iguais ao registro anterior.
- `go test -race -count=1 ./internal/core/provider/adapters/codex ./internal/core/quota ./internal/profile ./internal/tui`: exit 0 em HOME isolado com `NEXUS_REAL_HOME` removido. Repetição `-json` sem race: exit 0, 89/68/66/96 eventos PASS de teste incluindo subtestes. Cenários e matriz de 03 permanecem os do registro anterior; Vitest de modelos passou 36 testes e W passou 142. A revalidação não implica prova real de provider nem aceite de 05 ou 06.
- Verificação estendida `go test -race -count=1 ./internal/core/usagegen ./internal/profile ./internal/tui ./internal/core/quota ./internal/core/provider/adapters/agy`: quatro primeiros pacotes passaram; AGY falhou em fixture de importação pois `NEXUS_REAL_HOME` herdado sobrepunha `AI_REAL_HOME` temporário. AGY repetido com `NEXUS_REAL_HOME` removido e HOME isolado: exit 0. Integração e auditoria de 06 continuam abertas.

## Usage Manager 15 — execução normal sem sandbox

- `go test -count=1 -v ./internal/control/launcher -run '^TestMonitoringUnmarkedSandboxNoneRunsWorker$'`: exit 1, panic em `RunSandboxedProvider` por dereferenciar `spec == nil`, contrato do modo sem sandbox. Corrigida execução do binário e argumentos retornados pelo builder.
- `go test -race -count=1 -v ./internal/control/launcher -run '^TestMonitoring(ExecutionProcessCounter|UnmarkedSandboxNoneRunsWorker)$'`: exit 0, 2 testes; subprocesso real bloqueado por marcador e processo sem sandbox executado após liberação. Ainda não prova política completa ou exclusão de corrida entre processos.

## Usage Manager 19 — armazenamento e API, parcial

- `go test -race -count=1 -v ./internal/nexus/store -run Manual`: exit 0, 8 testes principais e 2 subtestes; inclui backup 28, concorrência de edição/vínculo e falhas injetadas entre escritas. A primeira execução falhou na reativação porque o teste descartava a revisão retornada pelo arquivamento; corrigida a fixture e repetido.
- `go test -race -count=1 -v ./internal/control/web -run 'ManagerSubscriptions|ManagerSubscription'`: exit 0, 5 testes principais e 5 subtestes; API autenticada exercita conflito, vínculo, concorrência, rollback e conta offline sintética. Ainda falta executar navegador, CSV e recarga no servidor real descartável; 19 continua EM_CURSO. Nenhum provider ou credencial real usado.

## Usage Manager 05/06 — integração parcial

- W em `web/` após corrigir tipos e formatação: Vitest exit 0, 21 arquivos/142 testes; `npm run typecheck`, `npm run lint`, `npm run lint:styles` e `npm run format:check` exit 0. A primeira execução teve 2 testes com relógio da fixture incorreto, três erros de tipo `unknown` e quatro arquivos fora do padrão Prettier; corrigidos e repetidos. Ainda faltam paridade Go, navegador real e gate Web atualizado após edição 19. 05 não está aceita.
- `go test -race -count=1 ./internal/profile ./internal/tui`: exit 1; regressão 06 de login descartou escrita atual e teste de spinner entrou em panic por mapa nil. Responsável notificado. Além disso a solução proposta usa lock apenas intraprocesso e existem pontos diretos de gravação no BatchFetch/AGY; o requisito de persistência concorrente ainda não está demonstrado. 06 e 03 seguem abertas.
- Repetição focada de regressões de seleção em scheduler e Nexus após corrigir fixtures medidas: exit 0 nos dois pacotes com race; a suíte integral ainda não foi repetida, e a paridade de modelo nos três caminhos continua pendente em 08.

## Usage Manager 15 — prova de processo e quota, pendente

- Foram adicionados teste com subprocesso descartável que contabiliza inícios e teste de leitura de rollout Codex sintético com marcador ativo. `go test -race -count=1 -v ./internal/control/launcher ./internal/profile -run '^TestMonitoring(ExecutionProcessCounter|ProfileCanRefreshUsage)$'`: exit 1 na compilação, porque a edição simultânea da tarefa 06 deixou `scopeMu` indefinido em `internal/profile/profile.go`. Responsável 06 notificado. Nenhum dos dois testes foi executado ou aceito; repetir após correção e revisar cobertura das demais entradas.
- Repetição após restaurar `scopeMu`: launcher PASS, `TestMonitoringExecutionProcessCounter` executado uma vez com race; marcador normal e symlink pendente bloquearam execução direta/customizada sem iniciar o subprocesso, e remoção do marcador permitiu exatamente um início. Pacote profile ainda não compilou por dois erros nos testes em edição de 06 (`coreprovider` não usado e `model.HealthOK` inexistente); leitura de quota continua sem resultado.
- `go test -race -count=1 -v ./internal/profile -run '^TestMonitoringProfileCanRefreshUsage$'`: exit 0, 1 teste; marcador ativo preservou leitura de rollout sintético 20% usado/80% restante. Primeira execução efetiva falhou pois o arquivo da fixture não obedecia ao padrão `rollout-*.jsonl`; corrigido o nome, sem alterar produto. Cobertura integral das entradas continua pendente.

## Usage Manager 08 — fonte, modelo e regressões de integração, parcial

- A seleção de continuidade aceitava capacidade de outro grupo de modelos, e LIVE sem fonte era aceito como medição. Novos testes sintéticos reproduziram ambos; a continuidade agora verifica o grupo do modelo original, e o gate automático rejeita LIVE/CACHED sem fonte ou instante. `go test -race -count=1 ./internal/core/quota ./internal/core/scheduler ./internal/nexus -run 'Eligibility|Balanced|Continuity|Fallback'`: exit 0 nos três pacotes com HOME isolado.
- `go test -count=1 ./internal/core/quota ./internal/core/scheduler ./internal/nexus`: exit 1; quota passou, scheduler tinha 3 fixtures AGY sem 5h, Nexus apresentou múltiplas fixtures sintéticas sem quota verificável e uma regressão real em alocação explícita indisponível. A ponte foi corrigida para preservar status vazio quando não há QuotaView, e as três fixtures AGY foram corrigidas; ainda falta repetir e corrigir as demais regressões sem enfraquecer o gate. 08 permanece EM_CURSO.
- A repetição focada de 08 confirmou as 3 fixtures AGY e `TestAllocateResourceRejectsUnavailableAccount` com race; recomendações também passaram após substituir fixtures sem medição por janelas sintéticas com fonte e hora. Nova execução focada encontrou apenas fixture de desempate sem quota; ela foi ajustada, mas a repetição seguinte não compilou porque `internal/profile/scope.go` estava simultaneamente em edição pela tarefa 06. Aguardar sinal do responsável e repetir; não confundir erro transitório com aprovação.

## Usage Manager 08 — paridade de janelas, parcial

- `go test -count=1 -v ./internal/nexus -run '^TestContinuityAndLaunchEligibilityParity$'`: exit 1 antes da correção; AGY semanal sem 5h era aceito pelo seletor automático e continuidade, mas rejeitado pelo balanced. A ausência de `QuotaView` também era transformada em `CACHED` para continuidade, reproduzida por `TestContinuityRejectsAvailableAccountWithoutQuotaEvidence`.
- O gate comum agora aplica a regra AGY de janela 5h já existente no SDK; uma conta sem `QuotaView` fica UNKNOWN em seleção automática. `go test -race -count=1 -v ./internal/nexus -run '^TestContinuityAndLaunchEligibilityParity$'`: exit 0, 1 teste com 4 subtestes; Codex semanal de 80% aceita, esgotada rejeitada, AGY 5h aceita e AGY semanal isolada rejeitada nos três caminhos. `go test -race -count=1 ./internal/core/quota ./internal/core/scheduler ./internal/nexus -run 'Eligibility|Balanced|Continuity|Fallback'`: exit 0 nos três pacotes, HOME isolado `/tmp/usage-eligibility-parity-zvmat9dg`.
- Modelo/capacidades originais e cobertura integrada de identidade ainda exigem verificação; 08 continua aberta.

## Usage Manager 28 — backup, upgrade e restauro (2026-12-19 01:02 UTC)

- HEAD `dd2b591053e85891917fabc913f28ddd7b262667`; SHA-256 `manager_assignments_test.go` `a9acfdc7e225db5e27972a1caedc2278fb4467081f5072a5a49ecb547ea0007f`, `manager_manual_subscriptions_test.go` `a2361c6216d36b271716218397926ab1e5af3026a4ace98e8577a8c5d3e78c2e`, `docs/architecture/manager-accounts.md` `c9352304f2433b097f445b28c79d3780423194ce0496a599daca971f818915f2`.
- `go test -count=1 -v ./internal/nexus/store -run '^(TestManagerBackupUpgradeRestore|TestManagerManualSubscriptionBackupUpgradeRestore)$'`: exit 0, 2 testes. Banco descartável reconstruído no formato anterior a 0052; gravações pendentes no WAL, backup `VACUUM INTO`, integridade, upgrade 0052/0053, reabertura e restauro em outro diretório verificaram atribuições, revisões, preços e histórico.
- `go test -json -count=1 ./internal/nexus/store -run 'Manager|Manual'`: exit 0, 12 eventos de testes aprovados incluindo subtestes. Não houve dados reais ou troca de banco ativo. O procedimento de reversão exige revisão após a tarefa 12 e não é prova de cutover multiprocesso ao vivo.

## Usage Manager 08 — escolha automática sem medição, parcial

- `go test -count=1 -v ./internal/core/scheduler -run '^TestAutomaticSelectionRejectsUnmeasuredPreferredProfile$'`: exit 1, dois subtestes mostraram escolha automática de perfis Codex e Claude sem quota medida. `TestAutomaticSelectionDoesNotLaunchLoginSuggestion`: exit 1 antes da correção, retornando perfil sem autenticação como escolha.
- Removidos os caminhos que convertiam quota desconhecida, default antigo ou sugestão de login em `SelectedProfile`; avaliações e motivos continuam disponíveis. Seleção explícita segue o executor de fallback separado. `go test -race -count=1 -v ./internal/core/scheduler -run '^TestAutomaticSelect'`: exit 0, 3 testes principais e 4 subtestes; `go test -race -count=1 ./internal/core/scheduler`: exit 0 após atualizar contrato de default expirado e remover testes duplicados do comportamento substituído.
- Ainda faltam comparação integrada com continuidade, requisitos de modelo/grupo e preservação de seleção explícita no conjunto integrado; 08 não está aceita.

## Usage Manager 15 — monitoramento, cobertura parcial

- `go test -race -json -count=1 ./internal/core/profilepolicy ./internal/core/fallback ./internal/control/driver ./internal/control/launcher ./internal/app ./internal/nexus -run 'Monitoring|ExecutionPolicy'`: exit 0 em HOME isolado `/tmp/usage-monitor-final-n6l75tzn`; eventos aprovados incluindo subtestes por pacote: 8, 4, 5, 6, 5 e 8, respectivamente. A primeira execução falhou porque fixtures não criavam diretórios e usavam `Fatal` no teste pai; fixtures corrigidas.
- A segunda execução revelou panic em `BuildSandboxedCommandWithOptions` no modo sem sandbox: o builder retorna `spec == nil` por contrato, mas o chamador dereferenciava `spec.Cleanup`. Corrigido e `go test -race -count=1 -v ./internal/control/launcher -run '^TestMonitoringExecutionMatrix$'` passou com 1 teste e 5 subtestes.
- `go test -race -count=1 -v ./internal/control/handoff -run '^TestHandoffRechecksMonitoringBeforeStoppingSource$'`: exit 0, 1 teste e 2 subtestes. Marcador sintético criado durante preflight foi revalidado antes de parar origem nas duas trocas; fonte do teste permaneceu viva. Isso não elimina a corrida entre checagem e parada, tratada na tarefa 16.
- A matriz ainda não demonstra todas as entradas e um contador real de processos de trabalho, nem consulta de quota integral no mesmo cenário. Tarefa 15 permanece EM_CURSO; não expor controle antes de 16.

## Usage Manager 08 — fallback esgotado, parcial

- `go test -count=1 -v ./internal/core/scheduler -run '^TestAutomaticSelectorsRejectExhaustedLastResort$'`: exit 1 antes da correção; seleção automática escolhia conta AGY com 0% como último recurso, enquanto balanced recusava. Removido último recurso para capacidade esgotada ou indisponível.
- `go test -race -count=1 -v ./internal/core/scheduler -run '^TestAutomaticSelectorsRejectExhaustedLastResort$'`: exit 0, 1 teste com 2 subtestes. `go test -race -count=1 ./internal/core/scheduler`: exit 0. Ambos em ambiente HOME isolado e sem overrides de dados que colidam com fixtures.
- Tarefa 08 segue aberta: comparar continuidade, requisitos de modelo/grupo e fallback para quota desconhecida; não se afirma paridade integral.

## Usage Manager 04 — Codex sintético (2026-12-18 23:11 UTC)

- HEAD `dd2b591053e85891917fabc913f28ddd7b262667`; hashes: `codex.go` `26a16bb096c3845565e88442c0a6a1da2a7d89952f8ba6da2f17330bea2e1507`, `app_server_usage.go` `cc7c32f92d63a7b4f4c8b72771a63c468468c5fcb26f61c3c7e9e2dc4b2bfd78`, `usage_test.go` `961bcb5dacf405d6ae836c00fe5a41399bb54781b676d3bf9a08bd664d616c01`, `profile/usage.go` `86e685310d99c17a712a505b2c4dcd24229e9e3508f26b5d945020b28a574e95`, teste de cache `6faf6f103e62bcf673bfb304691cb9288f4760008a3e5b2e659ca182c68c5c3f`.
- Fase vermelha: teste de cache legado sem marcador reportou `CACHED`; teste adicional mostrou o mesmo com percentual diferente de zero e duração inferida. A primeira versão do teste de decodificação não compilou enquanto `used_percent` era float sem distinção de ausência. Corrigida quarentena de observações de rollout antigas, preservando arquivo histórico.
- `go test -count=1 ./internal/core/provider/adapters/codex ./internal/core/quota ./internal/profile`: exit 0 em `/tmp/usage-codex-final-wrc8ox58` com HOME e variáveis de caminhos isolados. Repetido com `-race`: exit 0 em `/tmp/usage-codex-race-z9avyytm`. `go test -json -count=1` nos mesmos pacotes: exit 0, 89/68/53 eventos de testes aprovados incluindo subtestes.
- Testes focados exercitaram rollout com apenas semanal 20% usado → 80% restante, ausência/null/zero, app-server RPC falso e leitura sintética distinta de Pro/Prolite. `TestCodexHostAdoptsSecondaryOnlyRollout` passou após substituir dados de teste por identidade sintética. Não é leitura de provider real; tarefa 14 continua pendente.
- Uma tentativa de suíte com `NEXUS_DATA_DIR` fixo causou colisões entre fixtures e falhou em testes não relacionados; outra tentativa sem isolamento foi interrompida. Repetição com overrides removidos e HOME isolado passou conforme acima.

## Usage Manager 06 — reprodução inicial, ainda aberta

- `go test -count=1 -v ./internal/tui -run '^TestUsageRecreatedProfileIgnoresLateResponse$'`: exit 1, 1 teste efetivo; mensagens individual, lote e carga substituíram identidade sintética nova por antiga. Evidência local `internal/tui/usage_generation_test.go`. Causa observada: comparação de antiguidade só se aplica ao mesmo escopo e mensagens não carregam geração ou sequência; persistência também precisa de revalidação sob o mesmo lock. Não contornar com filtro por identidade que impeça login legítimo.

## Usage Manager 03 — matriz P0/P1 (2026-12-18 20:58 UTC)

- HEAD `dd2b591053e85891917fabc913f28ddd7b262667`. SHA-256: cenário JSON `68490d64af82a0bab80bba178aea4bcf50972f478efe20c81a2f0a0701ea7989`; teste TUI `f38005ff0e6020256e57709d13b07d3e7ffd4aecffbadea7efdefe7e7e40c797`; teste Manager `5e05a0bad8f3c0e73c23bdd2a08a83824b4ed573a902e92e08e76de5da3e42ad`; matriz `fd0034af0d96799b5aa5c28de3516a963d5ceb70a4470becc57ddfc712082e58`.
- `go test -count=1 ./internal/tui ./internal/core/quota`: exit 0, ambos pacotes. `./node_modules/.bin/vitest run src/features/usage/managerAccountsModel.test.ts` em `web/`: exit 0, 8 testes. A primeira versão do teste Go supôs ordem de grupos e falhou; corrigida para comparar por chave, sem alterar produto.
- `make web-verify`: exit 0, 10 gates PASS, Vitest 191 arquivos/1167 testes; relatório `DEV/validation/FRONTEND_LATEST.md`, árvore Web modificada. Não inclui `check:styles` independente, que falhou conforme registro parcial F7. A matriz aponta lacunas às tarefas 04–10 e 18–22; não significa paridade integral ou navegador validado.

## Usage Manager 02 — cenário isolado (2026-12-18 20:50 UTC)

- HEAD `dd2b591053e85891917fabc913f28ddd7b262667`; hashes SHA-256: `internal/testutil/usage_fixture.go` `08f9764d1ec9aa075df39ae8f9ba4e94c93b78f565ebb956ad89d0b0387ce838`, teste `ebadf90eb250e4b6178bb39e32f8759e0636e27f4d2a51df19be90a5af7e0842`, JSON `68490d64af82a0bab80bba178aea4bcf50972f478efe20c81a2f0a0701ea7989`.
- `go test -count=1 -v ./internal/testutil`: exit 0, 2 testes principais e 14 subtestes; o entrypoint de processo filho é ignorado na execução principal e executado duas vezes pelo teste de isolamento. Raízes e portas distintas, banco e registro exclusivos, resultados normalizados iguais e sentinela externa intacta. `go test -race -count=1 ./internal/testutil`: exit 0.
- Primeira compilação falhou por campos omitidos; corrigidos. Segunda execução falhou porque o subteste do marcador não aplicava o ambiente isolado: consultou o caminho de política padrão do host, sem gravá-lo; o marcador foi escrito apenas na raiz temporária. Ambiente aplicado antes da consulta e teste repetido com sucesso. Nenhum `usage --json` real foi executado.

## Usage Manager — verificações parciais F7 (2026-12-18)

- Em `web/`, `./node_modules/.bin/vitest run src/features/usage src/i18n src/features/work/featureAnnouncements.test.ts src/features/work/featureReveal.test.ts src/app/tour/tourTargets.test.ts`: exit 0, 21 arquivos e 124 testes. `npm run typecheck && npm run lint && npm run lint:styles && npm run format:check`: exit 0. Resultados parciais anteriores às entregas 05 e 22, sem aceite 26.
- Em `web/`, `npm run check:styles`: exit 1; seis testes do verificador passaram, mas `src/features/hud/HudSizeControls.module.scss|padding-right|8px` excede baseline. Resolver na tarefa 26 após inspecionar contratos NEX e CSS computado; não atualizar baseline para mascarar.
- `node scripts/docs-verify.mjs`: exit 1 porque o manifesto visual não certifica alterações Web não commitadas; o diagnóstico inicial também detectou links internos e caminho local em documentos públicos, corrigidos antes da repetição. Sem SHA publicado correspondente, 27 permanece NO_GO.
- `go test -count=1 -v ./internal/tui -run '^(TestUsageWindowValidityAndExhaustion|TestRemovedProfileIgnoresLateResponses|TestUsageRejectsOlderObservationForSameAccount)$'`: exit 0, 3 testes; não substitui a matriz compartilhada 03.

## Usage Manager 24 — dependência externa (2026-12-18)

- EXTERNO, não aceito: nenhuma revisão SDK alcançável inventariada reúne parser ccusage e contratos Remote Connect; veja Usage Manager 23. Retomar ao surgir revisão imutável compatível, verificar novamente o inventário e compilar Nexus limpo. Sem `replace` no repositório e sem instalar scanner.
- Amostras sintéticas e contrato pendente em `docs/architecture/quota/EXTERNAL_USAGE_AND_PUBLIC_STATUS.md`. SDK main candidato: `go test -mod=readonly -count=1 -v github.com/IAPro-Community/IAPro-SDK/externalusage` no módulo temporário `/tmp/nexus-sdk-compile-wdn_a5nm/main-usage`, exit 0, 2 testes. Isso não valida importação no Nexus.
- Alternativa independente existente: `go test -count=1 -v ./internal/control/web ./internal/nexus/store -run '^(TestExternalClaudeRequiresExplicitConsentAndKeepsCostSeparate|TestExternalClaudeAtomicDedupAndSeparatedCost)$'`, ambiente isolado em `/tmp/nexus-usage-external-contract-99g6ziz7`, exit 0, 2 testes efetivos. Testa scanner Claude existente, não ccusage. Nenhum endpoint ccusage ou teste de consentimento/deduplicação deste endpoint existe ainda.

## Usage Manager 23 — inventário SDK (2026-12-18 19:00 UTC)

- HEAD Nexus `dd2b591053e85891917fabc913f28ddd7b262667`; `go.mod` SHA-256 `a7e29306c8999f6e692b80336782c8a86301ec27569ca199df2b28e5567283d5`, `go.sum` `79525035b19bacf56ec74e7517295b3044ab2f8b6e0f3dbc19c4b637032746cf`. Pin preservado `e38612070f4c`.
- `git -C /projetos/IAPro-SDK ls-remote --heads --tags origin` exit 0: 22 heads, nenhuma tag; `main` `3152b57f648de0681808d83dc87413091520085d`, `feat/24-peer-proof` `7168451dcf755c3b7a0fd59aa47ff32d98b250f5`. Inventário dos 386 commits alcançáveis e ausência de candidato com as quatro superfícies documentados em `docs/architecture/quota/TEAM_CAPACITY_FOLLOWUP.md`.
- `go mod verify` exit 0, `all modules verified`. Em módulos isolados `/tmp/nexus-sdk-compile-wdn_a5nm`, `go build -mod=readonly github.com/IAPro-Community/IAPro-SDK/externalusage` passou no main e falhou no pin (pacote ausente); `go build -mod=readonly github.com/IAPro-Community/IAPro-SDK/remoteconnect/wsadapter` passou no pin após obter dependência e falhou no main (pacote ausente). Zero testes aplicáveis; são provas de compilação de pacotes, não build integral Nexus.
- `git -C /projetos/IAPro-SDK ls-tree ... 3152b57...` na cópia local exit 128 porque o objeto remoto não existe nessa cópia; o inventário remoto usou clone temporário. Não alterar o SDK local. A integração 24 requer revisão upstream que reúna as superfícies.

## Usage Manager 23 — recheck integral de refs SDK (2026-12-20)

- Em `/projetos/IAPro-SDK`, `git fetch --all --tags --prune` exit 0. Apenas `origin/integration/overnight-linux` avançou para `acdcf596f235a07ddd7224ed416873258a20b5cb`. Checkout permaneceu limpo, branch `feat/nexus-parity-runtime-classifier-flags` em `b9ce2682bb591f6f72ced03765e7e5c0157e9901`.
- `git rev-list --all --count`: 400. Para cada SHA, `git ls-tree -r --name-only` conferiu `externalusage/ccusage.go`, `capacity/team_report.go`, `remoteconnect/host_runtime.go` e `remoteconnect/wsadapter/*`: zero correspondências completas. `origin/main` `e70a3f4f471419e09950404458aa4053cfbffdf8` contém os dois pacotes de uso/capacidade. `origin/feat/24-peer-proof` `7168451dcf755c3b7a0fd59aa47ff32d98b250f5` contém host_runtime e wsadapter. Nenhuma dessas refs combina as superfícies.
- `go mod verify` exit 0, `all modules verified`. Task 23 permanece aceita como inventário e 24 continua EXTERNO. Evidência detalhada em `docs/architecture/quota/TEAM_CAPACITY_FOLLOWUP.md`.

## Usage Manager 01 — base inicial (2026-12-18 18:17 UTC)

- Branch `release/v1.0.0`; HEAD e remoto `dd2b591053e85891917fabc913f28ddd7b262667`. `git fetch origin release/v1.0.0` exit 0; `git rev-list --left-right --count HEAD...origin/release/v1.0.0` exit 0, `0 0`; nenhum merge necessário.
- `git status -sb` exit 0: 73 modificados, 20 não rastreados, nenhum staged. Inventário SHA-256 dos 20 arquivos do escopo em `DEV/validation/current/revisao-geral/USAGE_MANAGER_BASELINE_SHA256.txt`; `.grok` excluído. `git diff --binary HEAD | sha256sum` exit 0: `4549c9b79e097664c4d6509c011505da52061e0ea2600da155906eadf89ded29` antes dos registros desta rodada.
- `go version`: go1.26.12 linux/amd64; `node --version`: v22.17.0; SDK `v0.0.0-20261207165404-e38612070f4c`. `git diff --check` exit 0. Verificação de inventário: zero testes aplicáveis; não comprova comportamento funcional. Recalcular hash no fechamento.

## 2026-12-18 — [Plano de finalização Usage e Manager](plans/GOAL_USAGE_MANAGER.md)

Planejamento Superpowers. HEAD e remoto dd2b5910. Pontas do SDK main 0e452522 e feat/24-peer-proof 7168451. O verificador local da fila lê a tabela e identifica as dependências dos 29 requisitos. Não há novo aceite funcional nesta revisão.

`go test -race ./internal/control/handoff -count=1` passou após correção do destino implícito de handoff de contexto. A validação não prova a concorrência entre trocas manual e automática nem retomada com provedor real.

`go test -race ./internal/core/scheduler ./internal/core/quota` passou com regressão para uma janela semanal e uma desconhecida. `go test ./internal/core/quota ./internal/core/scheduler ./internal/core/provider/adapters/codex` passou. A implementação recusa capacidade incompleta na elegibilidade comum e no balanceador.

A suíte Codex e quota passou com `NEXUS_REAL_HOME` removido do ambiente pelo processo Python, sem sobrescrever diretórios reais. Com essa variável herdada houve cinco falhas de testes que configuram apenas `AI_REAL_HOME`. Após alterar o tratamento de duração ausente, os dois testes direcionados de duração passaram novamente. Permanece necessário isolar os próprios testes e repetir a suíte completa.

O TestMain do adaptador agora remove `NEXUS_REAL_HOME` herdado antes dos testes, permitindo que cada teste configure sua própria raiz. `go test -count=1 ./internal/core/provider/adapters/codex ./internal/core/quota` passou no ambiente original. A classificação de duração ausente usa `unknown_primary` e `unknown_secondary` para não inferir duração.

Correção posterior: apenas `unknown` é reconhecido pelo SDK como não classificável. `TestCodexMissingWindowDurationCannotEstablishCapacity` confirma ausência de capacidade quando é a única janela. `go test -count=1 ./internal/core/provider/adapters/codex ./internal/core/quota` passou. Web modelo e i18n passaram 21 testes após rótulos diário e mensal. Falta validar a combinação com janela conhecida.

Início da execução: `git fetch origin release/v1.0.0`; remoto e HEAD iguais em dd2b591053e85891917fabc913f28ddd7b262667. `go test ./internal/core/provider/adapters/codex -run TestWindowKindFromMinutesUsesObservedDuration -count=1` PASS depois da correção dos rótulos por duração explícita. Nenhum cenário de conta real usado. F0/F1 permanecem incompletos.

Revisão documental. HEAD e remoto release/v1.0.0 em dd2b5910 com alterações locais. Conferidos os links, oito fases e caminhos de código. Evidências de testes abaixo são anteriores, sem nova execução nesta revisão.

## 2026-12-18 — Usage e Manager em 10ff1022

Sobre dd2b5910 com alterações locais: `go test` para store, nexus, control/web, tui, registry e host passou; race de profilepolicy, scheduler e fallback passou. Web typecheck, lint, lint:styles, format:check e 1165 testes passaram. Build e E2E Manager autenticado com dados sintéticos passaram (`/tmp/nexus-manager-report-VKb0xL`). `check:styles` falhou em `HudSizeControls.module.scss|padding-right|8px`, ocorrência anterior. Evidência visual no SHA publicado e handoff com provider real seguem ausentes, portanto NO_GO.

Race adicional de registry, control/web, nexus e store filtrado por Continuity, SessionDiscovery, Manager e Manual passou; host não teve teste selecionado pelo filtro. `make security` passou, sem vulnerabilidades alcançáveis identificadas; o scanner relatou 10 em módulos requeridos sem caminhos de chamada identificados.

`make web-verify` passou em 18/12 com build e testes, mas não inclui o check:styles independente que falhou acima. A continuidade passou a reportar falha de persistência dos metadados depois que a substituição já foi iniciada e conserva a reserva para impedir nova tentativa insegura.

E2E de Manager reexecutado em worktree com migrações 0052/0053: criação e arquivo de assinatura manual, inclusão e retirada do total financeiro, histórico e CSV passaram. Evidência sintética em /tmp/nexus-manager-report-NuEL1H. O teste de vínculo usa banco isolado no Go; vínculo por navegador com conta verificada ainda não foi executado. Race de registro, handoff, store e nexus direcionados passou.

Inventário manual: testes de store cobriram criação, arquivo, conflito, vínculo, preservação de alocação e recusa de preço existente; role viewer é recusado. Teste E2E isolado criou, arquivou e verificou total com dados sintéticos. Registry claim e handoff passaram em race direcionado. Um teste de race em control/web falhou por build Web concorrente alterando arquivos embed; repetição sequencial passou. Sem prova de handoff real ou E2E visual em SHA publicado.

Testes da TUI passaram após resumo de probe, comparação de timestamp por escopo e rolagem. Host discovery passou com race e retry de persistência do ID. Testes de quota, scheduler e continuidade direcionados passaram. Evidência sintética de Manager foi reexecutada após histórico. Sem evidência real de handoff e sem validação visual no SHA publicado.

Teste de opt-in/revogação, runtimes destacados e limite de rolagem da TUI passaram. Conta local Codex Prolite exibiu janela semanal estimada de 29 minutos cuja projeção foi corretamente marcada UNKNOWN pelo limite de 15 minutos; não comprova ausência de limite 5h. Nenhuma credencial ou identificador foi registrado.

Histórico local: store e control/web filtrados por Manager passaram, inclusive migração e concorrência. Testes de Usage e anúncios/reveal passaram 105 testes; tourTargets passou 9. E2E de Manager passou com API real autenticada e apresentação sintética em /tmp/nexus-manager-report-egN5b7. Typecheck, lint e format:check passaram. Check:styles ainda falha por um valor preexistente em HudSizeControls. Lint Go acusa 26 achados preexistentes. Sem E2E visual no SHA publicado, NO_GO.

Continuação local: teste direcionado de continuidade e validade da observação passou. Vitest Usage 85 testes e typecheck passaram. Sem validação de provider real e sem evidência visual.

Correção do scheduler em dd2b5910 com alterações locais: testes de scheduler e quota passaram; app e nexus filtrados por Balanced, Failover e Continuity passaram. Regressão de conta primária excluída coberta em ambos os seletores. Sem confirmação de troca real ou de cotas GPT Pro.

Após relato de balanceamento: `go test ./internal/core/scheduler ./internal/core/quota` passou. Testes filtrados Balanced, Failover, Continuity e QuotaPattern em app/nexus/host passaram, mas host não teve testes selecionados pelo filtro. Esses resultados não comprovam troca real de conta.

Continuação: `go test -tags=gtk3 ./internal/tui` passou e o teste específico de remoção tardia passou. Vitest de managerAccountsModel passou 6 testes. Sem validação visual.

Em dd2b5910 com alterações locais, `go test -tags=gtk3 ./internal/tui ./internal/localization` passou após mudança do resumo de atualização. Falta teste integrado com provedores simulados e gates completos.

Continuação com alterações locais. Go direcionado em tui/store/web passou, incluindo novos testes de janela expirada e média por escopo. Vitest usage passou 84 testes. Typecheck em execução, format:check apontou arquivo de teste que foi formatado em seguida. Sem E2E visual, NO_GO.

Passaram `go test -tags=gtk3 ./internal/tui ./internal/control/web ./internal/nexus/store -run 'Usage|Manager' -count=1` e `npm --prefix web run test -- --run src/features/usage` (82 Vitest). [Sondagens sintéticas](validation/current/revisao-geral/USAGE_MANAGER_20261218.md) apontaram divergências fora dessas suítes. E2E visual não executado, NO_GO para aceite visual.

## 2026-12-07 — Ciclo de CI na release: 4 falhas diagnosticadas e corrigidas

- **Linha do tempo (pushes `ebc0b1a8..116c7f9f`):** cinco commits de correção de CI, cada um validado localmente antes do push.
- **`d02e7c21` — lint + contrato de estilos:** `misspell` em `internal/core/provider/spec/cursor_binary.go`; const `remoteRegistryOrigin` não usada em `internal/app/remote_presence_runtime.go`; `calc(var(--nx-z-drawer) - 1)` reprovando no teste de estilos. Correção: token dedicado `--nx-z-drawer-overlay: 11999` nos CSS (`01-foundation`, `06-responsive-core`, `12-zen-and-flow`) + asserção nova em `workspaceSurfaceStyles.test.ts`. Validação local: lint Go 0 issues, Vitest focado 5/5.
- **`cc6ce15d` — regressão Windows:** a const removida em `d02e7c21` era o único consumidor de `remote_registry` no GOOS windows (`remote_presence_runtime_windows.go`), quebrando o build HUD no CI Windows (`undefined: remoteRegistryOrigin`). Correção: const movida para o arquivo windows-only (como o workstream já tinha localmente). Validação: `GOOS={windows,darwin}` e Linux builds OK.
- **`0f0c20b5` — manifest visual:** recaptura sintética (`docs:capture`) ancorada em `cc6ce15d`; fecha o gate "Verify documentation" do ci.yml.
- **`4031dee3` — prettier no runner:** o blob commitado de `RemoteAccessTab.tsx` tinha duas linhas de 101 chars (`printWidth: 100`). Falha só se manifestava no runner; reproduzida localmente ao testar o **blob do HEAD** com a config correta (`.prettierrc` resolvível) — o arquivo local do workstream já estava formatado mas não commitado. Commit apenas do hunk de formatação (8+/2−, sem mudança semântica).
- **`116c7f9f` — recaptura ancorada no `4031dee3`:** fecha docs-verify do novo SHA.
- **CI verde no `116c7f9f`:** `ci.yml` run `47930297692` **success** (incl. Frontend, Linux E2E, Browser E2E, Security); `Linux smoke` success; `Publish Nexus documentation` success. Falha restante era o Windows homologation no `4031dee3` (misspell acima, corrigido).
- **`db755415` → CI Linux completo:** `ci.yml` run `47934931264` success no `db755415`. Windows homologation `47934931313` avançou além do formato/misspell e falhou em estágio novo: **Surface Isolation E2E** — `unexpected console errors: Failed to load resource: 503`. Mesmo E2E passa no Linux localmente e no CI Linux (`test:e2e:surface` local: PASS), ou seja, 503 Windows-only.
- **`d98fe283` — instrumentação de diagnóstico:** o texto do console error do Chrome não carrega URL, deixando o 503 indiagnosável. `web/scripts/e2e-fixture.mjs` agora anexa a origem ao console error e reporta toda resposta `/api/` ≥400 com URL via `[http]`. Validado: Linux local PASS sem nenhum ≥400 (instrumentação não altera o veredito Linux). Windows homologation re-disparado por `workflow_dispatch` no `d98fe283` para revelar a URL do 503.
- **`d98fe283` → causa raiz do 503 Windows revelada e corrigida (`51a15afb`):** com a instrumentação, o runner reportou `503 /api/v1/projects/{id}/maestro/submissions`. Causa: o fixture E2E cria um fake `orquestrador-maestro` **shebang node sem extensão** no PATH do servidor; o Windows não executa scripts shebang via CreateProcessW, `maestroBridgeCall` falha e o poll responde 503 apenas em runners Windows (Linux/CI Linux: PASS). Correção no fixture: `orquestrador-maestro.cmd` estilo npm shim (`@node "%~dp0orquestrador-maestro" %*`) que o SDK resolve via PATHEXT antes do arquivo puro. Validação: `test:e2e:surface` Linux PASS com o shim presente.
## 2026-12-08 — Credenciais liberadas pelo owner: quota Codex LIVE; Stable Certification disparada

- **Credencial #1 resolvida pelo owner:** re-login feito em ambos os perfis Codex. Evidência ao vivo: `scripts/smoke-providers.sh` → **`smoke-providers PASS: codex agy claude`** (exit 0), e `nexus usage --refresh` exibe janelas 5h/semanal com resets: `codex/kiver.omegasistemas` 5h 99% (reset 1h17m), semanal 80%; `codex/kivergmail` 5h 100% (5h), semanal 37%. AGY e Claude 2/2 perfis OK.
- **Stable Certification disparada:** runs antigos do workflow estavam `queued/pending` sem jobs (concurrency por SHA); o runner `nexus-ci-local` está **online** (API runners). Dispatch no SHA `51a15afb` → run `47958658074`. Soak de 8h (2×4h) em andamento; verificação inicial em background.
- **Fase 2 (paridade de quota Codex) — passos automatizáveis fechados:** passos 2–3 já PASS (72 pacotes Go + build); passos 7–8 cobertos por `TestCodexHistoricalQuotaNeverBecomesOperationalCapacity` e suítes de scheduler (PASS na suíte completa); passo 5 evidenciado por `usage --refresh` com janelas LIVE por perfil + smoke direto real; passo 9 (4–5 perfis) coberto por suíte `internal/profile`/`adapters/codex`. Passos de comparação TUI `/status` no mesmo perfil (4, 6) permanecem para o ensaio do maestro conforme plano.
- **NEX:** `verify-nex-release-readiness.mjs` → `BLOCKED (2/11)`, `public site: false` — gates de owner (site_integration/site_qa e aceite visual), inalterados.
- **Estado de release:** **NO_GO** — restam: soak 8h (em execução), native certification (9 secrets de plataforma), NEX 11/11 + aceite visual, Apache-2.0, `admin:org`.

- **Veredito final do SHA `51a15afb` (run list consultada):** `ci.yml` **success**; `Windows beta.10 homologation (no signing)` **success** (2 runs: push e `workflow_dispatch`); `Nexus release Linux smoke (GitHub-hosted)` **success**; `Unsigned Source Release Preview` skipped (esperado). `Stable Certification` ficou **queued** — exigirá quota Codex `LIVE` real, bloqueada pela janela 5h esgotada de `802cf130…` (pré-condição do owner; não disparar com consumo artificial).
- **Cadeia de 9 commits de correção desde `ebc0b1a8`:** `d02e7c21` (lint Go + token `--nx-z-drawer-overlay`), `4928af99` (docs do plano), `cc6ce15d` (const Windows-scoped), `0f0c20b5` (recaptura visual), `4031dee3` (prettier printWidth), `116c7f9f` (recaptura visual), `db755415` (misspell Windows-only), `d98fe283` (instrumentação `[http]` do collector E2E), `51a15afb` (shim `.cmd` do fake maestro bridge).
- **Suíte de validação executada nesta sessão:** build `-tags=gtk3 ./...` EXIT 0; suíte Go completa **72 pacotes ok, 0 falhas** (focada + `-race` + full); Vitest Web **179 arquivos / 1.115 testes**; `test:e2e:surface` local PASS (2×); lint Go 0 issues; Windows/darwin/Linux builds do pacote `internal/app` OK.
- **Gates restantes — todos de credencial/decisão do owner (ver `DEV/RELEASE_OWNER_CREDENTIALS.md`):** (1) quota Codex `LIVE` para os 10 passos da validação da paridade e para a `Stable Certification`; (2) 9 secrets de certificação de plataforma (`WINDOWS_SIGNING_PFX_*`, `APPLE_*`); (3) NEX 11/11 + aceite visual (BLOCKED 2/11); (4) relicenciamento Apache-2.0; (5) token `admin:org`. Trust root e sessão codex default já resolvidos (rotação/adoção de 2026-12-03).
- **Estado de release:** **NO_GO** por gates de owner; **nenhum bloqueio de código conhecido** na branch `release/v1.0.0`.

## 2026-12-07 — Fase 1 do plano do Codex: build e suíte Go completos verdes

- **PASS — build completo:** `go build -tags=gtk3 ./...` EXIT 0 em `release/v1.0.0` (candidato `ebc0b1a8`, depois `4928af99`). GTK4/WebKitGTK 6 ausentes no host (sem sudo); build CLI com `-tags=gtk3` não é bloqueado.
- **PASS — suíte focada quota Codex:** `go test -count=1 -tags=gtk3 ./internal/core/quota ./internal/profile ./internal/core/scheduler ./internal/tui ./internal/core/provider/adapters/codex ./internal/app ./internal/nexus` → exit 0, todos os pacotes ok (nexus: 305s).
- **PASS — race:** `go test -race -count=1 -timeout=15m -tags=gtk3 ./internal/app ./internal/tui ./internal/core/provider/adapters/codex ./internal/core/quota` → exit 0.
- **PASS — suíte completa:** `go test -count=1 -timeout=30m -tags=gtk3 $(go list ./... | grep -v node_modules)` → exit 0, **72 pacotes ok, 0 falhas**. A falha ambiental conhecida `TestQuotaMonitorServiceSkipsUnsupportedProviders` não se manifestou nesta execução.
- **PASS — Web:** Vitest 179 arquivos / 1.115 testes; `format:check`, `lint`, `lint:styles`, `check:styles` (484 tokens, 0 regressões), `typecheck` — todos verdes.
- **PASS — lint Go:** `golangci-lint run --build-tags=gtk3 ./internal/core/provider/spec/... ./internal/app/...` → 0 issues.
- **FIX de CI commitado (`d02e7c21`):** três falhas reprodutíveis no SHA `ebc0b1a8` — `misspell` em `internal/core/provider/spec/cursor_binary.go`, const `remoteRegistryOrigin` não usada em `internal/app/remote_presence_runtime.go`, e `calc(var(--nx-z-drawer) - 1)` reprovando no contrato de estilos. Corrigido com token dedicado `--nx-z-drawer-overlay` (11999) + asserção nova em `workspaceSurfaceStyles.test.ts`. Push `ebc0b1a8..4928af99`; CI `47914243309` disparado.
- **PASS COM LIMITE — smoke providers:** `agy` e `claude` `LIVE` + smoke OK; `codex` falha por janela 5h esgotada da única conta com credencial válida (`802cf130…`) — pré-condição de credencial, não de código. Passos 5–9 da validação Linux do [CODEX_QUOTA_PARITY_HOMOLOGATION.md](CODEX_QUOTA_PARITY_HOMOLOGATION.md) ficam bloqueados até quota `LIVE` (re-login do owner em `kivergmail` ou reset da janela).
- **Docs:** `DEV/SPECS/RELEASE_FINALIZATION_PLAN.md` ancorado em `ebc0b1a8` com gate de quota Codex na Fase 2 (commit `4928af99`). Estado de release segue **NO_GO**.

## 2026-12-07 — Reconciliação `release/v1.0.0` com Remote Connect

- **PASS — build dos pacotes alterados:** `go build ./internal/app ./internal/control/web`.
- **PASS — formato/diff:** `gofmt -d internal/app/core.go` vazio; `git diff --check` e `git diff --cached --check` limpos.
- **BLOCKED — build completo:** `go build ./...` não concluiu neste host por ausência de `gtk4` e `webkitgtk-6.0` (`pkg-config`), exigidos pelo Wails v3.
- **Não executado:** suítes de teste.
- **Reconciliação:** `origin/release/v1.0.0` trouxe os seis commits da integração Remote Connect; um conflito em `internal/app/core.go` foi resolvido para usar presença padrão apenas quando nenhum `RemoteConnectHost` foi injetado. O diretório `.grok/` local não rastreado foi preservado.

## 2026-12-03 — CI exact-SHA verde, native certification executando e blockers de credencial isolados

- **PASS — CI exato no SHA `4e17ad22` (run `47135486841`):** os 9 checks obrigatórios do `release.yml` verdes no runner hospedado — `Frontend`, `Security`, `Release configuration`, `Browser E2E, Axe & visual smoke`, `Linux E2E (Go 1.26.11)`, `Cross-platform compile guard`, `Desktop Linux (Wails v3 native build)`, `GoReleaser Snapshot Build`, `Smoke DEB install` — mais `Documentation visual capture evidence`.
- **FIX — variável de ambiente desatualizada:** `beta-signing.NEXUS_UPDATE_PUBLIC_KEY` era `ee2e2683…` (chave antiga) enquanto `UPDATE_PUBLIC_KEY` no repo é `faa2e250…` (trust root do owner). A variável de ambiente tem precedência sobre a do repositório e fazia o passo `Pin certification to exact SHA` reprovar. Corrigida para `faa2e250…`; o passo passou na run seguinte.
- **FAIL (esperado, bloqueante de credencial) — ciclo assinado de update:** `panic: public key does not match private key` no passo `Certify signed install upgrade self-update and uninstall`. O secret `NEXUS_UPDATE_PRIVATE_KEY` do CI é de outra chave (setembro) e a chave privada do trust root do owner não existe nesta máquina (`~/.local/share/nexus-release-keys/` ausente; as duas chaves Ed25519 do histórico local não correspondem a `faa2e250…`). Evidência: run `47140689273`.
- **FIX — `nexus usage --refresh --json` escondia a evidência viva:** o snapshot sondado é gravado em disco e relido como `CACHED`, então o `smoke-providers.sh` (que exige `LIVE`) era insatisfazível por construção. Agora o JSON reporta o snapshot da própria sondagem: `agy` → `LIVE` (CLI_OUTPUT), `claude` → `LIVE` (OFFICIAL_API). Testes novos em `internal/app/usage_json_test.go` (`TestFreshUsageOverlayKeepsLiveEvidence`, `TestFreshUsageOverlayFallsBackToAccountScope`, `TestFreshUsageOverlayEmptyForNoOutcomes`).
- **FIX — lista de providers do soak:** `gemini` removido (CLI descontinuado em `6b778fb0`; `nexus gemini` responde `unsupported provider`) e `opencode` removido (provider local sem quota, `UNKNOWN` — não pode ser `LIVE`). Lista final `codex agy claude`.
- **REPARO DE AMBIENTE — symlink loop do codex:** o perfil `codex/kiver.omegasistemas` tinha `~/.codex/rules` e `~/.codex/skills` apontando para si mesmos, o que abortava o CLI com `Symbolic link loop`. Repontados para `/home/desenvolvedor/.codex/rules` e `/home/desenvolvedor/.codex/skills` (mesmo padrão do perfil `kivergmail`).
- **PASS — smoke direto real:** `agy --direct` e `claude --direct` retornam `NEXUS_PROVIDER_SMOKE_OK`; `codex` falha por sessão expirada (`Your access token could not be refreshed`) → re-login do owner.
- **BLOQUEADO (credencial) — native certification:** `workflow_dispatch` de `ci.yml` com `native_target_sha=4e17ad22…` executou de fato `Windows native certification` e `macOS arm64 native certification` nos runners hospedados, mas os jobs exigem `WINDOWS_SIGNING_PFX_*` e `APPLE_*` (certificados Apple/Authenticode) que não existem no repositório.
- **PENDENTE — owner:** NEX 11/11 + aceite visual, re-login do codex, chave privada do trust root, certificados de plataforma, relicenciamento Apache-2.0 e regras de org. Detalhes e comandos em `DEV/RELEASE_OWNER_CREDENTIALS.md`.

## 2026-12-03 — Gates de release em runners hospedados: correções e evidência

- **PASS — `Frontend`, `Security`, `Browser E2E, Axe & visual smoke`, `Release configuration`, `Documentation visual capture evidence`, `Cross-platform compile guard`:** verdes no CI hospedado da `release/v1.0.0`.
- **FIX — runner sem GTK:** no runner hospedado, `govulncheck` e `go vet` falhavam com `could not import C (no metadata for C)` e o gate de portabilidade faltava `gtk4`/`webkitgtk-6.0`. A action composta `.github/actions/linux-native-deps` instala GTK 3 + WebKitGTK 4.1 (build com `-tags=gtk3`) e GTK 4 + WebKitGTK 6.0 (Wails v3) e verifica cada módulo `pkg-config`.
- **FIX — guardrail do pipeline privilegiado:** `TestForkPullRequestsNeverReachPrivilegedRunners` afirmava o substrato do runner (`runs-on: [self-hosted,`) em vez da propriedade de segurança. Passou a afirmar a separação: o workflow privilegiado não tem gatilho `pull_request`/`pull_request_target` e mantém `permissions: contents: read`, e o workflow comunitário segue hospedado, somente leitura e sem secrets.
- **PASS — `make lint-go`:** 0 issues (wrapper de lançamento removido, exclusões de `misspell` pt-BR).
- **PASS — `npm --prefix web run check:styles`:** `484 accepted literals, 0 regressions`.
- **PASS — `node scripts/docs-verify.mjs`:** verde (`263 Markdown files, 33 required assets/files`) após a recaptura visual ancorada no SHA do candidato; o manifest passou a conter as 11 capturas exigidas (VIS-010 voltou depois do relabel de "Usage" para "Accounts").
- **PASS — `node scripts/verify-release-docs.mjs`:** verde com o pin publicado do SDK.
- **PASS — site hero QA em três motores (Nexus-Site `a8b180b`):** Chrome (executável do sistema), Firefox 155 e WebKit 2359 (motor do Safari) com 5 viewports sem overflow, click-through dos 8 comportamentos, `prefers-reduced-motion` → `data-live=off` e LCP 112/86/69 ms (limite 2500 ms). Mobile físico, outros motores e aprovação humana seguem NOT_RUN.
- **PASS — `govulncheck -tags=gtk3 ./...`:** 0 vulnerabilidades no código; `go test -tags=gtk3` EXIT 0 (72 pacotes); portabilidade 6/6 targets.
- **PENDENTE — certificações no SHA final:** native certification (Windows/macOS) e `Stable Certification` (soak 8h) ainda não disparadas para o SHA candidato; NEX 11/11 e gates legais dependem de decisão do owner (`DEV/NEX_OWNER_DECISION_PACKAGE.md`).

## 2026-12-03 — Preparação do GO: SDK publicado, gates locais verdes, CI em runners hospedados

- **PASS — SDK publicado e pinado:** branch `feat/nexus-parity-runtime-classifier-flags` do IAPro-SDK rebaseado sobre `origin/main` e publicado (`f914630`, `09f043a`), PR [#38](https://github.com/IAPro-Community/IAPro-SDK/pull/38) aberto com evidência (`consumer-pin` verde, resolve a revisão como dependência imutável). Nexus pinado em `v0.0.0-20261203141325-09f043af536e`; `replace` local removido; `go mod tidy` sem diff; `go.sum` atualizado.
- **PASS — build/vet/test com o SDK publicado:** `go build -tags=gtk3 ./...`, `go vet -tags=gtk3 ./internal/...`, `gofmt -l internal cmd` limpos; `go test -tags=gtk3 -count=1 -p 2 $(go list ./... | grep -v node_modules)` → **EXIT 0, 72 pacotes ok**.
- **PASS — `make lint-go`:** verde (0 issues). Correções: wrapper `resolveLaunchProfile` removido (só testes o usavam) e exclusões de `misspell` para copy pt-BR.
- **PASS — `npm --prefix web run check:styles`:** verde (`484 accepted literals, 0 regressions`) após trocar `gap: 8px` por `var(--nx-spacing-2)`.
- **PASS — `node scripts/verify-release-docs.mjs`:** verde após atualizar o pin do SDK na tabela de notices.
- **PASS — navegador interno:** `internal/browsercontrol` com registro de endpoint por PID; teste de regressão `TestBrowserEndpointSurvivesAnotherInstanceStop` prova que a instância viva continua descobrível depois de outra instância parar; `TestBrowserEndpointIgnoresDeadOwner` rejeita registro de dono morto. Fluxo MCP validado ponta a ponta contra o servidor real (`initialize` 200, `tools/list` 200).
- **PASS — `govulncheck -tags=gtk3 ./...`:** 0 vulnerabilidades no código.
- **PASS — portabilidade:** `scripts/portability-gate.sh` compila o CLI para 6 targets e o grafo de testes para windows/darwin. O passo final (`go vet ./...` sem `-tags=gtk3`) exige `gtk4`/`webkitgtk-6.0`, ausente neste host; o CI instala os dev packages no job do desktop.
- **FIX — corrida do `-race`:** `internal/nexus` estoura o timeout padrão de 10 min sob `-race` (`panic: test timed out after 10m0s`). CI e `make race` agora usam `-timeout=30m`/`15m`.
- **FIX — CI sem runner:** o repositório não tinha runner self-hosted registrado (a execução de `bd271e7b` ficou 14 h em `queued`). Jobs do `ci.yml` migrados para runners hospedados (`ubuntu-24.04`, `windows-2022`, `macos-15`) com o mesmo nome de gate; dev packages do Wails v3 e deps do Playwright passaram a ser instalados no runner hospedado.
- **PENDENTE — evidência do SHA final:** `docs-verify` exige recaptura visual ancorada no SHA de release (`bun run docs:capture`); o manifest atual aponta para `d8f019b6`.

## 2026-12-03 — Navegador interno: defeito de descoberta do browser MCP confirmado e reparado

- **PASS — broker MCP saudável:** contra o servidor real (`nexus web` PID 3478271, `127.0.0.1:13000`), `POST /api/v1/browser/mcp` sem token → 401 `AUTH_REQUIRED` (esperado); com capability real do runtime `agy-06H35SC9HYZQWBAW8R32D6J06C` → `initialize` 200 (`nexus-browser` 1.0.0, protocol 2025-06-18) e `tools/list` 200 com o catálogo.
- **FAIL — descoberta:** `~/.local/share/ai-manager/browser-capabilities/core-endpoint.json` **ausente** → `browsercontrol.DiscoverBrowserEndpoint()` = `""` → `launcher.configureBrowserMCP` sai cedo → nenhum provider recebe `NEXUS_BROWSER_TOKEN`/`NEXUS_BROWSER_MCP_URL` → **agentes sem acesso ao navegador interno**; `internal/app/provider_supervised.go:148` também não resolve `browserProjectID`.
- **Causa reproduzida de forma determinística:** `PublishBrowserEndpoint` é *last-writer-wins* em arquivo único e `UnpublishBrowserEndpoint` apaga o arquivo quando o PID do arquivo bate com o processo que encerra. Sequência publish A → publish B → unpublish B deixa a instância A viva **sem endpoint descobrível**. Agravante: `internal/control/web/server.go:537` descarta o erro de publicação (`_ =`).
- **Estado reparado:** endpoint republicado com o PID do servidor real (`{"url":"http://127.0.0.1:13000/api/v1/browser/mcp","pid":3478271}`) e validado ponta a ponta. Runtimes já em execução só recebem o MCP após relançamento. Fix de código pendente (endpoint por-PID + republicação + erro propagado).
- **Sem efeito colateral:** probes temporários removidos (`tmp_probe_browser/`), nenhuma capability de teste deixada no disco, nenhum binário instalado ou serviço reiniciado.

## 2026-12-03 — Convergência IAPro-SDK → Nexus, Etapa 2 concluída (local, NO_GO)

- **PASS — build/vet/formatação:** `go build -tags=gtk3 ./...`, `go vet -tags=gtk3 ./internal/...` e `gofmt -l internal cmd` sem erros/saída.
- **PASS — suíte Go completa:** `go test -tags=gtk3 -count=1 -p 2 $(go list ./... | grep -v node_modules)` → `EXIT:0`, **72 pacotes `ok`**, nenhuma falha. `node_modules` é excluído porque `web/node_modules/flatted/golang/pkg/flatted` é um pacote Go de terceiro dentro de `node_modules` e falha apenas pelo cache do linker (não é código do Nexus).
- **Nota de cache (não é falha de código):** duas execuções de `go test` em paralelo sobre o mesmo `GOCACHE` produziram `could not import errors (open …/go-build/…: no such file or directory)` em `internal/nexus/...` e `internal/profile`. Executadas isoladamente, todas passam; a execução final acima é verde e sequencial.
- **PASS — suítes direcionadas:** `internal/runtime`, `internal/core/classifier`, `internal/core/provider/spec`, `internal/control/flags`, `internal/core/quota`, `internal/core/provider/adapters/codex`, `internal/nexus`, `internal/nexus/capacitymonitor`, `internal/nexus/store`, `internal/nexus/runner` — todas `ok`.
- **PASS — lint:** `golangci-lint run --build-tags=gtk3 -E unused ./...` → **0 issues de `unused`**; 4 achados pré-existentes e não relacionados (`misspell` em textos PT-BR de `internal/app/app.go:874` e `internal/control/web/handlers_nex_assistant.go:237,266`; `unparam` em `internal/app/busy_failover.go:35`).
- **PASS — varredura de duplicação:** comparação de corpos de função (hash normalizado) entre o Nexus e o **SDK publicado** (`0c1c07a`) e também contra o branch local do SDK → **0 duplicatas exatas**. Antes: 8 funções duplicadas (`resolveCommand`, `splitPathList`, `dedupeStrings`, `LookPath`, `expandWindowsShimDir`, `withExtensions`, `windowsResolved`, `resolveWindowsNPMShellShim`) em `internal/runtime/executable.go`, mais o normalizador de flags e os regexes do classifier.
- **PASS — código morto:** `golangci-lint -E unused` → 0; removidos `appendHomeToolPaths`, `internal/runtime/executable_test.go`, `statusClaimsMeasuredPercent` e constantes sem uso (`ReasonNetworkError`, `RegisteredAuthExpired`, `UnmanagedEphemeral`). Lote total: **+457/−1857**.
- **PASS — SDK:** `go test ./...`, `go vet ./...` e `gofmt -l .` verdes em `/projetos/IAPro-SDK` no branch local `feat/nexus-parity-runtime-classifier-flags` (commits `703101c`, `31399ac`, **sem push**). O Nexus consome esse branch pelo `replace` interino em `go.mod` (`=> ../IAPro-SDK`); `go.sum` inalterado.
- **Contrato preservado no host:** `EnvSet` mantém o dedupe da primeira ocorrência por chave (case-insensitive no Windows) sobre a política compartilhada de override/unset; `EnhancedPATH` mantém a prioridade do home real sobre o home do perfil; `AUTH_REQUIRED` continua política do host (`applyAuthRequiredDiagnostic`); o ledger de custo continua no SQLite do host.
- **Escopo:** validação local do código; sem commit, push, instalação ou publicação no Nexus e sem push do SDK. Release permanece **NO_GO**.

## 2026-12-02 — Convergência IAPro-SDK → Nexus (fonte, NO_GO)

- **PASS — build/vet Nexus:** `go build -tags=gtk3 ./...` e `go vet -tags=gtk3 ./internal/...` sem erros; `gofmt -l internal` vazio.
- **PASS — suíte Go completa do Nexus:** `go test -tags=gtk3 -count=1 -p 2 ./...` → `EXIT:0`, 72 pacotes `ok`, nenhuma falha. (A primeira execução com paralelismo default encontrou uma falha de cache do linker em `internal/desktop` e um flake de PTY em `internal/runtime`; ambos os pacotes passam isolados e a execução serial completa é verde.)
- **PASS — suítes direcionadas:** `internal/core/quota`, `internal/core/scheduler`, `internal/core/classifier`, `internal/core/provider/...` (incl. adapters claude/codex/agy/cursor/opencode/zcode), `internal/runtime`, `internal/nexus/capacitymonitor`, `internal/nexus`, `internal/profile`, `internal/tui` — todas `ok`.
- **PASS — lint:** `golangci-lint run --build-tags=gtk3` nos pacotes alterados: 2 achados pré-existentes e não relacionados (`internal/app/app.go:874` `misspell` em texto PT-BR; `internal/app/busy_failover.go:35` `unparam` em `resolveLaunchProfile`).
- **PASS — SDK:** `go test ./...`, `go vet ./...` e `gofmt -l .` verdes em `/projetos/IAPro-SDK` no commit `703101c` (branch local `feat/nexus-parity-runtime-classifier-flags`, sem push). Novos testes: shim npm no `runtime`, diagnósticos/resets no `classifier`, `NormalizePreservingRepeatedArgs` em `providers/spec`.
- **PASS — varredura de duplicação:** script de comparação de corpos de função entre os dois repositórios; restam cópias exatas apenas em `internal/runtime/executable.go` (bloqueado até publicar o SDK), `BuildQuotaViewFromDetails` (wrapper sobre o builder local, que tem semântica própria) e `statusHasMeasuredPercent` (predicado privado de 6 linhas).
- **PASS — código morto:** `golangci-lint -E unused ./...` → 0 issues; varredura de pacotes sem importadores removeu `internal/control/websocketio`, `internal/nexus/plangraph` e `internal/testutil/fakeagent` (este último substituído por `internal/testutil/fixturecli`, ainda usado).
- **Escopo:** validação local do código; sem commit, push, instalação ou publicação no Nexus e sem push do SDK. Release permanece **NO_GO**.

## 2026-11-30 — Calango PR #235 e Nexus CLI

- **PASS — PR #235 (GitHub):** estado `closed/merged`, base `develop`, merge `a84befb2`; não havia merge pendente. A lista de reviews não mostra `APPROVED`.
- **PASS — Build/instalação:** build literal falhou por permissão no GOCACHE padrão; repetição com `/tmp/nexus-go-build` passou; instalado em `/home/desenvolvedor/.local/bin/nexus`. `--version` e `version --json` reportam Linux/amd64, Go 1.26.11, versão `dev`, commit desconhecido.
- **PASS — Refresh:** `nexus usage --refresh --json` exit 0; 3 snapshots AGY `CACHED/CLI_OUTPUT`, dois elegíveis com Gemini primário confirmado e um esgotado. O schema usa disponibilidade/projeção separadas, não enum literal AVAILABLE/STALE.
- **PASS COM LIMITE — Gemini:** `nexus agy:balanced` iniciou runtime e mostrou Gemini 3.8 Flash (Medium); Ctrl+C antes de qualquer prompt. `nexus ps` confirmou que não ficou runtime AGY ativo.
- **PASS — Claude:** `nexus claude:claude --version` exit 0, Claude Code 2.1.325; conta omitida.
- **FAIL — `go test ./...`:** com identidade externa limpa, apenas `internal/nexus/TestQuotaMonitorServiceSkipsUnsupportedProviders` falha por `cursor:default` já existente. A execução isolada repetiu a falha; trace confirmou leitura de `/home/desenvolvedor/.local/share/ai-manager/profiles/cursor/default/profile.json`, apesar do HOME temporário. A primeira execução com HOME real teve falhas ambientais adicionais.
- **BLOCKED — Go lint:** o padrão prescrito `make lint:go` não existe (Makefile define `lint-go`); `make lint-go` falha no carregamento do pacote padrão `unsafe` sob `/home/desenvolvedor/.local/go/src/unsafe`.
- Sem commit ou push nesta validação operacional.

## 2026-11-27 — Hierarquia Gemini → Claude no balanced e auto; fallback de último recurso para quota UNKNOWN

- **Código alterado:** `internal/core/scheduler/scheduler.go` e `internal/core/scheduler/rotation.go`.
- **PASS — `go build ./...`** sem erros.
- **PASS — `go vet ./internal/core/scheduler/... ./internal/app/...`** sem issues.
- **PASS — `go test ./internal/core/scheduler/...`** (inclui todos os testes de balanced, AGY tiering, CodeX UNKNOWN, scheduler inteligente).
- **PASS — `go test ./internal/app/... ./internal/core/quota/... ./internal/nexus/...`** sem falhas.
- **Escopo:** validação local do código; não houve instalação, commit ou publicação. Release permanece **NO_GO**.

## 2026-11-27 — Correção de roteamento AGY: conta com quota esgotada não é mais selecionada automaticamente

- **Código alterado:** `internal/core/scheduler/scheduler.go` e `internal/core/scheduler/rotation.go`.
- **PASS — `go build ./...`** sem erros.
- **PASS — `go vet ./internal/core/scheduler/... ./internal/app/...`** sem issues.
- **PASS — `go test ./internal/core/scheduler/...`** (inclui `TestBalancedAGYTieringPrimaryFirstAuxiliaryFallbackAndNeedsRefresh` e `TestBalancedSelectionRejectsUnsupportedQuotaForCodex`).
- **PASS — `go test ./internal/app/... ./internal/core/quota/... ./internal/nexus/...`** sem falhas.
- **PASS — `go test ./...`** suíte completa do repositório: 0 falhas.
- **Escopo:** validação local do código; não houve instalação, commit ou publicação. Release permanece **NO_GO**.

## 2026-11-25 — Roteamento de provedores só por instrução explícita

- **PASS — Suítes Go relacionadas:** `unset NEXUS_REAL_HOME AI_REAL_HOME USERPROFILE CODEX_HOME; go test ./internal/nexus ./internal/app ./internal/control/web -count=1` — `internal/nexus` (116,550s), `internal/app` (22,794s) e `internal/control/web` (75,077s).
- **PASS — Lint Go direcionado:** `golangci-lint run --build-tags=gtk3 ./internal/nexus ./internal/app ./internal/control/web` — 0 issues.
- **PASS — Formatação/diff:** `gofmt` nos dois arquivos Go alterados e `git diff --check` sem erros.
- **Cobertura de regressão:** casos de menção incidental, escolha de ferramenta em primeira pessoa, negação e instrução explícita (“I want you to use Cursor”) em `registered_provider_routing_test.go`.
- **Escopo da evidência:** validação local do código; não houve instalação, commit ou publicação.

## 2026-11-26 — Quotas (tiering + `:balanced` paralelo), catálogo único, histórico cross-account e paridade CLI/TUI/Web

- **PASS — Web (`quality:full` + E2E):** `npm --prefix web run quality:full` PASS (`check:styles` 6/6 + allowlist + 485 tokens, `format:check` Prettier limpo, ESLint 0 erros, Stylelint limpo, `tsc --noEmit`, 10 testes Node, Vitest **166/166 arquivos / 1.069/1.069 testes** incluindo novos testes de tiering/ranking em `usageModel.test.ts` e `directSessionModel.test.ts`, e `node scripts/build.mjs`). `npm --prefix web run test:e2e:capacity` PASS (`auth, CSRF, quota, incidents, external usage, CSV`).
- **PASS — Governança e higiene:** `node scripts/verify-release-docs.mjs`, `node scripts/verify-agent-workspace-evidence-map.mjs` (48 capabilities, 97 cláusulas), `node scripts/verify-agent-workspace-v1.mjs` e `git diff --check` PASS.
- **PASS — Go (`go vet` + `-race` direcionado):** `go vet ./...` limpo; `go test -race -count=1` (com `NEXUS_REAL_HOME=""`, `GOCACHE=/tmp/nexus-quota-gocache`, `GOFLAGS=-buildvcs=false`) PASS em `./internal/core/provider/...`, `./internal/core/historysync/...`, `./internal/core/quota/...`, `./internal/core/scheduler/...`, `./internal/profile/...`, `./internal/app/...`, `./internal/control/driver/...`, `./internal/control/web/...`, `./internal/tui/...`, `./internal/core/provider/adapters/{agy,claude,codex,cursor,gemini,opencode}` e `-run "TestUsageCatalogAndProjectionParityExcludesGhosts|TestRecommend" ./internal/nexus`.
- **HISTÓRICO — Suíte ampla `go test -count=1 ./...`:** a execução anterior identificou falso positivo em `TestResolveRegisteredProviderPreferenceDoesNotRouteIncidentalOrNegatedProviderMentions`; o caso foi corrigido e validado nesta entrega (seção 2026-11-25 acima). Na execução paralela combinada com `-race`, `internal/nexus` também atingiu o timeout de 10m em `TestEffectiveAgentState` (validado isoladamente em `-count=1` e nos testes focados `-race`).
- **Estado:** sem `git commit`, `git push`, `make install-local` ou reinício do servidor Web/Desktop/HUD; release permanece **NO_GO**.

## 2026-11-25 — Continuidade de histórico entre homes

- **PASS — `make quality`:** `format-check`, ESLint/Stylelint/TypeScript, `golangci-lint` (0 issues), suíte Go completa, Vitest 166/166 arquivos e 1.067/1.067 testes, contrato de versão.
- **PASS — build isolado:** Web de `HEAD` limpo mais somente os patches de continuidade e binário Nexus v1.0.1 concluídos, sem empacotar as alterações NEX 2.0 não relacionadas do worktree.
- **PASS — testes direcionados:** descoberta AGY no SQLite read-only e fallback, leitura de chats Cursor, integração dos chats Cursor nos agregadores, seleção de sessão por harness/perfil, retomada Codex e seleção TUI.
- **PASS — integridade:** `gofmt` nos arquivos Go alterados e `git diff --check` sem erros após validação final.
- **PASS COM LIMITE — validação nativa:** `--continue` em `kiveromegasistemas` e `kivervinicius-gmail` abriu a mesma sessão do workspace `/projetos/nexus`. O CLI do segundo perfil avisou que a conversa já estava aberta em outra instância. Nenhum prompt foi enviado; os processos iniciados para o teste foram encerrados.
- **PASS — instalação CLI local:** instalado atomicamente em `/home/desenvolvedor/.local/bin/nexus` e no caminho prioritário `/home/desenvolvedor/.local/share/ai-manager/profiles/codex/kivergmail/home/.local/bin/nexus`; ambos reportam v1.0.1 @ `9afd68d2`, SHA-256 `154b094d868f69db7ee65dbe07d76fe8a4b4b4ce9f8690eb86f74d5eff260985`. Backups ficam em `/home/desenvolvedor/.local/share/nexus-install-backups/20261126/session-continuity/`. Desktop/HUD não foram atualizados.
- **Estado:** sem commit ou push; build e instalação local não certificam homologação/publicação.

## 2026-11-25 — Fix Browser E2E + Nex 2.0 (default true) + IAPro-SDK main + #229/#230/#231

- **PASS (5 Browser E2Es do CI fix em `3c85e7af`):** `test:e2e:surface`, `test:e2e:composer-spine`, `test:e2e:composer-vague-spine`, `test:e2e:composer-themes` e `test:e2e:device-preview` PASS.
- **PASS (Nex 2.0 default-on em `523e70cb`):** `e2e-nex-v2-lab.mjs`, `e2e-nex-v2-presence.mjs` (100 ciclos), `e2e-nex-v2-guardian.mjs`, `e2e-nex-v2-assistant.mjs` e `test:e2e:hud` PASS (`0` pageErrors/consoleErrors/requestFailures).
- **PASS (Web `quality:full` final):** `check:styles` (6/6 + allowlist + 485 tokens), Prettier, ESLint (**0 erros/0 warnings**), Stylelint, `tsc --noEmit`, 10 testes Node, Vitest **166/166 arquivos (1.067/1.067 testes, incluindo `terminalLinks.test.ts`)** e `node scripts/build.mjs`.
- **PASS (Go & Segurança após última edição):** `go vet -tags=gtk3 ./...`, `golangci-lint run --build-tags=gtk3 ./...` (**0 issues**); com `NEXUS_REAL_HOME=""`: `internal/core/provider/adapters/{agy,claude,codex,gemini}`, `internal/core/quota`, `internal/core/scheduler`, `internal/core/provider/spec`, `internal/desktop/...`, `cmd/nexus-hud/...`, `internal/control/driver/...`, `internal/control/web/...` e `internal/runtime/...` (`-race -count=1`, obs.: `TestRunInteractiveProvidesTTYAndForwardsInput` apresentou 1 falha intermitente por race entre `done` e drenagem do PTY em `task-413`, passando nas demais execuções `-race -count=1`); `internal/nexus` focado (`TestAdvancedFeature|TestNexV2|TestNex|TestModelCatalog|TestEvaluateNexSpendGuard|TestBuildNexContextSummary`) PASS.
- **PASS (Contratos, NEX & E2E agy/golden):** `make version-check` (`1.0.1`), `verify-release-docs.mjs`, `verify-agent-workspace-{v1,evidence-map,profiles}.mjs`, `verify-nex-visual.mjs`, `verify-nex-identity-lock.mjs` (`FROZEN`), `verify-nex-release-readiness.mjs` (`BLOCKED 2/11`), `e2e-terminal-golden-replay.mjs` (`exact_match: true`, `console_errors: 0`), e sonda Playwright ao vivo do `agy` (`1.5.17`) em `TerminalPane` + `AgentTerminal` (`AGYDriver`).

## 2026-11-25 — Fechamento Opção B (`iapro-sdk-quota`) + Wave 5 + Hardening de Build/E2E

- **PASS (Web `quality:full`)** — `npm --prefix web run quality:full`: `check:styles` (6/6 testes + allowlist + 0 regressões de tokens), `format:check` (Prettier), `lint` (ESLint **0 erros e 0 warnings**, após correção em `FlowRunSurface.tsx:122` e `WorkspaceProvider.tsx:138`), `lint:styles` (Stylelint), `typecheck` (`tsc --noEmit`), 10 testes Node, Vitest **159/159 arquivos (1.041/1.041 testes)** incluindo `composerFlowFlag.test.ts` e `OptionalFeaturesPanel.test.tsx`, e build (`web/dist`).
- **PASS (Go completo + `-race`, `golangci-lint` & `govulncheck`)** — `gofmt -l internal/ cmd/` vazio; `go vet -tags=gtk3 ./...` limpo; `golangci-lint run --build-tags=gtk3 ./...` **0 issues**; `govulncheck -tags=gtk3 ./...` **0 vulnerabilidades**; `go test -tags=gtk3 -race -count=1 ./...` verde em **todos** os pacotes do repositório (incl. reexecução `-race` pós-edição em `./internal/nexus -run 'Test.*Notification'` e `./internal/core/provider/spec`). Obs.: executado com `replace github.com/IAPro-Community/IAPro-SDK => ../worktrees/iapro-sdk-quota` em `go.mod` e `-mod=readonly`.
- **PASS (Playwright E2Es)** — `npm --prefix web run test:e2e:stale-chunks`, `npm --prefix web run test:e2e:hud` (com `composerFlow: true` + `NEX_PROACTIVITY`), `npm --prefix web run test:e2e:smart-layouts` e `npm --prefix web run test:e2e:workspace-snapshots`.
- **PASS (Contratos & NEX)** — `go run ./scripts/verify-version-contract.go .` (`1.0.1`), `node scripts/verify-feature-catalog.mjs` (36 mapeamentos), `node scripts/verify-agent-workspace-v1.mjs` (48 capabilities), `node scripts/verify-agent-workspace-evidence-map.mjs` (48 capabilities / 97 cláusulas), `node scripts/verify-nex-visual.mjs`, `node scripts/verify-nex-identity-lock.mjs` (`NEX-ID-v1`, `FROZEN`) e `node scripts/verify-nex-release-readiness.mjs` (`BLOCKED 2/11`, esperado enquanto pendentes gates externos).
- **PASS (Make & Instalação local + Smoke HTTP isolado)** — `make -n install-local` validado sem mutação de `/home/desenvolvedor/.local/bin/*`; `make install-local` compilou e sincronizou atomicamente `nexus`, `nexus-desktop` e `nexus-hud` (`v1.0.1` @ `50ae5150`, build `2026-11-25T15:54:13Z`); `bash -n scripts/restart-web.sh` + invocação de `restart-web.sh` limpos após fix do `case`; smoke HTTP isolado validou gzip/`no-cache`/`immutable`/404/`health`.
- **BLOCKED (externo) & NO_GO release** — `node scripts/docs-verify.mjs` falha enquanto houver alterações Web não commitadas (requer SHA commitado + recaptura visual); `gh auth status` reporta token expirado (`gh auth login -h github.com`), bloqueando push de `feat/quota-tiering-registry` em `IAPro-SDK` e remoção do `replace` em `go.mod`; sem captura visual / CI no SHA publicado nem ensaio real do maestro.

## 2026-11-25 — Conciliação Track 1 + Track 3 (IAPro-SDK)

- **PASS (Web)** — `npm --prefix web run quality:full`: check de estilos, Prettier (incluindo `web/src/api.ts`), ESLint (0 erros, 2 warnings preexistentes em `FlowRunSurface.tsx:122` e `WorkspaceProvider.tsx:138`), Stylelint, TypeScript, Node tests, Vitest 158 arquivos / 1.038 testes (incluindo `featureAnnouncements.test.ts` e `featureTourAnchors.test.ts` atualizados para `web/src/i18n/locales/*.ts`) e build (`web/dist`).
- **PASS (E2Es)** — `GOCACHE=/tmp/nexus-reconcile-gocache GOFLAGS=-buildvcs=false`: `npm --prefix web run test:e2e:stale-chunks`, `npm --prefix web run test:e2e:capacity` e `npm --prefix web run test:e2e:workspace-snapshots`.
- **PASS (Go build/vet/tests)** — `go mod verify`, `gofmt -l` vazio em todos os `.go` modificados/novos, `go build ./...`, `go vet ./...`; `go test -count=1 ./...` PASS em todos os pacotes exceto `internal/conversation` (que falhou por leitura de `USERPROFILE` do sandbox do agente) e, após ajuste hermético em `internal/conversation/conversation_test.go`, `go test -count=1 -v ./internal/conversation` PASS (`0.029s`).
- **PASS (Go -race focado)** — `go test -race -count=1` nos 11 pacotes conciliados (`internal/app`, `internal/core/config`, `internal/core/provider/spec`, `internal/core/provider/adapters/codex`, `internal/core/quota`, `internal/core/scheduler`, `internal/nexus/capacitymonitor`, `internal/nexus/runner`, `internal/control/web`, `internal/runtime`, `internal/profile`).
- **PASS (contratos & NEX)** — `go run ./scripts/verify-version-contract.go`, `node scripts/verify-release-docs.mjs`, `node scripts/verify-agent-workspace-evidence-map.mjs` (48 capabilities / 97 cláusulas), `node scripts/verify-agent-workspace-v1.mjs`, `node scripts/verify-nex-visual.mjs`, `node scripts/verify-nex-identity-lock.mjs` (`NEX-ID-v1`, `FROZEN`) e `git diff --check`.
- **BLOCKED / NO_GO** — `node scripts/verify-nex-release-readiness.mjs` reporta `BLOCKED (2/11 gates) ; public site: false`; `docs-verify` segue dependente de recaptura visual no SHA publicado; sem commit/push/instalação.

## 2026-11-25 — chunks Web desatualizados

- **PASS** — `npm --prefix web run quality:full`: check de estilos, Prettier, ESLint (2 warnings preexistentes, 0 erros), Stylelint, TypeScript, Node tests, Vitest 158 arquivos/1.038 testes e build.
- **PASS** — `GOCACHE=/tmp/nexus-go-cache go test ./internal/control/web ./internal/desktop`; cache compartilhado padrão negou permissão na primeira tentativa, cache isolado passou.
- **PASS** — `GOCACHE=/tmp/nexus-go-cache go test ./internal/nexus -run TestDeleteProjectWithLiveAgentsRefuses -count=1`; a proteção de exclusão com runtime ativo continua vigente.
- **PASS** — `GOCACHE=/tmp/nexus-go-cache npm --prefix web run test:e2e:stale-chunks`: recarga de workspace, 404 para hash antigo sem HTML e exclusão de projeto fixture sem runtimes.
- **PASS (install smoke)** — `make install-local`; versão 1.0.1, metadata `91752a84`; `GET /` = 200; chunk ausente = 404 `text/plain`. Binário anterior preservado em `.local/share/nexus-install-backups/20261125T024000Z/profile/nexus`.
- **PASS** — `git diff --check`; bundle SW gerado com cache `nexus-shell-fe9410ec3da350c3`.
- **Limite** — instalação e evidência são locais sobre árvore modificada; não equivalem a homologação no SHA publicado. Release NO_GO permanece.

## 2026-11-24 — Conciliação remota e instalação local

- **PASS (rebase)** — branch local agora contém `origin/release/v1.0.0` até `8d1f1592` mais o commit local de snapshots reaplicado como `91752a84`; divergência final 1/0. Conflitos resolvidos em `DEV/HANDOFF.md` e `DEV/SPECS/ACTIVE.md`; alterações não commitadas foram restauradas do stash de segurança.
- **PASS (web/go)** — `npm --prefix web run quality:full`: 157 arquivos Vitest, 1.035 testes e build; E2E de capacidade PASS; Go direcionado e `go build ./...` PASS; `git diff --check` PASS. ESLint reportou 2 warnings, sem erros.
- **PASS (install)** — `make install-local`; binário em `~/.local/bin/nexus`, `version --json` = 1.0.1 / commit `91752a84`; Web reiniciada no PID `459675`; `GET http://127.0.0.1:13000/` respondeu HTTP 200.
- **NO_GO release** — sem CI/homologação visual vinculada ao SHA publicado; nenhum push realizado.

## 2026-11-24 — Categorias e política de notificações nativas

- **PASS (Web quality/build)** — `npm --prefix web run quality:full`: arquitetura/allowlist de estilos, Prettier, ESLint (0 erros; 1 warning preexistente em `FlowRunSurface.tsx:122`), Stylelint, TypeScript, testes Node, Vitest 157/157 arquivos e 1.032/1.032 testes; build concluído.
- **PASS (API E2E)** — `GOCACHE=/tmp/nexus-go-build npm --prefix web run test:e2e:capacity`: autenticação, CSRF, preferências de categoria, quota, incidentes e CSV.
- **PASS (Go)** — `go build ./...`; pacotes `internal/control/notify`, `internal/nexus/store`, `internal/control/web`, `internal/control/host`; testes focados de categorias, PATCH, migração e missão.
- **KNOWN FAIL (suíte ampla Go)** — `TestMigrateMemoryHappyPathLatchesGate` e `TestRecoverMemoryMigrationResumesInterruptedOperationWithoutDuplicates` falham esperando `InstallCount=1` e recebendo 4/5 devido ao INSTALL já existente no estado local. Sem arquivos de migração de memória alterados; não reproduzido nos testes focados desta tarefa.
- **NO_GO release** — UI alterada sem E2E visual no SHA publicado; falta recaptura/evidência vinculada ao SHA exato. Sem alegação de homologação.

## 2026-11-24 — Registro de missão e plano de continuidade

- **PASS** — candidato isolado verificado em disco: SHA-256 `38a918264021ec306c5efca4ab4ce16d550ef7f9de7c215ee1f5c7e3f883e945`; `version` reporta Nexus 1.0.0, Linux amd64, Go 1.26.11, metadata `6c322427`.
- **PASS** — `git diff --check`; plano completo restaurado em `DEV/SPECS/RELEASE_FINALIZATION_PLAN.md`, incluindo ensaio do maestro e fases 2–5. HANDOFF/ACTIVE/INDEX apontam ao documento.
- **BLOCKED** — `make docs-verify` falha por manifests visuais stale para arquivos Web locais modificados (inclui Workspace Snapshots, `WorkspaceSurfaceHost`, HUD e `AgentTerminal`). Não foram geradas capturas sintéticas para mascarar o estado; requer QA visual e recaptura vinculada ao SHA correto.
- Sem OAuth confirmado, quota real, geração ou handoff entre duas contas. Release permanece **NO_GO**.

## 2026-11-24 — Workspace Snapshots UI + restore sem relaunch

- **PASS (focused UI/service)** — Vitest: `WorkspaceLayoutService.test.ts`, `WorkspaceSnapshotsControl.test.tsx`, `featureAnnouncements.test.ts`, `featureReveal.test.ts`, `featureTour.test.ts`, `featureTourAnchors.test.ts` e `tourTargets.test.ts`; 7 arquivos, 51 testes.
- **PASS (browser E2E)** — `GOCACHE=/tmp/opencode/go-build GOFLAGS=-mod=readonly npm --prefix web run test:e2e:workspace-snapshots`: UI salvou/listou/restaurou/excluiu; restore com runtime ativo e `STOPPED` manteve o contador de launches em 1 e o runtime ID; tour compartilhado abriu no escopo do projeto; segundo projeto não herdou snapshots; dialog/viewport móvel passou a 390 px.
- **PASS (web quality)** — `npm --prefix web run quality`: check de estilos, Prettier, ESLint, Stylelint, TypeScript, testes Node e Vitest; 154 arquivos Vitest / 1.013 testes. ESLint reportou 1 warning preexistente em `FlowRunSurface.tsx:122`, sem erros.
- **PASS (contrato/evidence map)** — `node --test scripts/verify-agent-workspace-evidence-map.test.mjs scripts/verify-agent-workspace-v1.test.mjs scripts/tests/agent-workspace-doc-sync.test.mjs` 16/16 (mapa 4/4); `node scripts/verify-agent-workspace-evidence-map.mjs` estruturalmente válido (48 capabilities, 97 cláusulas, 0 certificadas); `node scripts/verify-agent-workspace-v1.mjs` exit 0.
- **PASS (integridade local)** — `git diff --check`; o build web executado pelo E2E concluiu.
- **Limite** — a árvore foi testada localmente antes da entrega, baseada em `37d488a52285555eeb58a916a30762f840827436`; a evidência local não certifica o SHA externo. `workspace-snapshots.verification=pending`, coverage `unverified`, release **NO_GO**.
- **Ambiente/ajustes** — E2E final passou com `GOCACHE=/tmp/opencode/go-build`; fixture não habilita o centro global de novidades, então a prova usa o FeatureTour local compartilhado. O cache Go compartilhado também negou permissão na primeira tentativa; a execução isolada passou.

## 2026-11-24 — Hosted exact-SHA matrix e assemble verdes

- **PASS (GitHub Actions)** — run `45442865742`, SHA `37d488a52285555eeb58a916a30762f840827436`: Linux amd64, Windows amd64, macOS arm64, macOS intel e `Hosted cross-platform matrix seal` concluíram `success`; `publish` `skipped`.
- **PASS (registros)** — artifacts exatos: `nexus-v1-workspace-acceptance-linux-amd64-37d488a52285555eeb58a916a30762f840827436`, `nexus-v1-workspace-acceptance-windows-amd64-37d488a52285555eeb58a916a30762f840827436`, `nexus-v1-workspace-acceptance-macos-arm64-37d488a52285555eeb58a916a30762f840827436`.
- **PASS (assemble)** — workflow executa `node scripts/workspace-acceptance-e2e.mjs assemble` com SHA alvo e os três JSONs; seal produziu `hosted-cross-platform-proof-37d488a52285555eeb58a916a30762f840827436` (digest `sha256:b7f621dccf8174e6fc3d4071b4dfc483c05adf9d2607a73a98988e662c56f9a7`).
- **Limite** — hosted prova plataforma, não assinatura, hardware, aceite externo nem certificação; release **NO_GO**.

## 2026-11-24 — Matriz hospedada `fa8e13e6`: Windows reducede a um único teste

- **PASS (hospedado)** — Linux amd64 `success`, macOS intel `success`; `internal/control/launcher`, `internal/control/web`, `internal/core/provider/adapters/agy` e `internal/core/provider/adapters/codex` sem falhas no Windows.
- **FAIL (hospedado)** — `internal/nexus`: `TestMissionFailoverCostObservationAttributionFollowsExecutingRuntime`; a fixture de 429 casava por substring de `CODEX_HOME` e no Windows o runtime não publica esse caminho.
- **CANCELLED (hospedado)** — macOS arm64 `cancelled` pelo runner, sem log; não é falha de código observada.
- **PASS (local)** — `go test -count=1 -run 'TestMissionFailoverCostObservationAttributionFollowsExecutingRuntime' ./internal/nexus` PASS após casar por `AI_PROFILE`.
- **PENDENTE** — nova matriz hospedada com os três registros e `assemble`; aceite externo e assinatura continuam com o maestro. Release **NO_GO**.

## 2026-11-24 — Matriz hospedada `0c0e7586`: macOS verde, Windows corrigido localmente

- **PASS (hospedado)** — Linux amd64, macOS arm64 e macOS intel concluíram `success` no run `45416597909`; o seal falhou apenas porque o Windows não produziu registro.
- **FAIL (hospedado, Windows)** — `internal/control/launcher` (modo POSIX do envelope de browser), `internal/control/web` (`nexus.db` aberto no cleanup de 3 testes e comparação literal do worktree), `internal/core/provider/adapters/agy` (fixture bash), `internal/core/provider/adapters/codex` (URI `file:C:/...` opaca deixava o índice SQLite sem títulos), `internal/nexus` (branch 429 da fixture de failover não casava no Windows).
- **PASS (local, após correções)** — `go test -count=1 ./internal/core/provider/adapters/agy` PASS; `go test -count=1 ./internal/core/provider/adapters/codex` PASS; `go test -count=1 -run 'TestBrowserLaunchEnvelopeTransportsOnlyScopedRuntimeEnvironment' ./internal/control/launcher` PASS; `go test -count=1 -run 'TestAttachmentUploadRoundTrip|TestNexConversationEndpointRequiresAuthCSRFAndScopes|TestNexAssistantDeterministicChatPersistsWhenOptedIn' ./internal/control/web` PASS; `go test -count=1 -run 'TestMissionFailoverCostObservationAttributionFollowsExecutingRuntime' ./internal/nexus` PASS; `go test -count=1 -run 'TestTwoAgentsTwoClientsAttentionScenario' ./internal/control/web` PASS.
- **PENDENTE** — nova matriz hospedada com os três registros `workspace-acceptance-*.json` e `assemble`; aceite externo e gates de assinatura continuam com o maestro. Release **NO_GO**.

## 2026-11-24 — Portabilidade hospedada (macOS + Windows) corrigida localmente

- **PASS (macOS)** — `go test -count=1 -run 'TestGetAccountInfoContextStopsSlowCursorAuthenticationProbe|TestCursorAuthProbeFixture' ./internal/profile` PASS; `go test -count=1 -run 'TestTwoAgentsTwoClientsAttentionScenario' ./internal/control/web` PASS.
- **PASS (Windows)** — `go test -count=1 ./internal/core/memoryrecovery` PASS; `go test -count=1 -run 'TestRecoverMemoryMigrationResumesInterruptedOperationWithoutDuplicates|TestMigrateMemoryExportFailureLeavesNoDuplicatesAndNoGate' ./internal/nexus` PASS; fixtures portáveis exercitadas em `TestSelectedSkillsReachAnIsolatedProviderSession`, `TestMissionFailoverCostObservationAttributionFollowsExecutingRuntime`, `TestStartDispatchExplicitMissionForAtomicFixUsesSingleWorkPlanAndMissionPackage` e `TestRefreshUsageSnapshotDiscardsMidFlightAccountSwitch`, todas PASS; `go test -short ./internal/profile ./internal/core/provider/authcopy` PASS.
- **PASS (ci local)** — `go build ./...`, `go vet ./internal/testutil/... ./internal/testutil/fixturecli/... ./internal/nexus/store`, `gofmt -l` vazio.
- **FAIL anterior (não repetir sem evidência)** — matriz hospedada `7ef578a8`: macOS arm64/intel e Windows falharam em `go test -count=1 ./...`; Linux passou. Logs em `job-138498353516` (Windows), `job-138498354152` (arm64), `job-138498353784` (intel).
- **PENDENTE** — nova matriz hospedada no SHA final com os três registros `workspace-acceptance-*.json`, `assemble` e reauditoria do mapa. Release **NO_GO**.

## 2026-11-24 — Lane A `agent-timeline` aceita no SHA exato `5a3e8091`

- **SHA publicado** — `origin/release/v1.0.0` @ `5a3e80915f44cda219d30641d70a2d484887bca1`; implementação `4e564078`..`52ce3086`; capturas automáticas `502e9aae`. Ambiente: Linux self-hosted `nexus-ci`.
- **PASS (`ci.yml`)** — 14 jobs verdes: Frontend (format/lint/styles/typecheck/unit/build), Linux E2E, Security, Release configuration, Cross-platform compile guard, Documentation visual capture evidence, Browser E2E/Axe/visual smoke, Desktop Linux (Wails v3), GoReleaser Snapshot, Smoke DEB install; macOS/Windows native jobs continuam `skipped`.
- **PASS (registro de aceite)** — `workspace-acceptance-linux-amd64.json` do artefato `nexus-v1-workspace-acceptance-5a3e8091…` traz `sourceSha` igual ao SHA exato: 48 capabilities, 47 `passed`, 1 `blocked` (`cross-platform-exact-sha`), 0 `failed`; `agent-timeline` `passed` via `vitest:web/src/app/activityModel.test.ts` e `go:internal/nexus`.
- **FAIL não regressivo** — `Windows beta.10 homologation` falha em `internal/app` (`UNKNOWN_JOURNAL_ENTRY` no memory-migrate) também em `36141297`, `ad25230f`, `0fee7bda`, `bd10e592` e `9755514f`; preexistente, fora do escopo desta onda.
- **PASS (local, pré-push)** — `bun run verify` com 10/10 verificações; 153 arquivos/1005 testes Vitest; `golangci-lint` limpo; `go test` nos 4 pacotes afetados; `docs-verify` 255 arquivos.
- **PENDENTE** — aceite externo por capability e prova nativa Windows/macOS; release **NO_GO**.

## 2026-11-24 — Lane A `agent-timeline` auditada

- SHA local: `release/v1.0.0`; implementação `4e564078`..`a16f1f61` (não publicado). Responsável: orquestrador. Ambiente: Linux.
- PASS (`agent-timeline`, backend) — `go test ./internal/nexus ./internal/nexus/store ./internal/control/events ./internal/control/web -count=1` PASS; `TestEventMetadataRecorderPersistsTimelineIdentity` prova persistência de source, runtime, runtime generation, Agent, projeto e correlação, inclusive resolução de linha legada sem source; testes Director existentes PASS.
- PASS (frontend) — Vitest focado 12/12 (`activityModel`, `featureAnnouncements`, `featureReveal`, `tourTargets`); `npm --prefix web run typecheck` PASS; ESLint e Prettier focados limpos; `git diff --check` limpo.
- PASS (contrato) — `node scripts/verify-agent-workspace-evidence-map.mjs` exit 0 (48 capabilities, 97 cláusulas, 0 certificadas); testes do mapa 4/4; `node scripts/verify-agent-workspace-v1.mjs` exit 0. Estado: 37 capabilities com todos os critérios `audited` (74/97 cláusulas); contrato 37 `present` / 10 `partial` / 1 `missing`.
- PASS (build) — `go build ./...` e `go vet` (nexus/control) limpos com `GOCACHE=/tmp/opencode/go-build`; `gofmt -l` vazio.
- PENDENTE — commits/push desta onda, CI/recaptura e `workspace-acceptance-linux-amd64.json` do SHA exato final; aceite externo depende do maestro. Release **NO_GO**.

## 2026-11-24 — Lane A `quick-switcher` auditada

- SHA publicado: `origin/release/v1.0.0` @ `e814f68b`; implementação `bd10e592`, evidence map `e814f68b`. Responsável: orquestrador. Ambiente: Linux + Chromium local.
- PASS (`quick-switcher`, escopo) — `GOCACHE=/tmp/opencode/go-build GOFLAGS=-mod=readonly npm --prefix web run test:e2e:smart-layouts` PASS: paleta lista superfícies reais via `~`, lista cresce após segundo PTY, comando ativa superfície existente, zero Agents/shells adicionais; Ctrl+K, foco inicial, focus trap e restauração do opener passam em desktop e 390px; palette não cria overflow horizontal próprio.
- PASS (frontend) — `npm --prefix web run typecheck` PASS; ESLint focado `src/app/NexusWorkspaceApp.tsx` sem erros, 1 warning preexistente em `web/src/features/work/FlowRunSurface.tsx`; Prettier e `git diff --check` limpos.
- PASS (contrato) — `node scripts/verify-agent-workspace-evidence-map.mjs` exit 0 (48 capabilities, 97 cláusulas, 0 certificadas); `node --test scripts/verify-agent-workspace-evidence-map.test.mjs` 4/4; `node scripts/verify-agent-workspace-v1.mjs` exit 0 (scope 48, certification pending). Estado: 35 capabilities com todos os critérios `audited` (72/97 cláusulas); contrato 36 `present` / 11 `partial` / 1 `missing`.
- PENDENTE — CI e `workspace-acceptance-linux-amd64.json` do SHA exato final ainda não coletados; aceite externo por capability e lanes B–F dependem do maestro. Release **NO_GO**.

## 2026-11-24 — Lane A `mission-observatory` auditada

- SHA local: `release/v1.0.0` @ `bb3f9d5a` (owner `5d83fc40`, E2E `410e626f`, evidence map `00fa18de`, contrato `b878bdc8`, lint `bb3f9d5a`); `origin/release/v1.0.0` = `714c8dae` até o push desta linha. Responsável: orquestrador. Ambiente: Linux + Chromium local.
- PASS (`mission-observatory`) — `GOCACHE=/tmp/opencode/go-build GOFLAGS=-mod=readonly npm --prefix web run test:e2e:mission-attention` PASS: Mission MAESTRO read-only, zero ações mutáveis, dependência/capsule/receipt/arquivo visíveis e navegação ao terminal do Agent no mesmo workspace. `npm --prefix web run typecheck` PASS.
- PASS (ownership backend) — `GOCACHE=/tmp/opencode/go-build GOFLAGS=-mod=readonly go test ./internal/nexus/runner ./internal/nexus/store -run 'TestMissionRunnerRefusesMaestroOwnedRunForEveryLocalMutation|TestCoordinationFailsClosedForUnknownExecutionOwner|TestExecutionOwnerIsImmutableAndDefaultsToNexus|TestMissionRunExecutionOwnerPersistsAndIsImmutable' -count=1` PASS.
- PASS (contrato) — evidence map com 2 critérios `audited`; contrato de `partial` para `present`, `verification: pending`; doc de aceite sincronizado. `verify-agent-workspace-evidence-map.mjs` exit 0 (48/97, 0 certificadas); testes do mapa 4/4; `verify-agent-workspace-v1.mjs` exit 0. Estado: 33 capabilities com todos os critérios `audited` (68/97 cláusulas); contrato 35 `present` / 12 `partial` / 1 `missing`.
- PASS (registro Linux exato anterior) — SHA `714c8dae87d8f124fe513976dfb1e2131098a503`: `workspace-acceptance-linux-amd64.json` com 47 `passed`, 1 `blocked` (`cross-platform-exact-sha`), 0 `failed`; Linux E2E e smoke verdes.
- FIX (CI anterior) — `ci.yml` `45325848046` falhou somente em ESLint `no-control-regex` em `web/src/features/voice/terminalVoice.ts`; `bb3f9d5a` substitui regex por inspeção de code point, preserva negação de controles, e lint agora passa com 1 warning preexistente.
- PENDENTE — push do lote e CI do SHA novo; `workspace-acceptance-linux-amd64.json` desse SHA exato ainda não coletado; aceite externo por capability e lanes B–F dependem do maestro. Release **NO_GO**.

## 2026-11-24 — Lane A `design-inspect` auditada

- SHA local: `release/v1.0.0` @ `d8f1a664` (evidence map `87a8f8ea`, contrato `d8f1a664`). Responsável: orquestrador. Ambiente: Linux + Chromium local.
- PASS (`design-inspect`) — `npm --prefix web run test:e2e:browser-design-inspect` PASS: DOM/estilos/crop mascarado, Activate read-only, uma única entrega ao Agent explicitamente escolhido, `start_if_needed=false` e zero starts.
- PASS (sanitização) — `go test ./internal/browsercontrol -run 'TestInspectRejectsEmptyOrOversizedSelectorBeforeCDP|TestChromiumDesignInspectOptional|TestMaskDesignCropOpaqueMasksSensitiveRect' -count=1` PASS: seletor vazio/oversized recusado antes do CDP, email redigido e crop sensível mascarado.
- PASS (contrato) — evidence map com 2 critérios `audited`; contrato de `partial` para `present`, `verification: pending`; doc de aceite sincronizado. `verify-agent-workspace-evidence-map.mjs` exit 0 (48/97, 0 certificadas); testes do mapa 4/4; `verify-agent-workspace-v1.mjs` exit 0. Estado: 32 capabilities com todos os critérios `audited` (66/97 cláusulas); contrato 34 `present` / 13 `partial` / 1 `missing`.
- PENDENTE — CI do push `d8f1a664`; `workspace-acceptance-linux-amd64.json` do SHA exato ainda não coletado; aceite externo por capacidade e lanes B–F dependem do maestro. Release **NO_GO**.

## 2026-11-24 — Lane A `remote-terminal` auditada

- SHA publicado: `origin/release/v1.0.0` @ `9c8d6dfd`; fix de código `4b16c60d`, evidence map `1bdabb7d`, contrato `9c8d6dfd`. Responsável: orquestrador. Ambiente: Linux + runner self-hosted `nexus-ci` em container.
- PASS (`remote-terminal`, escopo) — `go test ./internal/control/web/ -run 'TestAgentTerminal|TestTerminalAttach' -count=1 -v` PASS: viewer recebe 403 no attach por Agent, runtime de outro Agent recebe 404 sem revelar ownership, upgrade WS sem Origin ou com Origin estrangeira recebe 403, lease `CONTROL` continua único.
- PASS (regressão) — `go test ./internal/control/web/ -count=1` PASS (69 s); `go vet ./internal/control/web/` limpo; `gofmt -l internal/control/web/routes_projects_agents.go internal/control/web/desktop_auth_test.go` vazio.
- PASS (contrato) — evidence map `remote-terminal` com 2 critérios `audited`; contrato de `partial` para `present`, `verification: pending`; doc de aceite sincronizado. `node scripts/verify-agent-workspace-evidence-map.mjs` exit 0 (48 capacidades, 97 cláusulas, 95 source+test, 0 certificadas); testes do mapa 4/4; `node scripts/verify-agent-workspace-v1.mjs` exit 0. Estado: 31 capabilities com todos os critérios `audited` (64/97 cláusulas); contrato 33 `present` / 14 `partial` / 1 `missing`.
- PENDENTE — CI do push `9c8d6dfd`; `workspace-acceptance-linux-amd64.json` do SHA exato ainda não coletado; aceite externo por capacidade e lanes B–F dependem do maestro. Release **NO_GO**.

## 2026-11-23 — Lane A `parallel-challenge` auditada

- SHA publicado: `origin/release/v1.0.0` @ `0de2faf6`; SHA local ao fim: `41c9671d` (commits `c7141630`, `c1cfdd41`, `41c9671d`, sobre `0de2faf6`). Responsável: orquestrador. Ambiente: Linux + runner self-hosted `nexus-ci` em container.
- PASS (dispatch real) — `GOCACHE=/tmp/opencode/go-build GOFLAGS=-mod=readonly go test ./internal/nexus -run TestParallelChallengeDispatchesOneSpecificationToIsolatedAgents -count=1` PASS: mesma especificação despachada como dois `MissionRun` para `agent-alpha` e `agent-beta`; cada run executa no próprio worktree Git real (`git init` + marcador + verificação `exit 0` + revisão aprovada) até `COMPLETED_VERIFIED`; `MissionChallengeParticipants` recebe os runs reais e mapeia os dois worktrees isolados; `EvaluatePlanChallenge` ranqueia `agent-alpha`, `agent-beta` com `auto_merge=false`.
- PASS (regressão) — `go test ./internal/nexus -count=1` PASS (117 s); `gofmt -l` vazio em `internal/nexus`.
- PASS (contrato) — evidence map `parallel-challenge` com 2 critérios `audited` (`c1cfdd41`); contrato de `partial` para `present`, `verification: pending` (`41c9671d`); doc de aceite sincronizado. `node scripts/verify-agent-workspace-evidence-map.mjs` exit 0 (48 capacidades, 97 cláusulas, 95 source+test, 0 certificadas); testes do mapa 4/4; `node scripts/verify-agent-workspace-v1.mjs` exit 0. Estado: 29 capacidades com todos os critérios `audited` (62/97 cláusulas); contrato 31 `present` / 16 `partial` / 1 `missing`.
- PENDENTE — CI do push `41c9671d`; recaptura sintética desnecessária (nenhum arquivo em `web/src`); `workspace-acceptance-linux-amd64.json` do SHA exato ainda não coletado; Lanes B–F dependem do maestro. Release **NO_GO**.

## 2026-11-23 — Lane A `agent-groups` auditada

- SHA publicado: `origin/release/v1.0.0` @ `36ffc734`; SHA local ao fim: `467676ea` (commits `78161c8d`, `fd50e8fb`, `467676ea`, sobre `36ffc734`). Responsável: orquestrador. Ambiente: Linux + runner self-hosted `nexus-ci` em container.
- PASS (`agent-groups`, worktree real) — `GOCACHE=/tmp/opencode/go-build GOFLAGS=-mod=readonly npm --prefix web run test:e2e:agent-groups` PASS: `web/scripts/e2e-agent-groups-live-session.mjs` cria repositório Git real + `git worktree add`, usa esse caminho no formulário de grupo da UI e exige que o valor persistido continue ligado ao worktree (`.git` com `gitdir:`); saída `PASS group worktree is a real linked Git worktree`.
- PASS (E2E completo) — dois Agentes com uma geração supervisionada cada; criação de grupo task/worktree/feature pela UI; filtragem por grupo e sem grupo; reordenação persistida por Agent ID; terminal anexa o mesmo `agent_id`/`runtime_id`; 0 POST `/start` adicionais; viewports 1280/768/320/390 sem overflow horizontal; screenshots em `.tempmediaStorage/agent-groups/`.
- PASS (contrato) — evidence map `agent-groups` com 2 critérios `audited` (`fd50e8fb`); contrato de `partial` para `present`, `verification: pending` (`467676ea`); doc de aceite sincronizado. `node scripts/verify-agent-workspace-evidence-map.mjs` exit 0 (48 capacidades, 97 cláusulas, 95 source+test, 0 certificadas); `node --test scripts/verify-agent-workspace-evidence-map.test.mjs` 4/4; `node scripts/verify-agent-workspace-v1.mjs` exit 0. Estado: 28 capacidades com todos os critérios `audited` (61/97 cláusulas); contrato 30 `present` / 17 `partial` / 1 `missing`.
- PASS (CI do push `36ffc734`) — `Publish Nexus documentation` (`45319282209`), `Nexus release Linux smoke (GitHub-hosted)` (`45319282242`) e `Refresh synthetic documentation captures` (`45319282303`) verdes; `ci.yml` (`45319282198`) com `Sanitize` e `Release configuration` verdes, `Linux E2E` em execução, resto em fila.
- FAIL (Windows) — `Windows beta.10 homologation` (`45319282180`) reprovou no job `Windows AMD64 local homologation gates` (ConPTY nativo, #216); bloqueia `cross-platform-exact-sha`.
- PENDENTE — CI do SHA `467676ea`; `workspace-acceptance-linux-amd64.json` do SHA exato ainda não coletado; Lane B (Bridge Maestro), Lane C (NEX 9 gates + aceite visual do owner), Lane D (runner Windows/macOS e chaves), Lane E (2 dispositivos físicos, quota real AGY) e Lane F (48/48 certificadas, tag `v1.0.1`) dependem do maestro. Release **NO_GO**.

## 2026-11-23 — Lane A `agent-command-center` auditada

- SHA local: `release/v1.0.0` @ `70212f0b` (commits `15c7fdd7`, `6aad3bb4`, `d7bcfd20`, `70212f0b`, sobre `f6e009bb`). Responsável: orquestrador. Ambiente: Linux + runner self-hosted `nexus-ci` em container.
- PASS (estado tipado) — `store.AgentCompleted = "COMPLETED"` em `internal/nexus/store/models.go`; `GOCACHE=/tmp/opencode/go-build GOFLAGS=-mod=readonly go test ./internal/nexus -run 'TestAgentApplicationService' -count=1` PASS (0,216 s). `TestAgentApplicationServiceListScopesProjectAndProjectsEffectiveRuntimeState` exige, na listagem por projeto: `RECOVERABLE` para runtime morto, e preservação estruturada de `WAITING`, `FAILED` e `COMPLETED` (sem inferência do texto do CLI).
- PASS (UI) — `web/src/features/agents/AgentsSurface.test.ts` 7/7 (`npx vitest run src/features/agents/AgentsSurface.test.ts`): lista do projeto via `nexus.listAgents(projectId)`, um cartão por Agent (`data-agent-id`), badge apenas de `agent.status` e seleção direta do Agent correto (Terminal e Director); a asserção negativa recusa `output|stdout|last_message|attention_reason` no cálculo do status do cartão.
- PASS (contrato) — evidence map com 2 critérios `audited` (`d7bcfd20`); contrato `agent-command-center` de `partial` para `present`, `verification: pending` (`70212f0b`); doc de aceite sincronizado. `node scripts/verify-agent-workspace-v1.mjs` exit 0 ("scope 48, certification still pending"); `node scripts/verify-agent-workspace-evidence-map.mjs` exit 0 (48 capacidades, 97 cláusulas, 95 source+test, 0 certificadas); `node --test scripts/verify-agent-workspace-evidence-map.test.mjs` 4/4. Estado: 27 capacidades com todos os critérios `audited` (59/97 cláusulas); contrato 29 `present` / 18 `partial` / 1 `missing`.
- PASS (web/Go) — `npm --prefix web run typecheck` limpo; `npx prettier --check src/features/agents/AgentsSurface.test.ts` limpo; `gofmt -l internal/nexus/store/models.go internal/nexus/agent_application_test.go` vazio.
- EM CURSO (CI `f6e009bb`, run `45318330774`) — `Sanitize self-hosted workspace`, `Release configuration` e `Documentation visual capture evidence` verdes; `Linux E2E` em execução; `Frontend`, `Security` e `Cross-platform compile guard` em fila. `Nexus release Linux smoke (GitHub-hosted)` (`45318330751`) verde.
- FAIL→NÃO-CÓDIGO (workflow de docs) — run `45318330781` (`f6e009bb`): upload do artefato `github-pages` concluído e `Publish GitHub Pages` falhou com `Found 0 artifact(s)` — race de API do GitHub.
- FAIL (Windows) — `Windows beta.10 homologation` (`45318330753`) reprovou no job `Windows AMD64 local homologation gates` (ConPTY, #216); bloqueia `cross-platform-exact-sha`.
- PENDENTE — `workspace-acceptance-linux-amd64.json` do SHA exato ainda não coletado; Lane B (Bridge Maestro), Lane C (NEX 9 gates + aceite visual do owner), Lane D (runner Windows/macOS e chaves), Lane E (2 dispositivos físicos, quota real AGY) e Lane F (48/48 certificadas, tag `v1.0.1`) dependem do maestro. Release **NO_GO**.

## 2026-11-23 — Lane A `remote-companion` e `focus-queue` auditadas

- SHA local: `release/v1.0.0` @ `f599dd7f` (commits `852adf2e`, `a6fc62af`, `4bda618d`, `bb5e1b5f`, `f599dd7f`). Responsável: orquestrador. Ambiente: Linux + runner self-hosted `nexus-ci` em container.
- PASS (`remote-companion`, revogação) — `GOCACHE=/tmp/opencode/go-build go test ./internal/control/web/ -run 'TestRemoteDevice' -count=1 -v`: 2/2 PASS. `TestRemoteDeviceRevocationClosesOnlyThatDeviceSession` prova que `RevokeDevice` fecha o watcher da sessão do dispositivo revogado em até 2 s, mantém a sessão do outro dispositivo pareado ativa e permite revogação independente do segundo.
- AUDITADO (`remote-companion`) — critérios 0/1/2 do evidence map agora `audited` (`a6fc62af`) com asserções de vínculo de sessão (`attentionRadarModel.test.ts`, `missionAttentionModel.test.ts`), handover de lease sem relaunch (`internal/control/host/host_test.go`, `qa_test.go`, `internal/control/web/terminal_handoff_authenticated_test.go`), revogação isolada (`devices_test.go`) e convite de uso único/QR (`internal/control/web/access_code_test.go`, `remote_invite_test.go`, `private_origin_test.go`, `web/scripts/e2e-remote-access.mjs`). Contrato de `partial` para `present`, `verification: pending` (`4bda618d`).
- AUDITADO (`focus-queue`) — critérios 0/1 `audited` (`bb5e1b5f`): ordenação por severidade e tempo, dedupe por episódio, exclusão de episódio respondido e claim one-shot durável (`focusQueueModel.test.ts`, `internal/control/registry/attention_claim_test.go`). Contrato de `partial` para `present` (`f599dd7f`).
- PASS (contrato) — `node scripts/verify-agent-workspace-v1.mjs` exit 0 ("scope 48, certification still pending"); `node scripts/verify-agent-workspace-evidence-map.mjs` exit 0 (48 capacidades, 97 cláusulas, 95 source+test, 0 certificadas); `node --test scripts/verify-agent-workspace-evidence-map.test.mjs` 4/4. Estado: 21 capacidades com todos os critérios `audited` (50/97 cláusulas); contrato 15 `present` / 31 `partial` / 2 `missing`.
- FAIL→NÃO-CÓDIGO (workflow de docs) — run `45315356441` (`4bda618d`): `Run actions/upload-pages-artifact@v4` success e `Publish GitHub Pages` falhou com `Found 0 artifact(s)` / `Fetching artifact metadata failed` — race de API do GitHub, sem alteração de código.
- PENDENTE — `Frontend` do CI depende da recaptura sintética no SHA novo (gate `visual manifest is stale`); `workspace-acceptance-linux-amd64.json` do SHA exato ainda não coletado; `Windows beta.10` vermelho (runner ConPTY, #216). Lane B (Bridge Maestro), Lane C (NEX 9 gates + aceite visual do owner), Lane D (runner Windows/macOS e chaves), Lane E (2 dispositivos físicos, quota real AGY) e Lane F (48/48 certificadas, tag `v1.0.1`) dependem do maestro. Release **NO_GO**.

## 2026-11-23 — Lane A `mobile-inbox` auditada: vínculo de sessão e resposta única

- SHA publicado: `origin/release/v1.0.0` @ `44813009` (commits `1b6405f2`, `d49c1beb`, `6a5173d0`, `5abd77a6`, `6142f735`, `44813009`, sobre `5f424f62`). Responsável: orquestrador. Ambiente: Linux + runner self-hosted `nexus-ci` em container.
- PASS (`mobile-inbox`, vínculo de sessão) — `web/src/app/attentionRadarModel.ts` propaga `provider_session_id` e o `response guard` do episódio exato para cada linha acionável; `web/src/nexus/missionAttentionModel.ts` expõe `missionAttentionSessionKey` (mission, project, task, intervention id/version) e `MissionAttentionPanel` usa essa chave no lugar de `mission_id`. Testes: `vitest src/app/attentionRadarModel.test.ts` 10/10 e `src/nexus/missionAttentionModel.test.ts` 5/5.
- PASS (`mobile-inbox`, resposta única) — `attentionResponseEpisodeKey` (runtime + generation + revision + fingerprint + interaction id) é a identidade de push: estável entre reconexões, distinta por revisão/runtime/interação. `vitest src/notifications/attentionDelivery.test.ts src/app/attentionRadarModel.test.ts` 17/17. Evidência do servidor já existente e referenciada no mapa: `internal/control/registry/attention_claim_test.go` (claim durável, `UNCERTAIN` e persistência após restart) e `internal/control/web/handlers_attention_retry_test.go` (retry HTTP reproduz o resultado persistido).
- PASS (contrato) — `mobile-inbox` de `partial` para `present` (`6142f735`), `verification: pending`; doc de aceite sincronizado. `node scripts/verify-agent-workspace-v1.mjs` exit 0 ("scope 48, certification still pending"); `node scripts/verify-agent-workspace-evidence-map.mjs` exit 0 (48 capacidades, 97 cláusulas, 95 source+test, 0 certificadas); `node --test scripts/verify-agent-workspace-evidence-map.test.mjs` 4/4. Estado: 19 capacidades com todos os critérios `audited` (45/97 cláusulas).
- PASS (web) — `npm --prefix web run typecheck` limpo; `prettier --check` limpo nos 7 arquivos web tocados.
- FAIL (CI `768d6593`, run `45314181244`) — job `Frontend` reprovou apenas no step `Verify documentation`: `visual manifest is stale after visual changes since 36f50ad5…: web/src/features/voice/terminalVoice.ts`. Consequência do gate de provenance visual (qualquer mudança em `web/src` fora de testes invalida as capturas). O mesmo gate voltará a reprovar no SHA `44813009` até o workflow `Refresh synthetic documentation captures` recapturar no SHA novo.
- PENDENTE — `Linux E2E` do run `45314181244` ainda em execução; `workspace-acceptance-linux-amd64.json` do SHA exato ainda não coletado; `Windows beta.10 homologation` continua vermelho (runner ConPTY, #216). Lane B (Bridge Maestro), Lane C (NEX 9 gates + aceite visual do owner), Lane D (runner Windows/macOS e chaves), Lane E (2 dispositivos físicos, quota real AGY) e Lane F (48/48 certificadas, tag `v1.0.1`) dependem do maestro. Release **NO_GO**.

## 2026-11-23 — Lane A `change-radar`/`consult-another-agent`/`browser-pane` auditados; lease stale corrigido

- SHA publicado: `origin/release/v1.0.0` @ `fc805351` (commits `503b8a81`, `ecc72433`, `8a227e94`, `2a2f7960`, `2611207c`, `b53f280c`, `dd1b384a`, `fc805351`). Responsavel: orquestrador. Ambiente: Linux + runner self-hosted `nexus-ci` em container.
- PASS (`change-radar`) — `ChangeCollision` expoe `BaseCommits`, `RequiresHumanReview` e `ChangedHunks`; endpoint agrupa arquivos e hunks por worktree; evidence map: 2 criterios `partial` → `audited` (`8a227e94`).
- PASS (`consult-another-agent`) — `ConsultationRequest` + `BuildConsultationStep` com scope/contexto/skills/diff do Maestro, hop unico, read-only e sem acao externa; evidence map: 2 criterios `partial` → `audited` (`2611207c`).
- PASS (`browser-pane`) — `bun test src/app/browserSurfaces.test.ts src/features/browser/BrowserSurface.test.ts`: 15 pass / 0 fail (36 `expect()`); janelas Browser unicas no Workspace OS, frames CDP, sem iframe; evidence map: 2 criterios `partial` → `audited` (`dd1b384a`).
- FAIL→FIX (Linux E2E) — run `45281023085` (`dd1b384a`): `TestTerminalHandoffAuthenticatedClientsShareProcessAndPersistIdentity` reprovou com `provider process received anything other than one leased input: ""`. Causa provada: o frame `lease_acquire` do attach inicial, processado em outra conexao depois do takeover, podia restaurar o escritor antigo e descartar o input do novo controlador. `fc805351` fenceia a lease por epoch monotonico no host e envia o epoch no comando web.
- PASS (fix do lease) — `go build ./internal/control/...`; `go test -race -count=3 ./internal/control/web/ -run '^TestTerminalHandoffAuthenticatedClientsShareProcessAndPersistIdentity$'` verde (2,8 s); `go test ./internal/control/host/` verde (1,4 s); `gofmt -l` vazio nos dois arquivos; `git diff --cached --check` limpo. A suite `internal/control/web` completa com `-race` passou no SHA anterior (101,9 s) — a falha e do runner sob carga.
- PASS (evidence map) — `node scripts/verify-agent-workspace-evidence-map.mjs` exit 0 (48 capacidades, 97 clausulas, 95 source+test, 2 source-only, 0 unmapped, 0 certificadas); `node --test scripts/verify-agent-workspace-evidence-map.test.mjs` 4/4.
- PENDENTE — CI de `fc805351` ainda em execucao; `workspace-acceptance-linux-amd64.json` do SHA exato ainda nao coletado; Lane B (Bridge Maestro), Lane C (NEX 9 gates + aceite visual do owner), Lane D (runner Windows/macOS e chaves), Lane E (2 dispositivos fisicos, quota real AGY) e Lane F (48/48 certificadas, tag `v1.0.1`) dependem do maestro. Release **NO_GO**.

## 2026-11-23 — Lane A `test-matrix` e `review-handoff` com asserção e teste

- SHA publicado: `origin/release/v1.0.0` @ `94bd4329` (commits `ebee6647`, `092510de`, `16dcab93`, `e99bf284`, `b21b32d4`, `fff5f40a`, `94bd4329`). Responsável: orquestrador. Ambiente: Linux + runner self-hosted `nexus-ci` em container.
- PASS (`test-matrix`) — `go test ./internal/nexus/ -run TestEvidenceBundle` 3/3 e suíte completa do pacote `internal/nexus` verde (109,7 s). `runner.VerificationResult.Source` distingue execucao de comando (`command_execution`) de declaracao; a matriz por worktree carrega exit code, SHA, timestamp e logs, e resultado sem provenance permanece nao-PASS com `missing_evidence: command_execution_provenance`. Evidence map: `test-matrix` `partial` → `audited` nos 2 criterios.
- PASS (`review-handoff`) — `go test ./internal/nexus/ -run TestMissionTeam` 7/7. A fase de revisao recebe `ChangedArtifacts` (paths dos agentes) e `ReviewedStepIDs` (passos revisados), depende dos mesmos passos e nao possui paths proprios; a implementacao continua com 2 passos, sem execucao duplicada. Evidence map: `review-handoff` `partial` → `audited` nos 2 criterios.
- PASS (evidence map) — `node scripts/verify-agent-workspace-evidence-map.mjs` exit 0 (48 capacidades, 97 cláusulas, 95 source+test, 2 source-only, 0 unmapped, 0 certificadas); `node --test scripts/verify-agent-workspace-evidence-map.test.mjs` 4/4.
- PASS (release docs) — `node scripts/verify-release-docs.mjs` exit 0 apos sincronizar `docs/legal/THIRD_PARTY_NOTICES.md` com `github.com/gorilla/websocket v1.5.4-0.20240701034025-d67f41855da4`.
- PASS (workflows) — `Nexus release Linux smoke (GitHub-hosted)` success em `94bd4329`; `Publish Nexus documentation` success em `94bd4329` (a falha anterior no run `45270632553` foi race de API do GitHub apos upload bem-sucedido do artefato `github-pages`).
- PENDENTE — CI do SHA `94bd4329` (run `45271602242`) ainda em fila; registro `workspace-acceptance-linux-amd64.json` do SHA final ainda não coletado; Lane B (Bridge Maestro), Lane C (NEX 9 gates, aceite visual do owner), Lane D (runner Windows/macOS nativo), Lane E (2 dispositivos físicos, quota real AGY) e Lane F (48/48 certificadas, tag `v1.0.1`) dependem do maestro. Release **NO_GO**.

## 2026-11-23 — Fixes de CI (race, manifesto visual, CVE) e Lane A `runtime-health`

- SHA publicado: `origin/release/v1.0.0` @ `ca4e1bfd` (commits `84967b97`, `ac66ff48`, `3bd88bc5`, `77e8abaf`, `ab464bb0`, `1e649749`, `ca4e1bfd`). Responsável: orquestrador. Ambiente: Linux + runner self-hosted `nexus-ci` em container.
- PASS (Linux E2E) — run `45259850030` (`ac66ff48`): `Linux E2E (Go 1.26.11)` success após o mutex em `pushWatchCancel` (`84967b97`); antes o mesmo job falhava com `WARNING: DATA RACE` em `push_attention.go:164` vs `server.go:777`.
- PASS (Frontend + captura visual) — mesmo run: `Frontend (Format, Lint, Styles, Typecheck, Unit & Build)` success e `Documentation visual capture evidence` success; antes ambos reprovavam por `visual manifest is stale after visual changes … internal/desktop/hud_detached_test.go`, corrigido em `ac66ff48` (filtro `_test.go`).
- FAIL→FIX (Security) — `govulncheck@v1.7.0` reprovou com `GO-2026-6278` em `github.com/gorilla/websocket@v1.5.3` (PRNG fraco na mask key). `3bd88bc5` eleva para `v1.5.4-0.20240701034025-d67f41855da4`; varredura local em `internal/control/web`, `internal/browsercontrol` e `internal/app`: `No vulnerabilities found`.
- FAIL→FIX (smoke Linux) — run `45264105223` (`ab464bb0`) reprovou com `undefined: ContinuityClaimIDLabel` porque `internal/control/registry/continuity_claim.go` é untracked de outro workstream e não existe no HEAD publicado. `ca4e1bfd` torna o diagnóstico autocontido (rótulos e limite de staleness locais); build e testes em clone limpo do SHA: `go build ./...` OK, `internal/control/registry` e `internal/doctor` verdes.
- PASS (Lane A `runtime-health`) — `DiagnoseRuntimeHealth` devolve lease, PTY, heartbeat, PID e capability de provider por sinal, com `OK`/`UNKNOWN`/`ERROR` e detalhe de evidência; `doctor` expõe os sinais por runtime. Testes: `TestRuntimeHealthReportsUnknownForUnprovableSignals`, `TestRuntimeHealthReportsErrorsWithoutClaimingRecovery`, `TestRuntimeHealthReportsFreshContinuityLease`, `TestRuntimeHealthReportsStaleContinuityLeaseHeartbeat`, `TestBuildTerminalReportExposesRuntimeHealthSignals`. Evidence map: 2 critérios de `runtime-health` `partial` → `audited` (`1e649749`); `verify-agent-workspace-evidence-map.mjs` exit 0 (48 capacidades, 97 cláusulas) e seus testes 4/4.
- NÃO EXECUTADO — Lane B (Bridge Maestro ativo + `memory-migrate apply` no SHA publicado), Lane C (aceite visual NEX em HUD+Site), Lane D (runner Windows/macOS e chaves), Lane E (2 dispositivos físicos, quota real AGY), Lane F (48/48 certificadas, tag `v1.0.1`). Bloqueio atual no Windows: `TestSessionHost_TwoClientLeaseHandoffIsAuditedAndSingleWriter` falha e o gate de captura documental exige SHA exato. Release **NO_GO**.

## 2026-11-23 — Lane A: auditoria de 7 capacidades com critério `partial`

- SHA de trabalho: `release/v1.0.0` @ `b1ba5377`/`8d101db8`/`746950d0` (push `c1e9dfac..b1ba5377` aceito). Responsável: orquestrador. Ambiente: Linux, sem `sudo`.
- FIX (achado real de segurança/contrato) — `RecommendResources` ignorava `TaskRequirements.RuntimeAffinity`: um PIN explícito de provider/profile podia ser sobreposto por score em `/api/v1/resources/recommend`. Agora PIN exclui as demais contas com motivo explícito e falha fechado quando o alvo fixado não existe; `PREFER`/`AUTO` mantêm o pool. Testes: `TestResourceRecommendation_ConfidenceIsExplicitLiveCachedUnknown`, `…PinnedProviderExcludesOtherAccounts`, `…PinnedProviderUnavailableFailsClosed`, `…PinnedProfileExcludesOtherProfiles`, `…PreferModeKeepsPoolEligible` (`b1ba5377`). `go test ./internal/nexus/...` verde (142s).
- PASS (terminal remoto) — novo `TestTerminalAttachRejectsUnauthenticatedRevokedViewerAndForeignOrigin` (`8d101db8`) prova no roteador real: 401 sem sessão (origem sozinha não autentica), 403 para origem estrangeira com sessão válida, 403 para grant `viewer` (override remoto) e 401 para sessão revogada. Controle único já coberto por `TestBrokerPromotesHostLeaseBeforeBrowserControl`; expiry/revoke por `TestDesktopSessionRevocationAndExpiry`.
- PASS (saídas geradas) — novo `TestOutputHistoryRetentionAndPrivateCaching` (`746950d0`) fixa a janela `maxRevisions`, prova que revisão podada não é servida e que `Serve` responde `Cache-Control: private, no-store`. ACL por projeto e MIME/hash já cobertos por `history_test.go` (acesso cross-project negado) e `catalog_test.go`.
- AUDITADO SEM MUDANÇA — `parallel-challenge`: `parallel_challenge_mission.go` + `_test.go` (versionados em `faab21be`) já provam distribuição por `MissionRun` isolado, recusa de worktree compartilhado, comparação determinística e ausência de merge automático; `go test -run 'TestMissionChallenge|TestEvaluatePlanChallenge|TestEvaluateChallenge'` verde.
- AUDITADO SEM MUDANÇA — `nex-companion`: `node scripts/verify-nex-identity-lock.mjs` exit 0 ("identity provenance gate OK, status: FROZEN"; master retro HD segue pendente, não declarado pronto). Motion: `nexIdleDirector.test.ts` ("pauses on reduced-motion…"), `mascotModel.test.ts` ("does not animate when motion is disabled…"), `GuardianMascot.test.tsx` (atlas bloqueado, drag por teclado). Contraste: `theme.test.ts` (schemes `high-contrast`, `resolveVisualFinish`).
- PARCIAL (bloqueado por ambiente) — `contextual-hud`: click-through e regiões interativas cobertos (`hudHitRegions.test.ts`, `nativeHudExpansion.test.ts` 30 ciclos) e reduced-motion coberto; o **smoke nativo** exige `libgtk`/`libglib`, ausentes neste host. `nex-hud`/`nexus-desktop` não executam aqui (10–17 libs ausentes). Continua `partial`.
- PARCIAL — `two-client-real-e2e`: `multi_runtime_attention_e2e_test.go` cobre 2 clientes/2 projetos/2 runtimes com sessões distintas e deduplicação; `terminal_handoff_authenticated_test.go` cobre 2 clientes autenticados, lease `CONTROL`/`VIEW_ONLY`, handoff do mesmo processo e persistência de identidade. Falta a superfície de **browser control** e reconexão com navegador real.
- BLOQUEADO (não commitar) — `docs/reference/agent-workspace-v1-evidence-map.json` tem alterações **não commitadas de outro workstream** (campos `issue`/`responsible` e 25 vereditos `assertionAudit: audited`, contra 0 em `HEAD`). Nenhuma dessas auditorias é minha; não foram staged para não publicar certificação não verificada. Os vereditos acima precisam ser aplicados ao mapa quando a sessão concorrente liberar o arquivo.
- ACHADO (CI) — run `45228402087` (`c1e9dfac`) falhou em `Linux E2E`, `Security`, `Documentation visual capture evidence` e `Frontend`; `Windows release 1.0.0 exact-SHA homologation` também falhou. Reprodução local: `GOFLAGS='-mod=readonly -tags=gtk3' go vet ./...` aborta com `exec: "pkg-config": executable file not found`, e o capture precisa de Chromium, que não sobe sem `libglib`. Todos os passos do job `Frontend` passam em worktree limpa no SHA exato (`format:check`, `lint` 0 erros/1 warning, `lint:styles`, `check:styles`, `typecheck`, `test` 979/979, `build`, `docs-verify` 255 arquivos, `verify-agent-workspace-v1` exit 0, `release-version.test.mjs` 3/3). Conclusão: as falhas são de ambiente do runner self-hosted, não de código — exigem máquina com `pkg-config`+headers WebKitGTK e Chromium funcional (Lane D/E).
- NÃO EXECUTADO — Lane B (Bridge Maestro: `ORQUESTRADOR_MAESTRO_BRIDGE_MEMORY_WRITE`), Lane C (NEX `BLOCKED 2/11`), Lane D (runner Windows/macOS inexistente), Lane E (hardware/OAuth/quota reais), Lane F (tag `v1.0.1`). Release **NO_GO**.

## 2026-11-23 — Lane 0 do GO: runner religado, contrato sem certificação antecipada, #196 versionado

- SHA de trabalho: `release/v1.0.0` @ `ef8f3556` (sobre `c20a77c9`, `49632c6c` do owner); `origin/release/v1.0.0` em `bf7c85ec` no início da janela. Responsável: orquestrador. Ambiente: Linux, sem `sudo`, sem `libicu`/`libgtk`/`libglib`.
- PASS (runner CI) — `~/actions-runner/run.sh` abortava com exit 134 ("Couldn't find a valid ICU package"); com `DOTNET_SYSTEM_GLOBALIZATION_INVARIANT=1 GOCACHE=/home/desenvolvedor/actions-runner/.cache/go-build` o listener sobe ("Connected to GitHub", "Listening for Jobs") e executa o job do run `45184025970` (`bf7c85ec`): `Sanitize self-hosted workspace` success, `Release configuration` success, `Cross-platform compile guard` success, `Frontend…` in_progress.
- PASS (contrato sem claim falso) — `docs/reference/agent-workspace-v1.json`: 9 linhas `"verification": "verified"` → `"pending"` (`ef8f3556`). Estado final: `{present/pending: 12, partial/pending: 34, missing/pending: 2}`, 0 certificadas. `node scripts/verify-agent-workspace-v1.mjs` exit 0 ("scope 48, certification still pending"); `node scripts/verify-agent-workspace-evidence-map.mjs` exit 0 ("48 capabilities, 97 acceptance clauses; 95 source+test, 2 source-only, 0 unmapped; no acceptance certified").
- PASS (#196 golden replay) — `go test ./internal/runtime/ -run GoldenReplay -count=1 -v`: 2/2 PASS (`TestTerminalOutputScrubberGoldenReplay`, `…Chunked`). Fixtures sanitizados (`redacted@example.invalid`, sem path do operador); SHA-256 `afee3b4272fe32ae204cea78a01db4872bf035fc4f8542d9c69e0c63576cc452` (raw) e `a4fbb263e856193bc7063e6b71d3a8c64df9e8837a55ca2aa278ec1a351ac0d7` (scrubbed). Versionados em `c20a77c9` com `web/package.json` (`test:e2e:terminal-golden`) e step `terminal-golden-e2e` no `ci.yml`.
- NÃO EXECUTADO (bloqueio de ambiente) — `node web/scripts/e2e-terminal-golden-replay.mjs` local: Playwright baixa o Chromium (`chromium_headless_shell-1243`, 114,3 MiB) mas o binário aborta com `libglib-2.0.so.0: cannot open shared object file`; `ldd` lista 17 libs ausentes (glib, gobject, gio, atk, dbus, X11, gbm, asound…). `ldd ~/.local/bin/nexus-desktop` lista 10 libs ausentes. Sem `sudo`, as dependências de sistema não podem ser instaladas neste host; a validação do replay visual depende do job de CI.
- NÃO EXECUTADO — Lane A (fechamento das 46 capacidades), Lane B (Bridge Maestro), Lane C (NEX 9 gates), Lane D (runner Windows/macOS, native dispatch, stable certification 8h, chaves), Lane E (homologação física), Lane F (freeze, 48/48, tag `v1.0.1`). Release **NO_GO**.

## 2026-11-23 — 4 blocos commitados e enviados: `origin/release/v1.0.0` @ `3867a1fd`

- SHA publicado: `release/v1.0.0` @ `3867a1fd` (push `6c322427..3867a1fd`, fast-forward, 29 commits; tag `v1.0.0` intacta em `d89797cd`). Commits do owner's call: `8b932b0c` (A `execution_owner`), `2af8d233` (B migração Maestro memory), `7b2a5a41` (C CLI `memory-migrate`), `a90ace4b` (D CI Fase B/C); commits concorrentes do owner: `d6b1d72e`, `3867a1fd`. Responsável: orquestrador. Ambiente: Linux.
- PASS (árvore commitada, worktree limpa) — `go build ./internal/...` OK; `gofmt -l internal/` vazio; `internal/nexus/runner` 20.3s, `internal/nexus/store` 16.9s, `internal/core/memoryrecovery` 4.1s, `internal/nexus` (migração + `Mission|ExecutionOwner`) 50.1s, `internal/app` (`MaestroMemoryMigrate|MaestroRecovery`) 0.1s, `internal/control/handoff` 0.5s; `node --test` (evidence + contract + doc-sync) 23/23; `verify-agent-workspace-v1.mjs` exit 0 (scope 48, certification pending); YAML de `ci.yml`/`release.yml` parseia.
- PASS (higiene de escopo) — commits feitos por staging de índice (`git apply --cached` + `git add` só dos arquivos novos de cada bloco); hunks de outros workstreams ficaram de fora: `internal/app/app.go` (help quota/continuidade), `internal/nexus/store/autonomy.go` (paginador `Seq`), `internal/nexus/mission_intervention_persistence_test.go` (depende do paginador). Working tree preservada com 98 modificados + 20 untracked alheios; `git diff --cached` vazio entre commits.
- PASS (push) — `git push origin release/v1.0.0` aceito (`6c322427..3867a1fd`); `origin/release/v1.0.0` = `3867a1fd`; CI do push: run `45165787696` (`queued`) no SHA exato.
- NÃO EXECUTADO — `workflow_dispatch` nativo (`native_platform=all`) nos runners `nexus-windows`/`nexus-macos`; `nexus maestro memory-migrate apply` (adiado pelo owner para o SHA publicado com Bridge Maestro ativo); fechamento das 48 capacidades em `present`+`verified`; assinatura/tag `v1.0.1`. Release **NO_GO**.

## 2026-11-22 — Fatiamento A–D validado em worktree isolado (4 commits que compilam e testam)

- SHA de trabalho: `release/v1.0.0` @ `d6b1d72e` (owner commitou o fix do produtor durante a janela). Worktree temporária `/tmp/opencode/blockwt` criada e removida nesta sessão; árvore principal com 150 alterações preservadas; worktrees do owner intactas. Responsável: orquestrador. Ambiente: Linux.
- PASS (bloco A) — `feat(go): enforce single execution owner on plans and runs` (13 arquivos + migration `0040` + 2 testes novos): `go build ./internal/...` OK; `internal/nexus/runner` 20.1s, `internal/nexus/store` 20.5s, `internal/nexus -run 'Mission|ExecutionOwner'` 52.0s.
- PASS (bloco B) — `feat(go): add Maestro canonical memory migration with gate and recovery` (5 alterados + 6 novos): build OK; `internal/nexus` (plan/migrate/recover), `store`, `memoryrecovery`, `core/config`, `control/handoff` verdes.
- PASS (bloco C) — `feat(cli): expose nexus maestro memory-migrate plan|apply|recover` (4 arquivos): build OK; `internal/app -run 'MaestroMemoryMigrate|MaestroRecovery'` verde; `gofmt` limpo.
- PASS (bloco D) — `feat(ci): produce native platform records and assemble release evidence` (4 arquivos): build OK; `node --test scripts/workspace-acceptance-e2e.test.mjs` 11/11 em 3 execuções; YAML de `ci.yml`/`release.yml` parseia; `verify-agent-workspace-v1.mjs` exit 0.
- ACHADO (contaminação) — hunks de outros workstreams em `internal/app/app.go` (help quota/continuidade), `internal/nexus/store/autonomy.go` (`Seq`/`ListMissionRunEvents`), `internal/nexus/mission_intervention_persistence_test.go` (depende do paginador) e `.github/workflows/ci.yml` (step `terminal-golden-e2e`): o fatiamento definitivo exige staging por índice. `mission_intervention_persistence_test.go` **não** pertence ao `execution_owner` (primeira atribuição estava errada).
- NÃO EXECUTADO — commit/push na árvore real, `workflow_dispatch` nativo, cutover da memória em produção, `make quality-full` no SHA final. Release **NO_GO**.

## 2026-11-22 — GO 1.0.1 Fase B/C: produtores nativos e montagem fail-closed da evidência

- SHA de trabalho: `release/v1.0.0` @ `a5a30a2c` (árvore com alterações concorrentes de outros workstreams, sem push). Responsável: orquestrador. Ambiente: Linux.
- PASS (YAML) — `.github/workflows/ci.yml` e `.github/workflows/release.yml` parseiam com pyyaml; steps novos presentes: `Produce/Upload V1 workspace acceptance record (windows-amd64|macos-arm64)`, `actions/setup-node@v4` nos dois jobs nativos, download dos records + `native-acceptance-records.jsonl` no selo, `assemble` no `same-sha-gate`.
- PASS (scripts) — `node --test scripts/workspace-acceptance-e2e.test.mjs` 11/11; `node --test scripts/verify-agent-workspace-v1.test.mjs scripts/tests/agent-workspace-doc-sync.test.mjs` 12/12.
- PASS (dry-run do gate) — 3 registros sintéticos (`linux/windows/macos`) + `assemble --native-certified cross-platform-exact-sha` geraram `evidence.json` com 48 capacidades e 3 plataformas; `verify-agent-workspace-v1.mjs --release --sha <HEAD> --ci-run-id 1 --evidence <externo>` recusou só por `source/integration not completed` (48 linhas), ou seja, a montagem passou e o bloqueio real é o contrato `present/pending`. Nenhum status foi alterado para fechar aceite.
- PASS (checks de selo) — `node -e` do job `native-certification` validado com 2 records sintéticos (`producer`/`platform`/`sourceSha`/`jobUrl`): `native acceptance records verified`; record com SHA divergente é recusado (teste unitário dedicado).
- PASS (docs) — `node scripts/verify-agent-workspace-v1.mjs` exit 0 (scope 48, certification pending); `node scripts/docs-verify.mjs --links-only` exit 0 (256 Markdown); `node scripts/verify-agent-workspace-evidence-map.mjs` exit 0 (48 capacidades, 97 cláusulas, 0 certificações).
- CORRIGIDO (flake real) — `internal/app` falhou 1 vez em 8 execuções do filtro `MaestroMemoryMigrate|MaestroRecovery` com `list legacy project memories: unable to open database file (14)`: o singleton `nexus.Default()` capturava o store de um `NEXUS_DATA_DIR` temporário já removido. Isolamento corrigido com `nexus.ResetDefaultForTest()` + `t.Cleanup` nos testes do CLI (`internal/app/maestro_memory_recovery_test.go`). Reexecução: **60/60 execuções verdes** (20+40 consecutivas) e `go test ./internal/app -count=1` completo verde (59.5s).
- PASS (Go, rodada final) — `go build ./internal/...` e `go vet ./internal/nexus/... ./internal/core/memoryrecovery/... ./internal/control/handoff/... ./internal/app/...` sem saída; `gofmt -l internal/` vazio; `go test` verde em `internal/nexus` (migração), `internal/nexus/store`, `internal/core/memoryrecovery`, `internal/core/config`, `internal/control/handoff`, `internal/app`; `-race` verde em `internal/app` (4.8s) e no conjunto migração/gate/journal (18.0s/11.5s/2.3s).
- NÃO EXECUTADO — `workflow_dispatch` nativo real nos runners `nexus-windows`/`nexus-macos` (sem acesso), `make quality-full` no worktree limpo do SHA final, push/tag, fechamento das 48 capacidades em `present`+`verified`. Release **NO_GO**.

## 2026-11-22 — GO 1.0.1 Fase A: fatias commitadas e verificadas

- SHA de trabalho: `release/v1.0.0` @ `ed2c7370` (sobre `fe1beec1`; árvore com alterações concorrentes de outros workstreams, sem push). Responsável: orquestrador. Ambiente: Linux.
- PASS (versão) — `ef0560d1 build(release): bump version to 1.0.1`: `VERSION` e `web/package.json` = `1.0.1`; `README.md`/`README.en.md`/`README.es.md`, `docs/TLDR.md` e `docs/release-status.md` sincronizados (só arquivos vivos; histórico datado em `DEV/` e `CHANGELOG.md` intacto). `make version-check` → `VERSION CONTRACT PASS: all sources consistent`.
- PASS (contrato) — `7744979f feat(workspace): declare requiredClients in v1 contract`: 48/48 com `requiredClients` (diff de 48 linhas, round-trip indent=1 idêntico); `node scripts/verify-agent-workspace-v1.mjs` exit 0 (scope 48); `node --test scripts/verify-agent-workspace-v1.test.mjs` 7/7.
- PASS (produtor/CI) — `ed2c7370 feat(ci): produce v1 workspace acceptance record in test-linux`: `node --test scripts/workspace-acceptance-e2e.test.mjs` 9/9; dry-run real `run --platform linux-amd64 --allow-incomplete` → 47/48 `passed` + 1 `blocked` (`cross-platform-exact-sha`, exige certificação nativa Win/macOS), 52 steps, exit 0; YAML do `ci.yml` commitado parseia com pyyaml (14 jobs, steps `Produce`/`Upload` presentes).
- HIGIENE DE ESCOPO — staging parcial por índice (`git hash-object` + `git update-index --cacheinfo`) em `web/package.json` e `.github/workflows/ci.yml` para não absorver o hunk concorrente `terminal-golden`; `docs/reference/agent-workspace-v1-evidence-map.json` (303 linhas, outro workstream) não foi staged; entradas DEV anexadas por índice (HEAD + bloco) preservando as edições concorrentes no worktree.
- NÃO EXECUTADO — `make quality-full` e `docs-verify` no worktree limpo do SHA final (worktree sujo hoje: manifest visual stale, esperado); records Windows/macOS; montagem do `evidence.json`; push/tag. Release **NO_GO**.

## 2026-11-22 — auditoria de asserção das 97 cláusulas do mapa canônico

- SHA de trabalho: `release/v1.0.0` @ `82b90a3b` (base local; árvore com alterações locais, sem commit/push). Responsável: orquestrador. Ambiente: Linux.
- PASS (auditoria de asserção) — `docs/reference/agent-workspace-v1-evidence-map.json`: 97/97 cláusulas agora têm `assertionAudit` (21 `audited`, 76 `partial`), lidas contra os arquivos de teste referenciados. `coverage` permanece `unverified` em todas; as 48 capacidades seguem `verification: pending`; 0 certificações.
- PASS (registro por cláusula) — cada capacidade ganhou `issue` (contrato canônico) e `responsible` (`NEXUS` 43 / `INTEGRATION` 5), fechando o registro das 97 linhas com estado, issue, cenário, evidência e responsável.
- PASS (gates) — `node scripts/verify-agent-workspace-evidence-map.mjs` exit 0 (48 capacidades, 97 cláusulas, 95 source+test, 2 source-only, 0 unmapped, nenhum aceite); `node --test scripts/verify-agent-workspace-evidence-map.test.mjs` 4/4; `node scripts/verify-agent-workspace-v1.mjs` exit 0 (scope 48, certification still pending).
- LACUNAS REAIS REGISTRADAS (`partial`) — `floating-inspector` (sem assertion de identidade/evidência/lineage), `agent-timeline` (sem launch/attach/quota/handoff/recovery), `runtime-health` (só transições de estado; sem lease/PTY/heartbeat/PID), `review-handoff` e `consult-another-agent` (sem assertion de handoff/segunda opinião), `change-radar` (sem hunks por Agent/worktree), `test-matrix` (sem exit code/SHA/timestamp/logs por worktree), `browser-pane`/`device-preview` (sem viewport real), `mobile-inbox` (sem resposta única sob falha de rede), `remote-terminal` (sem CSRF/expiry/revoke), `voice-actions` (sem Enter automático nem Agent de destino), `resource-recommendations` (sem PIN), `maestro-canonical-memory` (migração inexistente; store semântica legada ainda ativa), `single-execution-owner` (sem executor único asseverado), `remote-generated-outputs` (sem TTL/ACL), `two-client-real-e2e` (sem handoff/browser/PTY), `cross-platform-exact-sha` (evidência externa).
- NÃO EXECUTADO — cenários positivos/negativos com providers reais, aceite do owner, evidência exact-SHA externa, assinatura e publicação. Release **NO_GO**.

## 2026-11-22 — #196 golden replay automatizado no repo; #232/#176 contratos reconciliados

- SHA de trabalho: `release/v1.0.0` @ `82b90a3b` (base local, sem commit/push). Responsável: orquestrador. Ambiente: Linux, Go 1.26.11, xterm 5.3.0 (`web/node_modules/xterm`), Playwright 1.63.0/Chromium.
- PASS (fixture golden sanitizada) — captura real de 1000 eventos (PTY `pty.fork`, 6545 bytes, SHA-256 `b94fcbc59076d7226a0f33a071bf685329639b54dac6b8c332e2bb8cde58cb6b`) teve **apenas** o e-mail do operador (`kivervinicius@gmail.com` → `redacted@example.invalid`) e o caminho do workspace (`/tmp/opencode/issue231-workspace` → `/tmp/nexus-golden-workspace`) redigidos; estrutura ANSI byte-idêntica. Versionados: `internal/runtime/testdata/pty196_golden.raw.bin` (6536 bytes, SHA-256 `afee3b4272fe32ae204cea78a01db4872bf035fc4f8542d9c69e0c63576cc452`) e `internal/runtime/testdata/pty196_golden.scrubbed.bin` (6502 bytes, SHA-256 `a4fbb263e856193bc7063e6b71d3a8c64df9e8837a55ca2aa278ec1a351ac0d7`).
- PASS (Go, byte-exato) — `internal/runtime/terminal_output_golden_test.go`: `TestTerminalOutputScrubberGoldenReplay` (byte-exato raw→scrubbed) e `TestTerminalOutputScrubberGoldenReplayChunked` (chunk sizes 1/2/3/7/64/1024, resultado idêntico). O scrubber remove `ESC[>4m`, `ESC[>4;2m`, `ESC[>5u` e preserva `ESC[?u` e OSC 11. Gates: `gofmt` limpo; `go vet ./internal/runtime/` exit 0; `go test ./internal/runtime/ -count=1` exit 0.
- PASS (Web/xterm 5.3 real) — `web/scripts/e2e-terminal-golden-replay.mjs` (`bun run test:e2e:terminal-golden`): replay dos bytes sanitizados no xterm 5.3 em Chromium → `prompt_lines=3`, `rendered_length=159`, `exact_match=true`, `console_errors=0`. Entrada no CI: `.github/workflows/ci.yml` step `terminal-golden-e2e` (job Browser E2E).
- PASS (#232/#176 contratos versionados) — inventário de fronteiras Nexus × Maestro reconciliado nos documentos candidatos: `docs/product/flow.md` (MissionRunner só para `execution_owner=NEXUS`), `docs/product/maestro.md` (ponteiro para a seção versionada do ADR), `docs/architecture/core.md` (linha Maestro na tabela de ownership + referência), `docs/architecture/consumer-matrix.md` (linha Maestro), `docs/reference/features.json` + `docs/reference/feature-matrix.md` (limite `execution_owner` regenerado por `node scripts/verify-feature-catalog.mjs --write`), `docs/architecture/MAESTRO_EXTERNAL_AUTHORITY_ADR.md` e `ARCHITECTURE.md` (seção de inventário já publicada). Gates: `node scripts/docs-verify.mjs --links-only` exit 0 (256 Markdown files); `npm --prefix docs-site run check:docs` exit 0 (100 páginas); `node scripts/verify-feature-catalog.mjs --check` exit 0 (36 mapeamentos). **Nenhum código alterado nesta reconciliação.**
- NÃO EXECUTADO — aceite em dois dispositivos físicos; reprodução do sintoma original do owner; CI no SHA publicado; commit/push (decisão do owner). Issues #196 e #232/#176 permanecem OPEN até decisão do owner. Release **NO_GO**.

## 2026-11-22 — #196 stress de 1000 eventos reconciliado (buffer completo do xterm)

- SHA de trabalho: `release/v1.0.0` @ `82b90a3b` (base local, sem commit/push). Responsável: orquestrador. Ambiente: Linux, AGY/Antigravity CLI 1.5.14 em PTY real (`pty.fork`, 24×80) e UI web real `http://127.0.0.1:13431` (runtime isolado `agy-06H07PFNRW7RVXDQYKNM66B280`, projeto `prj_06GFFF9XDKDSMV7TES7BM8H3T4`).
- PASS (PTY real, 1000 eventos) — roteiro determinístico (seed 20261122) com 1000 teclas de edição (digitar/backspace/esquerda/direita/delete): 6545 bytes capturados em 69 chunks com timestamps, SHA-256 `b94fcbc59076d7226a0f33a071bf685329639b54dac6b8c332e2bb8cde58cb6b`. Artefatos: `/tmp/opencode/issue196/agy_stress_raw.bin`, `agy_stress_trace.jsonl` (SHA-256 `0121dc626d592d6d43ed1740d571963454f932db45c7afe8a8876e228bbc630c`), `agy_stress_summary.json` (SHA-256 `c8647fabc6f92dfa34d6a4de4f466de68786828e2c48e599f7ef6300f74a45a6`).
- PASS (buffer completo xterm 5.3, antes `expected_present=false`) — o falso negativo anterior era limitação do harness: ele comparava só a **última linha do prompt** (77 chars) contra a entrada esperada inteira (159 chars). Reconstruindo o prompt multi-linha (3 linhas de buffer, 159 chars): `exact_match=true`, `expected_present=true`, `stale_tail_absent=true`. Relatório: `/tmp/opencode/issue196/agy_stress_screen.report.json` (SHA-256 `d4ed748e335b8ec6c73978a142fb7ebfc75941adaf14e9d271e37d4abfcd2a0d`).
- PASS (UI web real, 1000 eventos) — 1000 teclas via teclado real no browser: 2448 ms, prompt final multi-linha com `expected_length=154`, `rendered_length=154`, `exact_match=true`, `expected_present=true`, **0 erros de console**. Relatório: `/tmp/opencode/issue196/agy_edit_1000_web_report.json` (SHA-256 `541f00b259a346454ac98545565513b0cbff221fd567ee1ccc287aa0a0175fff`); captura: `agy_edit_1000_web.png` (SHA-256 `5b031d529d2919fd8154f84a3194df24108a9b1f2d8a4012f6e116444f5cded5`).
- LEITURA CORRETA — **não há corrupção visual de terminal TUI comprovada** nos dois caminhos (PTY real e UI real): o conteúdo final do prompt é exatamente o esperado e não há ghosting/sobreposição. `expected_present=false` anterior era defeito do harness, não do produto.
- NÃO EXECUTADO — regressão golden automatizada dentro do repositório (fixture binário de bytes ainda fora do repo); aceite em dois dispositivos físicos; reprodução do sintoma original relatado pelo owner. A issue #196 permanece OPEN por ausência do sintoma observado pelo owner, sem fechar por evidência sintética. Release **NO_GO**.

## 2026-11-22 — #218 HTTP 400 de agent-groups: classes de erro separadas (4xx vs 5xx)

- SHA de trabalho: `release/v1.0.0` @ `82b90a3b` (base local, sem commit/push). Responsável: orquestrador.
- CAUSA (parcial, medida) — `handleProjectAgentGroups` convertia **todo** erro de `UpdateAgentGroup` em HTTP 400, incluindo falha interna de store (transação/lock/SQLite): o teste intermitente do CI (`update group status=400`) não conseguia distinguir payload inválido de falha de banco. A fixture compartilhada já havia sido isolada em `c6cd9193` (`NEXUS_DATA_DIR` + `nexus.ResetDefaultForTest`), eliminando a interferência global; a separação de classes faltava.
- FIX (store) — `internal/nexus/store/agent_groups.go`: novo sentinel `ErrInvalidAgentGroup`; payload inválido (nome vazio/>120, membros >500, id vazio, id duplicado, agente de outro projeto ou não persistente) passa a ser `fmt.Errorf("%w: …", ErrInvalidAgentGroup)`; `ErrNotFound` continua reservado para grupo inexistente.
- FIX (web) — `internal/control/web/handlers_agent_groups.go`: helper `writeAgentGroupError` mapeia `ErrInvalidAgentGroup` → **400** com mensagem sanitizada, `ErrNotFound` → **404**, qualquer outro erro (falha interna de store) → **500** com mensagem genérica `agent group operation failed`, sem expor detalhe do driver. `GetProject` deixou de mascarar falha interna de store como 404.
- REGRESSÃO — `internal/control/web/agent_groups_api_test.go::TestWriteAgentGroupErrorSeparatesClientAndStoreFailures` fixa 400/404/500 e proíbe vazamento de detalhe interno no corpo; `internal/nexus/store/agent_groups_test.go` fixa `errors.Is(err, ErrInvalidAgentGroup)` para duplicado, agente estrangeiro, id vazio e nome vazio.
- PASS (gates) — `go build ./internal/...` exit 0; `go vet ./internal/nexus/store ./internal/control/web` exit 0; `go test ./internal/nexus/store ./internal/control/web -run 'AgentGroup'` exit 0; `go test -race -count=30 ./internal/control/web -run '^TestAgentGroupsAPIUsesDurableProjectScopedMembership$'` exit 0 (44,5 s); `go test -race -count=30 ./internal/control/web -run 'AgentGroup'` exit 0 (40,8 s); `go test -race -count=30 ./internal/nexus/store -run 'AgentGroup'` exit 0 (116,9 s); `go test -race -count=1 ./internal/nexus/store ./internal/control/web` exit 0 (206,2 s / 100,6 s).
- NÃO EXECUTADO — CA real green no SHA publicado; o sintoma intermitente **não foi reproduzido** em 30 repetições sob `-race` com a fixture isolada, logo a causa raiz do disparo original permanece não comprovada; a separação 4xx/5xx e a regressão determinística ficam como correção de robustez de contrato. A issue #218 permanece OPEN até o owner decidir o fechamento. Release **NO_GO**.

## 2026-11-22 — Gate 0: gate completo verde no HEAD final e `docs-verify` aprovado

- PASS (gate completo no HEAD final) — worktree limpo em `ffafedcd` (`/tmp/opencode/nexus-quality-final`): `make quality` → exit 0 (Prettier limpo; ESLint 0 erros + 1 warning preexistente em `FlowRunSurface.tsx`; lint Go 0 issues; suíte Go verde; Web 153 arquivos / 979 testes; `VERSION CONTRACT PASS`).
- PASS (docs-verify no HEAD final) — `node scripts/docs-verify.mjs` → exit 0 (`docs verification passed: 255 Markdown files, 33 required assets/files`) em worktree limpo em `ffafedcd`.
- ACHADO AMBIENTAL (não é regressão) — `internal/app` é **byte-idêntico** entre `bd17f90e` (gate verde medido antes) e `ffafedcd`; com o `$HOME` real, `TestResolveLaunchProfileFailsClosedOnUnverifiedQuota` e `TestResolveLaunchProfileOverrideAcceptsFallback` falham porque leem o estado local de quota do Codex; com `HOME` isolado os dois passam. O gate completo só é determinístico com `HOME` isolado — registrado aqui para não ser lido como defeito do Gate 0.
- NÃO EXECUTADO — Named Tunnel com credencial real; Tailscale com tailnet real; push contra push service real; aparelho físico; SHA publicado. Release **NO_GO**.

## 2026-11-22 — Gate 0: recaptura visual e `docs-verify` no HEAD funcional

- RECAPTURA VISUAL — `npm --prefix web run docs:capture` reexecutado no HEAD limpo; 12 arquivos de `docs/assets/` recapturados e commitados em `872e8b58` (`docs(visual): recapture synthetic Web evidence for gate 0 UI`), porque o Gate 0 alterou a UI visível (`RemoteAccessTab.tsx`, `SettingsSurface.tsx`, `featureAnnouncements.ts`, `featureTourDefinitions.ts`, manifest/PWA e o cliente de API web).
- PASS (docs-verify) — `node scripts/docs-verify.mjs` → exit 0 (`docs verification passed: 255 Markdown files, 33 required assets/files`) em worktree limpo no HEAD com a recaptura; a procedência visual stale que quebrava o gate ficou resolvida.
- HYGIENE DE ESCOPO — este commit retira dos `DEV/` versionados o bloco de documentação do workstream #214 (`DEV/VERIFY.md`) que entrou por arrastamento em `55ebdc5a` via `git add` de arquivo inteiro durante edição concorrente; o conteúdo volta ao working tree do outro agente, sem commit.
- NÃO EXECUTADO — Named Tunnel com credencial real; Tailscale com tailnet real; push contra push service real; aparelho físico; SHA publicado. Release **NO_GO**.

## 2026-11-22 — #231 tela preta: hipótese do scrubber/xterm 5.3 fechada na UI real (prova negativa)

- SHA de trabalho: `release/v1.0.0` @ `82b90a3b` (base local, sem commit/push). Ensaio real na UI web `http://127.0.0.1:13431`, projeto `prj_06GFFF9XDKDSMV7TES7BM8H3T4`, runtime isolado `agy-06H07PFNRW7RVXDQYKNM66B280` (Antigravity CLI 1.5.14, workspace `/tmp/opencode/issue231-workspace`). Responsável: orquestrador.
- PROVA NEGATIVA (tela preta **não** reproduzida) — na UI real do Nexus o xterm renderizou o banner "Antigravity CLI 1.5.14", o prompt `>` e uma resposta viva do provedor ("Hello! How can I assist you today?") após digitação real (`say hello in one short line` + Enter). Capturas: `/tmp/opencode/issue231.png`, `/tmp/opencode/issue231-after-trust.png`, `/tmp/opencode/issue231-after-prompt.png`, `/tmp/opencode/issue231-ws.png`.
- PASS (fronteira WebSocket/UI instrumentada) — `onmessage` do `WebSocket` foi interceptado antes do carregamento da página: 105 frames (`output` 101, `lease` 2, `title` 1, `replay_complete` 1), 8974 bytes de saída; 0 erros de console e 0 `pageerror`. Relatório: `/tmp/opencode/issue231-ws-report.json`; bytes recebidos: `/tmp/opencode/issue231-ws-output.bin` (SHA-256 `e50e36309b49f838…`).
- PASS (scrubber medido na fronteira) — a captura PTY bruta `/tmp/opencode/agy_capture.bin` (4318 bytes, SHA-256 `a0f53692bc72bd30…`) contém `ESC[>4;2m`, `ESC[>5u`, `ESC[?u` e OSC 11; o stream WebSocket recebido pela UI real contém `ESC[?u` e OSC 11, mas **não** contém `ESC[>4;2m` nem `ESC[>5u`. O scrubber de saída remove exatamente as duas sequências de negociação de teclado e preserva as demais, como projetado.
- HIPÓTESE FECHADA — "scrubber do Go / xterm.js 5.3 causam tela preta" **não se sustenta** no caminho real (Go → WebSocket → `ProtocolScrubber` do cliente → xterm 5.3): com essas sequências presentes na entrada, a tela renderizou corretamente. Hipótese encerrada **para este caminho e ambiente**.
- LIMITE HONESTO — a tela preta não foi reproduzida, portanto **não existe correção** para #231: a issue permanece OPEN (falha não observada, causa não identificada). O ensaio cobriu o runtime AGY 1.5.14 em workspace isolado, não a configuração em que o owner observou a falha. Aceite em dois dispositivos físicos continua pendente. Release **NO_GO**.

## 2026-11-22 — #229 e #230 consolidados: regressão de login e descoberta de produto

- PASS (#229) — `nexus login claude` executa `claude auth login` (`internal/core/provider/adapters/claude/claude.go`); binário local `claude` 2.1.325 confirma o subcomando `auth login`. Correção já presente no commit local `7ba9f349`. Regressão nova: `internal/core/provider/adapters/claude/claude_test.go::TestLoginUsesClaudeAuthLoginSubcommand` fixa o argv `auth login` com binário stub; `go test ./internal/core/provider/adapters/claude -count=1` e `go vet ./internal/core/provider/adapters/claude` exit 0.
- PASS (#230) — links HTTP/HTTPS clicáveis, URL quebrada entre linhas detectada e atalhos de cópia `Ctrl+Shift+C`/`Cmd+C` em `web/src/nexus/terminalLinks.ts`, `web/src/nexus/terminalLinkProvider.ts`, `web/src/components/TerminalPane.tsx` e `web/src/nexus/AgentTerminal.tsx`; `web/src/nexus/terminalLinks.test.ts` cobre 11 casos. Gates medidos: `typecheck` exit 0; suíte web 155 arquivos / 992 testes exit 0; Prettier limpo; ESLint 0 erros (1 warning preexistente em `FlowRunSurface.tsx`); Stylelint limpo; `check:styles` OK.
- PASS (descoberta do produto, exigida por `AGENTS.md` §1) — anúncio `agent-terminal-provider-links` (revision 1, superfície `agent-terminal`, alvo `data-tour="agent-terminal-follow"`, passo de tour `follow` já existente) em `web/src/features/work/featureAnnouncements.ts`, com `discovery.terminalProviderLinksTitle/Body` em PT-BR/EN/ES (`web/src/i18n/resources.ts`). Vitest focado (discovery + terminal links + componentes) 7 arquivos / 41 testes exit 0; `format:check` e `typecheck` exit 0.
- NÃO EXECUTADO — aceite visual do anúncio no SHA publicado; ensaio em dois dispositivos físicos. As issues #229 e #230 permanecem OPEN até decisão de fechamento pelo owner. Release **NO_GO**.

## 2026-11-22 — #214 corrigido: takeover concorrente não sobrescreve writer vigente

- SHA de trabalho: `release/v1.0.0` @ `82b90a3b` (base local, sem commit/push); alterações de #214 não commitadas em `internal/control/host/host.go`, `internal/control/host/host_test.go`, `internal/control/web/handler_terminal.go`. Evidências sanitizadas em `/tmp/opencode/gates-20261122/issue214i/` (40 execuções).
- CAUSA RAIZ (medida) — na corrida de takeover, o `promotion_acquire` do writer **demovido** chegava ao `SessionHost` depois da lease do writer novo e sobrescrevia `activeWriter`, derrubando o input do writer vigente. Correção: ordem broker→host serializada (`terminalLeaseMu`), checagem `broker.IsWriter` antes de promover e **epoch monotônico** no lease; o host rejeita epoch antigo (`lease_stale`), preservando o writer atual.
- PASS (build/vet) — `go build ./internal/control/...` exit 0; `go vet ./internal/control/host ./internal/control/web` exit 0.
- PASS (race) — `go test -race -count=1 ./internal/control/host ./internal/control/web` exit 0 (`host` 13,9 s; `web` 108,3 s).
- PASS (regressão #214, 40 execuções) — `NEXUS_TERMINAL_TRACE=1 go test -race -count=1 ./internal/control/web -run '^TestTerminalHandoffAuthenticatedClientsShareProcessAndPersistIdentity$'` → `fails=0 of 40`; logs por execução em `/tmp/opencode/gates-20261122/issue214i/`.
- PASS (regressão determinística nova) — `internal/control/host/host_test.go::TestSessionHost_RejectsStaleLeaseEpochFromDemotedWriter`: takeover com epoch mais novo é aceito; frame tardio do writer demovido (epoch antigo), epoch igual de outra conexão e frame sem epoch são rejeitados com `lease_stale`; epoch ativo permanece o do writer vigente.
- NÃO EXECUTADO — homologação em dois dispositivos físicos (Windows/macOS), ensaio com quota real esgotada e aceite do owner. Release **NO_GO**.

## 2026-11-22 — Gate 0 tornado autocontido: commit de correção e prova em worktree limpo

- SHA final: `release/v1.0.0` @ `3a31ec50` (`fix(web): make gate 0 remote access commit self-contained`), sobre `b035aa04`. Sem push.
- DEFEITO (medido) — `b035aa04` **não compilava isolado**: `handlers_push.go` usava `s.push`/`s.pushInit`/`s.pushErr`, `push_attention.go` usava `s.attentionSource`/`s.pushWatchCancel`, `roles_test.go` usava `enforceControl`/`isReadOnlyMethod`, `push_attention_test.go` inicializava `attentionSource:` e as rotas `/api/v1/push/*` e `/api/v1/remote/devices` não existiam — todos esses símbolos estavam em `server.go`/`routes.go`, que ficaram fora do commit. `internal/control/web/private_origin_test.go` (8 testes) também ficou untracked.
- DEFEITO (contaminação de escopo) — o mesmo commit arrastou mudanças de **outro workstream** em `internal/app/control_cmd.go` (continuity handoff + terminal input broker) e `internal/app/control_cmd_test.go`, que referenciavam `registry.Continuity*` e `terminalInputBroker` — símbolos de arquivos fora do commit. Correção: `control_cmd.go` volta ao pai mantendo **apenas** o bloco de help do acesso remoto (`NEXUS_TUNNEL_TOKEN`/`NEXUS_TUNNEL_HOSTNAME`/`NEXUS_REMOTE_ORIGIN`); `control_cmd_test.go` volta ao pai.
- CORREÇÃO — `3a31ec50` adiciona `internal/control/web/server.go` (campos de push/attention, `enforceControl`, `isReadOnlyMethod`, anotação do device no pareamento, papel na sessão), `internal/control/web/routes.go` (rotas de push e dispositivos + ligação da projeção de atenção), `internal/control/web/handlers_api.go` (papel da sessão), `internal/control/web/private_origin_test.go` (8 testes, incluindo o caminho HTTP real), o cliente de API web (`web/src/nexus/api.ts` + testes), o registro do service worker (`web/src/index.tsx`), o manifest e as metas PWA instaláveis (`web/public/manifest.webmanifest`, `web/index.html`) e o script `test:e2e:remote-access` (`web/package.json`). Fora do commit: `handlers_agents.go`, `handlers_api.go` (exceto o hunk `role`), `handlers_projects.go`, `handlers_planning.go`, `handlers_nexus_test.go`, `handlers_attention_fence_test.go`, `TerminalPane.tsx`, `internal/control/host/host.go` e demais arquivos alheios.
- PASS (build isolado) — worktree limpo em `3a31ec50` (`/tmp/opencode/nexus-final-check`): `go build ./...` → exit 0. Antes, o mesmo comando no commit `b035aa04` falhava com `s.push undefined`, `s.attentionSource undefined` e `undefined: enforceControl`.
- PASS (go test isolado) — `go test ./internal/control/web/ ./internal/control/originpolicy/ ./internal/app/` → exit 0 (`internal/control/web` 70,9 s).
- PASS (frontend isolado) — `npm --prefix web run typecheck` → exit 0; `npm --prefix web run test` → 153 arquivos / 975 testes, exit 0.
- PASS (gate completo isolado) — `make quality` → exit 0 (0 issues, VERSION CONTRACT PASS). O `lint-go` acusou `comando` (pt-BR) como `misspell` em `internal/app/tunnel_cmd.go`; corrigido pela exclusão do arquivo no `misspell`, seguindo o padrão já usado no `.golangci.yml` para copy pt-BR.
- PASS (E2E isolado) — `npm --prefix web run test:e2e:remote-access` → exit 0 no worktree limpo de `3a31ec50`: dois dispositivos 390px (Chrome Android + Safari iOS) por túnel HTTPS real, pareamento de `controller` e `viewer`, PWA instalável pela origem pública, `viewer` recusado em listagem e mutação sem efeito colateral, revogação isolada e reinício do Nexus medindo a troca de origem no Quick Tunnel.
- PASS (gate final do HEAD completo) — worktree limpo em `bd17f90e` (`/tmp/opencode/nexus-release-check`): `go build ./...` exit 0; `go test ./internal/control/web/ ./internal/control/originpolicy/ ./internal/app/` exit 0 (`internal/control/web` 79,0 s); `make quality` exit 0 (VERSION CONTRACT PASS). A primeira execução do `make quality` falhou com `could not import ... no such file or directory` em `scripts/sign-update-manifest` — cache compartilhado do Go corrompido, não regressão de código (o diff `3a31ec50..bd17f90e` é só documentação). Reexecução com `GOCACHE=/tmp/opencode/gocache-verify` passou sem tocar no cache compartilhado.
- PASS (E2E no HEAD final) — `npm --prefix web run test:e2e:remote-access` exit 0 em worktree limpo em `82b90a3b`: pareamento de `controller` e `viewer`, PWA instalável pela origem pública, `viewer` recusado em listagem e mutação sem efeito colateral, revogação isolada e reinício medindo a troca de origem no Quick Tunnel. O diff entre `bd17f90e` (gate completo verde) e `82b90a3b` é exclusivamente `DEV/VERIFY.md` e `DEV/WORKLOG.md`, então o gate completo do código vale para o HEAD.
- PASS (cobertura de discovery do acesso remoto) — `e7d643a4` fecha a exigência do contrato do projeto (`AGENTS.md` §1) de cobrir `tourTargets.test.ts` e `featureReveal.test.ts` para recurso visível: `web/src/app/tour/tourTargets.test.ts` ganha o caso que exige os três alvos remotos (`remote-tunnel-card`, `remote-devices-card`, `remote-push-card`) resolvidos **dentro** do escopo `settings` e ausentes fora dele; `web/src/features/work/featureReveal.test.ts` ganha três casos que exigem o reveal de `remote-access-stable-url`, `remote-access-scoped-invitations` e `remote-access-push-notifications` apenas na superfície `settings` do projeto selecionado (nunca em outro projeto nem em outra superfície), e só quando o próprio cartão está montado. `npm --prefix web run test -- src/app/tour/tourTargets.test.ts src/features/work/featureReveal.test.ts src/features/work/featureAnnouncements.test.ts` → 3 arquivos / 26 testes, exit 0; `format:check` e `typecheck` exit 0.
- NÃO EXECUTADO — Named Tunnel com credencial real; Tailscale com tailnet real; push contra push service real; aparelho físico; SHA publicado. Release **NO_GO**.

## 2026-11-22 — #214 lease correlation instrumentation

- SHA de trabalho registrado: `release/v1.0.0` @ `16cc08114684b200a76a882f343686bbbd3dc671`; árvore local preservada, sem commit.
- Instrumentação local em `internal/control/host/host.go` registra IDs opacos nos eventos `attach`, `attach_done` e `lease_acquire`; não inclui credenciais nem bytes de entrada.
- EVIDÊNCIA anterior: `/tmp/opencode/gates-20261121/loop3-25.log` falha em `TestTerminalHandoffAuthenticatedClientsShareProcessAndPersistIdentity`, linha 388 (`provider process received anything other than one leased input: ""`). Traces existentes registram input descartado por lease; foram capturadas antes do novo log `lease_acquire`.
- NÃO EXECUTADO após instrumentação: teste direcionado com `-race` e correlação nova de `attach` / `lease_acquire` / `host.input.dropped.lease`. Execução indisponível nesta sessão; nenhum PASS inferido. Release **NO_GO**.

## 2026-11-21 — Onda 1b (bis): defeito do coletor no `__control-host` CORRIGIDO e failover automático reprovado com o coletor dentro do host

SHA de trabalho: `release/v1.0.0` @ `16cc08114684b200a76a882f343686bbbd3dc671` (árvore com 125 arquivos modificados não commitados, preservados). Binário de ensaio `/tmp/opencode/nexus-test2` (SHA-256 `996df50ccc15328274c005acd65e1d11b92cce5d0e38a6a3e21db06f913842c7`). Sandbox `/home/desenvolvedor/nexus-sbx`. Responsável: orquestrador (sessão automatizada).

Causa raiz do defeito registrado em 21/11: o `__control-host` é simultaneamente supervisor do provider e executor da continuidade. O handoff para o provider de origem (passo obrigatório), encerrando o processo, abortava o handoff em voo porque o host saía em `sh.Wait()`.

### Correção implementada

- PASS — `internal/app/control_cmd.go`: após `sh.Wait()`, o host drena o claim de continuidade **de sua própria posse** antes de sair (`waitForOwnedContinuityClaim` / `waitForOwnedContinuityClaimUntil`, timeout `continuityHostDrainTimeout = 3 min`, polling de 100 ms). Claim de outro dono (CLI de attach, core web) é respeitado e não bloqueia.
- PASS — `internal/control/launcher/orphan_hosts.go`: runtime com `registry.ContinuityInFlightLabel == "true"` deixa de ser candidato a host órfão; sem isso o reaper matava o host durante o handoff.
- PASS — `internal/app/control_cmd_test.go`: `TestWaitForOwnedContinuityClaimBlocksUntilClaimSettles` e `TestWaitForOwnedContinuityClaimIgnoresForeignOwner`.
- PASS — `gofmt` limpo; `go build ./...` OK; `go test` verde em `internal/app`, `internal/control/registry`, `internal/control/handoff`, `internal/control/host`, `internal/nexus`, `internal/control/launcher`.

### Failover automático com o coletor DENTRO do `__control-host` — PASS

Cenário: runtime de origem `codex-06H02QXG3E1Z0NSH6FHREXKTWC` (perfil `work`, conta A) com `provider_session_id=01a2015f-b3eb-7b11-8cf3-f51b9a6e6b48`; **coletor de quota executando dentro do próprio host** (host pid 1232927, lease `1232927-1795319378035570828-1`) — sem core web separado.

- PASS — gatilho: `usage.json` da conta A esgotado sinteticamente (`remaining_percent=0`, `source=OFFICIAL_API`, `fetched_at` recente, marcador `evidence_origin=SYNTHETIC_TEST_EXHAUSTION`); o tick do monitor (1 min) disparou a continuidade **sem handoff manual**.
- PASS — sucessor `codex-handoff-06H02RKN36DQAV6REHKR5A8RQG` (perfil `kivergmail`, conta B) em `RUNNING`, `provider_session_id=01a2015f-…` (mesma sessão), `account_scope.account_id=dbcf862202324dc5d01716192bac7c70` (escopo de B), `parent_runtime_id=codex-06H02QXG3E1Z0NSH6FHREXKTWC`.
- PASS — labels de continuidade: `continuity=ACCOUNT_HANDOFF`, `nexus.continuity_reason=QUOTA_EXHAUSTED`, `nexus.continuity_hops=1`, `nexus.continuity_excluded=codex:work`, `nexus.continuity_replaces_runtime=codex-06H02QXG3E1Z0NSH6FHREXKTWC`; origem marcada `state=HANDOFF` com `nexus.continuity_pending=true`.
- PASS — lineage `lin-codex-06H02RKN34YWR4B48RAHMFE1Q4` (`type=ACCOUNT_HANDOFF`, `checkpoint_id=cp-codex-1795319559132429009`, `source_provider_session_id == target_provider_session_id`); checkpoint `cp-codex-1795319559132429009.json` (schema_version 4) gravado antes da quiescência.
- PASS — geração única: exatamente um processo `codex --no-daemon resume 01a2015f-…` vivo (pid 1242375, host 1242365); a origem (pid 1232936) foi encerrada e não deixou geração duplicada.
- PASS — cópia cross-account com provenance: inode distinto (399257 na origem, 1590879 no destino — cópia, nunca hardlink); `session_meta` no destino reescrito para `creator_user_id=user-PzabDJca6nMdrQT6ILjXmQKg` / `creator_account_id=9cba8371-db95-468c-ad00-02e9ceddcb3e` / `account_scoped=true`; marcador em `nexus-cross-account-sessions.jsonl` com `source_profile=work`, `source_path` e `adopted_at`.
- PASS — o defeito do coletor está fechado: com o coletor dentro do `__control-host` o failover completa (antes abria checkpoint e parava a origem sem criar sucessor).
- EVIDÊNCIA (limitação honesta) — o esgotamento da conta A foi **sintético** (`evidence_origin=SYNTHETIC_TEST_EXHAUSTION`); a conta B tem quota real medida pela API oficial. Regressão sintética, não homologação de quota real esgotada.
- EVIDÊNCIA (limitação de harness) — o `control start` isolado retém a lease de escrita do PTY (`activeWriter`), então input via protocolo de controle é descartado; a criação da sessão foi dirigida por tmux (teclas reais no TUI). Não é defeito do produto (o core web/desktop é o caminho esperado), mas o ensaio depende de PTY real.
- NÃO EXECUTADO — failover com esgotamento real da conta A (sem OAuth para 3ª identidade e sem consumo que zere a janela de 5 h); recuperação pós-falha de handoff em runtime real (o rollback tem cobertura de teste); failback para a conta original. Release **NO_GO**.

## 2026-11-21 — Onda 1b: handoff manual e failover automático cross-account PROVADOS (separados)

SHA de trabalho: `release/v1.0.0` @ `16cc08114684b200a76a882f343686bbbd3dc671` (árvore com 119 arquivos modificados não commitados, preservados). Binário de ensaio `/tmp/opencode/nexus-test` (SHA-256 `fc08dc7c72bbac7bc92164926c2c64a4edd914ab59ba8db7ddb06e86eeb90cef`). Sandbox isolado `/home/desenvolvedor/nexus-sbx` (fora de `/tmp`: o Codex recusa `codex_home` sob `/tmp`). Responsável: orquestrador (sessão automatizada).

Contas: A = `codex:work` (`802cf130-605a-4489-94f4-a6570dbdf8e7` / `user-DnXjA2hCjtuQ4ydm1yroOBB2`); B = `codex:kivergmail` (`9cba8371-db95-468c-ad00-02e9ceddcb3e` / `user-PzabDJca6nMdrQT6ILjXmQKg`).

### Handoff manual (cenário 2a) — PASS

- PASS — `nexus control handoff codex-06H01YXX08GKSQFBS39XM2M6QR codex:kivergmail --no-attach` → `✓ Account handoff completed: ... (New Runtime: codex-handoff-06H0209ZJM8HRVP109RKWRC5RW)`.
- PASS — continuidade: sucessor `codex-handoff-06H0209ZJM8HRVP109RKWRC5RW` (perfil `kivergmail`) com `provider_session_id=01a200fb-c331-73d3-9fde-8376370bb895` (mesma sessão de origem), `account_scope` = escopo de B, `labels.nexus.continuity_replaces_runtime` = runtime de origem; origem marcada `state=HANDOFF`, `nexus.continuity_pending=true`.
- PASS — geração única: exatamente um processo `codex --no-daemon resume 01a200fb-…` vivo (pid 764068); o processo de origem (pid 741089) foi encerrado antes do start do destino.
- PASS — cópia cross-account com provenance: inode distinto (399051 na origem, 1590829 no destino — cópia, nunca hardlink); `session_meta` no destino reescrito para `creator_user_id=user-PzabDJca6nMdrQT6ILjXmQKg` / `creator_account_id=9cba8371-…` / `account_scoped=true`; origem intacta com creator omega.
- PASS — marcador de provenance: `data/profiles/codex/kivergmail/home/nexus-cross-account-sessions.jsonl` (22 entradas) com `session_id=01a200fb-…`, `source_profile=work`, `source_path` absoluto, `adopted_at` datado.
- PASS — checkpoint e lineage: `data/checkpoints/cp-codex-1795313188432806585.json` (schema_version 4, `source_runtime_id`, `source_session_id`, `workspace`, `maestro_context` com `DEV/` em `MISSING` — sandbox sem repositório) e `data/lineage/lin-codex-06H0209ZJQCMJK95R6XV1W4BKR.json` (`type=ACCOUNT_HANDOFF`, `source_provider_session_id` = `target_provider_session_id`).
- PASS — reanexação e isolamento de credenciais: `auth.json` de `work` com `account_id=802cf130-…`, de `kivergmail` com `account_id=9cba8371-…` (credenciais não migraram); tela do sucessor mostra `Resuming session…` e o marcador `NEXUS-HANDOFF-MARKER-A1` / resposta `ACK-A1` preservados.

### Failover automático por esgotamento (cenário 2b) — PASS, com causa raiz registrada

- PASS — gatilho: o monitor de quota leu a conta A esgotada e disparou continuidade sem handoff manual. Sucessor `codex-handoff-06H026DZ5Y9ZNCSC98GC57P80R` (perfil `kivergmail`), `labels.continuity=ACCOUNT_HANDOFF`, `labels.nexus.continuity_reason=QUOTA_EXHAUSTED`, `labels.nexus.continuity_hops=1`, `labels.nexus.continuity_excluded=codex:work`; `parent_runtime_id` = runtime de origem; `provider_session_id` idêntico (`01a20119-1173-76c3-a570-0b3fe4c29b50`).
- PASS — lineage próprio: `data/lineage/lin-codex-06H026DZ5X4WNE31C9ZY30XBF8.json` (`type=ACCOUNT_HANDOFF`, `checkpoint_id=cp-codex-1795314793942822281`).
- PASS — geração única e sem duplicação: 1 processo `codex --no-daemon resume 01a20119-…` (pid 861271); origem parada; rollout de origem preservado; cópia no destino com creator reescrito para a identidade de B (`user-PzabDJca6nMdrQT6ILjXmQKg` / `9cba8371-…`, `account_scoped=true`) e marcador de provenance presente.
- PASS — seleção de alvo por identidade real: a exclusão `codex:work` impede o retorno à mesma conta; o alvo escolhido foi a única conta com identidade upstream distinta e quota medida positiva (`kivergmail`, `5h=100%`/`weekly=100%`, `OFFICIAL_API`).
- EVIDÊNCIA (limitação honesta) — o esgotamento da conta A foi **sintético**: `usage.json` da conta A reescrito com `remaining_percent=0`, `source=OFFICIAL_API`, `fetched_at` recente e marcador `evidence_origin=SYNTHETIC_TEST_EXHAUSTION`. A conta B tem quota real medida pela API oficial. Regressão sintética, não homologação de quota real esgotada.
- EVIDÊNCIA (defeito de arquitetura medido) — o `__control-host` é **simultaneamente** supervisor do provider e executor da continuidade. Parar o runtime de origem (passo obrigatório do handoff) encerra o processo e aborta o handoff em voo: a primeira tentativa (coletor dentro do `__control-host`, pid 811849) criou checkpoint `cp-codex-1795314303230293059` e parou a origem, mas **não criou sucessor** (nenhum runtime novo, nenhum lineage). Com o coletor em processo separado (`nexus control web`, pid 854630, lease `854630-…`), o mesmo caminho de código completou o failover. No produto, o core (web/desktop) é o processoSeparate esperado, mas o modo `nexus control start` isolado perde a continuidade automática.
- NÃO EXECUTADO — failover com esgotamento real da conta A (sem OAuth para 3ª identidade e sem consumo que zere a janela de 5 h), recuperação pós-falha de handoff em runtime real (o rollback tem cobertura de teste, não ensaio real), failback para a conta original. Release **NO_GO**.

## 2026-11-22 — Gate 0 fechado nas duas opções (A nomeada / B privada): CLI, política de origem, pareamento e exposição

- PASS (CLI) — `internal/app/tunnel_cmd_test.go` (3 testes): o comando do túnel não pode chamar `web.StartTunnel(` direto (regressão para o hostname aleatório), precisa de `web.StartConfiguredTunnel(` e de `web.NamedTunnelConfigFromEnv()`; o `--help` documenta `NEXUS_TUNNEL_TOKEN` e `NEXUS_TUNNEL_HOSTNAME`.
- PASS (faixa CGNAT / overlay privado) — `internal/control/originpolicy/trusted_test.go` (5 testes): `100.64.0.0/10` aceito como origem (o bind já permitia; a política de origem rejeitava), `100.128.0.1` fora da faixa rejeitado, regra de host exato preservada em endereço privado, e nenhum endereço público aceito.
- PASS (origem publicada) — `RemoteOrigin()` normaliza `https://Host/` → `https://host` e preserva a porta; valor malformado (sem esquema, `ftp://`, wildcard, caminho, query, user-info, host vazio) é **ignorado**, sem alargar a política; a origem publicada não autoriza outro host.
- PASS (origem publicada define um endereço exato) — `internal/control/originpolicy/trusted_test.go` (8 testes): a publicação define mesmo esquema, mesmo hostname e **mesma porta efetiva**; outra porta no mesmo hostname é recusada (`https://nexus.tail1234.ts.net` não autoriza `:8443`), outro esquema é recusado (`http://` vs `https://`), e a regra de host exato permanece para todo o resto. Um proxy confiável que reescreve o `Host` do request (`tailscale serve`) é coberto: o `Origin` do navegador precisa ser exatamente o endereço publicado, e um request que chegue por interface pública **não** é coberto por publicação privada.
- PASS (origem privada é estável por construção) — o status do túnel reporta `stable_url=true` quando há `NEXUS_REMOTE_ORIGIN`, porque um nome controlado pelo operador não é um hostname sorteado a cada start. Antes, o modo privado era reportado como instável, o que dizia ao operador que o app instalado quebra no reinício — falso.
- PASS (pareamento no modo privado) — `internal/control/web/private_origin_test.go` (8 testes): convite emitido para a origem publicada sem túnel; `viewer` mantém o papel somente leitura; nenhum convite sem origem alcançável; convite recusado em outro host; **origem com porta (`https://nexus.tail1234.ts.net:8443`) continua pareável** — o vínculo do convite compara o hostname normalizado, não o `Host` cru do request; o status publica `remote_origin`; a origem publicada é aceita como origem do navegador; **caminho HTTP real** — o host emite o convite por `POST /api/v1/tunnel/invite`, o aparelho troca o código em `POST /api/v1/auth/pair`, recebe cookie `Secure`/`HttpOnly`, aparece no registro de dispositivos e é revogado pelo host.
- PASS (exposição) — `TestEffectiveExposureLoopbackWithPublishedRemoteOrigin`: com a origem publicada o servidor sai de `LOOPBACK` (bootstrap não reutilizável, cookie `Secure` obrigatório). Antes, o servidor alcançável pela rede privada mantinha confiança de loopback.
- PASS (frontend) — `remoteAccessMode()` (4 testes) distingue `private`/`tunnel`/`none`, com o túnel ativo prevalecendo sobre a origem privada (é o endereço ao qual o convite fica ligado enquanto o túnel corre); `tsc --noEmit` limpo; ESLint 0 erros (1 warning preexistente em `FlowRunSurface.tsx`); Stylelint limpo; Prettier limpo.
- PASS (descoberta) — o anúncio `remote-access-stable-url` subiu para `revision: 2` e o texto PT-BR/EN/ES passou a declarar o terceiro estado (endereço privado servido na rede própria: estável e sem túnel).
- PASS — `make quality` → exit 0: `lint-go` 0 issues, suíte Go completa, Web 155 arquivos / 988 testes, VERSION CONTRACT PASS.
- PASS — `npm --prefix web run test:e2e:remote-access` → exit 0: dois dispositivos 390px por túnel HTTPS real, `viewer` recusado, revogação isolada, reinício do Nexus medindo a mudança de origem no Quick Tunnel, PWA instalável pela origem pública.
- FLAKE (infraestrutura, não regressão) — duas execuções do mesmo E2E falharam em passos distintos antes de passar: uma no passo 4 (`timeout waiting for host session`, sessão do host em loopback) e outra no passo 5 (`tunnel readiness failed: tunnel readiness timeout (last status 0: hostname does not resolve)`). Os dois sintomas são de DNS/rede do `trycloudflare.com`, e a reexecução seguinte passou inteira. O mesmo flake já tinha aparecido antes nesta fatia (timeout de `#access-code-input` no pareamento do viewer). Nenhuma das falhas é compatível com regressão de código: as mudanças desta fatia só afetam o caminho de origem privada (`NEXUS_REMOTE_ORIGIN`), que o E2E não define.
- FLAKE (ferramenta) — `make quality` falhou uma vez com `cmd/nexus-hud/main.go:12:2: could not import github.com/IAPro-Community/nexus/internal/desktop ... no such file or directory (typecheck)`: cache de build do Go corrompido. `go clean -cache` resolveu; a reexecução deu exit 0.
- BLOQUEIO EXTERNO RESOLVIDO (outro workstream) — `internal/control/host/host.go` (editado às 02:14 por outro workstream) chamava `sh.activeWriterClientIDLocked()`, método nunca definido: a árvore inteira não compilava e o gate não rodava. Desbloqueio mínimo: o método foi implementado em `host.go` com a semântica óbvia do call site (ID opaco do writer ativo, string vazia quando não há writer), reaproveitando `terminalClientIDLocked`. É um arquivo **fora do escopo do acesso remoto** — a alteração é de desbloqueio de build, não de comportamento de produto.
- PASS (runbook e CLI) — `docs/product/remote-access.md` Opção B reescrita para o caminho executável real (`nexus web --port 13000` em loopback + `tailscale serve --bg http://127.0.0.1:13000`), separando do caminho "servir direto na interface do tailnet"; `nexus web --help` passou a documentar `NEXUS_TUNNEL_TOKEN`+`NEXUS_TUNNEL_HOSTNAME` (com o aviso de porta fixa) e `NEXUS_REMOTE_ORIGIN` (endereço exato: esquema, hostname e porta) — conferido por execução (`go run ./cmd/nexus web --help`).
- PASS (gate final) — `make quality` → exit 0 (0 issues, Web 155 arquivos / 988 testes, VERSION CONTRACT PASS); `npm --prefix web run test:e2e:remote-access` → exit 0 (dois dispositivos, viewer recusado, revogação isolada, reinício com origem Quick diferente como esperado).
- NÃO EXECUTADO — Named Tunnel com credencial real; Tailscale com tailnet real (o modo privado foi provado por contrato e por teste, não por uma tailnet ativa); push contra push service real; aparelho físico; SHA publicado. Release **NO_GO**.

## 2026-11-21 — Gate 0 visível na UI: estabilidade da URL pública declarada no cartão de acesso remoto

- PASS — `internal/control/web/tunnel_named_test.go` (`TestTunnelOriginStability`): origem ausente não é estável; Quick Tunnel nunca é estável; o hostname nomeado configurado é estável; um Quick Tunnel em execução **não** é confundido com a configuração nomeada.
- PASS — `web/src/features/settings/remoteAccessModel.test.ts` (`tunnelOriginKind`): `true` → estável; `false` → temporária; **ausente** → temporária (servidor anterior ao contrato não pode fazer o operador crer que o app instalado sobrevive a um reinício).
- PASS — `vitest` das suítes de descoberta + modelo: 5 arquivos / 28 testes (`featureAnnouncements`, `featureTour`, `featureTourAnchors`, `featureReveal`, `remoteAccessModel`).
- PASS — `tsc --noEmit` limpo; ESLint 0 erros (1 warning preexistente em `FlowRunSurface.tsx`); Stylelint limpo; `check:styles` OK (6 testes, paridade de tokens 485 literais, 0 regressões); Prettier limpo.
- PASS — `make quality` → exit 0: `lint-go` 0 issues, suíte Go completa, Web 154 arquivos / 973 testes, VERSION CONTRACT PASS.
- PASS (descoberta de produto) — âncora `data-tour="remote-tunnel-card"`, passo de tour `remote-stable-url` e anúncio `remote-access-stable-url` (revision 1) registrados em `featureAnnouncements.ts`/`featureTourDefinitions.ts`, com `discovery.remoteStableUrlTitle/Body` e `tour.remoteStableUrlTitle/Body` presentes nos 3 idiomas.
- PASS (contrato de estabilidade no E2E) — o roteiro exige `stable_url` coerente nos dois modos: `false` e sem `named_hostname` no Quick Tunnel; `true` e `named_hostname` igual ao configurado no Named Tunnel, inclusive depois do reinício. Execução `SKIP_BUILD=1 npm --prefix web run test:e2e:remote-access` exit 0, com `The status declares an ephemeral origin: the installed app breaks on restart.` e a origem mudando entre reinícios (`alphabetical-doc-statistical-downloading` → `minor-hook-spears-oem`).
- NÃO EXECUTADO — Named Tunnel com credencial real; a distinção estável/temporária foi exercitada por contrato e por teste, não por um hostname nomeado em produção. Release **NO_GO**.

## 2026-11-21 — Gate 0 (Named Tunnel) coberto por teste, sem credencial

- PASS — `internal/control/web/tunnel_named_test.go` (6 testes): configuração do ambiente ausente/parcial/completa; token **ausente do argv** e presente no env do filho (`TUNNEL_TOKEN=`); URL pública derivada do hostname e idêntica entre starts; recusa de hostname com barra e de token vazio; Named Tunnel preferido quando a configuração existe, Quick Tunnel como padrão.
- PASS — `web/src/app/pwaOriginScope.test.ts` (4 testes): manifest com `id`/`scope`/`start_url` relativos, ícones relativos, service worker registrado na raiz da origem atual e nenhuma origem absoluta fixada no `sw.js`.
- PASS — `go test ./internal/control/web/ -count=1` (65,9 s) sem `-overlay`; `go vet ./internal/control/web/`; `gofmt -l` vazio; `make lint-go` → 0 issues (cache local do Go corrompido, resolvido com `go clean -cache`).
- PASS — `npm --prefix web run test` → 154 arquivos / 970 testes; `npm --prefix web run test:e2e:remote-access` exit 0 (re-executado após a correção da prontidão).
- PASS (prova negativa, fail-closed) — binário real com `NEXUS_TUNNEL_TOKEN` inválido e hostname configurado: `POST /api/v1/tunnel/start` respondeu `502 {"active":false,"error":"cloudflared exited during startup: exit status 255"}`, sem publicar host nem armar o modo de autenticação de túnel.
- PASS (PWA pela origem pública) — o E2E exige `manifest.webmanifest` e `sw.js` com `200` no hostname do túnel, manifest em modo instalável e service worker registrado no escopo público: `Public origin serves the installable app (registered)`.
- CORRIGIDO — `waitForTunnelReady` aceitava qualquer resposta HTTP como prontidão, inclusive `502`/`530` do edge (ingress que não alcança o Nexus). Um Named Tunnel mal configurado apareceria ativo com a URL pública quebrada. `tunnelResponseReady` agora exige status 1–499 e o timeout informa o último status/erro. Coberto por `TestTunnelResponseReadyRejectsEdgeErrors`.
- RESTRIÇÃO — `StartNamedTunnel` recusa porta local efêmera (`0`/negativa): com token, o `cloudflared` aplica a ingress do dashboard, que aponta para um `http://localhost:<porta>` fixo; em porta efêmera o host publicado responderia `502`. Coberto por `TestStartNamedTunnelRejectsInvalidInput`.
- EVIDÊNCIA (defeito do Gate 0 medido) — reinício do Nexus no Quick Tunnel: `Origin before restart: https://piece-magnitude-implications-personalized.trycloudflare.com` → `Origin after restart: https://request-students-medieval-christine.trycloudflare.com`. A origem muda: o ícone do PWA instalado abriria host morto e o cookie host-bound não reaproveitaria.
- NÃO EXECUTADO — Named Tunnel com credencial real (origem idêntica após reinício ainda não provada com hostname nomeado), aparelho físico, entrega push contra push service real, execução no SHA publicado. Release **NO_GO**.

## 2026-11-21 — E2E de dois dispositivos em túnel público real (acesso remoto)

- PASS — `npm --prefix web run test:e2e:remote-access` (exit 0): binário `nexus` real em porta efêmera, `cloudflared` 2026.8.2 com SHA-256 conferido, Quick Tunnel HTTPS ativo, convites `controller` e `viewer`, dois navegadores móveis 390px pareados pelo código de acesso. Overflow horizontal zero na tela de pareamento; `viewer` recusado com 403 em listagem de dispositivos e em mutação (workspace idêntico antes/depois); registro de dispositivos no host com handle opaco e `kind=mobile`; revogação derrubando só a sessão do aparelho revogado (401) e preservando a do irmão (200).
- PASS — `go build ./...`, `go vet ./internal/control/web/`, `go test ./internal/control/web/ -count=1` (64,8 s) sem `-overlay`; `make lint-go` → 0 issues (corrigidos: `ecdsaKeyFromECDH` sem `elliptic.ScalarBaseMult` depreciado, `misspell` em `push_attention.go`, código morto em `cross_account_sessions.go`); `npm --prefix web run typecheck` (0 erros) e `npm --prefix web run test` (153 arquivos, 966/966); `prettier --check` do script E2E e do `package.json`.
- PASS — `make quality` completo (exit 0): format-check, lint-frontend, lint-styles, typecheck, lint-go (0 issues), suíte Go (74 pacotes `ok`, 0 `FAIL`), suíte Web (153/966) e version-contract.
- PASS — `npm --prefix web run test:e2e` (exit 0, "All E2E Hardening assertions PASSED") com o bundle novo.
- NÃO EXECUTADO — aparelho físico, reingresso no hostname nomeado após reinício do Nexus, entrega push contra FCM/Mozilla (o push foi provado contra endpoints `httptest`, não contra um push service real). Release **NO_GO**.

## 2026-11-20 — Retheme Fluent 2: ondas 1 e 2 verificadas e instaladas

- PASS — `npm --prefix web run quality:full` após o dedup: `check:styles` (allowlist de estilos, manifesto ordenado das 17 seções, paridade de tokens 485 aceitos / 0 regressões), formatação, ESLint, Stylelint, typecheck, 151 arquivos / 959 testes e build. ESLint mantém o warning preexistente em `FlowRunSurface.tsx`.
- PASS — `npm --prefix web run test:e2e` ("All E2E Hardening assertions PASSED"); densidade medida no próprio segmented control: 36.0px confortável / 32.0px compacto.
- PASS — bundle final: `dist/bundle.css` 492.871 bytes (antes 523.986), com `--nx-focus-ring`, `--nx-font-mono`, `--nx-space-2`, `--nx-radius-md` e `--nx-font-size-sm` aparecendo uma única vez. O `scripts/build.mjs` valida os 10 tokens obrigatórios.
- PASS — `make install-local` (CLI) e `make build-desktop build-hud`; os três binários foram instalados atomicamente em `~/.local/bin`. Binários embutem o bundle: `nexus` com o bloco de tokens 1× (antes 13×).
- PASS — superfícies: um único `nexus web` (PID 517979, `http://127.0.0.1:33517` servindo o bundle novo), `nexus-hud` relançado pela unit transient e `nexus-desktop` aberto anexado ao mesmo core. Os três `nexus web` antigos (20h+) foram encerrados.
- Commit `7576610b` na `release/v1.0.0`, sem push. Onda 3 (`workspace-styles` → SCSS Modules) continua aberta. Release **NO_GO**.

## 2026-11-20 — Candidato final local para o ensaio de continuidade

- PASS — `make PATH="/home/desenvolvedor/go/bin:$PATH" quality-full`: formatação; ESLint sem erros (um warning preexistente em `FlowRunSurface.tsx`); Stylelint; typecheck; lint Go 0 issues; Go completo; Web 151 arquivos/959 testes; Go `-race` completo; versão e `govulncheck` sem vulnerabilidades. Log integral: `/tmp/nexus-quality-full-20261120-final.log`.
- PASS — `make build build-desktop build-hud`. Hashes locais dos artefatos: CLI `38a918264021ec306c5efca4ab4ce16d550ef7f9de7c215ee1f5c7e3f883e945`; Desktop `d3e69b54381a5150a4bcc2e0095a529dc3fcad7aa97df13de62dc5fd7cfdd54e`; HUD `f006a9d18753f83494153dc3d29578990b632537797c53e6a409edab3c83734e`. CLI: `1.0.0`, metadata `6c322427`, Go 1.26.11, build `2026-11-20T04:40:37Z`.
- PASS — candidato instalado atomicamente fora do PATH em `/home/desenvolvedor/.local/share/ai-manager/profiles/codex/kivergmail/home/.local/share/nexus-continuity-check/nexus`; hash igual ao CLI acima. O binário anterior foi preservado como `nexus.pre-exact-import-20261120T044219Z` (SHA `c84a3614040ed2ef4105908dfb54d17419ad21c09a6ed6d8e29999e72c3998fa`). Smoke `version` passou.
- NÃO EXECUTADO — OAuth, refresh de quota, geração e handoff/failover real. O último estado registrado tinha `kiver` sem autenticação e quotas Codex `UNKNOWN`; revalidar antes de qualquer geração. NEX segue `BLOCKED 2/11`, 48 capacidades/97 critérios sem aceite certificado; conclusão local não é homologação nem GO.

## 2026-11-19 — Hardening da continuidade, teste externo pendente

- PASS — `go test ./internal/profile ./internal/tui ./internal/control/driver ./internal/control/handoff ./internal/nexus`.
- PASS — `make quality-full`: lint Go 0 issues, suíte Go, Web 151 arquivos/959 testes, Go `-race` completo e `govulncheck` sem vulnerabilidades. ESLint mantém um warning preexistente em `FlowRunSurface.tsx` (sem erro).
- PASS — `make build build-desktop build-hud`; `git diff --check`.
- PASS — candidato local `nexus` e o executável isolado de teste têm SHA-256 `c84a3614040ed2ef4105908dfb54d17419ad21c09a6ed6d8e29999e72c3998fa`; `nexus version` mostra 1.0.0 / Linux amd64 / Go 1.26.11 / base `6c322427`. Backup da versão anterior em `nexus.pre-account-hardening-20261120T035834Z`.
- NÃO EXECUTADO — OAuth final, consulta real de quota, geração e handoff/failover entre duas identidades independentes. O estado atual conhecido continua sem segunda identidade autenticada/quota elegível.
- Limite conhecido: não há caminho cross-account verificado para AGY; agora é bloqueado fail-safe antes de interromper a origem.

## 2026-11-20 — Substituição geral dos binários locais

- PASS — os builds foram instalados atomicamente nos dois diretórios: `/home/desenvolvedor/.local/bin` e `/home/desenvolvedor/.local/share/ai-manager/profiles/codex/kivergmail/home/.local/bin`.
- PASS — SHA-256 conferido nos dois destinos: CLI `4ef28dfaf430bd509e40db1e2e76884db4612fbb05bb78ec875d317d4cfbb628`; Desktop `67bd6e0094a247afc96f99c3be4a2fb05c8686348018773a67c119189695d06c`; HUD `afa98abcd425c98a5aabe1b386b05281f5a007c035d8340226349950cbdfeb71`. Ambas as cópias do CLI reportam `1.0.0`, commit `6c322427`, Go 1.26.11.
- PASS — os seis binários anteriores estão preservados em `/home/desenvolvedor/.local/share/nexus-install-backups/20261120T030422Z`; os hashes dos backups foram conferidos.
- Estado dos processos: runtimes Nexus e HUD já ativos continuam na versão antiga, pois seus processos mantêm o inode carregado antes da troca. Não foram reiniciados para preservar sessões em andamento. Aplicações abertas devem ser reiniciadas quando essas sessões terminarem para carregarem os novos binários.

## Recheck do status de contas e saldos

- PASS — leitura local sanitizada de `nexus profiles --json`: quatro perfis Codex no inventário atual; `default`, `omegasistemas` e `work` autenticados compartilham o mesmo fingerprint do ID externo; `kiver` não autenticado. Snapshot de quota dos perfis Codex está `UNKNOWN`. Nenhum refresh externo foi disparado nesta revisão.
- PASS — inspeção da TUI: `buildUsageRows` emite uma linha por grupo de modelo; `usageHealthSummary` soma essas linhas e o título usa `len(filteredAccounts)`. Portanto “Contas 21” e `6/20 lançáveis` não são contagem de identidades distintas. Percentuais exibidos são saldo restante, e a classificação usa a menor janela quando ambas são conhecidas.
- PASS — `--with` não consta no inventário persistido atual. Há processos antigos com `/proc/<pid>/exe` apontando para o inode removido após substituição; sem identificar inequivocamente qual terminal está na captura, o screenshot deve ser tratado como possivelmente stale até reabrir só a TUI.
- NO_GO — a segunda identidade Codex não está autenticada e não há saldo atual comprovado; handoff/geração entre contas não podem ser homologados. Não houve alteração de perfis nem interrupção de processos nesta revisão.

## 2026-11-20 — Fase 1 da finalização local

- PASS — `go test ./internal/control/web -run '^TestResolveInterventionHTTPDecisionSurvivesServerRestartExactlyOnce$' -count=1`; cobre paginação por cursor e garante que `resolved_by`/ID da intervenção não vazem na timeline HTTP.
- PASS — `make quality-full` na árvore modificada: Go completo, `-race`, Web 151 arquivos / 959 testes, contrato de versão e `govulncheck` sem vulnerabilidades. Log bruto: `/tmp/nexus-quality-full-20261119.log`.
- PASS — `make build build-desktop build-hud`. Hashes: CLI `4ef28dfaf430bd509e40db1e2e76884db4612fbb05bb78ec875d317d4cfbb628`; Desktop `67bd6e0094a247afc96f99c3be4a2fb05c8686348018773a67c119189695d06c`; HUD `afa98abcd425c98a5aabe1b386b05281f5a007c035d8340226349950cbdfeb71`. `nexus version` confirma `1.0.0`, `6c322427`, Go 1.26.11.
- PASS — `make docs-verify`: 254 arquivos Markdown e 33 assets/arquivos requeridos. PASS — `node scripts/verify-agent-workspace-evidence-map.mjs`: 48 capacidades, 97 critérios (95 source+test, 2 source-only), zero aceites certificados. O verificador normal de readiness continua `BLOCKED (2/11)` e o site público sem NEX.
- PASS — candidato foi copiado atomicamente para `~/.local/share/nexus-continuity-check/nexus`, com hash atual acima; binário anterior preservado em `nexus.pre-quality-20261120`. `~/.local/bin/nexus` não foi substituído.
- NO_GO operacional — consulta sanitizada de perfis: `default`, `omegasistemas` e `work` compartilham a identidade omegaedu; `kiver` não autenticado; todas as quotas Codex `UNKNOWN`. OAuth `nexus login codex kiver` continua aguardando callback. Nenhum refresh pós-OAuth, geração ou handoff real foi executado.
- Worktrees revisadas e preservadas: dois branches `iapro/agent/*` em `1c722dab` (229 commits atrás, zero exclusivos, alterações locais DEV) e `/tmp/nexus-resume-release-7f899b06` em `7f899b06` (18 atrás, limpa). Nenhum agente correspondente ativo foi encontrado; não houve remoção/prune.
- Resultado: validação de código local PASS; continuidade real e release permanecem **NO_GO** até segunda conta distinta, quota elegível e ensaios manual/automático. O candidato não corresponde a um SHA limpo/congelado.

## 2026-11-20 — Causa da quota Codex UNKNOWN

- Reproduzido com `nexus usage --refresh --json`: app-server quota probe falha e não há leitura de sessão utilizável. O stderr do app-server informa que o access token salvo não pôde ser renovado e orienta a autenticação novamente. Assim, o estado UNKNOWN é resultado do token expirado/inválido, embora `InspectAuth` ainda marque credenciais salvas como autenticadas. Nenhuma chamada de geração foi executada.
- O perfil `codex:kiver` está no fluxo de login oficial para renovar a autenticação. A sessão local aguarda OAuth no browser em `localhost:1455`. Depois do callback, verificar que o perfil volta a autenticar com a conta omegaedu e repetir quota ao vivo antes do handoff.
- `codex:omegasistemas` ainda contém credencial importada do host que identifica omegaedu. Não usar como conta separada até OAuth no perfil correto e confirmação de identidade externa distinta.

## 2026-11-20 — Perfil da conta omegasistemas e login

- Após remover os aliases, Nexus tinha apenas `codex:kiver`, autenticado na conta omegaedu. Não havia perfil ou runtime Codex da conta omegasistemas disponível para o teste.
- Criado perfil isolado `codex:omegasistemas` e iniciado o fluxo oficial OAuth do Codex no terminal. Login aguarda a conclusão no navegador local. Não executar handoff nem geração até o perfil autenticar, confirmar identidade distinta e mostrar quota elegível.
- Próxima ação após concluir OAuth: validar `nexus profiles --json` e `nexus usage --refresh --json` de forma sanitizada, então retomar o ensaio manual descrito em `SPECS/RELEASE_FINALIZATION_PLAN.md`.

## 2026-11-19 — Candidato para aceite de continuidade

- PASS — recompilado e instalado o CLI local em `~/.local/bin/nexus`, base `6c322427` com árvore modificada. Identifica-se como `1.0.0`, build Go 1.26.11. SHA-256 `6fe4756615b479624f7a589955adc6cf450503716093f886c0fd9e63a6e8b255`. Smoke confirma versão, três perfis Codex autenticados visíveis e opção `--no-attach`. Backup anterior preservado em `~/.local/share/nexus-backups/nexus-before-reinstall-20261119T182653Z`. O roteiro está em [plano de finalização](SPECS/RELEASE_FINALIZATION_PLAN.md#teste-do-maestro).
- A primeira execução de `go test ./...` encontrou `TestMissionFailoverCostObservationAttributionFollowsExecutingRuntime` tentando interpretar saída PTY como JSON de attach. Após ordenar a fila de frames, o teste passou em cinco execuções consecutivas. O teste novo trava a ordem da fila. PASS — race detector no host e no protocolo após o fix. Os pacotes app, registry, handoff e scheduler passaram no race após a alteração do CLI.
- PASS na árvore final — `go test ./...`, `make lint-go` com zero issues, `make security` sem vulnerabilidades reportadas, links locais do plano e `git diff --check`.
- PASS no checkout Maestro `v1@f27ba2c` — handshake Bridge v1 anuncia `runs.submit` e `node --test tests/cli-durable-worker-e2e.test.js` passou 2/2. A evidência usa processos CLI e executor fixture. A paridade com o CLI distribuído permanece aberta.
- NO_GO de homologação — 48 capacidades e 97 critérios mapeados, zero critérios certificados. NEX 2/11 e `--require-ready` bloqueado. A troca Codex manual e automática com duas contas reais é o próximo teste do maestro. O CLI padrão segue instalado e a credencial do AI Manager ficou intacta.

## 2026-11-19 — Continuidade Codex local

- PASS — `go test ./...` na árvore local; `make lint-go` (0 issues); `make security` (No vulnerabilities found); `go build -o /tmp/nexus-continuity-validation ./cmd/nexus`; `git diff --check`.
- PASS — race detector em `internal/control/registry`; testes focados de `internal/control/registry`, `internal/core/scheduler`, `internal/control/handoff`, `internal/app`, `internal/control/web` e `internal/nexus` também passaram.
- NO_GO operacional — não copiei nem removi `auth.json` de `kivergmail`: duas sessões Codex que usam o diretório ainda estão ativas. Permissão de origem segue `0600`. Escopo salvo declara identidade distinta de `kiver`, `work` e `default`, mas credencial atual/quota ainda não foram verificadas. Nenhuma geração de modelo foi iniciada e nenhum E2E real de troca aconteceu.

## 2026-11-19 — Codex e triagem GitHub

- PASS no CLI instalado de `6c322427`. A resolução via PATH passou a usar o build de novembro. Inspeção de perfis confirmou dois registros Codex, uma identidade de provedor e autenticação saudável nos dois perfis.
- PASS na cópia isolada de `6c322427` com o patch local. Regressões de rotação, continuidade, failover e launch com race detector, `go vet` e golangci-lint nos pacotes afetados, build do CLI Go e smoke de `status --json`. #218 passou 30 vezes sob race detector na cópia isolada em Linux. O teste da árvore compartilhada encontrou incompatibilidade preexistente na assinatura de `ListMissionRunEvents`.
- NO_GO. Validador de entrega NEX reportou 2/11. Linux smoke da ponta remota verde, CI canônica na fila e preflight Windows falhou em `TestSessionHost_TwoClientLeaseHandoffIsAuditedAndSingleWriter` no run `44402136168`. Nenhuma chamada de geração nem troca entre contas Codex reais foi feita.

## 2026-11-17 — 2ª varredura

- PASS — PR #217 merged @ `6ab69945`: ps1 do first-run reconstruído (**tip anterior tinha 9 erros de parse** e blocos duplicados do squash do #215) + guarda de sintaxe PS no CI. Tip: ps1 0 erros, yaml OK, `make quality` 0 FAILs/911.
- PASS — `fix/hud-show-restore-v2` deletado (conteúdo 100% presente no tip); `docs/nexus-1.0-portal-20261022` deletado (superseded por `docs-site/`; PR original era closed-unmerged). Remotos **63** (80 removidos no total).
- KEEP — NEX motion/companion branches sob governança de identidade (não integrar sem owner visual); v1.1 lines mantidas para pós-1.0.
- OPEN — #214 (race estrutural handoff pós-revoke, estoura 15s em CI) aguarda ordem de investigação.

## 2026-11-17 — Triagem remota

- PASS — PR #215 squash-merged @ `eb391b36` (Windows Go pin do `go.mod` + null-safety Assistant); quality-full **MAKE EXIT: 0** no tip (1º run morreu por OOM — runner CI na mesma máquina; rerun limpo).
- PASS — 78 branches mortos removidos (71 PR-merged + 7 contidos), remotos 143→65; `origin/pr-61` local limpa.
- KEEP — 25 issues abertas nenhuma fechada: #214 real (falha @15s no CI — race estrutural pós-revoke, investigar antes do mobile/remote), resto = sessões/roadmap/gates visuais.
- DECISÃO MAESTRO — ~10 branches com trabalho único não integrado (NEX rig/companion/v1.1, 2–42 commits): reconciliar × fechar; cruzam com identity lock.

## 2026-11-16 — Tag v1.0.0 @ 14622be8 + pipeline parado no gate nativo (correto)

- PASS — `make quality-full` @ tip `14622be8` com **MAKE EXIT: 0** (format, lint, styles, typecheck, lint-go, test-go, 904 frontend, race suite completa, govulncheck, version contract).
- PASS — Deflake honesto: waits WS do teste de handoff autenticado 5s→15s (0,11s isolado × timeout sob race do pacote cheio; wait não é asserção de latência).
- PASS — Tag `v1.0.0` @ `14622be8` pushed; CI 9/9 required **success no SHA exato da tag** (verificado por API).
- PASS — Gate "Same-SHA CI" do release **funcionou end-to-end**: encontrou o ci.yml completed success no SHA (match client-side `head_sha`+`path`+`event`+`completed`), validou os 9 jobs por nome.
- EXPECTED FAIL — Run Signed Release parou em **"requires exact-SHA native certification policy=all"**: Windows/macOS/Seal checks aguardam as sessões físicas do maestro. Fail-closed correto; nada publicável sem 3 plataformas.
- LIÇÃO — `actions/runs?head_sha=` retorna 0 no repo (server-side filter quebrado); filtrar sempre client-side por jq. E `last` por id sem filtro de workflow pega o Linux smoke — usar `path == ".github/workflows/ci.yml"`.

## 2026-11-16 — GO ceremony kits (parte executável)

- PASS — Kit 3/Linux: homologação automatizada completa **PASS** @ `1.0.0 / 4d07d831f3c2…` (docs-verify, frontend, gofmt/vet/golangci/govulncheck, version contract, race, control E2E, agent interop, builds ×3, browser E2E ×9, a11y, visual, goreleaser snapshot, DEB smoke). Evidência local gitignored com screenshot real 1440×900 + test.log + binário DEB (`e2b50ab5…`).
- PASS — Kit 2 pipeline: trust root rotacionada (arquivo + var GitHub → `faa2e250…` = chave enrolada 10/11); ed25519 aceita pela trust store no verificador offline (dry-run); trio de produção no SHA final.
- PASS — Kit 1 parcial: AGY **1/2** (kivervinicius-gmail 5h ok; kiveromegasistemas sem janela 5h — maestro). Evidência commitada em `DEV/validation/current/agy-quota-final.json`.
- FAIL/NÃO EXECUTADO (maestro): AGY 2/2, Windows/macOS físicos, Kit 4 two-client, Kit 5 non-stop (2ª conta codex), aceite 48/48, NEX owner approval, maestroSha. Bundle offline fail-closed correto: "scope not certified" + "exactly three platforms".
- PASS — CI @ tip: Linux smoke ✅; homologation Windows 🔴 apenas por runner físico offline (esperado).

## 2026-11-16 — Versão definitiva 1.0.0 + bandeja do HUD com resolução em lote

- PASS — Versão: `VERSION` = `web/package.json` = `1.0.0` (definitiva, canal stable automático); VERSION CONTRACT PASS; `verify-release-docs` PASS; `release-version.test` 3/3; testes Go de update/canal PASS (fixtures beta são cenários de canal, intocados).
- PASS — Recurso da bandeja: filtro de snoozes em `projectMascotAttention` (correção: "Adiar" antes só silenciava a bolha e o item ficava na lista para sempre); `groupMascotAttention` agrupa duplicatas com contador ×N; "Adiar todas" com persistência localStorage; i18n EN/PT/ES; vitest **904/904** com 4 testes novos.
- PASS — `make quality` completo (format-check, lint-frontend, lint-styles, typecheck, lint-go, test-go, test-frontend, version-check) + build + `make install-local` → runtime `1.0.0 @ 9e5d4548` vivo (HTTP 200, health ok).
- NÃO EXECUTADO: aceites visuais do owner (pacote `owner-visual-approval-20261115-rig`), Windows/macOS nativos (runners físicos offline), kits 1–5 do GO.

## 2026-11-12 — Non-stop Codex fatias 1–2 + fatias 14–16 + security GO-2026-6859

- PASS — Go (toolchain 1.26.11): `make test-go` completo sem FAIL; `make vet`; `make lint-go` 0 issues; `make race` sem data races; `make security` "No vulnerabilities found"; `go build ./...` + gofmt limpos.
- PASS — Novos testes Go: session discovery codex ×5; watcher host ×3 (+race); attach-follow ×5; fail-closed quota ×3; guarda interativa ×1; quota pattern watcher ×7; evidência/subscriber nexus ×5; challenge serviço ×6 + endpoint HTTP ×4; sharing fase 2 registry ×3 + HTTP ×2.
- PASS — Web: `npm run quality` completo → **897/897 testes em 141 arquivos** (fatias 14 + 17: VisualDiffPanel + ShareGrantsCard + models 14 testes + discovery/tour/i18n ×3); tsc, eslint, stylelint, prettier, check:styles, build — todos verdes.
- PASS — Contrato: `verify-agent-workspace-v1.mjs` = "scope 48, certification still pending"; evidence map 97 cláusulas (95 source+test, 2 source-only honestas de CI multi-SO), zero unmapped.
- FAIL/NÃO EXECUTADO (gates externos do GO): aceite manual non-stop com 2 contas codex reais (maestro); NEX master visual (maestro); AGY 2/2; worker Maestro + pacote assinado; execução física 3 SOs; E2E two-client em app distribuído. GO segue **NO_GO** por esses gates, não por código.

## 2026-11-10 — Fatia 13 (UI release-desk) + plano OMP

- PASS — `npx vitest run releaseDeskModel.test.ts i18n.test.ts`: 13/13 (model com nulls/tones/Intl + paridade de chaves ×3).
- PASS — `npm run typecheck`, eslint focado, stylelint do module.scss, prettier, `npm run build` — todos verdes.
- Plano OMP registrado em `DEV/SPECS/OMP_QUOTA_ROUTING_PLAN.md` (somente planejamento; 4 decisões aguardando o maestro).
- NÃO EXECUTADO: E2E visual do card no app distribuído; aceite.

## 2026-11-10 — Rotação por saldo disponível

- PASS — `go test ./internal/core/scheduler -run TestBalancedSelection -count=1 -v`: 8/8, incluindo 3 testes novos da política "mais saldo primeiro".
- PASS — `go test ./internal/core/scheduler ./internal/core/quota ./internal/core/fallback -count=1` e `go test ./internal/app -count=1` (busy_failover): todos verdes; `go vet` limpo.
- Comportamento novo codificado: conta com mais quota medida vence sempre; opaque fica em tier inferior; empate gira por cursor persistido.

## 2026-11-10 — Visual Diff wiring

- PASS — `go test ./internal/control/web -run TestBrowserVisualDiffExplicitPair -count=1`: par idêntico com artefato PNG, 422 de size mismatch, 400 sem limiares, 400 sem modo, 405 em GET.
- PASS — `go test ./internal/control/web -count=1` completo (67s); build/vet limpos; validador do mapa PASS.
- NÃO EXECUTADO: fluxo visual na UI (capturar dois frames e comparar); recheck server-side com sessão real de browser; aceite `pending`.

## 2026-11-10 — Release Desk: aprovação assinada

- PASS — `go test ./internal/nexus -run 'TestVerifyReleaseApproval|TestLoadReleaseApproval' -count=1`: 3 testes (round-trip, fail-closed com 4 cenários, skew).
- PASS — `go test ./internal/control/web -run TestProjectReleaseDesk -count=1`: 4 testes, incluindo o fluxo assinado end-to-end via HTTP (trust store + bundle no repo do fixture).
- PASS — `node --test scripts/sign-release-approval.test.mjs`: 2/2 (round-trip com verificação independente da canonical form; mismatch e overwrite recusados). Prettier PASS nos 2 arquivos.
- PASS — `go test ./internal/nexus -count=1` completo (123s); validador do mapa PASS com os novos refs (padrão de testRefs Go-only mantido — teste node do signer registrado nos DEV docs, como o signer anterior).
- NÃO EXECUTADO: aprovação real do maestro para o SHA de release (o circuito está pronto; o aceite é humano); UI do desk.

## 2026-11-10 — Parallel Challenge

- PASS — `go test ./internal/nexus -run TestEvaluateChallenge -count=1`: 5 testes puros verdes.
- PASS — `go test ./internal/nexus -count=1` completo (116s); validadores do contrato/mapa PASS após `parallel-challenge` → `partial`.
- NÃO EXECUTADO: despacho real multi-agente via MissionRunner + UI; aceite `pending`.

## 2026-11-10 — Workspace Sharing

- PASS — 8 testes puros do registry (`workspace_sharing_test.go`) + 3 testes de integração HTTP (`handlers_workspace_sharing_test.go`): viewer flow completo com revoke imediato (403 na chamada seguinte), deny explícito de grant desconhecido/parâmetro ausente, payload restrito ao projeto concedido.
- PASS — `go test ./internal/nexus ./internal/control/web -count=1` completos verdes; gofmt limpo; validadores contrato/mapa PASS após `workspace-sharing` → `partial` (48 caps, 97 cláusulas, 95 source+test, 2 source-only).
- Segurança: deny-by-default com razões determinísticas; viewer-only (mutação negada por teste); escopo obrigatório de projeto (cross-project negado por teste); IDs randômicos não enumeráveis; gestão de grants no caminho autenticado+CSRF. Sem secrets novos; sem mutação de dados de produção.
- NÃO EXECUTADO: UI de gestão de grants; persistência durável (fase 2 — ADR follow-up); TTL e auditoria; aceite `pending`.

## 2026-11-10 — Agent Compare

- PASS — `go test ./internal/nexus -run TestCompareAgentImplementations -count=1`: 7 testes puros verdes (independência de worktree, critérios explícitos, peso de falhas, UNKNOWN≠0, custo decide só com evidência, empate misto, kind inválido explícito).
- PASS — `go test ./internal/nexus -count=1` completo (127s); validadores do contrato/mapa PASS após `agent-compare` → `partial`.
- NÃO EXECUTADO: orquestração de execução nas worktrees + wiring do custo real + UI — gaps explícitos; aceite `pending`.

## 2026-11-10 — Visual Diff

- PASS — `go test ./internal/nexus -run 'TestCompareScreenshots|TestRenderDiffArtifact' -count=1`: 7 testes puros (inclui determinismo e fronteiras de limiar) verdes.
- PASS — `go test ./internal/nexus -count=1` completo (117s); gofmt limpo; validadores do contrato/mapa PASS após `visual-diff` → `partial`.
- NÃO EXECUTADO: encadeamento com capturas reais do browser (serviço + UI), persistência de artefatos, homologação — gaps explícitos no mapa; capability `pending`.

## 2026-11-10 — Release Desk

- PASS — `go test ./internal/nexus -run 'ReleaseDesk|ParseCommitReferences|MergePublish|VerifyReleaseGate|ParseReleaseCommitLine' -count=1`: 8 testes puros verdes.
- PASS — `go test ./internal/control/web -run TestProjectReleaseDesk -count=1`: 3 testes de integração com repo git real (range base/head correto via merge-base, 2 commits, PR #55 vs issue #114 separados, bloqueio com razão de aprovação, ref `main;rm` → 400, POST → 405).
- PASS — pacotes completos: `go test ./internal/nexus -count=1` (132s) e `./internal/control/web -count=1` (69s); gofmt limpo.
- PASS — `verify-agent-workspace-v1.mjs` + `verify-agent-workspace-evidence-map.mjs` após `release-desk` → `partial` (48 caps, 97 cláusulas, 95 source+test, 2 source-only).
- NÃO EXECUTADO: UI do Release Desk (card pendente — gap explícito no mapa); homologação/aceite (pending); fluxo real de aprovação assinada integrado ao `sign-offline-release-evidence` (persistência pertence ao caminho offline, próximo passo natural da fatia).

## 2026-11-10 — Design-inspect drawer UX

- PASS — vitest: `BrowserSurface.test.ts` + `designInspectHandoff.test.ts` + `terminalResolution.test.ts` + `i18n.test.ts` (30/30) — handoff de inspeção, resolução e paridade ×3 com as 20 chaves novas.
- PASS — typecheck; ESLint 0 em `BrowserSurface.tsx`/`resources.ts`; stylelint no module; prettier (1 arquivo com --write); build.
- PASS — validador do mapa após atualização do gap do `design-inspect` (refs de UX reais).
- NÃO EXECUTADO: screenshot 390/1280 no app distribuído (homologação visual — aceite segue `pending`); o crop era reparado por CSS wrap/scroll; evidência visual final exige SHA publicado.

## 2026-11-10 — Agent parking honesto

- PASS — `npx vitest run src/features/agents/agentParkingModel.test.ts`: 10 testes — logicalKey `agent:{id}:terminal`, detecção de superfície aberta, `parkingOptions(false)` sem suspend (nunca mente), `parkingOptions(true)` com suspend, `parkingStatusKey` (null aberta / hiddenWorking ativo / hiddenIdle parado), `isParkedWorking` exato, hint keys, e honestidade i18n ×3 (afirmação de execução contínua + negação explícita de pausa).
- PASS — vitest conjunto com `changeCollisionsModel` e `i18n` (30/30), paridade PT-BR/EN/ES preservada com os novos blocos `agents.parking` e `agents.collisions`.
- PASS — `npm run typecheck` (após afrouxar o tipo do array de locales no teste — literais do catálogo são incompatíveis entre locales por design); ESLint 0 nos arquivos tocados; stylelint; prettier `--write` em 2 arquivos; `npm run build`.
- PASS — `node scripts/verify-agent-workspace-v1.mjs` + `verify-agent-workspace-evidence-map.mjs` (48 caps, 97 cláusulas, 95 source+test, 2 source-only, 0 unmapped) após `agent-parking` → `partial`.
- NÃO EXECUTADO: interação real do botão "Ocultar superfície" em app distribuído (exige E2E visual); homologação — capability segue `partial`/`pending`.

## 2026-11-10 — Detector de colisões de edição

- PASS — `go test ./internal/nexus -run 'TestParseDiffHunks|TestDetectChangeCollisions' -count=1`: 6 testes puros (extração de faixas, caminho com espaço/arquivo novo, overlap de hunks, disjunto = incerto com razão, inserção-âncora vs edição da mesma linha, arquivos de worktree único ignorados, determinismo).
- PASS — `go test ./internal/control/web -run TestProjectChangeCollisions -count=1`: 3 testes de integração com repositórios git reais em temp (repo + worktree vinculado, edições não commitadas) — overlap mesmo arquivo/mesma linha → `hunk-overlap` sem incerteza e 2 worktrees listados; edições disjuntas (linha 2 vs 28) → `same-file` incerto com `uncertain_count=1`; POST → 405.
- PASS — `go test ./internal/nexus ./internal/control/web -count=1` completos (120s/66s) verdes — nenhuma regressão nos pacotes tocados.
- PASS — web: `vitest` `changeCollisionsModel.test.ts` 6/6 e `i18n.test.ts` 8/8 (paridade dos 3 locales com as novas chaves `agents.collisions.*`); `npm run typecheck`; ESLint 0 erros nos arquivos novos/alterados; stylelint no novo module SCSS; prettier `--check`; `npm run build` (bundle + NEX SVG export).
- PASS — `node scripts/verify-agent-workspace-v1.mjs` (escopo 48) após `change-collision-detector` → `partial`; evidence map reescrito com refs reais.
- NÃO EXECUTADO: homologação do card em app distribuído/SHA publicado (aceite `pending`); scan em projeto real com >16 worktrees (limite coberto por código, não por teste); `make quality` consolidado da árvore multi-lane não reexecutado nesta fatia (gates focados + pacotes Go completos cobrem o diff).

## 2026-11-10 — Reconciliação, trust store/signer e auditoria de galhos

- PASS — Contrato reconciliado: `node scripts/verify-agent-workspace-v1.mjs` (escopo OK) + `node scripts/verify-agent-workspace-evidence-map.mjs` (48 caps, 97 cláusulas, 95 source+test, 2 source-only, 0 unmapped, 0 certificados) + testes do mapa 4/4 (contagem dinâmica). Statuses corrigidos: `design-inspect` e `maestro-managed-dependency` `missing→partial` com gaps reescritos; 9 `missing` restantes confirmados sem implementação por grep.
- PASS — `node --test scripts/sign-offline-release-evidence.test.mjs` 4/4: round-trip Ed25519 (assinatura válida alcança checagem estrutural; chave não enrolada falha na assinatura), recusa de payload já assinado, `--hash` sha256. Smoke com chave real + trust store enrolado PASS (erro esperado = checagem estrutural, não de assinatura).
- PASS — Auditoria de galhos por conteúdo: 8 galhos verificados 100% integrados/superseded (pr/55, pr/57, pr/58, pr/59, pr/64, pr-review/*, fix/beta2, fix/workspace-dir, homologation). Limpeza: `git worktree prune` + refs `pr/*`/`pr-review/*` removidas + 3 branches locais deletadas. Preservados: `origin/pr-61` (remote), `iapro/agent/*` (AI manager).
- NÃO EXECUTADO: deleção de `origin/pr-61` no GitHub (exige push — decisão do maestro); E2E de túnel público do código de acesso; `make quality` re-executado não foi necessário nesta fatia (só docs/scripts JSON/JS — validadores específicos cobertos acima).

## 2026-11-10 — Pareamento remoto por código de acesso

- PASS — `go test ./internal/control/web -count=1` completo (66s): pacote integral verde, incluindo 8 novos testes de `access_code_test.go` (geração Crockford base32 sem duplicatas, uso único, normalização I/L/O + caixa + pontuação, guess errado não consome convite, vínculo ao host sem consumir, túnel inativo falha fechado, guarda de 10 falhas revoga convites, endpoint pair autentica/rejeita/revoga/nunca por GET). Regressão de auth (`TestExchangeBootstrap|TestTunnelInvite|TestLoopback|TestIssue|TestRemote|TestAuth`) PASS — refatoração `newSessionLocked` preserva semântica de consumo pós-entropia.
- PASS — `go test -race ./internal/control/web -run 'AccessCode|ExchangeAccessCode|Pair' -count=1`; `go vet ./internal/app ./internal/control/web` limpo.
- PASS — suíte web completa: `npx vitest run` 136 arquivos / 856 testes (6 novos: 3 de `remoteAccessModel`, 3 de `pairWithAccessCode` em `api.test.ts`).
- PASS — typecheck strict, ESLint (0 erros; 1 warning pré-existente de outra lane em `FlowRunSurface.tsx:122`), stylelint, prettier (após `--write` em 2 arquivos), `npm run build` (bundle + NEX SVG export OK), `git diff --check` limpo.
- PASS — `node scripts/verify-agent-workspace-evidence-map.mjs`: 48 capabilities, 97 acceptance clauses (95 source+test, 2 source-only, 0 unmapped, nenhum aceite); `node scripts/verify-agent-workspace-v1.mjs` escopo OK; testes do validador 4/4 após tornar a contagem de cláusulas dinâmica (soma do contrato; o literal "96" não sobreviveria à extensão legítima do aceite).
- NÃO EXECUTADO: E2E em túnel público real com dois dispositivos físicos (depende de infra externa); `make quality-full` consolidado da árvore multi-lane permanece pendente de nova execução após todas as lanes convergirem.
- PASS — Gates consolidados da árvore completa (multi-lane, 2026-11-10): `make quality` EXIT=0 (format/lint-frontend/lint-styles/typecheck/lint-go/test-go/test-frontend/version-check — 1ª execução falhou transitória no build de `scripts/sign-update-manifest` e `flatted` durante reescrita de node_modules; reexecução limpa), `make race` EXIT=0, `make security` EXIT=0 ("No vulnerabilities found"). `gofmt -w` aplicado a `access_code_test.go`.

## 2026-11-09 — Focus Queue real + correções de gate (Comparison Lab, maestro, hermeticidade, marker race)

- PASS — `npm --prefix web run test -- --run src/app/focusQueueModel.test.ts` (5/5): ordenação severidade→tempo, dedupe por episódio (`fp:`/`rt:`), não-reabertura (`attention_submitted_revision >= attention_revision`), only honest needs_user + erro observado, sanitização e determinismo de rebuild.
- PASS — vitest focado 31/31 (`focusQueueModel`, `featureAnnouncements`, `featureTour`, `tourTargets`, `featureReveal`): catálogo de descoberta íntegro com a nova superfície `notifications`, âncora `data-tour="focus-queue"` presente em `FocusQueueSection.tsx`, i18n discovery/tour nos 3 idiomas.
- PASS — `node scripts/verify-agent-workspace-evidence-map.mjs` (48 capabilities, 96 critérios; 94 source+test, 2 source-only, 0 unmapped, nenhum aceite) + `node --test scripts/verify-agent-workspace-evidence-map.test.mjs` (4/4). focus-queue agora aponta para os arquivos reais implementados; `assertionAudit: partial`, cobertura `unverified`.
- PASS — `cd web && node scripts/verify-report.mjs` 10/10 (format, typecheck, lint, stylelint, null-arrays, test 135 arquivos/850 testes, i18n, build, embed-sync, ui-markers). O gate `null-arrays` voltou a PASS após normalizar `checks`/`changed_files` em `ComparisonLabPanel` com `asArray`/`asStringArray` (falha pré-existente em código commitado).
- PASS — `go test ./internal/nexus -count=1` completo (129s) após remover código morto do contrato CLI antigo em `maestro.go` e reescrever `TestMaestroCapabilitiesNegotiatesBridgeV1Contract` (handshake fake com marker, `runsSubmit=false`, sem ORCHESTRATE, memória read-only).
- PASS — `go test ./internal/profile -run TestGetAccountInfo` e `go test ./internal/app -run TestControlPlaneCLICommands` após fixar `NEXUS_REAL_HOME` temporário: `Create` adota credenciais reais do host (`AdoptHostAuth`) e os testes liam o estado AGY/Codex local (e-mail real vazava no output). Produto inalterado; teste agora determinístico.
- PASS — `go test -race ./internal/control/web -run TestTerminalHandoffAuthenticatedClientsShareProcessAndPersistIdentity -count=5` após trocar leitura única do marker file por polling (`awaitMarkerContains`): o echo do WebSocket podia vencer o append do processo filho sob `-race`.
- PASS — `make lint-go` (0 issues) e `make race` completo (`RACE_EXIT=0`, zero FAIL) após `go clean -cache` (cache Go corrompido no meio da 1ª tentativa por pressão de disco/outra lane: `link: cannot open file .cache/go-build/...`).
- PASS — `make security` (`SECURITY_EXIT=0`, govulncheck: "No vulnerabilities found").
- PASS — `make quality` sobre a árvore final (`QUALITY_EXIT=0`): format-check, lint-frontend (0 erros; warnings pré-existentes apenas), lint-styles, stylelint/check:styles, typecheck, lint-go, test-go, test-frontend, version-check ("all sources consistent").
- PASS — `make build` sobre a árvore final (`BUILD_EXIT=0`).
- PASS — `git diff --check` limpo.
- FAIL esperado — nenhum. Continua **NO_GO**: gates externos abertos (AGY 1/2 elegíveis 5h, worker durável Maestro ausente com `runsSubmit=false`, pacote oficial assinado/multiplataforma, artefato distribuído exact-SHA, aceite 48/48, `make docs-verify` bloqueado por manifesto visual stale).

## 2026-11-09 — Maestro Bridge v1 + revogação de terminal + corrida Event Bus

- PASS — `NEXUS_MAESTRO_CLI_TEST_PATH=/tmp/nexus-maestro-v1-wrapper go test ./internal/nexus -run '^TestMaestroBridgeV1ContractInterop$' -count=1 -v`. O wrapper invoca o checkout real `/projetos/tools/Orquestrador-Maestro/bin/orquestrador-maestro.js` na branch `v1`; inicialização JSON-RPC v1, `project.context`, `plans.validate` e `runsSubmit=false` foram validados. O wrapper é temporário, não pacote instalado/distribuído.
- PASS — `go test -race ./internal/control/events ./internal/control/web -run 'Test(UnsubscribeRacesWithPublish|AuthManagerSessionWatcher|TerminalHandoffAuthenticatedClientsShareProcessAndPersistIdentity)$' -count=1`. Prova revogação/expiração observada, fechamento de WebSocket, transferência de lease e ausência de input pós-revogação no processo; inclui regressão de corrida Publish/Unsubscribe.
- PASS — testes focados de discovery Maestro e `go test ./internal/nexus -count=1` na revisão em curso. Ainda executar `make quality-full`, `make build`, contrato/evidence map e `git diff --check` depois das outras lanes.
- Estado correto de Maestro: Bridge v1 é descoberto por handshake. Advice e verification genéricos não estão anunciados no Bridge canônico; endpoints CLI legados permanecem degradados, sem fallback/veredito local inventado. `runs.submit` está explicitamente false.
- Auditorias das 48 capacidades/96 critérios terminaram: todas foram avaliadas semanticamente, mas nenhuma certificada. Foram identificados gaps locais (incluindo runtime-health, focus-queue, agent-timeline, change-radar, visual-diff, workspace-sharing e release-desk) além de gates externos. O evidence map estrutural não é aceite.
- NO_GO — branch sem checkpoint, gates integral/build por repetir, dependência Maestro sem worker de execução durável, AGY com somente 1/2 contas elegíveis a 5h, providers/custos e artefatos/plataformas exact-SHA pendentes.

## 2026-11-09 — Integração das lanes locais e gate integral

- PASS — `make quality-full`: formato, lint (0 erros; 1 warning ESLint preexistente em `FlowRunSurface.tsx`), Stylelint, TypeScript, Web 134 arquivos/845 testes, Go completo + race e govulncheck (`No vulnerabilities found`). `make build` e `git diff --check` também passaram.
- Nota de execução — a primeira tentativa de `make quality-full` falhou no estágio Go; o log não preservou de forma suficiente o primeiro pacote/teste. Em seguida, `make test-go`, `make race` e uma nova execução integral passaram. Manter atenção a eventual intermitência em execuções futuras.
- PASS — `node scripts/verify-agent-workspace-v1.mjs`, `node scripts/verify-agent-workspace-evidence-map.mjs`, testes do contrato 5/5. Mapa 48/96: 94 source+test, 2 source-only, 0 unmapped, 0 certificados.
- PASS — E2E Design Inspect local: elemento selecionado, inspeção read-only, send explícito para o Agent Beta escolhido, sem auto-start; asserts dos controles e textos completos nos viewports 1280/390. Vitest combinado das lanes: 8 arquivos/36 testes.
- PASS — testes focados Agent Groups de store/API e Vitest model/surface/tour/âncoras; ESLint/Stylelint/Prettier e typecheck passaram. Limite: nenhum E2E demonstra runtime/PTY viva após reorder/filter.
- PASS — `go test ./internal/core/scheduler -run 'TestBalancedSelection|TestBalancedAGY|TestAGYBalancedQuota' -count=1`; `go run ./cmd/nexus maestro status --json` com CLI instalado retorna `available=true`, ASSIST e contracts 1.0.0; interop real Go→Maestro passou com `NEXUS_MAESTRO_CLI_TEST_PATH` definido.
- BLOCKED — `make docs-verify`: manifesto visual stale e alterações locais sem captura homologável no SHA publicado. Não regenerar snapshots sintéticos como substituto.
- NO_GO — mudança local ainda sem SHA commitado; AGY só 1/2 elegíveis a 5h, Maestro oficial assinado/multiplataforma ausente, runtime móvel/túnel/provider e custos reais não comprovados; nenhuma das 48 capacidades foi certificada e 60 critérios referenciados ainda precisam auditoria de assertions.

## Snapshot — A2 lifecycle concorrente e redaction de browser — 2026-11-09

- PASS — `make quality-full`: format-check, ESLint (0 errors; six existing warnings), Stylelint, TypeScript, Web 131 arquivos/833 testes, Go completo + race; `internal/nexus` race passou em 287,551 s; `govulncheck` terminou `No vulnerabilities found`.
- PASS — suites focalizadas browsercontrol, nexus e control/web; regressões sob `-race` para aquisição cancelada e serialização de Start/Stop/Recover/SafeApply/mission/interactive runtime/continuity. Redaction cobre active actor, URL e snapshot JSON/text. `make build` e smoke `NEXUS_BROWSER_INTEGRATION=1 go test ./internal/browsercontrol -run '^TestChromiumSmokeOptional$' -count=1 -v` passaram.
- PASS — mapa estrutural 48/96: 93 referências source+test, 3 source-only, 0 unmapped, 0 certificados; contrato e mapa validados, testes do verificador 5/5 e `git diff --check` limpo.
- BLOCKED — `make docs-verify`: enumera manifest visual stale para ComparisonCampaignPanel/i18n/tipos desde `1c048f8d` e alterações locais em DirectSession/UI sem evidência visual do SHA. Isso não constitui homologação.
- NO_GO — referências no mapa não encerram os gaps de design-inspect (seleção/DOM), live-preview (processo/porta e controle de URL), device-handoff (dois clientes autenticados + execução única), nem requisitos externos AGY/Maestro/provider/exact-SHA.

## 2026-11-09 — E2E DirectSession no commit publicado e recheck Maestro

- PASS — exportei `e7268be6d08ee9aa1c6a0a067b140476d8fbcbb8` com `git archive` para evitar alterações locais concorrentes e rodei `NEXUS_E2E_ARTIFACTS_DIR=/tmp/nexus-e7268be6-source-artifacts npm --prefix <archive>/web run test:e2e:first-run-import`. Fluxo DirectSession atingiu Core compilado da árvore exata para CRUD/config/stop, verificou ordem start→stop→delete, Agent final ausente e 390 px sem overflow. Captura real arquivada em `DEV/validation/current/direct-session-cancel-e7268be6/`.
- Limite — a UI é montada do bundle do checkout, host usa harness local e provider/start está em fixture. Não certifica runtime de provider, app desktop/distribuído, login de dois perfis ou GO.
- Falha inicial observada — CLI antigo do PATH rejeitava `capabilities --json`. Apontei o alias do perfil ao CLI compatível no checkout Maestro e guardei o destino anterior como backup reversível. Revalidação sem override: `go run ./cmd/nexus maestro status --json` filtrado reportou `available=true`, `ASSIST`, CLI 1.1.0, contracts advice/verification 1.0.0; `NEXUS_MAESTRO_CLI_TEST_PATH=<alias maestro> go test ./internal/nexus -run '^TestMaestroCLIContractInterop$' -count=1 -v` passou. Ainda falta pacote oficial assinado e smoke no aplicativo distribuído.

## 2026-11-09 — live-preview + device-handoff reais locais

- PASS — `go test -race ./internal/browsercontrol -count=1`: processo filho/porta são validados por `/proc`; Chromium real bloqueou fetch e redirect cross-origin antes que o servidor externo recebesse qualquer hit. `go test ./internal/control/web -count=1`, `go vet ./internal/browsercontrol ./internal/control/web`, build cross-platform do pacote para Windows amd64 e macOS arm64 passaram. Não-Linux permanece intencionalmente fail-closed, ainda sem preview funcional nesses OS.
- PASS — `go test ./internal/control/host ./internal/control/web ./internal/control/events ./internal/control/protocol -count=1`; integração authenticated HTTP/WebSocket x5 e race focal. Dois cookies distintos chegam ao mesmo runtime/process generation; lease takeover nega Alpha, executa marcador Beta exatamente uma vez e SQLite registra IDs/atores pseudônimos sem bearer.
- PASS — mapa 48/96 estrutural: 93 source+test, 3 source-only, zero unmapped/certificados; verificador do mapa e testes do contrato (5/5).
- Design-inspect: Go/browsercontrol/web, Vitest 42/42 e E2E 1280/390 passaram; porém a captura revisada mostrou resultado do inspector recortado no drawer e a lane está ajustando a apresentação. Ainda não contar a entrega UI como visualmente fechada. Máscaras cobrem formulários/padrões conhecidos; PII arbitrária em imagem continua fora da garantia.

## 2026-11-09 — A2: cancelamento autenticado de DirectSession sem órfão

- PASS — `go test ./internal/control/web -run '^TestAuthenticatedAgentCancellationStopsRuntimeWithoutOrphan$' -count=1 -v` e `go test ./internal/control/web -count=1`: API com sessão/CSRF inicia stop verificado de SessionHost standalone supervisionado; Agent fica `STOPPED`, geração registra `StoppedAt` e runtime sai do Registry.
- PASS — `npm --prefix web run test -- --run src/features/work/featureTour.test.ts src/features/work/directSessionLifecycle.test.ts src/features/work/featureAnnouncements.test.ts src/features/work/featureTourAnchors.test.ts` (26 testes). Cancelar antes do start remove Agent; cancelar durante o start espera a resposta, tenta stop e só deleta após stop; falha de stop preserva Agent para recovery.
- PASS — `NEXUS_E2E_ARTIFACTS_DIR=/tmp/nexus-a2-cancel-20261109-mobile npm --prefix web run test:e2e:first-run-import`: Core real para create/delete/stop, start controlado pelo harness; sequência observada `create → select-resource → apply-config → start → stop → delete`; lista final de Agents/runtimes vazia. A viewport 390 px não tem overflow horizontal. Screenshot em `/tmp/nexus-a2-cancel-20261109-mobile/direct-session-cancel-mobile.png` mostra rolagem vertical do diálogo para acessar ações.
- PASS — `npm --prefix web run format:check`; validadores do contrato/mapa (48 capabilities/96 critérios, 87 source+test, 9 source-only, 0 unmapped, zero certificados).
- PASS — `go test ./internal/nexus -run '^TestStopWaitsForInFlightAgentStartAndStopsPublishedGeneration$' -count=1 -v`: stop fica bloqueado enquanto o launcher conclui start, para a geração publicada e deixa o Agent `STOPPED` sem runtime ativo. Start/stop/delete compartilham lock por Agent.
- PASS — `make quality-full` no estado de código anterior ao ajuste somente do fixture do verificador: Web 131 arquivos/833 testes; Go integral + race (Nexus 280,909 s, Store 104,383 s); version contract e `govulncheck` sem vulnerabilidades. `make build` posterior também passou, gerando bundle Web e CLI Nexus beta.11.
- PASS — testes do contrato/evidence map 9/9; contrato 48 verificado (pending), mapa 48/96 (87 source+test, 9 source-only, 0 unmapped, zero certificados), catálogo 36 e `git diff --check`. Corrigi fixture sintético para incluir binário de teste explicitamente não distribuível; essa suíte direcionada passou depois do `quality-full`.
- BLOCKED — `make docs-verify`: manifest visual antigo em `1c048f8d`; lista fontes visuais alteradas e não certifica as mudanças DirectSession locais sem captura vinculada a SHA. Captura sintética não substitui homologação.
- Limite — nenhuma conta de provider foi chamada; resposta de start é fixture no browser e o processo fake real é exercitado separadamente pelo teste Go. Ainda faltam dois perfis reais e app distribuído/exact-SHA. A2/capability seguem parciais; GO não certificado.

## 2026-11-09 — Comparison Lab A/B + retomada parcial — verificação corrente

- PASS — `make quality-full`: format-check, ESLint (0 erros; seis warnings já existentes), Stylelint, TypeScript, build Web, 131 arquivos/829 testes, Go integral + race (Nexus 319,240 s; Store 107,440 s), version contract e `govulncheck` sem vulnerabilidades.
- PASS — build e smoke Maestro no SHA publicado `f803d264`: `./nexus version` reportou beta.11/commit correto; `./nexus maestro status --json` retornou available, ASSIST, advice/verification 1.0.0. Go focal; após retry: `go test ./internal/nexus/store ./internal/nexus ./internal/control/web -run 'TestComparison' -count=1`, TypeScript, Stylelint e Prettier.
- PASS — contrato v1 (48 capabilities pending), evidence map (96 critérios: 87 source+test, 9 source-only, 0 unmapped, 0 certificados), map tests 4/4, catálogo 36 e `git diff --check`.
- BLOCKED — `make docs-verify`: a recaptura sintética do portal publicada em `d2a48371` permanece vinculada ao source `1c048f8d`; guard enumera três fontes visuais posteriores. Não refazer captura sintética como evidência de aceite.
- Limite — testes validam preparo, approvals, persistência/recovery, transição parcial no store, dispatch boundary e comparação de runs vinculadas; não fazem provider call nem homologam execução paralela real/app distribuído. Retry da UI não tem E2E visual. Comparison Lab e release continuam partial/NO_GO.

## Histórico — Comparison Lab sem launcher A/B

- PASS — testes de aplicação Nexus para workspaces gerenciadas, base comum, diff, status de testes, custos conhecidos/desconhecidos, snapshot imutável, decisão humana sem merge e ausência de alteração no checkout (`internal/nexus/comparison_application_test.go`).
- PASS — persistência/decisão one-way na store e proteção de projeto/auth/CSRF nas rotas.
- PASS — testes API/Feature Announcement/Tour Anchor, TypeScript, Stylelint e ESLint dos arquivos alterados; `make quality-full` passou (Web 131/828, Go integral + race, lint/format/version/security). Nenhum erro novo de lint; 6 warnings ESLint preexistentes.
- PASS — `make build`; validadores de contrato 48, mapa (87 source+test/9 source-only/0 unmapped, zero certificados), catálogo 36, regressões do mapa 4/4 e `git diff --check`.
- BLOCKED — `make docs-verify`: após o push `a02c298a`, o gate visual informa capturas/manifesto vinculados a `7a26a298…` e nove fontes de renderização alteradas desde esse SHA. Falta browser E2E visual real no SHA publicado; as capturas sintéticas do portal não serão declaradas como homologação.
- Não cobre criação/execução paralela A/B, provider real, UX no artefato distribuído/SHA exato, nem aceite de capability. NO_GO mantido.

## AGY `:balance` — refresh read-only — 2026-11-09

- `NEXUS_REAL_HOME=/home/desenvolvedor nexus usage --refresh --json` consultou as duas contas sem enviar prompt. Snapshots recentes `CACHED/CLI_OUTPUT`; nenhuma geração executada.
- Uma conta retorna somente janelas semanais nos grupos Gemini e Claude/GPT; a outra retorna 5h mensurada nos dois grupos. Assim, a elegibilidade estrita de balance é 1/2. `eligibility.eligible` da quota geral não prova a janela 5h exigida pelo balance.
- Evidência sanitizada: [relatório](validation/current/agy-balance/README.md). Testes cobrem weekly-only rejection, fonte/atribuição/frescor por grupo e cursor round-robin persistente.
- Falta a primeira conta expor 5h e, depois, demonstrar rotação live entre duas contas elegíveis. Não iniciar geração para forçar esse estado.

## Maestro — descoberta da CLI contratual — 2026-11-09

- Reproduzido no host: `orquestrador-maestro` em Node 22/24 precedia no PATH e não implementava `capabilities`; o alias `/home/desenvolvedor/.local/bin/maestro` direciona para Node 20 e expõe contracts 1.0.0.
- Corrigi a preferência de descoberta do Nexus para `maestro` antes dos shims versionados, com regressão para múltiplos executáveis no PATH.
- PASS — `go test ./internal/nexus -run 'TestFindMaestroBinPrefersStableAliasOverNodeVersionShims|TestMaestroCLIContractInterop' -count=1 -v`; integração real `NEXUS_MAESTRO_CLI_TEST_PATH=/home/desenvolvedor/.local/bin/maestro go test ./internal/nexus -run '^TestMaestroCLIContractInterop$' -count=1 -v`.
- PASS — após correção, `make build` e `./nexus maestro status --json`: `available=true`, modo `ASSIST`, Maestro `1.1.0`, `advice=1.0.0`, `verification=1.0.0`.
- Instalação reversível — backup do binário de perfil `nexus.backup.40d479bb`; build `deaf2802` copiado para `/home/desenvolvedor/.local/bin/nexus`. SHA-256 build e destino: `107ac2d74420f17d41f7cfacb7c074f929d81952f1a7c35d34ac1c7e571e9fa6`. `version` aponta para `deaf2802`; status executado pelo caminho instalado retorna `available=true` e ambos contratos 1.0.0.
- PASS — `make quality-full`: format; ESLint 0 erros/6 avisos preexistentes; lint Go 0 issues; Vitest 131 arquivos/826 testes; Go integral e race (`internal/nexus` 302,029s); version contract; `govulncheck` sem vulnerabilidades.
- Limite: o binário Linux do perfil foi atualizado e revalidado, mas isto não substitui o artefato final publicado; matrizes Windows/macOS, empacotamento e assinatura permanecem pendentes.

## P0 A4 — opção estruturada no Attention Radar — 2026-11-09

- Fluxo implementado: metadados choice estruturados e limitados no Bridge → Registry; `CmdChooseInteraction` tipado → backend structured; validação e claim atômico one-shot antes do IPC; endpoint aceita exatamente `input` ou `option_id`; UI mostra botões somente para opções AUTHORITATIVE recebidas. Não há conversão de escolha em input de terminal.
- PASS — o E2E foi repetido no commit publicado `deaf2802` (9,61 s): duas runtimes ACP fixture com pergunta igual; Alpha escolhe `Allow once`, Alpha resolve e Beta segue `needs_user`; consulta autenticada sem overlay e WebSocket real do SessionHost de Beta. Capturas/limites: [relatório](validation/current/attention-structured-choice/README.md).
- PASS — `npm --prefix web run test -- --run src/features/work/featureTourAnchors.test.ts src/features/work/featureAnnouncements.test.ts src/components/AttentionNotification.test.ts` (18 testes); `go test ./internal/control/registry ./internal/control/agentwire ./internal/control/host ./internal/control/web ./internal/nexus -run 'Attention|Structured' -count=1`; `git diff --check`.
- PASS — `make quality-full`: formatação, ESLint (0 erros; 6 warnings preexistentes), lint Go (0 issues), Vitest (131 arquivos/826 testes), version contract, Go integral e race, `govulncheck` sem vulnerabilidades. `make build`: frontend embutido e Nexus v1.0.0-beta.11 construídos.
- A execução de integração foi no SHA publicado `deaf2802`; o fluxo usa fixture ACP, sem provider externo ou app distribuído. Portanto ela é evidência exata deste commit, mas não homologação do artefato distribuído nem do SHA final de release.
- Atualizei o mapa de evidências para incluir o novo pipeline estruturado de choice e remover a afirmação obsoleta de que toda escolha E2E estava ausente. O mapa continua sem certificar aceite: 48/96, 86 refs source+test, 9 source-only, 1 unmapped; validador do mapa e contrato passaram; Vitest focado 18/18.
- P0 A4/capability `attention-radar` continuam parciais; 48 capacidades/96 critérios têm zero certificados. Restam P0 A1–A4, A2 com dois perfis/cancelamento sem órfãos, validação provider real e UX/autorização, AGY com 2/2 elegíveis + rotação real, distribuição Nexus↔Maestro, auditoria dos 96 critérios, app/plataformas/assinatura no exact-SHA. Estado geral: **NO_GO**.

## P0 A3 — GlobalAttentionRadar: foco cross-project — 2026-11-08

- PASS — `npm --prefix web run test:e2e:attention-radar-focus`: Playwright criou dois projetos e dois Project Shell runtimes pelas APIs Nexus, apresentou pergunta idêntica com runtime IDs distintos e confirmou que escolher Beta troca de projeto e anexa o shell de Beta; escolher Alpha retorna e abre Alpha.
- O teste descobriu e a correção resolve perda de seleção ao remount do provider de workspace keyed por projeto: o pedido pendente agora vive acima do provider, espera o layout do projeto destino e carrega o `projectId` da superfície ao navegar.
- O browser intercepta o GET `/api/v1/runtimes` e sobrepõe estados de atenção. Project/Shell creation e foco usam código/APIs Nexus; nenhum provider foi chamado. Portanto isto não prova evento real Registry→API/read model→UI, provider externo, pacote publicado, nem UX no SHA final. Screenshots temporárias: `/tmp/nexus-attention-radar-20261108-sha-check`.
- PASS — `npm --prefix web run quality:full`: Web 131 arquivos/825 testes, build/typecheck/format/style e lint sem erros; 6 warnings ESLint preexistentes. `verify-agent-workspace-v1` (48 pending), evidence map/verificador (4/4; 48/96, 86 refs source+test, 9 source-only, 1 unmapped, zero certificados), feature catalog (36) e `git diff --check` passaram.
- `make docs-verify` ainda precisa da recaptura sintética após commit do código, pois os manifests existentes apontam para fonte anterior. Essa captura apenas mantém os docs alinhados ao source SHA, não homologa a UI.
- Veredito: A3 permanece parcial/pending, `attention-radar` não certificado, 48 capacidades pending e GO geral **NO_GO**. Próxima evidência: combinar o evento/API sem overlay com o browser no mesmo cenário, provider externo e app distribuído no exact SHA final.

### Complemento Registry → API sem overlay — HEAD `ffd5c59f`

- PASS — `go test ./internal/control/web -run '^TestTwoSupervisedACPProcessesAndTwoAuthenticatedHTTPClients$' -count=1 -v` (0,161 s). Dois subprocessos ACP determinísticos são supervisionados por SessionHost; perguntas iguais atravessam IPC/Bridge/Registry. Dois clientes autenticados consultam o endpoint real `/api/v1/runtimes` sem interceptação; resposta IPC faz apenas Alpha chegar a completed, preservando Beta em `needs_user`, e encerrar Beta limpa sua atenção.
- Isto prova processo estruturado até Registry e projeção HTTP, mas não liga o browser Radar nesse mesmo cenário. O Playwright cross-project segue usando overlay da resposta para testar a UI. Não houve chamada a provider externo.
- Veredito e limites continuam: A3 parcial/pending, nenhuma capability certificada, GO **NO_GO** até E2E unificado com browser, provider externo aplicável e validação do artefato no SHA final.

## P0 A3 — evento ACP estruturado até Registry — 2026-11-08

- PASS — `go test ./internal/control/host -run '^TestStructuredACPAttentionReachesRegistryAndSettlesOnlyItsRuntime$' -count=1 -v`: subprocesso ACP real no harness, Bridge e SessionHost de produção, Registry persistente partilhado.
- PASS — duas runtimes com o mesmo título e interaction ID `req-1` ficam separadas por runtime; a pergunta ACP e `end_turn` mantêm `AUTHORITATIVE`, a resposta local correlacionada marca Alpha `SIGNALLED`/`SUBMITTED`/`working` sem concluir o turno, e Beta continua `needs_user` com `AUTHORITATIVE`.
- PASS — `go test ./internal/control/host -count=1`; `go test -race ./internal/control/host -run '^TestStructuredACPAttentionReachesRegistryAndSettlesOnlyItsRuntime$' -count=10`; `go vet ./internal/control/host ./internal/control/agentwire ./internal/control/registry`.
- PASS no estado final deste checkpoint — `make quality-full` (131 arquivos/823 testes Web, Go completo + race, lint Go 0 issues, build/style/type/format/security, `govulncheck` sem vulnerabilidades; 6 avisos ESLint preexistentes/0 erros); validadores 48-capabilities, mapa (4/4, 48/96, 86 source+test, 9 source-only, 1 unmapped, zero certificados), `make docs-verify` (245 Markdown/33 assets), `git diff --check`.
- Limite — subprocesso ACP é fixture determinística; ainda faltam prova API/UI do Radar com foco no runtime certo, provider externo e homologação no app distribuído/SHA final. Capability `attention-radar` e P0 A3 continuam pending/partial.

## `follow-agent` — E2E de interface e controle explícito — 2026-11-08

- PASS — `NEXUS_E2E_ARTIFACTS_DIR=/tmp/nexus-follow-agent-e2e npm --prefix web run test:e2e:agent-terminal-follow`: servidor fixture/API real criou Agent persistido; UI real AgentTerminal/xterm passou pausa/resume e cenários VIEW_ONLY/CONTROL.
- WebSocket provider foi interceptado: o teste comprova mensagens emitidas pela UI e comportamento de reconnect no cliente, mas não broker/host real. Falta E2E backend integrado de attach, lease e revoke.
- PASS — verificador de mapa 4/4; mapa 48/96, 86 refs source+test, 9 source-only, 1 unmapped, zero certificados; `make docs-verify` (245 Markdown/33 assets); `git diff --check`.
- PASS — `make quality-full`: Web 131 arquivos/823 testes, Go completo + race/security, format/lint/type/style/build e version-contract; seis avisos ESLint existentes, zero erros, govulncheck sem vulnerabilidades.
- E2E repetido três vezes com PASS, incluindo execução após rebase no commit `101dd328`; `make docs-verify` passou após o rebase. O commit ainda aguarda push após reconciliação do avanço paralelo remoto.
- Veredito: `follow-agent` parcial/pending; homologação do pacote distribuído no SHA final e revisão humana continuam necessárias.

## `follow-agent` — pausa explícita do acompanhamento ao vivo — 2026-11-08

- PASS — testes focados: `terminalOutput`, `terminalInput`, `featureAnnouncements`, `featureTour`, `featureTourAnchors`, `featureReveal` e `tourTargets`: 31/31.
- PASS — `make quality-full`: format-check, ESLint 0 erros/6 warnings preexistentes, Stylelint, TypeScript, 131 arquivos/823 testes Web, build, version-contract, Go completo + race/security e `govulncheck` sem vulnerabilidades.
- PASS — `node scripts/verify-agent-workspace-v1.mjs` (48 no escopo, todos pending); `node scripts/verify-agent-workspace-evidence-map.mjs` (48/96, 86 source+test, 9 source-only, 1 unmapped, zero certificados); `node scripts/verify-feature-catalog.mjs` (36); `git diff --check`.
- PASS — `npm --prefix web run docs:capture` gerou 10 capturas isoladas sintéticas para source SHA `46f605b9`; `make docs-verify` passou (245 Markdown/33 assets). Capturas não são evidência visual do Follow Agent nem substituem E2E publicado.
- Limite — teste unitário demonstra preservação da posição de leitura, incluindo painel oculto; não é E2E visual, não prova que um WebSocket real da UI permaneça sem `lease_acquire` ao anexar/digitar/revogar/reconectar, nem valida o app instalado no SHA final. Capability e GO continuam pending/NO_GO.

## AGY — quota recente e limite atual de balance — 2026-11-08

- PASS — `nexus usage --refresh --json` executado pelo binário da árvore corrente, com saída sanitizada; não solicitou geração. Releitura: duas contas autenticadas, snapshots `CACHED/CLI_OUTPUT` com menos de 3 min, escopos verificáveis e correspondentes aos perfis.
- Conta ordinal 1: 0/2 grupos com janela 5h; só semanal (Gemini e Claude/GPT). Conta ordinal 2: 2/2 grupos com 5h; ambos reportaram remaining 100. Identidades e e-mails não foram expostos no registro.
- PASS — `go test ./internal/core/scheduler -run 'TestBalancedSelectionRotatesEligibleProfilesAndPersistsCursor|TestBalancedSelectionSkipsQuotaIneligibleAndExcludedProfiles|TestBalancedAGYSelectionRequiresFreshAttributableEvidenceForEveryKnownGroup' -count=1`: seleção round-robin persistente e hard gate passaram.
- Resultado — há 2 perfis registrados, mas somente 1 elegível; não é possível provar alternância live entre duas contas sem inventar quota. O fail-closed continua necessário. Uma tentativa de chamar o CLI por `nexus agy:<perfil>` retornou usage/exit 2; a evidência válida veio da rota suportada de refresh do Nexus. Nenhum modelo foi executado.
- Estado: AGY balance permanece NO_GO para a aceitação de duas contas; causa imediata é ausência upstream de janela 5h na primeira conta, apesar de autenticação válida.

## A2 — rollback de sessão direta antes do start — 2026-11-08

- E2E atualizado em `web/scripts/e2e-first-run-import.mjs`: abre DirectSessionLauncher, simula criação de Agent e seleção de recurso, injeta falha em `config/apply` e exige DELETE compensatório antes de qualquer `/start`. Ordem observada: `create → select-resource → apply-config → delete`; nenhum PTY é iniciado pelo caminho exercitado.
- PASS — E2E completo no commit de código `7effc914`, inclusive importação first-run, quick-connect, refresh e rollback fixture.
- PASS — `make quality-full` no commit `7effc914`: format, 6 warnings ESLint/0 erros, 131 arquivos/818 testes Web, Go completo, race, build e security; sem advisories govulncheck. `make docs-verify` PASS.
- Limite — API de Agent/recurso foi interceptada no browser; isto verifica sequência de UI/requests, não exclusão real no Core, Wails, login ou provider. A2 continua parcial; seguem necessários perfis reais e cenário integrado sem Agent/PTY órfão.

## Checkpoint A2 — first-run e lifecycle no SHA corrente — 2026-11-08

- PASS — `NEXUS_E2E_ARTIFACTS_DIR=/tmp/nexus-first-run-evidence-0feb33f1 npm --prefix web run test:e2e:first-run-import`: importação inicial, descoberta/quick-connect e refresh em Usage / Accounts passaram no SHA `0feb33f1`. Artefatos sintéticos ficaram em `/tmp`.
- PASS — `npm --prefix web exec -- vitest run src/features/work/directSessionLifecycle.test.ts`: 9/9 testes; setup falho antes do start remove o Agent, enquanto resposta incerta após start preserva a identidade para recuperação.
- PASS — `make quality-full` no SHA `0feb33f1`: format-check, lint (6 warnings preexistentes/0 erros), TypeScript, Stylelint, build, 131 arquivos/818 testes Web, suíte Go completa, Go race e security; `govulncheck` sem vulnerabilidades.
- PASS — `make docs-verify`: 245 Markdown e 33 assets/arquivos obrigatórios.
- Limite — fixture não exercita duas contas/profiles reais nem cancelamento durante uma execução autenticada, não prova ausência de PTY órfão em Wails e não fecha A2. A matriz de 48 capacidades e o GO permanecem pendentes.

## Maestro — contrato canônico advice/verification — 2026-11-08

- PASS — `NEXUS_MAESTRO_CLI_TEST_PATH=/home/desenvolvedor/.local/bin/maestro go test ./internal/nexus -run '^TestMaestroCLIContractInterop$' -count=1` contra Maestro `release/1.1.0@9c9c9eb`: capabilities, advice e verify reais passaram, sem execução de provider/Agent.
- PASS — `maestro capabilities --json` reportou 1.1.0, modos OFF/ASSIST/ORCHESTRATE e contracts advice/verification 1.0.0.
- PASS — `go build -o /tmp/nexus-maestro-smoke ./cmd/nexus`; o binário da árvore release, rodando `maestro status --json` com o CLI atualizado no PATH, reportou `available=true`, version 1.1.0 e os dois contracts 1.0.0.
- Limite — o Nexus preinstalado no perfil global continua antigo e seu status omite contracts. O binário candidato deve ser distribuído/instalado a partir do SHA final; o conjunto de release permanece NO_GO pelas demais pendências.

## P0 A4 — fencing, autorização e isolamento de respostas — 2026-11-08

- PASS — `go test ./internal/control/web -run 'TestRespondAttentionEndpointRejectsStaleAndUnsafeInput|TestNexusCSRFEnforcement' -count=1`.
- Regressões verificam session ausente/revogada e CSRF ausente/inválido para POST; fingerprint/revisão/generation antigos e um guard de runtime/projeto diferente retornam conflito sem consumir claim.
- Evidência relacionada: `TestAttentionRevisionAndOneShotClaimAcrossRegistryInstances` cobre claim atômico; `TestResolveInterventionHTTPDecisionSurvivesServerRestartExactlyOnce` cobre duplicate request idempotente no fluxo Mission.
- Limite: não prova resposta ponta a ponta com provider real nem ACL por projeto; instalação ainda é single-user. A4 e `attention-radar` permanecem parciais/pending.

## `follow-agent` — lease sem consentimento — 2026-11-08

- PASS — `npm --prefix web run test -- --run src/nexus/agentTerminalModel.test.ts`: 7 testes auxiliares Node e 20 Vitest; role CONTROL habilita input e VIEW_ONLY/role ausente não.
- PASS — `make quality-full` na árvore atual: format-check, lint (6 warnings preexistentes/0 erros), typecheck/build, Web 131/818, suíte Go integral + race integral, version-contract e `govulncheck` sem vulnerabilidades.
- PASS — `node scripts/verify-agent-workspace-evidence-map.mjs` (48/96, 85 referências source+test, 10 source-only, 1 unmapped; zero certificados); `node --test scripts/verify-agent-workspace-evidence-map.test.mjs` (4/4); `git diff --check`.
- PASS — diff confirma WebSocket attach em VIEW_ONLY, stdin desabilitado no open/reconnect, remoção de `lease_acquire` do attach e do handler de input; solicitação só permanece no botão explícito.
- Pendente — teste integrado do WebSocket/UI para provar ausência de lease em attach e após tecla e o comportamento de revoke/reconnect. O aceite de pausa/follow explícitos não está coberto nem localizado.
- Catálogo: mudança classificada internamente como correção de consentimento/segurança, não novo recurso anunciável.
- Veredito global e capability `follow-agent`: **NO_GO / pending**.
- PASS — `make docs-verify` após integrar a recaptura sintética do commit `f7120e79`, ancorada em `6960a1f7`: 245 Markdown / 33 assets; não há alterações visuais posteriores no terminal. O gate documental não substitui E2E interativo de lease.

## P0 A1 — auditoria semântica inicial de terminal-studio — 2026-11-08

- PASS — `node scripts/verify-agent-workspace-evidence-map.mjs`: o mapa mantém sincronismo estrutural (48 capacidades/96 critérios, zero aceites certificados).
- Critério 0 — PASS parcial: `terminalViewModel.test.ts` prova que runtime não duplica view; `askAgentModel.test.ts` prova que Agent ativo não pede outro runtime; state/presentation cobrem persistência/migração do layout. Vitest focado PASS 7/7. E2E `NEXUS_E2E_ARTIFACTS_DIR=/tmp/nexus-surface-live-pty-20261108 npm --prefix web run test:e2e:surface` PASS: iniciou um shell supervisionado real pelo Overview, preservou runtime ID, nó da superfície e nó `.xterm` durante a matriz de tabs de produto, e contou exatamente um POST de launch; o E2E também passou axe (zero violations sérias/críticas) e 6 viewports. Limite: não lançou provider IA nem percorreu tabs/split internos de PTY; critério canônico permanece pending até essa evidência.
- Critério 1 — host/QA cobrem lease/handover de dois clientes; slash router verifica Ctrl+C; ring buffer e teste Windows de seta/ConPTY são isolados. Novo teste dirigido `TestSessionHostResizeFromSecondAttachedClientReachesPTY` PASS: request do segundo cliente resulta em `Resize(41,137)` no backend. Falta aceite integrado de concorrência/controle com scrollback após reconnect e execução em runner Windows/ConPTY.
- PASS — `node --test scripts/verify-agent-workspace-evidence-map.test.mjs` (4/4), incluindo referência válida ao Playwright E2E e rejeição de helper `.mjs` arbitrário; `node scripts/verify-agent-workspace-evidence-map.mjs` mantém 48/96 e nenhum aceite certificado.
- PASS — `make docs-verify` (245 Markdown/33 assets), Prettier nos scripts alterados e `make quality-full` no worktree baseado em `c03f9ffa`: Web 131/818, Go completo/race, lint/type/style/build/version/security; 6 warnings ESLint, 0 erros; govulncheck sem advisories.
- PASS — E2E surface repetido após formatação; shell/runtime/superfície/xterm persistiram durante as trocas; um único POST de launch. Não houve provider IA nem teste de split/tab interno de PTY, portanto o critério e a capacidade permanecem pending.
- PASS — `make quality-full` na árvore de código commitada como `c179246c`: Go/Web, race, security, build, lint/type/style/format/version; Web 131/818; ESLint 6 warnings/0 erros; `govulncheck` sem vulnerabilidades.
- PASS — `make docs-verify` (245 Markdown, 33 assets/files).
- O mapa agora registra `assertionAudit: partial` e as lacunas específicas. Mantém os critérios como `coverage: unverified`, capacidades `verification: pending`, estado global **NO_GO**.

## P0 A3 — input terminal não confirma aprovação — 2026-11-08

- RED confirmado — regressão `TestTerminalInputSubmissionRequiresProviderTransitionToClearAttention` falhou antes da correção porque `writeTerminalInput("y")` removia `needs_user` sem resposta observada do provider.
- PASS — regressões `TestTerminalInputSubmissionRequiresProviderTransitionToClearAttention`, `TestAttentionDetectorAGYQuestionnaireWithLongTUIMenu`, `TestAttentionDetectorYNAnswerWaitsForProviderOutput` e `TestNativeAGYQuestionPreemptsPTYHeuristic`.
- PASS — `go test ./internal/control/host ./internal/control/registry ./internal/control/web -count=1`.
- PASS — `go vet ./internal/control/host ./internal/control/registry ./internal/control/web` e `git diff --check`.
- PASS — `make quality-full` no SHA `7c77317f`: format-check, lint/style/typecheck/build Web, 131 arquivos/818 testes Web, contrato de versão, lint/test Go, Go race e security; ESLint 6 warnings/0 erros; govulncheck sem vulnerabilidades.
- PASS — `make docs-verify` após atualizar o handoff e este registro.
- Limite — A3/A4 seguem parciais para sinais estruturados completos, aprovação tipada, retry/autorização e revogação; 48 capacidades continuam pending e estado geral **NO_GO**. Este resultado precede o teste multi-runtime abaixo.

## P0 A3 — perguntas simultâneas isoladas por runtime — 2026-11-08

- PASS — `TestSimultaneousRuntimeQuestionsRemainIndependentAfterAnswer`: duas perguntas idênticas são registradas sob runtime IDs distintos; input sozinho não resolve nenhuma; saída observada no runtime A limpa apenas A e mantém B em `WAITING/needs_user` com fingerprint.
- PASS — `go test ./internal/control/host -run '^TestSimultaneousRuntimeQuestionsRemainIndependentAfterAnswer$' -count=1`.
- PASS — `go vet ./internal/control/host ./internal/control/registry ./internal/control/web`, `make docs-verify` e `make quality-full` no worktree baseado em `82aaaae9`: Web 131/818, Go completo, race, security; ESLint 6 warnings/0 erros, govulncheck sem vulnerabilidades.
- Limite — A3 estruturado integral e A4 seguem abertos; esta evidência não altera as 48 capacidades `pending` nem o **NO_GO**.

## P0 A2 — E2E first-run — 2026-11-08

- PASS — `NEXUS_E2E_ARTIFACTS_DIR=/tmp/nexus-first-run-evidence-59d1936a npm --prefix web run test:e2e:first-run-import` no SHA `59d1936a`: feedback da importação, descoberta/conexão rápida do provider e importação/refresh em Usage / Accounts.
- Limite — o harness usa browser e endpoints fixture; artefatos de screenshot são sintéticos e ficaram em `/tmp`. Não valida CLIs autenticadas, dois perfis reais, integração Wails nativa, nem ausência de runtime/PTY órfão após cancelamento.
- Veredito de release e capability `first-run`/`composer-flow-onboarding`: continuam pendentes; esta evidência cobre somente cenários determinísticos de UI.

## Continuação — mapa rastreável das 48 capacidades — 2026-11-08

- PASS — `node scripts/verify-agent-workspace-evidence-map.mjs`: 48 capacidades/96 critérios sincronizados ao contrato; 88 critérios com referências candidatas a testes e 8 source-only; nenhum aceite certificado.
- PASS — `node --test scripts/verify-agent-workspace-evidence-map.test.mjs`: 3/3; falhas de critério ausente, promoção de aceite, path inseguro/inexistente e classificação contraditória foram rejeitadas.
- PASS — `node scripts/verify-agent-workspace-v1.mjs`: escopo canônico validado; 48/48 continuam pending.
- PASS — `node scripts/verify-feature-catalog.mjs`: 36 mappings do catálogo de produto permanecem válidos e separados do contrato de 48.
- PASS — `make docs-verify`: 245 arquivos Markdown e 33 assets obrigatórios; inclui o mapa estrutural e seus testes de regressão.
- PASS — `make quality-full`: formatação, ESLint (6 warnings/0 erros), Stylelint, TypeScript, Go lint, suíte Go, 131 arquivos/818 testes Web, version-contract, Go race e security; exit 0 no worktree baseado em `fbe72c57`; `govulncheck`: nenhum advisory encontrado.
- Limite: o mapa usa auditoria estática anterior como origem dos paths e valida existência na árvore atual. A relação semântica de cada teste com cada assertion continua sem revisão; certificação e estado geral permanecem **NO_GO**.

## P0 A1 — projection contract and catalogs — 2026-11-08

- PASS — `go test ./internal/control/driver`, including the new all-registered-drivers projection consistency test.
- PASS — `node scripts/verify-agent-workspace-v1.mjs` (48-item scope integrity; certification still pending).
- PASS — `node scripts/verify-feature-catalog.mjs` (36 code/test/doc mappings).
- PASS — `make quality`: full Go suite/lint, 131 Web files/818 tests, format/style/type checks and version-contract; ESLint has 6 warnings/0 errors.
- Scope limitation: these checks establish the projection and catalog structure, not per-capability acceptance. The 48-item source/test/acceptance map and external exact-SHA proof remain open; overall **NO_GO**.

## Gate AGY balance e qualidade integral — 2026-11-08

- Código testado no SHA `c5a31c41` (`fix(quota): require fresh AGY 5h evidence for balance`).
- PASS — regressões `go test ./internal/core/fallback ./internal/core/scheduler ./internal/core/provider/adapters/agy`.
- PASS — `go vet ./internal/core/fallback ./internal/core/scheduler ./internal/core/provider/adapters/agy`.
- PASS — `make quality`: format-check, ESLint sem erros (6 warnings), Stylelint, TypeScript, 131 arquivos/818 testes Web, lint Go 0 issues, suíte Go completa e version-contract.
- PASS — `git diff --check` antes do registro documental.
- PASS — dry-run read-only temporário com perfis e snapshots locais: 2 candidatos, 0 elegíveis, nenhuma seleção; `AI_CLI_STATE_DIR` isolado. `GetUsageSnapshot` usou cache sem refresh; nenhuma geração ou cursor real.
- PASS — probes live atuais usando exclusivamente o comando AGY `--print=/quota` para duas contas: ambos LIVE/CLI_OUTPUT. Uma saída bruta contém só rótulos semanais; a outra contém rótulos 5h e semanais nos dois grupos. Captura sanitizada confirmou que o primeiro CLI não emitiu 5h, portanto o parser não descartou essa janela.
- PASS — após atualizar os snapshots, seleção real dry-run no state dir isolado: 2 candidatos, 1 elegível, selecionado=true. Só a conta com 5h medido em cada grupo entra; a semanal-only é recusada. Nenhuma geração foi iniciada.
- Regressão inicialmente detectou `TestRunWithFallbackStrategyRotatesAfterQuotaFailure` usando quota `UNSUPPORTED` de fixture AGY; a fixture foi corrigida para LIVE/CLI_OUTPUT/fresh/5h e a suíte integral repetida passou.
- Cobertura nova: AGY weekly-only, 5h ausente por grupo, snapshot vencido, proveniência/perfil incompatível, remaining inválido, falha fechada sem capacidade elegível e não regressão de outros providers.
- Dry-run com snapshots reais confirma fail-closed, não homologa duas contas elegíveis nem alternância real. O provider CLI não expõe 5h em uma conta. Status global **NO_GO**: 48/48 capacidades ainda pendentes, alternância live entre duas contas não demonstrada e release/P0s ainda abertos.

## Recheck de qualidade após formatação Go — 2026-11-08

- Primeiro `make quality`: NO_GO em `format-check`; reportou 23 arquivos Go sem o formato de `gofmt -w -s`, inclusive o arquivo Nexus modificado.
- PASS — `gofmt -w -s` nos 24 arquivos reportados e `make format-check` no commit `b5cfe715` (Prettier PASS e `gofmt -l` vazio).
- PENDENTE — reiniciar `make quality` no SHA de registro após este checkpoint; a primeira execução não atingiu lint, suites, build ou security.

## Contratos de advice e verification — 2026-11-08

- PASS — Maestro `release/1.1.0@9c9c9eb`: `npm test` 1.373 total, 1.369 pass, 0 fail, 4 skipped; `npm run validate`; `pwsh scripts/validate-public.ps1` (81 skills públicas, 58 contratos canônicos).
- PASS — novos testes CLI advice/verify + compatibilidade de CLI/Router: 17/17.
- PASS — Nexus local: `go test ./internal/nexus ./internal/control/web`; `go vet ./internal/nexus ./internal/control/web`; teste focado da rota autenticada/CSRF/JSON estrito.
- PASS — teste cruzado Go→CLI Maestro real: negotiates capability versions, obtains a routed canonical skill and receives policy verification verdict. Executado contra checkout local do Maestro antes de `9c9c9eb`; repetir para os SHAs Nexus publicados.
- NO_GO — código Nexus ainda não publicado neste checkpoint; nenhuma chamada a provider foi realizada. Teste não comprova execução real dos checks nem abertura de referências: Maestro aplica policy aos resultados declarados pelo owner Nexus.
- NO_GO — 48/48 capabilities permanecem `verification: pending`; E2E com duas contas AGY/quota real, P0 restantes, UI visual no SHA publicado e certificações de plataforma/distribuição permanecem pendentes.

## Retomada — suíte Maestro e pendências rumo ao GO — 2026-11-08

- PASS — `npm test` no checkout Maestro `/projetos/tools/Orquestrador-Maestro`, branch `release/1.1.0`, terminou: 1.367 testes, 1.363 pass, 0 fail, 4 skipped; 112 arquivos; duração 521.795 ms.
- PASS — `node --test tests/install-profile-state.test.js`: 5/5, após isolar `HOME`, `USERPROFILE` e `CODEX_HOME` à fixture temporária.
- PASS — commit `90b6152` enviado ao remoto `origin/release/1.1.0`; mudança restrita à fixture de teste.
- NO_GO — Nexus `release/v1.0.0@8aaf7b85`: as 48 capacidades oficiais permanecem `verification: pending`; integração ainda precisa `advise --json` e `verify --json` no CLI Maestro e E2E contra os executáveis/instâncias do release.
- NO_GO — balanceamento AGY `:balance`/`:auto` ainda precisa demonstrar seleção alternada e preservação das janelas de quota em duas contas AGY reais; nenhum provider live foi consumido nesta validação.
- NO_GO — faltam executar/revalidar os P0 do plano de ação, E2E visual real no SHA publicado, validação multiplataforma/assinatura/distribuição e demais critérios de release. Não declarar GO com mocks, screenshots sintéticas ou testes em SHA distinto.

## Checkpoint — projeção conservadora de capabilities — 2026-11-06

- PASS — `go test ./internal/control/driver ./internal/control/web`: ambos os pacotes passaram; o pacote `web` levou 62,5 s.
- Regressão coberta: `SUPPORTED` com `tested:false` não vira `true` no contrato booleano legado. O `EffectiveCapabilities` detalhado continua preservando status e evidência.
- Confirmado em runtime: o CLI Maestro instalado (`@iapro/orquestrador-maestro-cli` 1.1.0) rejeita `capabilities --json` e `advise --json`; a forma `skills list --json` também não é aceita. Portanto M9 e integração canônica Maestro permanecem NO_GO; não inferir homologação a partir dos fallbacks de skills locais.
- Matriz `docs/reference/agent-workspace-v1.json`: 48 capacidades, todas `verification: pending`; `docs/reference/features.json` contém apenas 36 itens e precisa de reconciliação com o contrato de 48.
- Sem execução autenticada de providers, aprovação visual do SHA publicado ou validação ponta a ponta de Maestro nesta etapa.

## Checkpoint — contratos parciais Nexus↔Maestro — 2026-11-06

- PASS — `go test ./internal/nexus`: pacote completo passou (71,978 s); inclui rejeição de disponibilidade baseada apenas em `version` e preservação dos contratos capabilities/skills/advice/verify com fixtures.
- PASS — `go test ./internal/control/driver ./internal/control/web` e `go vet ./internal/control/driver ./internal/control/web ./internal/nexus`.
- PASS — no checkout `/projetos/tools/Orquestrador-Maestro`, `node --test tests/legacy-compatibility.test.js`: 7/7. Suíte completa `npm test` ainda em execução neste checkpoint.
- Maestro CLI agora tem `capabilities --json` e `skills list --json`, com metadados canônicos sanitizados (sem caminhos locais). O cliente Nexus exige capabilities explícitas; catálogo local/version string isolados não provam integração.
- Ainda faltam no Maestro CLI `advise --json` e `verify --json`. Até esses comandos existirem e passarem E2E no binário integrado, `GetAdvice`/`Verify` permanecem degradados e M9 não está homologado.
- `docs/reference/features.json` (36 features do produto) e `agent-workspace-v1.json` (48 capacidades de workspace) têm escopos distintos; não comparar suas contagens como divergência.
- NO_GO: 48/48 ainda `verification: pending`; nenhuma validação real multi-cliente/provider ou SHA publicado ocorreu aqui.

## Checkpoint de continuidade — autodiscovery e Product Discovery — 2026-11-06

- PASS — `npm --prefix web run quality:full`: 131 suites de arquivo/818 testes Vitest; check de estilos, Prettier, ESLint sem erros (6 avisos preexistentes), Stylelint, TypeScript e build.
- PASS — `NEXUS_E2E_ARTIFACTS_DIR=/tmp/nexus-host-session-e2e npm --prefix web run test:e2e:first-run-import`: importação no primeiro uso, autodiscovery em Recursos/Uso, conexão rápida única e refresh; verificado também viewport 390 px sem overflow horizontal. Capturas fixture em `/tmp/nexus-host-session-e2e/`.
- PASS — `go test ./internal/profile ./internal/core/provider/adapters/... ./internal/core/provider/spec ./internal/control/driver ./internal/control/web ./internal/app` e `go vet` nos pacotes alterados.
- PASS — `GOOS=windows GOARCH=amd64 go test -c -o /tmp/nexus-terminal-windows.test.exe ./internal/control/terminal` (cross-compile; não equivale a execução nativa Windows).
- PASS — Prettier e `git diff --check` após corrigir a linha em branco final de WORKLOG.
- FAIL preexistente e alheio a este diff — `make format-check` aponta 23 arquivos Go fora do escopo. O formatter dos arquivos Go alterados passou.
- Não certifica conexão com provider real, screenshot no SHA publicado, CI same-SHA ou homologação de release.

## Verificação — roteamento de provider no Lead interativo — 2026-11-04

- Base sincronizada com `origin/release/v1.0.0` em `d66426af` antes da validação.
- PASS — `go test -tags=gtk3 ./internal/app -count=1` e o teste isolado `TestControlPlaneCLICommands`.
- PASS — `internal/nexus` e `internal/control/web` durante `make test-go`; nessa execução paralela, `internal/app` teve uma falha em `TestControlPlaneCLICommands`. O teste e todo o pacote `internal/app` passaram ao serem repetidos isoladamente. Portanto, a execução agregada não foi considerada integralmente verde.
- PASS — `make format-check` depois da sincronização; `go vet` nos pacotes alterados e `make security` passaram na validação prévia desta correção.
- A instalação local anterior foi concluída e teve health API OK; ela precede a sincronização com `d66426af` e não é evidência de um binário construído a partir da base atualizada.

## Continuidade atual — beta.11 sincronizado e instalado — 2026-10-27

- Branch `release/v1.0.0` em `b416bb90` (= `origin/release/v1.0.0`); commits locais `5e3eff4e` (feature auth/usage/HUD), `11f3d771` (teclado Codex/PTY) e `d61b0dcc` (gates/upstream), seguidos do commit de docs.
- PASS — `GOTOOLCHAIN=go1.25.14 make quality` (exit 0): gofmt/Prettier, ESLint, Stylelint, typecheck, golangci-lint (0 issues), Go tests, Vitest 114 suítes/710 testes e version-contract.
- PASS — falhas upstream reproduzidas em worktree limpo (`/tmp/nexus-origin-verify`, `b416bb90`) e corrigidas; testes focados de `internal/nexus` e do driver passam.
- PASS — build e instalação local macOS amd64: CLI `1.0.0-beta.11`/`580a99cf`, Desktop/HUD com o mesmo build; backup em `Applications-backup-20261027-0937`.
- PASS — runtime instalado: Desktop PID 58863 + HUD vinculado PID 58868, HTTP 200 em `127.0.0.1:57271`, UI exibe `Nexus v1.0.0-beta.11`.
- PASS — push fast-forward `b416bb90..e58b0d60` para `origin/release/v1.0.0`; helper de credencial do GitHub corrigido para `/usr/local/bin/gh` (backup `~/.gitconfig.bak-20261027`).
- BLOCKED — Developer ID/notarização, certificação arm64 e `make docs-verify` com árvore não commitada.
- SHA-256: CLI `e9d8e998f676f77353a88e3f6f4ae740f254daecb5923c9fff20f8c2b36e4a19`, Desktop `7a9f7744f0ac6d82ec41f1a8b4157bcf3e1d412e558e644c57e27081f060607f`, HUD `2f96da581971ba7d795c377f8fe0b061dd251116b1b338500cef6fe3f91888b2`.

## Continuidade atual — versão 1.0.0-beta.11 e reconciliação upstream — 2026-10-26

- Branch `release/v1.0.0`; HEAD origin `9d8d30afcefb7ec667bc4a0d3c1d1da15faf41b0`. Reconciliação dos 15 commits remotos concluída e validada.
- Versão: `1.0.0-beta.11` sincronizada em `VERSION` e `web/package.json`. Contrato verificado por `scripts/verify-version-contract.go`.
- Validações executadas com sucesso:
  - `scripts/verify-nex-visual.mjs`: PASS
  - `make version-check`: PASS
  - `make format-check`: PASS
  - `npm --prefix web run check:styles`: PASS
  - `npm --prefix web run lint:styles`: PASS
  - `npm --prefix web run lint`: PASS
  - `npm --prefix web run typecheck`: PASS
  - `npm --prefix web run test`: 110 arquivos, 684 testes PASS
  - `npm --prefix web run build`: PASS
  - `make vet`: PASS (0 warnings)
  - `go test -tags="gtk3" ./internal/...`: PASS
  - `make security`: PASS (`govulncheck` sem vulnerabilidades)
- Binários compilados: CLI `nexus`, Desktop `cmd/nexus-desktop/build/bin/nexus-desktop`, HUD `cmd/nexus-hud/build/bin/nexus-hud`.

## Continuidade atual — mascote NEX único e homologação Linux — 2026-10-26

- Branch `release/v1.0.0`; HEAD local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`. O overlay atualmente compilado/instalado tem fingerprint `101e6e62b8d4b9903cf4d40309caeea54c809183e5dba017d9e6a8770302669c` (1.430 fontes; manifesto `DEV/validation/linux-100-2026-10-25/p5-current-recheck-2026-10-26-final/logs/source-provenance-preview-copy-fix-2026-10-26.txt`). Worktree compartilhada modificada, sem SHA Git congelado; não fazer commit/push automático.
- Contrato do produto: um único mascote NEX (`NexusHud → GuardianMascot → NexPixelSprite`). Barra, Mascote e Bandeja são apresentações do mesmo HUD. Companion 2D/PR #55 não faz parte do escopo; `companionModel.ts`/teste estão removidos. Preferências antigas relacionadas a `companionMotion` são somente compatibilidade/migração.
- Corrigi a prévia Composer/Flow que repetia o motivo de ausência de contas e mostrava o orçamento local em inglês. PASS: 20/20 testes focados, E2Es Composer completo e vago, e `quality:full` com 110 arquivos/681 testes/build. Sem contas elegíveis, preview segue bloqueado e não cria Mission/Agent. Chromium fixture não certifica a janela Wails nem provider externo.
- CLI/Desktop/HUD foram recompilados e instalados após backup. Hashes build/instalação coincidem: CLI `76c347d5a12697215c150aa87f6e2e52cf11e199af862c4fa16ca4e3ddc87fbe`, Desktop `4c68324423fce7e591c8e532092964375cccde2b0ccb725ee5066a65f830c6e2`, HUD `9a143bef1d9be86542dfb92da7248cadb9a3db88c18f508f38c30f78ef83e55a`. Unidade ativa; Core HTTP 200; versão reportada `1.0.0-beta.10`. Logs em `DEV/validation/linux-100-2026-10-25/p5-current-recheck-2026-10-26-final/logs/`.
- Estado atual: **NO_GO_LINUX — 169 PASS / 1 FAIL / 21 BLOCKED / 0 NOT_RUN (191)**. Permanecem pendentes release estável/assinatura e SHA imutável, handoff/continuidade com provedores além do smoke direto Codex, preview P5 na janela Wails, alpha/foco/múltiplos monitores e GPU/compositor Wayland.

## Verificações desta retomada — 2026-10-26

- PASS — `bun run quality:full`: 110 arquivos/681 testes, typecheck, lint, Stylelint, formatação, verificação de estilos e build de produção. Log: `DEV/validation/linux-100-2026-10-25/p5-current-recheck-2026-10-26-final/logs/web-quality-full-2026-10-26.txt`.
- PASS — regressão focada da cópia de preview: 20/20; E2E Composer completo e vago passaram em Chromium com fixtures, sem Mission/Agent quando não há provider. Relatório e capturas: `DEV/validation/linux-100-2026-10-25/P5_CURRENT_BROWSER_RECHECK.md`.
- PASS — build/instalação CLI, Desktop e HUD Linux AMD64; ELF x86-64, `ldd` sem ausências, hashes coincidentes; unidade ativa, Desktop/HUD em execução e Core HTTP 200. Evidência: `p5-current-recheck-2026-10-26-final/logs/install-latest-overlay-health-2026-10-26.txt`.
- PASS — GoReleaser v2.18.0 gerou tar.gz/DEB no fingerprint atual; checksums, metadata AMD64 e ciclo instalar/executar/remover em raiz dpkg isolada passaram. Snapshot não publicado/assinado. Logs em `p5-current-recheck-2026-10-26-final/logs/goreleaser-current-overlay-package-validation-clean-2026-10-26.txt`.
- PASS — mascote NEX único continua no caminho ativo; Companion 2D não foi integrado. Seis suítes HUD/mascote (35/35), E2E HUD e checagem da arte oficial passaram; screenshot Wails/XWayland mostra um NEX.
- Reteste do checkout atual: cinco suítes/33 testes, `bun run art:nex:check` e `bun run test:e2e:hud` PASS; evidência com os hashes das fontes em `DEV/validation/linux-100-2026-10-25/logs/mascot-current-source-recheck-2026-10-26.txt`.
- PASS — importação de sessão Gemini no perfil real do Nexus; repetição idempotente, perfil único, arquivo igual à origem e permissões `0600`. Claude não tinha credenciais tokenizadas (`NO_SESSION`). Recheck e estado sanitizados: `logs/host-session-import-real-profile-idempotency-2026-10-26.txt` e `logs/host-session-import-live-profile-state-2026-10-26.txt`. A sessão Gemini ainda requer refresh; nenhum modelo foi chamado.
- BLOCKED — fluxo Composer nativo Wails/provider autenticado real, alpha/GPU e interação completa no compositor Wayland, release estável/assinada e proveniência Git imutável.
- Resultado geral segue `NO_GO_LINUX`: 169 PASS / 1 FAIL / 21 BLOCKED / 0 NOT_RUN (191).
- Recheck mascote: cinco suítes Vitest, 33/33; `bun run art:nex:check`; `bun run test:e2e:hud` — todos PASS. Um NEX no caminho ativo; sem renderer/modo Companion 2D. O smoke direto real do Codex também passou em read-only/efêmero; P5 Wails/handoff ainda bloqueados.
- Wails/Xvfb no binário corrente: PASS, uma janela de 224×158, um NEX, clique abriu controles; screenshot nova preservada. A saída RGB não valida transparência nem compositor Wayland.

## Revalidação do mascote NEX único — 2026-10-26

- PASS: seis suítes Vitest HUD, 35/35 testes, `bun run test:e2e:hud` e `bun run art:nex:check` (`DEV/validation/linux-100-2026-10-25/logs/mascot-one-character-recheck-2026-10-26.txt`).
- PASS visual parcial: screenshot Wails/XWayland 224×158 mostra uma arte NEX e clique abre controles. Xvfb não valida alpha ou interação completa no compositor Wayland.
- Resultado do escopo: uma única personagem; não existe modo/renderer Companion 2D ativo. As referências `companionMotion` e chave antiga de adiamento apenas preservam preferências/dados. Sem alteração de produto nesta rechecagem. Homologação geral permanece `NO_GO_LINUX` por bloqueios independentes.

## Continuidade — DIRECT atômico até WorkPlan/MissionRunner e mascote NEX único — 2026-10-26

- HEAD/base local e remoto `release/v1.0.0@7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay fonte `ab5629f56e014719c0ce89c88b16b986f5bb0da8c310baac9fa079370140da5c` (1.428 arquivos; manifesto `DEV/validation/linux-100-2026-10-25/logs/source-provenance-p5-direct-atomic-mission-2026-10-26.txt`). Worktree compartilhada permanece modificada; sem commit/push.
- O produto mantém um único NEX. `companionModel`/teste e a preferência antiga de movimento como gravação canônica estão removidos; só existe o caminho `NexusHud → GuardianMascot → NexPixelSprite`. Barra/Mascote/Bandeja são apresentações do mesmo HUD. Não existe modo/renderer Companion 2D.
- PASS: cinco suítes Vitest focadas (30/30), `bun run art:nex:check`, e smoke nativo Wails prévio no mesmo overlay fonte de frontend, Xvfb 224×158, um NEX. Evidência: `DEV/validation/linux-100-2026-10-25/MASCOT_VALIDATION.md` e screenshot `screenshots/native-hud-workspace-fix-2026-10-26/hud-mascot.png`. Xvfb não comprova alpha/Wayland.
- PASS P5-009: pedido DIRECT explicitamente promovido → WorkPlan de uma etapa → admissão → MissionRunner `COMPLETED_VERIFIED`; uma execução de fixture, `go test ./...` em worktree temporária e duas entradas de evidência durável (pacote/global). Repetição `-race -count=3`, `go vet ./internal/nexus` e suíte completa `go test -count=1 ./internal/nexus` passaram. Isso não é handoff de provider real nem E2E Browser/Wails; P5 continua parcial.
- Matriz agora: **NO_GO_LINUX — 145 PASS / 1 FAIL / 18 BLOCKED / 4 NOT_RUN (168)**. Motivos pendentes incluem release estável/proveniência congelada, Wayland alpha/GPU, handoff externo autenticado, updater oficial e soak/inspeção final.
- Relatório: `DEV/validation/linux-100-2026-10-25/LINUX_HOMOLOGATION_REPORT.md`.

## Verificação atual — FIX-032 workspace idle — 2026-10-26

- Base local/remota release/v1.0.0: 7a04f1b4cf5950b97b4ea1e156dda31ac513823b; overlay fonte: eb038f52b8555c362a9129a3680746e0769ba4cbe733450b5c7a3b34a3ecbe05 (1.428 arquivos; manifesto DEV/validation/linux-100-2026-10-25/logs/source-provenance-workspace-idle-fix-2026-10-26.txt).
- Causa de CPU alta reproduzida: deduplicação recriava identidade da árvore em operação no-op e fazia o efeito de garantir superfícies repetir. Corrigido em web/src/workspace/model.ts.
- PASS: regressões workspace/Overview 22/22; bun run quality 109 arquivos/678 testes, typecheck, ESLint, Stylelint, allowlist, Prettier e build; make build CLI/Desktop/HUD Linux AMD64; ldd Desktop/HUD sem bibliotecas ausentes.
- Wails produção: janela Overview abriu em Xvfb 1280×800; WebKit principal 0,5% de um núcleo/12 s, RSS 456436→454408 kB. Inspector debug separado: 0 title writes, 1 timer inicial, 0 mutações DOM/6 s. Screenshot e logs no relatório.
- Limite: Xvfb/software, sem A/B controlado contra Wayland/GNOME; GPU, alpha e compositor real não homologados; NR-010 BLOCKED. NO_GO_LINUX permanece: 144 PASS / 1 FAIL / 18 BLOCKED / 4 NOT_RUN.
- Um único NEX continua sendo o mascote do produto; nenhum modo/personagem Companion 2D separado.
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

## Verificação atual — 2026-10-26 — mascote único e Desktop Wails

- HEAD local/remoto `release/v1.0.0`: `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay `751cfc1a160c38d950ac5b9807e1febb9746d03981c861c722e5bd965e1ef012` (1.428/1.428 entradas do manifesto conferidas). Worktree modificada.
- Produto contém um NEX e nenhuma apresentação Companion 2D separada. Desktop/HUD Wails AMD64 correntes passaram smokes Xvfb; Desktop/Core HTTP 200, Uso/Contas exibiu resultado de importação com HOME isolado; HUD mostrou um NEX e abriu controles. RGB/Xvfb não confirma alpha/Wayland.
- **PASS:** `quality:full` (109 arquivos/675 testes/build), E2E HUD/Mission Attention, Bun 1.3.9 frozen install e auditoria Bun sem advisories em `web`/`docs-site`. OSV permanece BLOCKED por reset da API.
- **NO_GO_LINUX — 139 PASS / 1 FAIL / 18 BLOCKED / 4 NOT_RUN (162)**. REL-001 continua FAIL; alpha Wayland, providers reais, idle acelerado, updater oficial e proveniência congelada não estão aprovados. Soak P9 segue ativo.

## Verificação anterior — FIX-028 e recursos — 2026-10-26

- HEAD/remoto `release/v1.0.0`: `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay de fontes `391c5718b3f2cd494fb4fa0e6a9fae6f03a618c002155258a59b7e7e83f27459` (1.428 arquivos; `validation/linux-100-2026-10-25/logs/source-provenance-update-indicator-2026-10-26.txt`); worktree modificada.
- PASS: `bun run quality:full` (109 arquivos/675 testes/build); regressão do indicador (6/6); build Wails `gtk3,production` isolado; janela nativa Wails/Core sob Xvfb e health HTTP 200.
- Wails Xvfb: 107,8% CPU WebKit principal/20 s após remover animação contínua; baseline pré-fix 196,1%, delta direcional (três processos WebKit vs. um). Screenshot em `validation/linux-100-2026-10-25/screenshots/native-idle-xvfb-fixed-update-indicator-2026-10-26/usage-accounts-idle.png`. Sem aprovação de GPU/Wayland; NR-010 continua BLOCKED.
- Mascote: NEX único, sem modo/renderer Companion 2D; evidência e regressões vigentes em `validation/linux-100-2026-10-25/MASCOT_VALIDATION.md`.
- GitHub read-only: cinco previews e nenhuma release estável v1.0.0; #57/#58 Draft, #59/#61 conflitantes, #64 em main sem checks. REL-001 permanece FAIL. Evidência em `validation/linux-100-2026-10-25/PULL_REQUEST_RECONCILIATION_CURRENT.md` e `validation/linux-100-2026-10-25/logs/current-gh-release-and-pr-recheck-2026-10-26.txt`.
- Gate agregado: **NO_GO_LINUX — 137 PASS / 1 FAIL / 20 BLOCKED / 4 NOT_RUN (162)**. Soak P9 segue ativo; não commit/push.

## 2026-10-25 — recheck final do mascote único e homologação Linux (UTC 26/10)

- Branch/HEAD remoto/local: `release/v1.0.0@7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay de produto `9a66687715414fc8b42d612fd2b4a531370c7f8c4fbfa86338a81ba9728ddcd1` (1.428 arquivos). Manifesto conferido: 1.428/1.428 arquivos sem diferença.
- Direção confirmada: um único NEX; nenhum modo ou renderer Companion 2D. 32/32 testes focados e `bun run art:nex:check` passaram.
- `bun run quality:full` (109 arquivos/674 testes/build) e E2E de primeiro acesso/importação passaram no overlay atual. Wails Desktop/Core/HUD instalados foram exercitados sob Xvfb; clique em Uso/Contas mostrou a resposta esperada e a captura mostra somente um NEX. HOME vazio isolado; nenhuma sessão do perfil normal foi lida ou copiada.
- Binários instalados conferidos por SHA-256; unidade Desktop/HUD do usuário ativa e `/api/v1/health` respondeu HTTP 200 (`1.0.0-beta.10`).
- Matriz Markdown reconciliada com o JSON: 162 casos = 137 PASS, 1 FAIL, 20 BLOCKED, 4 NOT_RUN. **NO_GO_LINUX** permanece: Wayland/alpha do host, provider real, updater assinado/rollback e commit congelado seguem pendentes. A CPU alta do WebKit foi reproduzida em repouso aparente na sessão normal e sob Xvfb sem credenciais; profiling por `strace`/`perf` não é permitido pelo kernel, portanto a causa segue sem identificação. Soak P9 de 8 h está em andamento.
- Evidências: `validation/linux-100-2026-10-25/{LINUX_HOMOLOGATION_REPORT.md,TEST_MATRIX.md,LINUX_HOMOLOGATION_SUMMARY.json,MASCOT_VALIDATION.md,PROVIDER_SESSION_IMPORT_VALIDATION.md}`.

## 2026-10-25 — recheck do mascote único e gates P1 Linux

- Base local/remota `release/v1.0.0@7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; fingerprint corrente `f033fa678c1fdeb99373d2456347ac152638ef13f699e607ff5b9bdd12113f2b` (1.426 fontes; manifesto `validation/linux-100-2026-10-25/logs/source-provenance-current-single-mascot-2026-10-25.txt`). Worktree suja, sem SHA imutável.
- Um único NEX foi confirmado no HUD Wails instalado em XWayland, 224×158; screenshot `screenshots/current-single-mascot-installed-hud-xwayland.png` SHA-256 `df2698bd013a9c32bfe81d69d46e3c812bbb89cf82de0108371a9a39035762ed`. PR #55/Companion 2D está fechada e fora do objetivo. Novas preferências gravam `mascotMotion`; leitura legada continua.
- **PASS:** regressões do mascote 30/30, arte oficial, E2E HUD Chromium, `quality:full` (108 arquivos/674 testes/build), build/instalação CLI/Desktop/HUD AMD64 e health HTTP 200. Recheck sob `-race` também passou nos casos de replay/replan e HTTP de intervenções (`validation/linux-100-2026-10-25/logs/p1-code-review-findings-recheck-2026-10-25.txt`).
- Soak P9 de 8 h permanece em execução. Resultado **NO_GO_LINUX**: 132 PASS / 1 FAIL / 16 BLOCKED / 5 NOT_RUN (154). Alpha Wayland, provider/atenção real, assinatura/update oficial e proveniência imutável seguem abertos. Veja `validation/linux-100-2026-10-25/TEST_MATRIX.md`.

## 2026-10-25 — P2 nativo e mascote NEX único

- Overlay de produto: `2c23ebb0c7726a200acbde9326c23ad6023d8fad0238c2adfef993677203f2fa`, sobre branch/remoto `release/v1.0.0@7a04f1b4cf5950b97b4ea1e156dda31ac513823b`.
- PASS nativo XWayland: uma sessão Wails exibiu A/D/E, manteve os estados enquanto B/C estavam ativos, refletiu A/B/C/D/E após atualização isolada do SQLite e refez a projeção depois do restart do Core sem F5. Nenhum provedor/runner foi chamado nesse teste; ACL multiusuário não é suportada nem validada.
- Logs e checksums: `validation/linux-100-2026-10-25/logs/p2-native-live-attention-current-overlay-2026-10-25.txt` e `p2-native-live-attention-screenshots-2026-10-25.sha256`; screenshots em `screenshots/p2-native-live-attention-2026-10-25/`.
- Mascote: um único NEX, sem Companion 2D separado; testes/art check/E2E e captura nativa estão em `MASCOT_VALIDATION.md`. `node scripts/verify-nex-visual.mjs` passou estruturalmente; `make docs-verify` terminou exit 2 porque o manifesto visual não certifica a árvore HUD/NEX não commitada (`validation/linux-100-2026-10-25/logs/docs-verify-current-overlay-2026-10-25.log`).
- O veredito geral continua `NO_GO_LINUX` (126 PASS / 1 FAIL / 16 BLOCKED / 5 NOT_RUN).

## 2026-10-25 — P5 falha pré-dispatch e continuidade após restart

- Overlay exato: `2c23ebb0c7726a200acbde9326c23ad6023d8fad0238c2adfef993677203f2fa`; manifesto `validation/linux-100-2026-10-25/logs/source-provenance-p5-predispatch-continuity-2026-10-25.txt`; HEAD local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`.
- Mascote único: 29/29 testes HUD, verificação SVG e E2E HUD Chromium passaram; o Wails do overlay exato abriu em XWayland (224×158) e três capturas (5/15/30 s) mostram um NEX. Evidências: `validation/linux-100-2026-10-25/MASCOT_VALIDATION.md` e `HUD_VALIDATION.md`. Alpha Wayland e evento de agente real permanecem pendentes.
- Integridade final: 1.425/1.425 registros de fonte do manifesto coincidem com fingerprint `2c23ebb0…`; matriz Markdown e JSON reconciliam 148 IDs (126 PASS, 1 FAIL, 16 BLOCKED, 5 NOT_RUN); JSON parse e `git diff --check` passaram.
- **PASS:** setup local sem perfil retorna como não enviado e não chama launcher; falha do launcher permanece ambígua após uma chamada.
- **PASS:** Composer OAuth multiárea injeta falha antes de dispatch, reabre SQLite e recria o MissionRunner; snapshot da revisão aprovada permanece igual, ≥4 pacotes completam e dispatches bem-sucedidos não se repetem.
- **PASS:** testes focados, race x3, `go test -count=1 -timeout=4m ./internal/nexus/...`, `go vet ./internal/nexus/...`.
- Fixture determinística, sem credenciais/requests reais. P5 permanece parcial por handoff real, cenários oficiais restantes e fluxo Wails. O updater tem PASS com fixtures HTTP locais/chaves sintéticas; release estável assinada permanece bloqueada. **NO_GO_LINUX** (126 PASS / 1 FAIL / 16 BLOCKED / 5 NOT_RUN, 148 casos).

## 2026-10-25 — Recheck do mascote NEX único no overlay corrente

- Overlay `0c522c885e700dc52d6d03a0feb313bc7d5e420915ca0188fe6c554b49fe9841`, 1.424 fontes; testes focados HUD: 5 suítes/29 testes **PASS**.
- `bun run --cwd web art:nex:check`: **PASS**. `NEXUS_E2E_ARTIFACTS_DIR=../DEV/validation/linux-100-2026-10-25/screenshots/mascot-single-renderer-current-overlay-0c522c88 bun run test:e2e:hud`: **PASS** com fixture Chromium; capturas e hashes registrados. Não é evidência Wails nativa.
- `companionModel` separado não existe; o renderer ativo apresenta um NEX. Alpha e atenção gerada por agente real seguem BLOCKED.

## 2026-10-25 — P5 feature OAuth multiárea até MissionRunner

- Overlay: `0c522c885e700dc52d6d03a0feb313bc7d5e420915ca0188fe6c554b49fe9841`; manifesto `validation/linux-100-2026-10-25/logs/source-provenance-p5-large-feature-mission-fixture-2026-10-25.txt`; base local/remota `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`.
- **PASS:** prompt OAuth multiárea em fixture, edição semântica rejeita token antigo sem run e preview atualizado conclui ≥4 pacotes no MissionRunner; suíte `go test -count=1 -timeout=4m ./internal/nexus/...`, `go vet ./internal/nexus/...` e foco com `-race -count=3` passaram.
- Um primeiro race encontrou contador inseguro somente no executor fake do teste; mutex aplicado ao fixture, log original preservado, retry e três repetições race passaram. Não foi alteração runtime.
- E2E Chromium Flow/revisão 2 vem do overlay anterior `ee6a9dd…`; não é homologação Wails nem execução real de provider. P5 parcial e resultado global **NO_GO_LINUX**: 124 PASS / 1 FAIL / 16 BLOCKED / 5 NOT_RUN.

## 2026-10-25 — P5 edição semântica e aprovação stale-safe

- Overlay histórico `ee6a9dd866ae4a938d66d958fe08d3711088f41233358f2c13feee1df015d590`, 1.424 fontes; HEAD local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`.
- **PASS** — Chromium E2E `bun run test:e2e:composer-spine`: Flow editou Goal, persistiu revisão 2, recalculou preview/token, não criou run/Agent sem provider. Capturas em `validation/linux-100-2026-10-25/screenshots/p5-semantic-revision-e2e-2026-10-25/`.
- O E2E Chromium não é teste Wails nativo; provider real e UI nativa permanecem parciais.

## 2026-10-25 — P1 Skills com CLI fixture

- **PASS:** `go test ./internal/nexus -run '^TestSelectedSkillsReachAnIsolatedProviderSession$' -count=5`; 2 subcasos por repetição.
- **PASS:** mesmo teste com `-race -count=3`; cleanup do Agent/runtime confirmado como `STOPPED` e nenhuma credencial no perfil isolado.
- **PASS:** `go test -count=1 -timeout=20m ./internal/nexus` e `go vet ./internal/nexus`.
- CLI falso por `PATH`, sem chamadas externas; comandos e limitação externa em `validation/linux-100-2026-10-25/SKILL_SESSION_VALIDATION.md`. `BLK-008` continua BLOCKED até sessão com provedor real.
- Fingerprint testado: `d773e38c495781f52cdb3fa208c6a80bd1aae88d5e14bfabee56ac486407e0e1`; NO_GO_LINUX continua.

## 2026-10-25 — Reconfirmação do mascote NEX único

- **PASS** — 29 testes em cinco suítes do HUD; o seletor não contém opção Companion 2D e o renderer produz exatamente uma arte NEX. Log: `validation/linux-100-2026-10-25/logs/mascot-user-direction-recheck-2026-10-25.log`.
- **PASS** — `bun run art:nex:check` e `bun run test:e2e:hud` (Chromium/fixtures; não substitui validação nativa). Logs correspondentes em `validation/linux-100-2026-10-25/logs/mascot-art-check-recheck-2026-10-25.log` e `mascot-hud-e2e-user-direction-2026-10-25.log`.
- **PASS visual nativo previamente coletado** — capturas Wails mostram uma única arte, balão ligado ao mesmo NEX e preferências do HUD. Alpha/transparência e sinal de agente real seguem pendentes.
- Não havia modo ou renderer 2D no checkout; nenhuma remoção de produto foi necessária. Resultado amplo da homologação: `NO_GO_LINUX`, 120 PASS / 1 FAIL / 16 BLOCKED / 5 NOT_RUN.

## 2026-10-25 — P2 A/B/C/D/E com recuperação durável

- Identidade: branch `release/v1.0.0`, HEAD/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`, overlay de fontes `30223d700c7d7395705571ad72d2ea30055d191e181b03cb114a922395aef18b` (1.422 arquivos), árvore dirty.
- **PASS** — `go test -count=10 ./internal/control/web -run '^TestAttentionHTTP(MultiMissionQuotaRecoverySurvivesRestart|ProjectionSurvivesRestartWithProjectIsolation)$'`.
- **PASS** — `go test -race -count=5 ./internal/control/web -run '^TestAttentionHTTPMultiMissionQuotaRecoverySurvivesRestart$'`.
- **PASS** — `go test -count=1 ./internal/control/web` e `go vet ./internal/control/web`.
- O E2E HTTP/SQLite fixture mostra A/D/E antes do restart, omite B durante EXECUTING e C enquanto REMEDIATING por quota, e recupera B/C uma vez como COMPLETED_VERIFIED. B contou 1 alocação/execução; C contou 2. Isso não valida a UI Wails conectada com as cinco missões, nem ACL multiusuário.
- Logs: `validation/linux-100-2026-10-25/logs/p2-multi-mission-http-restart-e2e-2026-10-25.txt`, `p2-multi-mission-http-restart-race-2026-10-25.txt`, `go-test-web-p2-multi-mission-2026-10-25.txt`, `go-vet-web-p2-multi-mission-2026-10-25.txt`; manifesto: `validation/linux-100-2026-10-25/logs/source-provenance-p2-multimission-2026-10-25.txt`.
- Resultado atualizado: **NO_GO_LINUX — 117 PASS / 1 FAIL / 16 BLOCKED / 5 NOT_RUN (135)**.
- No overlay atual, `go test -count=1 -timeout=20m ./...`, `go vet ./...` e `go test -race -count=1 -timeout=30m ./...` passaram; 83 linhas de resultado de pacote, sem falhas/race. Logs em `validation/linux-100-2026-10-25/logs/current-go-*.txt`.
- `bun run quality:full` passou em 108 arquivos/673 testes e gerou build de produção. E2E HUD passou com capturas versionadas de desktop, atenção, expandido e mobile; checksum e logs em `validation/linux-100-2026-10-25/`.
- O reteste nativo P2-UI-MISSION-001 passou com screenshot fixture de cinco missões antes/depois do restart na mesma janela Wails. O caso não valida transições live de provedores na UI nem ACL multiusuário; detalhes e hashes em `validation/linux-100-2026-10-25/MISSION_ATTENTION_VALIDATION.md`.

## 2026-10-25 — follow-up do mascote NEX único

- **PASS** — `bun run art:nex:check` validou o SVG oficial da arte NEX; log `validation/linux-100-2026-10-25/logs/current-nex-art-check-2026-10-25.txt`.

- Base Git local/remota `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay local modificado, sem commit ou fingerprint integral novo.
- **PASS** — `bun run --cwd web quality`: 108 arquivos e 673 testes; inclui format, lint, Stylelint, verificação de styles e typecheck. Log: `validation/linux-100-2026-10-25/logs/mascot-single-model-refactor-quality.log`.
- **PASS** — build Web e `bun run --cwd web test:e2e:hud`; o E2E exercitou atenção, abrir/adiar e recarga. Logs e capturas: `validation/linux-100-2026-10-25/logs/mascot-single-model-refactor-e2e.log` e `screenshots/mascot-single-model-refactor/`.
- **PASS** — CLI, Desktop Wails e HUD Wails Linux AMD64 recompilados/instalados; Desktop iniciou via XWayland, health HTTP retornou `ok`, `ldd` não encontrou dependências ausentes. Hashes: `validation/linux-100-2026-10-25/logs/local-install-mascot-refactor.sha256`.
- **PASS** — 34 testes focados, incluindo preferência `companionMotion` e chave antiga de adiamento, um único NEX e ausência de opção 2D.
- O frontend agora usa `mascotModel`/`hud.mascot`, preservando dados legados; `NO_GO_LINUX` continua pelos gates P2/P7 live/P8/P9.

## 2026-10-25 — Campaign P7 handoff, PTY, and full race

- HEAD local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay `bb575423508a0c773580804a476b0888ff2449135045a74f80aa6efaffedc6e1` (1,421 source files, manifest `logs/source-provenance-p6-agent-fallback-2026-10-25.txt`). Worktree is modified and not frozen.
- **PASS** — `go test -race -count=1 ./...`, exit 0; 82 package result lines. Slow packages: `internal/nexus` 261.558 s, store 79.035 s, capacitymonitor 25.074 s. Log `logs/go-race-p7-full-repository.log`.
- **PASS** — focused process-level PTY attach/detach/writer lease, launcher/registry stale ownership and replacement, handoff predicate, and runner recovery race tests; see `P7_HANDOFF_PTY_VALIDATION.md`.
- **PASS** — live AGY safe response from one authenticated profile; expected HTTP 429 from an authenticated exhausted profile. Raw provider output and identity were suppressed.
- **BLOCKED** — live same-provider handoff and cross-provider checkpoint continuation. Existing Codex runtimes were preserved; OpenCode did not provide a final response within 90 s. `NATIVE_RESUME_UNVERIFIED` remains.
- One NEX mascot remains the product contract; no Companion 2D mode. Counts: 97 PASS / 1 FAIL / 15 BLOCKED / 5 NOT_RUN (118), `NO_GO_LINUX`. P2/P7 live/P8/P9 remain open.

## 2026-10-25 — Campaign P6 Agent fallback

- Commit local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; product overlay `bb575423508a0c773580804a476b0888ff2449135045a74f80aa6efaffedc6e1` (1,421 source files; `logs/source-provenance-p6-agent-fallback-2026-10-25.txt`). Worktree is modified and not frozen.
- **PASS** — `go test ./internal/nexus/... ./internal/control/... -count=1`; log `logs/go-test-p6-agent-fallback.log`.
- **PASS** — focused race regressions repeated 5x; log `logs/go-race-p6-agent-fallback.log`.
- **PASS** — `go vet ./internal/nexus/... ./internal/control/...`; log `logs/go-vet-p6-agent-fallback.log`.
- **PASS** — deterministic hard gates/tie-break, provider/model fallback provenance, ephemeral specialist identity, durable assigned kind, and safe cleanup; see `AGENT_FALLBACK_VALIDATION.md`. No live provider session was used.
- One NEX mascot remains the product contract; no Companion 2D mode exists. Overall counts: 91 PASS / 1 FAIL / 13 BLOCKED / 5 NOT_RUN (110), `NO_GO_LINUX`. P2 and P7–P9 remain open.

## Follow-up P5 — conflito de revisão WorkPlan (2026-10-25)

- Compare-and-swap por `current_revision` impede overwrite concorrente; stale write retorna conflito tipado e HTTP 409.
- Regressões race passaram (store x3, serviços Nexus x2, handler x3), suíte `store/nexus/control/web` e vet passaram. Fingerprint `d3caa597ae3bc061ad0048ad4d390b1b9bb0011cc496e4d213d0ec6119400796`; manifesto e logs em `DEV/validation/linux-100-2026-10-25/`.
- P5 continua parcial; cinco cenários oficiais, runtime real e gates de distribuição continuam pendentes. Resultado geral NO_GO_LINUX.

## Snapshot histórico — Campaign P4 Project Intelligence / P5 Composer spine

- HEAD local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay `bcfbfa69c53255cf2768c1024b7932d5241e9316eff3e3d9d7ca3cf878755141` (1.421 sources; `logs/source-provenance-p4-project-intelligence-2026-10-25.txt`). Worktree is not frozen.
- **PASS** — `go test ./internal/nexus/contextsnapshot ./internal/nexus -count=1`; log `logs/go-test-p4-project-intelligence.log`.
- **PASS** — focused race tests repeated 3x and `go vet ./internal/nexus/contextsnapshot ./internal/nexus`; logs `logs/go-race-p4-project-intelligence.log` and `logs/go-vet-p4-project-intelligence.log`.
- **PASS** — `bun run --cwd web quality:full`: 108 Vitest files / 672 tests; format, lint, styles, typecheck and production build. Log `logs/web-quality-full-p4-project-intelligence.log`.
- **PASS** — isolated P4 Chromium E2E grounds the Composer with `vitest run`, source `package.json:scripts.test`, HIGH confidence and freshness; vague goal asks one material question, complete prompt has zero blocking questions. Log and artifacts in `composer-project-intelligence/`.
- **PASS** — P5 Composer→WorkPlan E2E: two clarifications, finalize HTTP 201, persisted FINALIZED, five steps, preview starts no Mission. Log `logs/composer-vague-spine-p5-repro.log`; direct store regression `logs/go-test-p5-finalization-regression.log`.
- **BLOCKED** — real authenticated `ai-cli` question: executable absent from PATH, no external account used; `logs/ai-cli-availability-p4.txt`.
- Mascot remains one NEX, with no separate Companion 2D mode. Overall counts: 91 PASS / 1 FAIL / 13 BLOCKED / 5 NOT_RUN (110), `NO_GO_LINUX`. Detailed matrix: `TEST_MATRIX.md`.

## 2026-10-25 — Campaign P3: entrega de notificações de Mission

- HEAD local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay P3 `65b209131c3ffe8101c86090ad229b3299742d4a102229db927b4e3a463c9b3d` (1.420 fontes; manifesto `DEV/validation/linux-100-2026-10-25/logs/source-provenance-p3-notifications-2026-10-25.txt`). Worktree não congelada.
- **PASS** — `go test ./internal/nexus/... ./internal/control/notify -count=1`; todos os módulos Nexus, store, runner e notifier passaram. Log `logs/go-test-p3-notifications.log`.
- **PASS** — testes focados do throttle/outbox/capability/evento de aplicação repetidos cinco vezes com `-race`; log `logs/go-race-p3-notifications.log`.
- **PASS** — `go vet ./internal/control/notify ./internal/nexus/...`, exit 0 sem diagnósticos; log `logs/go-vet-p3-notifications.log`.
- **PASS** — smoke nativo opt-in no Ubuntu GNOME 49/Wayland: `notify-send` aceitou copy genérica via D-Bus; log `logs/native-notification-smoke-p3-2026-10-25.log`. Não capturou pixels do toast.
- **PASS** — store close/reopen recuperou retry pendente; o serviço deduplicou blocker e não repetiu delivery concluída. Fixture de capability ausente adiou sem incrementar tentativas e retomou quando habilitada.
- **PASS** — quota/rate-limit/retry/remediation não geram toast; completion permanece no Attention Center; falha só notifica com escalonamento explícito. Copy e erros persistidos foram inspecionados sem vazamento de prompts, links ou credenciais.
- **Mascote:** NEX permanece único; Barra/Mascote/Bandeja são apresentações do HUD. Não há modo Companion 2D para remover.
- Resultado geral segue `NO_GO_LINUX`: 77 PASS / 1 FAIL / 12 BLOCKED / 5 NOT_RUN (95); P2 e P4–P9 continuam em aberto.
- Relatório P3: `DEV/validation/linux-100-2026-10-25/MISSION_NOTIFICATIONS_VALIDATION.md`.

## 2026-10-25 — Reteste no HEAD 7a04f1b4: P2 e mascote NEX único

- HEAD local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay atual `ee8a19c0cf340086f8f1cfc258d50a98ec29719952b978401be55c977a693b6c` (1.415 fontes; `DEV/validation/linux-100-2026-10-25/logs/source-provenance-p2-ui-e2e-2026-10-25.txt`). Worktree permanece sem commit imutável.
- **PASS** — `TestAttentionHTTPProjectionSurvivesRestartWithProjectIsolation`: 10 execuções normais e 5 com `-race`. Autenticação sem bearer = 401; com sessão = 200; projeções needs-user/completed/failed e filtros por projeto/mission sobreviveram a close/reopen do SQLite, serviço e endpoint HTTP de teste.
- **PASS** — `bun run test:e2e:hud`: fixture de atenção, snooze persistido e movimento reduzido passaram no overlay atual. O E2E anterior também cobriu Axe desktop/mobile em fixture.
- **PASS** — cinco suítes focadas do NEX: 27/27; `bun run art:nex:check` passou. Não há renderer/atlas/apresentação 2D separado; a arte pública SVG é exportação do mesmo componente.
- **PASS** — Desktop Wails atual iniciou em XWayland e renderizou a tela inicial em 1280×800; SIGTERM exit 0 sem `GDK-CRITICAL`. Captura `DEV/validation/linux-100-2026-10-25/screenshots/native-desktop-current-overlay-xwayland-ready.png`.
- **PASS** — HUD Wails atual foi capturado em XWayland, janela visível de 224×158, com uma única figura NEX; screenshot atual em `DEV/validation/linux-100-2026-10-25/screenshots/native-hud-current-overlay-xwayland-visible.png`. Alpha/transparência continua sem validação.
- **NO_GO_LINUX** — E2E Chromium atual passou estados vazios/loading/erro, filtros, teclado, navegação e mobile. P2 segue aberto para restart do processo real com UI conectada, cenário A/B/C/D/E integrado e ACL por usuário/projeto. Matriz: 69 PASS / 1 FAIL / 12 BLOCKED / 5 NOT_RUN (87). O workspace local é single-user.
- Logs: `DEV/validation/linux-100-2026-10-25/logs/attention-http-restart-p2-final-2026-10-25.log`, `attention-http-restart-p2-race-2026-10-25.log`, `mission-attention-browser-e2e-p2-2026-10-25.log`, `mascot-hud-current-overlay-final-2026-10-25.log` e `native-hud-current-overlay-xwayland-2026-10-25.log`.

## 2026-10-25 — Campaign P1: intervenção e retomada — COMPLETE

- **PASS** — `go test ./internal/nexus/runner -count=1 -v`; `go test ./internal/nexus -count=1`; `go test ./internal/nexus/...`; `go test ./internal/control/web -count=1`.
- **PASS** — `go test -race ./internal/nexus/runner -count=1`; `go vet ./internal/control/web ./internal/nexus/...`.
- **PASS** — regressões de replay inseguro, re-alocação/recompilação, espera por dependências, persistência `ReplayProhibited` no SQLite, timeout/handoff do worker e JSON/versionamento HTTP.
- **PASS** — `TestResolveInterventionHTTPDecisionSurvivesServerRestartExactlyOnce`, 10 execuções; teste com race do mesmo caso, 5 execuções. Inclui middleware real, resolução persistida, duplicata idempotente, shutdown/reopen de store/servidor, recovery e um único efeito externo. Logs `p1-http-restart-e2e-2026-10-25.log` e `p1-http-restart-e2e-race-2026-10-25.log`.
- **PASS** — suítes Web e Nexus do escopo, vet, lint Go com cache isolado, builds CLI/Desktop/HUD e instalação local/restart; evidências linkadas no relatório P1.
- **NO_GO_LINUX** — P1 fechado para o overlay, mas P2–P9 e outros gates de release seguem abertos. HEAD local/remoto `bf6adf0c80ac3531d7291844512a14a017ab0002`; worktree dirty.
- Fingerprint do overlay validado: `ddad56697609de1374cdede949e794316e3263357b052f745defb64f11a4be5b` (1.412 fontes; manifesto em `DEV/validation/linux-100-2026-10-25/logs/p1-e2e-source-provenance-current.txt`).
- Mascote: um caminho único `NexusHud → GuardianMascot → NexPixelSprite`; nenhum modo ou personagem Companion 2D separado. A apresentação Mascote continua sendo o NEX único.

## 2026-10-25 — Follow-up P2: Mission Attention e decisão nativa

- **PASS** — testes focados de rota e gate: 21/21; detalhe de uma missão continua disponível na build estável, com criação/histórico experimentais bloqueados.
- **PASS** — Wails AMD64 iniciou no GNOME Wayland/XWayland; cartão de fixture abriu e ativou o Flow Run com a decisão visível. Captura 1280×800: `DEV/validation/linux-100-2026-10-25/screenshots/mission-attention-open-detail-native-xwayland.png`.
- **PASS** — resumo de estado corrigido com SCSS Module e teste de regressão. `bun run quality:full`: 108 arquivos/672 testes; checks de estilo, formatação, lint, typecheck e build passaram.
- **PASS** — `make build-desktop-wails`; ELF AMD64, `ldd` sem bibliotecas ausentes. SHA-256 `f6e1afcf2e7b0e10ed5d75a5d716b22dfe6f6ca894e056c64938599172ee7f15`.
- **PASS** — `TestGlobalAttentionProjectionSurvivesStoreReopen`: cinco missões/2 projetos mantiveram os estados canônicos após reabrir SQLite; filtros projeto/missão não vazaram.
- **Mascote** — um único NEX (`GuardianMascot → NexPixelSprite`); nenhum Companion 2D ou modo separado. Captura: `DEV/validation/linux-100-2026-10-25/screenshots/native-nexus-hud-single-mascot-xwayland.png`.
- **NO_GO_LINUX** — base HEAD local/remota `bf6adf0c80ac3531d7291844512a14a017ab0002`, overlay dirty `7368531977b7422eccdf00e7c676f57d440e8d736d9e114bcdc071b9d5885fe6`; a fixture não valida atenção de agente real e gates globais anteriores continuam abertos. Detalhes: `DEV/validation/linux-100-2026-10-25/MISSION_ATTENTION_VALIDATION.md`.

## 2026-10-25 — FIX-012, evidência Linux atual e escopo do mascote

- **PASS** — reexecutei os cinco testes focados do mascote: 25/25. Barra/Mascote/Bandeja são apresentações do mesmo HUD; nenhum modo Companion 2D separado está conectado. A captura nativa mostra um NEX (SHA-256 `98b4320b329512b349af90284f5851b9080b20be3d97fc4bccf19520ac16cd3c`).
- **PASS** — `node scripts/verify-nex-visual.mjs`: identidade visual estrutural. O manifesto `source-provenance-gdk-fix.txt` foi rechecado arquivo a arquivo: 1.404 fontes, zero ausentes/divergentes.
- **PASS** — regressões direcionadas do popover GTK e `go test -race -count=1 ./internal/desktop ./cmd/nexus-hud`. Três ciclos nativos abrir/fechar passaram com `G_DEBUG=fatal-criticals`.
- **PASS** — builds/pacotes Linux pós-FIX-012: CLI/Desktop/HUD AMD64, tarballs CI com payload idêntico, GoReleaser tar/DEB e instalação/remoção dpkg isolada.
- **PASS** — JSON e matriz reconciliados: 63 PASS / 1 FAIL / 12 BLOCKED / 5 NOT_RUN (81); branch base local/remota `bf6adf0c80ac3531d7291844512a14a017ab0002`.
- **NO_GO_LINUX** — worktree dirty sem commit imutável e gates de release/runtime ainda abertos.


## 2026-10-25 — Balão de atenção nativo do mascote

- **PASS** — HUD Wails recompilado abriu no GNOME/XWayland com perfil isolado; fixture `REQUIRE_USER` apareceu junto ao NEX único. Screenshot SHA-256 `b2bff6d18ab8214d682430c3f097e93bf1e338a1924af7ccb7b25f661c7ba08a`.
- **PASS** — XTest clicou “Adiar”; HUD recolheu o balão, enquanto `/api/v1/attention` manteve a fixture (`HTTP 200`, `needs_you_count=1`). Log: `DEV/validation/linux-100-2026-10-25/logs/native-attention-fixture-click-snooze.txt`.
- **PASS** — evidência de preferências nativas e controle Barra/Mascote/Bandeja em `DEV/validation/linux-100-2026-10-25/screenshots/native-hud-expanded-single-nex-auth-fix-xwayland.png`.
- **BLOCKED** — evento real de agente ainda não alimentou o HUD; a fixture não conta como validação de runtime.
- **PASS** — contagem reconciliada em 79 casos: 61 PASS / 1 FAIL / 12 BLOCKED / 5 NOT_RUN. Matriz e JSON atualizados; `NO_GO_LINUX` permanece.

## 2026-10-25 — Contrato do mascote único, reteste e integridade das evidências

- **PASS** — inspeção do fluxo ativo confirma `NexusHud → GuardianMascot → NexPixelSprite`; não existe segundo renderer nem seletor Companion 2D. Barra, Mascote e Bandeja são apresentações do mesmo HUD.
- **PASS** — reteste focado atual: 5 arquivos / 25 testes, incluindo `GuardianModeSelector`; log `DEV/validation/linux-100-2026-10-25/logs/mascot-user-direction-final-retest.log`.
- **PASS** — 79 casos contabilizados igualmente no JSON e na matriz: 61 PASS / 1 FAIL / 12 BLOCKED / 5 NOT_RUN. Integridade de 1.403 entradas do manifesto atual: zero arquivos ausentes ou divergentes.
- **PASS** — `git diff --check`; `origin/release/v1.0.0` segue em `bf6adf0c80ac3531d7291844512a14a017ab0002`. Overlay `4e7afe7bc0e99c8d11e34dd3db9295829ab41081173bc9a7cc9b262f3c92111b`; sem commit imutável. Veredito `NO_GO_LINUX` permanece.

## 2026-10-25 — FIX-011: anexar runtime shell existente

- **PASS** — regressão unitária de roteamento: shell chama `onAttachRuntime(runtime)`; runtime de agente preserva `runtime_id` e o fluxo de terminal existente. 2/2 testes.
- **PASS** — `bun run quality:full`: 106 arquivos/664 testes; arquitetura de estilos, Prettier, ESLint, Stylelint, typecheck e build passaram.
- **PASS** — E2E de terminal dividido: sete geometrias, rótulos longos e toolbars em 520 px/360 px.
- **PASS** — Desktop Wails AMD64 atual recompilado e iniciado em XWayland. Shell iniciado com a imagem atual foi anexado; runtime permaneceu RUNNING, total de runtimes/PTYs ficou em 4 e o prompt existente ficou visível.
- **BLOCKED** — anexar host lançado por imagem anterior após troca do binário no mesmo caminho: validação de fingerprint o marcou `STALE`; a UI expôs erro genérico `TERMINAL_TRANSPORT_ERROR`. Não foi alterado o gate de compatibilidade.
- **Mascote** — confirmado NEX único; não há modo Companion 2D separado para remover. A apresentação “Mascote” continua sendo o mesmo NEX.
- **Matriz:** NO_GO_LINUX — 60 PASS / 1 FAIL / 12 BLOCKED / 6 NOT_RUN (79). Base SHA local/remota `bf6adf0c80ac3531d7291844512a14a017ab0002`; overlay `4e7afe7bc0e99c8d11e34dd3db9295829ab41081173bc9a7cc9b262f3c92111b` (1.403 fontes), dirty e não commitado.
- Evidências: `DEV/validation/linux-100-2026-10-25/logs/runtime-attach-validation.txt`, `runtime-attach-quality-full.log`, `terminal-split-toolbar-regression-final.log` e screenshots correspondentes.

## 2026-10-25 — FIX-009, revalidação do mascote e evidência corrente

- **PASS** — mascote único: `GuardianMascot → NexPixelSprite`, seletor Barra/Mascote/Bandeja, sem segundo renderer ou modo 2D. Regressão Vitest: 25/25; NEX visível em captura nativa.
- **PASS** — Cursor `InspectAuth` reconhece `✓ Login successful!`; sinais negativos e saída vazia permanecem não autenticados.
- **PASS** — `go test -count=1 -timeout=20m ./...`; `go vet ./...`; `go test -count=1 -v ./internal/core/provider/adapters/cursor`; `go test -race -count=1 ./internal/core/provider/adapters/cursor`; `bun run quality:full` (105 arquivos/660 testes); `bun run art:nex:check`. Avisos restantes são depreciações GDK/X11 upstream do Wails.
- **PASS** — snapshot GoReleaser v2.18 atual, checksums, payload tar/DEB idênticos e ciclo de instalação/consulta/execução/remoção do DEB em dpkg root temporário.
- **BLOCKED** — importação/cópia de sessão Cursor ainda não suportada; runtime orquestrado/continuidade/Skills/atenção real, interação física Wayland, alpha e updater assinado continuam pendentes.
- **Matriz:** NO_GO_LINUX — 58 PASS / 1 FAIL / 12 BLOCKED / 6 NOT_RUN (77); overlay `dac0d00b8410f70ed02c8b4c324780349655fed8f7e580d1944da1ec3eaecefa`, base `bf6adf0c80ac3531d7291844512a14a017ab0002`, worktree dirty.
- Evidências: `DEV/validation/linux-100-2026-10-25/LINUX_HOMOLOGATION_REPORT.md`, `TEST_MATRIX.md`, `MASCOT_VALIDATION.md`, `logs/go-test-cursor-status-final.log`, `logs/go-vet-cursor-status-final.log`.

## 2026-10-25 — Atualização da homologação nativa e mascote NEX único

- **PASS** — busca local Docusaurus: `npm run build --prefix docs-site` gerou `search-index.json` (2.442.219 bytes); Playwright consultou `terminal`, recebeu índice HTTP 200 e encontrou `/product/terminals`, sem erros de página.
- **PASS** — `npm run check:docs --prefix docs-site`: 100 páginas; `npm audit --audit-level=high --prefix docs-site`: 0 vulnerabilidades; Prettier e `node --check` passaram.
- **PASS** — `bun run quality:full` em `web/`: 105 arquivos/660 testes, lint, Stylelint, typecheck e build. Seis suítes focadas do HUD/mascote: 30/30.
- **PASS** — contrato revisado: uma renderização `GuardianMascot → NexPixelSprite`; sem segundo renderer/atlas/modo Companion 2D. Captura XWayland mostra um NEX. PR #55 `CLOSED`; PR #61 permanece aberta/Draft.
- **PASS** — testes focados de mascote: 25/25. HUD em Wayland direto iniciou, expandiu/recolheu, alternou apresentações, restaurou Mascote pelo tray e manteve a apresentação após reinício. Desktop abriu diretamente em Wayland e expôs a página principal via AT-SPI.
- **PASS** — após FIX-006, `bun run quality:full`: 105 arquivos/660 testes, lint, Stylelint, typecheck e build. Terminais divididos: regressão de rótulo passou em 7 geometrias e na janela Wails XWayland; captura mostra dois PTYs sem sobreposição. Digitação split e persistência seguem BLOCKED.
- **PASS** — interface Wails real importou 4 sessões host, retornou resumo agregado com 0 falhas, criou cópias `0600` no perfil Nexus isolado e voltou a detectar 3 provedores após reinício.
- **BLOCKED** — captura de pixels/alpha, teclado físico, foco/movimento em Wayland, evento real no balão, roteamento/continuidade/Skills completos, Cursor, updater assinado e proveniência imutável.
- **Matriz atualizada:** 48 PASS / 1 FAIL / 11 BLOCKED / 7 NOT_RUN (67 casos). O resultado de release segue `NO_GO_LINUX`.
- Evidências: `DEV/validation/linux-100-2026-10-25/MASCOT_VALIDATION.md`, `HUD_VALIDATION.md`, `RUNTIME_VALIDATION.md` e `PR61_DOCS_SITE_VALIDATION.md`.

## 2026-10-25 — Homologação Linux AMD64 (matriz base antes do follow-up nativo)

- **NO_GO_LINUX** — HEAD local/remoto `bf6adf0c80ac3531d7291844512a14a017ab0002`; overlay `af7476a2ab2ffeabcbfcaf35051d6d24d61a0a35bd5786b5429dc2ee3a0662e4` (1.694 fontes); VERSION=1.0.0-beta.10; worktree não congelado.
- **PASS** — `make quality-full` após correções; Go/race/vet/lint/govulncheck e frontend 103 arquivos/633 testes. Vinte temas × três viewports passaram no E2E browser.
- **PASS** — builds CLI/Desktop/HUD AMD64; Core multi-instância, colisão e shutdown; snapshot GoReleaser atual e tarballs Desktop/HUD; DEB instalado/removido em dpkg root temporário.
- **PASS** — 25/25 testes focados do mascote; captura nativa XWayland do HUD atual mostra um NEX. Não existe personagem ou modo Companion 2D.
- **PASS** — Mission real DIRECT via Nexus terminou `COMPLETED_VERIFIED`; `go test ./...` exit 0 no worktree temporário.
- **BLOCKED** — atenção real no HUD; outros modos de roteamento/continuidade/skills; importação Cursor; teclado/foco/movimento Wayland; alpha; updater assinado; proveniência imutável.
- **FAIL** — versão beta.10 e ausência de release/artefatos estáveis 1.0.0.
- **NOT_RUN na matriz base, posteriormente coberto:** diálogo nativo de importação. Ainda não executados: captura nativa do balão fixture, soak/crash, persistência/multimonitor e temas GTK.
- Matriz: 41 PASS / 1 FAIL / 9 BLOCKED / 9 NOT_RUN (60 casos). Dossiê: `DEV/validation/linux-100-2026-10-25/`.

**Escopo atual do mascote:** a decisão de produto é manter um único NEX. As referências abaixo, em registros de 2026-10-23 e anteriores, que listam a ausência do Companion 2D/PR #55 como falha são históricas e foram superadas; Companion 2D não é requisito nem defeito da release atual. A PR #55 foi fechada em 2026-10-25 e não faz parte da implementação aprovada.

## 2026-10-23 — Homologação Linux e reinstalação final

- **PASS** — `make quality-full`, `make vet`, `make test-e2e`, segurança e builds CLI/Desktop/HUD em Go 1.26.10. Frontend 99 arquivos / 612 testes.
- **PASS** — instalação nas duas raízes locais; version JSON beta.10/amd64. Web, Core Desktop, HUD e quatro hosts retomados com os hashes atualmente instalados; health Web/Core/HUD HTTP 200.
- **FAIL** — Companion 2D da PR #55 ausente. E2Es composer workspace, surface, execution spine e vague spine falham; dois presets Composer também falham; UI de importação sem confirmação visível.
- **BLOCKED/NOT_RUN** — limitações GNOME Wayland/X11, pacote e updater oficial, fluxos externos de provedor, matriz interativa nativa e resiliência; detalhados na matriz.
- Veredito `NO_GO_LINUX`, 30 PASS / 7 FAIL / 6 BLOCKED / 12 NOT_RUN. SHA-base remoto `bf6adf0c80ac3531d7291844512a14a017ab0002`, worktree dirty, sem commit/push. Dossiê: `DEV/validation/linux-100-2026-10-23/LINUX_HOMOLOGATION_REPORT.md`.

## 2026-10-23 — Follow-up de sessões e comando de login

- **PASS** — `make quality`: lint Go 0 issues, suíte Go completa (69 pacotes com testes passaram; 13 sem testes), Web 99 arquivos / 610 testes e contrato de versão.
- **PASS** — `make vet`; `go test -race -tags=gtk3 ./internal/app ./internal/profile`; build `make build-desktop` e smoke final Wails em storage temporário, Core/UI HTTP 200, SIGTERM exit 0.
- **PASS** — regressão do comando do screenshot: UI gera `nexus login codex` para perfil padrão e mantém argumentos de perfil explícito; o CLI resolve o perfil e chamou o `login` do Codex fake.
- **BLOCKED** — screenshot e interação real do cartão: compositor GNOME Wayland rejeita `grim` e screenshot D-Bus. Não foi clicado **Importar sessões existentes** na janela nativa.
- Estado do teste: base `f62fdec0c571ac6a19a904164d3f580799da6bf3` + worktree dirty; nenhum commit/push. Dossiê e logs: `DEV/validation/linux-100-2026-10-22/SESSION_IMPORT_FOLLOWUP.md` e `logs/host-session-import-*`.
- **PASS** — fetch de `origin/release/v1.0.0` permaneceu em `f62fdec0c571ac6a19a904164d3f580799da6bf3`; builds `make build`, `make build-desktop` e `make build-hud` exit 0. Três saídas são ELF x86-64; `ldd` de desktop/HUD sem dependências ausentes. SHA-256: CLI `a9035c8b92538aa80b2d2fe469410ba989f457a6c04cbc2c796f0b19f2f17e44`, desktop `aa22cc5ab78644ba384ec68a9d5417fb9014787f0fdd8c5762f46c11becac206`, HUD `13982c259df5606e73a7c1d70ad12bea4b84c3384d17a172ef2599d128cc1d89`. Compilação feita no worktree dirty, não no SHA remoto puro; logs em `DEV/validation/linux-100-2026-10-22/logs/build-current-2026-10-23-*`.
- **PASS — instalação local:** recompilação seguida de hash parity em ambas as pastas `~/.local/bin` (home e perfil Codex); CLI instalado reporta `1.0.0-beta.10`, commit embutido `f62fdec0`. Desktop/HUD sem bibliotecas dinâmicas ausentes. `nexus web` reiniciado (PID 3393460), health HTTP 200/version `1.0.0-beta.10`; rollback: `~/.local/state/nexus-update-backups/20261023T131106Z`. Evidência: `logs/install-current-2026-10-23.log` e `logs/web-restart-current-2026-10-23.log`.
- **PENDENTE DE REINÍCIO:** 11 processos Nexus `__control-host` mantidos vivos; executáveis já substituídos no disco, mas os processos residentes continuam carregando a imagem antiga até o encerramento natural/reinício das sessões.

## 2026-10-22 — Homologação Linux 1.0.0 — f62fdec0

- **PASS** Linux AMD64 CLI/Desktop/HUD builds em Go 1.26.10; Wails Desktop e HUD linked iniciados em Ubuntu 25.10/GNOME 49 Wayland; Core respondeu HTTP 200.
- **PASS** frontend `quality:full` (98 arquivos/605 testes), Go `vet`, suíte completa e race detector, golangci-lint, govulncheck, `make format-check`, pacote Debian snapshot e archives temporários Desktop/HUD.
- **FAIL** Companion 2D não integrado no SHA exato; versão do source segue beta.10 e não existe release estável assinada; cinco suítes E2E falham; `docs-verify` acusa visual manifest stale.
- **BLOCKED** screenshots/controle da janela pelo compositor Wayland, GPU 3D ausente, provedores autenticados live, fluxo de instalação estável sem manifesto. **NOT_RUN** X11, segundo monitor/escala, soak/crash recovery e ShellCheck.
- **Veredito: NO_GO_LINUX**. Detalhes e matriz: `DEV/validation/linux-100-2026-10-22/`.

---


## 2026-10-21 — Click-through do HUD corrigido em 047f4348

- **PASS** `gofmt`, `go vet ./...`, `go test -count=1 ./...` (Go 1.26.10).
- **PASS** Web `npm run quality`: 97 arquivos / 598 testes.
- **PASS** `docs-verify`: 192 Markdown / 33 assets, manifesto em `047f4348`.
- **PASS** build HUD `production`, SHA-256 `19c5e299...a1e6a5`.
- **PASS** click-through real: `RESULT.json` com `verdict: PASS`, canto transparente atravessa, cápsula interativa, estado restaurado.
- **PASS (funcional)** HUD 20/20 ciclos (`PASS_FUNCTIONAL_PENDING_VISUAL`).
- **NOT_TESTED** click-through no popover destacado; confirmação visual humana.
- **BLOCKED_EXTERNAL** assinatura; **NOT_RUN** smokes Codex/multi-conta.
- Veredito: `NO_GO_WINDOWS`. Relatório: `DEV/validation/local-hud-047f4348/HOMOLOGATION.md`.


## 2026-10-21 — Homologação Windows da release em 7d92b942

- **PASS** `docs-verify`: 192 Markdown / 33 assets, manifesto em `7d92b942`.
- **PASS** `verify-version-contract`, `gofmt` (após correção), `go vet ./...`.
- **PASS** `go test -count=1 ./...` com Go `1.26.10` (via `GOTOOLCHAIN`); `internal/app` 88,9 s.
- **PASS** Web `npm run quality`: 96 arquivos / 593 testes, typecheck, ESLint, Stylelint, Prettier.
- **PASS** build Web e build nativo do HUD (`production`), binário SHA-256 `8dab24a7f616fe6fb720dc50d33cd6f6b6802328993614db2d987eafb48dcefb`.
- **PASS** certificação oficial `scripts/certify-windows-first-run.ps1` em `7d92b942`: 9 gates PASS, 4 NOT_RUN, exit 0, `automated_result: PASS`.
- **PASS (funcional)** HUD nativo: 20/20 ciclos em janela única e 20/20 em popover destacado (`PASS_FUNCTIONAL_PENDING_VISUAL`).
- **FAIL** click-through do HUD: clique em área transparente (`1696,972`) manteve `Nexus HUD` em foreground em vez da janela alvo. Evidência em `DEV/validation/local-hud-7d92b942/click-through/`.
- **INCONCLUSIVO** matriz HUD cross-platform: sem Linux X11 e macOS no mesmo SHA; agregador recusa emitir veredito.
- **BLOCKED_EXTERNAL** instalador assinado: `native-signing` com 0 secrets, sem certificado local, `signtool`/`makensis` ausentes.
- **NOT_RUN** `desktop-wails-first-run`, sessão Codex interativa e cenário multi-conta.
- Veredito: `NO_GO_WINDOWS`. Relatório: `DEV/validation/local-hud-7d92b942/HOMOLOGATION.md`.

## 2026-10-17 — Correção e Verificação do Backend Compartilhado Desktop (76587c39)

- `internal/control/web/desktop_attach.go`: PASS. Corrigido o `NewLoopbackBackendHandler` para servir arquivos estáticos embutidos (`bundle.js`, `bundle.css`, chunks) em vez de retornar incondicionalmente `index.html`.
- `internal/control/web/desktop_attach_test.go`: PASS. Novo teste TDD `TestLoopbackBackendHandlerServesStaticAssetsAndFallbackToSPA` valida que assets estáticos nunca realizam fallback indevido para HTML e que rotas SPA continuam caindo no `index.html`.
- `go test -v -run "TestLoopbackBackendHandler.*" ./internal/control/web`: PASS.
- `gofmt -w` e `go vet ./...`: PASS (código 0).
- Binários recompilados e reinstalados em `%LOCALAPPDATA%\Programs\IAPro Nexus`.
- Desktop validado em execução com PID e controlador WebView2 ativo.

## 2026-10-17 — Validação E2E Web + Desktop e Correção no NexusDemoApp (87216d26)

- `web/src/app/NexusDemoApp.tsx`: PASS. Resolvido o erro `useWorkspacePresentation must be used inside WorkspacePresentationProvider` ao envolver o `<DemoCoordinator>` no `<WorkspacePresentationProvider>`.
- `bun run --cwd web typecheck` & `bun run --cwd web lint`: PASS (código 0, zero erros de tipagem ou lint).
- `bun run --cwd web test`: PASS (89 arquivos de teste, 553 testes aprovados sem falhas).
- Suíte E2E do Navegador (Web / Playwright):
  - `test:e2e:composer`: PASS.
  - `test:e2e:surface`: PASS (isolamento de abas e keep-alive de terminais).
  - `test:e2e:capacity`: PASS.
  - `test:e2e:hud`: PASS.
  - `test:e2e:composer-spine` & `test:e2e:composer-vague-spine`: PASS.
  - `test:e2e:composer-themes`: PASS (20 temas validados).
  - `test:e2e:hardening`: PASS (WCAG 2.1 AA a11y, 7 breakpoints responsivos, deep links).
- Suíte E2E do Desktop (Wails v3 + WebView2 via CDP):
  - Todas as rotas inspecionadas e validadas: `/projects`, `/settings`, `/updates`, `/welcome`, `/demo`.
  - Todas as APIs de backend retornando 200 no contexto do shell Desktop.
  - Evidências salvas em `DEV/validation/local-beta/1.0.0-beta.10/85c5b9589ec19663023fcddb18d0539742367b40/windows-AMD64/desktop-native/`.
- Commit `87216d26` integrado por fast-forward na branch canônica `release/v1.0.0`.

## 2026-10-17 — Continuidade de homologação Windows beta.10

- `bun run --cwd web quality:full`: PASS no worktree baseado em
  `5d5aea9211b5154e96b036c519a61de9723593b1`; 89 arquivos/553 testes e build.
- `bun run --cwd web test:a11y`: PASS em três execuções após espera limitada
  de 250 ms por foco; asserção preservada. Esta alteração de teste ainda não
  está commitada e não certifica o SHA-base.
- `pwsh -File scripts/test-uninstall-windows.ps1`: PASS com TEMP/TMP em D:;
  coordenadas beta, mismatch de manifesto, digest, path segments, variável de
  ambiente, preservação de dados e diretórios desconhecidos.
- `go test -count=1 ./internal/release ./internal/update/...`: PASS. `go run
  ./scripts/verify-version-contract.go .`, `node --check` e `git diff --check`:
  PASS.
- Falhas obrigatórias mantidas: `go test -count=1 ./...` exit 1 no timeout
  padrão de 10 min em `internal/nexus`; golangci-lint exit 4 em duas expirações
  de `go/packages`; browser `test:a11y` falhou uma vez no SHA-base.
- NSIS lifecycle/signing, HUD visual matrix, Codex interativo, updater A→B,
  CI exact-SHA e Linux nativo permanecem BLOCKED/UNVERIFIED. Relatório completo
  e logs: `DEV/validation/local-beta/1.0.0-beta.10/5d5aea9211b5154e96b036c519a61de9723593b1/windows-AMD64/`.
- Veredito `NO_GO_WINDOWS`; sem commit, push ou publicação nesta atualização.

## 2026-10-15 — Homologação Windows beta.10 no SHA exato, instalação local e smoke Desktop/HUD

- PASS — cadeia local completa (mesmos scripts do CI) no SHA `c5cf076a96934f83c8dd9fffec6e957db881e637`: frontend (format/typecheck/lint/styles/test/build), Go (vet/golangci/govulncheck/test), control/runtime E2E, agent-interop, browser E2E (hardening/a11y/visual, composer, surface, capacity, hud, spine, vague-spine, composer-themes 20/20), smokes doctor/providers/usage + regressão OpenCode e builds Wails v3 Desktop/HUD; veredito `PASS automated Windows beta homologation: 1.0.0-beta.10 @ c5cf076a`. Evidência em `DEV/validation/local-beta/1.0.0-beta.10/c5cf076a96934f83c8dd9fffec6e957db881e637/windows-AMD64/` e `%TEMP%\opencode\local-gate-c5cf076a.log`.
- PASS — correção do flake do gate `composer-themes`: o × de fechar aba deixou de ser um `<button>` filho do `role=tablist` (Axe `aria-required-children` critical) e virou span decorativo `aria-hidden` nos dois strips, preservando fechamento por teclado via `Delete` e menu de contexto (mesmo diálogo de confirmação); reprodução determinística RED→GREEN no estado exato da falha.
- PASS — captura oficial de docs refeita no SHA (`source_sha=c5cf076a`); `docs-verify` 179 Markdown/33 assets; artefatos regenerados commitados em `b462e844`.
- PASS — instalação local via `install.ps1 -BuildFromSource`: CLI `1.0.0-beta.10` commit `c5cf076a` em `%LOCALAPPDATA%\Programs\IAPro Nexus` (+ alias `ai.exe`), PATH do usuário atualizado e `doctor` executado no install.
- PASS — Desktop e HUD (builds Wails v3 da própria cadeia; SHA-256 conferidos na cópia: `4a6aea46…`/`c1d26699…`) copiados para o diretório de instalação com atalhos no Desktop e Start Menu.
- PASS — smoke nativo: `nexus-desktop.exe` vivo após 9s com janela `IAPro Nexus` e 6 processos WebView2; `nexus-hud.exe` vivo após 9s com janela `Nexus HUD` e 6 WebView2; ambos encerrados sem processos residuais.
- LIMITAÇÃO PRÉ-EXISTENTE — em runs de fixture o PUT de layout nunca é disparado (GET retorna `{}`/rev 0), tornando a persistência de abas timing-dependent nesses runs; fora do escopo desta certificação e documentado no commit `b462e844`.
- NÃO EXECUTADO — `MANUAL_CHECKS.md` (smokes nativos interativos: teclado Codex, Mission/promoção, quota/certify, HUD autostart) aguardam sessão interativa do usuário.
- NO TAG / NO PUBLISH — somente commits na branch `fix/release-beta10-windows-closure-20261014`, todos com `[skip ci]`; `release/v1.0.0` intocada.

## 2026-10-07 — Continuidade Windows WebView2 e branch audit

- PASS — go fmt ./..., go vet ./..., govulncheck ./..., golangci-lint run ./... e go test -count=1 ./... no Windows AMD64 após mudanças Go.
- PASS — teste LOCALAPPDATA do perfil WebView2 e testes dos pacotes internal/desktop, cmd/nexus-desktop e cmd/nexus-hud.
- PASS — build Desktop/HUD com IDs isolados de smoke; Desktop: janela IAPro Nexus + Chrome_WidgetWin_0 por 9s e perfil criado; HUD: processo vivo por 8s e perfil criado.
- PASS — parser PowerShell do smoke Desktop e parser YAML do workflow CI.
- PASS anterior — Bun frozen install, quality:full e oito suítes Playwright nesta árvore Windows; não repetidos nesta continuação porque nenhum arquivo frontend foi alterado.
- PASS — auditoria viva: nenhuma ref Beta 7 nova. KIVER (d14154d2) é ancestral de release (52f35c04). As branches terminal/testes foram comparadas ao código e cobertura atuais; nenhuma integração pendente.
- PASS — branch antiga codex/windows-beta6-convergence revisada (5 commits exclusivos no grafo): equivalentes atuais de startup Wails, API same-origin/WebSocket, descarte de runtime inativo e resolução .cmd estão na release. A mudança para ConPTY padrão foi posteriormente revertida por cc6400db.
- PASS — go test -count=1 -run TestWindowsBackendInteractiveConPTYOptIn -v no Windows AMD64; ConPTY opt-in interativo validado. O padrão de release continua opt-in.
- PASS — parser PowerShell e smoke Desktop após restringir cleanup ao perfil Nexus: Wails/WebView2 ativos 10s, perfil isolado criado, zero processo WebView2 desse perfil após cleanup. Evidência e hash do binário em outputs/windows-desktop-smoke-cleanup-52f35c04-20261007/.
- PASS — go test -count=1 ./internal/control/host ./internal/runtime no Windows AMD64; ambas as suítes passaram.
- PASS — bun run --cwd web vitest run src/nexus/terminalInput.test.ts no Windows; 28 testes passaram.
- LIMITAÇÃO — release local e remoto estão em 52f35c04, cinco commits após d14154d2; o worktree está sujo, portanto não certifica SHA imutável. Refs remotas foram consultadas ao vivo nesta continuação.
- PASS — NSIS 3.13 compilou o nexus.nsi exato da árvore atual; instalador unsigned de 23.917.346 bytes, SHA-256 7f310bf94d318d339ccd332d4c2de6b924404f87574e3adfccdb914fa55f5cf4.
- PASS — variante com registry/atalho isolados instalou e desinstalou o payload real: setup/uninstall 0, CLI beta.7, doctor JSON válido; Path e Desktop reais inalterados.
- NÃO EXECUTADO — install/uninstall do executável NSIS exato no perfil do usuário, Authenticode, trust root, CI exact-SHA e gates Linux.
- FAIL — bun scripts/docs-verify.mjs: o manifesto visual continua em 2892f301, anterior a mudanças visuais do workspace, e visual source também está dirty. O fluxo scripts/refresh-beta-docs-windows.ps1 exige SHA limpo; recapturar e repetir o gate após congelar o candidato.
- NO TAG / NO PUBLISH — manter NO-GO até commit revisado, homologação no SHA final e gates externos de assinatura/instalador.
- Nota Git: git status/diff-check não puderam ser usados neste clone nesta execução (fatal: this operation must be run in a work tree); resultados reportados são os comandos executados e as evidências de smoke listadas em DEV/validation/current/BETA7_WINDOWS_HOMOLOGATION_20261007.md.

## 2026-10-07 — Correções Windows ProjectHub e origem Wails

- PASS — go fmt ./..., go vet ./..., govulncheck ./..., golangci-lint run ./... e go test -count=1 ./... no checkout Windows atualizado.
- PASS — bun install --cwd web --frozen-lockfile.
- PASS — bun run --cwd web quality:full com Bun 1.3.9 e Node 24.19.0; 82 arquivos e 487 testes Vitest, build incluído.
- NOTA DE AMBIENTE — a primeira execução com Node 18.12.1 falhou ao carregar import JSON do Stylelint. Repetição com Node 24.19.0 passou sem alteração de dependências.
- PASS — oito suítes Playwright E2E no worktree isolado com as mesmas alterações; captura ProjectHub 775x483 confirma mensagem em toda a largura e CTA em uma linha.
- PASS — três builds Windows AMD64 e checksums; CLI informou versão 1.0.0-beta.7 e commit 52f35c04-dirty. Authenticode NotSigned; trust root ausente.
- PASS — smoke de oito segundos do HUD; WebView2 criado.
- INCONCLUSIVO — Desktop automatizado encerrou com código 0 antes de oito segundos; binário de baseline repetiu o comportamento no mesmo launcher. Repetir em sessão Windows interativa.
- NO TAG / NO PUBLISH — código local sem commit; CI Windows exact-SHA e assinatura/trust root bloqueados.
- Escopo Windows-only; nenhum gate Linux executado nesta continuação.

## 2026-10-07 — Correção local do estado de Path no NSIS

- PASS — `go test -count=1 ./internal/release` no checkout Windows real.
- PASS — `go test -count=1 ./...`, `go vet ./...` e `golangci-lint run ./...` no worktree isolado de `52f35c04` com o mesmo patch local.
- PASS — smoke NSIS portátil 3.13, em subchave de registro isolada e payload fictício: 5/5 estados, incluindo `REG_SZ`, `REG_EXPAND_SZ`, valores vazios e Path ausente.
- PASS — `git diff --check` nos dois arquivos de código.
- NÃO EXECUTADO — build do instalador de distribuição com payload real e assinatura Authenticode após a correção.
- BLOQUEADO — CI Windows exact-SHA aguardando runner; certificado, secrets e `NEXUS_UPDATE_PUBLIC_KEY` ausentes.
- NO TAG / NO PUBLISH — a correção é local, não commitada; não existe nova certificação imutável.
- Escopo Windows-only; nenhum gate Linux executado nesta continuação.

## 2026-10-07 — Homologação técnica Windows beta.7

- PASS — branch local/remota release/v1.0.0, SHA 52f35c04181b85379219ab55fc3192c63a5440a8; VERSION=1.0.0-beta.7.
- PASS — go fmt ./..., go vet ./..., govulncheck ./..., golangci-lint run ./... e go test -count=1 ./... no Windows.
- PASS — bun install --cwd web --frozen-lockfile e bun run --cwd web quality:full com Node 22.14.0/Bun 1.3.9; 82 arquivos, 487 testes unitários e build.
- PASS — oito suítes E2E Playwright: geral, composer, surface, capacity, hud, composer-spine, composer-vague-spine e composer-themes.
- PASS — builds CLI/Desktop/HUD para Windows AMD64 com commit 52f35c04 embutido; CLI version e doctor --json; Desktop e HUD vivos por oito segundos cada.
- PASS — NSIS 3.13 compilado e smoke isolado na fonte revisada; código NSIS é idêntico no commit 52f35c04. PATH manteve o texto, mas seu tipo foi normalizado de REG_SZ para REG_EXPAND_SZ.
- PASS — checksums SHA-256 dos três executáveis registrados nos artefatos outputs/windows-revalidation-52f35c04; Authenticode NotSigned e trust root ausente, portanto não são distribuição.
- BLOCKED — run nativo Windows exact-SHA 37666126714 está queued; só existe runner Linux/offline, sem runner Windows.
- BLOCKED — assinatura: certificado privado, PFX secrets, signtool.exe e NEXUS_UPDATE_PUBLIC_KEY ausentes no host.
- NO TAG / NO PUBLISH — tag v1.0.0-beta.7 ausente e endpoint de release retornou 404. Veredito: GO técnico local Windows, NO-GO para distribuição.
- Escopo desta continuação: Windows; nenhum gate Linux foi executado. Capturas versionadas geradas incidentalmente pelos E2E foram restauradas ao baseline; logs desta rodada foram guardados fora do repositório.

## 2026-09-19 — Correção do attach por geração/PID

- PASS — `go test ./...`.
- PASS — `go test -race ./internal/control/launcher ./internal/control/protocol ./internal/control/host`.
- PASS — `make format-check` e `make vet`.
- PASS — `make build` e `make install-local`; binário instalado em
  `/home/desenvolvedor/.local/bin/nexus`, commit `50b561c`.
- PASS — Web reiniciado pelo binário novo e `GET http://127.0.0.1:13000`
  retornou HTTP 200.
- PASS — smoke real `nexus codex --yolo`: runtime iniciou com
  `host_generation` não-zero e sem “changed generation/PID”.
- PASS — smoke real `nexus agy`: runtime iniciou com `host_generation`
  não-zero e sem “changed generation/PID”.
- PASS — os hosts antigos incompatíveis foram encerrados após backup explícito
  do registro; nenhum `__control-host` órfão permaneceu.
- PASS — o host residual de captura de documentação em `/tmp` também foi
  encerrado via protocolo, sem alterar o registro principal.
- PASS — `make lint-go` após corrigir os dois avisos estáticos preexistentes
  (`ST1023` e `QF1001`) sem alteração de comportamento.
- PASS — versão `1.0.0-beta.3` consistente em `VERSION`, `web/package.json` e
  `cmd/nexus-desktop/wails.json`; binário instalado reporta a mesma versão.
- NOT EXECUTED — commit/push, conforme o contrato do Maestro.

## 2026-09-18 — Proteção permanente contra falhas de teclado

- PASS — testes Go afetados, `-race`, `make test-e2e`, `go vet ./...`,
  `make build`, `make web-verify` (10/10) e cross-compile Windows/macOS.
- PASS — pseudo-TTY executou `./nexus doctor terminal --recover` com reset
  emitido e termios legível.
- PARTIAL — `go test ./...` com dados temporários reproduz fixtures
  preexistentes de conversation/AGY/Claude/quota/profile; nenhum pacote do
  slice de TTY falhou.
- PARTIAL — `make lint-go` mantém cinco diagnósticos preexistentes fora do
  slice.
- BLOCKED — smoke autenticado `nexus codex --yolo` sem perfil Codex habilitado;
  Windows/macOS nativos continuam não verificados.

## 2026-09-18 — Beta Linux CI closure preparation

- PASS — `make quality` (format, frontend lint/styles/typecheck, 409 Vitest
  tests, Go lint, Go tests and version contract).
- PASS — release contract tests, Wails/Linux build, browser E2E/a11y/visual,
  GoReleaser check and Linux snapshot, DEB container smoke and `make docs-verify`.
- PASS — `actionlint` for CI/release workflows and `git diff --check`.
- OPERATIONAL — repository runner `nexus-ci-dev-web-kiver` is online with
  labels `self-hosted`, `Linux`, `X64`, `nexus-ci`.
- PENDING — commit/push, hosted same-SHA 7/7 run, repeated Linux run, merge,
  green `main`, distribution token and signed beta release.

## 2026-09-17 — PR #2 Windows closure patch

- PASS — `go test -v ./internal/core/provider/adapters/codex -run
  '^TestPrepareEmptyDestWithManyRolloutsRespectsBudget$' -count=20`.
- PASS — `go test -v ./internal/nexus -run
  '^TestInterventionResolutionSurvivesStoreReopen$' -count=20`.
- PASS — `go test ./internal/core/provider/adapters/codex/... ./internal/nexus/... -count=1`.
- PASS — `go test -race ./internal/core/provider/adapters/codex/... ./internal/nexus/... -count=1`.
- PASS — `git diff --check`.
- PASS — `make web-verify` (10/10 gates; relatório frontend atualizado).
- BLOCKED/EXISTING — `make docs-verify` detecta manifesto visual stale desde
  `0ec7e750`; não relacionado às alterações desta correção e requer campanha
  visual separada.
- PENDING — native Windows repeated run, hosted same-SHA CI, maintainer merge,
  `main` CI e tag beta.1 no commit entregue.

## 2026-09-16 — Reassert após interrupção Codex

- PASS — testes de regressão de `Ctrl+C`, forwarding byte-transparente e
  bracketed paste: `go test ./internal/runtime ./internal/app -run
  'Test(WriteTerminalKeyboardModeReset|TerminalKeyboardModeResetDisablesBracketedPaste|ForwardAttachedInput|ContainsTerminalInterrupt)$' -count=1`.
- PASS — `go test ./internal/runtime ./internal/app ./internal/control/host -count=1`.
- PASS — `go test -race ./internal/runtime ./internal/app -count=1`.
- PASS — `make build && make LOCAL_BIN=/home/desenvolvedor/.local/bin install`.
- PASS — binário instalado: `IAPro Nexus 1.0.0-beta.1`, commit `b3db75c`;
  `git diff --check` limpo.
- Observação operacional: PIDs 111266/111295 ainda executam a imagem anterior
  `(deleted)` em memória e precisam de reinício para carregar esta correção.

## 2026-09-16 — Guard persistente de teclado do terminal

- PASS — `go test ./internal/runtime ./internal/app ./internal/control/host -count=1`.
- PASS — `make build && make install LOCAL_BIN=/home/desenvolvedor/.local/bin`.
- PASS — `git diff --check`.
- Aplicado reset pontual de Kitty/CSI-u, modifyOtherKeys e foco estendido ao
  TTY externo da sessão antiga, preservando o processo e seu contexto.

## 2026-09-16 — Auditoria Contínua, Extração de E-mail do Cursor e Consolidação de Qualidade

- PASS — `go test -v ./internal/core/provider/adapters/cursor/...`: 2/2 testes unitários aprovados (`TestInspectAuthMemoizesStatusProbe` e `TestInspectAuthExtractsEmail`).
- PASS — `go test ./internal/core/provider/adapters/...`: 100% de aprovação em todos os adapters (`agy`, `claude`, `codex`, `cursor`, `gemini`, `opencode`).
- PASS — `go test ./internal/...`: Todos os pacotes Go internos aprovados (`internal/app`, `internal/nexus/...`, `internal/control/...`, `internal/core/...`, `internal/profile`, `internal/tui`, etc.).
- PASS — `make vet`: Go vet limpo (0 issues).
- PASS — `/home/desenvolvedor/go/bin/golangci-lint run ./...`: 0 issues.
- PASS — `make format-check`: Formatação Prettier e gofmt 100% conformes.
- PASS — `make web-verify`: 10/10 gates aprovados (`format`, `typecheck`, `lint`, `stylelint`, `null-arrays`, `test` 379/379 Vitest, `i18n`, `build`, `embed-sync`, `ui-markers`).
- PASS — `make security` (`govulncheck`): 0 vulnerabilidades detectadas.
- PASS — `make version-check`: Todas as fontes consistentes em `v1.0.0-beta.1`.
- PASS — `nexus list`: Exibe `kiver@omegasistemas.net.br` para o perfil `cursor:cursor` com status `Authenticated`.
- PASS — `make build && make install LOCAL_BIN=/home/desenvolvedor/.local/bin`: Binário atualizado instalado em `/home/desenvolvedor/.local/bin/nexus`.
- PASS — `GET http://127.0.0.1:13000/api/v1/health`: Retorna `{"status":"ok","timestamp":...,"version":"1.0.0-beta.1"}`.
- NOT EXECUTED — `git commit` / `git push` (preservando o contrato de governança do Maestro).

## 2026-09-16 — Correção de navegação CSI embutida

- PASS — `npm --prefix web run lint` e `npm --prefix web run typecheck`.
- PASS — `npm --prefix web test -- --run src/nexus/terminalInput.test.ts` (20/20).
- PASS — `make build && make install LOCAL_BIN=/home/desenvolvedor/.local/bin`.
- PASS — `make web-verify` com 10/10 gates e `git diff --check`.

## 2026-09-15 — Revalidação completa da fundação conversacional (anti-perda)

Evidência contra o stash `stash@{0}` + gates locais:

- PASS — inventário: todos os arquivos conversation do stash no disco (feature, spike, bootstrap, handlers, 0021, ADR/docs).
- PASS — wiring: Composer → `ConversationSurface`; NDJSON create; upload attachments; CSRF; `@assistant-ui/react`; `/dev/conversation-spike`; i18n `conversation` ×3.
- PASS — DB `~/.local/share/ai-manager/nexus.db`: schema 21 + `kind`/`payload_json` + `conversation_attachments`.
- PASS — `go test ./internal/nexus/store/ ./internal/nexus/ ./internal/control/web/ -count=1`
- PASS — Vitest conversation + composerModel + i18n (19)
- PASS — `make web-verify` 10/10 (`FRONTEND_2026-09-15T13-36-13Z.md`)
- PASS — `nexus web :13000` serve UI nova; exe não deleted.
- NOT EXECUTED — commit/push (aguardando Maestro).

## 2026-09-15 — Resolução de Autenticação e UX do OpenCode (Modo Local, Multi-Provedor & Paridade CLI)

- PASS — `go test -v ./internal/core/provider/adapters/opencode/...`: 7/7 testes unitários aprovados (capacidades Login/Logout, modo local sem login, Zen provider, DeepSeek provider, cópia segura de credenciais do host no `Prepare`, probes de cota).
- PASS — `go test ./internal/profile/...`, `go test ./internal/nexus/...`, `go test ./internal/control/web/...`: 100% de aprovação sem regressões.
- PASS — `npm --prefix web run check:styles`: SCSS Modules em estrita conformidade com allowlist.
- PASS — `npm --prefix web run lint:styles`: Stylelint aprovado com 0 violações.
- PASS — `npm --prefix web run typecheck`: TypeScript compilado limpo (0 erros).
- PASS — `npm --prefix web run lint`: ESLint com `--max-warnings=0` aprovado.
- PASS — `npm --prefix web test`: Vitest executou 71 arquivos e 379 testes com 100% de aprovação.
- PASS — `make web-verify`: 10/10 gates automatizados aprovados (format, typecheck, lint, stylelint, null-arrays, test, i18n, build, embed-sync, ui-markers). Relatório em `DEV/validation/FRONTEND_LATEST.md`.
- PASS — `make build && make install LOCAL_BIN=/home/desenvolvedor/.local/bin`: Binário compilado e instalado em `/home/desenvolvedor/.local/bin/nexus`.
- PASS — `curl -H "Authorization: Bearer <token>" http://127.0.0.1:13000/api/v1/resources`: OpenCode reportado com `authenticated: true`, `health: healthy`, `plan: OpenCode (deepseek)` e `account: deepseek`.
- NOT EXECUTED — `git commit` e `git push` (em estrita conformidade com a constituição do Orquestrador).



## 2026-09-15 — Fechamento v1.0.0-beta.1 (in-repo, worktree isolado)

- PASS — `make lint-go` (0 issues; exclusão misspell em `composer_brief.go`; SA1019 com `//nolint:staticcheck`).
- PASS — `go test -count=1 ./internal/nexus/ ./internal/app/ ./internal/control/host/ ./internal/control/web/ ./internal/core/provider/adapters/opencode/` (575 testes).
- PASS — `make version-check` (`1.0.0-beta.1` consistente).
- PASS — `make web-verify` 10/10 (`DEV/validation/FRONTEND_LATEST.md`, 2026-09-15T13:04:30Z).
- ISOLATED — spike Conversation no stash `wip: conversation spike parked outside v1.0.0-beta.1`.
- NOT EXECUTED — commit, push, tag, GitHub Release, environment `beta-signing` (exigem autorização).

## 2026-09-15 — Soak prolongado

- **PASS** — `make overnight-soak DURATION=8h`, com duração observada de
  `28800.028s` (8h) e encerramento normal do teste.
- O resultado é evidência real de execução prolongada, não um smoke test curto.

## 2026-09-15 — Modernização das Superfícies de Sessões, Agentes e Project Overview (Opções 1, 2 e 3)

- PASS — `go test -v ./internal/control/web/...`: 100% de aprovação na suite web, incluindo os novos testes unitários de `handleTelemetryStats` e `handleTelemetryHistory` (`handlers_telemetry_test.go`).
- PASS — `npm --prefix web run check:styles`: Conformidade estrita com SCSS Modules e allowlist global de estilos.
- PASS — `npm --prefix web run lint:styles`: Stylelint aprovado sem nenhuma violação (incluindo keyframes kebab-case `agent-pulse` e `runtime-pulse`).
- PASS — `npm --prefix web run typecheck`: TypeScript `tsc --noEmit` compilado limpo (0 erros).
- PASS — `npm --prefix web run lint`: ESLint com `--max-warnings=0` aprovado (0 erros, 0 warnings).
- PASS — `npm --prefix web run format:check`: Prettier 100% em conformidade.
- PASS — `npm --prefix web test`: Vitest executou 71 arquivos e 378 testes com 100% de aprovação (incluindo paridade de chaves i18n em `src/i18n/i18n.test.ts`).
- PASS — `make web-verify`: Todos os 10 gates automatizados aprovados (format, typecheck, lint, stylelint, null-arrays, test, i18n, build, embed-sync, ui-markers).
- PASS — `make build`: Binário `./nexus` v1.0.0-beta.1 compilado com novos assets embutidos em `web/dist`.
- PASS — `make install LOCAL_BIN=/home/desenvolvedor/.local/bin`: Binário instalado em `/home/desenvolvedor/.local/bin/nexus`.
- PASS — `curl -sI http://127.0.0.1:13000/`: HTTP 200 OK com novos assets servidos pelo servidor de controle.
- PASS — `curl -s -b /tmp/nexus-cookies.txt http://127.0.0.1:13000/api/v1/telemetry/stats`: Retorno JSON estruturado de telemetria agregada (`total_sessions`, `by_provider`, `by_profile`, `rate_limits_by_profile`).
- PASS — `curl -s -b /tmp/nexus-cookies.txt http://127.0.0.1:13000/api/v1/telemetry/history`: Retorno JSON de eventos cronológicos com provider, profile, duration e timestamp.
- NOT EXECUTED — `git commit` e `git push` (em estrita conformidade com a constituição do Orquestrador).


## 2026-09-15 — Compilação e Instalação Local do Binário Nexus (v1.0.0-beta.1 @ 2b9c956)

- PASS — `make build`: Bundles frontend gerados com sucesso e binário `./nexus` compilado com commit `2b9c956`.
- PASS — `make install LOCAL_BIN=/home/desenvolvedor/.local/bin`: Binário instalado atomicamente em `/home/desenvolvedor/.local/bin/nexus`.
- PASS — `which nexus`: Resolvido para `/home/desenvolvedor/.local/bin/nexus`.
- PASS — `nexus version`: `IAPro Nexus 1.0.0-beta.1 (linux/amd64, go1.25.0) commit 2b9c956 built 2026-09-15T03:22:18Z`.
- PASS — `nexus usage --json`: Retorno estruturado de cotas e provedores funcionando sem anomalias.
- PASS — `curl -sI http://127.0.0.1:13000/`: HTTP 200 OK com novos assets do Web OS servidos.
- NOT EXECUTED — `git commit` e `git push` (em estrita conformidade com a constituição do Orquestrador).



- PASS — `go test -v -run TestUnifiedUsage_AddProfileModal ./internal/tui/...`: 4/4 novos testes unitários aprovados (abertura por tecla `a`, abertura por `enter` em provedor sem perfil, submissão de `ActionAdd` com nome informado e cancelamento por `esc`).
- PASS — `go test ./internal/tui/...`: 100% da suite do TUI aprovada.
- PASS — `go test ./internal/app/...`: 100% da suite do App CLI aprovada, validando despacho de `tui.ActionAdd` para `addCmd`.
- PASS — `npm --prefix web run check:styles`: Conformidade estrita com SCSS Modules e allowlist global.
- PASS — `npm --prefix web run typecheck`: `tsc --noEmit` compilado limpo (0 erros).
- PASS — `npm --prefix web run lint`: ESLint com `--max-warnings=0` aprovado sem erros ou avisos.
- PASS — `npm --prefix web test`: Vitest executou 73 arquivos e 388 testes com 100% de aprovação.
- PASS — `make web-verify`: Todos os 10 gates automatizados aprovados (format, typecheck, lint, stylelint, null-arrays, test, i18n, build, embed-sync, ui-markers). Relatório em `DEV/validation/FRONTEND_LATEST.md`.
- PASS — `make build`: Binário `./nexus` v1.0.0-beta.1 gerado com sucesso.
- PASS — `install -m 755 ./nexus ~/.local/bin/nexus`: Binário instalado no ambiente de execução do usuário.
- NOT EXECUTED — `git commit` e `git push` (em conformidade com as diretrizes do Orquestrador).

## 2026-09-15 — Redesign da Superfície de Uso (UX/UI, Responsividade & Paridade CLI)

- PASS — `npm --prefix web run check:styles`: validação de CSS Modules e conformidade com allowlist de estilos globais.
- PASS — `npm --prefix web run format:check`: 100% dos arquivos formatados segundo regras do Prettier.
- PASS — `npm --prefix web run lint`: ESLint aprovado com 0 erros e 0 warnings (`--max-warnings=0`).
- PASS — `npm --prefix web run lint:styles`: Stylelint aprovado sem nenhuma violação.
- PASS — `npm --prefix web run typecheck`: TypeScript `tsc --noEmit` compilado com 0 erros.
- PASS — `npm --prefix web test`: Vitest executou 73 arquivos de teste e 388 testes com 100% de aprovação (incluindo testes de modelos de uso e paridade i18n).
- PASS — `npm --prefix web run build`: Geração completa de bundles web com Tailwind CSS v4 e esbuild em ~1.3s.
- PASS — `make web-verify`: Todos os 10 gates automatizados aprovados (format, typecheck, lint, stylelint, null-arrays, test, i18n, build, embed-sync, ui-markers). Relatório gerado em `DEV/validation/FRONTEND_LATEST.md`.
- PASS — `go test -v ./internal/control/web/...`: Todos os testes da API de controle Web e endpoints de perfis/recursos aprovados (0 falhas).
- PASS — `make build`: Binário `./nexus` (v1.0.0-beta.1) compilado com sucesso com os novos assets embutidos.
- NOT EXECUTED — `git commit` e `git push` (em estrita conformidade com a constituição do Orquestrador: commits e pushes somente sob ordem explícita do Maestro).

## 2026-09-15 — Limpeza de galhos + pick terminal (HEAD `356f1a3`)

- PASS — `go test ./internal/control/host/ -count=1` (pós-pick e pós-recuperação).
- PASS — `go vet ./internal/control/host/` + `gofmt -l` limpo nos 3 arquivos do pick.
- PASS — `make quality` (frontend 73 arqs/385 testes, version contract `1.0.0-beta.1`).
- PASS — `make build` (binário `./nexus` 20,5M) + `git diff --check`.
- PASS — `make web-verify` 10/10 gates (format, typecheck, lint, stylelint,
  null-arrays, test, i18n, build, embed-sync, ui-markers).
- PASS — loss audit: 12/12 galhos apagados recuperáveis via
  `archive/2026-09-15/*`; `git bundle verify` OK.
- NOT EXECUTED — commit/push dos 5 arquivos de release staged, CI hosted
  same-SHA, `release-proof`/`overnight-soak`/`docs-verify` (exigem SHA
  congelado + Go 1.25.1/covdata).

## 2026-09-14 — Remediação do review pré-main

- PASS — `GOTOOLCHAIN=go1.25.1 make release-proof`: gates locais completos,
  cobertura Go agregada 52,4%, segurança e version contract aprovados;
  `OVERNIGHT_SOAK_EVIDENCE=MISSING` foi mantido como pendência explícita.
- PASS — `go test ./...` e `go test -race ./...` sem falhas ou data races.
- PASS — `make quality`, `make test-e2e` e `make security`.
- PASS — lint frontend com `--max-warnings=0`.
- PASS — `GOOS=windows GOARCH=amd64 go test -c` para `scripts`, `internal/control/web`
  e `internal/control/host`.
- PASS — regressão de persistência do binding `--lead` em Registry reloadado.
- BLOCKED — `make docs-verify`: manifesto visual stale para o worktree não
  commitado; exige novo SHA e evidência visual após congelamento.
- NOT EXECUTED — commit, push, CI hosted same-SHA, rulesets e branch protection.

## 2026-09-14 — CLI supervised sem Lead no teclado

- PASS — `wantInteractiveLead` default false; `--lead` true (case-insensitive); `StripControlFlags` remove `--lead` junto de `--direct`/`--supervised`.
- PASS — `go test ./internal/app/` (flag/strip + suite existente).
- PASS — smoke `nexus codex --yolo` (PTY): runtime `nexus.interactive_lead=false`; **0** agentes novos; `/status` chega ao Codex (autocomplete de slash) sem hang de promoter.
- PASS — smoke `nexus codex --yolo --lead`: label `nexus.interactive_lead=true` + bind Lead; caminho LineShadow preservado.
- PASS — `nexus control list` lista o runtime do atalho; help/completions expõem `--lead`.
- PASS — `make build` + install `~/.local/bin/nexus` (`0.5.0-beta.33`).

## 2026-09-14 — Enter preso em /status (qualquer CLI supervised)

- PASS — `IsImmediateSubmitLine` cobre `/status`, `/model`, `/nexus`, `:help`, vazio; prompts normais não bypassam.
- PASS — `decideInteractiveSubmit` não chama DecideIntent para `/status`; Decide lento estoura 250ms → KeepWithLead; Promote ainda funciona em goal multi-stream.
- PASS — `go test` promotion+app focados (11); binário reinstalado em `~/.local/bin/nexus`.
- UNVERIFIED — smoke manual `nexus codex` → `/status` responde na TUI (requer sessão interativa).

## 2026-09-14 — CLI shortcuts: busy failover + orphan host reap

- PASS — `go test ./internal/app ./internal/control/launcher ./internal/nexus ./internal/control/tui` (350): failover auto cai no próximo perfil; explícito não faz fallback; `ReapOrphanHostsFrom` mata host sem registry e preserva RUNNING.
- PASS — lock exclusivo em `kivergmail` + `nexus codex --yolo`: stderr `Profile codex:kivergmail is busy. Automatically falling back...` e attach em `codex:kiver.omegasistemas` (~8s, TUI YOLO). `nexus codex:kivergmail --yolo` falhou em 159ms sem fallback.
- PASS — `nexus control cleanup` reaped 1 orphan host de teste; 3 RUNNING reais intactos (`agy-06G9ZZ…`, `runtime_06GA0Z…`, `codex-06G9YT…`).
- UNVERIFIED — Windows named-pipe scan of `__control-host` (Linux `/proc` only).

## 2026-09-14 — Rail flicker + terminal recover

- PASS — `useNexusData` só atualiza estado quando o snapshot muda; `resolveProjectSelection` não bounceia para `projects[0]` em poll vazio; outline não re-entra em loading com cache.
- PASS — overlay de Recover só em ERROR/DISCONNECTED/recovering; `CONNECTING` usa indicador leve; WS effect sem dep de `t`.
- PASS — attach prefere `surface.data.runtimeId`; `runtime_changed` faz rebind em `new_runtime_id`; sticky `nextBoundRuntimeId` ignora poll stale.
- PASS — `make web-verify` (FRONTEND_LATEST PASS), testes focados rail/terminal, `make build`, smoke browser: expand estável + Recover Agy conectou Antigravity CLI.

## 2026-09-14 — Codex terminal input

- PASS — `web/src/nexus/terminalInput.ts` shared filter drops focus/CPR/`[i`; `AgentTerminal` and `TerminalPane` use it; mouse/CSI-u/UTF-8/`0x03`/literals forwarded.
- PASS — `internal/control/host` forwards `CmdInput` byte-for-byte; `/nexus stop` never intercepted; `LineShadow` keeps control/paste/OSC/CPR out of prompt.
- PASS — `CODEX_TUI_DISABLE_KEYBOARD_ENHANCEMENT=1` in direct adapter and supervised spec/driver.
- PASS — rebuilt `/home/desenvolvedor/.local/bin/nexus` from `1b840ca`; `nexus version` `1b840ca`, `go version -m` module `github.com/IAPro-Community/nexus`.
- PASS — focused web `terminalInput.test.ts` (10), Go race (`host`, `promotion`, `driver`, `spec`), `go test ./...`, `make quality`, `make build`, `git diff --check`.
- UNVERIFIED — manual Web/Desktop + `nexus codex` acceptance (no mouse `[i`/`[I`/CSI residue; common keys no interrupt; explicit `0x03` interrupts; literals intact).

## 2026-09-14 — Codex autonomous launch compatibility

- PASS — Codex autonomous argument regression: approval/sandbox flags are
  placed before `exec` so Codex 0.154.0 accepts the command.
- PASS — Codex reviewer argument contract: read-only sandbox and no-approval
  flags are placed before `exec`; provider contract golden updated.
- PASS — targeted race tests and `make quality`; alternate Go 1.25.1
  `make release-proof` completed all local gates.
- PASS — authenticated Mission `run_06G9VJV1K6J649PN2EMEHR1EMG` routed to
  `codex:kivergmail`, executed the implementer in a dedicated worktree,
  received an approved verdict from a distinct read-only Codex reviewer, and
  completed package plus global verification as `COMPLETED_VERIFIED`.

## 2026-09-13 — P0/concurrency and release closure refresh

- PASS — `make attention-e2e`, `make overnight-smoke` and
  `make overnight-soak DURATION=45m` on the current worktree.
- PASS — `GOTOOLCHAIN=go1.25.1 make release-proof` completes all local gates
  with aggregate coverage at 52.4%; the default Go 1.25.0 installation still
  lacks `covdata` and is recorded as an environment-only block.
- PASS — authenticated Codex Mission `run_06G9VJV1K6J649PN2EMEHR1EMG`
  completed with a distinct read-only reviewer and durable package/global
  verification evidence (artifacts in
  [`validation/current/real-provider-mission/`](validation/current/real-provider-mission/)).
- BLOCKED — `make docs-verify` still sees a stale visual manifest for
  uncommitted frontend changes.
- NOT EXECUTED — push, hosted same-SHA CI, rulesets and branch protection;
  these require explicit maestro authorization.

## 2026-09-13 — Fase A promoção adaptativa

- PASS — `internal/nexus/promotion` cobre Enter retido, UTF-8/backspace,
  ESC/CSI/OSC, CPR, bracketed paste, controles e OFF passthrough.
- PASS — CLI attach e Web terminal integram `KEEP_WITH_LEAD`, `ASK` e
  `PROMOTE`; Web expõe confirmação `promotion_answer`.
- PASS — `go test ./... -count=1`, `go test -race` nos pacotes tocados,
  `go vet ./...`, `make quality` e `git diff --check`.
- UNVERIFIED — Mission com providers autenticados, CI hosted same-SHA e
  soak de oito horas; nenhum push ou branch protection foi executado.

## 2026-09-13 — Fase 0 pós PRODUCTION_NO_GO

- Scope: código apenas (falso sucesso / Maestro / Mission PATCH / quota /
  launcher / installers / CI key gate). **Não** overnight, **não** CI hosted,
  **não** Mission autenticada.
- PASS — `make quality`; `go test -race` em store/nexus/runner/quota/launcher/
  release/sign-update-manifest; smoke isolado (`maestro_mode=OFF`,
  `nexus run` → strict admission, sem wording “quota/rate limit”).
- PASS (contrato) — CI desktop Linux/Windows/macOS falham se
  `NEXUS_UPDATE_PUBLIC_KEY` vazia; installers desktop recusam
  `desktop-checksums.txt` unsigned.
- BLOCKED / NEXT — congelar SHA (commit); humano provisiona Ed25519 em
  `beta-signing` / `vars.NEXUS_UPDATE_PUBLIC_KEY`; só então push e CI same-SHA.
- UNVERIFIED — overnight 8h, Windows/macOS nativos same-SHA, Mission
  `COMPLETED_VERIFIED` autenticada, red team no SHA novo.

## 2026-09-13 — Current local closure audit

- Candidate observed: `eed65e5a7e46adc896165c94accb7fc73fc6750f`; worktree was
  not frozen, so no release certification is asserted.
- PASS — `go test ./... -count=1`, `go test -race ./... -count=1`, `go vet
  ./...`, `make lint-go`, `make quality`, `make security`, `make build`,
  `make build-desktop-wails`, `make web-verify`, and
  `bash scripts/verify-update-gate.sh`.
- PASS — Go/browser regressions preserve PTY bytes including ESC/OSC/kitty,
  UTF-8 and literal `/e[...]` or `\\e[...]` provider text.
- BLOCKED — `make docs-verify` because the visual manifest is stale for
  uncommitted frontend changes.
- UNVERIFIED — authenticated Mission evidence, production updater key
  provisioning, native Windows/macOS/NSIS, hosted same-SHA browser/release
  matrix, and eight-hour overnight certification.

## 2026-09-13 — Fase B revisão/remediação

- PASS — ciclo canônico Planner → Builder → Reviewer (`CHANGES_REQUESTED`)
  → remediação com finding novo → `APPROVED` → Verifier sem write turn.
- PASS — ledger distingue quatro identidades e termina sem findings abertos;
  `make overnight-smoke` executa o teste.
- BLOCKED — `make docs-verify` exige manifesto visual renovado para as
  alterações frontend não commitadas; nenhuma regeneração foi feita.
- BLOCKED — `make docs-verify` still requires a refreshed visual manifest for
  uncommitted frontend changes; no manifest regeneration was performed.

## 2026-09-13 — Mission Teams validation

- PASS — full Go tests, full race suite, `go vet`, security, build, desktop
  build, E2E, Attention E2E and bounded overnight smoke.
- PASS — canonical deterministic Planner → Builder → Reviewer → remediation →
  Verifier test and direct-task anti-overprocessing coverage.
- PASS — structured finding identity/deduplication/resolution, durable phase
  state, Flow/WorkPlan round-trip and desired-vs-actual routing preference.
- FAIL / ENVIRONMENT — `make coverage` and `make release-proof` stop because
  the active Go 1.25 toolchain lacks `covdata`.
- FAIL / CONCURRENT WORKTREE — latest `make web-verify` reports formatting in
  unrelated `web/src/app/NexusSplashScreen.tsx`; the Mission Teams surface
  itself passed typecheck, lint, styles, tests and build.
- UNVERIFIED — authenticated real-provider Mission, provider failover proof,
  native Windows/macOS and eight-hour overnight certification.
- Report: [`validation/current/MISSION_TEAMS_REPORT.md`](validation/current/MISSION_TEAMS_REPORT.md).

## 2026-09-13 — Production GO/NO-GO red team

- Verdict: `PRODUCTION_NO_GO` / `CERTIFICATION_INVALID_FOR_CURRENT_HEAD`.
- Candidate executable SHA: `e53f8352e4c3647632ebac7877cf0a6a3bd62647`.
- PASS (local, this session): `make quality`, `go vet`, `make security`,
  `make docs-verify`, `make build`, `go test -race ./...` (1079/65).
- PASS-but-not-soak: `make overnight-smoke` 0.243s.
- FAIL: overnight 0h abort; no same-SHA CI; ancestor CI E2E failures;
  Windows/macOS native; updater trust root; authenticated Mission;
  Maestro default ASSIST; UNKNOWN quota allocation; Mission PATCH complete.
- Evidence: `DEV/validation/production-go-no-go/FINAL_REPORT.md`.

## 2026-09-13 — Overnight production certification

- FAIL / ABORT — precondition `production-finalization/FINAL_REPORT.md` missing.
- FAIL / ABORT — verdict `READY_FOR_OVERNIGHT_CERTIFICATION` not present in repo.
- FAIL / ABORT — HEAD `e53f8352e4c3647632ebac7877cf0a6a3bd62647` is not a certified overnight candidate.
- NOT RUN — campaigns A–F, 8h soak, recovery, provider failover, red team.
- Evidence: `DEV/validation/overnight-production-certification/FINAL_REPORT.md`.

## 2026-09-12 — Capability review intensive

- PASS — CLI JSON: doctor, security, control doctor, providers, profiles, version.
- PASS — `make security` (govulncheck clean).
- PASS — focused tests after fixes: web, codex, nexus, flags, update; `make lint-go` clean.
- PASS — TunnelHost ⇒ `IsTunnelActive` regression test.
- PASS — providers advertise CrossAccountResume only for Codex after honesty fix.
- PASS — follow-up: official cloudflared 2026.8.2 checksums, Darwin `.tgz` extract,
  tunnel `OnExit` disarms auth, `--effort` preserves native `-c`, AGY `-p`→DIRECT,
  supervised Codex bootstrap calls `Prepare` (CrossAccountResume seed).
  Retest: `go test ./internal/control/web ./internal/control/flags ./internal/app ./internal/control/driver ./internal/core/provider/adapters/codex -count=1`.
- SKIPPED — Claude CLI OAuth expired; Gemini CLI client unsupported.
- UNVERIFIED — interactive `/resume` cross-account and live mid-turn Codex TUI.
- DEFERRED — Claude/OpenCode Usage file-stub honesty; developer-preset credential exposures;
  TLS on private `--remote`.

## 2026-09-12 — Auth follow-up (desktop + WS query tokens)

- PASS — `/api/v1/desktop/bootstrap` requires pre-provisioned desktop bearer (Origin alone → 401).
- PASS — WS `?token`/`?session` accepted only on loopback listen; rejected on private `--remote`
  and while tunnel active (`TestWebSocketQueryTokenRejectedOnPrivateRemote`).
- PASS — frontend omits WS query token outside loopback (`shouldAttachWebSocketQueryToken`).
- PASS — `go test ./internal/control/web -count=1`; focused web vitest for agent terminal + networkHost.
- PASS — `TestVerifyCloudflaredChecksumUsesPlatformPin` (Darwin sidecar path covered).

## 2026-09-12 — Codex CrossAccountResume

- PASS — `go test ./internal/core/provider/adapters/codex ./internal/conversation ./internal/control/flags -count=1`.
- PASS — `TestAdoptSessionFromSiblingProfile` copies sibling rollout + index
  into destination canonical sessions and marks cross-account.
- PASS — `TestPrepareSeedsSiblingSessionsForPicker` seeds sibling IDs into
  destination `session_index.jsonl` during Prepare.
- PASS — `TestForeignAccountRolloutIgnoredForQuota` and
  `TestRolloutBelongsRejectsMismatchedAccountID` keep GetUsage from inheriting
  foreign resume artifacts.
- UNVERIFIED — interactive `nexus codex:kivergmail` `/resume` listing of
  omegasistemas threads and live `nexus usage` attribution on account
  `9cba8371-...` (requires local authenticated Codex TUI).

## 2026-09-12 — Mission evidence isolation

- PASS — two persisted Missions in the same project receive only their own
  validation entries from the shared canonical stream.
- PASS — the complete hash chain is verified before the per-Mission filter;
  invalid or missing `run_id` metadata fails closed (`TestRunApplicationRejectsMissionEvidenceWithoutRunID`).
- PASS — `TestRunApplicationProjectsCompleteMissionEvidenceBeyondDefaultPage`
  projects 101 entries without inheriting the bounded 100-entry list page.

## 2026-09-12 — Nexus Codex TUI lock / flag compatibility

- PASS — `go test ./internal/core/provider/adapters/codex ./internal/control/flags ./internal/control/driver ./internal/control/host ./internal/profile -count=1`.
- PASS — `go test ./internal/core/provider/adapters/codex -race -count=1`.
- PASS — `go vet` on the touched packages; focused `Quota|Monitor` Nexus tests.
- PASS — TUI lock blocks `runAppServerRateLimits` / `GetUsage` app-server spawn;
  rollout windows still returned; `thread_history` symlink untouched on usage path.
- PASS — Codex `-c`/`-p` pass through; `--continue` → `resume --last`;
  `--print` → `exec`; `--effort` → `-c model_reasoning_effort=...`.
- PASS — Prepare creates canonical `sessions` + `config.toml` only (no second
  `.codex/sessions` write tree).
- PASS — legacy `.codex/config.toml` is migrated before canonical defaults are
  appended; the regression test preserves the legacy model setting.
- PASS — profile preparation waits for an active per-home TUI lock before
  touching configuration/session artifacts.
- PASS — E2E profile import resolves the real host home when `HOME` points at an
  isolated provider home; explicit source override precedence is covered.
- UNVERIFIED — live authenticated `nexus codex` mid-turn interrupt / `model:
  loading` reproduction after the fix (requires interactive provider session).

## 2026-09-12 — Canonical validation evidence projection

- PASS — `go test ./internal/nexus ./internal/control/web -count=1`.
- PASS — `RunApplicationService.ValidationEvidence` reads the existing
  append-only Mission stream, verifies its hash chain before projection and
  returns explicit empty/no-chain state when no stream exists.
- PASS — the projection test closes and reopens the same SQLite store, then
  reloads the run, stream, entry and verified chain successfully.
- PASS — Codex TUI lock tests cover non-blocking ownership, app-server rate
  limit suppression, session migration safety and canonical home preparation.
- PASS — Web route `GET /api/v1/runs/{id}/validation-evidence` exposes that same
  projection; no second ledger or report store was introduced.
- PASS — Web client typed method `getRunValidationEvidence` and its transport
  test are green; frontend typecheck and build pass.
- UNVERIFIED — no authenticated Mission produced a durable production stream
  in this campaign, so this verifies the projection contract only.

## 2026-09-12 — Final closure continuation after routing/guidance integration

- PASS — `go test ./... -count=1`.
- PASS — `go test -race ./... -count=1`.
- PASS — `go vet ./...` and `git diff --check`.
- PASS — `make security`, `make build`, `make build-desktop`.
- PASS — `make quality` (aggregated formatting, lint, staticcheck, Go tests,
  frontend tests and version consistency). One existing ESLint warning at
  `web/src/nexus/AgentTerminal.tsx:218` is non-blocking.
- PASS — `make web-verify` (format, typecheck, lint, stylelint, null-array,
  tests, i18n, build, embed-sync and UI markers).
- PASS — `./nexus doctor --json` at `2026-09-12T03:02:22Z`; desktop shell is
  correctly reported as `SKIPPED`, not PASS.
- PASS — focused AGY/runtime hardening tests: expired-token quota probes fail
  closed and no-browser helper paths do not open external OAuth routes.
- PASS — task requirements now carry bounded generic `ExecutionGuidance` into
  prompt compilation; persisted routing decisions project canonical Skill refs
  and Maestro guidance refs only when an actual source/reference is present,
  including selected Skill source/version/hash/reason provenance.
- PASS — the local autopilot contract now exercises package/global recorder
  integration into `ValidationEvidenceStream`, chain verification and
  Git-SHA-bound `VERIFIED` entries. Latest ephemeral test stream was sequence 2;
  it is not a production Mission stream.
- PASS — Mission evidence captures bounded Go/OS/arch metadata and Node plus
  package-manager versions when applicable, using fixed no-shell probes with
  a two-second timeout.
- PASS — E2E harness now supports an explicit empty stable root for providers
  that reject temporary credential homes; focused root-safety tests pass.
- UNVERIFIED — Codex remained at `model: loading` even with stable root;
  AGY reached the runtime but reported `not signed in`. No real provider
  marker or authenticated Mission evidence was promoted.
- UNVERIFIED — authenticated Nexus provider Mission, durable production
  evidence stream, live failover/escalation/handoff, Windows/macOS and
  overnight acceptance remain unavailable.

## 2026-09-12 — Final closure local autopilot continuation

- PASS — `go test ./... -count=1` after the local autopilot acceptance test.
- PASS — `go test -race ./... -count=1`.
- PASS — `go vet ./...` and `git diff --check`.
- PASS — `TestLocalAutopilotContractTraversesDiscoveryRoutingSkillsAndVerification`:
  bounded discovery → `DIRECT` → Builtin Skill → task-aware model → Mission
  Runner → `COMPLETED_VERIFIED`.
- PASS — SQLite restart reload of `RoutingDecisionJSON` and durable routing
  report projection.
- PASS — persisted routing decisions now include Agent score/confidence/reason
  and selected account scope in addition to provider/profile/model.
- Release remains `NO-GO`: authenticated provider Mission, live failover/
  handoff, native Windows/macOS and overnight evidence are unavailable.

## 2026-09-11 — Codex frescor + TUI Contas & Quotas

- PASS — `go test ./internal/core/provider/adapters/codex ./internal/core/quota ./internal/profile ./internal/tui ./internal/control/host -count=1`.
- PASS — host same-account ingest + adopt; parser aceita qualquer evento com `rate_limits.primary`; evento velho → `ESTIMATED`.
- PASS — `AvailabilityLabel` UNKNOWN → `SEM DADOS` (nunca DISPONIVEL); 5h=0 → `QUOTA ESGOTADA`.
- PASS — last-known Codex aceita bump de `IdentityVersion` (email → `chatgpt_account_id`) com mesmo `AccountID` durável.
- PASS — TUI: chrome compacto (`usageChromeLines=6`), colunas sem MODELO, STATUS `OK`/`ESGOTADA`/`SEM DADOS`/`OFF` cabem em width 80/132/160.
- PASS — `SessionHost.Stop`/`Terminate` disparam `RefreshUsageSnapshot` async para codex/agy.
- PASS — `nexus usage --json` pós-rebuild: `codex:kiver.omegasistemas` LIVE; `codex:kivergmail` ESTIMATED com last-known (rollout isolado tinha `primary:null` do Codex — sem inventar LIVE).
- NOTE — cota LIVE da gmail exige sessão isolada que grave `rate_limits.primary` (não só splash com primary null).

## 2026-09-11 — Native Skill contract transport continuation

- PASS — `go test ./internal/nexus/... -count=1` after adding canonical
  `SkillIDs` to WorkPlan, Flow, runner packages and ContextCapsule.
- PASS — builtin `coding`/`testing` resolve with Maestro unavailable; unknown
  IDs reject deterministically and legacy/generic packages can coexist.
- PASS — the actual execution freeze path accepts a real project plan with
  builtin `SkillIDs` while Maestro is offline and preserves compatibility aliases.
- PASS — `go test ./... -count=1` and `go test -race ./... -count=1` after
  correcting handoff receipts and reconciling latest Codex/TUI contracts.
- PASS — `go vet ./...`, `gofmt` cleanliness and `git diff --check`.
- PASS — `make web-verify`, `make build`, `make build-desktop`,
  `git diff --check` and repository-wide `gofmt` cleanliness.
- Release remains NO-GO for missing authenticated Mission/provider/platform
  evidence.

## 2026-09-11 — Codex quota attribution by chatgpt_account_id + isolated sessions

- PASS — `go test ./internal/core/provider/adapters/codex ./internal/core/provider/adapters/agy ./internal/core/scheduler ./internal/profile ./internal/core/quota ./internal/tui ./internal/app`.
- PASS — e-mails no texto do rollout **não** roubam atribuição; no máximo um perfil reivindica cada rollout host.
- PASS — `FetchedAt` vem do evento `token_count`; `resets_at` no passado vira `window rolled over` e não conta como esgotado.
- PASS — AGY com `refresh_token` permanece autenticado (`Token refresh pending`) e o probe de quota pode rodar com `BROWSER=false`.
- PASS — `nexus usage --json` após rebuild: `codex:kiver.omegasistemas` LIVE com 5h/weekly alinhados ao `/status` Codex (reset weekly `05:35 on 15 Sep`); `codex:kivergmail` UNKNOWN com erro `aguardando primeira sessão isolada desta conta` (esperado até a primeira sessão isolada).
- PASS — symlinks `sessions` → `~/.codex/sessions` migrados para diretórios reais por perfil no `GetUsage`/`Prepare`.
- PASS — scheduler prefere conta Codex com capacidade sobre 5h esgotado (`TestCodexExhaustedFiveHourLosesToHealthyAccount`).

## 2026-09-11 — Codex/CSI-u no terminal Nexus

- PASS — `go test ./internal/control/driver ./internal/core/provider/adapters/codex ./internal/runtime`.
- PASS — `gofmt` nos arquivos Go alterados e `git diff --check`.
- PASS — o driver supervisionado injeta
  `CODEX_TUI_DISABLE_KEYBOARD_ENHANCEMENT=1`; o adapter direto usa a mesma
  proteção.

## 2026-09-11 — Evolution corrective closure (current working tree)

- PASS — focused Go regression: `internal/nexus`, `internal/core/scheduler`,
  `internal/control/web`, `internal/control/handoff`.
- PASS — natural-language classification covers React, Go REST, Kubernetes,
  security, review and complex ecommerce; classified requirements persist on
  generated Flow steps.
- PASS — AgentMatcher no longer treats provider resource gates as Agent
  personality; generic `implementer` labels no longer erase specialized task
  roles.
- PASS — same-provider handoff preserves Agent/Project identity and reports
  `NATIVE_RESUME_UNVERIFIED` without provider-level confirmation; cross-provider
  context handoff is labeled `CONTEXT_HANDOFF`.
- PASS — `nexus run "<goal>"` dispatches through Flow, AgentMatcher,
  ResourceScheduler and MissionRunner while provider-native `nexus run <provider>`
  remains compatible.
- PASS — scheduler tie-breaking is deterministic by profile name.
- PASS — `make quality`, `make security`, `make build`, `make web-verify`,
  `go vet ./...` and `make lint-go` on the corrected tree.
- PASS — `make test-e2e` (terminal, protocol, host and web race scenarios).
- UNVERIFIED — `make docs-verify` rejects the stale visual manifest because the
  Web change is intentionally uncommitted; refreshing that manifest requires a
  committed source SHA or an explicit release commit.
- UNVERIFIED — full Go race completion, authenticated PTY/failover E2E, live
  providers, and native Windows/macOS execution; see final validation report.

## 2026-09-10 — Gates de format/lint alinhados

- PASS — `make format-check` usa o Prettier local e verifica TypeScript, CSS,
  SCSS e JSON.
- PASS — `make lint-styles` verifica CSS e SCSS.
- PASS — `make lint-frontend` usa o ESLint local; permanece apenas o warning
  preexistente de diretiva não utilizada em `NexusWorkspaceApp.tsx`.
- PASS — `.lintstagedrc.json` usa binários locais e inclui SCSS.

## 2026-09-10 — Fechamento dos últimos caminhos de quota

- PASS — AGY só persiste usage live com `AccountScope` verificável; arquivos
  legados sem identidade permanecem não atribuídos até refresh autenticado.
- PASS — `BatchFetch` e seleção de modelo AGY não leem/escrevem cache de quota
  sem escopo; runtimes carregam o escopo quando o perfil registrado o fornece.
- PASS — monitor de quota associa runtime afetado por escopo exato quando
  disponível, evitando colisões entre contas do mesmo provider/perfil.
- PASS — perfis pendentes/sem identidade mantêm apenas o identificador local
  reservado; `AccountScope.Verifiable()` só fica verdadeiro após identidade
  autenticada, impedindo cache e routing atribuíveis antes do login.
- PASS — `go test ./...` após o fechamento.

## 2026-09-10 — Review corrective pass

- PASS — `go test ./...` após as correções.
- PASS — `go test -race ./...` (processo concluído sem detector de corrida).
- PASS — `go vet ./...`.
- PASS — `npm --prefix web run typecheck`, testes Web (320/320), build e
  Prettier nos arquivos Web alterados.
- PASS — `git diff HEAD --check`.
- NOT VERIFIED — execução nativa Windows/macOS e Cloudflare real; o tunnel
  recebeu correção de lifecycle e readiness, mas não foi iniciado contra uma
  instalação real de `cloudflared` nesta sessão.

## 2026-09-10 — AccountScope e isolamento de estado

- PASS — `go test ./internal/core/model ./internal/core/quota
  ./internal/core/cooldown ./internal/profile ./internal/control/events
  ./internal/nexus`.
- PASS — regressões A/B: cache de quota e cooldown da conta A não são visíveis
  para a conta B; troca de credencial preserva `account_id` e incrementa
  `identity_version`.
- PASS — `go test -race ./...`.
- PASS — `git diff --check`.
- NOT VERIFIED — registro TUI/CLI de instalação não registrada e execução nativa
  Windows/macOS permanecem fora deste slice.

## 2026-09-10 — Registry progressivo de CLIs

- PASS — `InstallationRegistry` separa descoberta de binário do registro de
  conta e persiste `installations.json` com permissões restritas.
- PASS — `providers status --json` expõe estado de instalação/registro.
- PASS — `providers register` cria perfil isolado e permite adiar autenticação.
- PASS — testes de contrato e `go test -race` nos pacotes alterados.
- PENDENTE — integração equivalente na TUI/Web e modo `UNMANAGED_EPHEMERAL`.

## 2026-09-10 — Integração Web/TUI

- PASS — API de providers retorna estado de instalação/registro e aceita
  registro de perfil via POST.
- PASS — TUI exibe Providers separadamente e registra o item selecionado como
  `PENDING_AUTH` sem copiar credenciais.
- PASS — cliente Web tipado expõe listagem e registro.
- PASS — `go test -race ./...` e `npm --prefix web run typecheck`.
- PASS — `SaveUsageForExecution(..., managed=false)` garante que execuções
  efêmeras não persistam usage; o wiring de lançamento com HOME temporário
  permanece pendente.

## 2026-09-10 — Correção de uso compartilhado entre contas Codex

- PASS — `go test ./internal/core/provider/adapters/codex ./internal/profile
  ./internal/core/quota ./internal/nexus -count=1`.
- PASS — `go vet` nos mesmos pacotes.
- PASS — regressão cobre perfis distintos apontando por symlink para o mesmo
  `~/.codex/sessions`; apenas a conta do host recebe o rollout LIVE.
- PASS — `nexus usage --json` foi executado localmente; a resposta manteve
  `profile_id`, `account`, `status` e `source` por perfil, com fallback
  `ESTIMATED` quando não há rollout atribuível.
- PASS — `git diff --check`.
- NOT VERIFIED — execução nativa Windows/macOS; esta correção foi verificada
  no Linux.
- CONDITIONAL — `go test ./...` foi tentado, mas o sandbox bloqueou sockets
  Unix/TCP e escrita em `/home/.../checkpoints`; falhas ocorreram em testes
  de host/protocol/web/update/core lifecycle fora da área alterada. Os testes
  focados do domínio passaram.

## 2026-09-10 — Composer application boundary and context propagation

- PASS — TDD RED confirmou que Composer ignorava contexto cancelado; após a
  correção, `TestComposerOperationsRejectCanceledContext` passou cobrindo
  criação, listagem, leitura, turno, skill, finalização e resolução.
- PASS — `go test ./internal/nexus ./internal/control/web`.
- PASS — `make quality-full`: Web 62 arquivos / 315 testes; Go completo com
  race/vet; lint; build; security (`No vulnerabilities found`).
- WARNING PRE-EXISTING — ESLint mantém um warning de dependência ausente em
  `web/src/app/NexusWorkspaceApp.tsx`; nenhum erro novo.
- NOT VERIFIED — execução nativa em Windows/macOS; esta fatia foi verificada
  no Linux.
- PASS — smoke não destrutivo: `go run ./cmd/nexus --help` e `go run
  ./cmd/nexus doctor` retornaram exit 0; o diagnóstico listou os providers
  instalados e manteve estados não verificáveis como WARN/SKIPPED.

## 2026-09-10 — WorkPlan application boundary

- PASS — `go test ./internal/nexus ./internal/control/web` após extrair CRUD
  e revisões para `internal/nexus/plan_application.go`.
- PASS — `make quality-full`: suíte Web com 62 arquivos / 315 testes; testes
  Go completos incluindo race; `go vet`; lint; build; security (`No
  vulnerabilities found`).
- WARNING PRE-EXISTING — ESLint mantém um warning de dependência ausente em
  `web/src/app/NexusWorkspaceApp.tsx`; sem erros novos.
- NOT VERIFIED — execução nativa em Windows/macOS; esta etapa foi verificada
  no Linux.

## 2026-09-08 — Project Shell IPC timeout

- PASS — teste de fallback do ShellDriver com `SHELL` inválido.
- PASS — `go test ./internal/control/driver ./internal/control/web ./internal/nexus`.
- Causa confirmada nos logs: `/usr/bin/zsh` não pôde ser executado pelo
  SessionHost e o handler anterior convertia o erro em `409`.
- PENDENTE — smoke real após reiniciar o processo `nexus web`; o processo atual
  foi iniciado antes da recompilação.

## 2026-09-08 — Rail inteligente e gestão de projetos

- PASS — `cd web && bun run typecheck`.
- PASS — `cd web && bun run lint:styles` e `bun run check:styles`.
- PASS — `cd web && bun run test`: 62 arquivos / 313 testes.
- PASS — `cd web && bun run build`.
- PASS — `make quality` (inclui lint Go, testes Go e gates frontend); ESLint
  manteve somente o warning preexistente de hook em `NexusWorkspaceApp.tsx`.
- PENDENTE — screenshot/browser visual específico do rail nos cinco breakpoints;
  a implementação foi revisada estaticamente, mas nenhum harness autenticado foi
  executado nesta sessão.

## 2026-09-07 — Deep review fixes (commit 059bb5c)

- `go test -count=1 ./...` — PASS (all packages)
- `go vet ./...` — PASS
- `cd web && bun run typecheck` — PASS
- `cd web && bun run lint` — PASS (1 pre-existing warning)
- `cd web && bun run lint:styles` — PASS
- `cd web && bun run check:styles` — PASS
- `cd web && bun run test -- --run` — PASS (62 files, 313 tests)
- `make quality` — PASS
- `make security` — PASS (no vulnerabilities)
- `make build` — PASS (nexus v0.5.0-beta.33)
- `git diff --check` — PASS
- Commit: `059bb5c` (29 files, +1062/-271)

## 2026-09-07 — Preparar tarefa

- PASS — `npm run verify` (10/10 gates), `npm run build` e 311 testes Vitest.
- PASS — `go test ./...`, `go vet` afetado, typecheck, lint, format, stylelint,
  allowlist e `git diff --check`.
- PASS — validação visual/Axe específica do novo diálogo nos cinco breakpoints
  registrada na seção seguinte.

## 2026-09-07 — Visual/Axe do diálogo de preparação

- PASS — `node web/scripts/task-preparation-visual-verify.mjs`.
- PASS — screenshots em 320×568, 390×844, 768×1024, 1024×768 e 1440×900.
- PASS — ausência de overflow horizontal, navegação por teclado e Axe sem
  violações `serious`/`critical`.

## 2026-09-07 — Browser hardening e bootstrap persistido

- PASS — `timeout 180 node web/scripts/e2e-hardening-verify.mjs`; seis
  breakpoints, deep-links, Axe, Settings/ARIA e density.
- PASS — harness atualizado para resolver o bootstrap por `nexus web url`, sem
  exigir token impresso pelo servidor.

`make docs-verify` permanece **CONDITIONAL** neste worktree: o verificador
rejeita corretamente o manifesto visual ancorado em `2358618` enquanto há
alterações visuais não commitadas. A âncora só deve ser atualizada junto com um
novo SHA e screenshots correspondentes.

## 2026-09-07 — Verificação same-SHA de evidência visual

- `scripts/docs-verify.mjs` também inspeciona alterações staged e unstaged nos
  caminhos visuais; não é permitido certificar screenshots de um candidato
  imutável enquanto o worktree contém mudanças locais.
- `make docs-verify` falha de forma esperada no checkout atual, identificando
  o manifesto em `23586183...` e os paths dirty. Isso é um bloqueio honesto,
  não uma falha de teste a ser mascarada.

## 2026-09-07 — Resume-first local slice

- PASS — `overviewResumeModel.test.ts`: prioridade Needs You → ativo →
  recuperável → recente, filtragem por projeto e associação ao agente.
- PASS — `bun run test` (62 arquivos / 313 testes), `bun run typecheck`,
  `bun run lint:styles`, Prettier e build Web.
- PASS — `node web/scripts/e2e-hardening-verify.mjs` após a mudança; os seis
  breakpoints e Axe continuam verdes.
- CONDITIONAL — o painel usa runtimes/agentes já carregados; runs históricos de
  missão ainda não são propagados ao Overview e precisam de E2E de retorno.
- PASS — o hardening E2E passou a verificar explicitamente
  `[aria-labelledby="overview-resume-title"]` no Overview.

## 2026-09-07 — Composer permissões por destino

- `cd web && bun run typecheck` — PASS.
- `cd web && bun run test -- --run src/features/work` — PASS (10 arquivos,
  40 testes), incluindo Composer `MISSING` editável e destinos bloqueados.
- `cd web && bun run lint && bun run lint:styles && bun run check:styles` — PASS
  (apenas warning preexistente de dependência de hook em `NexusWorkspaceApp`).
- `cd web && bun run build` — PASS.
- `node web/scripts/build.mjs` sincronizou `web/dist` com o bundle embutido;
  `go test ./...` — PASS.
- `go test ./internal/nexus/runner -run 'Test(OvernightAcceptanceSandbox|RemediationPersistsStrategyChangeBeforeRetry|NeedsHumanContractIsStructuredAndDurable)'` — PASS; sandbox determinístico cobre plano paralelo, receipt de dependência, falha injetada, remediação e DoD global.
- `make quality` — PASS; frontend 61 arquivos/311 testes e `golangci-lint` sem issues após corrigir a mensagem de erro capitalizada em `internal/nexus/maestro.go`.

## 2026-09-07 — Correção do bootstrap de autenticação Web

- `nexus web` + `curl` em processo real — PASS: fragmento de bootstrap trocado
  por cookie; `/api/v1/session` retornou `authenticated=true` e CSRF válido.
- `go test ./internal/control/web -run 'TestServerBootstrapURLKeepsTokenInFragment|TestProvidersDocsCaptureUsesSyntheticInventory|TestServer_BootstrapAndAuth'` — PASS.
- `npm --prefix web run test -- --run src/api.test.ts` — PASS, incluindo
  consumo do fragmento e limpeza via `history.replaceState`.
- `npm --prefix web run typecheck` — PASS; `make build` — PASS.

## 2026-09-07 — Higiene de mídia documental

- `npm --prefix web run docs:capture` — PASS em fixture sintética isolada; shell
  real validado por round-trip do marcador `__NEXUS_DOCS_TERMINAL_OK__`.
- `go test ./internal/control/web -run 'TestProvidersDocsCaptureUsesSyntheticInventory|TestServer_BootstrapAndAuth'` — PASS.
- `node scripts/docs-verify.mjs` — PASS; manifesto com VIS-001…VIS-011,
  classificação `SYNTHETIC` e rejeição do cenário `real-local-bootstrap`.
- Inspeção visual — PASS para terminal, providers, workspace e Direct; sem
  projetos, paths de usuário, credenciais ou versões reais de providers.
- `git diff --check` continua apontando whitespace em bindings Wails já
  modificados por outra alteração do worktree; não foi alterado nesta tarefa.

## 2026-09-07 — Review closure local

- `npm run verify` — PASS, 10/10 gates; 61 arquivos Vitest / 310 testes.
- Browser E2E — PASS: bootstrap/API readiness, Overview → Terminais, Axe,
  deep-links, 320/390/768/1024/1280/1440px, accordion e density delta.
- `go test ./...` — PASS; `go vet ./...` — PASS.
- `make docs-verify` — PASS com manifest VIS-001…VIS-011.
- `make build-desktop-wails` — PASS com Wails Linux production + `webkit2_41`.
- `VIS-011` — PASS visual em janela Wails real, com Core Web isolado e captura
  da tela de boas-vindas funcional; captura não é mock.
- `git diff --check` — PASS.
- `go run github.com/goreleaser/goreleaser/v2@v2.18.0 release --snapshot --clean`
  — PASS; archives, DEB/RPM packages and checksums generated locally.
- Pendentes obrigatórios para GO: execução nativa Windows/macOS, snapshot
  GoReleaser, CI em SHA único após integração com `origin/main` e regeneração
  do publication report nesse SHA. Nenhum commit/push foi feito.

## 2026-09-07 — Correções iniciais de desempenho Web/Desktop

- `npm --prefix web run verify` — PASS, 10/10 gates.
- `go test ./...` — PASS.
- `go test -race` dos pacotes Desktop/Web/Terminal/Host — PASS.
- `go vet ./...` — PASS.
- `make build-desktop-wails` — PASS em produção com `webkit2_41`.
- `git diff --check` — PASS após restaurar bindings gerados automaticamente.
- Benchmark comparativo e smoke nativo de performance — PENDENTES.

## 2026-09-07 — Plano de paridade de desempenho Web/Desktop

- Artefato `.omx/plans/desktop-web-performance-parity.md` criado e inspecionado.
- Referências principais conferidas em `cmd/nexus-desktop/main.go`,
  `web/src/platform/desktopBridge.ts`, `web/src/api.ts`,
  `web/src/app/NexusWorkspaceApp.tsx`, `web/src/nexus/AgentTerminal.tsx` e
  `web/src/features/work/FlowCanvas.tsx`.
- `git diff --check -- .omx/plans/desktop-web-performance-parity.md` — PASS.
- Nenhum benchmark foi executado e nenhuma causa foi declarada confirmada.

## 2026-09-07 — Execução Luna P0/P1 e fundação de continuidade

- `go test -count=1 ./...` — PASS.
- `go vet ./...` — PASS.
- `cd web && bun run verify` — PASS, 10/10 gates; a execução anterior foi
  corrigida formatando `web/src/nexus/api.ts`.
- `go test ./internal/app ./internal/control/handoff ./internal/nexus -count=1`
  — PASS após adicionar launch supervisionado, checkpoint Maestro schema 4 e
  lease do quota monitor.
- `git diff --check` — PASS antes das alterações atuais; repetir no gate final.
- Cross-platform native runtime — PENDENTE; cross-build não substitui Windows
  ConPTY/Named Pipe nem macOS PTY/race.

## Evidência de cobertura de quota — 2026-09-07

- `go run ./cmd/nexus providers --json` — PASS; binários e capabilities foram
  enumerados sem tratar capability `Usage` como dado atual.
- `go run ./cmd/nexus profiles --json` — PASS; AGY/Codex autenticados, porém
  todos `UNKNOWN`/`NONE` sem janelas/freshness. OpenCode não autenticado e Cursor
  sem Usage. O monitor corretamente não emite alerta de percentual nesses casos.
- Teste de prioridade cross-provider — PASS; `TestResourceRecommendation_ProviderPriorityControlsFallbackOrder`.

## Terminal/continuidade — 2026-09-07

- `go test -race -count=1 ./internal/control/host ./internal/control/handoff
  ./internal/nexus ./internal/app ./internal/core/config` — PASS.
- `go vet` dos pacotes afetados e `git diff --check` — PASS.
- Cross-build de testes dos pacotes host, handoff e nexus para Windows amd64 e
  macOS arm64 — PASS como compilação; execução nativa permanece PENDENTE.
- `--supervised` e `/nexus<TAB>` ainda não têm PASS nativo Windows/macOS.

## 2026-09-06 — Plano Luna (somente documentação)

- Código de lançamento, attach, quota monitor, checkpoint/handoff e workflow
  inspecionado para fundamentar DEV/SPECS/NEXUS_TERMINAL_CONTINUITY_LUNA.md.
- Nenhuma implementação ou suíte runtime executada nesta etapa; não há novo
  resultado de CI remoto. Verificações de execução estão definidas em P0–P12.

## 2026-09-06 — CI closure pass after remote failure reproduction

- Remote run `34060911997` was inspected by job/step metadata. Frontend failed
  on format; Windows and macOS failed on their full Go test/race step. Logs are
  unavailable through the repository API without admin log permission.
- Frontend: **PASS**, `cd web && bun run verify` (10/10 gates), 306 tests,
  including build and embed synchronization.
- Go: **PASS**, `go test -count=1 ./...`, `go test -race -count=1 ./...`, and
  `go vet ./...`.
- Lint: **PASS**, `golangci-lint v2.12.2 run --timeout=5m ./...` (`0 issues`).
- Platforms: **PASS (compile evidence)**, Go test binaries and `cmd/nexus`
  compile for Windows amd64 and Darwin arm64; native execution still belongs
  to the GitHub Windows/macOS runners.
- Desktop/release: **PASS**, Wails Linux package and GoReleaser v2.18.0
  snapshot artifacts/checksums.
- Repository hygiene: **PASS**, `gofmt` and `git diff --check`.
- Generated Wails bindings: **PASS**, Prettier normalized the generated model
  file and the aggregate `make quality` gate passed afterward.
- Remote CI must be rerun on the resulting commit; no commit or push was made.

## 2026-09-06 — Monitor residente de quotas

- Go: `go test ./...` PASS; `go vet ./...` PASS; testes focados de Nexus,
  eventos, Web e App PASS.
- Web: `npm run typecheck` PASS; Vitest PASS (61 arquivos / 306 testes);
  ESLint PASS com warnings preexistentes, Stylelint PASS, `check:styles` PASS,
  build PASS.
- `git diff --check` PASS.
- Cobertura adicionada para Gemini 28% independente de Claude/GPT 100% e para
  histórico global sem filtro de runtime.

## 2026-09-06 — Workspace tabs and terminal viewport regression

- Route synchronization now keys off the actual pathname/search and does not
  reopen `/overview` on every workspace state update.
- Product tab clicks route through the application opener, preserving the URL
  and active surface together.
- Hidden xterm panels defer output, focus, and resize until `data-active=true`;
  activation flushes output and performs a guarded fit.
- Frontend verification: Prettier, TypeScript, and 292 Vitest tests passed.
- `bun run build`, `make build-desktop-wails`, installation of the Linux Wails
  artifact, and `git diff --check` passed.

## 2026-09-06 — Desktop input hardening

- Deep links now enforce bounded length, one resource ID, no fragments/users,
  and reject path/control/whitespace ambiguity.
- Linux autostart quotes the executable path using Desktop Entry `Exec` rules.
- `go test ./internal/desktop -run 'Test(AutoStart|DeepLink)'` passed.

## 2026-09-06 — Desktop capability evidence

- `DesktopBridge` now consumes the backend `GetCapabilities()` result instead
  of equating generated Wails methods with available native functionality.
- Pre-bootstrap state is conservative; capability evidence is cached after the
  authenticated desktop bootstrap.
- `cd web && bun run verify` passed all checks, including the regression test.

## 2026-09-06 — Native notification input safety

- AppleScript and PowerShell notification paths now pass title/body as
  arguments to static scripts instead of interpolating user-controlled text.
- `go test -race ./internal/control/notify -count=20` passed; Windows package
  cross-compilation also passed.

## 2026-09-06 — External URL fallback safety

- Added shared structural URL validation to Web/Desktop bridges and all
  browser-opening fallbacks.
- Unsafe schemes (`javascript`, `data`, `file`, malformed URLs) are rejected;
  the frontend regression and full `bun run verify` passed.

## 2026-09-06 — Handoff secret hygiene

- Redacted two persisted loopback bootstrap token URLs from `DEV/HANDOFF.md`
  and removed machine-local installation paths.
- Current-tree scan found no long hexadecimal bootstrap token URLs outside Git
  metadata; history was not rewritten because local user work must be preserved.
- `internal/core/security` and script tests passed.

## 2026-09-06 — Same-SHA security gate

- Added a dedicated CI `Security` job running pinned `govulncheck` with Go
  1.25.14.
- Added `Security` to the release workflow's required same-SHA job list.
- `actionlint` and release package tests passed; remote CI execution remains
  pending because no push was performed.

## 2026-09-06 — Detached update signature consumption

- Fixed the shared Update Service to consume `update-manifest.sig` beside a
  static `update-manifest.json` when no signature header is present.
- Missing, malformed, unavailable, or invalid signatures remain fail-closed.
- RED/GREEN evidence: detached-signature unit test passes normally and under
  `go test -race ./internal/update -count=5`.

## 2026-09-06 — Explicit Maestro update boundary

- Added the explicit CLI namespace `nexus maestro status|doctor|update`.
- `nexus update` remains owned by the shared Nexus Update Service and no longer
  claims to update Maestro in help/completion text.
- Added a degraded-status test for an unavailable Maestro installation and
  aligned Web settings copy with the explicit Maestro operation.

## Current closure pass — 2026-09-06

- Frontend: **PASS**, `make web-verify` 10/10 at `2026-09-06T05:20:55Z`.
- Go: **PASS**, `gofmt`, `go vet ./...`, `go test ./...`, and
  `go test -race ./...`.
- Go lint: **PASS**, `golangci-lint v2.12.2 run ./...` (`0 issues`).
- Aggregate quality: **PASS**, `PATH=/tmp/nexus-tools:$PATH make quality`.
- Stress: **PASS**, Desktop/Update/SessionHost/Workspace at `-count=20`.
- macOS fallback input handling: **PASS** by static review and Go lint; native
  execution remains pending on a macOS runner.
- Installers: **PARTIAL**, pinned release + SHA256 checks pass; signed
  manifest/keyring publication is still unavailable.
- Release workflow: **STATIC PASS**, YAML parses and publication is gated on
  named same-SHA CI jobs; runtime execution remains unverified until a new
  branch/tag CI run exists.
- Update signer byte binding: **PASS**, published manifest bytes are covered by
  the detached signature and regression-tested.
- Wails Linux packaging: **PASS**, `make build-desktop-wails` generated and
  packaged the native artifact; Windows/macOS execution remains pending.
- Native release artifact promotion: **STATIC PASS**, CI workflow uploads and
  release workflow promotes artifacts from the selected same-SHA run; runtime
  evidence remains pending.
- GoReleaser snapshot: **PASS locally** with v2.18.0; all six CLI archives,
  checksums, and Linux DEB/RPM artifacts were generated. Deprecation warnings
  remain non-blocking follow-up items.
- Desktop Linux build: **PASS**, `make build-desktop`.
- Security: **PASS**, `make security` reported `No vulnerabilities found`.
- Native Windows/macOS: **NO-GO**, CI run `34012236345` failed those jobs;
  browser/Desktop downstream jobs were skipped. See
  [`FINAL_PLATFORM_RELEASE_DESKTOP_REPORT.md`](validation/FINAL_PLATFORM_RELEASE_DESKTOP_REPORT.md).

## 2026-09-05 — Implementação Completa Web + Desktop Multiplataforma

- `go test ./...` — PASS (100% de sucesso nos pacotes `internal/app`, `internal/desktop`, `internal/update`, `internal/control/web`, `internal/doctor`, `internal/release`, etc.).
- `go vet ./...` — PASS.
- Frontend Quality (`bun run quality`):
  - `check:styles` — PASS (allowlist SCSS Modules estrita).
  - `format:check` — PASS.
  - `lint` — PASS (0 erros).
  - `lint:styles` — PASS.
  - `typecheck` — PASS (`tsc --noEmit` 0 erros).
  - `vitest run` — PASS (58 arquivos de teste, 280 testes unitários).
- Frontend Build (`bun run build`):
  - Geração de chunks ESM sob demanda em `web/dist` — PASS.
  - Sincronização e verificação de integridade do bundle embutido no Core e no Desktop (`web.EmbeddedDistFS()`) — PASS.
- Desktop Shell & Capabilities:
  - Wails v2 estável (`v2.15.0`) — build e testes unitários do bridge nativo (`internal/desktop`) — PASS.
  - Deep links (`nexus://`), window management e PlatformBridge — PASS.
- Maestro Desacoplado:
  - Scripts de instalação (`install.sh` e `install.ps1`) com opt-in explícito (`--with-maestro` / `-WithMaestro`) verificados — PASS.
  - Modo degradado `MAESTRO_DEGRADED` sem falhar o produto — PASS.

- `bun install --frozen-lockfile` — PASS com Bun 1.3.9 após regeneração do lockfile.
- Frontend format/typecheck/lint/stylelint — PASS; lint com 0 erros e 36 warnings preexistentes.
- Frontend Vitest — PASS: 51 arquivos, 253 testes.
- golangci-lint `v2.12.2 config verify` — PASS; execução completa reproduz 59 achados existentes, sem supressão.
- `go test ./...` — PASS após ExecutableResolver.
- `go test -race ./internal/control/terminal ./internal/control/protocol ./internal/control/host` — PASS.
- Windows cross-compile `go test -c` para terminal, launcher, host e protocol — PASS; execução nativa ainda pendente.

Estado: runtime/release continuam NO-GO até lint debt, build/embed gate e evidência nativa Windows/macOS serem fechados.

## 2026-09-05 — Path identity and credential capability increment

- `go test ./internal/core/config ./internal/nexus/store` — PASS após migração `0012_path_identity.sql`.
- Cross-compile de config/runtime para Windows e Darwin — PASS.
- `go test ./...` — PASS.
- `go vet ./...` — PASS.
- `git diff --check` — PASS.

Limitações mantidas: identidade nativa por handle no Windows, execução nativa Windows/macOS e bundle do `nexus doctor` ainda não foram validados.

## 2026-09-05 — Doctor CLI and diagnostic bundle

- `nexus doctor --json` com diretórios temporários isolados — PASS.
- `nexus doctor --bundle` — PASS; ZIP contém somente `report.json` e `MANIFEST.txt`.
- `go test ./internal/doctor ./internal/app` — PASS.
- `go test ./...` — PASS.

O bundle foi validado por allowlist; execução nativa Windows/macOS e reuso na Web permanecem pendentes.

## 2026-09-04 — Topbar Overlap Refactor, Responsive Hardening & Accordion Theme Quality Gates

- `make web-verify` — PASS (8/8 gates verdes: typecheck, lint, null-arrays, vitest [51 files, 249 tests], i18n, build, embed-sync, ui-markers).
- `make build` — PASS (binário `nexus v0.5.0-beta.33` gerado e instalado com bundle web embutido).
- `npm --prefix web run test:e2e-hardening` — PASS (100% de sucesso nos 6 viewports):
  - `320x568` (mobile-se): botão Terminal desobstruído (`elementFromPoint` verificado sem overlap).
  - `390x844` (mobile-iphone): botão Terminal desobstruído.
  - `768x1024` (tablet): botão Terminal desobstruído.
  - `1024x768` (laptop-compact): layout estável, ações secundárias colapsadas.
  - `1280x800` (laptop-critical): terminal acessível em 1º lugar, sem clipping.
  - `1440x900` (desktop): renderização completa sem colisão.
  - Validação WAI-ARIA do Accordion de Temas com paletas visuais e medição real do delta de densidade (Comfortable 497px vs Compact 481px).


- `make web-verify` — PASS (typecheck, lint, null-arrays, vitest (244 tests), i18n, build, embed-sync e ui-markers).
- `make build` — PASS (binário `nexus v0.5.0-beta.33` compilado com assets embutidos atualizados).
- Auditoria Playwright multi-viewport (1440x900, 1024x768, 768x800, 480x800) em `/usr/bin/google-chrome`:
  - Visualização de screenshots reais renderizados:
    - `verify_1440x900_desktop.png`: layout limpo com rail lateral, topbar sem colisão, janelas em cascata e radar visível.
    - `verify_1024x768_compact.png`: botões redundantes de criação escondidos, hierarquia de janelas com z-index correto.
    - `verify_768x800_tablet.png`: rail colapsado em drawer/overlay, topbar compacto com badges e menus sem quebra.
    - `verify_480x800_mobile.png`: zero sobreposição/encavalamento de controles; comandos e labels longos suprimidos graciosamente, radar e switcher de idiomas alinhados no topo sem overflow horizontal.
- Z-Index verificado: radar e popovers operando em camada superior (`--nx-z-popover: 4000`) a janelas focadas (`500`).
- Primitivas `<Select>` e `<Input>` do design system adotadas em 100% dos modais e superfícies auditadas, eliminando selects HTML crus não estilizados.

## 2026-09-04 — Terminal recover após reboot/serviço

- `go test -count=1 ./internal/control/registry ./internal/control/web` — PASS.
- `make web-verify` — PASS (typecheck, lint, null-arrays, Vitest, i18n,
  build, embed-sync e ui-markers). Relatório:
  `DEV/validation/FRONTEND_LATEST.md`.
- Reprodução manual restante: reiniciar `nexus web` (ou a máquina) com uma
  janela de terminal de agente aberta e confirmar overlay **Iniciar /
  Recuperar Agente** em vez de xterm preto.

## 2026-09-04 — Baseline atual e Composer skills

- `make web-verify` — PASS (typecheck, lint, null-arrays, Vitest, i18n,
  build, embed-sync e UI markers).
- `go test -count=1 ./...` — PASS.
- `go vet ./...` — PASS.
- `git diff --check` — PASS.
- CI frontend passou a fixar Bun `1.3.9` e o `packageManager` do workspace foi
  declarado como `bun@1.3.9`.
- Composer agora expõe e persiste aceitar/dispensar de Maestro skills e envia
  as skills aceitas na finalização; Readiness, Unknowns e Assumptions são
  visíveis.

## Identidade visual e assets de marca — 2026-09-04

- `make web-verify` — PASS (typecheck, lint, null-arrays, vitest, i18n, build, embed-sync e ui-markers).
- `go test ./...` — PASS (todos os pacotes Go testados e passando).
- `make build` — PASS; binário `nexus v0.5.0-beta.33` gerado e instalado com novos assets embutidos em `internal/control/web/dist`.
- Validação visual: extração do master em alta resolução com desmatting transparente, verificação de contraste em fundo escuro (`#080a0f`) e fundo claro, geração do pacote favicon e renderização no rail e hero.

## Controles de terminais e resumo de Agentes — 2026-09-03

- `make web-verify` — PASS (typecheck, lint, null-arrays, testes, i18n, build,
  embed-sync e ui-markers).
- `make build` — PASS; instalou `nexus v0.5.0-beta.33`.
- Cobertura funcional implementada: troca de modo com erro visível e rebinding,
  feedback de lease, fechamento com escolha aba/runtime, confirmação de Project
  Shell e badge operacional clicável com foco/recuperação.

## Bootstrap de contexto durável — 2026-09-03

- `go test ./internal/nexus ./internal/control/web` — PASS.
- `npm --prefix web run typecheck` — PASS.
- `npm --prefix web test -- --run` — PASS (42 arquivos, 180 testes).
- `make build` — PASS; instalou `nexus v0.5.0-beta.33`.
- A criação é explícita, gera `AGENTS.md` base e nunca sobrescreve contexto
  existente.

## Recuperação de terminal desconectado — 2026-09-03

- Web: `npm --prefix web run typecheck` — PASS.
- Web: `npm --prefix web test -- --run` — PASS (42 arquivos, 175 testes).
- Build: `make build` — PASS; instalou `nexus v0.5.0-beta.33`.
- Recover/Start agora vincula diretamente a geração retornada; o terminal também
  oferece fechamento explícito da aba.

## Nova sessão de IA — 2026-09-03

- Web: `npm --prefix web test -- --run` — PASS (40 arquivos, 157 testes).
- Web: `npm --prefix web run typecheck` — PASS.
- Build: `make build` — PASS; instalou `nexus v0.5.0-beta.33`.
- O launcher agora é disparado depois que a superfície Composer está montada.

## TERM=dumb em CLIs interativos — 2026-09-03

- `go test ./internal/runtime ./internal/control/terminal` — valida substituição
  de `TERM=dumb` sem mutar o ambiente original e preservação de terminais normais.
- A correção cobre execução direta e runtimes supervisionados com PTY/ConPTY.

## AGY quota por grupo — 2026-09-03

- `go test ./internal/core/quota ./internal/app ./internal/core/scheduler ./internal/nexus` — PASS
- Conta AGY com Gemini disponível e Claude/GPT esgotado agora fica `INDISPONIVEL`/
  `QUOTA ESGOTADA` no nível da conta.
- Conta AGY só fica `DISPONIVEL` quando os dois grupos têm quota.

## AGY keyring e modelo — 2026-09-03

O processo AGY recebe `GNOME_KEYRING_CONTROL` do Secret Service privado, e o
arquivo `antigravity-cli/settings.json` não é mais sobrescrito pelo host a cada
execução. Testes Go focados passaram e `make build` instalou `nexus v0.5.0-beta.15`.

## Radar falso + terminal “connecting” — 2026-09-03

- Go: `go test ./internal/control/host` — PASS
  (lista numerada sozinha não vira pergunta; lixo `\uFFFD`/box-drawing rejeitado;
  `Select an option` + `1. …` continua `choice`)
- Web: `make web-verify` → [`DEV/validation/FRONTEND_LATEST.md`](validation/FRONTEND_LATEST.md) — PASS
  (radar colapsa mensagens iguais; honesty usa `sanitizeAttentionText`;
  WS `?runtime_id=`; erro fatal para reconnect; taskbar “agentes degradados”)
- Runtime: `make install` + reinício de `nexus web` + `pkill` dos `__control-host` velhos
- Browser smoke: Radar **ok** / “Nenhum terminal ativo” sem hosts;
  AgentTerminal mostra `error` + “Use Recover/Start…” em vez de `connecting` eterno

## Organizador de terminais + radar — 2026-09-03

Cobertura automatizada do P0:

- Go: `go test ./internal/control/host ./internal/control/notify` — PASS
  (shortcuts/`[y/n]` isolado silenciam; yn real + free_text; clear on `thinking...`;
  OS notify só com evidência + dedupe de fingerprint)
- Web: `make web-verify` → [`DEV/validation/FRONTEND_LATEST.md`](validation/FRONTEND_LATEST.md) — PASS
  (título sem emoji/`(N ❓)`; fingerprints de mensagem iguais colapsam; Sim/Não só se `yn`;
  radar/focus model; i18n parity)
- Embed sync: `web/dist` ≡ `internal/control/web/dist` após o gate

Caminho manual ainda necessário no ambiente do operador (depende de `make build` +
reinício de `nexus web`): dois Projetos, pergunta yn real vs chrome de help, e
notificação de SO com a aba fechada.

## `null.forEach` no Flow — 2026-09-03

O bundle servido foi regenerado a partir de `flowModel.ts`, que trata
`plan.phases` e `phase.packages` não-array como coleções vazias. A regressão
para payloads nulos passou em `yarn test src/features/work/flowModel.test.ts`
(9/9), e `yarn build` atualizou `internal/control/web/dist`.

Nesta execução, `yarn typecheck` também passou.

## Normalização de WorkPlan — 2026-09-03

`web/src/nexus/workPlan.ts` passou a ser a fronteira de normalização para
todos os endpoints que retornam WorkPlan, cobrindo planos e fases nulos antes
do acesso da UI. Verificação atual: testes focados (19/19), `yarn lint`,
`yarn typecheck` e `yarn build` — PASS.

## Reanexação de terminal — 2026-09-03

Após Recover/Start, o terminal não reutiliza o `runtime_id` histórico da
superfície. Ele reanexa pelo Agente e acompanha a nova geração. Testes focados
(14/14), typecheck e build passaram; lint passou com 7 warnings preexistentes.

## Tabela TUI de uso — 2026-09-02

`nexus usage` usa a tabela navegável do Charm Bubbles. O filtro cobre
identidade e grupo de modelo; há teste unitário para ambas as buscas.

## Banner de atenção — 2026-09-02

O banner de intermediação não participa mais da linha expansível da grade do
Workspace OS. Ele é exibido como uma faixa compacta sob o cabeçalho, com
truncamento, controles padronizados e quebra responsiva. A heurística ignora
`? for shortcuts`, evitando o aviso falso visto no terminal.

Validação: `go test ./...`, `go vet ./...`, `yarn --cwd web typecheck`,
`yarn --cwd web lint`, `yarn --cwd web test` (31 arquivos/111 testes),
`git diff --check` e `make build` — todos PASS.

## Notificações transitórias — 2026-09-02

`TASK_COMPLETED` e `ERROR` são convertidos em toasts próprios, enquanto
`QUESTION` e `APPROVAL` continuam no componente de resposta. O modelo possui
cobertura para conclusão e exclusão de eventos interativos.

## Uso/quota — 2026-09-02

O fluxo de sessão Web mantém rotação automática antes da expiração absoluta,
propaga novo CSRF e orienta a recuperação via novo Bootstrap quando a sessão
expira. Testes Go e frontend passaram.

CLI e dashboard de recursos foram verificados com tabela/grid por modelo,
layout responsivo e status independente por grupo. Typecheck, lint, 31 arquivos
de testes (111 testes), `make build` e `git diff --check` passaram.

`nexus usage` agora preserva a capacidade por grupo de modelo e por janela,
exibindo percentual restante e reset 5h/semanal. A validação passou em
`go test ./internal/app ./internal/core/quota ./internal/profile`, `go vet ./...`
e `make build` (`v0.5.0-beta.9`). Cache vencido e snapshot de outra identidade
agora são rejeitados antes da exibição/seleção.
Grupos independentes também têm disponibilidade independente; no estado atual
`kiveromegasistemas` aparece como `DISPONIVEL` para Gemini e `INDISPONIVEL` para
Claude/GPT.

## Review update — 2026-09-02

The complete current diff was reviewed against `HEAD` (`c968852`). The current
worktree is **PASS AFTER CORRECTIONS**: `go build ./cmd/nexus`, `go test ./...`,
`go vet ./...`, frontend lint, tests and typecheck pass. The detailed findings
and exact file locations are recorded in
[`DEV/CODE_REVIEW.md`](CODE_REVIEW.md).

The corrections and latest evidence supersede the historical validation
snapshots below.

## AGY quota semantics — 2026-09-02

Legacy AGY quota files expose `percent_left` as consumed percentage. The
adapter and cache reader now normalize it to remaining percentage before
selection or display. Coverage includes boundary and fractional values.

## Status: ALL 7 PENDING ISSUES RESOLVED

### Build & Test
- `go build ./...` — clean
- `go test -race ./...` — ALL PASS
- `go vet ./...` — clean
- `npx tsc --noEmit` — clean
- `npx vitest run` — 44/44 tests PASS
- `make build` — PASS (v0.4.6)

### Pending Issues Resolution
| # | Issue | Status | Key Changes |
|---|-------|--------|-------------|
| 1 | Resources facade | ✅ | `ListResources()` real discovery, `AllocateResource()` persistence, `ResourcePicker` UI |
| 2 | Maestro synthetic state | ✅ | Honest degraded fallback, no hardcoded capabilities/recommendations |
| 3 | Update simulated | ✅ | Returns `501 Not Implemented` |
| 4 | Agent start without provider | ✅ | `ResolveStartParams()` + `REQUIRED_RESOURCE_SELECTION` flow |
| 5 | Config not reaching runtime | ✅ | `LaunchOptions` extended, full `AgentConfig` propagation |
| 6 | Terminal continuity | ✅ | `AgentTerminalBroker` integration, `runtime_changed` frames |
| 7 | Missions scaffold | ✅ | Kept as-is, documented as future work |

### Business Rules Location
All business logic lives in `internal/nexus/` (service layer). Web and TUI consume the same API endpoints. No resource selection, health checking, config propagation, or Maestro degradation logic exists in the frontend.

### Files Modified (this session)
- `internal/nexus/resource_discovery.go` (new)
- `internal/nexus/maestro.go`
- `internal/nexus/nexus.go`
- `internal/nexus/scheduler.go`
- `internal/nexus/store/agents.go`
- `internal/control/launcher/launcher.go`
- `internal/control/web/handlers_nexus.go`
- `internal/control/web/handler_terminal.go`
- `internal/control/web/broker.go`
- `internal/control/web/server.go`
- `web/src/features/agents/AgentsSurface.tsx`
- `web/src/nexus/ResourcePicker.tsx`
- `web/src/nexus/api.ts`

### Documentation Updated
- `DEV/NEXUS_V1_ARCHITECTURE.md` — resource discovery + terminal broker
- `DEV/NEXUS_V1_RESOURCE_SCHEDULER.md` — marked implemented with flow
- `DEV/NEXUS_V1_MAESTRO_INTEGRATION.md` — honest degraded fallback
- `DEV/NEXUS_V1_AGENT_MODEL.md` — updated start flow + config propagation
- `DEV/WORKLOG.md` — session entry with all changes

### Not Yet Started
- Cross-provider scoring with continuity, cooldown, and rate-limit risk
- Project-level and global policy hierarchy
- Account Handoff and Context Handoff recommendations
- Full Maestro CLI contract (`feat/nexus-contracts-v1`)
- Mission execution/orchestration (scaffold only)
- Full E2E verification with live providers
- Performance benchmarks

## Review final — 2026-09-04

- `go test -count=1 ./...`: PASS
- `go vet ./...`: PASS
- `go test -race -count=1 ./internal/control/... ./internal/nexus/... ./internal/core/security/... ./internal/core/session/...`: PASS
- `make web-verify`: PASS (typecheck, lint, null-arrays, 188 testes, build, embed-sync, ui-markers)
- `npm audit --offline --omit=dev --audit-level=high`: 0 vulnerabilidades
- Cross-build `linux/amd64`, `darwin/amd64`, `windows/amd64`: PASS
- `git diff --check`: PASS
- Smoke final `/api/v1/health`: HTTP 200; bootstrap: HTTP 302; servidor ativo em `127.0.0.1:3000`

Parecer e limitações: [`DEV/validation/CURRENT_CODE_REVIEW.md`](validation/CURRENT_CODE_REVIEW.md).

## TUI Usage selection — 2026-09-06

- `go test ./internal/tui -run 'TestUnifiedUsage(RestoresSelectionAfterEmptyFilter|ModeTogglingAndFlags|EscAndQQuit)$' -count=20` — PASS.
- `go test -race ./internal/tui` — PASS.
- `Enter` após filtro seleciona a linha destacada; cursor é restaurado após
  resultado vazio; `Esc` mantém comportamento de apenas fechar o filtro.

## Frontend embedded identity — 2026-09-06

- `cd web && bun run verify` — PASS (10/10 gates, incluindo igualdade entre
  `web/dist` e `internal/control/web/embedded`).
- `.github/workflows/ci.yml` agora usa esse verificador no job Frontend, não um
  teste de mera existência de arquivos.
- `go test ./internal/release -run 'TestInstaller' -count=1` — PASS; a política
  de caminho `IAPro Nexus` com preservação do diretório legado foi verificada.
- Actionlint/YAML dos workflows — PASS; jobs Windows/macOS preservam logs de
  falha em artifacts sem mascarar o resultado.
- O gate Windows inclui parsing explícito do `install.ps1`; execução local não é
  possível porque `pwsh` não está instalado neste runner Linux.
- Cross-build CLI Linux amd64/Windows amd64/macOS arm64 e Desktop Windows
  amd64 — PASS como compilação cruzada apenas; não substitui execução nativa.
- Listener failure: teste Linux 20x PASS; pacote `internal/control/host`
  compilou para Windows amd64 PASS; execução Windows ainda requer runner nativo.
- ConPTY interactive fixture: pacote Linux e compilação Windows amd64 PASS;
  execução nativa ainda pendente.
- FSMkdir: testes FS focados 20x PASS e compilação Windows amd64 do pacote Web
  PASS; execução nativa ainda pendente.
- IPC readiness: Host/Protocol 20x PASS e race PASS sem sleeps de prontidão;
  execução nativa Unix socket/Named Pipe continua dependente dos runners.
- HTTP readiness: bootstrap/session/restart focados 3x PASS e race PASS sem
  sleeps fixos.
- Web E2E/API/túnel completos: PASS normal e com race após remover waits de
  startup artificiais.
- PTY Unix: 20x PASS e race PASS com leitura baseada em output observado, sem
  sleep de readiness.
- Pacotes terminal/host/protocol/web: testes normais, race e golangci-lint PASS;
  `make quality PATH=/tmp/nexus-tools:$PATH` PASS.
- Revalidação final: `go test -race ./...`, `make security`, GoReleaser v2.18.0
  snapshot e `go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.7`
  passaram.
- Browser E2E real: PASS após corrigir locator case-sensitive de Settings;
  Playwright, Axe, deep-links, breakpoints e screenshots passaram em três
  execuções consecutivas; o script passou pelo Prettier.
- Fixtures Host/QA Windows não usam mais `cat`; usam `cmd.exe /D /Q /C more`.
  Linux normal/race e cross-compilação Windows/macOS dos pacotes afetados
  passaram. Wine/ConPTY permanece explicitamente não nativo.
- Update Service: testes 20x e race PASS; `HOME` de teste isolado e nenhum
  receipt gerado no checkout.
- Doctor: probes read-only e estados `WARN`/`SKIPPED` para capacidades nativas
  sem evidência; pacote passou 20x e race 5x.
- Registry: invalidação cross-process agora usa `ModTime` + tamanho + fingerprint
  SHA-256; teste de concorrência passou 50x, race 10x e `go test ./...` passou.

## Maestro catalog and skill context — 2026-09-07

- `go test ./internal/nexus -run 'TestMaestro|TestFindOrquestrador' -count=1` —
  PASS after global/profile catalog merge and prompt provenance changes.
- Frontend typecheck, lint, stylelint, focused tests and build — PASS after
  replacing command copy with complete skill context.
- Real browser smoke against the rebuilt server — PASS: `53 de 53 disponíveis`,
  53 cards and 53 usage-context panels; `skill-database-migrations` exposed
  its `SKILL.md` prompt.
- This does not replace native macOS/Windows execution; those release gates
  remain pending where recorded above.

## Open Design typography and visual QA — 2026-09-07

- Open Design audit identified undersized semantic typography and one dark-theme
  contrast failure in the shell.
- `node web/scripts/maestro-visual-verify.mjs` — PASS after correction:
  screenshots at five required viewports, no horizontal overflow, search
  interaction, Axe with zero serious/critical violations, and no page errors.
- `bun run format:check`, `bun run typecheck`, `bun run lint:styles`, focused
  theme/Maestro tests (14/14), frontend build, focused Go tests, `go vet` and
  `git diff --check` — PASS. Existing ESLint warnings remain warnings only.
- Typography tokens use `rem`; visual verification was repeated after the
  migration and the rebuilt server health endpoint returned `status: ok`.
- `FontScalePicker` no toolbar foi validado por typecheck/build e usa o mesmo
  `ThemeProvider` da tela Configurações, sem estado paralelo.
- Tipografia completa: nenhuma declaração `font-size`, `font` ou `fontSize` em
  px permanece em `web/src`; o servidor recompilado respondeu `status: ok`.

## Terminal helper do Project Shell — 2026-09-07

- `make build` — PASS; frontend recompilado e binário Nexus gerado.
- Verificação do bundle — PASS; `xterm-helper-textarea` presente em
  `web/dist/bundle.css` e CSS embutido sincronizado.
- Smoke Playwright contra o servidor real — PASS; os helpers do xterm ficaram
  invisíveis, não houve sequência de `W` sobre o terminal e não houve erro de
  página.
- O problema era visual do CSS ausente, não saída indevida do PTY.

## Tokens de espaçamento — 2026-09-07

- `bun run build` — PASS.
- `bun run typecheck` — PASS.
- `bun run lint:styles` — PASS.
- Bundle final contém `--nx-spacing-1`, `--nx-spacing-8`,
  `--nx-spacing-16` e aliases `--nx-space-4` — PASS.
- `make build` — PASS; bundle embutido regenerado.
- Instalação/execução final — PASS; `LOCAL_BIN=/home/desenvolvedor/.local/bin
  make install-local`, CSS HTTP contém `--nx-spacing-4: 16px` e o navegador
  calcula `16px` no `:root`.
- `make -n install` — PASS; fluxo local padrão e fluxo `DESTDIR` ficam explícitos
  no Makefile.

## Cota oficial do Codex via app-server — 2026-09-11

- Fonte primária nova: `codex app-server --stdio` + `account/rateLimits/read`
  (`internal/core/provider/adapters/codex/app_server_usage.go`). Rollouts e
  last-known continuam como fallback honesto, nessa ordem.
- `go test ./... -count=1` — PASS (suíte completa).
- `go test -race -count=1` em `internal/profile`, `internal/core/quota`,
  `internal/core/provider/adapters/codex`, `internal/tui`, `internal/nexus` — PASS.
- `go vet ./...`, `gofmt -l internal/` e `git diff --check` — PASS.
- Validação real com as duas contas, sem abrir sessão e sem enviar prompt:
  - `codex:kivergmail` — `RATE_LIMITED` / `OFFICIAL_API`; 5h em `0%` restante
    (reset 21:55) e semanal em `56%` restante (reset 08:37 de 15 Sep). Confere
    com o splash oficial do Codex CLI.
  - `codex:kiver.omegasistemas` — `LIVE` / `OFFICIAL_API`; 5h `98%` e semanal
    `58%`, com `accountId` próprio. As duas contas não se contaminam.
- `RATE_LIMITED` passou a ser leitura confiável: `quota.Engine.Trustworthy`,
  as barras e o monitor tratam o bloqueio informado pelo provedor como dado
  exato, em vez de descartá-lo para `SEM DADOS`.
- TTL de 60s vale também entre processos para leituras `OFFICIAL_API`; uma
  segunda chamada de `nexus usage` dentro da janela reaproveita o cache e não
  sobe outro app-server. Cache derivado de rollout nunca é reaproveitado.
- Identidade: a sonda exige `chatgpt_account_id` verificável, confere o
  `accountId` da resposta e o `codexHome` ecoado pelo `initialize`. Qualquer
  divergência descarta o payload. Desligável por `NEXUS_CODEX_APP_SERVER=0`.
- Controle estruturado (aprovações/eventos) segue diferido — ver
  [`DEV/AI_CONTROL_DEFERRED.md`](AI_CONTROL_DEFERRED.md), item 6.

## 2026-09-12 — automatic delegation interactive Lead closure

- PASS — focused `go test ./internal/app ./internal/control/launcher ./internal/nexus -count=1`.
- PASS — `go test ./... -count=1`, `go test -race ./... -count=1`, `go vet ./...`
  and `git diff --check`.
- PASS — `make build` and `make build-desktop`; both retain explicit Nexus
  build metadata while disabling only redundant Go VCS stamping.
- PASS — canonical workspace lookup/registration, persistent Lead binding and
  runtime generation lifecycle are covered locally; launcher labels preserve
  the interactive policy metadata.
- UNVERIFIED — authenticated `nexus agy`/Codex provider session, real provider
  prompts and a durable authenticated Mission evidence stream remain unavailable.
- UNVERIFIED — the attempted supervised Codex smoke timed out during IPC
  handshake; no runtime remained registered afterward.

## Fechamento beta.10 Windows — 2026-10-16

Ciclo de correção e certificação da instalação local (branch
`fix/release-beta10-windows-closure-20261014`), fechado sem alterar
`release/v1.0.0` e sem merge/tag/publicação.

- Picker de diretório (`6c14b57e`): `GET /api/v1/fs/browse` sem path devolve
  200 com default seguro (`defaultBrowsePath`: cwd só quando dentro de uma
  raiz permitida, senão home) e bookmarks expõem apenas raízes permitidas —
  sem bookmark apontando para `/`. Coberto por e2e RED→GREEN e 15/15 unit.
- HUD vinculado ao core (`baf91839` + manifesto `37434c6d`): spawn com
  `--linked` quando o core sobe; opt-out `NEXUS_HUD_SPAWN=0`; hard-kill do
  core mata o HUD (watchdog). Verificado ao vivo: HUD parent = PID do core.
- Fechamento de terminal ConPTY com bound de 2s no `Wait()` do rPipe
  (`aa854590`).
- PS 5.1 + stderr nativo: banner do `bun run` vira NativeCommandError
  terminante sob `ErrorActionPreference=Stop`. Corrigido no script da cadeia
  (`36445f10`, `Invoke-NativeLogged`) e depois no próprio instalador
  (`996659f4`, `Invoke-NativeBuild`): `bun install`, `bun run build`,
  `go build` (cache frio imprime `go: downloading` em stderr) e
  `git fetch/checkout`. `$LASTEXITCODE` permanece a única fonte de verdade
  dos checks (provado empiricamente em PS 5.1).
- Flake da cadeia #5 (`36445f10`, fase Go tests):
  `TestEvidenceBundleRequiresAndProjectsCanonicalProof` degradou identidade
  sob saturação. Causa-raiz provada por digest: `IdentityDigest:4eab7424…` =
  `sha256("git\0INCOMPLETE\0git identity command timed out")` =
  `incompleteGitIdentity()` (deadline de 5s do child git, comportamento
  conservador intencional do produto). Correção apenas no teste (`30e2e6f3`):
  retry tolerante exclusivamente ao digest constante de deadline-loss, teto
  5 tentativas + backoff, qualquer outra incompletude falha imediato.
  Repro controlada com git falso (`degrade-once` → PASS com retry;
  `degrade-always` → FAIL estrito com digest idêntico).
- Cadeia local de homologação #6 (`38968218`) e #7 (`996659f4`): **PASS
  18/18** — veredito `PASS automated Windows beta homologation:
  1.0.0-beta.10 @ 996659f4134f2f3f26007c69afd387b2d6905f77` (~18 min cada).
  Evidência: `DEV/validation/local-beta/1.0.0-beta.10/996659f4134f2f3f26007c69afd387b2d6905f77/windows-AMD64/`.
- Reinstalação ao vivo pós-cadeia: `install.ps1 -BuildFromSource -Yes` com
  EAP=Stop completa (exit 0); Desktop e HUD copiados dos builds da cadeia;
  core relançado (`web --no-open`) spawnou o HUD `--linked` (parent = core).
- Live check da API contra o core instalado: bootstrap 200 com cookies
  `ai_control_session`/`ai_control_device`; `GET /api/v1/fs/browse` sem path
  200; `current_path` = diretório de lançamento (cwd dentro de raiz
  permitida, conforme contrato de `defaultBrowsePath`); bookmarks
  `Home → C:\Users\kiver`, `Documents → C:\Users\kiver\Documents`, nenhum
  apontando para raiz do sistema.
- Passagem headless somente leitura sobre o `MANUAL_CHECKS.md` executada
  contra o core vivo (2026-10-16, nenhuma mutação): `GET /api/v1/providers`,
  `/api/v1/execution-roles`, `/api/v1/hud`, `/api/v1/voice/settings`,
  `/api/v1/capacity/status`, `/api/v1/cost/summary` e `/api/v1/projects`
  todos 200. Item 16 confirmado ao vivo (opencode `INSTALLED_UNREGISTERED`
  visível sem perfil); item 15 com OpenCode listado como provider próprio
  independente do AGY; roles build/investigate/review presentes (item 17);
  voz N/A (`enabled=false`, sem chave Groq — item 22). Itens 1 e 10-12
  cobertos pelos testes da cadeia #7 (CSI/setas byte-level, delegation
  fail-closed, budget gate, isolamento). Detalhe:
  `%TEMP%\opencode\MANUAL_CHECKS_HEADLESS_RESULT.md`.
- Ícones do tray fixados na área de notificação (fora do overflow):
  `IsPromoted=1` em `HKCU:\Control Panel\NotifyIconSettings` para os dois
  binários de produção (`nexus-desktop.exe` e `nexus-hud.exe`), mecanismo
  real do Windows; a promoção se concretiza quando o ícone volta a se
  registrar (relançamento do HUD/Desktop ou novo login).
- Autostart do HUD ativado no formato exato do toggle do produto
  (Wails v3 `Autostart.Enable()`): valor `nexus-hud` sob
  `HKCU:\Software\Microsoft\Windows\CurrentVersion\Run` apontando para
  `nexus-hud.exe` entre aspas, sem argumentos (igual ao `Enable()`
  padrão). O toggle nativo do HUD reconhece a entrada e pode desligá-la.
- UNVERIFIED (por design, interativo) — itens do `MANUAL_CHECKS.md` que
  exigem sessão nativa real (prompt em provider, admissão de Mission com
  Agent pinado, Certify/enforcement) permanecem a cargo do operador.

## HUD nativo — arraste e presets de tamanho — 2026-10-21

Worktree `C:\Dev\nexus-hud-validation`, base `f6098b8c684a97bf7e8e56804109ca491c78cfa2`, sem commit/push.

- **PASS** — `tsc --noEmit`, ESLint, Prettier e Stylelint nos arquivos do HUD; Vitest direcionado 37/37; `go test -count=1 ./internal/desktop -run HUD`; build Web e build Go do `nexus-hud`.
- **PASS** — UI Automation em Windows 11 `10.0.26200`, binário isolado `nexus-hud-diag-v3` (execução anterior): presets medidos `220×60 → 334×496 → 380×560 → 440×640 → 334×496 → 220×60`; nomes acessíveis `Compacto`, `Confortável`, `Grande` e `Arrastar HUD. Use as setas para mover.`; arraste real `-144,-108` px; seta direita `+16` px; `Shift`+seta `+64` px.
- **PASS** — persistência: após escolher `comfortable` e recolher, o estado ficou `260×70`; após reiniciar o HUD no mesmo diretório de dados, abriu em `260×70` na posição persistida (`1516,866`).
- **PASS** — primeiro paint: com estado limpo, o HUD abriu em `220×60` no canto inferior direito, sem o antigo mínimo `190×48`.
- **PASS** — rebuild final (`nexus-hud-diag-v4.exe`, SHA-256 `ae64668c16eedbacabc9f91eb0b05a8a3cb6f28f37800ed59a961e4aa5d49674`): `npm run quality` no `web/` passou com 93 arquivos/578 testes após reflow de Prettier em `NexusHud.tsx`; `go vet ./internal/desktop ./cmd/nexus-hud` e `go test -count=1 ./internal/desktop/...` PASS; build Web e build Go do HUD PASS.
- **PASS** — UI Automation no build final: presets medidos `260×70 → 380×560 → 334×496 → 380×560 → 440×640 → 334×496 → 220×60`; alça acessível `24×42` com nome `Arrastar HUD. Use as setas para mover.`; arraste real `-132,-88` px (pedido `-144,-96`); reinício abriu em `220×60` na posição persistida `1524,768`.
- **PASS** — teclado (setas `+16` px, `Shift`+seta `+64` px) validado no build `v3`; não repetido no rebuild `v4` porque o caminho de teclado não mudou.
- **NOT_TESTED** — Linux e macOS do HUD nativo neste slice.
- **BLOCKED** — `node scripts/docs-verify.mjs` falha por alterações visuais não commitadas em `web/src`/`internal/desktop`; o gate exige SHA imutável. Nenhum GO, tag ou release.

## Usage Manager 24 — desbloqueio do SDK e gate final (2026-12-21)

**Revisão publicada.** O PR #34 do `IAPro-SDK` (`feat/24-peer-proof`) foi integrado em `main` pelo merge commit `a871489849f4e0e130c72642522db2c4b470e51c`; o conflito restante em `NOTICE` foi resolvido preservando as duas entradas de proveniência. O proxy Go resolve essa revisão como `v0.0.0-20261221125803-a871489849f4`, primeiro commit imutável com `externalusage/ccusage.go`, `capacity/team_report.go`, `remoteconnect/wsadapter` e `host_runtime.go`. `go.mod`/`go.sum` do Nexus foram pinados nela; `go mod verify` → `all modules verified`.

**Comandos e resultados.**

- `go build -tags gtk3 ./internal/... ./cmd/...` → exit 0.
- `go test -count=1 ./internal/control/web ./internal/nexus ./internal/nexus/store ./internal/app -run 'CCUsage|ExternalClaude|RemoteConnect|Manager'` → exit 0; `TestCCUsageConsentAndDeduplication` PASS.
- `go test -count=1 -tags gtk3 ./...` → 77 pacotes `ok`, nenhum `FAIL`.
- `make quality` → exit 0 com sysroot GTK3: Prettier, ESLint, Stylelint, TypeScript, golangci-lint, suíte Go completa, Vitest **200 arquivos / 1.231 testes** e `version-check`.
- **Defeito de concorrência corrigido (T07/T24):** `TestUsageRefreshCallsPerWave/canceled_batch_releases_every_goroutine` falhou com `probes after cancel=5 want 4`. Causa raiz: o `select` do coordenador podia ganhar uma vaga do semáforo liberada pelo cancelamento e iniciar sonda com contexto já cancelado. `RefreshUsageBatchFrom` agora recusa a sonda quando `probeCtx.Err() != nil`; `go test -count=30` do subteste PASS.

**Matriz naquele momento.** 26/29 aceites; T24 passou de `EXTERNO` para `ACEITO`; restavam 14 e 27, com T29 `EXTERNO/NO_GO` por consequência.

## Reavaliação 14/27 e sincronização legal — 2026-12-21T14:05Z

- **T14 (somente leitura, sem prompt):** `nexus usage --refresh --json` exit 0 com 19 registros; `nexus explain codex --json` selecionava `kiver.omegasistemas`. Codex `ia` LIVE 50% semanal; `kiver.omegasistemas` LIVE 5h 63%/semanal 64%; `kivergmail` RATE_LIMITED. 11 runtimes RUNNING. Continua **EXTERNO/PARCIAL**.
- **T27:** `docs-verify.mjs` exit 1 com causa única — manifesto visual não certifica árvore não commitada (`10ff1022…`, 20 caminhos `web/src/**`). Nenhum commit/push/publicação.
- **Sincronização do pin:** `THIRD_PARTY_NOTICES.md` atualizado; `GO_LICENSES.md` e `sbom-go-cyclonedx.json` regenerados; docs-site regenerado (100 páginas); `git diff --check` exit 0.
- **Módulo em cache limpo:** `go mod download` do pin em `GOPATH` descartável exit 0, com os quatro caminhos exigidos.

## Regressão de failover por perfil ocupado — 2026-12-21T15:06Z

- **Causa:** ao selecionar `codex:ia` em `nexus usage`, a admissão recusa com `profilepolicy.ErrProfileBusy` porque há runtimes ativos sem `account_scope`; o roteador só tratava `codex.ErrTUIBusy`.
- **Correção:** o failover reconhece as duas recusas tipadas, exclui o candidato e reconsulta o seletor. A ação de Usage preserva todos os candidatos, tenta primeiro a linha escolhida e, se recusada, tenta outra conta elegível só nessa execução. `:balance` pode rotacionar sem o fallback global; comandos nominais fora do Usage seguem exatos. A mensagem distingue geração desconhecida de geração comprovadamente diferente.
- **PASS:** testes de regressão de despacho da TUI, pool de candidatos e failover; `go test ./internal/app -count=1`; `go test ./internal/core/profilepolicy -count=1`; `go test -race ./internal/core/profilepolicy -run TestAdmissionExplainsUnknownActiveRuntimeGeneration -count=1`; build do CLI; SHA instalado confere com o artefato (`521b0a6a753a80a4047a6fca7aaa4b8ab913cbe59a53ab4e13f1f67d6ea0125c`). Relatório: [`USAGE_MANAGER_BUSY_FAILOVER_20261221`](validation/current/revisao-geral/USAGE_MANAGER_BUSY_FAILOVER_20261221/README.md).
- **Limite:** nenhuma conta iniciada; T14 continua EXTERNO/PARCIAL e T27 EXTERNO.

## Gate final sobre a árvore estabilizada — 2026-12-21T15:35Z

- **`make quality` exit 0** (sysroot GTK3): Prettier, ESLint, Stylelint, TypeScript, golangci-lint, suíte Go completa (77 pacotes `ok`), Vitest **200 arquivos / 1.231 testes** e `version-check`. Nenhum arquivo de código mudou durante a janela.
- **`go test -race -timeout=30m -count=1`** em 11 pacotes (`scheduler`, `fallback`, `profilepolicy`, `registry`, `host`, `handoff`, `nexus`, `nexus/store`, `control/web`, `app`, `control/launcher`): exit 0 (1176,63s), sem data race; nenhum fonte mudou durante a janela.
- **`make security`** com sysroot GTK3: exit 0, 0 vulnerabilidades alcançáveis; 10 em módulos sem caminho de chamada.
- **Documentos:** `git diff --check` exit 0; `verify-release-docs.mjs` exit 0; `docs-verify.mjs` mantém apenas a falha de manifesto visual (T27).

## Reavaliação T14 — limites naturais observados (2026-12-21T15:37Z)

- **Leitura somente leitura:** `nexus usage --refresh --json` exit 0, 19 registros. `codex:ia` LIVE 46% semanal; `codex:kiver.omegasistemas` (5h 0%, semanal 54%) e `codex:kivergmail` (5h 0%, semanal 16%) `RATE_LIMITED`, resets de 5h em 18:01Z e 16:17Z.
- **Runtimes:** `nexus runtime ps --json` lista 7 runtimes — três de `codex:ia`, um de `agy:kiveromegasistemas` e três de Claude. A identidade Codex com limite natural é inelegível; a única Codex elegível está em sessão.
- **Ações:** nenhuma sessão iniciada, nenhum runtime parado, nenhuma reserva limpa, nenhum gasto forçado.
- **Resultado:** T14 segue `EXTERNO/PARCIAL`; falta conta elegível e inativa com limite naturalmente observado. Evidência em [`USAGE_MANAGER_REAL.md`](validation/current/revisao-geral/USAGE_MANAGER_REAL.md).

## Revalidação dos aceites dependentes do failover — 2026-12-21T15:58Z

O failover tocou `internal/app` e `internal/control/launcher`, dependências dos gates de 08, 15 e 16:

- `go test -race -count=1 ./internal/core/quota ./internal/core/scheduler ./internal/nexus -run 'Eligibility|Balanced|Continuity|Fallback'` → exit 0 (1.1s/4.1s/44.9s).
- `go test -race -count=1 ./internal/core/profilepolicy ./internal/core/fallback ./internal/control/driver ./internal/control/launcher ./internal/app ./internal/nexus -run 'Monitoring|ExecutionPolicy'` → exit 0 (32.7s/4.4s/1.3s/9.9s/1.1s/30.5s).
- `go test -race -count=3 ./internal/core/profilepolicy ./internal/control/launcher ./internal/profile -run 'Admission|Monitoring|Recreated'` → exit 0 (96.8s/27.4s/5.6s), sem data race.

Aceites de 08, 15 e 16 mantidos.

## Frontend gate e E2E Manager na árvore atual — 2026-12-21T16:11Z

- **`make web-verify` exit 0**: 10/10 gates (Prettier, TypeScript, ESLint, Stylelint, null-safe arrays, Vitest 200 arquivos/1.231 testes, paridade i18n, build+embed, sincronização de embed e marcadores críticos). Relatório: [`FRONTEND_LATEST.md`](validation/FRONTEND_LATEST.md).
- **`node web/scripts/e2e-manager-reports.mjs` exit 0** (build do binário e do `web/dist` a partir da árvore atual): API autenticada real, banco descartável, conta sintética verificada, USD 12 → 0 → 12 → 12 (nunca 24), conflito/rebase de drawer, concorrência de vínculo, preço existente, conta offline, recarga, revisão antiga, falha injetada, acordo histórico/DB/CSV, seis capturas PT-BR/EN/ES desktop/mobile sem violações Axe nem erros de console/rede. Evidência: [`USAGE_MANAGER_VISUAL_20261221T1611Z`](validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261221T1611Z/README.md) (`/tmp/nexus-manager-link-evidence-xeGVoK`).
- **Defeito de ferramenta reproduzido e corrigido:** `web/scripts/verify-report.mjs` apagava `DEV/VERIFY.md` do marcador `<!-- frontend-verify:latest -->` até o fim do arquivo (`replace(/\n*<!-- frontend-verify:latest -->[\s\S]*$/m, '\n')`), destruindo registros de validação anexados depois dele. Agora o script substitui apenas o bloco do marcador com a seção `## Frontend gate` seguinte, preservando as demais entradas; verificado com amostra sintética (cauda intacta e execução idempotente) e por `make web-verify` real, que manteve este registro e produziu `16:20:55Z` sem remover seções.
- **T27 segue EXTERNO:** `docs-verify.mjs` exige manifesto ancorado em SHA publicado; estas capturas são locais e não substituem a certificação no SHA publicado.

<!-- frontend-verify:latest -->
## Frontend gate — 2026-12-26T06:51:50Z

Verdict: **PASS**. Relatório completo: [`DEV/validation/FRONTEND_LATEST.md`](validation/FRONTEND_LATEST.md).

## Invariante do ledger — entradas após o marcador sobrevivem ao gate — 2026-12-21T16:41Z

`make web-verify` não pode apagar registros de validação. Prova executada: uma seção foi anexada depois de `<!-- frontend-verify:latest -->`, o gate foi rodado de verdade e a seção continuou presente. `web/scripts/verify-ledger.mjs` substitui apenas o bloco do marcador e `web/scripts/verify-ledger.test.mjs` cobre preservação da cauda, idempotência, ausência do marcador e uma seção seguinte com título parecido; o teste está registrado em `web/package.json` e roda em `npm test`.

## Usage Manager 29 — reconciliação final da rodada — 2026-12-21T16:52Z

**Escopo.** Reconciliação final das 29 tarefas de `docs/superpowers/plans/2026-12-18-usage-manager.md` sobre a árvore local `release/v1.0.0` @ `dd2b591053e85891917fabc913f28ddd7b262667` (árvore suja preservada: 189 modificados + 2 removidos (`internal/control/handoff/maestro_workspace_turn{,_test}.go`) + 198 não rastreados; `+14212/-2409`). Sem commit, push, publicação, homologação de SO ou operação destrutiva.

**Entradas.** `DEV/plans/GOAL_USAGE_MANAGER.md`; `DEV/VERIFY.md`, `DEV/HANDOFF.md`, `DEV/WORKLOG.md`; `docs/architecture/manager-accounts.md`, `docs/architecture/manager-reference-matrix.md`.

**Matriz de 29 linhas.**

| ID | Estado | Evidência |
|---:|---|---|
| 01 | ACEITO | Base reproduzível; `git diff --check` exit 0 |
| 02 | ACEITO | Cenário isolado com relógio, identidades, banco e adaptadores sintéticos |
| 03 | ACEITO | Matriz do diagnóstico revalidada após 04 |
| 04 | ACEITO | Histórico/API/cache Codex; revisão independente `correct` |
| 05 | ACEITO | Paridade CLI/TUI/Web/Manager; gates Go/Web e E2E |
| 06 | ACEITO | Respostas tardias e persistência; `-race` profile/TUI |
| 07 | ACEITO | Coleta única e resumo; race + `-count=3` |
| 08 | ACEITO | Elegibilidade comum revalidada após 09 e failover |
| 09 | ACEITO | Aliases e exclusão por identidade; revisão `correct` (5ª rodada) |
| 10 | ACEITO | Distribuição concorrente e cursor persistido |
| 11 | ACEITO | Uma troca por sessão; purge/journal/barreira por geração |
| 12 | ACEITO | Reconciliação idempotente de reserva/operação interrompida |
| 13 | ACEITO | PTY com provider sintético, checkpoint, retomada/rollback |
| 14 | EXTERNO/PARCIAL | Sonda 20:14Z (somente leitura): `codex:kivergmail` CACHED elegível (5h 100%, semanal 16%), sem runtime; `codex:ia` e `codex:kiver.omegasistemas` ESTIMATED/`UNKNOWN_QUOTA` com runtimes ativos; `claude:ia1` CACHED `EXHAUSTED` (5h 0%, reset 22:40Z) com runtime ativo; demais Claude com quota positiva (`ia3` CACHED etc.). Existe identidade elegível/inativa e identidade Claude naturalmente esgotada, mas não há sessão descartável autorizada nem esgotamento observado durante sessão descartável; forçar consumo é proibido |
| 15 | ACEITO | Política em todas as entradas; matriz e gate race após 16 |
| 16 | ACEITO | Excluir corrida com lançamento; revisão `correct` (4ª rodada) |
| 17 | ACEITO | Controle autenticado e histórico; rotas, papéis, admissão |
| 18 | ACEITO | Inventário, sincronização e cobertura de aliases |
| 19 | ACEITO | Vínculo financeiro no navegador; E2E exit 0 em cópia descartável |
| 20 | ACEITO | Relatórios pessoa/equipe/provedor; revalidado após `ManagerCostEvidence` |
| 21 | ACEITO | Previsão e ociosidade; filtro Manager/Coverage exit 0 |
| 22 | ACEITO | Papéis, descoberta e acessibilidade; tours PT-BR/EN/ES, teclado, Axe |
| 23 | ACEITO | Revisão compatível do SDK; `main` 931e870 e PR #34 auditados |
| 24 | ACEITO | SDK PR #34 em `main` (`a871489`); pin `v0.0.0-20261221125803-a871489849f4`; handler consentido, dedup, idempotência |
| 25 | ACEITO | `make quality` exit 0; `-race` 11 pacotes; `make security` exit 0 |
| 26 | ACEITO | `make quality` exit 0; `make web-verify` 10/10; `check:styles` 6/6; E2E Manager PASS |
| 27 | ACEITO | **SHA publicado `df5127cc`** em `origin/release/v1.0.0` (CI recapturou 10 superfícies sintéticas com `source_sha 74eaa63e`; diff desde `74eaa63e` só em `docs/assets/**`, 0 arquivos de código). Clone descartável limpo do `df5127cc`: `docs-verify.mjs` exit 0 (273 Markdown, 33 assets), `e2e-manager-reports.mjs` exit 0 (API autenticada real, banco descartável, USD 12 → 0 → 12 nunca 24, seis capturas PT-BR/EN/ES desktop/mobile, Axe limpo, sem erros de console/rede), 66 testes de tour/anúncios/Manager verdes. Manifesto com 11 capturas, `VIS-011` `HISTORICAL` e as demais `PASS` |
| 28 | ACEITO | Backup WAL, migrações 0052/0053, reabertura e restauração descartável |
| 29 | EXTERNO/NO_GO | **27/29 aceitos.** Resta apenas 14 EXTERNO/PARCIAL (esgotamento natural + troca/retomada reais). T27 fechada no SHA publicado. Conclusão integral não declarada |

**Comandos e resultados (árvore atual).**

- `make quality` (sysroot GTK3): exit 0 — Go completo, golangci-lint 0 issues, Vitest 200 arquivos/1.231 testes, version-check; nenhum fonte mudou durante a janela.
- `make web-verify`: exit 0, 10/10 gates, cinco execuções; `npm test` web: 14 testes de scripts + 1.231 Vitest. A execução final (`17:12:48Z`) rodou depois desta seção ser criada e a preservou (prova real de que entradas após `<!-- frontend-verify:latest -->` não são apagadas).
- `node web/scripts/e2e-manager-reports.mjs`: exit 0; seis capturas PT-BR/EN/ES desktop/mobile, Axe sem violações, USD 12 → 0 → 12 (nunca 24), evidência em [`USAGE_MANAGER_VISUAL_20261221T1611Z`](validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261221T1611Z/README.md) e `SHA256SUMS`.
- `go test -count=1 ./internal/nexus/store ./internal/control/web -run 'Manager|Manual'`: exit 0 (store ok 5.137s; web ok 1.517s).
- `go test -race -timeout=30m -count=1` nos 11 pacotes (`scheduler`, `fallback`, `profilepolicy`, `registry`, `host`, `handoff`, `nexus`, `nexus/store`, `control/web`, `app`, `control/launcher`) com sysroot GTK3: exit 0, 1043,67s, zero `WARNING: DATA RACE`, todos `ok`; nenhum `.go`/`.ts`/`.tsx`/`.scss` mudou durante a janela.
- `node scripts/verify-release-docs.mjs`: exit 0. `node scripts/docs-verify.mjs`: **exit 0** após recaptura sintética no HEAD `74eaa63e` (274 arquivos Markdown, 33 assets obrigatórios). `git diff --check`: exit 0.
- `python3 DEV/plans/usage_manager_queue.py`: 27/29 aceites; 14 EXTERNO/PARCIAL, 29 EXTERNO/NO_GO (27 ACEITO no SHA publicado).
- `nexus usage --refresh --json` (exit 0, 19 registros), `nexus explain codex --json` e `nexus runtime ps --json` às 16:59Z, somente leitura: `kivergmail` voltou a LIVE (5h 100%, semanal 16%) sem runtime ativo; `ia` LIVE 46%; `kiver.omegasistemas` RATE_LIMITED. `explain` confirma `ia` e `kivergmail` elegíveis — pré-condição de identidade elegível/inativa da T14 satisfeita.

**Arquivos e separação por tipo.** Local: 189 arquivos rastreados modificados, 2 removidos e 198 não rastreados (Go em `internal/`, Web em `web/src/`, scripts em `web/scripts/`, docs em `DEV/` e `docs/`). SDK: pin `v0.0.0-20261221125803-a871489849f4` e revisão `a871489849f4e0e130c72642522db2c4b470e51c`. Real: leitura oficial de quota via `nexus usage --refresh --json` e `nexus explain codex --json`. Visual: capturas locais acima, sem SHA publicado.

**Bloqueios e retomada.**

1. **T14** — sonda 20:14Z (somente leitura, sem prompt): `codex:kivergmail` CACHED elegível e sem runtime; `codex:ia`/`codex:kiver.omegasistemas` ESTIMATED `UNKNOWN_QUOTA` com runtimes ativos; `claude:ia1` CACHED `EXHAUSTED` (5h 0%) com runtime ativo; demais Claude com quota positiva. Falta sessão descartável autorizada com esgotamento natural observado e troca/retomada reais. Evidência: `DEV/validation/current/revisao-geral/USAGE_MANAGER_REAL.md`.

**Conclusão (atualizada 19:45Z).** **27/29 aceites** registrados; T27 passou a `ACEITO` no SHA publicado `df5127cc` (ver seção "T27 aceita no SHA publicado"). Resta apenas **T14 EXTERNO/PARCIAL**, portanto T29 permanece `EXTERNO/NO_GO` e a conclusão integral **não é declarada**.

**Próxima ação.** Para a T14, obter autorização para a sessão descartável e aguardar esgotamento natural (não fabricado). Depois, repetir o critério correspondente e reexecutar `python3 DEV/plans/usage_manager_queue.py`.

## 2026-12-21 — concorrência por perfil e `claude --continue` (18:25Z)

Mudanças verificadas na árvore `dd2b5910` (`release/v1.0.0`):

- Removida a exclusividade Nexus por perfil nos caminhos normais. Chamadas simultâneas da mesma geração passam pela admissão; cada uma conserva reserva independente. Proteções de geração desconhecida, mudança de identidade e `monitoring-only` permanecem.
- Claude agora enumera os `.jsonl` do diretório de projeto correspondente ao workspace e passa o nome de arquivo como ID de sessão. O teste reproduz a pasta alheia `-tmp-od-conn-test-pG91v8` e confirma que o resolver emite `--resume current-session`.
- `/usr/bin/env -u NEXUS_REAL_HOME go test ./internal/core/profilepolicy ./internal/core/fallback ./internal/control/launcher ./internal/core/provider/adapters/claude ./internal/app -count=1`: exit 0 em todos os cinco pacotes.
- Regressões específicas de descoberta e resolução Claude: exit 0. Testes de concorrência `-race`: execução direta `-count=10`, captura sandbox `-count=5` e admissão/profilepolicy `-count=3`, todos exit 0.
- `git diff --check`: exit 0. Consulta de referências `Exclusive`: sem enforcement por perfil nos caminhos normais; as duas ocorrências restantes são locks de manutenção no `usagegen` e TUI.
- Instalação local: `/home/desenvolvedor/.local/bin/nexus`, v1.0.1, SHA-256 `755ffbc042fc82859cf9813182a4c5eddc86d403f2f68c95cd3f8b627f4cc153`. Versão confirmada pelo próprio binário.

Não houve teste retomando uma sessão real com `--yolo`; a validação cobriu o adaptador e o resolver com arquivos de sessão sintéticos. O gate `go test ./...` continua sem status verde nesta execução por dependências GTK4/WebKitGTK 6 ausentes no host e problemas de ambiente registrados acima. T14 e T27 do plano seguem externos; esta correção não altera a contagem de aceite das 29 tarefas.

## 2026-12-21 — gates reexecutados após mudanças concorrentes (18:42Z)

Mudanças não minhas chegaram ao worktree às 18:00–18:02Z (containment/sandbox: `internal/core/fallback/fallback.go`, `internal/control/launcher/{launcher.go,sandbox_command.go,sandbox_run.go,sandbox_contained_linux.go,sandbox_contained_other.go}` e testes novos `contained_direct_linux_test.go`, `sandbox_concurrent_linux_test.go`, `sandbox_contained_other_test.go`, `sandbox_prestart_linux_test.go`), removendo exclusividade por perfil. Revalidado na árvore atual (HEAD `dd2b5910`):

- `go build -tags gtk3 ./internal/... ./cmd/...`: exit 0.
- `make quality` (sysroot GTK3 `/tmp/nexus-usage-builddeps-DOYPhU/sysroot`): exit 0 — 77 pacotes Go `ok`, 0 `FAIL`, golangci-lint 0 issues, Vitest 200 arquivos/1.231 testes, version-check; log `/tmp/quality6.log`.
- `go test -race -timeout=30m -count=1` nos 11 pacotes do gate: exit 0, 1124,99s, todos `ok`, zero `WARNING: DATA RACE`; nenhum `.go`/`.ts`/`.tsx`/`.scss` mudou durante a janela; log `/tmp/race_r2612b.log`.
- Testes novos com `-race -v`: `TestDirectExecutionRunsConsecutivelyUnderContainment`, `TestDirectExecutionAllowsConcurrentRun`, `TestSandboxCapturesAllowConcurrentSameProfileRuns`, `TestMonitoringAdmissionAcrossProcesses` (5 subtestes), `TestContainedCaptureOutputTempFailureAbortsBeforeSupervisorStart`, `TestUnsupportedCaptureRefusesBeforeDetachedDescendantCanStart` — todos PASS.
- `go test -count=1 -tags gtk3 ./internal/core/fallback ./internal/core/profilepolicy ./internal/control/launcher ./internal/control/handoff ./internal/control/registry`: exit 0.
- T25/T26 seguem ACEITOS com esta revalidação; T14 e T27 continuam externos; fila 26/29. Evidência adicional: `git diff --check` exit 0, `verify-release-docs.mjs` exit 0.

## T27 aceita no SHA publicado — 2026-12-21T19:45Z

**SHA publicado:** `df5127ccacd9e19e79d30580abd385ead50eb30f` em `origin/release/v1.0.0` (`git ls-remote origin refs/heads/release/v1.0.0`), commit do CI `docs(visual): recapture synthetic Web evidence for source 74eaa63efca6`.

**Correspondência código × capturas:** `git diff --name-only 74eaa63e df5127cc` retorna 12 arquivos, todos em `docs/assets/**` (0 arquivos de código). O commit `74eaa63e` (árvore testada nos gates) é o `source_sha` do manifesto recapturado.

**Verificação em clone descartável limpo do SHA publicado** (`/tmp/nexus-t27-check`, `git checkout published` = `df5127cc`, `git status --porcelain` vazio):

- `node scripts/docs-verify.mjs` → **exit 0** (`docs verification passed: 273 Markdown files, 33 required assets/files`).
- `node web/scripts/e2e-manager-reports.mjs` → **exit 0**: API autenticada real, banco descartável, conta sintética verificada, USD 12 → 0 → 12 (nunca 24), seis capturas PT-BR/EN/ES desktop/mobile, sem violações Axe nem erros de console/rede; evidência em `/tmp/nexus-manager-link-evidence-dvsxP7`.
- 66 testes de tour, anúncios, reveal, `managerAccountsModel` e `managerReportModel` verdes no mesmo clone.
- Manifesto `docs/assets/screenshots/manifest.json`: 11 capturas; `VIS-011` (Desktop) permanece `HISTORICAL`; as 10 superfícies Web `PASS` com `source_sha 74eaa63e`.

**Alinhamento local:** `release/v1.0.0` avançado por fast-forward até `df5127cc` (0/0 com `origin/release/v1.0.0`). Capturas locais duplicadas (geradas pelo mesmo script, bytes diferentes) preservadas em `git stash@{0}`.

**Matriz:** **27/29 aceites**; T27 `ACEITO`; resta apenas T14 `EXTERNO/PARCIAL`; T29 `EXTERNO/NO_GO`. Conclusão integral não declarada.

## Mudanças concorrentes no worktree — 2026-12-21T20:59Z

Outra sessão passou a alterar 27 arquivos (`internal/app/{control_cmd,core}.go`, `internal/control/web/{auth,bind,handlers_api,manager_lan,routes,server}.go`, `internal/nexus/store/manager_assignments*.go`, `web/src/app/ManagerPanelApp.*`, `web/src/features/usage/Manager*`, `web/src/features/usage/managerReportModel*`, `web/src/i18n/locales/*.ts`) entre 20:51Z e 20:56Z, implementando acesso interno sem senha ao Manager (`--manager-internal`/`--manager-allow-cidr`). Preservado; não reivindicado por esta execução.

Consequência na árvore atual (`git status` com 27 arquivos de código sujos sobre `df5127cc`): `node scripts/docs-verify.mjs` falha com `visual manifest cannot certify uncommitted visual changes for 74eaa63e`. `node scripts/verify-release-docs.mjs` e `git diff --check` seguem exit 0. Os gates de T05/T19/T20/T22/T25/T26/T27 permanecem válidos para o SHA `74eaa63e`/`df5127cc`; revalidar sobre a árvore final assim que a mudança concorrente fechar. Matriz inalterada: 27/29; T14 `EXTERNO/PARCIAL`; T29 `EXTERNO/NO_GO`.

## Revalidação parcial sobre árvore concorrente quiescente — 2026-12-21T22:10Z

Janela com worktree quiescente (sem edições em `.go/.ts/.tsx/.scss` desde 21:48Z); hash do diff `git diff HEAD -- internal web cmd` = `4d9b9f387ec2dafff55d5eed8c508d2cdacc5c528e02485a9bffb1e78b94f14f`, inalterado antes e depois dos comandos. HEAD `df5127cc`; 51 arquivos de código sujos (mudança concorrente).

- `go test -count=1 -tags gtk3 ./internal/control/web ./internal/app ./internal/nexus/store ./internal/nexus` (sysroot GTK3 `/tmp/nexus-usage-builddeps-DOYPhU/sysroot`): exit 0 (`control/web` 107s, `app` 24s, `store` 50s, `nexus` 226s).
- W parcial: `vitest run src/features/usage src/i18n src/features/work/featureAnnouncements.test.ts src/features/work/featureReveal.test.ts src/app/tour/tourTargets.test.ts` → 31 arquivos / 195 testes passaram; `npm run typecheck` exit 0.
- `node scripts/verify-release-docs.mjs` exit 0; `git diff --check` exit 0.
- `node scripts/docs-verify.mjs` **falha** (`visual manifest cannot certify uncommitted visual changes for 74eaa63e`: 15 arquivos visuais alterados pela sessão concorrente). Não é regressão deste plano; depende de recaptura/publicação da outra frente.

Escopo: confirma que os testes das áreas tocadas pela mudança concorrente passam no snapshot atual; não substitui os gates completos (`make quality`, `make web-verify`, race) nem altera a matriz: **27/29**; T14 `EXTERNO/PARCIAL`; T29 `EXTERNO/NO_GO`.

## `make quality` na árvore concorrente — 2026-12-21T22:17Z

Executado com sysroot GTK3 (`/tmp/nexus-usage-builddeps-DOYPhU/sysroot`) sobre o snapshot `4d9b9f38…` (inalterado antes/depois; log `/tmp/quality_2215.log`): **exit 2**. Prettier passou; `lint-go` falhou por 1 issue no código concorrente: `internal/app/control_cmd.go:370:45: 'clientes' is a misspelling of 'clients' (misspell)` (texto de ajuda de `--manager-internal`). Não corrigido aqui por pertencer à outra sessão. O gate fica pendente dessa correção; as aceitações de T25/T26 seguem ancoradas no SHA `74eaa63e`/`df5127cc`, onde `make quality` passou.

## 2026-12-21 — Manager independente sem login na LAN (22:13Z)

Implementado e instalado o acesso Manager sem senha, restrito ao CIDR privado explicitamente configurado. Em execução: `http://192.168.30.195:13001/manager`, bind exato em `192.168.30.195`, allowlist `192.168.30.0/24`. `/manager` 200; `/api/v1/session` 200, `role=manager`, sem `Set-Cookie`; `/api/v1/manager/report` e `/api/v1/manager/metrics` 200; `/api/v1/workspaces` 401. Sem túnel ou Remote Connect. A página cobre visão executiva, contas/alocações, relatórios, custos e renovações. O Manager recebe papel efêmero por requisição; mutações exigem origem e CSRF.

- `npm run quality:full` → exit 0: check de arquitetura/tokens, format, lint, styles, typecheck, Node 14/14, Vitest 203 arquivos/1.243 testes e build.
- `node web/scripts/e2e-manager-reports.mjs` → PASS com banco/conta sintéticos, lifecycle e reconciliação USD 12 → 0 → 12 → 12; 6 screenshots em PT-BR/EN/ES desktop/mobile, zero violações Axe e zero erros de console/rede. Evidência: `DEV/validation/current/revisao-geral/USAGE_MANAGER_INTERNAL_E2E_20261221/`.
- `go vet ./internal/control/web ./internal/app ./internal/nexus/store` → PASS. `go test -json -count=1 ./internal/control/web` → PASS (104,35 s). Race dos casos Manager web/app (`-count=3`) → PASS (80,83 s / 1,14 s); race de atribuições/histórico store (`-count=3`) → PASS (42,30 s). Race das suítes completas foi terminado pelo ambiente (exit 143; sem resultado conclusivo).
- `make build` → Nexus 1.0.1, `df5127cc`, SHA-256 `4b3bc78c74534756a1d808217eabc8f2ca2d16f3c8e15e82d104df57d29b8adb`. Instalado em `/home/desenvolvedor/.local/bin/nexus`; versão anterior preservada em `/tmp/nexus-manager-internal-20261221/nexus.before`. Smoke isolado do binário e da instância LAN registrados acima.
- `node scripts/verify-release-docs.mjs` e `git diff --check` → PASS. `docs-verify.mjs` do SHA publicado não valida alterações visuais locais não commitadas; o E2E local não substitui captura homologada no SHA publicado.

Nenhum commit, push ou publicação nesta execução. Para a árvore atual, **26/29 tarefas aceitas**: T14 depende de sessão descartável autorizada e esgotamento natural observado; T27 volta a `EXTERNO/PARCIAL` até a captura no SHA exato desta UI; T29 continua `EXTERNO/NO_GO`. O aceite publicado anterior da T27 permanece válido somente para o source SHA então associado.

## Atualização do gate Go — 2026-12-21T22:49Z

O achado anterior de `misspell` em `clientes` é de um snapshot antigo; `internal/app/control_cmd.go` agora diz “máquinas”. Uma nova execução de `make quality GO_TAGS=gtk3` com o sysroot GTK3 encerrou com exit 143 durante `lint-go`. Não houve saída conclusiva do linter ou da suíte Go: não marcar o gate como aprovado nem atribuir o encerramento a uma falha de código. O `npm run quality:full` continua aprovado separadamente; os testes Go focados e `go vet` também continuam válidos.

## Gates completos sobre a árvore atual — 2026-12-21T22:59Z

Snapshot: HEAD `df5127cc`, 51 arquivos de código sujos da frente concorrente; hash `git diff HEAD -- internal web cmd` = `acbd28342f7b37a2342921ba10fe831a19322d85ada922cbb9417e97192117b7`, inalterado antes e depois de todos os comandos. Única alteração desta execução: `internal/app/control_cmd.go:370`, `clientes` → `máquinas` (texto de ajuda) para remover o `misspell` do gate anterior.

- `make quality` (sysroot GTK3 `/tmp/nexus-usage-builddeps-DOYPhU/sysroot`): **exit 0** — Prettier, ESLint, Stylelint, TypeScript, `lint-go` 0 issues, **77 pacotes Go `ok`**, Vitest **203 arquivos / 1.243 testes**, `version-check` PASS. Log `/tmp/quality_2228.log`.
- `make web-verify`: **exit 0**, 10/10 gates PASS; relatório `DEV/validation/FRONTEND_LATEST.md` datado `2026-12-21T22-37-33Z`. Log `/tmp/webverify_2235.log`.
- `make security`: **exit 0** — 0 vulnerabilidades alcançáveis; 10 em módulos sem caminho de chamada. Log `/tmp/security_2235.log`.
- `go test -race -timeout=30m -count=1 -tags gtk3` nos 11 pacotes (`scheduler`, `fallback`, `profilepolicy`, `registry`, `host`, `handoff`, `nexus`, `nexus/store`, `control/web`, `app`, `control/launcher`): **exit 0**, 11 `ok`, zero `WARNING: DATA RACE`, zero `FAIL`. Log `/tmp/race_2235.log`.
- A tentativa concorrente de `make quality GO_TAGS=gtk3` às 22:49Z terminou com exit 143 (encerrada pelo ambiente durante `lint-go`); este registro usa a execução completa de 22:35Z, cujo log contém 77 `ok` e contrato de versão aprovado.
- `node scripts/docs-verify.mjs` continua **falhando** para a árvore suja (manifesto visual de `74eaa63e` não cobre a UI nova), mantendo **T27 `EXTERNO/PARCIAL`**.

**Matriz:** **26/29**; T14 `EXTERNO/PARCIAL`; T27 `EXTERNO/PARCIAL`; T29 `EXTERNO/NO_GO`. T25/T26 revalidados na árvore atual; a aceitação de T27 vale apenas para `df5127cc`/`74eaa63e`.

## T27 aceita no SHA publicado — 2026-12-22T00:45Z

**Publicação (autorizada pelo usuário em “faca”):** commits `985d6a00` (código: Manager interno LAN, `--manager-internal`/`--manager-allow-cidr`, sessão efêmera sem cookie, Workspace inacessível, mutações com Origin/CSRF; texto de ajuda ajustado para o `misspell`) e `c212638e` (documentação/evidências) enviados a `origin/release/v1.0.0`. O workflow `Refresh synthetic documentation captures` recapturou as 10 superfícies Web para `source_sha c212638eb4f705dbc842e71868ae873d4720d37a` e publicou `6826c801cc745642c08cc7a90b4c220c27e2a587` (`docs(visual): recapture synthetic Web evidence for source c212638eb4f7`). Diff `c212638e..6826c801`: 12 arquivos, todos `docs/assets/**` (0 de código). `release/v1.0.0` local avançado por fast-forward até `6826c801` (0/0 com o remoto).

**Verificação em clone descartável limpo de `6826c801`** (`/tmp/nexus-t27-6826`, `git status --porcelain` vazio):
- `node scripts/docs-verify.mjs` → **exit 0** (`docs verification passed: 274 Markdown files, 33 required assets/files`).
- `node scripts/verify-release-docs.mjs` → exit 0.
- `cd web && node scripts/e2e-manager-reports.mjs` → **exit 0**: API autenticada real, banco sintético descartável, USD 12 → 0 → 12 → 12 (nunca 24), seis capturas executivas PT-BR/EN/ES desktop/mobile, sem violações Axe nem erros de console/rede; evidência `/tmp/nexus-manager-link-evidence-xnx10x`.
- Vitest W (`usage`, `i18n`, tour/anúncios): 31 arquivos / 195 testes passaram.
- Manifesto: `source_sha c212638e`, 11 capturas; `VIS-011` `HISTORICAL`; 10 Web `PASS` com `source_sha c212638e`.

**Matriz:** **27/29**; T27 `ACEITO`; resta apenas **T14 `EXTERNO/PARCIAL`**; T29 `EXTERNO/NO_GO`. Conclusão integral não declarada.

## Sonda T14 após autorização — 2026-12-22T00:35Z

`nexus usage --refresh --json`: todas as identidades autenticadas com quota positiva (ex.: `codex:kivergmail` 5h 100%/semanal 16%, `codex:ia` semanal 45%, `claude:ia1` 5h 41%/semanal 64%, `claude:ia3` 100%/100%, além de AGY). Nenhuma identidade está naturalmente esgotada agora; o usuário autorizou a ação (“faca”), mas o critério proíbe fabricar esgotamento com consumo deliberado. Permanece `EXTERNO/PARCIAL` até ocorrer esgotamento natural observável em sessão descartável autorizada.

## Revisão independente Claude — resolução Manager (2026-12-22T00:58Z)

**Tipo:** revisão estática somente leitura, não é teste nem PoC. Artifact com prompt e saída bruta: `.omx/artifacts/claude-usage-manager-resolution-20261222T0058Z.md`.

- Remoto `release/v1.0.0` consultado com `git ls-remote`: `6826c801cc745642c08cc7a90b4c220c27e2a587`, igual ao HEAD local.
- `systemctl --user is-active nexus-manager-internal.service` → `inactive`.
- `node scripts/docs-verify.mjs` → exit 0, 274 Markdown e 33 assets.
- `node web/scripts/e2e-manager-reports.mjs` → PASS antes da revisão: API local com dados sintéticos, USD 12→0→12→12, seis capturas desktop/mobile PT-BR/EN/ES, Axe e erros de console limpos. Não prova mitigação Host nem comportamento do diff Go.
- Claude encontrou no código risco alto de leitura por Host/DNS rebinding; não relatou caminho prático de escrita, sem PoC. Identificou também reconciliação global de chats e tarefas de fundo no processo Manager. Esses riscos impedem religar o serviço.
- Reabertas 08,09,10,11,12,13,15,16,17,18,20,21,22,25,26,27; **11/29 aceitas** para a árvore dirty (16 abertas, T14 externa e T29 NO_GO). A integração da análise de design Claude já arquivada em `.omx/artifacts/claude-manager-design-20261221T204004Z.md` adiciona achados no agrupamento por provedor, cobertura de ociosidade por grupo, custos/CSV, previsão e preservação de rascunho. T27 segue válida no SHA `6826c801`, mas aberta para o próximo candidato. Nenhum gate foi atribuído aos fontes dirty.
- Plano executável e critérios de aceite atualizados em `docs/superpowers/plans/2026-12-18-usage-manager.md`. Gates Go completos anteriores pertencem a snapshot anterior; nenhum resultado deles é atribuído a este dirty diff. Sem commit/push/start de serviço.

## 2026-12-22 — S1–S5 Manager LAN (boundary, mux, passivo, docs)

**Escopo:** `release/v1.0.0`, working tree dirty (baseline HEAD `db872b0e540f50d89946e8170bfb04a430027379`; origin `6826c801`). Sem commit/push; serviço permanece inativo.

- **S1/S2** — `internal/control/web/manager_lan_boundary_test.go` (novo): Host exato do listener com porta; aceita `127.0.0.1:<porta>` e `localhost:<porta>` em loopback; rejeita Host vazio, `nexus.dev`, domínio externo, porta errada, trailing dot e `localhost.evil`; peer fora do CIDR; `Sec-Fetch-Site: cross-site` em GET/HEAD/OPTIONS; ausência/presença de `Sec-Fetch-Site` permitida; `managerInternalBoundary` nunca invoca o handler interno em recusa (contador). Implementação: `managerLANAllowed`, `managerHostAllowed`, `managerInternalBoundary` em `server.go`, aplicados antes de CORS/OPTIONS/rotas/SPA/assets.
- **S3** — `registerManagerInternalRoutes` em `routes.go`: mux deny-by-default com sessão Manager efêmera (sem cookie reutilizável), relatórios, atribuição, assinaturas, capacidade, custo e recursos. `/api/v1/health`, bootstrap, pair, desktop bootstrap, shared observations, Browser MCP e Workspace retornam 404/403; token de bootstrap válido não cria sessão Controller (`TestManagerLANBootstrapTokenDoesNotIssueControllerSession`).
- **S4** — processo passivo: `Core.Start` não inicia monitores de quota/capacidade nem reaper quando `ManagerInternal`; `Server.startBackgroundServices` não reconcilia chat runs, não inicia attention push nem publica endpoint Browser nesse modo (`TestManagerLANStartIsPassive`). `TestManagerInternalSessionBootstrapDoesNotIssueReusableCookie` ajustado para o listener real.
- **S5** — `docs/architecture/manager-accounts.md` e `docs/cli/README.md` documentam bind/CIDR/Host, ausência de login e risco residual, processo passivo/frescor, superfície de rotas, operação e recuperação.

**Comandos e resultados:**

```
go test -count=1 -tags gtk3 ./internal/control/web -run 'TestManagerLAN'        → ok 0.188s (exit 0)
go test -count=1 -tags gtk3 ./internal/control/web -run 'TestManagerLAN|TestManagerInternal|TestManagerRole' → ok 0.178s (exit 0)
go test -count=1 -tags gtk3 ./internal/control/web                              → ok 106.337s (exit 0)
go test -race -count=1 -tags gtk3 ./internal/control/web -run 'Manager|Monitoring|Bootstrap|Origin' → ok 37.499s (exit 0)
go test -count=1 -tags gtk3 ./internal/control/web -run 'TestManagerLAN' (após teste de boundary) → ok 0.188s (exit 0)
go build -tags gtk3 ./internal/... ./cmd/...                                   → exit 0
node scripts/docs-verify.mjs                                                   → 274 Markdown, 33 assets, exit 0
git diff --check                                                               → sem saída
```

**Observação:** o teste de boundary adicionado depois da execução `-race` foi validado apenas sem race; repetir em V1. Gates completos restantes (Go full race, `make quality`, `make web-verify`, `make security`, E2E, V1) ainda não reexecutados sobre a árvore congelada.

## 2026-12-22T02:35Z — D2 e correções parciais T20

**Árvore:** `release/v1.0.0`, HEAD `9d7d0ec5365620af9c2bbe4420347e49ab52c518`, remoto `6826c801cc745642c08cc7a90b4c220c27e2a587` (3 à frente, 0 atrás). Alterações locais compartilhadas preservadas. Unidade Manager inativa. Hash agregado dos 12 arquivos Web tocados neste registro (sha256sum por arquivo, em ordem listada no comando): `f5ffcbd2b262a835b5460bbebec0b4936f689f7017b956eaa2d57acd23592145`.

- **D2:** `preventive_switching` tem consentimento próprio, padrão desligado, separado de `automatic_fallback`. A interface existente de balanceamento explica o limiar e exige comutação entre turnos; anúncio de recurso e textos PT-BR/EN/ES atualizados. Testes focados: `npm --prefix web exec -- vitest run src/features/usage/managerReportModel.test.ts src/features/usage/ManagerReportGroups.test.tsx src/features/usage/UsageBalancingPanel.test.tsx src/features/work/featureAnnouncements.test.ts` → exit 0, 4 arquivos/25 testes. `npm --prefix web run typecheck` → exit 0. Prettier check dos 12 arquivos acima → exit 0. Estes resultados cobrem apenas os arquivos listados, não o gate Web integral.
- **T20 parcial:** os grupos de relatório agora agregam evidência de custo reportado uma vez por conta e janela (inclusive USD 0 observado), preservando custos equivalentes/inferidos como classes separadas. A chave de janela já inclui provedor. Os testes acima incluem agregação por conta com múltiplas janelas e a distinção entre zero medido e ausência de observação. T20 segue aberto até os gates W/E2E e revalidação da árvore congelada.
- **Documentação:** `git diff --check` → exit 0. `node scripts/docs-verify.mjs` → exit 1, corretamente: o manifesto não certifica alterações visuais não publicadas em `ManagerReportGroups.tsx`, `UsageBalancingPanel.tsx`, `managerReportModel.ts`, `featureAnnouncements.ts`, três locales e `nexus/api.ts`. Sem atualizar manifesto ou reutilizar captura antiga; T26/T27 permanecem NO_GO até evidência no candidato permitido.
- **Efeito relacionado:** a documentação de Manager agora esclarece que mudança de responsável, equipe ou ownership reinicia o limite histórico, enquanto alteração de meta ou rótulo do plano não. `TestManagerTargetPreservesAssignmentBoundary` já cobre mudança de equipe e meta; reexecutar no gate Go da árvore atual.

Uma suite `go test -race -count=1 -tags gtk3 ./internal/core/scheduler ./internal/nexus ./internal/app ./internal/control/host ./internal/control/driver ./internal/control/handoff ./internal/nexus/store` estava ativa ao registrar este ponto; seu resultado não é atribuído nesta seção. A suite própria seguinte está registrada abaixo.

## 2026-12-22T02:49Z — Go race parcial, ambiente concorrente

**Árvore testada:** HEAD `9d7d0ec5365620af9c2bbe4420347e49ab52c518`, alterações locais em arquivos Go. Hash agregado do diff Go de `internal/app`, `internal/control/web`, `internal/core/config` e `internal/nexus`, incluindo hashes dos quatro arquivos Go novos: `91692885fdb2793ed0075f1f8d6e1bd1b3d71a029dcdf3ec6148fe3292e7b94e`.

```
GOCACHE=/tmp/nexus-manager-root-gocache-20261222 go test -race -count=1 -tags gtk3 ./internal/core/config ./internal/core/profilepolicy ./internal/core/scheduler ./internal/control/registry ./internal/control/handoff ./internal/control/host ./internal/control/launcher ./internal/app ./internal/control/web ./internal/nexus ./internal/nexus/store
```

**Exit 1, não é gate aprovado.** Passaram config (2.5 s), profilepolicy (34.4 s), scheduler (4.9 s), registry (11.6 s), handoff (29.5 s), host (16.0 s), launcher (22.1 s) e app (141.1 s). `internal/control/web` falhou quando o TestMain não conseguiu gravar arquivos em `/tmp/ai-control-web-test-519960310` (`ENOSPC`); os testes de shared observations retornaram 400/503 em cascata. `internal/nexus` e `internal/nexus/store` excederam o timeout de 10 min durante migrações SQLite (`TestInteractiveLeadReservationCanBeReleasedAndReclaimed` e `TestProjectIntelligenceScanNullLeaseOwner`). A captura ocorreu enquanto outra execução com `-race` (PID 57191, mesmas áreas nexus/store) também usava CPU e temporários. Após a limpeza automática, `/tmp` tinha 48 GiB livres e 62% dos inodes; isso não identifica retrospectivamente se o ENOSPC foi quota ou pressão transitória. Nenhum arquivo foi apagado.

**Recuperação:** esperar a execução concorrente e repetir os dois casos SQLite e o pacote Web sem concorrência, com `-p 1`, `GOCACHE` isolado e `TMPDIR` criado pelo executor em `/home/desenvolvedor/.cache`. Até esses resultados, 08–13/25 permanecem abertos. Ver também o diagnóstico no `DEV/HANDOFF.md`.

## 2026-12-22T02:52Z — SQLite focado e suites completas em série

Após PID 57191 sair, os casos que haviam expirado passaram sem concorrência:

```
TMPDIR=/home/desenvolvedor/.cache/nexus-manager-go-tmp.BpBVX3 GOCACHE=/tmp/nexus-manager-root-gocache-20261222 go test -p 1 -race -count=1 -tags gtk3 -timeout 5m ./internal/nexus ./internal/nexus/store -run 'TestInteractiveLeadReservationCanBeReleasedAndReclaimed|TestProjectIntelligenceScanNullLeaseOwner'
```

Exit 0: nexus 5.043s, store 4.409s. A suite completa de `internal/control/web`, `internal/nexus` e `internal/nexus/store` agora roda serialmente com `-p 1`, GOCACHE isolado, TMPDIR persistente e timeout de 20m por pacote. Ainda sem resultado integral.

## 2026-12-22T03:20Z — gates focados, Web/E2E e correções de descoberta/cache

**Escopo:** mesma árvore dirty sobre `9d7d0ec5` (sem commit/push; serviço Manager continua inativo). Nenhum gate acima foi descartado; esta rodada complementa os resultados parciais enquanto outra suíte serial (`go test -p 1 -race ... ./internal/control/web ./internal/nexus ./internal/nexus/store`, PID 203474) estava em execução — nenhum teste pesado foi rodado em paralelo a ela além dos listados que já terminaram.

**Correções desta rodada:**

- `web/src/i18n/locales/{en,es,pt-BR}.ts`: adicionadas as chaves-base `usage.managerReportMeasuredObservations` (o audit estático exige a chave base além de `_one`/`_other`). `vitest` de Usage/i18n voltou a passar.
- `internal/control/web/auth_store.go`: `readListenState` aceita `ListenState.ManagerInternal` sem sondar `/api/v1/health` (rota intencionalmente ausente no modo Manager; a descoberta continua condicionada a `processAlive`). Corrige `nexus web url` e a inicialização do E2E Manager. Novo teste `TestReadListenStateAcceptsLiveManagerServerWithoutHealthRoute`.
- `internal/control/web/server.go`: removida anotação de tipo redundante (`QF1011`, staticcheck) em `handler := withGzip(mux)`.
- `web/scripts/e2e-manager-reports.mjs`: asserções atualizadas para o contrato deny-by-default (`/api/v1/workspaces` e monitoramento 404/403/401) e para o snapshot de inventário de 15s (polling de até 20s ao alternar a conta offline).

**Comandos e resultados:**

```
go test -race -count=1 -tags gtk3 ./internal/core/quota ./internal/core/scheduler ./internal/nexus -run 'Eligibility|Balanced|Continuity|Fallback' → ok (1.059s / 4.548s / 50.864s) exit 0
go test -race -count=1 -tags gtk3 ./internal/core/scheduler ./internal/nexus -run 'Alias|Rotation|Continuity|Balanced' → ok (4.811s / 38.166s) exit 0
go test -race -count=3 -tags gtk3 ./internal/core/scheduler -run 'Balanced|Rotation' → ok 10.227s exit 0
go test -race -count=1 -tags gtk3 ./internal/control/registry ./internal/control/handoff ./internal/nexus -run 'Claim|Handoff|Continuity|QuotaMonitor' → ok exit 0
go test -race -count=1 -tags gtk3 ./internal/control/registry ./internal/control/handoff ./internal/nexus -run 'Recovery|Continuity|Rollback' → ok exit 0
go test -race -count=1 -tags gtk3 ./internal/core/profilepolicy ./internal/core/fallback ./internal/control/driver ./internal/control/launcher ./internal/app ./internal/nexus -run 'Monitoring|ExecutionPolicy' → ok exit 0
go test -race -count=3 -tags gtk3 ./internal/core/profilepolicy ./internal/control/launcher ./internal/profile -run 'Admission|Monitoring|Recreated' → ok (96.918s / 27.281s / 5.374s) exit 0
go test -race -count=1 -tags gtk3 ./internal/control/host ./internal/control/handoff ./internal/control/web ./internal/nexus -run 'Continuity|TerminalHandoff|Discover|Rollback' → ok exit 0
go test -race -count=1 -tags gtk3 ./internal/control/web -run 'Monitoring|ManagerRole' → ok 5.188s exit 0
go test -count=1 -tags gtk3 ./internal/nexus/store -run Manager → ok 3.928s exit 0
go test -count=1 -tags gtk3 ./internal/nexus/store ./internal/control/web -run 'Manager|Manual' → ok exit 0
go test -count=1 -tags gtk3 ./internal/nexus/store -run 'Manager|Coverage' → ok 3.324s exit 0
go test -count=1 -tags gtk3 ./internal/control/web -run 'Manager|Monitoring' → ok 1.921s exit 0
go test -count=1 -tags gtk3 ./internal/control/web -run 'TestReadListenState|TestListenStateRoundTrip' → ok exit 0
vitest run src/features/usage src/i18n src/features/work/featureAnnouncements.test.ts src/features/work/featureReveal.test.ts src/app/tour/tourTargets.test.ts → 32 files / 199 tests passed, exit 0
npm run typecheck / lint / lint:styles / check:styles / format:check / build → exit 0
node web/scripts/e2e-manager-reports.mjs → PASS (47.72s) exit 0; evidência /tmp/nexus-manager-link-evidence-9FZM7u
make format-check → exit 0
make lint-go GO_TAGS=gtk3 → 0 issues exit 0
make security GO_TAGS=gtk3 → 0 vulnerabilidades alcançáveis exit 0
make web-verify → PASS, relatório DEV/validation/FRONTEND_LATEST.md (2026-12-22T03-15-33Z) exit 0
go test -race ... ./internal/nexus/store (isolado TestMissionScheduleClaimIsAtomicAcrossWorkers) → ok 4.253s
go test -race ... ./internal/nexus -run TestStopWaitsForInFlightSafeApplyAndStopsCommittedGeneration → ok 4.367s
```

**Inconclusivo:** execuções `-race` dos pacotes grandes `internal/nexus`/`internal/nexus/store` em lote timeout (900s/600s) com stack em `store.Open`/migrate; o mesmo binário de teste isolado passou rápido. A causa concorrente confirmada foi outra suíte serial em execução (PID 203474) e, segundo o registro 02:49Z, um episódio de ENOSPC no temp dir do TestMain de web. Repetir os pacotes completos isoladamente após o término do PID 203474. `make quality` completo (test-go + test-frontend) não foi executado nesta rodada.

## 2026-12-22T03:30Z — D1 bracketed paste no draft

**Causa raiz:** `draftState` tratava qualquer entrada iniciada por `ESC` como sequência sem texto e ignorava o conteúdo entre `ESC[200~` e `ESC[201~`; colar texto não marcava rascunho e fragmentos entre chunks podiam perder a detecção. Além disso, `processAttachedInput` não alimentava o rastreador e `CmdSubmitPrompt` não limpava o draft.

**Mudança:** `internal/control/host/input_draft.go` ganhou `draftTracker` com estado de paste (`inPaste` e `partial` para marcadores partidos entre chunks); CR/Ctrl-C/Ctrl-U dentro do paste são texto, não submit/clear; `SessionHost` mantém o tracker; `processAttachedInput` e `CmdInput` rastreiam a entrada; `CmdSubmitPrompt` chama `clearInputDraftLocked`. Testes novos em `input_draft_test.go` cobrem paste completo, com CR embutido, fragmentado byte a byte, marcador parcial isolado e Enter fora do paste.

```
go test -count=1 -tags gtk3 ./internal/control/host -run 'TestDraft' → ok 0.009s exit 0
go test -count=1 -tags gtk3 ./internal/control/host → ok 2.196s exit 0
go test -count=1 -tags gtk3 ./internal/control/host ./internal/nexus -run 'Draft|Continuity|Preventive' → ok exit 0
```
*** [DEV/WORKLOG.md#BA0C]

## 2026-12-22T03:30Z — D1 bracketed paste no draft

Implementado o rastreamento stateful de bracketed paste em `internal/control/host/input_draft.go` (`draftTracker` com `inPaste` e `partial` para sequências partidas entre chunks). Entrada dentro de `ESC[200~ ... ESC[201~` é texto: CR/Ctrl-C/Ctrl-U não enviam nem limpam o draft; Enter fora do paste continua limpando. `processAttachedInput` passou a alimentar o rastreador, e `CmdSubmitPrompt` limpa o draft explicitamente. Testes `TestDraftTrackerBracketedPaste` cobrem paste completo, com CR embutido, fragmentado e marcador parcial. Suíte `internal/control/host` completa e recorte `Draft|Continuity|Preventive` de `internal/nexus` passaram (exit 0).

## 2026-12-22T03:32Z — D3/D4/D5 e falso vermelho por ambiente

A execução `go test ./internal/core/scheduler -run 'OpenSessions|Balanced'` falhou porque o shell da sessão exporta `NEXUS_DATA_DIR`, `NEXUS_STATE_DIR`, `NEXUS_CONFIG_DIR` e `AI_MANAGER_DATA_DIR` apontando para um diretório compartilhado (`/tmp/tmp.kGBLq0UFY1`); `t.Setenv("AI_CLI_STATE_DIR", ...)` não sobrepõe `NEXUS_STATE_DIR`, e o cursor `account-rotation.json` e `cooldowns.json` vazaram entre testes (primeiro retorno `account-b`/`account-c`, contagem 12/12 e cooldown falso). Com as variáveis `NEXUS_*`/`AI_*` limpas, `go test -count=1 -tags gtk3 ./internal/core/scheduler -run 'Balanced|OpenSessions'` passou (0.964s). Não foi alterado código de produto por essa falha.

Testes nomeados das frentes D3–D5, com o mesmo ambiente limpo:

```
go test -count=1 -tags gtk3 ./internal/core/scheduler -run 'TestBalancedDistributionAcrossProcesses|TestRotationCountsVerifiedAccountOnce|TestOpenSessions' → ok 0.552s
go test -count=1 -tags gtk3 ./internal/control/handoff -run 'TestContinuityPTYEndToEnd' → ok 0.110s
go test -count=1 -tags gtk3 ./internal/control/launcher -run 'TestMonitoringAdmissionAcrossProcesses' → ok 0.383s
go test -count=1 -tags gtk3 ./internal/nexus -run 'TestPreventiveSwitchEndToEnd' → ok 0.259s
go test -count=1 -tags gtk3 ./internal/core/provider/adapters/claude -run 'ListConversations|ProjectDirName' → ok 0.007s
go test -count=1 -tags gtk3 ./internal/nexus -run 'Preventive|ApproachingLimit' → ok 0.230s
go test -race -count=1 -tags gtk3 ./internal/control/host -run 'TestDraft' → ok 1.041s
```

Observação: nos comandos acima é necessário remover `NEXUS_DATA_DIR/NEXUS_STATE_DIR/NEXUS_CONFIG_DIR/AI_MANAGER_*` herdados do shell desta sessão; caso contrário, cursor/cooldowns compartilhados contaminam testes unitários do scheduler.

## 2026-12-22T03:55Z — D2 guard, D3 cursor com sessão aberta, panic nil registry

**D2 (consentimento preventivo no guard):** `continuityGuard` e `wireQuotaContinuity` exigiam `automaticContinuityEnabled()` mesmo para `ContinuityApproachingLimit`, anulando o opt-in separado `preventive_switching`; exigiram `preventiveSwitchingEnabled()` no ramo preventivo. `preventive_continuity_e2e_test.go` agora roda com `AutomaticFallback=false, PreventiveSwitching=true`, prova o bloqueio por `nexus.input_draft=true` antes da troca e depois libera. PASS.

**D3 (cursor ignorado com sessões abertas):** `SelectNextBalancedProfile` desviava para `SelectBestProfile` sempre que `identityLoad` era não vazio, perdendo o cursor persistido em empates; novo `rotateLoadAwareSelection` escolhe entre líderes empatados usando `account-rotation.json` sob lock, preservando a ordem por carga. Teste novo `TestBalancedWithOpenSessionRotatesTiedProfilesByCursor` (um contador permanece ocupado; três seletores novos retornam a→b→a). `go test -count=1 ./internal/core/scheduler` e `-race -run 'OpenSessions|Balanced'` PASS.

**Regressão corrigida:** `processAttachedInput` chamava `trackInputDraftLocked` sem `sh.registry`, causando panic em `TestSessionHostRawAttachByteStreamRecoalescesCSIAndSS3`; `setInputDraftLocked` agora ignora persistência quando `registry == nil`. `go test -count=1 ./internal/control/host` PASS.

```
go test -count=1 -tags gtk3 ./internal/core/scheduler → ok 1.432s
go test -race -count=1 -tags gtk3 ./internal/core/scheduler -run 'OpenSessions|Balanced' → ok 4.438s
go test -count=1 -tags gtk3 ./internal/nexus -run 'PreventiveSwitchEndToEnd|PreventiveSwitchingHasSeparateOptIn|Preventive' → ok 0.416s
go test -count=1 -tags gtk3 ./internal/control/host → ok 1.986s
```

**V1 em andamento:** suíte `-race` serial dos 14 pacotes (`/tmp/nexus_v1_race.log`) iniciada antes destas correções; host falhou pelo panic já corrigido; será repetida a suíte afetada após término.

## Retomada — parecer independente Claude e reconciliação do Manager

**Parecer externo:** `nexus claude -p` via conta disponível do Nexus, somente leitura. Prompt e resposta em `.omx/artifacts/claude-manager-design-review-20261222T034648Z.md`. Claude não executou testes nem abriu navegador. Confronto estático no código confirmou os achados a seguir, ainda sem casos de reprodução novos:

- `internal/nexus/capacitymonitor/monitor.go` poda `capacity_pace_samples` após 72h, apesar de `/manager/report` permitir 7/30/90 dias.
- `internal/control/web/handlers_manager_report.go` descarta contas não autenticadas e omite janelas de contas verificadas sem pessoa/equipe; mensalidade/renovação de uma atribuição online não sobrevivem no relatório se a conta desconecta.
- `ManagerReportsPanel.tsx` usa `generated_at` como “última observação”; a hora é de geração. O modo LAN é deliberadamente passivo, mas os cartões ainda não mostram idade real nem indisponibilidade de coleta.
- `ManagerPanelApp.tsx` deixa overview e contas montados; overview e contas consultam atribuições/métricas separadamente mesmo quando uma vista está oculta. O overview corta alertas em seis, não ordena explicitamente por gravidade, não leva pessoa/equipe à decisão, não mostra excedente de renovações, exibe chaves técnicas e usa barra de utilizado enquanto a lista usa restante.
- `managerReportModel.ts` calcula custos sem separar titularidade `company/personal/unknown`; custos antes do limite corrente da atribuição não entram nem no bucket `unattributed_cost`.
- `routes.go` mantém endpoints internos de capacidade/custo sem consumidor; `handlers_manager_resources.go` serializa o `ProviderAccount` inteiro. A documentação descreve “leitura padrão”, enquanto o middleware permite escrita de atribuições/assinaturas dentro do CIDR.

O plano M30–M38 acrescenta critérios sem alterar a contagem original T01–T29. A sugestão de Claude para somente leitura por padrão não foi adotada porque conflita com a necessidade do usuário de gerir dados na página; escrita continua restrita à LAN e o risco de confiança por CIDR permanece documentado.

**Validações desta retomada:** `git ls-remote origin refs/heads/release/v1.0.0` retornou `9d7d0ec5365620af9c2bbe4420347e49ab52c518`, igual a HEAD; a atualização remota veio de fora desta sessão. W (32 arquivos/199 testes), typecheck, ESLint, Stylelint, format, check:styles, `make web-verify`, E2E Manager e E2E de balanceamento passaram. Race serial de `internal/control/web`, `internal/nexus`, `internal/nexus/store` passou. Capturas locais sintéticas foram inspecionadas em desktop PT-BR e mobile EN: os cards cabem sem rolagem horizontal aparente, a segunda vista é acessível por rolagem; esses screenshots não certificam SHA publicado. `make quality` com sysroot GTK3 chegou a `test-go` e terminou exit 143, causa não identificada; `make security` ainda não foi repetido nesta árvore. `docs-verify` exit 1 pelas mudanças visuais dirty sem captura no SHA candidato. A matriz permanece 11/29; não há aceite T27/T29 nem prova T14.

## 2026-12-22T05:20Z — Aceite local M30–M38 e gates atuais

**M30–M38 ACEITOS localmente:**

| ID | Entrega | Prova |
|---|---|---|
| M30 | Retenção de 90 dias e primeira/última observação por dimensão. | `TestCapacityPaceRetentionKeepsNinetyDaysAndPrunesOlderSamples`; full store/nexus. |
| M31 | Relatório mantém assinatura/renovação de conta offline. | `TestManagerReportKeepsOfflineAssignmentsAndUnassignedHistoryAcrossNinetyDays`; E2E Manager. |
| M32 | Histórico sem atribuição não é transferido retroativamente. | O teste acima verifica ciclo sem pessoa/equipe de 80 dias e conta offline de 60 dias. |
| M33 | Custos separados por titularidade/moeda e período pré-atribuição; CSV com período/geração/filtro. | `TestManagerReportSeparatesCostEvidenceAndAttribution`, modelos/CSV, E2E DB/CSV. |
| M34 | `observed_at` real, erro explícito e snapshot anterior mantido com aviso stale. | Handler tests e `ManagerReportsPanel.cost.test.tsx`; full Web. |
| M35 | Requests concorrentes coalescidos e polling só na vista/aba ativa. | `managerReadRequests.test.ts`, `ManagerPanelApp.test.tsx`, sync tests. |
| M36 | Visão acionável e responsiva, com uso/restante, cobertura e rótulos localizados. | Overview tests; 6 capturas desktop/mobile PT-BR/EN/ES, Axe sem violações. |
| M37 | Renovações passadas/próximas, URL, tour único e proveniência sem inferir pessoa. | Overview/History/announcement/tour tests e E2E Manager. |
| M38 | DTO allowlist e 404 para endpoints internos sem consumidor. | Testes DTO, snapshot e mux LAN. |

**Gates:**

```
npm run quality (web) → PASS, 206 arquivos/1.257 testes; check:styles, format, ESLint, Stylelint e TypeScript
make web-verify → PASS; DEV/validation/FRONTEND_2026-12-22T05-17-15Z.md
node web/scripts/e2e-manager-reports.mjs → PASS; seis capturas; Axe limpo; /tmp/nexus-manager-link-evidence-Rtbmt8
go test -count=1 -tags=gtk3 ./internal/nexus ./internal/nexus/store ./internal/control/web ./internal/nexus/capacitymonitor → PASS (220.830s / 52.831s / 106.247s / 5.555s)
go test -race -count=1 -tags=gtk3 ./internal/nexus/store ./internal/control/web ./internal/nexus/capacitymonitor -run 'TestCapacityPaceRetentionKeepsNinetyDaysAndPrunesOlderSamples|TestManagerReportKeepsOfflineAssignmentsAndUnassignedHistoryAcrossNinetyDays|TestManagerReportDeduplicatesAliasesAndKeepsTeamOnlyHistory|TestManagerReportSeparatesCostEvidenceAndAttribution|TestManagerReportWithoutCostEvidenceStaysUnknown|TestManagerResourceDTOAllowsOnlyManagerFields|TestManagerResourceInventoryReusesShortLivedSnapshot|TestManagerInternalResourcesRouteUsesSnapshot|TestManagerLANManagerMuxDeniesNonManagerRoutes|TestManagerHistoryCarriesSessionAuditProvenanceWithoutHumanIdentity' → PASS (store 4.485s; web 21.487s; capacitymonitor 1.078s)
GOFLAGS='-tags=gtk3' golangci-lint run ./internal/control/web ./internal/nexus/store ./internal/nexus/capacitymonitor → PASS, 0 issues
```

`make quality GO_TAGS=gtk3` parou no `lint-go`: Wails não carrega porque faltam `glib-2.0`, `gobject-2.0`, `gtk+-3.0`, `webkit2gtk-4.1`, `gio-unix-2.0` e `libsoup-3.0` no `pkg-config`. `make security GO_TAGS=gtk3` foi executado e `govulncheck` parou no mesmo carregamento. Assim, gates Go/lint/security globais não são PASS. O primeiro `make web-verify` saiu 143 em lint; a repetição sem concorrência passou integralmente.

M30–M38 não alteram a contagem original: T01–T29 permanece 11/29 até revalidar as dependências reabertas. T14 continua EXTERNO/PARCIAL, T27 espera captura no SHA publicado exato e T29 segue NO_GO. `docs-verify` será executado após esta atualização documental; não usar captura histórica como evidência do candidato.

## 2026-12-22T09:25Z — evidências da triagem de issues/processos

```
go test -count=1 ./internal/control/web -run 'TestAgentGroupsAPI|TestListenStateForURL' → PASS
go test -race -count=1 ./internal/control/web -run 'TestAgentGroupsAPI|TestListenStateForURL|TestAuthenticatedAgentCancellationStopsRuntimeWithoutOrphan|TestTerminalHandoffAuthenticatedClientsShareProcessAndPersistIdentity' → PASS (23.145s)
go test -count=1 ./internal/nexus/store -run 'TestAgentGroups' → PASS
go test -count=1 ./internal/control/launcher ./internal/nexus/store → PASS (6.358s / 50.252s)
go test -race -count=1 ./internal/control/launcher → PASS (22.420s)
go test -count=1 ./internal/control/handoff → PASS (27.264s)
go test -count=1 ./internal/runtime -run 'Golden|Pty196|PTY' → PASS
go vet ./internal/control/launcher ./internal/control/web ./internal/nexus/store ./internal/control/handoff → PASS
PKG_CONFIG_SYSROOT_DIR=/tmp/nexus-usage-builddeps-DOYPhU/sysroot PKG_CONFIG_PATH=... go build -tags gtk3 ./cmd/nexus-hud → PASS
go test -tags gtk3 -count=1 ./cmd/nexus-hud → PASS
```

Após as suítes completas, `~/.local/share/ai-manager/runtimes.json` ficou com 12 sessões legítimas e zero entradas `rt-*`/`runtime_*`/`mock-*`/`e2e-*`; a causa (launcher capturado em init) foi corrigida com rebind e teste. `git diff --check` e `gofmt` limpos. Sem commit, push, instalação ou homologação de SO.

## 2026-12-22T12:35Z — evidências de processos de teste, registry e desktop v3

```
go test -count=1 ./internal/control/sandbox → PASS; gateway.py órfãos após teste = 0
go test -count=1 ./internal/control/launcher ./internal/control/host ./internal/control/handoff → PASS (6.3s / 2.0s / 27.3s); /tmp/ai-control-* e nexus-sandbox-bridge-* = 0
go test -count=1 ./internal/control/web → PASS (113.1s)
go test -race -count=20 ./internal/control/web -run '^TestTerminalHandoffAuthenticatedClientsShareProcessAndPersistIdentity$' → PASS 20/20 (9.9s)
go test -race -count=30 ./internal/control/web -run '^TestAgentGroupsAPIUsesDurableProjectScopedMembership$' → PASS 30/30 (110.6s)
go test -count=1 ./internal/control/launcher -run 'TestBuildSandboxOptions|TestCloseSharedHostBridges' → PASS
PKG_CONFIG_SYSROOT_DIR=/tmp/nexus-usage-builddeps-DOYPhU/sysroot PKG_CONFIG_PATH=... go build -tags gtk3 ./cmd/nexus-desktop → PASS
PKG_CONFIG_SYSROOT_DIR=... go test -count=1 -tags gtk3 ./internal/desktop ./cmd/nexus-desktop ./cmd/nexus-hud → PASS (0.301s; [no test files]; 0.078s)
go vet ./internal/control/launcher ./internal/control/host ./internal/control/sandbox ./internal/control/handoff ./internal/control/web ./internal/app → PASS
```

`runtimes.json` real: 13 sessões legítimas, zero entradas `rt-*`/`runtime-*`/`mock-*`/`e2e-*`. `git diff --check` e `gofmt` limpos. Sem commit, push, instalação ou homologação de SO.

## Usage Manager 29 — reconciliação final da rodada (2026-12-22T12:40Z)

**Escopo.** Árvore local `release/v1.0.0` @ `df461df8` (HEAD local; `origin/release/v1.0.0` em `54fcb826`, divergente, sem push desta sessão), 118 arquivos alterados. Sem commit, push, publicação, homologação de SO ou operação destrutiva.

**Revalidação desta rodada (T05/T19/T20/T22/T26/T27):**

- `node web/scripts/e2e-manager-reports.mjs` → **exit 0** (48,6s; build Web + servidor real + banco descartável + API autenticada): USD 12.00 → 0 → 12.00 → 12.00 (nunca 24.00), conflito/rebase do drawer, concorrência de vínculo, preço existente, conta offline, reload, revisão obsoleta, falha injetada entre escritas, concordância histórico/banco/CSV, sem telemetria fabricada, seis capturas PT-BR/EN/ES desktop/mobile, Axe sem violações, sem erros de console/rede. Evidência em `/tmp/nexus-manager-link-evidence-cCKQXk` (6 PNGs, SHA-256 registrados abaixo).
- `npm --prefix web run typecheck` → **exit 0**.
- `npm --prefix web run test -- --run src/features/usage` → **29 arquivos / 166 testes PASS** (6,13s).
- Capturas inspecionadas visualmente: desktop PT-BR (Visão do gestor, cards de uso/previsão/compromissos, banner LAN passivo) e mobile EN 390×844 (layout empilhado, sem overflow horizontal aparente, chips de rede/workspace visíveis).
- `node scripts/docs-verify.mjs` → falha **apenas** de manifesto visual (`c212638e` não certifica alterações visuais não commitadas: 27 caminhos `cmd/nexus-desktop/main.go`, `web/src/app/ManagerPanelApp.tsx`, painéis/SCSS de Usage, `managerReportModel.ts`, locales e `nexus/api.ts`). Falha esperada para árvore suja; não atualizar manifesto nem reutilizar captura histórica.
- `git diff --check` → **exit 0**.

**Matriz T01–T29 (estado atual):** 26/29 aceitos; **T14 EXTERNO/PARCIAL** (falta sessão descartável autorizada com esgotamento natural observado e retomada real; forçar consumo é proibido); **T27 EXTERNO/PARCIAL** (evidência E2E/visual local nova validada, mas exige captura certificada no SHA candidato publicado; o SHA publicado atual `54fcb826` não contém as mudanças dirty de Usage/Manager); **T29 EXTERNO/NO_GO** (conclusão integral não declarada). T25/T26 permanecem aceitas com as evidências de 2026-12-22T08:12Z (sysroot GTK3); os gates desta rodada (E2E Manager, typecheck, Vitest Usage e race de `launcher`/`host`/`handoff`/`sandbox`/`web`) não alteram a contagem — apenas confirmam que as correções de processos/registry/desktop não regrediram o candidato.

SHA-256 das capturas novas: `manager-pt-BR-desktop.png c751e19548ede52782a1938d124403a1a892533e6ea33a1e84b600829c24db9d`; `manager-en-desktop.png 69e0ddd4f1e5ad12e44b9a8d6a80cd264b90953174d177d3eb77e718e8e6cac7`; `manager-es-desktop.png 65ae10ef3afa61735240606f5084bf8bb176bbe6f73c3c030d1c3dbce5a7a75f`; `manager-pt-BR-390x844.png 40f3161fda45727d438269d58d5916765cd987da5793bfe551492bfa6920bd42`; `manager-en-390x844.png d8ee26d02cf5ed0994ebe81f1efc955415f9c68633ad592bb85518aa7cfa8db3`; `manager-es-390x844.png 3c4da894bb25932e30d28b0d2ccb4374242c694a41ec4db793a0ae8e5a6121e9`.

**Próxima ação:** permanecer 26/29. T29 só fecha quando T14 tiver prova real autorizada e T27 tiver captura certificada de um candidato publicado; nenhum push/commit deve ser feito sem autorização do owner.
