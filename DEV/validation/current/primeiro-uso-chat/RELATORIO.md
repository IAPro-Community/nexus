# Primeiro uso e chat — relatório de execução (2026-12-15)

Base inspecionada: `39a4e635f9e44de40bee80d6a8ffdc94a4c5cdfb` (branch `release/v1.0.0`).
Ambiente: Linux x86_64, node v22.17.0, go1.26.12, Chrome headless 1366x850, pt-BR.
Diffs locais preservados: DEV/HANDOFF.md, DEV/VERIFY.md, DEV/WORKLOG.md, DEV/SPECS/ACTIVE.md,
DEV/SPECS/PRIMEIRO_USO_E_CHAT.md (entrada do plano), DEV/validation/current/primeiro-uso-chat/ e `.grok/` (não tocado).

## 1. Diagnóstico (antes — 39a4e635)

Método: servidor isolado `nexus web --port 0` com NEXUS_DATA_DIR/CONFIG/STATE temporários,
perfil descartável, projeto de exemplo (README + tests/sum.test.mjs + package.json, git init).
Providers reais detectados no host (CLI instaladas) mas SEM conta registrada — o estado do
usuário novo sem login. Nenhum perfil real tocado. Scripts das sondas em `/tmp/opencode/first-use-probe*.mjs`.

### Jornadas observadas

| Cenário | Passos observados | Resultado antes |
|---|---|---|
| 1. Instalação limpa, sem conta nem projeto | abrir `/` → `/projects`; procura de ajuda | Welcome/onboarding **não abria** (welcomeOpen=0); ProjectHub mostra 2 inputs, sem CTA de primeira pergunta; sem superfície de chat sem projeto |
| 2. Conta pronta, pasta fechada | abrir `/p/{id}/chat` | URL caiu para `/overview`; Chat **não montava** (rota `chat` fora de `validProjectSurfaces`); único caminho era botão do rail |
| 3. Pasta de exemplo aberta — primeira pergunta | rail → Chat → digitar "Explique o que é um teste unitário." → Enter | erro cru em inglês `delegated task may modify files, but the source session is SAFE…` antes de checar provider; 2º envio mostrou `delegated turn: no eligible registered resource…`; retry reenviava o mesmo texto e falhava igual |
| 4. Conversa ativa — pedido de equipe | "Peça a alguém para analisar os testes e a outro para revisar a análise." | tratado como turno único delegado; **nenhuma proposta de equipe**; 0 ocorrências de promoção/proposta |
| 5. Reabrir durante um run | reload da página | listagem de sessões não informava run ativo; conversa parecia ociosa |
| 6. Pi Desktop (referência) | identificação pública | github.com/vastsa/PI-Desktop v0.25.x (HEAD 7e463dcb; LGPL-3.0; Electron+Rust). Sem binário Linux instalado; execução comparativa **pendente** (registrar link/artefato de distribuição se necessário) |

### Achados priorizados (matriz completa em MATRIZ_JORNADAS.md)

| ID | Prioridade | Problema | Evidência | Status |
|---|---|---|---|---|
| F-01 | P1 | Rota `/p/{id}/chat` não existe em `validProjectSurfaces` → deep link cai em overview | sonda 2 `hasChat=0`, url `/overview`; `web/src/app/routes.ts` | implementada |
| F-02 | P1 | Welcome/onboarding nunca aparece para usuário sem projeto (WelcomeModal montado só dentro do shell do workspace) | sonda 1 `welcomeOpen=0` | implementada |
| F-03 | P1 | Erro de bloqueio do chat sem saída acionável (SAFE + sem conta conectada) | sonda 4 erro cru | implementada |
| F-04 | P1 | Reabrir durante run perdia o estado real (sem `active_run` na listagem; sem reattach) | sonda 5; `handlers_workspace_chat_sessions.go` GET | implementada |
| F-05 | P1 | Pedido de equipe não virava proposta/Mission; chat não era ponto de controle da equipe | sonda 4 `promote=0` | implementada |
| F-06 | P2 | Campo de mensagem não recebia foco ao abrir o chat | código `ChatSurface` sem focus effect | implementada |
| F-07 | P2 | Retry hint persistia ao começar novo envio | `ChatSurface.onSend` não limpava `retryText` | implementada |
| F-08 | P2 | 409 (run ativo) não reconectava ao run real | `onSend` tratava como erro genérico | implementada |
| F-09 | P2 | CTA de primeira pergunta ausente no Overview/ProjectHub | sonda 2 `chatLink=1` só no rail/banner | implementada (botão "Abrir Chat" no Overview; "Guia de primeiros passos" no ProjectHub) |
| F-10 | P2 | Agente/equipe sem anúncio de descoberta (featureAnnouncements) | AGENTS.md | implementada |
| F-11 | P2 | i18n: hints de bloqueio e proposta precisam 3 idiomas | i18n gate | implementada |
| F-12 | — | Pi Desktop sem binário local → comparação executada pendente | — | diagnóstico parcial |

