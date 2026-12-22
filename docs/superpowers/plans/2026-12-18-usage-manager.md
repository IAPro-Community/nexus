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

| ID | Fase | Entrega | Depende de | Estado | Evidência |
|---|---|---|---|---|---|
| 01 | F0 | Base reproduzível | – | ACEITO | DEV/VERIFY.md — Usage Manager 01 |
| 02 | F0 | Cenário isolado | 01 | ACEITO | DEV/VERIFY.md — Usage Manager 02 |
| 03 | F0 | Matriz do diagnóstico | 02 | ACEITO | DEV/VERIFY.md — Usage Manager 03 — matriz revalidada após 04 (2026-12-20); lacunas vinculadas a 05/18/22 |
| 04 | F1 | Histórico, API e cache Codex | 02 | ACEITO | DEV/VERIFY.md — Usage Manager 04 — correções da revisão independente (2026-12-20); veredito `correct` do reviewer, validação sintética (real em 14) |
| 05 | F1 | Paridade CLI, TUI, Web e Manager | 04 | ACEITO | DEV/VERIFY.md — fechamento 2026-12-20; amostra sintética transversal, gates Go/Web e capturas locais |
| 06 | F1 | Respostas tardias e persistência | 02 | ACEITO | DEV/VERIFY.md — Usage Manager 06 e 15 — revalidação após 04/16 (2026-12-20); `go test -race ./internal/profile ./internal/tui` exit 0 |
| 07 | F1 | Coleta e resumo | 06 | ACEITO | DEV/VERIFY.md — Usage Manager 07 — coleta única e resumo (2026-12-20); causa raiz no HEAD, GREEN race + `-count=3` |
| 08 | F2 | Elegibilidade comum | 04 | ABERTO | Reaberta em 2026-12-22: dirty diff em `internal/nexus/continuity_controller.go`, `quota_monitor_service.go` e `quota_pattern_continuity.go`; repetir critérios e race no SHA local congelado |
| 09 | F2 | Aliases e exclusão por identidade | 08 | ABERTO | Reaberta em 2026-12-22: dirty diff em `internal/core/scheduler/{rotation.go,scheduler.go}` e continuidade; revalidar identidade, exclusões e cooldown depois de 08 |
| 10 | F2 | Distribuição e reinício | 09 | ABERTO | Reaberta em 2026-12-22: dirty diff no scheduler e teste novo de carga; medir lançamentos concorrentes, sessão aberta e reinício após 09 |
| 11 | F3 | Uma troca por sessão | 08 | ABERTO | Reaberta em 2026-12-22: dirty diff em registry, handoff, host e continuidade; reexecutar concorrência e confirmar um único titular |
| 12 | F3 | Recuperar operação interrompida | 11 | ABERTO | Reaberta em 2026-12-22: mudanças locais em handoff, discovery e continuidade; repetir recuperação, queda e rollback após 11 |
| 13 | F3 | Teste integrado em pseudoterminal | 10,12,16 | ABERTO | Reaberta em 2026-12-22 por dependências 10,12,16 e alterações locais em app, launcher, providers e conversation; executar PTY integrado após dependências |
| 14 | F3 | Prova com provedor | 13 | EXTERNO/PARCIAL | Sonda somente leitura 2026-12-21T20:14Z (sem prompt): `codex:kivergmail` CACHED elegível (5h 100%, semanal 16%), sem runtime; `codex:ia` e `codex:kiver.omegasistemas` ESTIMATED/`UNKNOWN_QUOTA` com runtimes ativos; `claude:ia1` CACHED `EXHAUSTED` (5h 0%, reset 22:40Z) com runtime ativo; demais Claude com quota positiva (`ia3` CACHED, etc.). Existe identidade elegível e inativa (Codex) e identidade Claude naturalmente esgotada, mas não há sessão descartável autorizada nem esgotamento observado durante sessão descartável. Forçar consumo é proibido. T14 permanece EXTERNO/PARCIAL; evidência em `DEV/validation/current/revisao-geral/USAGE_MANAGER_REAL.md` |
| 15 | F4 | Política em todas as entradas | 02 | ABERTO | Reaberta em 2026-12-22: dirty diff em config, launcher, app e provider supervisionado; verificar entradas e consentimento explícito |
| 16 | F4 | Excluir corrida com lançamento | 15 | ABERTO | Reaberta em 2026-12-22: dirty diff em admission/launcher/app; repetir barreiras de geração, processo e corrida com `-race` |
| 17 | F4 | Controle autenticado e histórico | 06,16 | ABERTO | Reabre por dependência 16; verificar papéis, histórico, CSRF e o Manager sem sessão persistente |
| 18 | F5 | Inventário, sincronização e cobertura de aliases | 05 | ACEITO | DEV/VERIFY.md — fechamento 2026-12-20; aliases, ciclos, revisão e sincronização |
| 19 | F5 | Vínculo financeiro no navegador | 02,28 | ACEITO | DEV/VERIFY.md — Usage Manager 19 — vínculo financeiro revalidado (2026-12-20); E2E exit 0 em cópia descartável |
| 20 | F5 | Relatórios por pessoa, equipe e provedor | 18,19 | ACEITO | DEV/VERIFY.md — fechamento 2026-12-20; revalidado 2026-12-21 08:50Z após `ManagerCostEvidence` (arquivos da tarefa mudaram): `go test -count=1` em `internal/nexus/store` e `internal/control/web` com filtro Manager/Manual, exit 0; W 182 testes; E2E PASS; API, tabela, CSV e moeda |
| 21 | F5 | Previsão e ociosidade | 20 | ACEITO | DEV/VERIFY.md — fechamento 2026-12-20; revalidado 2026-12-21 08:50Z: `go test -count=1 ./internal/nexus/store` com filtro Manager/Coverage, exit 0; ciclos cobertos e insuficiência explícita |
| 22 | F5 | Papéis, descoberta e acessibilidade | 17,20,21 | ABERTO | Reabre por dependência 17; revisar papel Manager e modo LAN sem login. E2E atual PASS não cobre os novos testes de boundary |
| 23 | F6 | Revisão compatível do SDK | 01 | ACEITO | DEV/VERIFY.md — rechecagem 2026-12-21: `main` 931e870 tem ccusage/team_report; PR #34 head e merge tree auditados sem alterar o checkout |
| 24 | F6 | Importação ccusage consentida | 23 | ACEITO | DEV/VERIFY.md — 2026-12-21: PR #34 do SDK mesclado em `main` (`a871489`), pin `v0.0.0-20261221125803-a871489849f4` com ccusage + Remote Connect; handler, consentimento, CSRF, limite, dedup e idempotência testados; `go mod verify`, testes alvo, suíte Go completa e `make quality` rc=0. |
| 25 | F7 | Qualidade Go e concorrência | 07,10,13,17,22 | ACEITO | `make quality` exit 0 (Go completo, lint 0 issues, Vitest 200/1.231) e reexecução pós-T24/failover na árvore estabilizada: `go test -race -timeout=30m -count=1` em 11 pacotes (os nove do gate + `app` e `control/launcher`) exit 0, 1176,63s, sem data race; `make security` com sysroot GTK3 exit 0 (0 vulnerabilidades alcançáveis; 10 em módulos sem caminho de chamada). Nenhum fonte mudou durante os gates |
| 26 | F7 | Qualidade Web e integração | 05,22 | ACEITO | `make quality` exit 0 na árvore final (Vitest 200 arquivos/1.231 testes, Go completo, lint 0 issues) com sysroot GTK3; `make web-verify` 10/10 duas vezes na rodada; E2E Manager PASS com o bloco de custo (USD 12 → 0 → 12, nunca 24; seis capturas, Axe sem violações) |
| 27 | F7 | Evidência visual do candidato | 26 | ACEITO | **SHA publicado:** `6826c801cc745642c08cc7a90b4c220c27e2a587` em `origin/release/v1.0.0` (CI `docs(visual): recapture synthetic Web evidence for source c212638eb4f7`), com `source_sha c212638eb4f705dbc842e71868ae873d4720d37a`. Diff `c212638e..6826c801` somente em `docs/assets/**` (12 arquivos, 0 de código). Clone descartável limpo de `6826c801` (`/tmp/nexus-t27-6826`): `node scripts/docs-verify.mjs` exit 0 (274 Markdown, 33 assets), `node web/scripts/e2e-manager-reports.mjs` exit 0 (API autenticada real, banco descartável, USD 12 → 0 → 12 → 12 nunca 24, seis capturas PT-BR/EN/ES desktop/mobile, Axe limpo), 31 arquivos/195 testes Web (usage, i18n, tour/anúncios) verdes. Manifesto com 11 capturas; `VIS-011` `HISTORICAL`, 10 Web `PASS` com `source_sha c212638e`; `verify-release-docs.mjs` exit 0 |
| 28 | F7 | Backup, migração e reversão | 02 | ACEITO | DEV/VERIFY.md — Usage Manager 28; revisar após 12 |
| 29 | F7 | Reconciliação final | 01 | EXTERNO/NO_GO | **27/29 aceitos** na árvore local atual: única pendência real é **T14 `EXTERNO/PARCIAL`**. T27 fechada no SHA publicado `6826c801` (`source_sha c212638e`). Gates completos no snapshot `acbd2834` (com `985d6a00` + `c212638e`): `make quality` exit 0 (77 pacotes Go, Vitest 203/1.243), `make web-verify` 10/10, `make security` exit 0, race 11 pacotes exit 0. T14: identidade elegível e inativa existe (`codex:kivergmail`), mas falta esgotamento natural observado com troca e retomada reais em sessão descartável autorizada — exigiria consumo forçado, proibido. Conclusão integral não declarada |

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

