# Execução do plano PWA e mobile

**Data:** 2026-12-26  
**Branch:** `release/v1.0.0`  
**HEAD de referência:** `35f41b6c0189f27b58fda31525d886c5467d051b` (commits posteriores da release avançaram `HEAD` para `9508835f`, preservados)  
**Estado:** todas as lacunas locais (incluindo P5/P6/R3/R5/U5/U6 automáticos e auditorias Axe) implementadas, verificadas e confirmadas; homologação externa de publicação, Connect e aparelhos físicos segue pendente.

## Rodada 3 — cópia do terminal móvel, timeout de `acquire`, links históricos e `null-arrays` (2026-12-26T03:45Z)

- `phoneTerminalConnection.ts` (`acquire(): boolean`), `phoneTerminalViewport.ts` (`readTerminalCopyText`), `usePhoneTerminal.ts` (`acquire` + `copyText`), `PhoneTerminalScreen.tsx` (`ACQUIRE_TIMEOUT_MS = 5_000`, checagem do retorno de `acquire()`, ação `Copiar texto do terminal` no header 44×44 px; 625 linhas justificadas como candidato futuro a extração de `handlePromotion`), `featureAnnouncements.ts` (`mobile-terminal` rev `9`), PT-BR/EN/ES (`copyTerminal`, `copiedTerminal`, `copyEmpty`, `copyFailed`, `tour`/`discovery.mobileTerminalBody`), `ChatTeamProposalCard.tsx:58`, `handlers_git_verification.go:173` (`latest :=`), 2 links históricos corrigidos e novas asserções em `e2e-mobile-flow.mjs` (cópia no watching, paisagem `844×390`, `[data-verification-status]`).
- **PASS:** Vitest focado **8/8 (88 testes)**, Node **24/24**, `check:styles` **6/6**, `lint:styles`, Prettier focado, `make version-check`, `make security GO_TAGS=gtk3`, `git diff --check` e `docs-verify --defer-visual-provenance` (antes da remoção concorrente de `FlowPipeline.test.tsx`). Revisões: `Frontend PWA & Docs Verifier` (zero defeitos funcionais; P3 corrigido) e Nexus Claude ([claude-goal-round3-final](../../../.omx/artifacts/claude-goal-round3-final-20261226T033741Z.md): **`Veredito: OK`**).
- **Pendente por sessão concorrente (não tocada):** reexecutar `web build`, `test:e2e:pwa-lifecycle`, `test:e2e:mobile-flow`, `test:e2e:agent-terminal-follow` e `docs-verify` após o término do refactor em `web/src/features/work/` (`FlowEditor.module.scss`/`FlowPipeline.test.tsx`).

## Fechamento rodada 2 `/goal` — U4/R4/R1 e avaliação mobile/terminal (2026-12-26T03:22Z)

| Item | Estado local | Evidência |
| --- | --- | --- |
| U4 — ícone `maskable` dedicado + guia de instalação PWA | **VERIFIED (local)** | `web/public/nexus-icon-maskable-512.png` (512×512), `manifest.webmanifest`, `usePwaInstall.ts` singleton (`ensureStoreInitialized()` + `resetPwaInstallStoreForTest()`), `InstallAppInvite.test.tsx` **3/3 PASS**, Node **27/27** |
| R4 — verificação estruturada ligada ao diff | **VERIFIED (local)** | `handlers_git_verification.go` (`GlobalVerifications`, `isClean && headMatches`, SHA vazio → `missing`, deduplicação `pkg:<idx>:<id>:` / `global:`), `TestProjectGitDiffVerification` **12/12 PASS (-race, 43.996s)**, `PhoneDiffReview.tsx` |
| R1 — CI `agent-terminal-follow-e2e` | **VERIFIED (local)** | `.github/workflows/ci.yml` com step e asserção de resultado final |
| Concorrência / nil-safety | **VERIFIED (local)** | `broker.go` (retry limitado em `NotifyRuntimeChanged`), `broker_host_lease_test.go` (barreiras por canal), `promotion.go` (guarda nil em `waitPromotedMission`) |
| U6 & UX P0/P1 do terminal mobile + guarda `alreadyHandled` | **VERIFIED (local)** | `^C` 1-tap no editor (`TerminalKeyRow.test.tsx`), `retryNow`, `acquiring`, `jump-bottom`, `clearDraft`, `TAP_DEADZONE_PX = 8`, `matchesActive` + `isTerminalMissionPending(draftKey)` em `PhoneTerminalScreen.tsx` (**12/12 PASS**), `e2e-mobile-flow.mjs` **22/22 (82s)** |