## 2. Mudanças implementadas (por ID)

- **F-01** `web/src/app/routes.ts`: `chat` em `validProjectSurfaces`. Teste `web/src/app/routes.chat.test.ts`.
- **F-02** `web/src/app/NexusWorkspaceSession.tsx`: `HubWelcomeMount` no caminho do ProjectHub (auto-abre 1x/instalação + evento `nexus:open-welcome`); `web/src/features/projects/ProjectHub.tsx`: botão "Guia de primeiros passos".
- **F-03** `web/src/features/chat/ChatSurface.tsx`: bloco de erro com dica acionável (`workspaceChat.preflightHint`, 3 locales) quando o erro é SAFE/sem recurso. Dica distingue modo de execução e conta conectada.
- **F-04** backend `handlers_workspace_chat_sessions.go`: GET `/workspace-chat/sessions` inclui `active_run` por sessão; `web/src/nexus/api.ts`: tipo `WorkspaceChatSession.active_run`; `ChatSurface`: efeito de reattach que retoma o poll pelo id real. Teste Go `TestWorkspaceChatSessionListExposesActiveRunForReattach`.
- **F-05** backend `internal/control/web/handlers_workspace_chat_promote.go` + rota em `routes_projects_agents.go`:
  - `POST .../workspace-chat/sessions/{sid}/promote {goal, idempotency_key}` → proposta sem efeito colateral (decomposição canônica do Conductor; papéis, dependências, permissões, limites, custo conhecido/desconhecido); record `PREPARED` com id determinístico por (thread, chave).
  - `POST .../promote/{pid}/approve {goal}` → consenso explícito; scope change (goal diferente) recusado com 409; aprovação repetida idempotente (mesmo WorkPlan/Run; nunca duplica); admissão bloqueada = `REJECTED` com erro tipado e **sem** run_id (honesto); re-aprovação com mesmo goal reusa o WorkPlan preparado.
  - `POST .../promote/{pid}/cancel` → nunca inicia Mission; `DISPATCHED` remete ao cancelamento do run (autoridade única).
  - `GET .../promote/{pid}` → estado real via Runner (`refreshPromotionRunState`).
  - Chat recebe turn SYSTEM `kind=promotion` com plano/execução.
  Testes Go `TestWorkspaceChatPromotionRequiresConsentAndIsIdempotent`, `TestWorkspaceChatPromotionRefusesCrossProjectSession`.
- **F-05 UI** `web/src/features/chat/ChatTeamProposalCard.tsx` (cartão editável/aprovável com papéis, dependências, permissões, limites, custo, Aprovar/Recusar/Continuar sozinho); a oferta de equipe só aparece quando `COMPOSER+FLOW+MISSIONS` estão ligados (`useOptionalFeatures`), mantendo o chat direto quando desligado; `ChatSurface`: `isTeamRequest` (detecção determinística de pedido explícito de equipe), `proposeTeam`/`approveTeam`/`declineTeam`, tracker de estado real (poll `getRun` por id até terminal), evento `nexus:open-flow-run` → Flow Run no host (`NexusWorkspaceSession`). Teste `web/src/features/chat/ChatSurface.test.tsx` (3 casos).
- **F-06** `ChatSurface`: foco no compositor quando pronto (ref `shellRef`, effect pós-loading), sem roubar foco se outro campo ativo.
- **F-07** `ChatSurface.onSend`: limpa `retryText` ao iniciar novo envio.
- **F-08** `ChatSurface.onSend`: 409 com `active_run` reconecta e faz poll do run real em vez de erro genérico.
- **F-09** `ProjectOverviewSurface`: CTA "Abrir Chat" (`overview.openChat`), repassado por `WorkspaceSurfaceHost`; Overview ganhou `chatLink=2` na sonda depois.
- **F-10** `featureAnnouncements.ts`: `chat-team-collaboration` (surface `chat`, alvo `[data-tour="chat-team-proposal"]`); `featureTourDefinitions.ts`: steps `chat` (`chat-composer`, `chat-team-proposal`); testes de paridade atualizados; `ChatSurface` ganhou `data-tour="chat-composer"`.
- **F-11** i18n pt-BR/en/es: `workspaceChat.preflightHint`, `workspaceChat.team*`, `overview.openChat`, `discovery.chatTeam*`, `tour.chat*`.