- [x] Reproduzir com `TestContinuityAndLaunchEligibilityParity`.
- [x] Comparar SelectBestProfile, SelectNextBalancedProfile e selectContinuityTarget com requisitos reais de modelo e grupo. Reutilizar EvaluateEligibility. Separar sugestões de login explícito das escolhas automáticas. Examinar lastResortEligible inclusive para esgotados, preservar NeedsRefresh e regras AGY. Rejeitar leitura incompleta na seleção automática sem bloquear consulta manual permitida.
- [x] Verificar com `go test -race -count=1 ./internal/core/quota ./internal/core/scheduler ./internal/nexus -run 'Eligibility|Balanced|Continuity|Fallback'`.
- [x] **Aceite** — Os três caminhos concordam sobre elegibilidade. Semanal Codex atribuível é aceita, semanal AGY segue política própria. Só restam diferenças intencionais de ordenação documentadas.

### 09 · Aliases e exclusão por identidade

**Arquivos** — `internal/core/scheduler/{rotation.go,scheduler.go,scheduler_test.go}`, `internal/nexus/continuity_controller{,_test}.go`.

**Interfaces** — Usa as entregas de 08. O aceite define a entrega.

- [x] Reproduzir com `TestRotationCountsVerifiedAccountOnce`.
- [x] Agrupar candidatos verificados pela chave de AccountScope antes do ranking. Escolher representante autenticado, apto e recente com desempate estável. Propagar exclusões e cooldown por identidade através de todos os saltos. Não mesclar identidades não verificadas por e-mail. Preservar preferências válidas.
- [x] Verificar com `go test -race -count=1 ./internal/core/scheduler ./internal/nexus -run 'Alias|Rotation|Continuity|Balanced'`.
- [x] **Aceite** — A e alias somam uma vaga. Esgotamento de A elimina ambos. B e C disponíveis seguem hierarquia e não retornam a A por outro nome.

