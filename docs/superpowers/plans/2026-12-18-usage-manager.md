# Nexus Usage e Manager Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Fechar as lacunas de cotas, seleção, continuidade, monitoramento e gestão com critérios verificáveis e retomada autônoma.

**Architecture:** O adaptador preserva o que o provedor mediu. O SDK e a projeção Nexus alimentam seleção e apresentação. Registro e handoff coordenam processos. SQLite mantém histórico administrativo separado de telemetria e faturamento.

**Tech Stack:** Go, IAPro-SDK, SQLite, Bubble Tea, React, TypeScript, SCSS Modules, Vitest e Playwright.

**Spec:** 29 requisitos originais em `DEV/plans/GOAL_USAGE_MANAGER.md` e diagnóstico em `DEV/validation/current/revisao-geral/USAGE_MANAGER_20261218.md`. Cada ID abaixo corresponde ao item de mesma posição no documento original, inclusive 28 antes de 19 na ordem de execução.

## Global Constraints

- Trabalhar na raiz do repositório exclusivamente em release/v1.0.0. Ler AGENTS.md, docs/engineering/WEB_ENGINEERING_STANDARDS.md e docs/engineering/ENGINEERING_STANDARDS.md. Aplicar Maestro e reidratar DEV/INDEX.md, HANDOFF, CONTEXT, SPECS/ACTIVE e VERIFY. Preservar mudanças locais. Sem commit automático, push, publicação, nova branch, operação destrutiva ou homologação de SO.
- Em 20/12, local e `origin/release/v1.0.0` estão ambos em `dd2b591053e85891917fabc913f28ddd7b262667` (0/0), com alterações locais preservadas. Em 21/12, o PR #34 do SDK foi mesclado em `main` e o Nexus passou a fixar `v0.0.0-20261221125803-a871489849f4` (`a871489`), que contém ccusage e o runtime Remote Connect; a tarefa 24 foi aceita. O inventário imutável está em 23.
- Evidência anterior em `DEV/VERIFY.md` cobre classificação de durações explícitas, unknown canônico, isolamento do TestMain Codex, rejeição de cota mista nos dois seletores, fallback auxiliar, destino implícito inelegível e E2E sintético parcial. Preservar as regressões. O relatório anterior de 1.165 testes precede ajustes posteriores. Não reconstruir 0052, 0053, rolagem, fluxo manual, exportações ou tours já presentes se os testes de aceite passarem.
- Mudanças visíveis incluem catálogo, tour e PT-BR/EN/ES na própria tarefa. Reutilizar primitivas, tokens, SCSS Modules e normalizar arrays nulos. Seguir contratos do HUD e NEX. Nenhuma transferência de credenciais ou uso de sessão do operador para reproduções.

## Review Focus

1. Histórico com somente secondary ou percentual omitido pode desaparecer ou parecer cheio. Testar 04.
2. Atualização antiga pode sobrescrever cache de perfil recriado apesar da lista correta. Testar 06.
3. Duas instâncias podem disputar a troca e gravar estado antigo após parada. Testar 11–13.
4. Um lançamento já reservado pode cruzar a ativação de monitoramento. Testar 16.
5. Conta vinculada offline pode sumir ou duplicar custo enquanto o histórico muda. Testar 19–21.

## Operação autônoma

Iniciar ou retomar com `python3 DEV/plans/usage_manager_queue.py` na raiz. O script apenas calcula a fila. O agente executor implementa, testa e atualiza este Markdown. A tabela é a fonte de estado. O comando Goal está no fim. Nenhum processo em segundo plano é criado pelo plano.

1. Examinar a fila e o diff antes de editar. Assumir a primeira tarefa pronta e distribuir as demais independentes, até três agentes além do coordenador. Um dono por arquivo, inclusive traduções. Coordenador integra, revisa e é o único a alterar a tabela e DEV. Sem agentes disponíveis executar sequencialmente. Não rodar builds Web durante testes Go com embed.
2. Para cada item, marcar EM_CURSO. Reutilizar testes existentes ou escrever primeiro o caso faltante no arquivo de teste indicado, executar o comando da tarefa e confirmar falha pelo motivo previsto. Se já passa, verificar comportamento e registrar evidência sem reimplementar. Implementar o mínimo, repetir, revisar o diff e os testes. Os nomes novos de testes e arquivos são propostas. Chaves entre chaves nos caminhos indicam alternativas de arquivos no mesmo diretório.
3. Atualizar checkboxes da tarefa e acrescentar em DEV/VERIFY.md um registro com ID, SHA, hash do conteúdo testado, data UTC, cenário, comando literal, código de saída, número de testes efetivos, resultado esperado e observado, local das evidências sanitizadas. Em DEV/WORKLOG.md resumir mudança e causa. Em DEV/HANDOFF.md guardar próxima ação exata. Marcar ACEITO na tabela com referência ao registro somente após conferir todos os critérios. Espelhar no plano original apenas o requisito integralmente coberto.
4. Ao retomar, conferir se EM_CURSO ainda tem dono ativo. Recuperar trabalho interrompido sem repetir mutações. Se mudou um arquivo relevante, reabrir tarefa e seus dependentes afetados, desfazer os respectivos checks e atualizar 29. Uma falha corrigível exige diagnóstico, correção e repetição. Com dependência externa demonstrada registrar EXTERNO, motivo, evidência, condição para retomar e alternativa tentada. Reavaliar a cada nova execução. Prosseguir com todas as outras tarefas.
5. Executar 29 por último mesmo se houver dependentes bloqueadas. Se restarem apenas impedimentos comprovados, entregar matriz parcial com NO_GO e condição concreta de retomada. Ausência de nova mensagem, fim de fase, limite de contexto ou teste unitário verde não encerram o trabalho. Não declarar operação em andamento após encerrar a sessão.

**Revisão de integração** — Se uma dependência externa impedir o aceite de uma fase, executar os testes independentes de 25 e 26 sobre a árvore disponível e guardar os resultados parciais. Aguardar a integração para o aceite definitivo. A tarefa 29 exige revisar também o mapa de 03.

**W** — a partir de web/, executar `./node_modules/.bin/vitest run src/features/usage src/i18n src/features/work/featureAnnouncements.test.ts src/features/work/featureReveal.test.ts src/app/tour/tourTargets.test.ts`, depois `npm run typecheck`, `npm run lint`, `npm run lint:styles` e `npm run format:check`.

**G** — na raiz, executar `go test -race -count=1 ./internal/core/scheduler ./internal/core/fallback ./internal/core/profilepolicy ./internal/control/registry ./internal/control/host ./internal/control/handoff ./internal/nexus ./internal/nexus/store ./internal/control/web`, depois `make test-go`, `make lint-go` e `make security`. Para W e G exigir retorno zero e testes efetivamente selecionados. Não mascarar falhas com alteração de baseline.

## Estado

Estado observado em 2026-12-22T08:12Z: `release/v1.0.0` HEAD local e `origin/release/v1.0.0` em `9d7d0ec5365620af9c2bbe4420347e49ab52c518` (0/0). A árvore continua dirty e compartilhada; `.grok/` está fora do escopo. A fila mantém **26/29 aceites originais**; M30–M38 têm aceites locais separados. T08–T13, T15–T18, T20–T22, T25 e T26 estão aceitas com evidências específicas nesta árvore. T25/T26 passaram com o sysroot GTK3 `/tmp/nexus-usage-builddeps-DOYPhU/sysroot` exportado no shell (`lint-go` 0 issues, `security` 0 alcançáveis, `test-go` exit 0 com 78 pacotes/3343 PASS, race 9 pacotes 0 DATA RACE, `make web-verify` 10/10, `make quality GO_TAGS=gtk3` exit 0, E2E Manager e HUD PASS). Permanecem externos: T14 (prova real), T27 (captura/manifesto no SHA candidato publicado) e T29 `EXTERNO/NO_GO`. O exit 2 anterior em `lint-go` era ausência do sysroot no ambiente do shell, não dependência ausente do código.