Gates rodada 2: `golangci-lint` `0 issues`, `make security GO_TAGS=gtk3`, build isolado `/tmp/nexus-terminal-final-audit`, `-race` 3 pacotes + `TestProjectGitDiffVerification` **12/12**, Web `267/267` (`1.668` testes), Node `27/27`, build (`dist/` **7823.9/8000.0 KB**, `bundle.css` **449.4/500.0 KB**), E2Es seriais (`7/7`, `7/7`, `22/22`) e `git diff --check`. Confirmação final tripla: ambos subagentes (**zero defeitos concretos restantes**) e Nexus Claude ([claude-goal-round2-final](../../../.omx/artifacts/claude-goal-round2-final-20261226T032218Z.md): **`Veredito: OK`**). Gates externos (aparelhos físicos iOS/Android, APNs/FCM/VAPID/STT reais, leitor de tela real, piloto e proveniência visual exact-SHA) seguem pendentes.

## Fechamento `/goal` — lacunas locais e auditoria tripla (2026-12-26T02:14Z)

| Item | Estado local | Evidência |
| --- | --- | --- |
| Admissão/broker atômico + expiração de sessão desconectada | **VERIFIED** | `EndMissionAdmissionWithOutcome`, `NotifyRuntimeChanged` sob `state.runtimeChangeMu`, `inputMu` liberado em `PublishMissionAdmissionStatus`, checagem periódica em `watchTerminalAdmissionSession`, `-race` 0 races |
| Dedup persistida no cliente (`mission-handled:*`) + `MISSION_ADMISSION_UNKNOWN` | **VERIFIED** | `rekeyHandledTerminalPromotions`, proteção contra sweep em `terminalDraft.ts`, exclusão de `MISSION_ADMISSION_UNKNOWN` de `isSettledOutcome`, testes de recarga |
| P5/P6 — `NEXUS_VAPID_SUBJECT` + recusa sem vazamento + expiração túnel direto vs Connect | **VERIFIED (local)** | `resolveVAPIDSubject()` com `unicode.IsControl` antes de `TrimSpace`; `TestPushVAPIDSubjectEnvOverrideAndValidation`, `TestPushDeliveryRefusalLogsStatusWithoutEndpoint`, `TestPushPrunesExpiredDirectTunnelSessionButKeepsConnectFixedAddress` |
| R3 — revogação de aparelho perdido | **VERIFIED (local)** | `TestLostDeviceRevocationEndsSessionSocketAdmissionAndPush` |
| R5 — `pushsubscriptionchange`, prioridade de foco e mesma origem no SW | **VERIFIED (local)** | `web/public/sw.js`, `usePushNotifications.ts`, `service-worker-push.node-test.mjs` (3/3), `usePushNotifications.test.tsx` |
| U4/U5 — manifest e documentação de Web Push / túnel direto | **VERIFIED (local)** | `manifest.webmanifest` (`any` e `maskable` separados), `docs/product/remote-access.md` (intervalo 5 s, `NEXUS_VAPID_SUBJECT`, hash/log vs `push.json` local) |
| U6 — auditorias Axe mobile + hook determinístico `slow Mission admission` | **VERIFIED (local)** | `e2e-mobile-flow.mjs` **22/22** (`inbox 390×844`, `terminal 320×400`, `diff review + ask form 390×844`) |

Gates desta rodada: `make quality GO_TAGS=gtk3` (258/1.597 Vitest), `make security GO_TAGS=gtk3`, build isolado `/tmp/nexus-terminal-final-audit`, `go test -race` 5 pacotes (0 races; benchmark SQLite 10k em `7.27s` sem `-race`), `make web-verify` 10/10 (`FRONTEND_2026-12-26T01-54-58Z.md`), 27/27 Node tests, E2Es seriais (`7/7`, `7/7`, `22/22`), `docs-verify --defer-visual-provenance`, `git diff --check`. Budgets: `dist/` **7824.1/8000.0 KB**, `bundle.css` **477.9/500.0 KB**. Confirmação final: ambos subagentes (**zero defeitos concretos restantes**) e Nexus Claude ([claude-goal-final-confirm](../../../.omx/artifacts/claude-goal-final-confirm-20261226T020433Z.md): **`nenhum achado concreto restante no escopo revisado`**). Restam apenas gates externos (iOS/Android físicos, APNs/FCM/STT reais, leitor de tela real, piloto e proveniência visual exact-SHA).