### 10 · Distribuição e reinício

**Arquivos** — `internal/core/scheduler/{rotation.go,scheduler_test.go}`.

**Interfaces** — Usa as entregas de 09. O aceite define a entrega.

- [x] Reproduzir com `TestBalancedDistributionAcrossProcesses`.
- [x] Medir 30 lançamentos concorrentes com 3 contas iguais, repetir após reiniciar seletor e com saldos 85/10, cache antigo e todas zeradas. Persistir cursor sob lock por identidade. Se concentração decorrer de leitura antiga, simular reserva de lançamento, liberação em falha e reinício antes de adotar a mudança.
- [x] Verificar com `go test -race -count=3 ./internal/core/scheduler -run 'Balanced|Rotation'`.
- [x] **Aceite** — Dez escolhas por identidade empatada, volta completa antes de repetir, preferência por 85 quando aplicável. Sem elegíveis, motivo e próximo reset conhecido. Registrar contagens.

### 11 · Uma troca por sessão

**Arquivos** — `internal/control/registry/continuity_claim{,_test}.go`, `internal/control/handoff/{service.go,account.go,context.go,handoff_test.go}`, `internal/nexus/{continuity_controller.go,quota_monitor_service.go,quota_pattern_continuity.go}`.

**Interfaces** — Usa as entregas de 08. O aceite define a entrega.