| ID | Fase | Entrega | Depende de | Estado | Evidência |
|---|---|---|---|---|---|
| 01 | F0 | Base reproduzível | – | ACEITO | DEV/VERIFY.md — Usage Manager 01 |
| 02 | F0 | Cenário isolado | 01 | ACEITO | DEV/VERIFY.md — Usage Manager 02 |
| 03 | F0 | Matriz do diagnóstico | 02 | ACEITO | DEV/VERIFY.md — Usage Manager 03 — matriz revalidada após 04 (2026-12-20); lacunas vinculadas a 05/18/22 |
| 04 | F1 | Histórico, API e cache Codex | 02 | ACEITO | DEV/VERIFY.md — Usage Manager 04 — correções da revisão independente (2026-12-20); veredito `correct` do reviewer, validação sintética (real em 14) |
| 05 | F1 | Paridade CLI, TUI, Web e Manager | 04 | ACEITO | DEV/VERIFY.md — fechamento 2026-12-20; amostra sintética transversal, gates Go/Web e capturas locais |
| 06 | F1 | Respostas tardias e persistência | 02 | ACEITO | DEV/VERIFY.md — Usage Manager 06 e 15 — revalidação após 04/16 (2026-12-20); `go test -race ./internal/profile ./internal/tui` exit 0 |
| 07 | F1 | Coleta e resumo | 06 | ACEITO | DEV/VERIFY.md — Usage Manager 07 — coleta única e resumo (2026-12-20); causa raiz no HEAD, GREEN race + `-count=3` |
| 08 | F2 | Elegibilidade comum | 04 | ACEITO | `DEV/VERIFY.md — Usage Manager 08 (2026-12-22T05:53Z)`: gate race focado com comando literal registrado; exit 0; 78 testes principais/108 eventos PASS, 0 falhas; paridade de seletores confirmada |
| 09 | F2 | Aliases e exclusão por identidade | 08 | ACEITO | `DEV/VERIFY.md — Usage Manager 09 (2026-12-22T05:57Z)`: race focado exit 0; 90 testes principais/118 eventos PASS; aliases contam uma identidade, preservam representante elegível, exclusão e cooldown por escopo |
| 10 | F2 | Distribuição e reinício | 09 | ACEITO | `DEV/VERIFY.md — Usage Manager 10 (2026-12-22T06:01Z)`: `-race -count=3` exit 0; 23 testes principais/93 eventos PASS; 30 processos concorrentes distribuíram 10/10/10 em cada uma das duas rodadas por execução, repetido três vezes |
| 11 | F3 | Uma troca por sessão | 08 | ACEITO | `DEV/VERIFY.md — Usage Manager 11 (2026-12-22T06:05Z)`: race focalizado exit 0; 127 testes principais/171 eventos PASS; corrida cross-process e release por token proprietário aprovadas; falhas/revogação preservam origem |
| 12 | F3 | Recuperar operação interrompida | 11 | ACEITO | DEV/VERIFY.md — Usage Manager 12 (2026-12-22T06:12Z): gate race específico, 87 testes selecionados, 0 falhas; startup/restart, abandono prelaunch, sucessor vivo idempotente, owner ativo, PID reutilizado e ambiguidade pós-launch; novo teste `TestRuntimeApplicationServiceReconcilesContinuityOnStartup` |
| 13 | F3 | Teste integrado em pseudoterminal | 10,12,16 | ACEITO | DEV/VERIFY.md — Usage Manager 13 (2026-12-22T06:26Z; complemento 06:34Z): gate race 77/77 PASS, 0 FAIL após incluir detach/reattach, checkpoint/lineage/Agent, cancelamento antes e durante stop, limite de saltos e ausência de alvo; falha real de checkpoint 1/1 PASS; reinício adota sucessor sem segundo escritor |
| 14 | F3 | Prova com provedor | 13 | EXTERNO/PARCIAL | Sonda somente leitura 2026-12-21T20:14Z (sem prompt): `codex:kivergmail` CACHED elegível (5h 100%, semanal 16%), sem runtime; `codex:ia` e `codex:kiver.omegasistemas` ESTIMATED/`UNKNOWN_QUOTA` com runtimes ativos; `claude:ia1` CACHED `EXHAUSTED` (5h 0%, reset 22:40Z) com runtime ativo; demais Claude com quota positiva (`ia3` CACHED, etc.). Existe identidade elegível e inativa (Codex) e identidade Claude naturalmente esgotada, mas não há sessão descartável autorizada nem esgotamento observado durante sessão descartável. Forçar consumo é proibido. T14 permanece EXTERNO/PARCIAL; evidência em `DEV/validation/current/revisao-geral/USAGE_MANAGER_REAL.md` |
| 15 | F4 | Política em todas as entradas | 02 | ACEITO | `DEV/VERIFY.md — Usage Manager 15 (2026-12-22T05:53Z)`: gate race focado com comando literal registrado; exit 0; 49 testes principais/103 eventos PASS, 0 falhas |
| 16 | F4 | Excluir corrida com lançamento | 15 | ACEITO | DEV/VERIFY.md — Usage Manager 16 (2026-12-22T06:17Z): gate race com três repetições, 339 eventos PASS/0 FAIL; duas ordens da corrida, sessão ativa preservada, reinício bloqueado, falha fechada e recriação por geração cobertos |
| 17 | F4 | Controle autenticado e histórico | 06,16 | ACEITO | `DEV/VERIFY.md — Usage Manager 17 (2026-12-22T06:40Z)`: gate race de Monitoring e ManagerRole exit 0, 7 PASS/0 FAIL; W 34 arquivos/208 testes + typecheck/lint/lint:styles/format PASS; E2E navegador com Contas reservada/executável, recarregamento, confirmação e histórico PASS; Manager/Viewer não alteram política e CSRF ausente é 403 |
| 18 | F5 | Inventário, sincronização e cobertura de aliases | 05 | ACEITO | `DEV/VERIFY.md — Usage Manager 18 (2026-12-22T05:53Z)`: store `go test -json -count=1 -tags=gtk3 ./internal/nexus/store -run Manager` exit 0; 15/15 testes PASS; Vitest modelo/sincronização 2 arquivos/24 testes PASS; W 206 arquivos/1.257 testes e E2E Manager PASS |
| 19 | F5 | Vínculo financeiro no navegador | 02,28 | ACEITO | DEV/VERIFY.md — Usage Manager 19 — vínculo financeiro revalidado (2026-12-20); E2E exit 0 em cópia descartável |
| 20 | F5 | Relatórios por pessoa, equipe e provedor | 18,19 | ACEITO | `DEV/VERIFY.md — Usage Manager 20 (2026-12-22T06:42Z)`: Go 74/74; Web 34 arquivos/208 testes + typecheck/lint/stylelint/format; E2E autenticado API/tabela/banco/CSV, seis capturas Manager |
| 21 | F5 | Previsão e ociosidade | 20 | ACEITO | `DEV/VERIFY.md — Usage Manager 21 (2026-12-22T06:46Z)`: store 15/15; Web 3 arquivos/23 testes; cobertura 4 vs 5 ciclos, limite 30%, reset dividido, zero vs ausente e média somente de ciclos completos |
| 22 | F5 | Papéis, descoberta e acessibilidade | 17,20,21 | ACEITO | `DEV/VERIFY.md — Usage Manager 22 (2026-12-22T06:54Z)`: web boundary race 49/49; W 34/209; contraste de todos os temas 32/32; E2E PT-BR/EN/ES desktop/mobile com Axe/overflow PASS |
| 23 | F6 | Revisão compatível do SDK | 01 | ACEITO | DEV/VERIFY.md — rechecagem 2026-12-21: `main` 931e870 tem ccusage/team_report; PR #34 head e merge tree auditados sem alterar o checkout |
| 24 | F6 | Importação ccusage consentida | 23 | ACEITO | DEV/VERIFY.md — 2026-12-21: PR #34 do SDK mesclado em `main` (`a871489`), pin `v0.0.0-20261221125803-a871489849f4` com ccusage + Remote Connect; handler, consentimento, CSRF, limite, dedup e idempotência testados; `go mod verify`, testes alvo, suíte Go completa e `make quality` rc=0. |
| 25 | F7 | Qualidade Go e concorrência | 07,10,13,17,22 | ACEITO | `DEV/VERIFY.md — Usage Manager 25/26 (2026-12-22T08:12Z)`: sysroot GTK3 exportado no shell; `make lint-go GO_TAGS=gtk3` 0 issues na base exportada e árvore local (26 achados históricos não reproduzidos); `make security GO_TAGS=gtk3` 0 vulnerabilidades alcançáveis; `make test-go GO_TAGS=gtk3` exit 0 (78 pacotes ok, 3343 PASS, 19 SKIP, 0 FAIL); race dos 9 pacotes 0 DATA RACE (7 em lote + nexus 837 e store 195 isolados) |
| 26 | F7 | Qualidade Web e integração | 05,22 | ACEITO | `DEV/VERIFY.md — Usage Manager 25/26 (2026-12-22T08:12Z)`: `make quality GO_TAGS=gtk3` exit 0 (Go completo, lint, Vitest 206/1258, version-check); `make web-verify` 10/10; HUD `padding-right` já em `var(--nx-space-2)` com antes/depois preservado e E2E HUD PASS; E2E Manager 6 capturas PT-BR/EN/ES desktop/mobile, Axe/console/rede limpos |
| 27 | F7 | Evidência visual do candidato | 26 | EXTERNO/PARCIAL | E2E Manager local 2026-12-22T12:40Z exit 0 (6 capturas PT-BR/EN/ES desktop/mobile, Axe/console/rede limpos); a evidência de publicação continua valendo somente para `6826c801` (`source_sha c212638e`). Sem autorização/publicação do candidato dirty, não há SHA exato certificável; `VIS-011` segue `HISTORICAL` |
| 28 | F7 | Backup, migração e reversão | 02 | ACEITO | DEV/VERIFY.md — Usage Manager 28; revisar após 12 |
| 29 | F7 | Reconciliação final | 01 | EXTERNO/NO_GO | **26/29 aceitos**; T14 aguarda prova real autorizada; T27 aguarda SHA candidato publicado (E2E Manager/typecheck/Vitest Usage/capturas inspecionadas em 2026-12-22T12:40Z). T25/T26 aceitas em 2026-12-22T08:12Z; T29 reavaliada em `DEV/VERIFY.md` |

## Tarefas e interfaces

### 01 · Base reproduzível

**Arquivos** — `DEV/VERIFY.md`, `go.mod`, `go.sum`.

**Interfaces** — Estado do Git e ferramentas locais. O aceite define a entrega.

- [x] `git status -sb`.
- [x] Registrar branch, HEAD, remoto, Go, Node, pin SDK, arquivos novos e SHA-256 do diff mais hashes dos fontes não rastreados do escopo. Excluir dados locais, .grok e segredos. Conferir git fetch origin release/v1.0.0 e git rev-list --left-right --count HEAD...origin/release/v1.0.0. Se somente atrás e seguro, git merge --ff-only origin/release/v1.0.0. Preservar divergências e conflitos, sem reset.
- [x] Verificar com `git diff --check`.
- [x] **Aceite** — Release correta, divergência explicada e inventário preservado. Recalcular a identificação no fechamento.

### 02 · Cenário isolado

**Arquivos** — `internal/testutil/usage_fixture.go (criar)`, `internal/testutil/usage_fixture_test.go (criar)`, `testdata/usage-manager.json (criar)`.

**Interfaces** — Usa as entregas de 01. O aceite define a entrega.

- [x] Reproduzir com `TestUsageFixtureIsolation`.
- [x] Criar NewUsageFixture(t testing.TB) UsageFixture com Now UTC fixo, A e alias, B, C auxiliar, duas famílias e assinatura USD 1200 centavos. Usar caminhos temporários para NEXUS_REAL_HOME, AI_REAL_HOME, USERPROFILE, XDG, diretórios DATA/CONFIG/STATE de Nexus e legados e home do provedor no processo filho, banco e registro exclusivos e loopback com porta dinâmica. Injetar relógio e adaptador falso. Nunca chamar usage --json contra perfis do host.
- [x] Verificar com `go test -count=1 ./internal/testutil`.
- [x] **Aceite** — Duas execuções com raízes distintas produzem os mesmos resultados, inclusive com raiz externa sentinela intacta.

### 03 · Matriz do diagnóstico

**Arquivos** — `DEV/validation/current/revisao-geral/USAGE_MANAGER_20261218.md`, `internal/tui/usage_table_test.go`, `web/src/features/usage/managerAccountsModel.test.ts`.

**Interfaces** — Usa as entregas de 02. O aceite define a entrega.

- [x] Reproduzir com `TestUsageWindowValidityAndExhaustion, TestRemovedProfileIgnoresLateResponses, TestUsageRejectsOlderObservationForSameAccount`.
- [x] Mapear cada P0/P1 ao teste existente ou à regressão nova da tarefa dona. Usar o JSON de 02 em Go e Vitest. Incluir 0/80 no mesmo grupo, grupo independente, reset passado, cache de 1h, -1, nulo, RATE_LIMITED com e sem percentual, troca de identidade e alias. Registrar entrada, projeção, motivo, saída e teste.
- [x] Verificar com `go test -count=1 ./internal/tui ./internal/core/quota`.
- [x] **Aceite** — Cada cenário possui resultado reproduzível. Divergências ficam vinculadas a 04–10 ou 18–22 até a revisão final.

### 04 · Histórico, API e cache Codex

**Arquivos** — `internal/core/provider/adapters/codex/{codex.go,app_server_usage.go,usage_test.go}`, `internal/profile/usage.go`.