## Segunda auditoria — 2026-12-25T00:06Z

Os gates das seções seguintes são anteriores a estas mudanças e não as cobrem. Os defeitos foram confirmados por leitura do código, não por reprodução.

| Defeito | Correção | Teste final |
| --- | --- | --- |
| O link de pareamento saía do endereço antes da troca. Se a rede caísse ou o túnel respondesse 5xx, a nova tentativa automática não o tinha mais e pedia código. | `web/src/api.ts` guarda o token só em memória até o servidor responder. | `web/src/api.test.ts` + `web-verify` PASS |
| O pedido inicial de um agente ficava no histórico do navegador. Depois de enviado, reabrir ou recarregar o oferecia de novo. | `terminalDraft.ts` grava o pedido como rascunho e `NexusWorkspaceSession.tsx` o retira do histórico. | `terminalDraft.test.tsx` + E2E mobile PASS |
| O rascunho é guardado por agente, mas o terminal pode abrir antes de o agente ser conhecido e não achava o texto. | O rascunho acompanha a troca de identidade, sem descartar nenhum dos dois textos. | `terminalDraft.test.tsx` + E2E mobile PASS |
| Texto acrescentado durante a espera de confirmação deixava no campo também a parte já entregue. | Só a parte entregue sai do campo. | `terminalDraft.test.tsx` + E2E mobile PASS |
| Trocar de pasta durante a checagem do diff permitia que o diff da pasta anterior aparecesse na nova. | `PhoneDiffReview.tsx` ignora a resposta se outra carga assumiu a tela. | `PhoneDiffReview.test.tsx` + E2E mobile PASS |
| Uma rejeição de entrada preservava o texto, mas não dizia ao usuário por que nada foi enviado. | `PhoneTerminalScreen.tsx` agora mostra mensagem localizada sem limpar o rascunho. | E2E mobile PASS |

Sem anúncio novo no catálogo: os ajustes corrigem estados da superfície existente e não introduzem novo recurso ou destino de tour.

Claude não conseguiu executar testes porque sua sessão negou comandos `npm`, `vitest` e `go`. A validação foi executada depois pelo coordenador. A captura `after-terminal-direct.png` mostra caminho de perfil e hostname locais; não publicar sem substituir por captura sanitizada.

## Validação final — 2026-12-25T00:28Z

| Gate | Resultado | Evidência |
| --- | --- | --- |
| Web quality | PASS | `TMPDIR=/home/desenvolvedor/.cache/nexus-pwa-review-tmp npm --prefix web run quality` — 237 arquivos, 1.431 testes; formatação, ESLint, Stylelint, TypeScript e arquitetura de estilos passaram. |
| `make web-verify` | PASS | 10/10 gates no relatório `DEV/validation/FRONTEND_LATEST.md`, gerado 00:24:40Z; build e embed-sync passaram. |
| PWA lifecycle | PASS | `TMPDIR=/home/desenvolvedor/.cache/nexus-pwa-review-tmp node web/scripts/e2e-pwa-lifecycle.mjs` — 7/7 cenários na build final. |
| E2E mobile | PASS | `TMPDIR=/home/desenvolvedor/.cache/nexus-pwa-review-tmp NEXUS_E2E_ARTIFACTS_DIR=/home/desenvolvedor/.cache/nexus-pwa-review-evidence/mobile-flow-final node web/scripts/e2e-mobile-flow.mjs` — 14 fluxos, incluindo rejeição com feedback e preservação do rascunho. Capturas desta repetição ficaram no cache local, fora do repositório. |
| Go direcionado | PASS | `TMPDIR=/home/desenvolvedor/.cache/nexus-pwa-review-tmp go test ./internal/control/web ./internal/nexus ./internal/nexus/store`; `/home/desenvolvedor/go/bin/golangci-lint run ./internal/control/web ./internal/nexus ./internal/nexus/store` — 0 issues; `/home/desenvolvedor/go/bin/govulncheck -tags=gtk3 ./internal/control/web ./internal/nexus ./internal/nexus/store` — sem vulnerabilidades encontradas. |
| `docs-verify` | BLOCKED | O manifesto não certifica alterações visuais da worktree para o SHA `35f41b6c`; não alterado para esconder o bloqueio. |
| `make quality` global | BLOCKED | O gate global permanece sem aprovação: dependências nativas GTK/WebKit/GLib para Wails e uma execução global anterior interrompida. As verificações Go direcionadas passaram. |
| Build / orçamento | PASS com risco | Build final: 7.987,8/8.000 KB; CSS 499,5/500 KB. Headroom prático quase zero. |