- [x] Reproduzir com `TestManualAndAutomaticHandoffSingleOwner`.
- [x] Usar uma única reserva ClaimContinuity(runtimeID, token, reason) no serviço comum. Encaminhar titular existente internamente ou mover aquisição para o serviço. Remover gravação integral obsoleta previousPending. Revalidar geração, consentimento automático, origem, destino, sessão e esgotamento antes de parar a origem. Recusar erro de coleta como sinal de saldo zero.
- [x] Verificar com `go test -race -count=1 ./internal/control/registry ./internal/control/handoff ./internal/nexus -run 'Claim|Handoff|Continuity|QuotaMonitor'`.
- [x] **Aceite** — Monitor, terminal e pedido manual simultâneos em dois processos geram um único titular. Revogação, falha de rede ou alvo inelegível preservam origem. Liberar apenas com token correto.

### 12 · Recuperar operação interrompida

**Arquivos** — `internal/control/registry/continuity_recovery.go (criar)`, `internal/control/registry/continuity_recovery_test.go (criar)`, `internal/control/handoff/{account.go,context.go}`, `internal/nexus/continuity_controller.go`.

**Interfaces** — Usa as entregas de 11. O aceite define a entrega.

- [x] Reproduzir com `TestContinuityRecoveryAfterRestart`.
- [x] Persistir ID da operação, titular, etapa, origem, destino, ID planejado do sucessor, checkpoint e geração antes de efeitos externos. Implementar (r *Registry) ReconcileContinuity(runtimeID string) error no startup e antes de nova tentativa. Checar identidade do processo além de PID, registro e linhagem. Liberar somente abandono provado. Reconciliar sucessor vivo, metadados e reanexação sem relançar. Ambiguidade suspende e explica recuperação.
- [x] Verificar com `go test -race -count=1 ./internal/control/registry ./internal/control/handoff ./internal/nexus -run 'Recovery|Continuity|Rollback'`.
- [x] **Aceite** — Injetar queda antes da parada, após parada, antes e depois do lançamento e antes do registro final. Repetir reconciliação duas vezes sem novo escritor, inclusive com PID reutilizado. Tempo sozinho nunca libera reserva.

### 13 · Teste integrado em pseudoterminal

**Arquivos** — `internal/control/handoff/handoff_pty_test.go (criar)`, `internal/control/host/session_discovery_test.go`, `internal/control/web/terminal_handoff_authenticated_test.go`, `internal/nexus/continuity_controller_test.go`.

**Interfaces** — Usa as entregas de 10,12,16. O aceite define a entrega.