**Interfaces** — Usa as entregas de 02. O aceite define a entrega.

- [x] Reproduzir com `TestCodexSecondaryOnlyAndMissingPercent`.
- [x] Verificar os três filtros Primary em codex.go. Aceitar slot secundário isolado válido e distinguir used_percent ausente ou null do zero explícito na decodificação. Comparar com app-server falso. Manter unknown canônico, daily, monthly e window_90m. Conservar fonte, escopo, grupo, reset e instante. Invalidar para roteamento apenas cache legado ambíguo, renovando sem apagar histórico.
- [x] Verificar com `go test -count=1 ./internal/core/provider/adapters/codex ./internal/core/quota ./internal/profile`.
- [x] **Aceite** — Semanal de 20% usado isolada produz 80% restante sem 5h. Percentual ausente não produz 100%. Duração ausente não habilita seleção. Verificar Pro em amostra sintética separadamente de Prolite, sem inferir pelo nome. A prova real de provedor é rastreada separadamente em 14 e permanece externa.

### 05 · Paridade CLI, TUI, Web e Manager

**Arquivos** — `internal/core/quota/view_builder.go`, `internal/tui/usage_table{,_view,_test}.go`, `web/src/features/usage/{usageModel.ts,UsageAccountCard.tsx,managerAccountsModel.ts,usageModel.test.ts}`.

**Interfaces** — Usa as entregas de 04. O aceite define a entrega.

- [x] Reproduzir com `TestUsageObservedWindowsAcrossWidths e usageModel.test.ts`.
- [x] Partir de BuildQuotaView e ProjectionAt. Projetar validade comum e diferenciar ilimitado explícito, saldo ausente, expirado, limitado e zero. Eliminar `Number(window.remaining) || 0` para dados ausentes. Conciliar corte fixo de 600000 ms do Manager com validade do backend. Renderizar janelas reais em vez de colunas obrigatórias 5h/semana, rótulo traduzido de minutos e detalhe rolável a 60, 90 e 140 colunas.
- [x] Verificar com `go test -count=1 ./internal/tui ./internal/app ./internal/core/quota`.
- [x] **Aceite** — Comparar JSON isolado, tabela, card, Manager e elegibilidade na mesma hora com 03. Sem barra inventada ou duração técnica crua. Rodar também W.

### 06 · Respostas tardias e persistência

**Arquivos** — `internal/profile/{profile.go,usage.go,usage_generation_test.go (criar)}`, `internal/tui/usage_table{,_remove,_test}.go`.

**Interfaces** — Usa as entregas de 02. O aceite define a entrega.

- [x] Reproduzir com `TestUsageRecreatedProfileRejectsLateWrite`.
- [x] Identificar geração persistente por criação e mudança de identidade. Capturar geração, escopo e sequência no início de cada leitura. Revalidar sob o mesmo bloqueio de escrita antes de cada SaveUsageForScope e na aplicação de carga, polling, lote e resposta individual. Mesclar por perfil, preservar linhas ausentes e manter indicador da requisição atual.
- [x] Verificar com `go test -race -count=1 ./internal/profile ./internal/tui`.
- [x] **Aceite** — A removida e recriada como B com mesmo nome durante consulta nunca reaparece, inclusive após reabrir o cache. Resposta antiga não limpa spinner novo. Cobrir login, renomeação, escopo igual e lote parcial.

### 07 · Coleta e resumo

**Arquivos** — `internal/profile/usage.go`, `internal/tui/usage_table{,_test}.go`, `internal/localization/locales/active.{en,es,pt-BR}.json`.

**Interfaces** — Usa as entregas de 06. O aceite define a entrega.

- [x] Reproduzir com `TestUsageRefreshCallsPerWave`.
- [x] Instrumentar RefreshUsageBatch com contador por perfil e barreiras de cancelamento. Cobrir início com e sem --refresh, 9 perfis em ondas de 4, lock ocupado, timeout, login, cache, sem suporte, limite e falha. Usar ProbeOutcome e hora da observação. Traduzir literais restantes da coleta e remoção.
- [x] Verificar com `go test -race -count=1 ./internal/profile ./internal/tui ./internal/localization`.
- [x] **Aceite** — Uma consulta inicial por perfil elegível, zero para removido antes da coleta. Total dos resultados aceitos coincide com o resumo, sem goroutine presa.

### 08 · Elegibilidade comum

**Arquivos** — `internal/core/quota/eligibility.go`, `internal/core/scheduler/{rotation.go,scheduler.go}`, `internal/nexus/{scheduler.go,resource_discovery.go,continuity_controller.go,continuity_controller_test.go}`.

**Interfaces** — Usa as entregas de 04. O aceite define a entrega.

- [ ] Reproduzir com `TestContinuityAndLaunchEligibilityParity`.
- [ ] Comparar SelectBestProfile, SelectNextBalancedProfile e selectContinuityTarget com requisitos reais de modelo e grupo. Reutilizar EvaluateEligibility. Separar sugestões de login explícito das escolhas automáticas. Examinar lastResortEligible inclusive para esgotados, preservar NeedsRefresh e regras AGY. Rejeitar leitura incompleta na seleção automática sem bloquear consulta manual permitida.
- [ ] Verificar com `go test -race -count=1 ./internal/core/quota ./internal/core/scheduler ./internal/nexus -run 'Eligibility|Balanced|Continuity|Fallback'`.
- [ ] **Aceite** — Os três caminhos concordam sobre elegibilidade. Semanal Codex atribuível é aceita, semanal AGY segue política própria. Só restam diferenças intencionais de ordenação documentadas.

### 09 · Aliases e exclusão por identidade

**Arquivos** — `internal/core/scheduler/{rotation.go,scheduler.go,scheduler_test.go}`, `internal/nexus/continuity_controller{,_test}.go`.

**Interfaces** — Usa as entregas de 08. O aceite define a entrega.

- [ ] Reproduzir com `TestRotationCountsVerifiedAccountOnce`.
- [ ] Agrupar candidatos verificados pela chave de AccountScope antes do ranking. Escolher representante autenticado, apto e recente com desempate estável. Propagar exclusões e cooldown por identidade através de todos os saltos. Não mesclar identidades não verificadas por e-mail. Preservar preferências válidas.
- [ ] Verificar com `go test -race -count=1 ./internal/core/scheduler ./internal/nexus -run 'Alias|Rotation|Continuity|Balanced'`.
- [ ] **Aceite** — A e alias somam uma vaga. Esgotamento de A elimina ambos. B e C disponíveis seguem hierarquia e não retornam a A por outro nome.

### 10 · Distribuição e reinício

**Arquivos** — `internal/core/scheduler/{rotation.go,scheduler_test.go}`.

**Interfaces** — Usa as entregas de 09. O aceite define a entrega.

- [ ] Reproduzir com `TestBalancedDistributionAcrossProcesses`.
- [ ] Medir 30 lançamentos concorrentes com 3 contas iguais, repetir após reiniciar seletor e com saldos 85/10, cache antigo e todas zeradas. Persistir cursor sob lock por identidade. Se concentração decorrer de leitura antiga, simular reserva de lançamento, liberação em falha e reinício antes de adotar a mudança.
- [ ] Verificar com `go test -race -count=3 ./internal/core/scheduler -run 'Balanced|Rotation'`.
- [ ] **Aceite** — Dez escolhas por identidade empatada, volta completa antes de repetir, preferência por 85 quando aplicável. Sem elegíveis, motivo e próximo reset conhecido. Registrar contagens.

### 11 · Uma troca por sessão

**Arquivos** — `internal/control/registry/continuity_claim{,_test}.go`, `internal/control/handoff/{service.go,account.go,context.go,handoff_test.go}`, `internal/nexus/{continuity_controller.go,quota_monitor_service.go,quota_pattern_continuity.go}`.

**Interfaces** — Usa as entregas de 08. O aceite define a entrega.

- [ ] Reproduzir com `TestManualAndAutomaticHandoffSingleOwner`.
- [ ] Usar uma única reserva ClaimContinuity(runtimeID, token, reason) no serviço comum. Encaminhar titular existente internamente ou mover aquisição para o serviço. Remover gravação integral obsoleta previousPending. Revalidar geração, consentimento automático, origem, destino, sessão e esgotamento antes de parar a origem. Recusar erro de coleta como sinal de saldo zero.
- [ ] Verificar com `go test -race -count=1 ./internal/control/registry ./internal/control/handoff ./internal/nexus -run 'Claim|Handoff|Continuity|QuotaMonitor'`.
- [ ] **Aceite** — Monitor, terminal e pedido manual simultâneos em dois processos geram um único titular. Revogação, falha de rede ou alvo inelegível preservam origem. Liberar apenas com token correto.

### 12 · Recuperar operação interrompida

**Arquivos** — `internal/control/registry/continuity_recovery.go (criar)`, `internal/control/registry/continuity_recovery_test.go (criar)`, `internal/control/handoff/{account.go,context.go}`, `internal/nexus/continuity_controller.go`.

**Interfaces** — Usa as entregas de 11. O aceite define a entrega.

- [x] Reproduzir com cobertura de `TestContinuityOperationPersistsBeforeEffectsAndAcrossRestart` e `TestRuntimeApplicationServiceReconcilesContinuityOnStartup`.
- [x] Persistir identidade e etapa antes dos efeitos externos. A reconciliação é chamada na criação do serviço RuntimeApplication (incluindo startup da API) e antes de nova tentativa; identidade inclui PID/geração, registro e linhagem. Ambiguidade mantém a reserva.
- [x] Verificar com `go test -json -race -count=1 -tags=gtk3 ./internal/control/registry ./internal/control/handoff ./internal/nexus -run 'Recovery|Continuity|Rollback'`.
- [x] **Aceite** — Saída JSON: 87 testes selecionados, 0 FAIL; provas cobrem operação persistida após restart, fonte parada antes do lançamento, sucessor vivo adotado sem novo processo, reconciliação repetida, owner vivo, PID reutilizado e lançamento ambíguo não registrado. O novo teste verifica a chamada de startup e que não há launch do provedor.

### 13 · Teste integrado em pseudoterminal

**Arquivos** — `internal/control/handoff/handoff_pty_test.go (criar)`, `internal/control/host/session_discovery_test.go`, `internal/control/web/terminal_handoff_authenticated_test.go`, `internal/nexus/continuity_controller_test.go`.

**Interfaces** — Usa as entregas de 10,12,16. O aceite define a entrega.