### Contratos confirmados antes de alterar o runtime
- `internal/nexus/conductor_dispatch.go` (`StartDispatch` → `StartMissionRunApprovedWithOptions`), `internal/nexus/promotion/promoter.go` (`Decide`, `IsExplicitMissionRequest`), `flow_decomposition.go` (`DecomposePromptIntoFlowProposal`, `BuildMissionTeamFlow`), `mission_team.go` (presets e fases), `handlers_workspace_chat_run.go` (run/cancel/reconcile), `runner/types.go` (`MissionRun`, `WorkReceipt`, `CoordinationRequest`).
- A promoção reaproveita Conductor → WorkPlan → MissionRunner (contrato de `CONVERSATIONAL_MISSION_COORDINATION.md`); não cria scheduler, ledger ou memória paralelos; a única persistência nova é o registro de correlação da promoção (nexus_settings, por store de projeto).

## 3. Evidência antes/depois (sondas Playwright, mesmo isolamento)

| Verificação | Antes (39a4e635) | Depois |
|---|---|---|
| `/p/{id}/chat` | `hasChat=0`, URL → `/overview` | `hasChat=1`, URL `/p/{id}/chat` |
| Instalação limpa | `welcomeDialog=0` | `welcomeDialog=1` (guia abre 1x) |
| Overview | 1 link de chat (banner) | 2 (botão "Abrir Chat" + rail) |
| Erro SAFE | texto cru, sem saída | texto + dica acionável (modo/conta) |
| Pedido de equipe | turno único delegado, `promote=0` | cartão "Proposta de equipe" com fases/papéis/dependências/limites/custo; POST /promote registrado |
| Reabrir durante run | sem `active_run` | GET sessions expõe `active_run`, UI retoma poll |
| Testes unitários | 183/1133 (base) | 185/1137 + Go web |

## 4. Gates executados
- Web: `typecheck` ok, `lint` 0 problemas, `lint:styles` ok, `check:styles` 483/0, `format:check` ok, `build` ok, `vitest` 185/1137.
- Go: `go test ./internal/control/web -run TestWorkspaceChat` ok; `go test ./internal/control/web` full (em execução, resultado no VERIFY).
- `make web-verify` e `go test` completo: ver DEV/VERIFY.md desta rodada.

## 5. Pendências de homologação
- Pi Desktop: comparação executada (passos por tarefa lado a lado) pendente de binário/distribuição Linux — referência identificada (github.com/vastsa/PI-Desktop, v0.25.x, HEAD 7e463dcb).
- Validação humana com iniciantes (5 por versão) e E2E visual no SHA publicado (exigidos pelo plano): **NO_GO** sem essa evidência.
- Execução real da Mission de equipe (A analisa, B revisa, síntese no chat): os testes cobrem proposta/consentimento/idempotência/estado real com providers indisponíveis; a execução com provider real depende de conta autorizada e custo (não executada).
- Cancelar equipe pelo chat (F-05): `POST .../promote/{pid}/cancel` em promoção DISPATCHED chama `CancelMissionRun` (autoridade única do Runner), grava `RunState` confirmado e marca CANCELED. Botão "Cancelar equipe" no tracker. Em execução real de equipe (com provider) ainda não exercitado — pendente com conta autorizada.
- **E2E de regressão** `web/scripts/e2e-onboarding-accounts.mjs` atualizado para considerar o guia auto-aberto em instalação limpa (fecha no hub e re-semeia o marcador `iapro:welcome:v1:seen` entre navegações do fixture) e segue PASS.

## 6. Registro de entregas por evidência

- **Diagnosticada:** F-01…F-12 (sondas Playwright + leitura de código, antes de qualquer mudança).
- **Implementada:** F-01…F-11 (código, testes unitários e de API, gates web/Go verdes).
- **Validada:** F-01/F-02/F-03/F-05/F-09 por sonda Playwright antes/depois; F-04/F-05 por testes Go de API
  (consentimento, recusa, idempotência, IDOR, `active_run`); F-06…F-11 por testes de UI/paridade.
- **Não homologada:** execução real de equipe com providers e custo (depende de conta autorizada),
  comparação executada com Pi Desktop (binário indisponível), validação com iniciantes, E2E visual
  no SHA publicado.


## 7. Comandos executados (rodada final)

| Comando | Resultado |
|---|---|
| `make web-verify` (16:32Z) | PASS 10/10 gates (format, typecheck, lint, stylelint, null-arrays, test 185/1137, i18n, build, embed-sync, ui-markers) |
| `go test ./internal/control/web -count=1 -timeout 900s` | PASS (129.937s) |
| `go test ./internal/control/web -run TestWorkspaceChat` | PASS |
| `golangci-lint run ./internal/control/web/... ./internal/nexus/...` | 13 avisos **pré-existentes** em arquivos não tocados (`handlers_workspace_chat_run.go`, `store/workspace_chat.go`, `handlers_git.go`, `handlers_agent_director.go`); 0 avisos nos arquivos novos/alterados deste trabalho |
| `gofmt -l` / `go vet ./internal/control/web ./internal/nexus ./internal/nexus/runner` | limpos |
| `govulncheck` | **inviável neste ambiente** (falta gtk4/webkitgtk-6.0 no host; falha em `cmd/nexus-hud` antes de analisar os pacotes tocados) — registrar como limitação do ambiente, não como falha de código |
| `node web/scripts/e2e-onboarding-accounts.mjs` (SKIP_BUILD=1, perfil descartável) | PASS |