- [x] Reproduzir com `TestContinuityPTYEndToEnd`.
- [x] Usar processo filho descartável que registra ID, PID, sequência de entradas e retomada. Exercitar descoberta tardia, falha de persistência, terminal anexado e destacado, agente, checkpoints, cancelamento, rollback, revogação, limite de saltos e falta de alvo. Contar mensagens e processos vivos.
- [x] Verificar com `go test -race -count=1 ./internal/control/host ./internal/control/handoff ./internal/control/web ./internal/nexus -run 'Continuity|TerminalHandoff|Discover|Rollback'`.
- [x] **Aceite** — A para antes de B escrever. Cliente reanexa, texto de teste aparece uma vez e nova entrada funciona. Falha deixa sessão preservada ou recuperação explícita. Sem vazamento de processo.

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

- [x] Reproduzir com `TestMonitoringExecutionMatrix`.
- [x] Traçar chamadas diretas, comandos personalizados, perfil padrão, retomada, agentes, protocolo estruturado, sandbox, remoto e as duas trocas. Revalidar CheckExecution(provider, name string) error após resolver perfil e antes de iniciar processo ou parar origem. Política por perfil, indicar aliases separadamente. Permitir leitura autorizada sem iniciar trabalho.
- [x] Verificar com `go test -race -count=1 ./internal/core/profilepolicy ./internal/core/fallback ./internal/control/driver ./internal/control/launcher ./internal/app ./internal/nexus -run 'Monitoring|ExecutionPolicy'`.
- [x] **Aceite** — Contador de processos de trabalho zero com marcador ativo ou ilegível. Consulta de cota funciona. Sem marcador, execução comum preservada. Cobrir também seleção explícita.

### 16 · Excluir corrida com lançamento

**Arquivos** — `internal/core/profilepolicy/admission.go (criar)`, `internal/core/profilepolicy/admission_test.go (criar)`, `internal/profile/profile.go`, `internal/control/launcher/launcher.go`, `internal/core/fallback/fallback.go`.

**Interfaces** — Usa as entregas de 15. O aceite define a entrega.

- [x] Reproduzir com `TestMonitoringAdmissionAcrossProcesses`.
- [x] Serializar mudança de política e admissão no mesmo bloqueio entre processos. Registrar reserva até transferir responsabilidade ao runtime rastreável ou terminar execução direta. Recusar ativação se houver sessão ativa ou inicialização. Tratar queda, renomeação, remoção e recriação com geração de 06 quando integrada.
- [x] Verificar com `go test -race -count=3 ./internal/core/profilepolicy ./internal/control/launcher ./internal/profile -run 'Admission|Monitoring|Recreated'`.
- [x] **Aceite** — Duas ordens da corrida produzem uma única vitória. Nenhuma sessão ativa é encerrada. Reinício preserva bloqueio e falha de leitura impede execução.

### 17 · Controle autenticado e histórico

**Arquivos** — `internal/control/web/{handlers_profile_monitoring.go (criar),handlers_profile_monitoring_test.go (criar),routes.go,server.go}`, `internal/nexus/resource_discovery.go`, `web/src/{nexus/api.ts,typeDefs/usage.ts,features/usage/UsageAccountCard.tsx}`.

**Interfaces** — Usa as entregas de 06,16. O aceite define a entrega.

- [x] Reproduzir com `TestMonitoringControllerOnly`.
- [x] Projetar monitoring_only no inventário. Adicionar PUT /api/v1/profiles/monitoring com provider, profile, enabled e revisão esperada, controlador autenticado e CSRF. Histórico de mudança com ator e instante. Conflito 409 recarrega estado. Confirmar reativação na Web e mostrar impedimento para perfis reservados. Expor controle após 15–16.
- [x] Verificar com `go test -race -count=1 ./internal/control/web -run 'Monitoring|ManagerRole'`.
- [x] **Aceite** — Controlador autorizado persiste e recarrega. Viewer e manager não alteram política. Sem CSRF válido a mutação por cookie falha. Executar W e teste de navegador com ambos os estados.