- [x] Reproduzir com `TestContinuityPTYEndToEnd`; substituir o teste antigo de falha de checkpoint, que só falhava na validação do alvo, por uma falha real de gravação.
- [x] Usar processo filho/SessionHost descartável. Cobertura integrada inclui descoberta tardia, cliente destacado após fechar a conexão e reanexado no sucessor, entrada única, PID e encerramento da origem; testes adjacentes cobrem rollback, revogação, limite de saltos, alvo ausente, agente/projeto, persistência e cancelamento.
- [x] Verificar com `go test -json -race -count=1 -tags=gtk3 ./internal/control/host ./internal/control/handoff ./internal/control/web ./internal/nexus -run 'Continuity|TerminalHandoff|Discover|Rollback'` e complemento `go test -json -race -count=1 -tags=gtk3 ./internal/control/handoff -run 'CheckpointFailure|Cancellation'`.
- [x] **Aceite** — Gates exit 0: 72/72 eventos PASS no integrado; complemento 2/2. `TestContinuityPTYEndToEnd` reconecta ao sucessor após restart do registry sem criar terceiro runtime; mensagens são entregues uma vez; a origem termina. Falha de persistência/cancelamento mantêm operação segura, e testes de guard/revocation preservam a origem.

### 14 · Prova com provedor

**Arquivos** — `DEV/validation/current/revisao-geral/USAGE_MANAGER_REAL.md (criar)`.

**Interfaces** — Usa as entregas de 13. O aceite define a entrega.

- [x] `Registrar pré-condições sem segredos`.
- [x] Ler cota oficial de duas identidades Codex distintas já autenticadas, sem copiar credenciais nem enviar prompt. Ambas tinham quota positiva; evidência em `DEV/validation/current/revisao-geral/USAGE_MANAGER_LIVE_QUOTA_20261220/README.md`.
- [ ] Usar somente sessão descartável autorizada, duas identidades elegíveis com retomada suportada e limite naturalmente observado. Checar ID do provedor e mesmo provedor em terminal. Separar evidência de leitura Pro da troca real. Nunca forçar gasto, reutilizar sessão de trabalho ou copiar credenciais.
- [ ] Verificar com `Conferir eventos sanitizados de pedido, substituição e retomada e uma nova interação autorizada`.
- [x] **Aceite** — Sem condições reais marcar EXTERNO, identificar qual faltou e continuar. Não converter PTY simulado em aprovação real.

### 15 · Política em todas as entradas

**Arquivos** — `internal/core/profilepolicy/monitoring{,_test}.go`, `internal/core/fallback/fallback.go`, `internal/control/{driver/driver.go,launcher/launcher.go,launcher/sandbox_command.go}`, `internal/app/control_cmd.go`, `internal/nexus/{resource_discovery.go,agent_projection_service.go,sandbox_projection.go,intelligence_provider.go}`.

**Interfaces** — Usa as entregas de 02. O aceite define a entrega.

- [ ] Reproduzir com `TestMonitoringExecutionMatrix`.
- [ ] Traçar chamadas diretas, comandos personalizados, perfil padrão, retomada, agentes, protocolo estruturado, sandbox, remoto e as duas trocas. Revalidar CheckExecution(provider, name string) error após resolver perfil e antes de iniciar processo ou parar origem. Política por perfil, indicar aliases separadamente. Permitir leitura autorizada sem iniciar trabalho.
- [ ] Verificar com `go test -race -count=1 ./internal/core/profilepolicy ./internal/core/fallback ./internal/control/driver ./internal/control/launcher ./internal/app ./internal/nexus -run 'Monitoring|ExecutionPolicy'`.
- [ ] **Aceite** — Contador de processos de trabalho zero com marcador ativo ou ilegível. Consulta de cota funciona. Sem marcador, execução comum preservada. Cobrir também seleção explícita.

### 16 · Excluir corrida com lançamento

**Arquivos** — `internal/core/profilepolicy/admission.go (criar)`, `internal/core/profilepolicy/admission_test.go (criar)`, `internal/profile/profile.go`, `internal/control/launcher/launcher.go`, `internal/core/fallback/fallback.go`.

**Interfaces** — Usa as entregas de 15. O aceite define a entrega.

- [x] Reproduzir com `TestMonitoringAdmissionAcrossProcesses` e `TestMonitoringAdmissionActivation`.
- [x] Serializar mudança de política e admissão com o mesmo lock interprocesso. A reserva persiste até o runtime rastreável assumir ou a execução provar término; estado ilegível, geração antiga/recriada e filhos opacos ficam bloqueados.
- [x] Verificar com `go test -json -race -count=3 -tags=gtk3 ./internal/core/profilepolicy ./internal/control/launcher ./internal/profile -run 'Admission|Monitoring|Recreated'`.
- [x] **Aceite** — Exit 0; 339 eventos PASS/0 FAIL em três execuções. As duas ordens da disputa têm um vencedor; sessão ativa fica intacta; restart preserva bloqueio; geração e leitura inválidas falham fechadas; descendente opaco não é liberado apenas por timeout.

### 17 · Controle autenticado e histórico

**Arquivos** — `internal/control/web/{handlers_profile_monitoring.go (criar),handlers_profile_monitoring_test.go (criar),routes.go,server.go}`, `internal/nexus/resource_discovery.go`, `web/src/{nexus/api.ts,typeDefs/usage.ts,features/usage/UsageAccountCard.tsx}`.

**Interfaces** — Usa as entregas de 06,16. O aceite define a entrega.

- [x] Reproduzir com `TestMonitoringControllerOnly`.
- [x] Projetar monitoring_only no inventário. Adicionar PUT /api/v1/profiles/monitoring com provider, profile, enabled e revisão esperada, controlador autenticado e CSRF. Histórico de mudança com ator e instante. Conflito 409 recarrega estado. Confirmar reativação na Web e mostrar impedimento para perfis reservados. Expor controle após 15–16.
- [x] Verificar com `go test -json -race -count=1 -tags=gtk3 ./internal/control/web -run 'Monitoring|ManagerRole'`.
- [x] **Aceite** — Controlador autorizado persiste e recarrega. Viewer e manager não alteram política. Sem CSRF válido a mutação por cookie falha. W focado e E2E de navegador cobriram os estados reservado e reativado.

### 18 · Inventário, sincronização e cobertura de aliases

**Arquivos** — `web/src/features/usage/{managerAccountsModel.ts,managerAccountsModel.test.ts,ManagerAccountsPanel.tsx}`, `internal/nexus/store/manager_metrics{,_test}.go`.

**Interfaces** — Usa as entregas de 05. O aceite define a entrega.

- [ ] Reproduzir com `managerAccountsModel.test.ts e TestManagerObservedPeakSeparatesCyclesAndAssignments`.
- [ ] Agrupar por escopo verificado e reconciliar janelas complementares da mesma dimensão e ciclo. Preferir medição válida mais recente. Preservar edição durante sincronização, indicar conflito de revisão, erro e recuperação das métricas. Testar duas sessões editando pessoa e equipe.
- [ ] Verificar com `go test -count=1 ./internal/nexus/store -run Manager`.
- [ ] **Aceite** — Dois perfis, uma conta, uma cobrança. Sem misturar resets ou períodos de atribuição. Rodar W e confirmar primeira sessão atualizada sem perder rascunho.

### 19 · Vínculo financeiro no navegador

**Arquivos** — `web/scripts/e2e-manager-reports.mjs`, `web/src/features/usage/ManagerManualSubscriptions.tsx`, `internal/nexus/store/manager_manual_subscriptions_test.go`, `internal/control/web/handlers_manager_subscriptions_test.go`.

**Interfaces** — Usa as entregas de 02,28. O aceite define a entrega.

- [x] Reproduzir com `TestManualSubscriptionLifecycleAndAtomicLink e cenário Playwright com identidade sintética verificada`.
- [x] Expandir fluxo criar, editar, arquivar, reativar e vincular. Usar API autenticada e banco descartável. Testar vínculo simultâneo, preço já existente, conta offline, recarga, revisão antiga e falha entre gravações. Comparar histórico, banco e CSV.
- [x] Verificar com `node web/scripts/e2e-manager-reports.mjs`.
- [x] **Aceite** — USD 12 ativos viram zero ao arquivar e USD 12 após reativar e vincular, nunca USD 24. Falha mantém ambos os registros anteriores. Sem telemetria fictícia para assinatura manual.

### 20 · Relatórios por pessoa, equipe e provedor

**Arquivos** — `internal/nexus/store/manager_report{,_test}.go`, `internal/control/web/handlers_manager_report.go`, `web/src/features/usage/{ManagerReportsPanel.tsx,managerReportModel.ts,managerReportModel.test.ts}`.

**Interfaces** — Usa as entregas de 18,19. O aceite define a entrega.

- [x] Reproduzir com `TestManagerReportWindowsSeparatesDimensionsAndDeduplicatesAliases`.
- [x] Consolidar 7, 30 e 90 dias por pessoa, equipe e provedor. Usar ManagerReportWindows com corte na atribuição e deduplicação por ciclo. Mostrar amostras, cobertura, máximos, médias e lacunas. Separar custos medidos, mensalidade atual e projeção anual por moeda. Histórico começa na primeira revisão disponível.
- [x] Verificar com `go test -json -count=1 -tags=gtk3 ./internal/nexus/store ./internal/control/web -run 'Manager|Manual'`.
- [x] **Aceite** — API, tabela e CSV concordam ao filtrar. USD 12 e BRL 50 geram USD 144 e BRL 600 ao ano. Preço ausente difere de zero; não há soma entre moedas nem atribuição retroativa. W e E2E passaram.

### 21 · Previsão e ociosidade

**Arquivos** — `internal/nexus/store/manager_{metrics,report,report_test}.go`, `web/src/features/usage/{managerReportModel.ts,managerReportModel.test.ts,ManagerReportsPanel.tsx}`.

**Interfaces** — Usa as entregas de 20. O aceite define a entrega.

- [x] Reproduzir com `TestManagerCycleCoverage`.
- [x] Proposta operacional aplicada: somente ciclos concluídos, reset e duração conhecidos e quatro trechos amostrados contam. Média usa picos desses ciclos; ociosidade exige cinco ciclos e média abaixo de 30%. Reset diferente não combina; lacunas permanecem visíveis no mapa de calor.
- [x] Verificar com `go test -json -count=1 -tags=gtk3 ./internal/nexus/store -run 'Manager|Coverage'`.
- [x] **Aceite** — 4 ciclos, 30% exatos, reset trocado e cobertura incompleta não geram sinal; 5 completos a 29% geram. Zero observado difere de nenhuma amostra. W e E2E passaram; sem ajuste automático de plano.

### 22 · Papéis, descoberta e acessibilidade

**Arquivos** — `internal/control/web/{manager_role_test.go,server.go}`, `web/src/features/work/{featureAnnouncements.ts,featureTourDefinitions.ts}`, `web/src/i18n/locales/{pt-BR,en,es}.ts`, `web/scripts/e2e-manager-reports.mjs`.

**Interfaces** — Usa as entregas de 17,20,21. O aceite define a entrega.