**Falha anterior separadamente:** a 1ª execução de `make web-verify` (16:04Z) falhou no gate `null-arrays` (`ChatTeamProposalCard.tsx:68` `.dependencies.length`); corrigido com `const dependencies = step.dependencies || []`; as execuções seguintes passaram.


## 8. Verificação de rollback (promoção desativável)

- **Backend:** `TestWorkspaceChatPromotionDisabledByFeatureFlag` — com `NEXUS_FEATURES_ENABLED=false`/`NEXUS_FEATURE_MISSIONS=false`, proposta (side-effect free) é criada, aprovação responde **409** com `StartDispatch` recusando (`ErrAdvancedFeatureDisabled`) e sem `run_id`; o chat direto continua aceitando turno (`202`) e o histórico continua legível. Missões existentes não são apagadas (dados preservados; flag apenas bloqueia nova admissão).
- **Frontend:** `ChatSurface` consulta `useOptionalFeatures().COMPOSER_FLOW_ENABLED`; com a flag off, pedido de equipe vira turno direto sem chamar `proposeWorkspaceChatTeam` (teste `keeps questions in the direct chat and offers no team proposal when missions are disabled`).
- **Rollback operacional:** desligar `NEXUS_FEATURE_MISSIONS` remove a oferta no chat e recusa aprovações; os registros `workspace_chat_promotion:*` em `nexus_settings` ficam inertes (não há migração de schema).
- Rodada final `make web-verify` (19:30Z): PASS 10/10 (vitest 185/1138); `go test ./internal/control/web -run TestWorkspaceChat`: PASS.

## 9. Execução real A→B→síntese (2026-12-16, perfil descartável)

- Ambiente: servidor isolado (`/tmp/opencode/nexus-live-*`, porta 39541), perfil `opencode:deepseek-live`, gateway local flatt (automode), projeto de exemplo com README+testes. Dados fictícios; nenhum perfil real tocado.
- A (consulta read-only): pergunta sobre README/testes → **COMPLETED** (~40s). O agente nativo projetado `nexus-review` leu `README.md` e fez glob de testes dentro do sandbox (workspace read-only, rede só pelo gateway encaminhado).
- B (equipe pelo chat, sem Mission): proposta side-effect-free (201) → aprovação com consentimento (200) → Planning DONE → Implementation DONE → Review DONE → Verification DONE → **síntese anexada à conversa** ("Resumo da equipe (4 de 4 passos concluídos)").
- Sandbox: bwrap com workspace read-only ou read-write conforme o passo, home do perfil gravável, resto do FS read-only; rede privada — egress só via proxy de filtro (CONNECT negado fora do allowlist de loopback) + bridge SOCKS5 para as portas explicitamente encaminhadas. Admissão read-only exige sonda de enforcement verde por perfil + agente nativo descoberto.
- Bugs encontrados e corrigidos durante a rodada viva: (1) `ApplyLaunchConfiguration` rejeitava a opção `sandbox`; (2) embrulho aplicado no launcher fazia o host detached alimentar argv do bwrap ao provedor — embrulho movido para o host após a reconstrução do comando; (3) sonda de enforcement executava o binário do provedor em vez de `/bin/sh`; (4) `reviewIsolationLevel` tratava `UNVERIFIED` como garantia (comparação com `""`); (5) bridge de loopback ausente no caminho do launcher (agora compartilhada por processo); (6) descoberta do agente projetado sem retry frente à varredura assíncrona do servidor do provedor.
- Elegibilidade: seleção explícita relaxa apenas quota opaca (UNKNOWN/UNSUPPORTED com evidência); conta `Available=false` sem view continua bloqueada (`TestAllocateResourceRejectsUnavailableAccount`).
- Gates da rodada: `make web-verify` PASS 10/10; `go test ./internal/control/web` PASS; `go test ./internal/nexus` completa com única falha pré-existente `TestCreateComposerSessionReturnsWhenIntelligenceHangs` (reproduz no HEAD limpo 39a4e635); gofmt/vet limpos; golangci-lint indisponível no host.
- Custo: poucos turnos no gateway local do owner via automode. Sem commit/push/publicação.