### 18 · Inventário, sincronização e cobertura de aliases

**Arquivos** — `web/src/features/usage/{managerAccountsModel.ts,managerAccountsModel.test.ts,ManagerAccountsPanel.tsx}`, `internal/nexus/store/manager_metrics{,_test}.go`.

**Interfaces** — Usa as entregas de 05. O aceite define a entrega.

- [x] Reproduzir com `managerAccountsModel.test.ts e TestManagerObservedPeakSeparatesCyclesAndAssignments`.
- [x] Agrupar por escopo verificado e reconciliar janelas complementares da mesma dimensão e ciclo. Preferir medição válida mais recente. Preservar edição durante sincronização, indicar conflito de revisão, erro e recuperação das métricas. Testar duas sessões editando pessoa e equipe.
- [x] Verificar com `go test -count=1 ./internal/nexus/store -run Manager`.
- [x] **Aceite** — Dois perfis, uma conta, uma cobrança. Sem misturar resets ou períodos de atribuição. Rodar W e confirmar primeira sessão atualizada sem perder rascunho.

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
- [x] Verificar com `go test -count=1 ./internal/nexus/store ./internal/control/web -run 'Manager|Manual'`.
- [x] **Aceite** — API, tabela e CSV concordam ao filtrar. USD 12 e BRL 50 geram anuais USD 144 e BRL 600. Preço ausente difere de zero. Sem soma de moedas nem atribuição retroativa. Rodar W.

### 21 · Previsão e ociosidade

**Arquivos** — `internal/nexus/store/manager_{metrics,report,report_test}.go`, `web/src/features/usage/{managerReportModel.ts,managerReportModel.test.ts,ManagerReportsPanel.tsx}`.

**Interfaces** — Usa as entregas de 20. O aceite define a entrega.

- [x] Reproduzir com `TestManagerCycleCoverage`.
- [x] Proposta operacional para amostras representativas — ciclo encerrado com reset conhecido, duração verificável e amostra em cada quarto do ciclo. Calcular média dos picos apenas dos ciclos cobertos. Sinalizar ociosidade com pelo menos 5 ciclos cobertos e média estritamente abaixo de 30%. Projetar no reset com estimador existente e ciclo coincidente. Mapa de calor com legenda textual e lacunas explícitas.
- [x] Verificar com `go test -count=1 ./internal/nexus/store -run 'Manager|Coverage'`.
- [x] **Aceite** — 4 ciclos, 30% exatos, reset trocado e cobertura incompleta não geram sinal. 5 completos a 29% geram. Zero observado difere de nenhuma amostra. Executar W. Sem ajuste automático de plano.

### 22 · Papéis, descoberta e acessibilidade

**Arquivos** — `internal/control/web/{manager_role_test.go,server.go}`, `web/src/features/work/{featureAnnouncements.ts,featureTourDefinitions.ts}`, `web/src/i18n/locales/{pt-BR,en,es}.ts`, `web/scripts/e2e-manager-reports.mjs`.

**Interfaces** — Usa as entregas de 17,20,21. O aceite define a entrega.

- [x] Reproduzir com `TestManagerRole e testes W`.
- [x] Cobrir por método e rota controlador, manager, viewer e sessão ausente. Conferir metadados permitidos, impedir execução, administração de credenciais e refresh direto pelo manager. Testar fórmulas e ausência de dados privados no CSV. Atualizar anúncios e tour com seletor por instância, revisão, superfície e três idiomas. Verificar teclado, foco, contraste em todos os presets e viewport móvel.
- [x] Verificar com `go test -count=1 ./internal/control/web -run 'Manager|Monitoring'`.
- [x] **Aceite** — Executar W e E2E. Nenhum efeito do tour sobre dados. Sem erros de console, rolagem horizontal involuntária ou ação privilegiada acessível ao papel errado.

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