- [x] Reproduzir com `TestManagerRole e testes W`.
- [x] Cobrir métodos/rotas dos papéis controller, Manager, Viewer e sessão ausente; manter metadados mínimos, negar execução/administração/refresh direto, e conferir CSV, anúncios e tour localizados PT-BR/EN/ES com seletor por instância.
- [x] Verificar com `go test -json -race -count=1 -tags=gtk3 ./internal/control/web -run 'Manager|Monitoring'`.
- [x] **Aceite** — W 34/209, todos os 32 testes de contraste por tema e E2E passaram. Tour não executa ações; Playwright confirmou zero overflow horizontal, Axe sem violações, zero erros de console/rede e bloqueio de ação privilegiada.

### 23 · Revisão compatível do SDK

**Arquivos** — `go.mod`, `go.sum`, `docs/architecture/quota/TEAM_CAPACITY_FOLLOWUP.md`.

**Interfaces** — Usa as entregas de 01. O aceite define a entrega.

- [x] `git -C <checkout-sdk> ls-remote --heads --tags origin`.
- [x] Verificar heads, tags e histórico alcançável em cópia temporária. Para cada candidato usar git ls-tree -r --name-only no SHA e conferir externalusage/ccusage.go, capacity/team_report.go, remoteconnect/host_runtime.go e wsadapter. Verificar contratos por compilação temporária. Registrar SHAs, ausência e incompatibilidades.
- [x] Verificar com `go mod verify`.
- [x] **Aceite** — Inventário documentado mesmo se faltar revisão. Preservar pin e38612070f4c se incompatível, bloquear só a integração 24. Não usar replace local.

### 24 · Importação ccusage consentida

**Arquivos** — `go.mod`, `go.sum`, `internal/control/web/handlers_ccusage.go (criar)`, `internal/control/web/handlers_ccusage_test.go (criar)`, `docs/architecture/quota/EXTERNAL_USAGE_AND_PUBLIC_STATUS.md`.

**Interfaces** — Usa as entregas de 23. O aceite define a entrega.

- [x] Reproduzir com `TestCCUsageConsentAndDeduplication`.
- [x] Exigir candidato verificado de 23. Validar em cache limpo, atualizar pin imutável e soma. Integrar ParseCCUsageDaily do SDK com importação JSON manual local, consentimento a cada operação, limite de corpo e deduplicação. Reusar apresentação de uso externo. Sem scanner adicional, npm automático ou atribuição a invocações gerenciadas.
- [x] Verificar com `go test -count=1 ./internal/control/web ./internal/nexus -run 'CCUsage|ExternalClaude|RemoteConnect'`.
- [x] **Aceite** — Corpo inválido, repetido e sem consentimento cobertos. Importação idempotente, build limpo e Remote Connect aprovados. Executar W e descoberta se visível. Se bloqueado, preparar amostras e testes de contrato independentes do SDK.
- [x] Desbloqueio 2026-12-21 — PR #34 do SDK mesclado em `main` (`a871489849f4e0e130c72642522db2c4b470e51c`) com `externalusage/ccusage.go`, `capacity/team_report.go`, `remoteconnect/wsadapter` e `host_runtime.go` no mesmo commit. Proxy resolve `v0.0.0-20261221125803-a871489849f4`; download em `GOPATH` descartável contém os quatro caminhos; Nexus pinado nela; `go mod verify` ok; `go build -tags gtk3 ./internal/... ./cmd/...` exit 0; testes alvo, `go test -count=1 -tags gtk3 ./...` e `make quality` completos com rc=0. Aviso legal, `GO_LICENSES.md` e SBOM sincronizados com a revisão; `verify-release-docs.mjs` exit 0.
- [x] Caminho bloqueado preparado — amostras sintéticas (focada, unificada e inválida) e contrato do parser conferidos em módulo temporário contra `IAPro-SDK@v0.0.0-20261220211916-931e8709a4ab`: allowlist de agentes, 4 MiB, 3.660 linhas, dedup por data, zero medido ≠ ausência e custo ignorado; registrado em `docs/architecture/quota/EXTERNAL_USAGE_AND_PUBLIC_STATUS.md`. Não substitui o aceite: consentimento, CSRF, limite HTTP, persistência idempotente e UI dependem da revisão compatível.

### 25 · Qualidade Go e concorrência

**Arquivos** — `Makefile`, `DEV/VERIFY.md e arquivos dos diagnósticos efetivamente reproduzidos`.

**Interfaces** — Usa as entregas de 07,10,13,17,22. O aceite define a entrega.

- [x] `Comparar lint na base exportada com git archive e árvore local usando a mesma ferramenta` — `golangci-lint 2.13.2` com sysroot GTK3: base `git archive HEAD` em `/tmp/nexus-t25-base-export` 0 issues; árvore local `make lint-go GO_TAGS=gtk3` 0 issues; os 26 achados históricos eram do snapshot `dd2b5910` e não se reproduzem.
- [x] Rodar G abaixo: `make test-go GO_TAGS=gtk3` exit 0 (78 pacotes `ok`, 14 sem testes, 4302 RUN, 3343 PASS, 19 SKIP, 0 FAIL); race dos nove pacotes sem DATA RACE (7 em lote com 1747 PASS + `internal/nexus` isolado 837 PASS + `internal/nexus/store` isolado 195 PASS; os dois últimos excederam 10m no lote paralelo por contenção de fsync/migração SQLite, não por falha de asserção). Lint na base e local 0 issues; `git diff --check` PASS.
- [x] Verificar com `make security GO_TAGS=gtk3` — exit 0, 0 vulnerabilidades alcançáveis (10 achados em módulos sem caminho de chamada).
- [x] **Aceite** — G completo e segurança com retorno 0; diferenças anteriores (26 achados de lint) discriminadas, 19 testes SKIP preservados do baseline, nenhuma dependência de host pendente com o sysroot GTK3 exportado.


### 26 · Qualidade Web e integração

**Arquivos** — `web/src/features/hud/HudSizeControls.module.scss`, `DEV/validation/FRONTEND_LATEST.md`, `web/scripts/e2e-manager-reports.mjs`.

**Interfaces** — Usa as entregas de 05,22. Agendar em janela sem build Go concorrente. O aceite define a entrega.

- [x] `npm --prefix web run check:styles` — exit 0 (6 testes Node, allowlist de CSS, workspace, token parity 483 literais aceitos/0 regressões).
- [x] W, verificação de tokens e `make web-verify` passaram sequencialmente: W 34 arquivos/209 testes; `make web-verify` 10/10 com Vitest 206 arquivos/1258 testes; `make quality GO_TAGS=gtk3` exit 0 (format, lint, stylelint, typecheck, lint-go, test-go, Vitest, version-check).
- [x] `make quality` e `make quality GO_TAGS=gtk3` — ambos executados com sysroot GTK3 exportado; `make quality GO_TAGS=gtk3` exit 0 neste shell (o exit 2 anterior era ausência de `PKG_CONFIG_SYSROOT_DIR`/`PKG_CONFIG_PATH` no shell, não do código).
- [x] HUD: contrato conferido; `web/src/features/hud/HudSizeControls.module.scss` já tem `padding-right: var(--nx-space-2)` (`--nx-space-2: var(--nx-spacing-2)` = 8px em `01-foundation.css`), baseline de tokens intacto; capturas antes/depois do E2E HUD preservadas em `/tmp/nexus-t26-hud-before` e `/tmp/nexus-t26-hud-after`, arte NEX equivalente.
- [x] Verificar com `node web/scripts/e2e-manager-reports.mjs` — exit 0, seis capturas PT-BR/EN/ES desktop/mobile em `/tmp/nexus-t25-tmp/nexus-manager-link-evidence-pzZ0Mt`, Axe/console/rede limpos e sem overflow; E2E HUD `node web/scripts/e2e-hud.mjs` PASS.
- [x] **Aceite** — todos os comandos passam; antes/depois do HUD comparado; capturas reais desktop e móvel do Manager em três idiomas guardadas; nenhuma compilação Go durante reconstrução Web.

### 27 · Evidência visual do candidato

**Arquivos** — `docs/product/feature-discovery.md`, `DEV/VERIFY.md`, `manifestos usados por scripts/docs-verify.mjs`.

**Interfaces** — Usa as entregas de 26. O aceite define a entrega.

- [ ] `Conferir revisão publicada e correspondência do código com árvore testada` — `6826c801` publicado em `origin/release/v1.0.0`; diff `c212638e..6826c801` limitado a `docs/assets/**` (0 arquivos de código); código `985d6a00`/`c212638e`.
- [ ] Preparar evidência local mesmo sem publicação. Quando houver SHA publicado correspondente, rodar em checkout descartável as jornadas de Usage, Manager e tour com dados sintéticos. Executado em `/tmp/nexus-t27-6826` no próprio `6826c801`: E2E Manager PASS e 31 arquivos/195 testes Web verdes.
- [ ] Verificar com `node scripts/docs-verify.mjs` — **exit 0** em clone limpo do SHA publicado (`274 Markdown files, 33 required assets/files`).
- [ ] **Aceite** — Capturas sintéticas recapturadas pelo CI com `source_sha c212638e`, publicado como `6826c801`; `docs-verify` e E2E Manager exit 0 nesse SHA; `VIS-011` mantido `HISTORICAL`. Nenhum commit/push deste agente no CI; a publicação foi feita pelo workflow a partir do push autorizado.

### 28 · Backup, migração e reversão

**Arquivos** — `internal/nexus/store/manager_assignments_test.go`, `internal/nexus/store/manager_manual_subscriptions_test.go`, `docs/architecture/manager-accounts.md`.

**Interfaces** — Usa as entregas de 02. O aceite define a entrega.

- [x] Reproduzir com `TestManagerBackupUpgradeRestore`.
- [x] Em banco descartável anterior a 0052 criar backup SQLite consistente incluindo WAL, validar integridade, aplicar 0052 e 0053, repetir abertura e restaurar em outro diretório. Comparar revisões, atribuições e preços. Documentar rollback compatível, pausa de novas trocas e conciliação das reservas, preservando proteção e histórico.
- [x] Verificar com `go test -count=1 ./internal/nexus/store -run 'Manager|Manual'`.
- [x] **Aceite** — Restauro íntegro, sem duplicar revisões ou alterar dados reais. Fazer antes de 19. Revisar procedimento após 12.

### 29 · Reconciliação final

**Arquivos** — `DEV/plans/GOAL_USAGE_MANAGER.md`, `DEV/{WORKLOG,VERIFY,HANDOFF}.md`, `docs/architecture/{manager-accounts,manager-reference-matrix}.md`.

**Interfaces** — Usa as entregas de 01. O aceite define a entrega.