Os resultados acima são locais e reproduzíveis, mas não certificam comportamento em Safari/Android, Connect ou SHA publicado. Voz foi simulada. Os testes não chamaram providers nem enviaram push real.

## Resultado

O Nexus no celular continua focado em acompanhar agentes no computador, responder solicitações, revisar alterações e retomar o terminal. A implementação corrigiu os riscos locais reproduzíveis de cache, estado de sessão, envio e preservação de rascunhos, além de reduzir etapas e ocupar melhor telas estreitas.

Claude via Nexus produziu o primeiro lote e uma segunda revisão acrescentou correções de sessão, rascunho e diff. A segunda sessão não tinha permissão de shell; os gates deste relatório foram executados depois pelo coordenador. Claude Design não foi usado por instrução explícita. Nenhuma dependência foi adicionada.

## Iniciativas

| Plano | Estado | Resultado e evidência |
| --- | --- | --- |
| B1 — baseline | VERIFIED | Branch e SHA foram registrados; a árvore dirty e os arquivos anteriores foram preservados. `DEV/validation/pwa-review/baseline-dirty.patch` mantém o snapshot inicial. |
| B2 — ciclo do service worker | VALIDATED | `web/scripts/e2e-pwa-lifecycle.mjs`: 7/7 cenários, com instalação offline, erro de túnel, sessão, CSS-only update, rollback, abas e falha de precache. |
| B3 — Nexus Connect | BLOCKED | O contrato e repositório Connect não foram auditados; não foi promovido a caminho de instalação oficial. |
| B4 — aparelhos reais | BLOCKED | Sem iPhone/Android físico nesta execução. |
| P1/P2 — identidade e cache PWA | IMPLEMENTED | O build ID inclui assets emitidos, inclusive CSS; precache só toma controle quando todos os downloads concluem; mantém a versão anterior para abas antigas. Testes Node e E2E de ciclo. |
| P3 — sessão e rede | IMPLEMENTED | Falha de rede/5xx apresenta indisponibilidade, não sessão expirada; retry automático e manual. API tests e cenário de reconexão no E2E PWA. |
| P4 — push | IMPLEMENTED | Reconfirma no servidor a inscrição local, substitui inscrição criada com VAPID antigo, limita espera pelo service worker e informa recusa no teste de push. Web tests passam; entrega VAPID física não foi exercitada. |
| P5/P6 — push após expiração e entrega real | DEFERRED | Não ampliou duração de sessão, não chamou endpoint pago e não simulou entrega real. Depende de contrato Connect e aparelhos. Falhas são registradas sem endpoint. |
| C1 — pedido de ajuste idempotente | IMPLEMENTED | `request_id` persistido com hash e resposta por agente; repetição não dispara novo pedido; conteúdo do prompt não é persistido na tabela. Teste Go cobre 100 chamadas concorrentes, hash diferente, resultado e falha ambígua. |
| C2/C3 — terminal | IMPLEMENTED | ACK explícito quando o servidor suporta; envio sem ACK vira `unconfirmed`, mantém rascunho e nunca reenvia sozinho. Ping/pong expira peer silencioso em 25 s. Testes Go/TS e fluxo mobile. |
| C4/C5 — rascunho e diff | IMPLEMENTED | Rascunho local por projeto/agente/arquivo, expira em 24 h, valida formato e só apaga o item visível. Antes de enviar, compara novamente o diff e impede contexto obsoleto. |
| U1 — lista e respostas | IMPLEMENTED | Itens aguardando resposta precedem o convite de push; respostas de aprovação e recusa têm o mesmo peso visual. E2E mobile e screenshot. |
| U2/U3 — diff e terminal estreito | IMPLEMENTED | Diff aparece antes do formulário; atalhos principais cabem em 320 px e teclas extras expandem sob demanda. E2E mede alvos, overflow e 13 linhas úteis em 320×400. |
| U4/U6/R1–R6 — instalação, acessibilidade ampla, CI e piloto | DEFERRED | Sem contrato Connect, dispositivo físico ou SHA publicado. E2E cobre teclado, overflow e alvos de toque, mas não certifica leitor de tela em iOS/Android. |