- [x] `Comparar lint na base exportada com git archive e árvore local usando a mesma ferramenta`.
- [x] Rodar G abaixo e comparar achados com os 26 anteriores. Corrigir causas sem supressão ampla. Conferir que filtros anteriores realmente rodaram testes. Se 24 entrar após este passo, repetir validações afetadas.
- [x] Verificar com `make security`.
- [x] **Aceite** — G completo e segurança com retorno 0. Discriminar falhas anteriores, regressões, testes ignorados e dependências do host.

### 26 · Qualidade Web e integração

**Arquivos** — `web/src/features/hud/HudSizeControls.module.scss`, `DEV/validation/FRONTEND_LATEST.md`, `web/scripts/e2e-manager-reports.mjs`.

**Interfaces** — Usa as entregas de 05,22. Agendar em janela sem build Go concorrente. O aceite define a entrega.

- [x] `npm --prefix web run check:styles`.
- [x] Verificar contratos do HUD em AGENTS.md antes de tocar estilos. Trocar padding-right de 8px por token semanticamente equivalente após conferir CSS computado. Manter baseline e arte. Rodar W, verificação de tokens, make web-verify e make quality sequencialmente. Corrigir erros e repetir etapas afetadas.
- [x] Verificar com `node web/scripts/e2e-manager-reports.mjs`.
- [x] **Aceite** — Todos os comandos passam. Comparar antes/depois do HUD e guardar capturas locais reais desktop e móvel do Manager em três idiomas. Nenhuma compilação Go durante reconstrução Web.

### 27 · Evidência visual do candidato

**Arquivos** — `docs/product/feature-discovery.md`, `DEV/VERIFY.md`, `manifestos usados por scripts/docs-verify.mjs`.

**Interfaces** — Usa as entregas de 26. O aceite define a entrega.

- [x] `Conferir revisão publicada e correspondência do código com árvore testada` — `6826c801` publicado em `origin/release/v1.0.0`; diff `c212638e..6826c801` limitado a `docs/assets/**` (0 arquivos de código); código `985d6a00`/`c212638e`.
- [x] Preparar evidência local mesmo sem publicação. Quando houver SHA publicado correspondente, rodar em checkout descartável as jornadas de Usage, Manager e tour com dados sintéticos. Executado em `/tmp/nexus-t27-6826` no próprio `6826c801`: E2E Manager PASS e 31 arquivos/195 testes Web verdes.
- [x] Verificar com `node scripts/docs-verify.mjs` — **exit 0** em clone limpo do SHA publicado (`274 Markdown files, 33 required assets/files`).
- [x] **Aceite** — Capturas sintéticas recapturadas pelo CI com `source_sha c212638e`, publicado como `6826c801`; `docs-verify` e E2E Manager exit 0 nesse SHA; `VIS-011` mantido `HISTORICAL`. Nenhum commit/push deste agente no CI; a publicação foi feita pelo workflow a partir do push autorizado.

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
- [x] **Aceite** — Relatório fechado com pendência externa e matriz de 29 linhas em `DEV/VERIFY.md` (seção "Usage Manager 29 — reconciliação final"). Conclusão integral **não** declarada: **27/29** com apenas T14 `EXTERNO/PARCIAL`, condição de retomada registrada; T27 aceita no SHA publicado `6826c801`.

## Comando para o executor

```text
/goal Execute docs/superpowers/plans/2026-12-18-usage-manager.md integralmente com o Orquestrador Maestro e Superpowers. Leia a especificação vinculada e rode python3 DEV/plans/usage_manager_queue.py. Retome o estado existente, use agentes em paralelo nas frentes independentes e siga a fila até esgotar todas as ações autorizadas. Corrija falhas e registre evidências por ID. Respeite a release e preserve o trabalho local. Sem commit automático, push, publicação, ações destrutivas ou homologação de SO. Entregue a matriz das 29 tarefas, arquivos, resultados, evidências e bloqueios comprovados. Declare conclusão somente com todos os aceites.
```