- [x] `Conferir 01–28 contra as evidências finais`.
- [x] Executar no fim de cada rodada quando não houver outra tarefa local pronta. Registrar matriz com 29 linhas, revisão, hash atualizado, arquivos, comandos, resultados, evidências e bloqueios. Invalidar resultados se código afetado mudou. Separar local, real, SDK e visual. Atualizar o índice e a próxima ação de cada bloqueio.
- [x] Verificar com `git diff --check`.
- [x] **Aceite histórico em 2026-12-22T00:45Z** — Relatório com matriz de 29 linhas em `DEV/VERIFY.md`; naquele snapshot havia 27/29 e T27 estava aceita no SHA publicado `6826c801`. **Estado atual (2026-12-22T08:12Z):** 26/29 aceitos após T25/T26; restam externos T14 (prova real), T27 (SHA candidato publicado) e T29 `NO_GO`.

## Comando para o executor

```text
/goal Execute docs/superpowers/plans/2026-12-18-usage-manager.md integralmente com o Orquestrador Maestro e Superpowers. Leia a especificação vinculada e rode python3 DEV/plans/usage_manager_queue.py. Retome o estado existente, use agentes em paralelo nas frentes independentes e siga a fila até esgotar todas as ações autorizadas. Corrija falhas e registre evidências por ID. Respeite a release e preserve o trabalho local. Sem commit automático, push, publicação, ações destrutivas ou homologação de SO. Entregue a matriz das 29 tarefas, arquivos, resultados, evidências e bloqueios comprovados. Declare conclusão somente com todos os aceites.
```

## Plano completo de resolução após revisão independente (2026-12-22T00:58Z)

Esta seção substitui qualquer estado anterior incompatível no plano e no handoff. A revisão foi feita por Claude em modo somente leitura e confrontada com o repositório. A branch local e a remota estão em `6826c801cc745642c08cc7a90b4c220c27e2a587`; o working tree contém alterações não commitadas em continuidade, retomada e balanceamento. `.grok/settings.json` é local e fica fora do escopo. A unidade transitória `nexus-manager-internal.service` está **inativa**. Não religar o Manager LAN até os gates de segurança e integridade abaixo passarem.

### Critérios arquiteturais fixos

- Preservar a decisão do owner: sem login para os clientes da rede privada configurada; não abrir bind público, túnel ou URL anônima fora do CIDR. Documentar o risco residual: qualquer dispositivo dentro do CIDR autorizado pode ler e alterar alocações, tráfego HTTP está em claro e a auditoria atual pode identificar apenas o IP.
- Proteger a fronteira por IP direto e `Host` exato do listener, com porta; aceitar `localhost` apenas para bind loopback. Não confiar em `X-Forwarded-Host` nem aceitar nomes DNS genéricos. Validar antes de CORS, `OPTIONS`, handler de API, SPA e assets. Host inválido deve ser recusado antes de qualquer dado ser serializado.
- Não exigir `Sec-Fetch-Site` em rede local: navegadores podem omitir o cabeçalho para IP privado. Se presente, rejeitar explicitamente `cross-site`. Escritas continuam exigindo método permitido, Origin exata, JSON e CSRF válido; Origin, CSRF e Fetch Metadata ausentes/incorretos devem ter testes.
- Modo Manager precisa de uma fronteira de rotas deny-by-default e de processo passivo. Não registrar no mux Manager rotas de bootstrap que possam emitir sessão Controller, pairing, desktop bootstrap, observações compartilhadas, Browser MCP ou rotas Workspace. Não reconciliar/cancelar runs de outra instância nem executar monitores, limpeza ou endpoint Browser. Se a coleta não estiver ativa, a UI deve indicar a idade dos dados.
- Nenhuma alteração deve reduzir a proteção de continuidade, apagar sessões, matar providers ou modificar credenciais/plano. Troca preventiva perto do limite requer consentimento novo, independente de `automatic_fallback`, e desligado por padrão.

### Sequência executável e critérios de aceite

| Ordem | Frente | Trabalho | Aceite verificável |
|---|---|---|---|
| A0 | Congelar base local | Calcular hash do diff e hashes dos arquivos-fonte dirty sem abrir `.grok`; inventariar alterações, HEAD e remoto. Manter exatamente `release/v1.0.0`. Confirmar donos/escopo dos testes antes de modificar. | Hash antes/depois de cada gate relevante; nenhum arquivo do owner descartado; fila do plano passa e mostra 11/29 até revalidação. |
| S1 | Completar testes de boundary | Já existe `internal/control/web/manager_lan_boundary_test.go` contra `srv.Handler()`. Preservar os cenários atuais e completar GET/HEAD/OPTIONS para `/manager`, asset real e APIs; IPv6; `Sec-Fetch-Site: same-site`; handler spy e snapshot DB/revisão/auditoria após recusas. Para escrita cobrir Origin com esquema/porta errados, CSRF da outra instância, JSON case/charset e método proibido. Registrar RED/GREEN apenas ao observar os testes antes/depois da implementação; não inventar RED retroativo. | Todos os casos inválidos recusados antes de handler/side effect; Host/IP corretos passam; fixtures usam `srv.URL()` e dados temporários. Se um RED ainda não existir, teste novo deve falhar antes da correção respectiva. |
| S2 | Uma fronteira externa | Implementar checagem de peer IP dentro do CIDR + Host exato do listener em middleware único, antes de CORS/OPTIONS/rotas. Canonicalizar IP e porta de forma segura; não usar header de proxy. Origin/CSRF continuam defesa de escrita. | Todo Host fora da allowlist recebe 403/400 em API, SPA e assets; Host certo passa; sem handler/serialização em casos recusados. Nenhum teste depende de exigir `Sec-Fetch-Site`. |
| S3 | Mux Manager isolado | A rota de Manager deny-by-default já está no dirty tree. Revisar a lista contra todas as chamadas da SPA. Excluir `/api/v1/health` (revela versão), `/api/v1/auth/bootstrap`, `/api/v1/auth/pair`, `/api/v1/desktop/bootstrap`, `/shared/observations`, Browser MCP e Workspace. Se necessário, oferecer apenas `GET /health` mínimo, ainda sujeito a CIDR e Host. Verificar contrato de `session/rotate`: alinhar Content-Type do cliente ou remover do mux interno se a página não o usa; o modo sem login não deve emitir cookie/role Controller. | Varredura por método/rota confirma somente endpoints Manager indispensáveis; bootstrap e superfícies externas retornam 404/403; sessão fica efêmera e Manager. |
| S4 | Processo passivo e isolamento de instâncias | Core e server já condicionam monitoramento, orphan cleanup e reconciliação/background ao modo Manager no dirty tree. Confirmar outros startup paths e que nenhuma chamada de `resources` inicia detecção/probes em cada GET (cache/snapshot ou remover a rota se não indispensável). | Teste com Workspace run ativo + Manager iniciado mantém o run `running`; nenhum monitor, cleanup ou Browser endpoint inicia; leituras de inventário não executam providers e retornam frescor explícito. |
| D1 | Draft e paste | Reproduzir paste bracketed em blocos completos e fragmentados (`ESC[200~ ... ESC[201~`) em `input_draft.go`. Rastrear entrada antes de failover e validar chamadas de submit/clear. | Colar texto sem enviar preserva rascunho e impede troca; submit explícito limpa conforme contrato. Fragmentação de bytes não perde texto. |
| D2 | Consentimento da troca preventiva | Separar prevenção de limite de `automatic_fallback`, com configuração própria, anúncio/i18n se visível, default off. Documentar exatamente se gatilho é 90%, esgotamento ou ambos e como destino elegível é medido. | Perfil com somente `automatic_fallback=true` não troca por 90%; somente o novo opt-in permite prevenção; 0%/esgotamento mantém política atual. Testes cobrem configuração antiga, reset e margem do destino. |
| D3 | Balanceamento com sessões | Reproduzir a observação de que sessão aberta pode fazer caminho de rotação ignorar cursor. Medir candidatos iguais/desiguais com e sem sessões abertas em 30 lançamentos concorrentes, após falha e reinício. Alterar scheduler somente se RED demonstrar concentração sem motivo de elegibilidade. | Contagens, identidade, capacidade observada e estado de sessão ficam no log sanitizado; cursor persistido é respeitado e exclusão/quota do provedor permanece prioritária. Teste repetido com `-race`. |
| D4 | Integração de continuidade preventiva | Cobrir `APPROACHING_LIMIT`, guard da origem, margem do destino, `codexTurnIdle`, prova de processo/sessão e uma única reivindicação; incluir reserva ou falha concorrente entre idle-check e stop. | Uma execução mostra transição completa em PTY com provider sintético e rollback; nenhuma troca ocorre com entrada/draft, sessão ativa ambígua, destino sem margem ou consentimento ausente. |
| D5 | Retomada compartilhada | Revisar `resume_shared.go`, conversation/transcript, adapters Claude/OpenCode, scheduler e storage. Verificar identidade/ID real da sessão, workspace path, argumento CLI e compatibilidade do transcript; nunca usar basename de pasta como opção do provider. | Testes sintéticos cobrem `--continue`/ID, nome de pasta que começa `-`, retomada de sessão correta e falha segura; sem leitura de perfil real. Teste real `--yolo` não entra no gate sem autorização separada. |
| S5 | Documentação operacional | Atualizar `docs/architecture/manager-accounts.md` e `docs/cli/README.md`: bind, CIDR, Host, risco sem login/HTTP, processo passivo, frescor, portas, stop/start e recuperação. Corrigir DEV/HANDOFF sobre serviço inativo, binário sem SHA limpo e limites do backup em `/tmp`. | `node scripts/docs-verify.mjs` passa; nenhum texto descreve serviço como ativo; documentação não recomenda exposição pública. |
| V1 | Gates de integração | Rodar em sequência sobre a mesma árvore congelada, sem builds simultâneos: testes focados, corrida, suites Go/Web, segurança, E2E e docs. Se qualquer fonte mudar, repetir gate afetado e recalcular hashes. `exit 143` é inconclusivo, nunca aprovado. | Todos os comandos retornam 0, contagem de testes efetivamente executados e SHA/hash correspondem à árvore; sem regressões de qualidade ou achados alcançáveis. |
| V2 | Reaceite da matriz | Reaceitar por dependência: 08; 09; 10; 11; 12; 15; 16; 13; 17; 22; 25; 26; 27. Não alterar estado sem evidência. | Script da fila passa; matriz reflete 29 itens; cada ACEITO aponta a registro de mesmo SHA ou teste reexecutado no diff atual. |
| V3 | Prova real T14 | Só com sessão de teste descartável autorizada e observação natural. Verificar saldo, iniciar sessão, aguardar esgotamento real, selecionar destino conforme provider, continuar conversa com prova do mesmo ID e reconciliar custo/estado. Não gastar quota para fabricar esgotamento. | Evidência sanitizada do estado antes/depois, reset, runtime, mesma conversa retomada e destino; sem identidade, prompt ou credencial. Se não ocorrer naturalmente, T14 permanece EXTERNO/PARCIAL. |
| V4 | Visual e conclusão | Captura visual no SHA final publicado exige push/CI autorizado. O resultado atual de `6826c801` só cobre esse SHA; T27 do candidato futuro volta a exigir evidência correspondente. Fechar T29 depois de V2/V3 ou deixar bloqueio T14 explícito. | Sem declarar conclusão com tarefa aberta; sem instalar/religar serviço, publicar ou fazer push enquanto faltar autorização específica. |