Capturas “antes” e “depois”, com hashes, estão em [`evidence/`](evidence/). As capturas depois vieram de Chromium/Playwright com dados sintéticos; “ditado” é simulado.

## Gates executados

| Gate | Resultado | Evidência |
| --- | --- | --- |
| Web: estilos, formatação, ESLint, Stylelint, TypeScript, testes | PASS | `TMPDIR=/home/desenvolvedor/.cache/nexus-pwa-review-tmp npm --prefix web run quality` — 237 arquivos, 1.431 testes após as correções finais. |
| PWA lifecycle | PASS | `node web/scripts/e2e-pwa-lifecycle.mjs` — 7 cenários no build final. |
| Jornada mobile completa | PASS | `node web/scripts/e2e-mobile-flow.mjs` — 14 fluxos; terminais reais de fixture, Bash real, providers não invocados, voz simulada. |
| Go — módulos alterados | PASS | `go test ./internal/control/web ./internal/nexus ./internal/nexus/store` — os três pacotes passaram. |
| Go — lint alterado | PASS | `/home/desenvolvedor/go/bin/golangci-lint run ./internal/control/web ./internal/nexus ./internal/nexus/store` — 0 issues. |
| Go — segurança alterada | PASS | `/home/desenvolvedor/go/bin/govulncheck -tags=gtk3 ./internal/control/web ./internal/nexus ./internal/nexus/store` — nenhuma vulnerabilidade encontrada. |
| Go — race direcionado | PARTIAL | `control/web` para admissão e keepalive passou; a execução race do store recebeu SIGTERM 143. |
| `make web-verify` final | PASS | 10/10 passou às 00:24:40Z, com os arquivos gerados sincronizados. |
| `make quality` global | BLOCKED | Sem sysroot, Wails não encontra GLib/GTK/WebKitGTK. Com sysroot GTK existente, o lint global recebeu SIGTERM 143. O lint e os testes dos três módulos alterados passaram isoladamente. |
| Build | PASS com risco | E2E mobile reconstruído após as alterações; 7.987,8/8.000 KB total e CSS 499,5/500 KB. |
| `docs-verify`/SHA publicada | BLOCKED | O SHA do HEAD não mudou e as capturas de release não podem ser certificadas para o diff local. Nenhuma captura foi inserida no manifesto de publicação. |

Os comandos e limitações exatos ficam registrados aqui; nenhum resultado parcial foi promovido a gate global.

## Red team da implementação

- Corrigido: `Promise.all` podia rejeitar antes de downloads restantes concluírem; o cache novo agora espera todas as gravações antes da remoção.
- Corrigido: versão do servidor sem ACK podia ser tratada como entrega confirmada; agora permanece `unconfirmed` e o texto não é apagado.
- Corrigido: o botão de apagar um rascunho eliminava rascunhos de outros agentes/arquivos; agora remove apenas o atual.
- Corrigido: rascunho de storage malformado ou com timestamp futuro podia chegar à UI sem validação.
- Risco residual: a solicitação de ajuste só prova admissão/resultado HTTP, não que o agente completou a tarefa. A UI preserva estado desconhecido e usa ID durável para não reenviar silenciosamente.
- Risco residual: o envio pelo editor espera ACK e preserva o rascunho. A digitação direta no xterm encaminha teclas em tempo real sem ACK individual; uma desconexão pode deixar a última tecla ambígua. O E2E comprova reconexão e retenção de texto do editor, não entrega garantida de cada tecla.
- Risco residual: a voz depende da flag opcional `VOICE_ACTIONS`, permissão de microfone e provider STT configurado. Não alterei o default OFF; teste real de áudio e provedor não foi feito.
- Risco residual: build Web já está a 0,1% do teto de CSS e menos de 0,2% do teto total. Evitar crescimento de bundle sem cortar ou deslocar conteúdo.

## Estado de release

**Não homologado para publicação ou piloto remoto.** A implementação local está pronta para revisão; faltam os gates externos de SHA publicado, aparelhos iOS/Android, microfone/provider real, ciclo Connect e validação com usuários. Branch, dirty tree, `.grok/` e artefatos anteriores foram preservados; nenhum commit, push ou deploy foi feito.