### Comandos de validação previstos

Executar conforme a fase e sem paralelizar suites pesadas:

```bash
go test -race -count=1 ./internal/control/web -run 'Manager|Monitoring|Bootstrap|Origin'
go test -race -count=3 ./internal/core/scheduler -run 'Balanced|Rotation|OpenSessions'
go test -race -count=1 ./internal/control/host ./internal/control/driver ./internal/control/handoff ./internal/control/registry ./internal/nexus
make quality GO_TAGS=gtk3
make web-verify
make security GO_TAGS=gtk3
go test -race -timeout=30m -count=1 -tags gtk3 ./internal/core/scheduler ./internal/core/fallback ./internal/core/profilepolicy ./internal/control/registry ./internal/control/host ./internal/control/handoff ./internal/control/driver ./internal/control/launcher ./internal/control/web ./internal/nexus ./internal/nexus/store ./internal/app ./internal/conversation ./internal/core/provider/adapters/claude
node web/scripts/e2e-manager-reports.mjs
node scripts/docs-verify.mjs
git diff --check
python3 DEV/plans/usage_manager_queue.py
```

Teste Host deve ser in-process e não depende de religar serviço. Smoke por outro dispositivo da LAN só ocorre após autorização para instalar/religar o candidato; dados de usuário não entram em evidência de teste.

### Reabertura e bloqueios atuais

- **Estado em 2026-12-22T08:12Z: 26/29 aceitos.** T08–T13, T15–T18, T20–T22, T25 e T26 passaram com evidências no diff atual; T25/T26 exigem o sysroot GTK3 `/tmp/nexus-usage-builddeps-DOYPhU/sysroot` exportado no shell (`PKG_CONFIG_SYSROOT_DIR`, `PKG_CONFIG_PATH`, `CGO_CFLAGS`, `CGO_LDFLAGS`, `GOFLAGS=-tags=gtk3`). Sem esse sysroot, `lint-go`/`security`/`quality` falham ao carregar Wails com exit 2 — é ambiente, não código.
- T14 segue `EXTERNO/PARCIAL`: falta sessão descartável e prova de esgotamento natural com handoff e retomada. O plano não autoriza consumo artificial.
- T27 segue `EXTERNO/PARCIAL`: evidência de publicação válida somente para `6826c801` (`source_sha c212638e`); o candidato dirty não tem SHA publicado certificável e `node scripts/docs-verify.mjs` retorna exit 1 para as alterações visuais dirty. Não atualizar manifesto sem captura do SHA correspondente.
- Serviço LAN está parado; Host/listener, mux deny-by-default, processo passivo e boundary foram implementados e testados localmente (S1–S5; gate race 49/49). Não instalar nem iniciar serviço sem autorização.
- T29 segue `EXTERNO/NO_GO` enquanto T14 e T27 permanecerem externos. Nenhum commit/push/publicação ou mudança destrutiva faz parte desta etapa.

### Manager: correções de confiança e visão executiva

A análise UX independente anterior de Claude continua relevante e deve entrar no mesmo ciclo. Ela classificou a tela atual como inventário operacional com contadores, não como visão executiva. A auditagem de design confirmou estes defeitos no código. Não desenhar gráficos sobre valores errados; primeiro corrigir semântica e estados.

| Prioridade | Correção | Evidência/aceite |
|---|---|---|
| P0 | Não agregar janelas de provedores diferentes sob a mesma chave | Agrupamento por pessoa/equipe inclui `provider + group + kind` e dimensão de ciclo; amostra Codex e Claude com `kind` igual permanece em linhas separadas |
| P0 | Ociosidade só com cobertura da mesma conta | Cinco contas com um ciclo cada não geram alerta; só uma conta com cinco ciclos cobertos pode gerar sinal abaixo de 30%; janela semanal em 30 dias mostra cobertura insuficiente |
| P0 | Custo ausente não vira zero; custo não multiplica no CSV | Mostrar “sem evidência” quando observações da classe = 0 e USD 0 apenas quando há observação real de valor zero; tabela/agrupamento/CSV concordam e custo por conta aparece uma vez, independente do número de janelas |
| P0 | Métricas indisponíveis não apagam a evidência anterior nem reduzem risco silenciosamente | Manter último snapshot marcado stale, separar risco atual, meta interna e previsão/confiança; para 4/4 sem quota mostrar “risco não avaliável: 4 de 4” e cobertura, nunca “0 em risco” isolado |
| P0 | Falha de atualização não desmonta o editor | Falha de `listResources` ou metrics preserva dados já carregados e rascunho não salvo; mostrar aviso e horário, manter posição/linha |
| P0 | Explicar causa dos estados de conta | Separar offline, rede com erro, desautenticada, identidade divergente, stale, sem suporte, ilimitada e sem quota; nenhum deles é representado como 0%/100% sem evidência |
| P0 | Impedir GET de recursos de disparar sondagens repetidas | Em modo interno, Manager lê snapshot/cache de inventário; não iniciar CLI/provider probes por request. Testar requests repetidos sem subprocessos adicionais e manter timestamp de frescor visível |
| P0 | Exibir janela crítica e semântica de risco em desktop e mobile | Cada alerta diz provedor, janela, reset relevante, motivo e confiança. Limite do provedor, meta interna e previsão são rótulos e regras distintos; previsão baixa não entra como risco confirmado |
| P1 | Página inicial “Hoje” com fila de ação | Ordem: limite atingido, previsão média/alta, desconectada/identidade divergente, stale, renovação vencida/em 30 dias, recorrência e cadastro; todo item tem motivo, evidência, timestamp e destino. Fila vazia mostra cobertura |
| P1 | Separar Capacidade, Custos, Contas e Registro | Capacidade organiza por provedor/janela compatível; Custos separa mensalidade declarada, renovação e custo medido; moedas nunca somadas; Contas mantém edição secundária; Registro mostra alterações disponíveis |
| P1 | Detalhe, URL e navegação útil | Cada conta tem ID opaco estável e deep link; filtros/ordenação/seção sobrevivem a refresh/back. Heatmap mostra os dez ciclos recentes e explicita amostra parcial |
| P1 | Contrato da sessão Manager efêmera | Rotação/logout funcionam sem cookie persistente; payload/Content-Type coincide com o cliente da SPA; rota não usada é removida da allowlist interna |
| P1 | Custos e vínculo por assinatura | Uma seleção de destino em uma assinatura manual não altera outras. Mostrar preço inexistente diferente de zero e observações medidas por classe, com contagem |
| P2 | Histórico de equipe e identidade | Definir e documentar se troca de equipe corta histórico; mudanças exibem antes/depois/ator apenas quando o backend realmente registra. Corrigir nome e transferir atribuição são ações diferentes |
| P2 | Saúde de coleta | Mostrar se monitor está ativo, timestamp da última amostra e causa de dados antigos. Em processo Manager passivo, dados históricos continuam acessíveis com idade explícita |

**Regras de visualização:** barras e linhas de reset ficam separadas por provedor, grupo e janela; pontos de pico distinguem ciclo completo de parcial; contagens de esgotamento são mostradas como `2 de 9`, não só percentuais; matriz de cobertura mede presença e causa, sem inventar “nota de saúde”. Nada de pizza ou média universal de quotas.

**Não construir sem dados:** ranking/produtividade por pessoa, ROI/economia, tendência de gasto a partir de mensalidade, soma de moedas, recomendação automática de plano, multiempresa e ação de alteração de plano/credenciais. Uma atribuição declarada não prova quem utilizou o provedor.

Os critérios visuais permanecem sujeitos ao contrato de AGENTS.md: opt-in de descoberta no mesmo commit se a interface mudar materialmente, PT-BR/EN/ES, SCSS Modules, tokens, teclado, mobile, Axe, `featureReveal`, `tourTargets`, `featureAnnouncements` e captura no SHA candidato. A decisão do owner de acesso sem senha na LAN permanece; não se reinstala autenticação silenciosamente.

## Revisão Claude adicional e plano de resolução do Manager externo — 2026-12-22T03:46Z

Claude CLI foi chamado localmente pelo wrapper `nexus claude -p`, usando a conta disponível `claude:ia8`. A resposta completa e o prompt estão em `.omx/artifacts/claude-manager-design-review-20261222T034648Z.md`. A revisão foi estática: Claude não abriu navegador nem executou testes. Os itens abaixo foram confrontados com os arquivos atuais; “confirmado” significa confirmado por leitura do código, ainda sem teste de reprodução específico.

### Achados confirmados no código atual

- `internal/nexus/capacitymonitor/monitor.go` remove `capacity_pace_samples` com mais de 72 horas, embora `ManagerReport` aceite períodos de 7, 30 e 90 dias. As janelas históricas antigas não podem existir depois da poda.
- `internal/control/web/handlers_manager_report.go` exclui recursos não autenticados do relatório; mensalidade/renovação declaradas numa atribuição não aparecem se a identidade perde autenticação. O endpoint também só busca janelas quando há pessoa ou equipe atribuída, então o agrupamento por provedor não tem histórico das contas sem responsável.
- `web/src/features/usage/ManagerReportsPanel.tsx` chama `generated_at` de “última observação”. Esse campo é o instante de geração do relatório, não o instante de coleta da quota.
- `ManagerOverviewPanel.tsx` faz polling dos três endpoints mesmo quando a visão está oculta; `ManagerAccountsPanel.tsx` também consulta atribuições e métricas a cada minuto. `ManagerPanelApp.tsx` mantém ambas as vistas montadas. A visão executiva limita a lista de atenção a seis sem total restante nem ordem explícita por gravidade e abre Contas sem filtro.
- `ManagerOverviewUsageCard.tsx` exibe percentual usado; a lista de contas exibe restante. A visão executiva mostra `group`/`kind` diretamente, sem rótulo localizado. Renovações vencidas não entram no cartão, que apresenta no máximo cinco sem contagem de excedentes.
- O relatório executivo trata `generated_at` ausente ou falha inicial como ausência de mensalidade/renovação; tem um aviso parcial geral, mas os cartões continuam renderizando estados vazios afirmativos. Não há idade observada da amostra nem estado explícito do coletor na vista LAN passiva.
- O mux interno ainda monta `/api/v1/capacity/status`, `/api/v1/capacity/history` e `/api/v1/cost/summary`, que não são usados pela SPA Manager. `/api/v1/resources` serializa `nexus.ProviderAccount` integral, inclusive `account_scope`, `auth_source`, capacidades e projeções não necessárias ao editor. A documentação ainda chama leitura de padrão, mas `managerWriteAllowed` aceita alterações de atribuição e assinatura na rede autorizada.
- O link para `/manager` e o seletor `data-tour="manager-executive-overview"` ainda existem em `ManagerAccountsPanel`, dentro da própria aplicação Manager, e o mesmo alvo existe na visão executiva. O seletor duplicado requer correção para cumprir descoberta por instância.

### Decisão de produto e segurança

Manter o acesso sem login/senha somente dentro do CIDR privado explicitamente configurado, com Host exato, boundary antes da SPA/APIs, mux deny-by-default e processo passivo. Isso preserva a decisão do usuário. **Não aplicar como padrão a proposta de Claude de Manager somente leitura**, pois o usuário pediu que a gestão seja feita nessa página. Manter escrita apenas para atribuições e assinaturas já escopadas; deixar explícito que qualquer dispositivo no CIDR pode alterá-las e que HTTP/IP não identifica uma pessoa. Avaliar um modo somente leitura opcional como decisão separada, sem bloquear a gestão.

### Adenda de execução — itens M30–M38

Os IDs M30–M38 ampliam o escopo de UX/dados da revisão independente. Não mudam o denominador original: a matriz T01–T29 está em 26/29 (2026-12-22T08:12Z), com T25/T26 aceitas após o sysroot GTK3; permanecem externos T14 e T27. M30–M38 foram implementados e aceitos nesta árvore local com testes focados, qualidade Web e E2E Manager; isso não aceita automaticamente T18/T20–T22/T25–T29. O gate Go integral e a evidência no SHA publicado continuam bloqueados.

| ID | Prioridade | Entrega e arquivos principais | Critério de aceite verificável | Evidência local | Estado |
|---|---|---|---|---|
| M30 | P0 | Retenção/cobertura de histórico; `capacitymonitor/monitor.go`, `store/capacity_pace.go`, `store/manager_report.go` | Um ciclo de poda conserva 90 dias de amostras/ciclos sintéticos; consultas de 7/30/90 retornam conjuntos diferentes conforme a idade; UI declara primeira e última observação por dimensão. Inclui teste da poda real, não apenas inserts diretos. | `TestCapacityPaceRetentionKeepsNinetyDaysAndPrunesOlderSamples`; pacote Go completo store/nexus passou. Relatório mantém ciclo de 80 dias e a UI apresenta primeira observação. | ACEITO |
| M31 | P0 | Financeiro de contas desconectadas; `handlers_manager_report.go`, tipos/modelos e relatórios Web | A conta verificada com `Authenticated=false` conserva mensalidade/renovação, aparece como desconectada e não some dos totais; duplicatas por scope continuam uma linha. | `TestManagerReportKeepsOfflineAssignmentsAndUnassignedHistoryAcrossNinetyDays`; E2E Manager com conta offline, banco e CSV; qualidade Web 206/1.257. | ACEITO |
| M32 | P0 | Histórico sem atribuição; `handlers_manager_report.go`, testes de report/store e modelo Web | Conta verificada sem pessoa/equipe conserva suas janelas no grupo por provedor e numa dimensão explícita “sem atribuição”, sem transferir esses ciclos retroativamente a um responsável. | Mesmo teste de relatório acima verifica ciclo não atribuído a 80 dias e atribuição offline a 60 dias; suítes Go completa dos pacotes `nexus`, `store` e `control/web`. | ACEITO |
| M33 | P1 | Separação financeira por titularidade e período não atribuído; `managerReportModel.ts`, `handlers_manager_report.go`, CSV | Totais `company`, `personal` e `unknown` separados por moeda. Custo anterior ao limite da atribuição atual aparece como não atribuído histórico ou é explicitamente contado como exclusão; filtro informa que os totais estão filtrados; CSV inclui período e geração. Ledger, API, tela e CSV reconciliam sem soma entre moedas. | `TestManagerReportSeparatesCostEvidenceAndAttribution`, `TestManagerReportWithoutCostEvidenceStaysUnknown`, testes `managerReportModel` e E2E cross-check DB/relatório/CSV. | ACEITO |
| M34 | P0 | Frescor e estados de carregamento/erro; contrato `managerReport` + `ManagerOverviewPanel.tsx`, cards e `ManagerReportsPanel.tsx` | Usa `observed_at` real; geração nunca é rotulada como observação. Falha inicial ou dado indisponível mostra erro/desconhecido, não “nenhum”; exibe idade de quota/ciclo e ausência de coleta no modo passivo; mantém último snapshot com aviso stale. | Testes de contrato do handler, `ManagerReportsPanel.cost.test.tsx` (falha de refresh conserva relatório e avisa stale), suíte Web 206/1.257 e E2E. | ACEITO |
| M35 | P1 | Atualização coordenada; `ManagerPanelApp.tsx`, `ManagerOverviewPanel.tsx`, `ManagerAccountsPanel.tsx` | Uma consulta por recurso por ciclo, sem polling duplicado em aba oculta ou requisição concorrente; drafts sobrevivem a falha e troca de vista. | `managerReadRequests.test.ts`, `ManagerPanelApp.test.tsx`, testes de sincronização de contas; Web 206/1.257. Refresh executivo atualiza inventário, atribuições, métricas e relatório. | ACEITO |
| M36 | P1 | Visão executiva acionável e semântica de uso; cartões Manager e modelos | Ordena atenção por gravidade, mostra “mais N”, equipe/pessoa e atalho filtrado. Usado/restante explícitos; provedor/janela/reset e rótulos localizados. Cobertura marca ciclos incompletos; normalização não funde identidades. Mobile e rolagem por toque/teclado alcançam todo o conteúdo. | `ManagerOverviewPanel.test.tsx`, modelo de contas e E2E com 6 capturas PT-BR/EN/ES desktop/mobile; Axe sem violações e sem erro de console/rede. Inspeção manual das capturas sem overflow horizontal. | ACEITO |
| M37 | P2 | Renovações, navegação e tours; `ManagerOverviewCommitmentsCard.tsx`, `ManagerPanelApp.tsx`, anúncios/tour e locais | Renovações vencidas e próximas aparecem com estado; excedentes são contados. Vista/filtros sobrevivem à URL; link redundante removido; `data-tour` é único; CSV declara período/geração; histórico mostra proveniência sem inferir pessoa. | Testes Manager Overview, Manager history, feature announcements e tour targets dentro da suíte de 206/1.257; E2E visual PT-BR/EN/ES desktop/mobile. | ACEITO |
| M38 | P1 | Minimizar superfície e payload Manager; `routes.go`, `handlers_manager_resources.go`, tipos/API | Endpoints internos de capacidade/custo sem consumidor retornam 404. `/resources` usa DTO allowlist, sem `AuthSource`, chave composta serializada, capacidades privadas ou detalhe de erro. Teste confirma ausência; rotas removidas não serializam dados. | `TestManagerResourceDTOAllowsOnlyManagerFields`, `TestManagerInternalResourcesRouteUsesSnapshot`, `TestManagerLANManagerMuxDeniesNonManagerRoutes`; Go completo dos pacotes + race focado de `control/web`/`store`. | ACEITO |

### Ordem de resolução

### Rechecagem independente de UX/dados — 2026-12-22T05:28Z

Uma revisão independente anterior registrou oito achados estáticos no Manager. Confrontei cada um com a árvore atual, em vez de transportar os achados como se ainda fossem defeitos. Os oito estão corrigidos no código atual e há cobertura local relacionada; o gate amplo ainda precisa confirmar o snapshot integrado:

| Achado anterior | Estado no código atual | Cobertura observável |
|---|---|---|
| Agregação por pessoa/equipe juntava janelas de provedores diferentes | Resolvido: a chave de janela inclui provedor, grupo e tipo. | `managerReportModel.test.ts` — mantém provedores separados. |
| Ociosidade somava poucos ciclos de várias contas como sinal de uma conta | Resolvido: o sinal é carregado por conta e o agregado não o infere somando ciclos parciais. | `managerReportModel.test.ts` — não infere o sinal ao somar um ciclo de cada conta. |
| Classes de custo sem observações apareciam como USD zero | Resolvido: o componente verifica contagens de observações e apresenta “não observado”. | Componente `ManagerCostEvidence.tsx`; suíte Web. |
| Grupos ocultavam status e total de custo reportado | Resolvido: o grupo usa `measured_cost_status`, agrega evidência e apresenta total/contagem quando disponível. | `managerReportModel.test.ts`, `ManagerReportGroups.tsx`; suíte Web. |
| CSV repetia o custo por janela | Resolvido: custo aparece somente na primeira linha de cada conta, ou uma vez quando não há janelas. | `managerReportModel.test.ts` verifica uma ocorrência. |
| Falha de métricas apagava evidência de risco prevista | Resolvido: falha marca indisponibilidade e preserva métricas anteriores. | `ManagerAccountsPanel.sync.test.tsx` verifica falha e recuperação. |
| Falha ao atualizar recursos desmontava o painel e o rascunho | Resolvido: erro de atualização conserva contas e painel; erro após um snapshot é aviso stale. | `ManagerPanelApp.test.tsx`, `ManagerReportsPanel.cost.test.tsx` e E2E Manager. |
| Alterar equipe mantinha `assigned_at` anterior | Resolvido: `PutManagerAssignment` atualiza o limite quando `team` muda; histórico mantém as revisões. | `internal/nexus/store/manager_assignments_test.go`; pacote store Go. |

O achado adicional de contrato sobre `rotateSession()` também não se reproduz: `web/src/api.ts` envia `Content-Type: application/json`, como exige o middleware LAN. A página Manager atual não invoca rotação no seu fluxo. Nenhum desses apontamentos altera o estado de T18/T20–T22 ou substitui as evidências de 25–27.

1. M30 e M31: retenção e contas desconectadas, pois alteram a verdade de ciclos e custos.
2. M32 e M33: histórico por provedor sem atribuição e reconciliação financeira por propriedade, moeda e limite histórico.
3. M34: acrescentar `observed_at` ao contrato, corrigir estados de erro/vazio e indicar passividade/frescor antes de desenhar gráficos.
4. M35–M36: coordenar consultas e tornar a visão acionável; só então ajustar gráficos/ordenação.
5. M37–M38: acabamento de navegação/tour e endurecimento do mux/DTO, seguido dos E2Es LAN e manager.
6. Reexecutar W, `make web-verify`, Go completo serial com `-race`, lint, `make security`, E2E e validação visual local. `docs-verify` de dirty tree não aceita; T27 exige candidato publicado correspondente. T14 continua externa, sem consumir quota artificialmente. T29 reconcilia T01–T28 e M30–M38.
