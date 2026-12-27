## IAPro Design — integração em branches locais (2026-12-27)

Commits de adoção em 11 repositórios. Calango integrado por fast-forward na develop. SDK na branch ativa do launcher e Nexus em release/v1.0.0. [Tabela de branches, commits e evidências](../validation/iapro-design/README.md).

## IAPro Design — entrega local concluída (2026-12-27)

Muse retirado deste escopo a pedido do maestro. Calango entregue na branch local fix/175-iapro-design-adoption e site do Maestro na main local em worktree isolada. Contratos e patches conferidos. [Resultados, verificações e caminhos](../validation/iapro-design/README.md).

## IAPro Design — evidência de reprodução (2026-12-27)

Nexus com 24 capturas, build, lint e 1.792 testes Vitest aprovados. O verificador de superfícies reproduziu 60 capturas. Corrigida a sobreposição do controle de áudio no título do site institucional do Maestro. O download do Muse ainda depende de resolução DNS. [Relatórios e reprodução](../validation/iapro-design/README.md).

## IAPro Design — verificação das bases remotas (2026-12-27)

Propostas de Calango e do site do Maestro aplicadas em worktrees isoladas baseadas nas revisões remotas atuais. Build, E2E, capturas, patches completos e bloqueios em [adoção IAPro Design](../validation/iapro-design/README.md). O Muse Code continua sem binário executável após expirar a consulta DNS do domínio de download.

## IAPro Design (2026-12-27)

Claude Code e Antigravity abriram a Skill e o DESIGN.md. Radar passou no E2E completo. Calango Electron passou com três larguras em cópia isolada. Muse Code segue dependente de acesso ao domínio de download. [Evidências e estado](../validation/iapro-design/README.md).

## Adoção IAPro Design (2026-12-26)

IAPro Design em adoção local. Hub e visão geral passaram no E2E de design. Ativação de todos os clientes e aplicação definitiva dos overlays permanecem pendentes. Evidência em [adoção](../validation/iapro-design/README.md).

- **Atualização 2026-12-26T04:33Z (rodada 4 concluída localmente):** terminal mobile completo com os **8 harnesses explícitos** (`codex`, `claude`, `agy`, `gemini`, `opencode`, `cursor`, `zcode`, `shell`; 91 comandos, 47 atalhos via `mobile.harnessDesc.*`), `POST /api/v1/runtimes/{id}/attachments` + botão de anexo 44×44 px, `TerminalReadCopySheet` (scroll/cópia simultâneos até 500 linhas + fix fullscreen `06-responsive-core.css`), `TerminalCommandSheet` (`Inserir`/`Enviar`, `Skills`/`@Arquivos`), `TerminalKeyRow` rolável (`Navegação`/`Símbolos`/`Harness`), `usePhoneTerminalMission.ts`, `mobile-terminal` rev `10` e fixes finais em `PhoneTerminal.module.scss:235-238` e `e2e-mobile-flow.mjs:1051-1066`. PASS: `TestRuntimeAttachmentUpload` (`-race` **8/8**), `golangci-lint` (`0 issues`), Prettier, `lint:styles`, `check:styles` (**6/6**), `tsc --noEmit`, `eslint`, Vitest focado, build (`dist/` **7826.2/8000.0 KB**, `bundle.css` **439.6/500.0 KB**, `bundle.js` **185.5/220.0 KB**), `test:e2e:mobile-flow` (**23/23, 137s**), `test:e2e:pwa-lifecycle` (**7/7**) e ambos subagentes (**zero defeitos concretos**). Gates externos pendentes (`NO-GO` para release/piloto público). Sem commit/push/deploy/install.
- **Atualização 2026-12-26T03:45Z (rodada 3):** adicionados `acquire(): boolean` + timeout `5 s`, `readTerminalCopyText` + botão `Copiar texto do terminal` no header (PT-BR/EN/ES, `mobile-terminal` rev `9`, `tour` + `discovery.mobileTerminalBody`), `null-arrays` em `ChatTeamProposalCard.tsx:58`, `latest :=` em `handlers_git_verification.go:173`, 2 links históricos mortos removidos e asserções extras em `e2e-mobile-flow.mjs`. PASS: Vitest focado **88/88**, Node **24/24**, `check:styles` **6/6**, `lint:styles`, Prettier focado, `make version-check`, `make security GO_TAGS=gtk3`, `git diff --check`. Revisões: `Frontend PWA & Docs Verifier` (zero defeitos funcionais; P3 corrigido) e Nexus Claude ([artefato](../../.omx/artifacts/claude-goal-round3-final-20261226T033741Z.md): **`Veredito: OK`**). Reexecução de `web build`, E2Es e `docs-verify` aguarda término da refatoração concorrente em `web/src/features/work/` (`FlowEditor.module.scss`/`FlowPipeline.test.tsx`).
- **Atualização 2026-12-26T03:22Z (rodada 2 `/goal` concluída localmente):** implementadas e confirmadas `U4` (ícone `maskable` 512×512 + `usePwaInstall` singleton / `InstallAppInvite`), `R4` (`ProjectGitDiffVerification` com `GlobalVerifications`, árvore limpa/HEAD, `missing` sem SHA e deduplicação por escopo `pkg:<idx>:<id>:` / `global:`), `R1` (`agent-terminal-follow-e2e` no CI), endurecimento de concorrência/nil (`broker.go`, `promotion.go`) e melhorias P0/P1 de terminal mobile (`^C` 1-tap no editor, `retryNow`, `acquiring`, `jump-bottom`, `clearDraft`, `TAP_DEADZONE_PX`, guarda `matchesActive` + `isTerminalMissionPending(draftKey)`). PASS: `golangci-lint` `0 issues`, `make security GO_TAGS=gtk3`, `-race` 3 pacotes + `TestProjectGitDiffVerification` **12/12**, Web `267/267` (`1.668` testes), Node `27/27`, build (`dist/` `7823.9/8000.0 KB`, `bundle.css` `449.4/500.0 KB`), E2Es seriais (`7/7`, `7/7`, `22/22`) e `git diff --check`. Confirmação tripla unânime: 2 subagentes (**zero defeitos concretos**) + Nexus Claude ([artefato](../../.omx/artifacts/claude-goal-round2-final-20261226T032218Z.md): **`Veredito: OK`**). Gates externos permanecem pendentes (`NO-GO` para release/piloto público). Sem commit/push/deploy/install.
- **Atualização 2026-12-26T02:14Z (`/goal` concluído localmente):** as 7 lacunas locais restantes + 9 correções da auditoria tripla/virada UTC foram aplicadas e validadas (`make quality GO_TAGS=gtk3` com 258/1.597 Vitest, `make security GO_TAGS=gtk3`, build isolado `/tmp/nexus-terminal-final-audit`, `-race` nos 5 pacotes sem races, `make web-verify` 10/10, 27/27 Node tests, E2Es seriais 7/7 + 7/7 + 22/22 com 3 Axe, `docs-verify --defer-visual-provenance` e `git diff --check`). Confirmação final tripla unânime: 2 subagentes somente leitura (**zero defeitos concretos restantes**) e Nexus Claude ([artefato](../../.omx/artifacts/claude-goal-final-confirm-20261226T020433Z.md): **`nenhum achado concreto restante no escopo revisado`**). Gates externos pendentes: iOS/Android físicos, APNs/FCM/STT reais, leitor de tela, piloto e proveniência visual exact-SHA. Sem commit/push/deploy/install.
- **Atualização 2026-12-25T21:47Z:** retomada pós-Codex concluída em `release/v1.0.0` @ `dbd4a028` (dirty tree preservada, sem commit/push/deploy/install). Fechados os achados de `185452Z` e dos rechecks `210941Z`/`213302Z` (observer `CmdInput`, compatibilidade de host/replay idempotente em `RespondToAttention`, retenção/TTL/rotação/`bootID` de desfechos de Mission no broker, dedup no cliente por `admission_id`, `tour.*` PT-BR/EN/ES). `make quality GO_TAGS=gtk3` (253/1.573 Vitest), `make security`, build `/tmp`, `-race` 5 pacotes, `make web-verify` 10/10, 3 E2Es seriais, `docs-verify --defer-visual-provenance` e `git diff --check` PASS. [Recheck 3](../../.omx/artifacts/claude-terminal-final-recheck3-20261225T214720Z.md): **nenhum achado concreto restante no escopo revisado**. Detalhes em [FINAL_REVIEW](../validation/FINAL_REVIEW_2026-12-25.md) e [VERIFY](../VERIFY.md).
- **Atualização 2026-12-25T17:49Z:** revisão pós-correção do Nexus Claude: seis achados acionáveis corrigidos, contratos de ACK esclarecidos, retenção de recibos adiada por risco de replay. `make quality`, security, build, race focado e os três E2Es passaram; detalhes e limites em [FINAL_REVIEW](../validation/FINAL_REVIEW_2026-12-25.md) e [VERIFY](../VERIFY.md).
- **Status atual:** implementação local validada na worktree suja `release/v1.0.0` @ `dbd4a028`; nenhum commit/push/merge/deploy. Homologação visual exact-SHA, aparelhos/providers reais e validação de produto com usuários continuam pendentes.

- **Atualização 2026-12-25T15:18Z:** IDs do composer móvel agora têm namespace UUID por instância de conexão; recibos `pending` e falha ao persistir ACK após possível escrita ficam ambíguos, sem `input_rejected`. Cobertura inclui recreação da conexão, claim pendente/conflitante e trigger SQLite no ACK.
- `make web-verify` 10/10 / 247 arquivos / 1.547 Vitest, E2E terminal, PWA 7/7 e mobile 14 fluxos, Go `store` + `control/web` sem cache e race direcionado, lint/security e docs deferred passaram. Hash SHA-256 pode ser dictionary-tested se o banco for copiado; não chamar de anonimização.

## Escopo ativo — entrega e recuperação segura do prompt inicial (2026-12-25T15:09Z)

- **Status:** implementação local automatizável concluída na worktree `release/v1.0.0` @ `dbd4a028`; não foi commitada, enviada ou publicada. Preservar todo o estado dirty existente.
- **Aceites verificados:** sem replay automático após rejeição, desconexão ou timeout; reentrada explícita funciona; ID de input é reservado duravelmente e payload divergente não pode reutilizá-lo; o teste de atualização PWA exige o chunk no CacheStorage.
- **Validação:** Web `10/10`, 247 arquivos/1.546 testes; E2E terminal e PWA; `make test-go`; Go race direcionado; `make lint-go`; `make security` — PASS. Evidência detalhada em [FINAL_REVIEW](../validation/FINAL_REVIEW_2026-12-25.md).
- **Bloqueios externos:** proveniência visual para o SHA candidato, homologação iOS/Android, leitores de tela, VAPID/Connect/STT reais e pesquisa com usuários. Status técnico local CONDITIONAL GO; release/piloto NO-GO até gates externos.

## Escopo ativo — execução PWA e desenvolvimento mobile (2026-12-24)

- **Atualização 2026-12-25T00:28Z:** correções de entrada e rascunho validadas. `quality` 237/1.431, PWA lifecycle 7/7, mobile E2E 14 fluxos, `web-verify` 10/10 e Go direcionado passaram.
- **Status:** implementação local automatizável concluída; branch `release/v1.0.0` @ `35f41b6c`, worktree dirty preservada, sem commit/push. Resultados completos em [IMPLEMENTATION](../validation/pwa-review/IMPLEMENTATION.md).
- **Entregue:** versão/cache PWA; distinção de rede/sessão; reconciliação de push; entrega terminal com estado não confirmado; pedido idempotente; drafts por arquivo/agent; melhoria de diff, pergunta, atalhos e composer.
- **Gates:** Web quality 237 arquivos/1.431 testes PASS; mobile E2E 14 fluxos PASS; PWA E2E 7 cenários PASS; Go focado, lint e `govulncheck` PASS; `make web-verify` 10/10 PASS. O gate global e a certificação visual por `docs-verify` não estão aprovados.
- **Pendente:** aparelho iOS/Android, microfone/STT real, push VAPID, auditoria Connect, SHA de release, leitor de tela, piloto e métricas de uso. `VOICE_ACTIONS` permanece default OFF.
- **Artefatos:** [execução](../validation/pwa-review/IMPLEMENTATION.md), [parecer](../validation/pwa-review/README.md), [plano](../validation/pwa-review/EXECUTION_PLAN.md), [decisão](../DECISIONS/ADR-20261224-PWA-MOBILE-DELIVERY.md).

## Extras da revisão móvel — 2026-12-24

- Pedido de ajuste no diff deve manter contexto do arquivo e do agente, com aprovação explícita do envio. Agente ausente exige escolha manual de destino. Pasta de trabalho desconhecida deve impedir a abertura do diff da pasta principal por padrão. A validação em aparelho físico permanece pendente.

## 2026-12-24 — Terminal móvel

- Manter digitação direta e editor opcional. Exibir Tab, Ctrl e Esc sem rolagem lateral em 320 px. Disponibilizar as setas, Shift+Tab, Enter e Ctrl+C sob demanda. Sugestões e ditado passam pelo rascunho.
- Aceite local observado em Chromium e Bash. Voz simulada. Homologação da publicação depende de validação física e evidências do SHA aprovado. [Detalhes](../validation/mobile-terminal/README.md).

## Retomada — Usage Manager e segurança do Manager LAN (2026-12-22T07:32Z)

- **Escopo:** `docs/superpowers/plans/2026-12-18-usage-manager.md` em `release/v1.0.0`; local/remoto `9d7d0ec5365620af9c2bbe4420347e49ab52c518`, sem commit/push. Preservar dirty worktree.
- **Estado (2026-12-22T08:12Z):** 26/29 aceites. T25 e T26 aceitas com o sysroot GTK3 exportado: lint 0 issues base×local, `make security GO_TAGS=gtk3` exit 0, `make test-go GO_TAGS=gtk3` exit 0 (78 pacotes/3343 PASS), race 9 pacotes 0 DATA RACE, `make quality GO_TAGS=gtk3` exit 0, `make web-verify` 10/10 (206/1258), E2E HUD e Manager PASS. T14 EXTERNO/PARCIAL, T27 depende de SHA visual candidato publicado, T29 NO_GO.
- **Manager LAN:** sem senha, com bootstrap efêmero e restrição CIDR; serviço local inativo. As rotas de mutação mantêm CSRF e papéis restritos.
- **Gates:** T17 Go race 7 PASS + W 34/208 + E2E navegador; T20 Go 74/74 + W 34/208 + E2E autenticado; T21 Go 15/15 + Web 3/23; T22 Go race 49/49 + W 34/209 + contraste 32/32 + E2E Axe/overflow PASS; T25/T26 gates completos com sysroot GTK3 (lint 0, security 0, test-go exit 0, race 0 DATA RACE, quality exit 0, web-verify 10/10, E2E Manager/HUD PASS). `git diff --check` PASS.
- **Limites:** corrida Go integral terminou sem saída completa; `make quality`, `lint-go` e `security` não carregam Wails pela falta de GTK/WebKit/GLib/gio-unix/libsoup. `go vet` e `govulncheck` nos nove pacotes focados passaram, mas não substituem gates `./...`. `docs-verify` exit 1 enquanto arquivos visuais locais não tiverem SHA publicado correspondente. `verify-release-docs` e `git diff --check` passaram. Sem instalar dependências nativas. Próxima ação: prover toolchain compatível, reexecutar gates integrais e obter SHA exato aprovado para T27. Sem publicar ou homologar SO.

## 2026-11-30 — NEXT_STEPS operacional: Calango PR #235 e Nexus CLI

- **Escopo:** verificar o estado/merge do PR #235; compilar e instalar o CLI Nexus; atualizar quota AGY e validar os caminhos AGY balanced e Claude explícito sem enviar prompts.
- **Aceitação:** registrar estado real do PR, SHA/hash do binário, PATH, resumo sanitizado da quota e resultado de cada ensaio.
- **Resultado atualizado:** PR já merged; build, instalação, PATH, refresh, startup de Gemini balanceado (sem prompt) e Claude explícito passaram. `go test ./...` **FAIL** em `TestQuotaMonitorServiceSkipsUnsupportedProviders`, por perfil Cursor host já existente apesar do HOME temporário. Não alterar perfil real.
- Evidência: [NEXT_STEPS_20261130](../validation/current/NEXT_STEPS_20261130.md). Próximo passo é corrigir isolamento do teste e repetir a suíte.

## 2026-11-25 — Roteamento entre provedores somente com instrução explícita

- **Contrato ativo:** mencionar `Cursor` ou outro provedor no texto, ou aproximar seu nome de um verbo genérico, não autoriza delegação. Exigir uma construção clara ligada ao provedor (`use Cursor to review`, `delegate ... to Cursor`). Declarações de escolha pessoal como `I want to use Cursor` permanecem na sessão atual; pedidos dirigidos ao agente como `I want you to use Cursor` continuam válidos.
- **Escopo:** ajustar o reconhecimento compartilhado usado por Flow, single-turn e promoção; preservar registro de perfis, provedor atual e seletores de execução. Sem instalação, commit ou publicação.

## 2026-11-26 — Controle de quotas (tiering + `:balanced` paralelo), catálogo único e histórico cross-account

- **Contratos ativos:** `QuotaProjection` (`internal/core/quota/view.go`), `sdkrouting.RankAndSelect` (`internal/core/scheduler/rotation.go`), `RefreshUsageBatch` (`internal/profile/usage.go`), `provider.DefaultRegistry()` + `spec.Register`/`Extend` (`internal/core/provider/`), `profile.List()` estritamente somente leitura (`internal/profile/profile.go`), e `historysync.SyncProviderHistory` (`internal/core/historysync/history_sync.go`).
- **Invariantes:** cotas auxiliares (`claude_gpt` no AGY) nunca superam cotas primárias (`gemini`); credenciais permanecem estritamente isoladas por perfil (`CredentialPaths` guard); `profile.List()` não ressuscita diretórios sem `profile.json` ou nomes inválidos; release segue **NO_GO** (sem commit/push/instalação).

## 2026-11-25 — Histórico de sessões compartilhado por harness

- Implementado localmente: descobrir sessões por provedor em homes locais; ler `conversation_summaries.db` do AGY e `meta.json` do Cursor CLI; integrar Cursor nos seletores universais; preservar perfil ao selecionar resume; resolver `--continue` para o ID mais recente do mesmo harness, aplicando o perfil quando informado.
- Limites: browsing de histórico somente leitura; Codex mantém atribuição de conta e cópia de rollout existente; autenticação e artefatos de perfis permanecem isolados.
- Verificação: `make quality` e build isolado passaram. Retomada nativa real validada em `kiveromegasistemas` e `kivervinicius-gmail`: ambos abriram a mesma conversa no workspace `/projetos/nexus`; o segundo CLI avisou que ela já estava aberta em outra instância. Nenhuma mensagem foi enviada.
- Instalação local: CLI 1.0.1 @ `9afd68d2` atualizado atomicamente nos dois diretórios `nexus` usados pelo PATH. Backups em `/home/desenvolvedor/.local/share/nexus-install-backups/20261126/session-continuity/`. Desktop/HUD/Web não foram instalados nem reiniciados.
- Limite: não usar o mesmo ID simultaneamente em dois processos AGY; o CLI nativo mostrou aviso de sessão já aberta. Sem commit/push ou homologação/publicação.

## 2026-11-25 — Nex 2.0 (default true) + IAPro-SDK main + Higiene de Release (`NO_GO`)

- **Base atual em `release/v1.0.0`:** inclui fix do CI `Browser E2E` (`3c85e7af`), Nex 2.0 P0–P5 com `NEX_V2` default `true` (`NexV2Enabled()`, rollback imediato via `NEXUS_FEATURE_NEX_V2=false`), pin da `main` do `IAPro-SDK` (`8e5bf0f9`), correções/testes `#229`, `#230` e `#231`, e worktrees/branches/stashes higienizados.
- **Invariantes preservados:** as 11 flags experimentais de `internal/nexus/feature_flags.go` permanecem strict default-OFF; `NEX-ID-v1` segue `FROZEN` e `RELEASE_READINESS.json` segue `BLOCKED (2/11)`, `public_site_allowed: false`; release permanece **NO_GO** até runners Win/macOS, assinatura, ensaios reais e aceite NEX.

## 2026-11-25 — Conciliação Track 1 + IAPro-SDK consumer integration (NO_GO / partial)

- **Worktree único conciliado:** `/projetos/nexus` (`release/v1.0.0` @ `91752a84`) combina as correções locais de runtime/isolamento/instalação/gzip/i18n/chunks (Track 1) com a integração incremental do `IAPro-SDK` `v0.0.0-20261125013959-aa2c954657a2` (Track 3 — [auditoria e matriz](IAPRO_SDK_INTEGRATION.md)).
- **Contratos preservados:** isolamento de `profileHome` mantido em `spec.OverlayEnv` e `codex.appServerEnv`; `AutomaticFallback` nasce `false` (`CurrentConfigVersion = 2`, sem migrar legado v1 como consentimento); Nexus retém autoridade de freshness, probes, seleção, handoff, Composer/Flow/MissionRunner/ResourceScheduler, storage, custos, HUD/NEX e Wails.
- **Limites intactos:** o protótipo `work/durable-file-lease` de `/projetos/IAPro-SDK` não é consumido; NEX segue `NEX-ID-v1 FROZEN` (`BLOCKED 2/11`); sem commit, push ou publicação; status **NO_GO**.

## 2026-11-25 — Correção de chunks desatualizados — implementada localmente

- Cache PWA vinculado ao fingerprint de JS do build; ativação remove versões `nexus-shell-*` antigas.
- Servidor Web e proxy Desktop deixam de responder `index.html` a assets inexistentes; ErrorBoundary faz uma única tentativa de reload por sessão em falha de import dinâmico.
- Gates locais PASS: quality:full Web (158/1.038 + build), testes Go Web/Desktop, E2E stale chunks, install smoke HTTP 200/404. Sem commit/push; não altera o NO_GO da release.

## 2026-11-24 — Escopo vigente: Nexus session-first, opcionais default OFF

**Esta direção supersede as instruções de expansão das 48 capacidades abaixo.**
A prioridade é Projects/Agents/Direct, sessões e terminais, continuidade, contas,
acesso remoto, segurança, Browser básico e Nex contextual. Preservar código e
dados existentes; não expandir Composer, Flow, Missions, comparação,
proatividade, voz e ferramentas visuais avançadas enquanto desativadas.
Usar o catálogo central em `internal/nexus/feature_flags.go` e o contrato
`docs/architecture/optional-feature-flags.md`. Nenhuma flag opcional nasce true.

- Gates: corrigir regressões OFF e testar a ativação explícita ON de forma isolada.
- Não reativar funcionalidades para satisfazer screenshots/testes antigos.
- Não criar outro motor ou transferir complexidade legada para Maestro.
- Manter o contrato histórico de 48 capacidades e suas evidências intactos;
  usar o inventário versionado `docs/reference/agent-workspace-v1-profiles.json` e
  `node scripts/verify-agent-workspace-profiles.mjs`. O perfil é apenas planejamento;
  o gate Full assinado permanece obrigatório até evidência vinculada ao perfil e aprovação.
- Segurança, PTY/ConPTY, continuidade, dispositivos e aceite exato não são dispensados.
- Status **NO_GO** até CI e homologação do SHA final. Não publicar automaticamente.

As entradas históricas a seguir são registro de trabalho anterior, não autorização
para continuar a expansão de funcionalidades opcionais.

## 2026-11-24 — Preferências por categoria de notificação — ativo

- **Escopo** — substituir o throttle genérico de notificações nativas por categorias configuráveis e deduplicação por episódio, com janela silenciosa para eventos de rotina; manter a Central de Atenção e alertas in-app independentes dos popups nativos.
- **Implementação** — migração `0042`, persistência e PATCH autenticado/CSRF de categorias; política no backend para prioridade, quiet hours e identidade do episódio; switches em Configurações > Notificações; i18n PT-BR/EN/ES; discovery e ProductTour compartilhado em `settings-notifications`.
- **Verificação local** — `npm --prefix web run quality:full` PASS (157 arquivos Vitest, 1.032 testes, build incluído); E2E de capacidade PASS; Go focado e `go build ./...` PASS. A suíte ampla de `internal/nexus` mantém duas falhas de migração de memória que esperam `InstallCount=1`, mas observam 4/5 com o INSTALL já existente.
- **Estado de release** — código local não publicado; gate visual no SHA publicado pendente, portanto **NO_GO** para homologação/publicação. Rebase de `origin/release/v1.0.0` concluída; HEAD `91752a84` está 1 commit à frente, sem push. Alterações locais da tarefa e do worktree restauradas.
- **Instalação local** — `make install-local` instalado em `~/.local/bin/nexus`; `nexus version --json` confirma `1.0.1`, commit `91752a84`. Web reiniciada (PID `459675`) e `http://127.0.0.1:13000/` respondeu HTTP 200.

## 2026-11-24 — Lane A: portabilidade hospedada macOS/Windows — ativo

- **Escopo** — tornar `go test -count=1 ./...` executável nos runners hospedados `windows-2022`, `macos-15` e `macos-15-intel` para que a matriz de `unsigned-preview.yml` produza os três registros de aceite no mesmo SHA, sem tocar em `release.yml`, assinatura ou gates de release.
- **Entregas** — deadlock do fixture de probe Cursor (`internal/profile/account_test.go`), comparação de worktree resolvida (`internal/control/web/multi_runtime_attention_e2e_test.go`), release do handle do lock de journal (`internal/core/memoryrecovery`), fixtures de CLI nativos via `internal/testutil/fixturecli` + `FIXTURE_CLI_SPEC` (skills, mission failover, mission admission, agy usage), guards de modo POSIX em `authcopy` e `host_auth_import`, budget Windows do cost ledger, verificador do mapa aceitando `.mjs`.
- **Contrato** — `docs/reference/agent-workspace-v1-evidence-map.json` com `cross-platform-exact-sha[0]` em `source-and-test-referenced` + `audited`; `agent-workspace-v1.json` e doc de aceite com `partial`; `coverage` segue `unverified`; 0 certificações.
- **Provas** — `go test` focado PASS em `internal/profile`, `internal/core/memoryrecovery`, `internal/core/provider/authcopy`, `internal/nexus` (skills, failover, admission, migração) e `internal/control/web`; `go build ./...`, `go vet`, `gofmt -l` limpos; `verify-agent-workspace-evidence-map.mjs` + testes do mapa 23/23 e `verify-agent-workspace-v1.mjs` exit 0.
- **Pendente** — matriz hospedada no SHA final, `assemble` com três registros e reauditoria; aceite externo continua com o maestro. Release **NO_GO**.

## 2026-11-24 — Lane A fecha `agent-timeline`: metadados duráveis e projeção Director — ativo

- **Lane A — estado** — 37 das 48 capabilities com todos os critérios `audited` (74/97 cláusulas), 23 ainda com cláusulas `partial`, 0 certificadas. Contrato: 37 `present`, 10 `partial`, 1 `missing`. Nesta onda: `agent-timeline` — migração `0041` adiciona `source`, `runtime_id` e `runtime_generation_id` a `events_metadata`; recorder do barramento resolve geração/Agent/projeto via `Store.GenerationByRuntimeID` sem inventar identidade; leitura SQL resolve linhas legadas a partir de `runtime_generations`/`agents`; projeção Director expõe `source`/`runtime_generation_id`; UI Director renderiza fase, origem, geração e correlação localizados; catálogo de descoberta e i18n PT-BR/EN/ES atualizados.
- **Provas** — `go test ./internal/nexus ./internal/nexus/store ./internal/control/events ./internal/control/web -count=1` PASS; teste do recorder prova persistência e Attribution de linhas legadas; `go build ./...` e `go vet` limpos; `gofmt -l` vazio; Vitest focado 12/12 (`activityModel` + `featureAnnouncements` + `featureReveal` + `tourTargets`); typecheck PASS; ESLint/Prettier limpos; `verify-agent-workspace-evidence-map.mjs`, testes do mapa 4/4 e `verify-agent-workspace-v1.mjs` exit 0.
- **Estado** — publicado `origin/release/v1.0.0` @ `5a3e8091`; `ci.yml` verde (14 jobs) e `workspace-acceptance-linux-amd64.json` do SHA exato com 47 `passed`, 1 `blocked` (`cross-platform-exact-sha`), 0 `failed`; tag `v1.0.0` intacta; `v1.0.1` não criada; capability `verification: pending`; release **NO_GO** até aceite externo por capacidade.
- **Próximo** — Lane A por capability `partial` com gap local comprovável; prova nativa Windows/macOS e aceite externo dependem do maestro; Lane C aguarda aceite visual do owner em HUD+Site.
- **Bloqueios que exigem o maestro** — aceite visual NEX em HUD+Site, runner Windows/macOS nativo e chaves de assinatura, credencial do Named Tunnel, quota real AGY, hardware físico, `memory-migrate apply` com Bridge ativo.

## 2026-11-24 — Lane A: `quick-switcher` palette e foco auditados — ativo

- **Lane A — estado** — 35 das 48 capabilities com todos os critérios `audited` (72/97 cláusulas), 13 ainda com cláusulas `partial`, 0 certificadas. Contrato: 36 `present`, 11 `partial`, 1 `missing`. Nesta onda: `quick-switcher` — busca de superfícies via `~`, lista dinâmica, execução da superfície existente sem spawn colateral, atalho Ctrl+K, focus trap e restauração do opener em desktop e 390px.
- **Provas** — Smart Layouts E2E PASS; typecheck PASS; ESLint focado sem erros (1 warning preexistente); Prettier/diff limpos; `verify-agent-workspace-evidence-map.mjs` exit 0; testes do mapa 4/4; `verify-agent-workspace-v1.mjs` exit 0.
- **Estado** — implementação `bd10e592`; evidence map `e814f68b`; WORKLOG/VERIFY `205f2e03`; tag `v1.0.1` não criada. Capability `verification: pending`; release **NO_GO** até prova externa por capacidade no SHA exato.
- **Próximo** — acompanhar CI/recaptura; coletar `workspace-acceptance-linux-amd64.json`; continuar Lane A por capability `partial` com gap local comprovável; Lane C aguarda aceite visual do owner em HUD+Site.
- **Bloqueios que exigem o maestro** — aceite visual NEX em HUD+Site, runner Windows/macOS nativo e chaves de assinatura, credencial do Named Tunnel, quota real AGY, hardware físico, `memory-migrate apply` com Bridge ativo.

## 2026-11-24 — Lane A: `smart-layouts` persistência e isolamento auditados — ativo

- **Lane A — estado** — 34 das 48 capabilities com todos os critérios `audited` (70/97 cláusulas), 14 ainda com cláusulas `partial`, 0 certificadas. Contrato: 36 `present`, 11 `partial`, 1 `missing`. Nesta onda: `smart-layouts` — gravação remota serializada, reenvio apenas do snapshot mais recente após conflito de revisão, segundo PTY pelo command palette, split restaurado sem respawn e isolamento entre projetos.
- **Provas** — `GOCACHE=/tmp/opencode/go-build GOFLAGS=-mod=readonly npm --prefix web run test:e2e:smart-layouts` PASS; `npm --prefix web run typecheck` PASS; Prettier/ESLint focados limpos; `verify-agent-workspace-evidence-map.mjs` exit 0; `verify-agent-workspace-v1.mjs` exit 0.
- **Estado** — local `cd3596e4`; `origin/release/v1.0.0` = `6a08e9c6` até o push deste lote; tag `v1.0.1` não criada. Capability `verification: pending`; release **NO_GO** até prova externa por capacidade no SHA exato.
- **Próximo** — push e acompanhamento do CI/recaptura; coletar `workspace-acceptance-linux-amd64.json`; continuar Lane A por capability `partial` com gap local comprovável; Lane C aguarda aceite visual do owner em HUD+Site.
- **Bloqueios que exigem o maestro** — aceite visual NEX em HUD+Site, runner Windows/macOS nativo e chaves de assinatura, credencial do Named Tunnel, quota real AGY, hardware físico, `memory-migrate apply` com Bridge ativo.

## 2026-11-24 — Lane A: `mission-observatory` auditada — ativo

- **Lane A — estado** — 33 das 48 capabilities com todos os critérios `audited` (68/97 cláusulas), 15 ainda com cláusulas `partial`, 0 certificadas. Contrato: 35 `present`, 12 `partial`, 1 `missing`. Nesta onda: `mission-observatory` — Mission MAESTRO fica read-only no Nexus; dependências, agentes, capsules, receipts e navegação ao terminal permanecem observáveis.
- **Provas** — `GOCACHE=/tmp/opencode/go-build GOFLAGS=-mod=readonly npm --prefix web run test:e2e:mission-attention` PASS; typecheck PASS; ownership Go focado PASS; `verify-agent-workspace-evidence-map.mjs` exit 0; testes do mapa 4/4; `verify-agent-workspace-v1.mjs` exit 0.
- **CI anterior** — SHA `714c8dae`: Linux E2E e smoke verdes; registro `workspace-acceptance-linux-amd64.json` exato com 47 passed, 1 blocked (`cross-platform-exact-sha`), 0 failed. `ci.yml` falhou só no lint de `terminalVoice.ts`, corrigido em `bb3f9d5a`.
- **Estado** — local `228cfd63`; `origin/release/v1.0.0` = `714c8dae` até o push desta linha; tag `v1.0.0` intacta (`d89797cd`), `v1.0.1` não criada. Release **NO_GO** até prova externa por capacidade no SHA exato.
- **Próximo** — push e acompanhamento do CI; coletar `workspace-acceptance-linux-amd64.json`; continuar Lane A por capability `partial` com gap local comprovável; Lane C aguarda aceite visual do owner em HUD+Site.
- **Bloqueios que exigem o maestro** — aceite visual NEX em HUD+Site, runner Windows/macOS nativo e chaves de assinatura, credencial do Named Tunnel, quota real AGY, hardware físico, `memory-migrate apply` com Bridge ativo.

## 2026-11-24 — Lane A: `design-inspect` auditada — ativo

- **Lane A — estado** — 32 das 48 capabilities com todos os critérios `audited` (66/97 cláusulas), 16 ainda com cláusulas `partial`, 0 certificadas. Contrato: 34 `present`, 13 `partial`, 1 `missing`. Nesta onda: `design-inspect` — DOM/estilos/crop sanitizado, Activate read-only e entrega apenas ao Agent explicitamente escolhido, sem auto-start.
- **Provas** — `npm --prefix web run test:e2e:browser-design-inspect` PASS; `go test ./internal/browsercontrol -run 'TestInspectRejectsEmptyOrOversizedSelectorBeforeCDP|TestChromiumDesignInspectOptional|TestMaskDesignCropOpaqueMasksSensitiveRect' -count=1` PASS; `verify-agent-workspace-evidence-map.mjs` exit 0; testes do mapa 4/4; `verify-agent-workspace-v1.mjs` exit 0.
- **Estado** — local `8c9d3e22`; `origin/release/v1.0.0` = `b4bf9239` até o push desta linha; tag `v1.0.0` intacta (`d89797cd`), `v1.0.1` não criada. Release **NO_GO** até prova externa por capacidade no SHA exato.
- **Próximo** — push e acompanhamento do CI; coletar `workspace-acceptance-linux-amd64.json`; continuar Lane A por capability `partial` com gap local comprovável; Lane C aguarda aceite visual do owner em HUD+Site.
- **Bloqueios que exigem o maestro** — aceite visual NEX em HUD+Site, runner Windows/macOS nativo e chaves de assinatura, credencial do Named Tunnel, quota real AGY, hardware físico, `memory-migrate apply` com Bridge ativo.

## 2026-11-24 — Lane A: `remote-terminal` auditada — ativo

- **Lane A — estado** — 31 das 48 capabilities com todos os critérios `audited` (64/97 cláusulas), 17 ainda com cláusulas `partial`, 0 certificadas. Contrato: 33 `present`, 14 `partial`, 1 `missing`. Nesta onda: `remote-terminal` — rota WS por Agent exige sessão controladora, Origin válido e runtime pertencente ao Agent; viewer e runtime estrangeiro são recusados antes do upgrade.
- **Provas** — `go test ./internal/control/web/ -run 'TestAgentTerminal|TestTerminalAttach' -count=1 -v` PASS; `go test ./internal/control/web/ -count=1` PASS; `go vet`/`gofmt -l` limpos; `verify-agent-workspace-evidence-map.mjs` exit 0; testes do mapa 4/4; `verify-agent-workspace-v1.mjs` exit 0.
- **Estado** — `origin/release/v1.0.0` = `9c8d6dfd`; tag `v1.0.0` intacta (`d89797cd`), `v1.0.1` não criada. Release **NO_GO** até prova externa por capacidade no SHA exato.
- **Próximo** — acompanhar CI; coletar `workspace-acceptance-linux-amd64.json`; continuar Lane A por capability `partial` com gap local comprovável; Lane C aguarda aceite visual do owner em HUD+Site.
- **Bloqueios que exigem o maestro** — aceite visual NEX em HUD+Site, runner Windows/macOS nativo e chaves de assinatura, credencial do Named Tunnel, quota real AGY, hardware físico, `memory-migrate apply` com Bridge ativo.

## 2026-11-23 — Lane A: `parallel-challenge` auditada — ativo

- **Lane A — estado** — 29 das 48 capabilities com todos os critérios `audited` (62/97 cláusulas), 19 ainda com cláusulas `partial`, 0 certificadas. Contrato: 31 `present`, 16 `partial`, 1 `missing`. Nesta onda: `parallel-challenge` — uma mesma especificação é despachada como dois `MissionRun` reais para dois Agents distintos, cada um executando em seu próprio worktree Git isolado até `COMPLETED_VERIFIED`, e só então comparados com ranking determinístico e sem merge automático.
- **Provas** — `go test ./internal/nexus -run TestParallelChallengeDispatchesOneSpecificationToIsolatedAgents -count=1` PASS; `go test ./internal/nexus -count=1` PASS; `gofmt -l` vazio; `verify-agent-workspace-evidence-map.mjs` exit 0; testes do mapa 4/4; `verify-agent-workspace-v1.mjs` exit 0.
- **CI** — SHA `0de2faf6`: smoke Linux, docs e recaptura sintética em execução no push anterior; este lote não toca `web/src`, então não invalida manifest visual.
- **Estado** — local `41c9671d`; `origin/release/v1.0.0` = `0de2faf6` (push desta linha pendente); tag `v1.0.0` intacta (`d89797cd`), `v1.0.1` não criada. Release **NO_GO** até prova externa por capacidade no SHA exato.
- **Próximo** — push e acompanhamento do CI; coletar `workspace-acceptance-linux-amd64.json`; continuar Lane A por `device-preview` ou `contextual-hud`; Lane C aguarda aceite visual do owner em HUD+Site.
- **Bloqueios que exigem o maestro** — aceite visual NEX em HUD+Site, runner Windows/macOS nativo e chaves de assinatura, credencial do Named Tunnel, quota real AGY, hardware físico, `memory-migrate apply` com Bridge ativo.

## 2026-11-23 — Lane A: `agent-groups` auditada — ativo

- **Lane A — estado** — 28 das 48 capabilities com todos os critérios `audited` (61/97 cláusulas), 20 ainda com cláusulas `partial`, 0 certificadas. Contrato: 30 `present`, 17 `partial`, 1 `missing`. Nesta onda: `agent-groups` — o E2E local cria um `git worktree` real e exige que o Worktree persistido no grupo continue ligado a ele; filtro, reordenação, identidade de Agent e sessão real (mesmo `runtime_id`) permanecem provados com Core/HTTP/browser reais.
- **Provas** — `npm --prefix web run test:e2e:agent-groups` PASS (OpenCode fixture local, sem quota externa); `verify-agent-workspace-evidence-map.mjs` exit 0; testes do mapa 4/4; `verify-agent-workspace-v1.mjs` exit 0.
- **CI** — SHA `36ffc734`: `Publish Nexus documentation`, smoke Linux e `Refresh synthetic documentation captures` verdes; `ci.yml` (`45319282198`) com `Sanitize`/`Release configuration` verdes, `Linux E2E` em execução e demais jobs em fila; `Windows beta.10` (`45319282180`) vermelho (ConPTY, #216).
- **Estado** — local `467676ea`; `origin/release/v1.0.0` = `36ffc734` (push desta linha pendente); tag `v1.0.0` intacta (`d89797cd`), `v1.0.1` não criada. Release **NO_GO** até prova externa por capacidade no SHA exato.
- **Próximo** — push e acompanhamento do CI/recaptura; coletar `workspace-acceptance-linux-amd64.json`; continuar Lane A pela próxima capability `partial` com gap local comprovável; Lane C aguarda aceite visual do owner em HUD+Site.
- **Bloqueios que exigem o maestro** — aceite visual NEX em HUD+Site, runner Windows/macOS nativo e chaves de assinatura, credencial do Named Tunnel, quota real AGY, hardware físico, `memory-migrate apply` com Bridge ativo.

## 2026-11-23 — Lane A: `agent-command-center` auditada — ativo

- **Lane A — estado** — 27 das 48 capabilities com todos os critérios `audited` (59/97 cláusulas), 21 ainda com cláusulas `partial`, 0 certificadas. Contrato: 29 `present`, 18 `partial`, 1 `missing`. Nesta onda: `agent-command-center` — lista de Agents por projeto, cartão por Agent, badge derivado só do estado estruturado, seleção direta do Agent correto e `COMPLETED` como constante tipada (`store.AgentCompleted`).
- **Provas** — `go test ./internal/nexus -run TestAgentApplicationService -count=1` PASS; `vitest src/features/agents/AgentsSurface.test.ts` 7/7; `npm --prefix web run typecheck` limpo; `prettier --check` limpo; `gofmt -l` vazio; `verify-agent-workspace-evidence-map.mjs` exit 0; `verify-agent-workspace-v1.mjs` exit 0.
- **CI** — run `45318330774` (`f6e009bb`): `Sanitize`, `Release configuration` e `Documentation visual capture evidence` verdes; `Linux E2E` em execução; `Frontend`/`Security`/`Cross-platform compile guard` em fila; smoke Linux (`45318330751`) verde; `Publish Nexus documentation` (`45318330781`) falhou só no deploy de Pages (race de API); `Windows beta.10` (`45318330753`) vermelho (ConPTY, #216).
- **Estado** — local `70212f0b`; `origin/release/v1.0.0` = `f6e009bb` (push desta linha pendente); tag `v1.0.0` intacta (`d89797cd`), `v1.0.1` não criada. Release **NO_GO** até prova externa por capacidade no SHA exato.
- **Próximo** — push e acompanhamento do CI/recaptura; coletar `workspace-acceptance-linux-amd64.json`; continuar Lane A pela próxima capability `partial` com gap local comprovável; Lane C aguarda aceite visual do owner em HUD+Site.
- **Bloqueios que exigem o maestro** — aceite visual NEX em HUD+Site, runner Windows/macOS nativo e chaves de assinatura, credencial do Named Tunnel, quota real AGY, hardware físico, `memory-migrate apply` com Bridge ativo.

## 2026-11-23 — Lane A: `remote-companion`, `focus-queue`, `mobile-inbox` e `voice-actions` auditadas — ativo

- **Lane A — estado** — 21 das 48 capacidades com todos os critérios `audited` (50/97 cláusulas), 27 ainda com cláusulas `partial`, 0 certificadas. Contrato: 15 `present`, 31 `partial`, 2 `missing`. Nesta onda: `remote-companion` (revogação imediata e isolada de dispositivo pareado + auditoria das três cláusulas), `focus-queue` (ordenação, dedupe e exclusão de respondidos auditadas), `mobile-inbox` (vínculo de sessão e identidade de episódio) e `voice-actions` (destino obrigatório, lease `CONTROL`, texto sem controles).
- **CI** — `Publish Nexus documentation` do run `45315356441` (`4bda618d`) falhou apenas no deploy de Pages (`Found 0 artifact(s)` após upload success): race de API do GitHub. O job `Frontend` depende de recaptura sintética no SHA novo, porque qualquer alteração em `web/src` invalida o manifest visual.
- **Estado** — `origin/release/v1.0.0` = `4bda618d` (local `70a39ed8`, push pendente desta linha); tag `v1.0.0` intacta (`d89797cd`), `v1.0.1` não criada. Release **NO_GO** até prova externa por capacidade no SHA exato.
- **Próximo** — push e acompanhamento do CI/recaptura; coletar `workspace-acceptance-linux-amd64.json`; retomar `agent-timeline` quando os hunks alheios de `web/src/app/activityModel.ts` forem liberados; Lane C aguarda aceite visual do owner em HUD+Site.
- **Bloqueios que exigem o maestro** — aceite visual NEX em HUD+Site, runner Windows/macOS nativo e chaves de assinatura, credencial do Named Tunnel, quota real AGY, hardware físico, `memory-migrate apply` com Bridge ativo.

## 2026-11-23 — Lane A: `mobile-inbox` e `voice-actions` auditadas — ativo

- **Lane A — estado** — 19 das 48 capacidades com todos os critérios `audited` (45/97 cláusulas), 29 ainda com cláusulas `partial`, 0 certificadas. Nesta onda: `mobile-inbox` (vínculo de sessão no radar e nos jobs de missão; identidade de episódio estável entre reconexões; claim durável e retry sem resend já cobertos no servidor) e `voice-actions` (destino obrigatório, lease `CONTROL`, texto sem caracteres de controle).
- **CI** — run `45314181244` (`768d6593`): `Frontend` vermelho apenas em `Verify documentation` (`visual manifest is stale … web/src/features/voice/terminalVoice.ts`); `Linux E2E` em execução; `Windows beta.10 homologation` vermelho (runner ConPTY, #216). Push `44813009` publicado; o workflow `Refresh synthetic documentation captures` precisa recapturar no SHA novo para o `Frontend` ficar verde.
- **Estado** — `origin/release/v1.0.0` = `44813009`; tag `v1.0.0` intacta (`d89797cd`), `v1.0.1` não criada. Release **NO_GO** até prova externa por capacidade no SHA exato.
- **Próximo** — acompanhar CI/captura de `44813009`; coletar `workspace-acceptance-linux-amd64.json`; fechar `remote-companion` e, quando os hunks alheios liberarem, `agent-timeline`.
- **Bloqueios que exigem o maestro** — aceite visual NEX em HUD+Site, runner Windows/macOS nativo e chaves de assinatura, credencial do Named Tunnel, quota real AGY, hardware físico, `memory-migrate apply` com Bridge ativo.

## 2026-11-23 — Lane A: `runtime-health`, `test-matrix` e `review-handoff` auditadas — ativo

- **Lane A — estado** — 14 das 48 capacidades com todos os critérios `audited` (34 ainda com `partial`). Nesta onda: `runtime-health` (diagnóstico por sinal de lease/PTY/heartbeat/PID/capability, exposto no doctor), `test-matrix` (matriz por worktree com exit code, SHA, timestamp e logs; PASS exige provenance `command_execution`) e `review-handoff` (revisão recebe `ChangedArtifacts` e `ReviewedStepIDs`, sem reexecutar a implementação).
- **CI** — `Linux E2E`, `Frontend` e `Documentation visual capture evidence` verdes no run `45259850030`; `Security` falhou por `GO-2026-6278` e foi corrigido com `gorilla/websocket v1.5.4-0.20240701034025-d67f41855da4`; smoke Linux verde em `94bd4329`; contrato documental sincronizado (`verify-release-docs.mjs` exit 0).
- **Estado** — `origin/release/v1.0.0` = `94bd4329` (local com docs da Lane A). Release **NO_GO** até prova externa por capacidade no SHA exato.
- **Bloqueios que exigem o maestro** — aceite visual NEX em HUD+Site, runner Windows/macOS nativo e chaves de assinatura, credencial do Named Tunnel, quota real AGY, hardware físico, `memory-migrate apply` com Bridge ativo.

## 2026-11-23 — Lane 0 fechada no CI Linux; Lane A continua com `runtime-health` auditada — ativo

- **Lane 0 (desbloqueio) — progresso medido** — `Linux E2E`, `Frontend` e `Documentation visual capture evidence` verdes no run `45259850030` (`ac66ff48`) depois do mutex em `pushWatchCancel` (`84967b97`) e do filtro `_test.go` no `docs-verify` (`ac66ff48`). `Security` reprovou por `GO-2026-6278` e foi corrigido com `gorilla/websocket v1.5.4-0.20240701034025-d67f41855da4` (`3bd88bc5`). O smoke Linux reprovou por dependência de `internal/control/registry/continuity_claim.go` (untracked de outro workstream); `ca4e1bfd` deixa o diagnóstico de runtime autocontido.
- **Lane A — `runtime-health` auditada** — `DiagnoseRuntimeHealth` (`internal/control/registry/lifecycle.go`) diagnostica lease, PTY, heartbeat, PID e capability de provider como sinais `OK`/`UNKNOWN`/`ERROR`; `internal/doctor/terminal.go` expõe os sinais por runtime; evidence map com 2 critérios `audited` (`1e649749`). Próximas capacidades sem cobertura: `test-matrix`, `review-handoff`, `floating-inspector`.
- **Estado** — `origin/release/v1.0.0` = `ca4e1bfd` (local `2267b391`); tag `v1.0.0` intacta (`d89797cd`), `v1.0.1` não criada. Release **NO_GO** até prova externa por capacidade no SHA exato.
- **Bloqueios que exigem o maestro** — runner Windows/macOS (#216), aceite visual NEX em HUD+Site, credencial do Named Tunnel, quota real AGY, hardware físico, `memory-migrate apply` com Bridge ativo, chaves de assinatura.

## 2026-11-23 — GO 1.0.1: Lane 0 (desbloqueio) + plano de 6 lanes até GO — ativo

- **Objetivo** — plano total até GO, executado por lanes verificáveis. Estado inicial medido: 48 capacidades com `sourceStatus` (12 `present`, 34 `partial`, 2 `missing`), **0 certificadas**; 97 critérios com `coverage: unverified` e 0 certificados; NEX **2/11**; runner CI offline desde 18/11.
- **Lane 0 — desbloqueio (em curso, nesta sessão)** — (a) runner `nexus-ci` religado: o host não tem `libicu` e não há `sudo`, então o listener .NET aborta com exit 134; corrigido com `DOTNET_SYSTEM_GLOBALIZATION_INVARIANT=1` e `GOCACHE` privado; o job `Sanitize self-hosted workspace` do run `45184025970` saiu de `queued` e o CI do SHA publicado voltou a executar. (b) `bf7c85ec` declarava 9 capacidades como `verified` sem prova externa — revertido para `pending` (`ef8f3556`), mantendo `sourceStatus: present` porque o código está localizado. (c) O claim "#196 golden replay versionado" era falso (fixtures e script estavam untracked) — agora versionados em `c20a77c9` com step de CI.
- **Lane A — código das 46 capacidades** — 6 sub-lanes por domínio (experience/organization, execution, multiagent, browser, remote/differentiator, foundation). Para cada capacidade: auditar asserção por critério → fechar gap → teste positivo e negativas → `coverage` no evidence map → `sourceStatus: present`.
- **Lane B — Maestro/Bridge** — negociação com o CLI distribuído, `memory-migrate apply` no SHA publicado com Bridge ativo (`memory.write` + `ORQUESTRADOR_MAESTRO_BRIDGE_MEMORY_WRITE=1`), congelar `maestroSha`, paridade de digests, idempotência e retomada.
- **Lane C — NEX** — 9 gates bloqueados (`hud_compact`, `behavior_8`, `operational_5`, `interaction_safety`, `hud_integration`, `site_integration`, `runtime_qa`, `site_qa`, `owner_visual_approval`); publicação conjunta HUD+Site, atômica.
- **Lane D — infraestrutura de certificação** — runner Windows (#216) e macOS online, `workflow_dispatch` nativo com `native_target_sha` + `native_platform=all`, Stable Certification 8h, chaves ed25519 e secrets de assinatura, decisão jurídica #74/#90.
- **Lane E — homologação física** — Kits 1/3/4: AGY 2/2, PTY/ConPTY e install nas 3 plataformas, 2 dispositivos reais com túnel e lease/revoke/reconnect. Fecha `two-client-real-e2e` e `cross-platform-exact-sha`.
- **Lane F — freeze e GO** — congelar par de SHAs, `make quality-full` + gates de artefato, 48/48 `present`+`verified` com prova externa por capacidade, `evidence.json` de 3 plataformas ou bundle assinado, Kit 5 (non-stop + aceite 48/48 + aprovação NEX), tag `v1.0.1` sem mover `v1.0.0`, assinatura e smoke pós-publicação.
- **Gargalo** — o caminho crítico é o runner Windows/macOS (Lane D1) seguido da homologação física (Lane E). Lane A, B e C correm em paralelo.
- **Bloqueios que exigem o maestro** — credenciais/segredos de assinatura, `maestroSha`, aceite visual NEX, runner Windows, hardware físico, quota real do AGY. Release **NO_GO**.

## 2026-11-22 — GO 1.0.1 Fase A (versão + evidência por capacidade) — concluída

- **Escopo desta fatia** — identidade pública do GO = Nexus 1.0.1 (escolha do maestro), sem reescrever a tag remota `v1.0.0` (`d89797cd`, Release nunca publicada) e sem push. Commits locais: `ef0560d1` (bump + refs vivas), `7744979f` (`requiredClients` nas 48 capacidades), `ed2c7370` (produtor de evidência + step de CI).
- **Aceite cumprido** — `make version-check` PASS; `node scripts/verify-agent-workspace-v1.mjs` exit 0; `node --test` 16/16 (9 produtor + 7 verificador); dry-run real 47/48 `passed` + `cross-platform-exact-sha` `blocked` (esperado, exige Win/mac nativos); YAML do `ci.yml` commitado com 14 jobs; staging parcial por índice preservou os hunks concorrentes (`terminal-golden`) e o `agent-workspace-v1-evidence-map.json` de outro workstream.
- **Fase B/C (ativo a seguir)** — records Win/mac nos jobs nativos (`workflow_dispatch`) + montagem do `evidence.json` de 3 plataformas consumido por `release.yml` (hoje o artefato do push CI só tem Linux); fechar as 48 capacidades em `present`+`verified`; gates no worktree limpo do SHA final. Fases D–F intactas: NEX 2/11 → 11/11, kits 1–5 do maestro, chaves + stable certification 8h + tag `v1.0.1`.
- **Bloqueios** — credencial do túnel, sessões físicas, nativos Win/mac, push/tag: só com autorização explícita do maestro. Release **NO_GO**.

## 2026-11-22 — Gate 0 (acesso remoto) — commit autocontido e verificado isolado

- **Escopo desta fatia**: tornar o Gate 0 compilável e verificável **isoladamente**, sem arrastar mudanças de outros workstreams. Concluído em `release/v1.0.0@3a31ec50` (sobre `b035aa04`), sem push.
- **Defeito corrigido**: `b035aa04` não compilava sozinho — `server.go`/`routes.go` ficaram de fora, então `handlers_push.go`, `push_attention.go` e `roles_test.go` referenciavam símbolos inexistentes (`s.push`, `s.pushInit`, `s.pushErr`, `s.attentionSource`, `s.pushWatchCancel`, `enforceControl`, `isReadOnlyMethod`) e as rotas `/api/v1/push/{state,subscribe,unsubscribe,test}` e `/api/v1/remote/devices` não existiam; `internal/control/web/private_origin_test.go` ficou untracked. O commit ainda continha mudanças de outro workstream em `internal/app/control_cmd.go` (continuity handoff + terminal input broker).
- **Correção**: `control_cmd.go`/`control_cmd_test.go` voltam ao pai mantendo apenas o bloco de help do acesso remoto; entram `server.go`, `routes.go`, o hunk `role` de `handlers_api.go`, `private_origin_test.go`, o cliente de API web, o registro do service worker, manifest/metas PWA, o script `test:e2e:remote-access` e a exclusão do `misspell` para o copy pt-BR de `tunnel_cmd.go`.
- **Aceite cumprido (worktree limpo em `3a31ec50`)**: `go build ./...` exit 0; `go test ./internal/control/web/ ./internal/control/originpolicy/ ./internal/app/` exit 0; `npm --prefix web run typecheck` exit 0; `npm --prefix web run test` 153/975 exit 0; `make quality` exit 0; `npm --prefix web run test:e2e:remote-access` exit 0.
- **Cobertura de discovery fechada (`e7d643a4`)**: `web/src/app/tour/tourTargets.test.ts` exige que os três alvos remotos (`remote-tunnel-card`, `remote-devices-card`, `remote-push-card`) resolvam **dentro** do escopo `settings` e nunca fora dele; `web/src/features/work/featureReveal.test.ts` exige que os três anúncios remotos só sejam revelados na superfície `settings` do projeto selecionado e só com o próprio cartão montado. Fecha a exigência de `AGENTS.md` §1 para recurso visível. 3 arquivos / 26 testes exit 0; `format:check` e `typecheck` exit 0.
- **HEAD funcional do Gate 0**: `release/v1.0.0@872e8b58` (recaptura visual do Gate 0 em `docs/assets/`, com `node scripts/docs-verify.mjs` exit 0 no worktree limpo após a recaptura). O gate completo `make quality` exit 0 foi medido em `e7d643a4`; E2E de acesso remoto exit 0 em worktree limpo no HEAD. Os commits posteriores são exclusivamente `DEV/`.
- **Higiene de escopo**: o bloco de documentação do workstream #214 arrastado por `git add` de arquivo inteiro durante edição concorrente foi retirado da árvore commitada; o conteúdo permanece no working tree do outro agente, sem commit.
- **Contrato do Gate 0 permanece**: Opção A (Cloudflare Named Tunnel, `NEXUS_TUNNEL_TOKEN` + `NEXUS_TUNNEL_HOSTNAME`) recomendada; Opção B (Tailscale, `NEXUS_REMOTE_ORIGIN`) para privacidade; Quick Tunnel não serve de base para o PWA (origem muda entre reinícios, defeito medido). O Named Tunnel segue inativo até o maestro fornecer hostname + token. Release **NO_GO**.

## 2026-11-20 — Continuidade entre as contas: candidato pronto

- Fase local concluída para `release/v1.0.0@6c322427`; árvore modificada, sem commit/push. A importação Codex exige origem parada/quiescente, lock exclusivo no destino, rollout exato e verificação do arquivo/marcador antes do start; erros de preparação acionam rollback. AGY segue bloqueado antes da parada da origem.
- PASS — `make PATH="/home/desenvolvedor/go/bin:$PATH" quality-full`: lint Go 0 issues, suíte Go + race, Web 151/959 e `govulncheck` limpo. PASS — `make build build-desktop build-hud`; `nexus version` reporta `1.0.0`, metadata `6c322427`, Go 1.26.11. ESLint mantém warning preexistente em `FlowRunSurface.tsx`.
- Candidato isolado: `/home/desenvolvedor/.local/share/ai-manager/profiles/codex/kivergmail/home/.local/share/nexus-continuity-check/nexus`, SHA-256 `38a918264021ec306c5efca4ab4ce16d550ef7f9de7c215ee1f5c7e3f883e945`. Backup anterior `nexus.pre-exact-import-20261120T044219Z`, SHA `c84a3614040ed2ef4105908dfb54d17419ad21c09a6ed6d8e29999e72c3998fa`.
- Não foram executados OAuth, refresh de quota, geração ou handoff real. O ensaio só começa depois que o maestro confirmar identidade upstream distinta e quota recente, medida e positiva; ver [roteiro](RELEASE_FINALIZATION_PLAN.md#teste-do-maestro). Fases 2–5 aguardam o resultado. Release **NO_GO**.
- O plano completo foi restaurado em [RELEASE_FINALIZATION_PLAN.md](RELEASE_FINALIZATION_PLAN.md). `make docs-verify` está bloqueado por manifests de screenshots stale em mudanças visuais locais; a continuidade não foi homologada visualmente nem em provider real.

## Estado anterior — preparação do candidato

- O último recheck registrado tinha `kiver` sem autenticação e quotas Codex `UNKNOWN`. A tela TUI antiga ainda precisava ser reaberta para validar a apresentação de linhas/saldo no build novo.
- O próximo passo continua sendo revalidar autenticação e quota de forma sanitizada e, somente se elegível, executar A→B manual e failover automático; não iniciar geração com identidade/quota incertas.

## 2026-11-19 — Continuidade pronta para teste local

- Executar somente a fase 1 do [plano de finalização](RELEASE_FINALIZATION_PLAN.md) até o teste do maestro. Aceite: conta B distinta e elegível, reattach no terminal original com contexto intacto e um único escritor, seguido de failover automático com limitação real. Checkpoint e recuperação devem permanecer verificáveis.
- Fases posteriores aguardam resultado do teste. Release **NO_GO**.

## 2026-11-19 — Pontos abertos da release

- Base corrente `6c322427`. Gate de release segue NO_GO, com 48 capacidades ainda pendentes e 2/11 gates do NEX aprovados. Os estados anteriores abaixo valem para os SHAs identificados.
- Continuidade Codex implementada na árvore local: identidade upstream opaca/case-sensitive, reserva com quota recente medida, claim atômico da geração, checkpoint antes do handoff e reattach a runtime recuperado sem replay de input. Aliases seguem configuráveis, mas não contam como capacidade adicional.
- A auth `kivergmail` segue no AI Manager com modo `0600` enquanto as sessões que a usam estiverem ativas. O metadata scope declara identidade distinta dos perfis Nexus atuais, mas a credencial e quota não foram verificadas; não houve geração nem troca real. A homologação do mesmo terminal continua NO_GO.
- Ver [handoff](../HANDOFF.md), [checks](../VERIFY.md) e #27 para escopo e bloqueios abertos.

## Checkpoint ativo — Nexus 1.0 + Maestro até GO — 2026-11-09

- **Atualização 2026-11-22 (acesso remoto / Gate 0 — as duas opções implementadas; decisão de infraestrutura do maestro pendente)**: o Gate 0 tem **duas opções** e o maestro precisa escolher a de infraestrutura. **Opção A — Cloudflare Named Tunnel (recomendada)**: URL pública estável (`nexus.exemplo.com`), o app instalado no celular continua válido após reinício, funciona de qualquer lugar, exige conta Cloudflare + domínio + token + MFA do Cloudflare Access na frente. **Opção B — Tailscale**: nada público, URL `nexus.<tailnet>.ts.net`, exige o app Tailscale no celular e que o servidor esteja na mesma tailnet; privacidade máxima, menos alcance. A **Opção C (Quick Tunnel) não é opção** para o app instalável: sorteia um hostname novo a cada início (defeito medido: a origem muda entre reinícios), o que invalida o ícone do PWA e o cookie host-bound. **As duas opções estão implementadas e verdes**, sem depender de credencial: a Opção A por `NEXUS_TUNNEL_TOKEN` + `NEXUS_TUNNEL_HOSTNAME` (`internal/control/web/tunnel_named_test.go`, `TestTunnelOriginStability`, E2E com asserção de `stable_url`); a Opção B por `NEXUS_REMOTE_ORIGIN`, que publica a origem privada e faz o Nexus emitir convite para ela **sem** subir o túnel do Cloudflare (corrigidos três furos: a política de origem rejeitava a faixa CGNAT `100.64.0.0/10` do Tailscale; `IssueTunnelInvitationWithRole`/`ExchangeAccessCode` exigiam `tunnelActive`, então não havia pareamento em rede privada; e a exposição continuava `LOOPBACK` mesmo com a origem publicada). O operador agora **vê** a diferença: o cartão de acesso remoto declara "URL Estável", "URL Temporária" ou "URL Privada" (`stable_url`/`named_hostname`/`remote_origin` em `TunnelStatusResponse`), e o E2E exige a declaração correta nos dois modos. Runbook de ativação: `docs/product/remote-access.md`; decisão registrada em `docs/architecture/ADR-remote-access-stable-url.md`. Bloqueio atual: falta a credencial do maestro (hostname + token da Opção A) ou a escolha explícita da Opção B com a tailnet. Ensaio em aparelho físico e no SHA publicado continuam fora do alcance do agente; release **NO_GO**.
- **Atualização 2026-11-22 (acesso remoto — fechamento das fatias e gate final verde)**: o Gate 0 está **completo no código** e as duas opções estão verdes sem depender de credencial. Últimas fatias: (1) **contrato da origem privada endurecido** — `NEXUS_REMOTE_ORIGIN` passou a definir **esquema, hostname e porta efetiva exatos** (antes a publicação era aceita em qualquer porta do hostname) e passou a ser o que autoriza um proxy confiável que reescreve o `Host` do request (`tailscale serve`), caso antes bloqueado pela regra de host exato — `internal/control/originpolicy/trusted_test.go` (8 testes); (2) **modo privado provado no caminho HTTP real** — `TestPrivateRemoteOriginPairsThroughTheHTTPPath`: emissão do convite → troca do código de 8 caracteres → cookie `Secure`/`HttpOnly` → registro de dispositivos → revogação pelo host (`internal/control/web/private_origin_test.go`, 8 testes); (3) **`stable_url` coerente** — em modo privado o status reporta `stable_url=true` (um nome controlado pelo operador não é hostname sorteado a cada start; antes dizia ao operador que o app instalado quebra no reinício); (4) **runbook da Opção B reescrito** para o caminho executável real (`nexus web --port 13000` em loopback + `tailscale serve --bg http://127.0.0.1:13000`), separando do caminho "servir direto na interface do tailnet" — a versão anterior combinava `nexus web --listen <ip-do-tailnet>` com uma origem `https://nexus.<tailnet>.ts.net`, dois endereços que não se casam; (5) **`nexus web --help`** passou a documentar as duas variáveis de acesso remoto. Verificação final: `make quality` exit 0 (0 issues, Web 155 arquivos / 988 testes, VERSION CONTRACT PASS) e `npm --prefix web run test:e2e:remote-access` exit 0. **Orientação ao maestro: a Opção A (Cloudflare Named Tunnel) é a recomendação padrão** — é a única que cumpre "abrir de qualquer lugar" sem exigir app no celular, com hostname byte-idêntico entre reinícios (a propriedade que mantém o PWA e o cookie vivos), e Cloudflare Access com MFA na frente porque o URL estável não autentica ninguém; a Opção B (Tailscale) é a escolha quando privacidade é prioridade e servidor e celular compartilham tailnet — mesma estabilidade, nada público; **Quick Tunnel não serve de base para o PWA** (defeito medido em execução). O código das duas está pronto; falta só a credencial.

- **Override registrado (2026-11-10, fatia 9)**: classe `security-compliance` da capability `workspace-sharing` normalmente exigiria `deep-interview` antes do código. O maestro instruiu explicitamente "continue sempre sem perguntar faça em loop"; este registro documenta o override conforme `riskClasses.overrideMarker`. Cadeia reduzida aplicada: `skill-preflight` + `skill-adr` executados; escopo defensivo read-only (viewer-only, deny-by-default, revoke imediato), sem secrets nem mutação de dados de produção.

- **Atualização 2026-11-10 (fatias 11–13)**: aprovação assinada do release-desk no evidence path (signer + verificador Go fail-closed + wiring HTTP, 9 testes); visual-diff wired ao browser (`POST /api/v1/browser/{id}/visual-diff`, par explícito + recheck ≤5s, JPEGs reais em teste); UI do Release Desk no ProjectManagerSurface (fatia 13, gates web PASS). **Fix do maestro**: rotação de licenças agora escolhe a conta com maior saldo medido (`SelectNextBalancedProfile`; cursor só entre empatadas; opaque nunca supera medida) — fecha "nexus codex pega licença sem saldo" no caminho failover/balanced. **Plano OMP REMOVIDO por decisão do maestro** (`DEV/SPECS/OMP_QUOTA_ROUTING_PLAN.md` deletado — Nexus absorve apenas *processos* do OMP, nunca o OMP como provider; a absorção de processo já aconteceu: rotação por saldo + fail-closed + continuity). **Contrato: 43/48 partial + 3 present, 2 missing (gates externos: two-client-real-e2e, cross-platform-exact-sha)**. Loop segue com UI do visual-diff, despacho do parallel-challenge via MissionRunner e fase 2 do sharing.
- **Atualização 2026-11-10 (fatia 4)**: `agent-parking` implementado (`missing→partial`) — ocultar superfície ≠ pausar runtime; suspensão só apareceria com suporte explícito do backend; cópia honesta travada por teste nos 3 locales. **Fatia 5**: crop do drawer do design-inspect corrigido em 390px (flex-wrap + scroll) e chrome do drawer internacionalizado ×3. **Fatia 6**: release-desk (`missing→partial`) — model de vinculação/enforcement (merge/publicação só com aprovação no head exato + gates verificados) + API read-only, 11 testes novos. **Fatia 7**: visual-diff (`missing→partial`) — comparação determinística com região/limiar declarados + artefato de revisão, 7 testes. **Fatia 8**: agent-compare (`missing→partial`) — comparação com worktrees independentes obrigatórias, critérios explícitos, UNKNOWN≠0, 7 testes. **Fatia 9**: workspace-sharing (`missing→partial`) — grants viewer por projeto/agent com deny-by-default e revoke imediato, 11 testes, override security registrado + ADR. **Fatia 10**: parallel-challenge (`missing→partial`) — N≥2 agentes isolados, round-robin determinístico, AutoMerge sempre false, UNKNOWN≠0, 5 testes.
- **Atualização 2026-11-10 (fatia 3)**: `change-collision-detector` implementado (`missing→partial`) — detecção por hunks com incerteza explícita (backend Go + handler read-only + card no AgentsSurface + i18n ×3), 9 testes novos verdes, contrato 48 caps preservado.
- **Atualização 2026-11-10 (escopo ampliado pelo maestro)**: (1) acesso remoto passa a exigir código de 8 caracteres além do QR — **implementado** end-to-end (`/api/v1/auth/pair`, `AccessCodeGate`, guarda anti-força-bruta; ver WORKLOG/VERIFY) com 3º critério em `remote-companion` (97 cláusulas no mapa); falta E2E em túnel público com dois dispositivos físicos. (2) Maestro confirmou máquinas físicas Windows/macOS disponíveis para `cross-platform-exact-sha`/`runtime_qa` — execução pendente. (3) NEX **entra no GO** com visual atualizado: pendente de pin/aprovação do master (`identity-lock` em `CANDIDATE_PENDING_APPROVAL`, referência não versionada) — bloqueio ativo para os 11 gates. Auditoria de galhos abertos registrada: somente `origin/pr-61` tem 4 commits únicos de origem; `pr/*` e `pr-review/*` são refs antigas a reconciliar antes de podar.
- **Fatia 2 (2026-11-10)**: contrato reconciliado (design-inspect e maestro-managed-dependency `missing→partial`; 9 missing confirmados); trust store enrolado (`maestro-owner`) + `scripts/sign-offline-release-evidence.mjs` (4 testes) + runbook `docs/reference/RELEASE_EVIDENCE_RUNBOOK.md` — caminho `--release --offline` utilizável; galhos auditados por conteúdo e limpos (worktree prune, refs pr/* mortas, 3 branches locais); `origin/pr-61` e `iapro/agent/*` preservados para decisão própria.
- Objetivo integral preservado: fechar P0s, contrato Nexus↔Maestro, AGY balance com 2/2 contas elegíveis, revisar semanticamente os critérios e obter evidência/aceite das 48 capabilities no SHA final; trabalhar apenas em `release/v1.0.0`.
- Estado atual: base publicada `e7268be6`, mudanças locais ainda não commitadas. Validação integral/build da árvore atual pendente de repetição após novas alterações. Contrato/evidence map estrutural: 94 source+test, 2 source-only, 0 unmapped, 0 certificados; auditorias semânticas percorreram os 96 critérios e encontraram gaps locais e externos. Nenhum critério está homologado no SHA final.
- Implementações recentes: A1 rejeita capabilities não testadas; A4 persiste idempotência de resposta; Agent Groups E2E local usa runtime/PTY fixture; Maestro Nexus agora faz handshake canônico Bridge v1; sessão WebSocket de terminal fecha por revogação/expiração com transferência de lease e regressão `-race` do Event Bus; **Focus Queue real** (modelo priorizado por severidade/tempo com dedupe e não-reabertura, seção na Central de Atenção, superfície de descoberta `notifications` com i18n ×3) — pendente de E2E distribuído.
- Gates ainda abertos: implementar gaps identificados nas 48 capacidades, terminar P0s em app distribuído, Comparison Lab A/B com providers/custos reais, AGY (somente 1/2 contas com quota 5h elegível), worker/execução durável Maestro, aparelho/túnel, Windows/macOS, assinatura, manifesto visual/SHA e evidência/aceite 48/48. **NO_GO**.

## Snapshot — Comparison Lab A/B parcial — 2026-11-09

- Branch: `release/v1.0.0`; base publicada/sincronizada `f803d264`; launcher A/B e retomada explícita estão commitados.
- Agora existem preparo atômico de duas variantes congeladas, dependências isoladas, previews/consentimentos independentes, despacho via MissionRunner existente e recovery durável sem start implícito. A comparação persiste diffs/testes/custos e escolha humana sem merge.
- PASS — campaign preparer + retry explícito: `make quality-full` (Web 131/829, Go + race, format/lint/type/style/build/security; Nexus 319,240 s; Store 107,440 s), build e smoke Maestro em `f803d264`, Go focal, TypeScript, Stylelint, Prettier, contrato 48, mapa (87 source+test/9 source-only/0 unmapped/0 certificados), map tests 4/4, catálogo 36 e diff check.
- Não executamos providers reais nem homologamos UI no app distribuído. Retry exige preview/consentimento renovados e segue pendente de E2E visual. `make docs-verify` reporta três fontes visuais alteradas desde o manifest do SHA `1c048f8d`. A capability permanece partial/pending.
- A2 agora permite pedir cancelamento durante setup DirectSession: antes do start, rollback remove o Agent; durante start, aguarda resultado e faz stop verificado antes do delete; se stop falha, preserva Agent para recovery. Vitest 26/26, E2E UI browser confirma sequência start→stop→delete, Go autentica stop de SessionHost real e confirma cleanup, 390 px sem overflow. Ainda faltam dois perfis reais e app distribuído/exact-SHA; A2 segue parcial.
- Corrigida janela de corrida: start/stop/delete são serializados por Agent. Teste Go demonstra que stop aguarda start pendente e encerra a geração publicada. Validação local: Web 131/833; Go completo + race (Nexus 280,9 s; Store 104,4 s); govulncheck limpo; build concluído. Contrato/mapa (48/96, 87 source+test, 9 source-only, zero unmapped/certificados), testes dos verificadores 9/9 e catálogo 36 passam.
- `make docs-verify` segue bloqueado: manifest sintético antigo desde `1c048f8d` e alterações DirectSession locais sem evidência visual vinculada ao SHA. Não homologado no app distribuído.
- Permanecem P0 A1–A4, A2 real sem órfãos, provider A3/A4, AGY 1/2 elegíveis, Maestro distribuído/plataformas/assinatura e auditoria/aceite 48/48. **NO_GO**.

### Contexto anterior — Comparison Lab sem launcher A/B

- Foi implementada comparação persistida de duas execuções concluídas compatíveis (mesmo projeto/plano/revisão/base), com diffs, resultados de testes/verificação, custos atribuídos ou desconhecidos e decisão humana irreversível. A operação não aplica código nem faz merge.
- Validação de workspaces Nexus, evidência snapshot imutável e proteção HTTP/auth/CSRF foram cobertas por testes. UI foi integrada ao histórico existente do Flow Studio, com i18n PT-BR/EN/ES e Product Tour.
- Limite: ainda não há criação/execução concorrente de duas alternativas A/B. Comparison Lab e capacidade permanecem parciais; E2E visual no SHA distribuído ainda pendente.
- Pendências globais seguem: P0 A1–A4, cancelamento real A2 sem órfãos, provider real aplicável A3/A4, AGY 2/2 contas elegíveis + rotação demonstrada, artefato final Maestro/plataformas/assinatura, auditoria e evidência dos 96 critérios/48 capacidades.
- Estado: **NO_GO**. Registro detalhado: [Comparison Lab](../validation/current/comparison-lab/README.md). Discovery frontend: [FRONTEND-DISCOVERY](../validation/current/comparison-lab/FRONTEND-DISCOVERY.json).

## Continuidade — checkpoint após auditoria A2 — 2026-11-09

- A2 lifecycle concorrente ampliado a Start/Stop/Delete/Recover/SafeApply, mission generation, interactive runtime e continuity handoff; redaction de metadados/snapshots do browser reforçada.
- `make quality-full`, `make build`, smoke Chromium, contrato/mapa, map tests 5/5 e `git diff --check` passaram nesta árvore (Web 131/833, Go completo + race, govulncheck limpo). `make docs-verify` segue bloqueado por manifest stale e arquivos de UI sem evidência exact-SHA.
- Evidence map: 93/96 critérios com refs source+test, 3 source-only, nenhum unmapped ou certificado. design-inspect, live-preview e device-handoff têm gaps semânticos listados no handoff.
- Estado geral NO_GO. Permanecem provider/custo real, A2 perfis/app distribuído, AGY 2/2 elegíveis e rotação, Maestro final assinado/multiplataforma, validação exact-SHA e aceite real 48/48.
- Commit publicado `e7268be6`: E2E Playwright visual de DirectSession passou no bundle do SHA; screenshot real em `DEV/validation/current/direct-session-cancel-e7268be6/`, com harness/provider fixture e status ainda partial.
- Recheck exato do CLI revelou alias Maestro incompatível; atualizei o symlink de perfil para o CLI limpo do checkout `release/1.1.0` e mantive o alvo antigo em backup reversível. Discovery Nexus sem override e o contrato real advice/verification 1.0.0 passaram. Falta pacote oficial assinado e validação no app Nexus distribuído.
- Live-preview protegido localmente em Linux por processo descendente, generation, inode/porta e isolamento de origem via CDP; HTTP externo não recebe hits em teste real. Windows/macOS seguem desativados até adapter equivalente.
- Device-handoff tem lease audit durável e teste com duas sessões HTTP/WebSocket autenticadas no mesmo processo: uma execução autorizada, rejeição do cliente sem lease e persistência pseudônima. Falta device/túnel físico.
- Design-inspect com seleção read-only + envio explícito a Agent do mesmo projeto passou API e E2E, mas a revisão visual identificou o drawer recortando o resultado; correção em progresso. Evidence map segue em 93/96 refs, 3 source-only e zero certificados.
- Não executar `make quality-full` até as correções visuais e os lanes paralelos terminarem. Depois rodar integral, atualizar o mapa e gravar novo SHA sem reportar GO pelas referências estruturais.

## Checkpoint ativo — 2026-11-09

- AGY refresh com escopo real confirmado: 2 contas, 1/2 elegíveis a 5h estrita. Captura sanitizada atualizada sem geração; live round-robin continua pendente.
- Maestro: seleção do alias compatível corrigida; binário Linux do perfil instalado/revalidado em `deaf2802` com backup e hash idêntico ao build. Artefatos oficiais, outras plataformas e assinatura continuam pendentes.
- A4 avançou com opções estruturadas AUTHORITATIVE, claim cercado one-shot e IPC tipado separado do PTY. E2E autenticado com dois subprocessos ACP fixture passou no SHA publicado `deaf2802`, confirmando escolha Alpha sem limpar Beta. `make quality-full`, build e E2E passaram; evidência em `DEV/validation/current/attention-structured-choice/README.md`. Sem provider externo/app distribuído, A4 permanece parcial.
- Mapa de evidências agora referencia o pipeline de escolha e descreve a cobertura como parcial, sem promover nenhum dos 96 critérios; contrato/mapa e testes UI focal passaram.
- Ainda faltam: fechar P0 A1–A4 (A2: dois perfis reais e cancelamento sem órfãos; A3/A4: provider real aplicável, segurança/UX, app distribuído exact-SHA), AGY 2/2 contas elegíveis e rotação provada, Maestro no artefato final, auditoria dos 96 critérios e aceite 48/48, gates de plataforma/assinatura. **NO_GO**.
- A3 agora tem E2E único sem overlay de estado: dois subprocessos ACP → Bridge/SessionHost → Registry → API autenticada → browser Radar → terminais WebSocket dos SessionHosts. `npm --prefix web run test:e2e:attention-radar-process-api-focus` passou.
- Este checkpoint não usa provider externo ou app distribuído; A3 segue parcial/pending. Contrato de 48 capacidades/96 critérios segue sem aceite certificado; GO permanece NO_GO.
- Continuam no escopo: P0 A1–A4, AGY balance live com 2/2 contas elegíveis, integração Maestro no binário final, auditoria assertion-by-assertion, UX visual e gates de plataforma/assinatura/exact-SHA.
- A2 no código `e5d2705d` tem E2E de rollback pré-start com Core real: create → config rejected → DELETE; a seleção de recurso é fixture, e o teste confirma ausência de Agent/runtime residual. Dois perfis reais e cancelamento de execução autenticada seguem abertos. `make quality-full` passou em conteúdo de código idêntico.
- AGY quota foi atualizada sem geração em 2026-11-09: duas contas autenticadas; uma não fornece evidência 5h em nenhum dos dois grupos e a outra fornece ambos. Duas contas registradas, somente uma elegível a `:balance`.

### A3 — atenção estruturada e foco cross-project — 2026-11-08

- Implementada regressão ACP subprocesso → Bridge → SessionHost → Registry: interaction IDs iguais em duas runtimes permanecem isolados; lifecycle é `AUTHORITATIVE`, resposta local `SIGNALLED`/`SUBMITTED`, e só `end_turn` resolve a runtime certa. Teste focal, race x10, vet e gates completos passaram no checkpoint `c850f40e`.
- Playwright `test:e2e:attention-radar-focus` prova que duas runtimes/projetos Nexus criados por API permanecem acionáveis por runtime ID e que o shell correto abre após trocar de projeto. Corrigidos perda de seleção no remount e navegação antes do layout de destino.
- Evidência complementar executada no HEAD publicado: `TestTwoSupervisedACPProcessesAndTwoAuthenticatedHTTPClients` passa com subprocessos ACP fixture e API HTTP real, sem overlay no GET `/api/v1/runtimes`; resposta IPC resolve somente Alpha e Beta permanece bloqueada. Os dois testes ainda não estão combinados no mesmo fluxo browser.
- Limite: o browser E2E sobrescreve estados no GET `/api/v1/runtimes`; o teste sem overlay da API não exercita a UI. Nenhum usa provider externo. A3/capability permanecem partial/pending.
- Validadores: contrato (48 pending), mapa 48/96 (86 refs source+test, 9 source-only, 1 unmapped, zero certificados), map tests 4/4 e catálogo 36 passaram; Web `quality:full` passou (131/825; 6 avisos ESLint preexistentes, 0 erros). Código está em `390a2554`; `docs:capture` renovou 10 capturas sintéticas no source SHA e `make docs-verify` passou (245 Markdown/33 assets).
- Código `390a2554` e refresh documental `ffd5c59f` foram commitados e enviados. Próximo: combinar no mesmo fluxo processo/API sem overlay com Radar/browser e provider real; seguir A2/A4, AGY, distribuição Maestro e auditoria das 48 capacidades. GO continua NO_GO.

### Recheck `follow-agent` — 2026-11-08

- Entrega local adicional: Playwright E2E para pausa/resume e protocolo de lease no AgentTerminal, ligado ao mapa canônico. E2E passou, mas WebSocket provider é simulado; não homologar broker/host, capability ou release por esse teste.
- Checkout no checkpoint: `release/v1.0.0@101dd328`, commit local após rebase de atualização remota; E2E repetido (inclusive pós-rebase), `make quality-full`, `make docs-verify` e verificador do mapa passaram. Push pendente.
- Objetivo ativo permanece fechar P0 Nexus/Maestro e validar 48 capacidades em SHA exato. NO_GO até P0 completos, duas contas AGY elegíveis com rotação live, integração Maestro distribuída, evidência 48/48 e gates de plataforma/assinatura/exact-SHA.

## Continuação corrente — Nexus 1.0 / Maestro — 2026-11-08

- Recheck no SHA `0feb33f1`: E2E fixture first-run, lifecycle 9/9, `make quality-full` e `make docs-verify` passaram. A2 segue parcial por falta de contas reais e cancelamento autenticado sem órfão; NO_GO mantido. Detalhes em `DEV/VERIFY.md`.
- Commit de código `7effc914` adiciona E2E de rollback de setup direto: falha em config resulta em DELETE e zero `/start`; `make quality-full` passou nessa revisão. Fixture não é prova de Core/Wails/provider real, então A2 e GO continuam pendentes.
- Probe AGY recente: 2/2 autenticadas, escopos verificados e quota CACHED/CLI_OUTPUT recente; somente 1/2 tem 5h em todos os grupos. Testes de rotação persistente passam, mas a alternância com duas contas continua NO_GO. Não iniciar geração para forçar elegibilidade.

- Escopo inalterado: fechar P0s, contrato Maestro e homologar as 48 capacidades com evidência real no SHA de release; manter **NO_GO** enquanto houver pendências.
- Checkpoint novo: `follow-agent` passa a anexar AgentTerminal em VIEW_ONLY e só adquire lease pelo botão explícito. Teste focal passou (20 Vitest + 7 auxiliares Node). O mapa registra o critério de pausa/follow como source-only e o de consentimento como parcial. A recaptura sintética remota `f7120e79` foi integrada e `make docs-verify` passou; falta E2E interativo do lease.
- Auditoria A4: respostas stale e guard cross-runtime/projeto agora têm regressão que prova nenhum claim; sessão/CSRF/revogação estão ligadas ao endpoint de atenção no teste de rotas. Mission intervention possui idempotência/restart já coberta. A4 continua parcial por faltar provider E2E e ACL por projeto (single-user).
- Maestro: pacote Node 20 foi alinhado ao checkout `9c9c9eb`; CLI por PATH e teste de interoperabilidade passaram, e o binário Nexus compilado da release reporta contracts v1. O Nexus preinstalado no perfil é antigo e ainda precisa ser substituído/revalidado a partir do SHA final.
- Aceite restante imediato: E2E WebSocket/UI de attach/tecla/revoke/reconnect e controle visual explícito de pausa; depois continuar a auditoria e resolução dos demais P0 e bloqueios de 48 capacidades, Maestro, quota AGY e release.
- Escopo visível classificado como correção interna de consentimento/segurança; sem anúncio/tour novo.

## P0 A1 — capability evidence contract — 2026-11-08

- Test transversal adicionado: toda capability booleana legada de cada driver registrado deve ser igual a `EffectiveCapabilities.ToBooleanCaps()` (`SUPPORTED && tested`).
- Verificações passam: pacote `internal/control/driver`, catálogo de 48 (estrutura, ainda pending), catálogo de produto de 36 mappings e `make quality`.
- Criado `docs/reference/agent-workspace-v1-evidence-map.json`: 48 capacidades/96 critérios, com referências estruturais e status `unverified`; 88 critérios têm testes candidatos e 8 permanecem source-only. `node scripts/verify-agent-workspace-evidence-map.mjs` e testes do verificador garantem sincronia com o contrato, paths existentes e bloqueio a certificação implícita.
- A1 permanece parcial até revisão semântica de cada assertion candidata, cobertura dos oito source-only e reconciliação de claims sem declarar certificação. Próximo passo: auditar os vínculos do mapa e implementar/cobrir os gaps reais, mantendo `verification: pending`.
- Auditoria em `terminal-studio`: E2E browser cria shell supervisionado e passa identidade runtime/superfície/.xterm sem relaunch por abas de produto; teste Go cobre resize do segundo cliente. E2E, mapa 4/4, `docs-verify` e `quality-full` passaram no worktree baseado em `c03f9ffa`. Falta provider IA, navegação split/tab de PTYs, scrollback no reconnect e runner Windows/ConPTY. Esta capacidade permanece pending.

## P0 A1 — auditoria semântica seguinte: agent-command-center — 2026-11-08

- Corrigir vínculos candidatos que não testavam o aceite. A regressão `TestAgentApplicationServiceListScopesProjectAndProjectsEffectiveRuntimeState` verifica o `AgentApplicationService.List` real, escopo do projeto, estado RECOVERABLE para runtime morto e preservação de COMPLETED persistido.
- PASS — teste Go direcionado; `node scripts/verify-agent-workspace-evidence-map.mjs` (48/96, nenhum aceite certificado); testes do verificador (4/4); `git diff --check`.
- Gap aberto: não há teste de UI para cartões e seleção direta; os estados awaiting/error/completion não foram provados chegando aos cards por fluxo estruturado sem heurística PTY, e COMPLETED não é estado tipado de Agent. Capability continua pending/NO_GO.
- `review-studio` também auditado: os testes existentes cobrem ledger e pipeline fake, mas não a superfície workspace nem autorização explícita para aplicar mudanças; mapa marca cobertura parcial e capability continua pending.
- `browser-studio` auditado: existem regressões úteis para takeover/grants/escopo e teste de helpers da UI; não há prova de composição terminal/diff/Inspector nem de fluxo CDP/MCP com isolamento end-to-end. Mapa marca cobertura parcial.
- `comparison-lab` auditado: só há worktree isolada e integração de pacotes paralelos, sem alternativas concorrentes, comparador ou decisão humana. Critério comparador foi marcado `unmapped` em vez de associar testes de review/worktree que não o provam.
- `remote-companion` auditado: testes cobrem túnel/convite, notificação deduplicada e handover de lease em host. **Atualização 2026-11-21**: o fluxo mobile e a troca de dispositivo com revogação passaram a ter E2E automatizado em túnel público real (`npm --prefix web run test:e2e:remote-access` — pareamento em 390px, papéis, registro de dispositivos, revogação isolada). Segue pendente o ensaio em aparelho físico, o Mobile Inbox/terminal no app distribuído e o aceite no SHA publicado.
- `mission-observatory` auditado: UI e backend cobrem leitura/evidência e controle do Nexus; a identidade do owner é implícita, não há `ExecutionOwner` no MissionRun, e não há roteamento testado de mutações/retry/cancel entre Nexus e Maestro.
- `smart-layouts` auditado: geometria/persistência/foco/splits têm testes; presets não fazem spawn. “Sugestão por atividade” ainda não está implementada e a restauração não tem E2E completo após reload.
- `workspace-snapshots` auditado: persistência v4 por projeto e export/import existem, mas sem histórico nomeado. Dedupe e ausência de start no host são código, porém falta cenário real de restore com runtime morto/ativo e zero relaunch.
- `agent-groups` auditado: agrupamento de execução via MissionTeam é apenas pipeline interno; entidade/UX de group não localizada. AgentsSurface tem filtro e busca, sem reordenação; critério fica source-only sem teste.
- `quick-switcher` auditado: busca contextual e registry de atalhos têm cobertura de unidade, mas faltam assembly real da lista, ciclo de foco do dialog e E2E mobile/desktop.
- Próximo: continuar a revisão semântica do mapa e priorizar P0 sem cobertura. Não declarar GO sem homologação de capabilities no SHA final e gates externos.

## P0 A2 — onboarding first-run

- E2E first-run fixture passou no SHA `59d1936a` para importação, conexão rápida e atualização da lista em Usage / Accounts.
- Limites: endpoints/provider foram simulados; faltam dois perfis reais isolados, login/autenticação real e cancelamento validado sem Agent/PTY órfão. A2 não está fechado.

## P0 A3 — atenção e proveniência

- Removida a transição otimista de `needs_user` para `working` acionada apenas por input terminal. Perguntas de PTY permanecem até nova saída observada; estados nativos/estruturados mantêm sua própria fonte.
- Regressões dirigidas, `go vet`, `make quality-full` e `make docs-verify` passam no worktree baseado em `82aaaae9`, incluindo teste de perguntas idênticas simultâneas isoladas por runtime. A3 continua parcial para reconciliação estruturada completa; A4 permanece aberto para retry/autorização/revogação/stale/cross-project.

## Continuidade ativa — hard gate de quota 5h no AGY balance — 2026-11-08

- Escopo original permanece: fechar Nexus 1.0 + Maestro, P0s e aceite exact-SHA para as 48 capacidades. Sem reduzir o objetivo e sem declarar GO por testes isolados.
- AGY `:balance`/`:auto` só pode alternar entre perfis com snapshot LIVE/CACHED recente, atribuível, fonte declarada e Remaining 5h medido para todos os grupos de modelo presentes. Perfil sem essa prova é inelegível; erro lista a razão por conta. Outros providers preservam o contrato anterior.
- Testes focados, `go vet` e `make quality` passaram no código `c5a31c41` e HEAD documental `337f7dfb`; ambos foram enviados à release.
- PASS — após refresh por `/quota`, 2 contas produziram LIVE/CLI_OUTPUT; captura sanitizada confirma que o próprio CLI omite rótulos 5h em uma conta. Dry-run em state isolado: 1 elegível/2 candidatos, selecionado=true; sem geração.
- Uma inspeção anterior de snapshots sem refresh resultou 0/2 elegíveis; não há duas contas elegíveis para alternar. Próxima aceitação: comparar entitlement/resposta upstream das contas via `/quota` e metadados não secretos; só demonstrar rotação quando ambas fornecerem evidência 5h atual. Estado geral continua **NO_GO**.

## Continuidade confirmada — 2026-11-08

- O objetivo continua sendo atingir GO real para Nexus 1.0, ponte com Maestro e as 48 capacidades. Estado corrente NO_GO; não converter implementação parcial em homologação.
- Diagnóstico real do balanceamento: existem dois perfis AGY autenticados no host; quota live atual foi obtida para um, mas só com janelas semanais, enquanto o segundo tem quota UNKNOWN/cache vencido. Não executar chamada de modelo para forçar a seleção; corrigir cobertura do probe/eligibilidade e repetir a homologação.
- Maestro `release/1.1.0@9c9c9eb`: suíte completa PASS (1.369/0 failures/4 skipped), `npm run validate` e validação pública PASS. CLI publica capabilities/advice/verification v1.
- O último SHA com mudança funcional Nexus, `39fe7257`, negocia/valida esses contratos e expõe verification autenticada; `make quality` integral e interoperação Go→CLI Maestro real passaram no SHA exato `9291a49f`.
- Próximas entregas: repetir quality no SHA documental final; E2E AGY com duas contas e quota real; executar/evidenciar P0s de todas as ondas; registrar aceite/evidência exata para cada uma das 48; gates visuais, plataformas e distribuição aplicáveis.
- Manter tudo em `release/v1.0.0`. O ledger será publicado antes do recheck final. Não declarar GO até validar o candidato final e dependências externas com evidência real.

## Escopo ativo — fechamento Nexus 1.0 e Maestro — 2026-11-06

- Fechar os P0 definidos em `docs/strategy/ACTION_PLAN_2026-10-28.md` e o contrato canônico `docs/reference/agent-workspace-v1.json`.
- Validar as 48 capacidades individualmente contra aceites e evidências do SHA corrente; manter `BLOCKED/UNVERIFIED` quando depender de provider real, segundo cliente, runner/plataforma ou conta externa.
- Completar o contrato Nexus↔Maestro como dependência independente e opt-in, com ownership único de execução e memória, versão/capabilities verificadas, migração/backfill idempotente, rollback e modo degradado funcional.
- Execução somente em `release/v1.0.0`; preservar as alterações locais existentes e não criar branch/commit/push automaticamente.
- Aceite final exige evidência executável no SHA exato, sem afirmar GO com mocks, status estático ou documentação apenas. Estado inicial: matriz oficial registra 48 `releaseRequired`, todos com `verification: pending`; ver handoff e verify atuais.
- Checkpoint 2026-11-06: fechada a projeção booleana de capability não testada; contratos read-only `capabilities --json` e `skills list --json` adicionados ao checkout Maestro 1.1.0 e validação de availability endurecida no Nexus. Advice/verificação canônicos ainda ausentes no Maestro, portanto a integração segue parcial e NO_GO.
- Escopo adicionado pelo maestro 2026-11-06: balanceamento round-robin persistente entre perfis elegíveis, via `nexus <provider>:balance` e alias `:auto`; respeitar gates de quota/autenticação/cooldown e manter `:<perfil>` explícito fixo. Ver `docs/account-selection.pt-BR.md`.
- Checkpoint 2026-11-06: implementação local do round-robin persistente concluída; `go test`/`-race`, `go vet`, cross-compile Windows do scheduler e `git diff --check` passam. Homologação com duas contas AGY autenticadas e quota real de 5h ainda pendente; não conta como evidência para fechar a capability ou liberar GO.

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
- Importação host real: Gemini foi copiado para um perfil único, autenticado e padrão; reimportação não duplica. O perfil informa `Session needs refresh`; Claude não tem tokens reutilizáveis (`NO_SESSION`). Nenhuma chamada de modelo foi feita. Evidência: `DEV/validation/linux-100-2026-10-25/PROVIDER_SESSION_IMPORT_VALIDATION.md`.
- Estado atual: **NO_GO_LINUX — 169 PASS / 1 FAIL / 21 BLOCKED / 0 NOT_RUN (191)**. Permanecem pendentes release estável/assinatura e SHA imutável, handoff/continuidade com provedores além do smoke direto Codex, preview P5 na janela Wails, alpha/foco/múltiplos monitores e GPU/compositor Wayland.

## Critério ativo do mascote

A apresentação `Mascote` é o NEX único; não criar modo, componente ou renderer Companion 2D. Preservar acessibilidade, movimento reduzido e estados de atenção reais. Evidência do escopo e limites nativos: `DEV/validation/linux-100-2026-10-25/MASCOT_VALIDATION.md`.

## Recheck atual — 2026-10-26

Cinco suítes HUD passaram (33/33), junto com a verificação da arte oficial e o E2E HUD. Wails/Xvfb no binário corrente abriu um NEX em 224×158 e o clique mostrou os controles; screenshots/log preservados. O smoke direto Codex pelo CLI Nexus passou em execução efêmera/read-only; sem stdout bruto preservado, como explicitado no registro. Resultado global segue NO_GO_LINUX por gates de release, provider/handoff, P5 Wails e Wayland/alpha/GPU.

## Continuidade — DIRECT atômico até WorkPlan/MissionRunner e mascote NEX único — 2026-10-26

- HEAD/base local e remoto `release/v1.0.0@7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay fonte `ab5629f56e014719c0ce89c88b16b986f5bb0da8c310baac9fa079370140da5c` (1.428 arquivos; manifesto `DEV/validation/linux-100-2026-10-25/logs/source-provenance-p5-direct-atomic-mission-2026-10-26.txt`). Worktree compartilhada permanece modificada; sem commit/push.
- O produto mantém um único NEX. `companionModel`/teste e a preferência antiga de movimento como gravação canônica estão removidos; só existe o caminho `NexusHud → GuardianMascot → NexPixelSprite`. Barra/Mascote/Bandeja são apresentações do mesmo HUD. Não existe modo/renderer Companion 2D.
- PASS: cinco suítes Vitest focadas (33/33), `bun run art:nex:check` e `bun run test:e2e:hud` (repetido com TMPDIR/GOCACHE isolados após `/tmp` cheio); smoke nativo Wails/Xvfb 224×158 mostra um NEX e clique abre controles. Evidências em `DEV/validation/linux-100-2026-10-25/MASCOT_VALIDATION.md` e nos logs `mascot-scope-*` da pasta `logs/`. Xvfb não comprova alpha/Wayland.
- PASS P5-009: pedido DIRECT explicitamente promovido → WorkPlan de uma etapa → admissão → MissionRunner `COMPLETED_VERIFIED`; uma execução de fixture, `go test ./...` em worktree temporária e duas entradas de evidência durável (pacote/global). Repetição `-race -count=3`, `go vet ./internal/nexus` e suíte completa `go test -count=1 ./internal/nexus` passaram. Isso não é handoff de provider real nem E2E Browser/Wails; P5 continua parcial.
- Matriz agora: **NO_GO_LINUX — 145 PASS / 1 FAIL / 18 BLOCKED / 4 NOT_RUN (168)**. Motivos pendentes incluem release estável/proveniência congelada, Wayland alpha/GPU, handoff externo autenticado, updater oficial e soak/inspeção final.
- Relatório: `DEV/validation/linux-100-2026-10-25/LINUX_HOMOLOGATION_REPORT.md`.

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

## Estado corrente — homologação Linux e NEX único — 2026-10-26

Branch/base local/remota `release/v1.0.0@7a04f1b4cf5950b97b4ea1e156dda31ac513823b`; overlay atual `751cfc1a160c38d950ac5b9807e1febb9746d03981c861c722e5bd965e1ef012` (1.428 fontes; manifesto conferido). Worktree modificada, sem commit imutável. O produto tem um único NEX, sem modo/renderer Companion 2D. Desktop e HUD Wails atuais passaram em Xvfb; Desktop/Core HTTP 200 e importação 0/0/5/1/0 em HOME isolado; HUD mostrou um NEX e controles após clique. Alpha Wayland permanece BLOCKED. FIX-029 eliminou os advisories reportados pelo Bun após atualização do Vitest/lockfile; `quality:full` passou com 109 arquivos/675 testes/build. Resultado: **NO_GO_LINUX — 139 PASS / 1 FAIL / 18 BLOCKED / 4 NOT_RUN (162)**. REL-001, idle acelerado, evento externo real, alpha e proveniência congelada permanecem em aberto; soak P9 continua ativo. Ver `DEV/validation/linux-100-2026-10-25/LINUX_HOMOLOGATION_REPORT.md`, `MASCOT_VALIDATION.md` e `SECURITY_VALIDATION.md`.

## Snapshot histórico anterior — homologação Linux e mascote único — 2026-10-25 (UTC 26/10)

Nesse snapshot histórico, o estado no overlay `391c5718b3f2cd494fb4fa0e6a9fae6f03a618c002155258a59b7e7e83f27459` (1.428 fontes; base local/remota `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`); worktree modificada e não congelada. **NO_GO_LINUX — 137 PASS / 1 FAIL / 20 BLOCKED / 4 NOT_RUN (162)**. O contrato do produto é um NEX único; PR #55/Companion 2D está fechada e fora do escopo. `quality:full` passou com 109 arquivos/675 testes/build; 32 testes focados do mascote e `art:nex:check` passaram; Wails real sob Xvfb mostrou um NEX. FIX-028 removeu `nx-spin-slow` do indicador de update; no Wails/Xvfb o WebKit principal mediu 196,1% no baseline e 107,8% pós-fix por 20 s; delta direcional, pois eram três processos WebKit no baseline e um no reteste. NR-010 continua BLOCKED porque resta CPU alta e a VM não tem aceleração 3D/perfilador permitido. O soak P9 de 8 h está ativo. REL-001 segue FAIL (sem release estável v1.0.0); alpha/interação Wayland no host, atenção de agente real, provider externo, assinatura/update oficial e proveniência imutável seguem com gates abertos. Evidência: `DEV/validation/linux-100-2026-10-25/MASCOT_VALIDATION.md`, `TEST_MATRIX.md` e `LINUX_HOMOLOGATION_REPORT.md`.

## Snapshot histórico do reteste P7 — 2026-10-25

Branch `release/v1.0.0`; HEAD remoto confirmado `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`. Um único mascote NEX é o contrato: `GuardianMascot` renderiza `NexPixelSprite`; Barra/Mascote/Bandeja são apresentações do HUD. Não existe segundo mascote ou modo Companion 2D integrado para remover.

Overlay histórico P7: `bb575423508a0c773580804a476b0888ff2449135045a74f80aa6efaffedc6e1` (1.421 fontes; HEAD local/remoto `7a04f1b4cf5950b97b4ea1e156dda31ac513823b`). Mascote permanece NEX único; nenhum modo Companion 2D separado existe. P3 implementou outbox/retry/recovery; P4 passou bounds/redaction/freshness/symlink e E2E de grounding; P5 Composer→WorkPlan passou com 2 clarificações/5 etapas; P6 passou matching/fallback/proveniência, identidade efêmera, persistência e cleanup em fixtures. Go nexus/control, race focado x5 e vet passaram; AGY real retornou READY em um perfil e HTTP 429 esperado no perfil sem quota. OpenCode não produziu resposta verificável em 90 s. `ai-cli` permanece ausente. P2 e handoffs P7 live/P8/P9 continuam abertos. Full Go race passou. `NO_GO_LINUX`: 97 PASS / 1 FAIL / 15 BLOCKED / 5 NOT_RUN (118).

**P3 — notificações:** concluído em código e testes; relatório `DEV/validation/linux-100-2026-10-25/MISSION_NOTIFICATIONS_VALIDATION.md`.
**P4 — Project Intelligence:** implementado; E2E determinística passou. Integração real `ai-cli` está BLOCKED por ausência do executável. Relatório `DEV/validation/linux-100-2026-10-25/PROJECT_INTELLIGENCE_VALIDATION.md`.
**P5 — Composer/WorkPlan:** spine E2E passou depois de aguardar resposta do finalize. **P6 — Agents/recursos:** regressões determinísticas de fallback, identidade e lifecycle passaram. **P7 — runtime:** race integral e PTY/lease passaram; handoff same/cross-provider permanece BLOCKED. P2/P8/P9 permanecem abertos.

**Follow-up P1, 2026-10-25:** P1 COMPLETE no overlay `ddad56697609de1374cdede949e794316e3263357b052f745defb64f11a4be5b` (1.412 fontes). O E2E HTTP autenticado → decisão/outbox durável → restart → exatamente uma retomada verificada passou 10 vezes e 5 vezes com race. Relatório/logs em `DEV/validation/linux-100-2026-10-25/P1_INTERVENTION_VALIDATION.md`. P2–P9 e gates de release continuam abertos; resultado global `NO_GO_LINUX`. O mascote permanece um NEX único, sem modo Companion 2D.

**Base da campanha FIX-012 (histórica):** branch `release/v1.0.0`, HEAD então consultado `bf6adf0c80ac3531d7291844512a14a017ab0002`, versão `1.0.0-beta.10`. O overlay daquele registro foi `516b706a2c3cdca1a6d76200833a785186063350fa4d41db4494fcb67bdb7f7a` (1.404 fontes); o HEAD remoto foi atualizado no follow-up acima.

**Veredito daquela campanha:** `NO_GO_LINUX` — 63 PASS / 1 FAIL / 12 BLOCKED / 5 NOT_RUN (81 casos). A contagem atual está no follow-up no topo e no relatório canônico `DEV/validation/linux-100-2026-10-25/LINUX_HOMOLOGATION_REPORT.md`.

**Contrato do mascote:** um NEX único, bem acabado e funcional. Não existe personagem, renderer ou modo Companion 2D no checkout atual. `NexusHud` usa `GuardianMascot`/`NexPixelSprite`; Barra, Mascote e Bandeja são apresentações do HUD. Atenção e humor são estados do mesmo mascote. A regressão focada passou 25/25, e a captura nativa mostra um NEX. A PR #55 propunha uma implementação Companion separada; foi fechada em 2026-10-25 e está fora do escopo.

**Estado de verificação:** Os gates anteriores de Go quality-full com race/security e frontend 106 arquivos/664 testes passaram; CLI/Desktop/HUD AMD64, snapshot GoReleaser e instalação DEB isolada foram validados. Após FIX-012, os testes do popover e race passaram, o HUD nativo passou três ciclos sem critical GDK, os testes do mascote passaram 25/25 e a captura mostra apenas o NEX único. Uma Mission real DIRECT terminou `COMPLETED_VERIFIED`. O Desktop final importou quatro sessões e as reconheceu após reinício; a regressão do timeout lento passou. FIX-006 corrigiu e validou visualmente as abas PTY divididas; FIX-011 anexa o terminal existente pelo `runtime_id`. Input nativo nos dois shells segue BLOCKED. HUD e Desktop iniciaram em Wayland direto; controles funcionais do HUD passaram. Balão/adiamento nativos passaram com fixture local, mas a ligação de atenção real a agente, roteamento completo, continuidade, skills, teclado/foco/movimento Wayland, transparência alpha e updater assinado continuam bloqueados/não executados.

**Follow-up PR #57/#58 — 2026-10-25:** integração local automatizada passou `make quality-full` (frontend 105/660, Go/race, `govulncheck`), 7/7 geometrias Chromium, build CLI/Desktop/HUD AMD64 e inicialização real Desktop+HUD em XWayland e Wayland direto. A regressão nativa posterior corrigiu a sobreposição dos nomes PTY em duas sessões; input split e navegação nativa de worktree continuam pendentes. Fingerprint do follow-up #57/#58: `a6be83416651b6cdb4e0cb77a8c0448c17708d19e4c3b8d6f7e41bb8a5ad0b0a`; overlay posterior FIX-009: `dac0d00b8410f70ed02c8b4c324780349655fed8f7e580d1944da1ec3eaecefa`. Detalhes em `DEV/validation/linux-100-2026-10-25/PR578_FOLLOWUP.md`. PRs #57/#58 continuam Draft. Overlay sem commit, nenhum SHA imutável; `NO_GO_LINUX` permanece.

**Follow-up PR #61 — 2026-10-25:** a busca do portal falhava porque o plugin indexava a rota padrão `/docs`, enquanto o preset publica documentos em `/`. `docsRouteBasePath: ["/"]` gerou o índice; build estático, busca Playwright por Terminais, catálogo de 100 páginas e auditoria npm (0 vulnerabilidades) passaram. A PR permanece Draft. Evidências: `DEV/validation/linux-100-2026-10-25/PR61_DOCS_SITE_VALIDATION.md`.

**Direção confirmada do mascote:** não desenvolver Companion 2D nem um segundo personagem. A apresentação `MASCOT` mostra o único NEX; estado/atenção pertence ao mesmo modelo visual. PR #55 está `CLOSED`.

---

## Continuidade — compilar/instalar HEAD remoto mais recente — 2026-10-23 13:56 UTC

`release/v1.0.0` avançou por fast-forward até `9929bef2070a95672a3af8381c09cffbfbe36711` (commits `689fa3e2` e `9929bef2`). `make build build-desktop build-hud` compilou CLI, Desktop e HUD sobre a árvore com alterações locais preservadas. Instalados atomicamente em `~/.local/bin` e no `~/.local/share/ai-manager/profiles/codex/kivergmail/home/.local/bin`; `nexus version --json` confirma `1.0.0-beta.10`, commit `9929bef2`, Linux AMD64. Hashes: CLI `fb24d4d05769032621e0cb926fa52152016c0f88183dcc5513d34a6d14f78310`, Desktop `a12d8ad2a576a0f99c7013bbe463729d2d4fe37f6827fe3b864b159616412320`, HUD `597a5101c4cf0a85edbff0e6259a020d824f2045a542f1ee25445e511f8acad1`. Backups em `~/.local/state/ai-manager/nexus-update-backups/20261023T135607Z`. A atualização compilou; reinício dos seis runtimes e do serviço web com executáveis novos ainda está pendente nesta passagem.

# Especificação ativa: IAPro Nexus — Implementação Completa Web + Desktop Multiplataforma

## Contrato de mascote reafirmado — 2026-10-25

O produto tem um único NEX, sem um personagem ou modo Companion 2D separado. Barra/Mascote/Bandeja são apresentações do mesmo HUD; preservar a apresentação Mascote, que renderiza o NEX. No overlay `2c23ebb0…`, 29 testes em cinco suítes, verificação da arte, E2E HUD Chromium e três capturas nativas Wails/XWayland confirmam o renderer único. Alpha Wayland e atenção de agente real seguem pendentes. Ver `DEV/validation/linux-100-2026-10-25/MASCOT_VALIDATION.md`.

## Registro da matriz base — 2026-10-25 (superado pelo follow-up nativo acima)

O HEAD local e remoto consultado é bf6adf0c80ac3531d7291844512a14a017ab0002; VERSION permanece 1.0.0-beta.10. A árvore está modificada. O Desktop da última revalidação foi compilado com overlay fingerprint 825800ba46bab26ac692a8cc5f8cfc82f64ed474cf36459a672d09943c85b62b (1.399 arquivos), mas ainda não é um SHA Git limpo e imutável.

**Resultado da matriz base, atualizado nos follow-ups:** 41 PASS / 1 FAIL / 9 BLOCKED / 9 NOT_RUN (60 casos). O resultado corrente é 48 PASS / 1 FAIL / 11 BLOCKED / 7 NOT_RUN (67 casos). O produto tem um mascote NEX, sem personagem/modo Companion 2D.

**Contrato do mascote:** o produto tem um único mascote NEX. Personagem e modo Companion 2D não fazem parte do escopo. Barra e Bandeja são apresentações do HUD. O modelo de atenção pertence ao NEX único.

Evidências: relatório, matriz e resumo em DEV/validation/linux-100-2026-10-25/.

### Registro histórico substituído — homologação de 2026-10-23

## Estado atualizado — homologação Linux, build e instalação — 2026-10-23

O `release/v1.0.0` consultado está em `bf6adf0c80ac3531d7291844512a14a017ab0002`; `VERSION` permanece `1.0.0-beta.10`. CLI, Desktop e HUD foram compilados com Go 1.26.10, instalados nas duas raízes do usuário e os processos ativos foram reiniciados. Hosts, Web, Desktop e HUD carregam binários com os hashes instalados; health do Web e Core Desktop = HTTP 200. Gates Go/Web passam (99 arquivos / 612 testes), mas há E2Es Composer falhos e cobertura nativa incompleta.

**Registro histórico, substituído em 2026-10-25:** a avaliação daquela data chamava o NEX de Guardian e tratava a PR #55 como requisito. A direção vigente é um mascote NEX único, sem Companion 2D. Matriz histórica: 30 PASS / 7 FAIL / 6 BLOCKED / 12 NOT_RUN. Relatório daquela execução: `DEV/validation/linux-100-2026-10-23/LINUX_HOMOLOGATION_REPORT.md`; para o estado atual, use a homologação de 2026-10-25 no início deste documento.

## Follow-up ativo — configuração de provedores no primeiro acesso — 2026-10-22

O cartão **Ambiente de execução** deve tentar reaproveitar sessões autenticadas locais reconhecidas antes de encaminhar o usuário para novo login. Aceite implementado: ação explícita na tela; importação somente de formatos file-backed suportados para perfis Nexus isolados; nenhum overwrite; origem intacta; resumo de resultado; fluxo manual como fallback; API protegida por CSRF; regressões Go/Web. No diálogo de conta, o comando padrão não deve repetir o nome do provedor: `nexus login codex` resolve ao perfil Codex padrão; perfis nomeados continuam explícitos.

Implementado para Codex, Claude, Gemini, AGY e OpenCode. Cursor continua `UNSUPPORTED` no adaptador atual. O comando de login duplicado foi corrigido e `make quality`, vet, race focado, build Wails e startup nativo passaram. **Validação pendente:** abrir o cartão e clicar na janela Wails nativa, porque GNOME Wayland bloqueou screenshot e controle nesta sessão. Dossiê: `DEV/validation/linux-100-2026-10-22/SESSION_IMPORT_FOLLOWUP.md`. O veredito exact-SHA da release permanece `NO_GO_LINUX`.

## Homologação Linux 1.0.0 — estado observado 2026-10-22

`release/v1.0.0` está em `f62fdec0c571ac6a19a904164d3f580799da6bf3` no remoto e na cópia de homologação. `VERSION` ainda reporta `1.0.0-beta.10`. Decisão independente: **NO_GO_LINUX**. A branch não integra o Nexus Companion 2D da PR #55 (só Guardian antigo); release estável assinada não existe; cinco suítes browser E2E falham; Wayland bloqueou screenshots e input da janela nativa. Build/execução real Linux passaram, mas não completam esses gates. Correções permanecem locais, não commitadas, em `DEV/validation/linux-100-2026-10-22/FIXES.patch`; SHA-256 `5557c3bccf606baffcdc8e3db1e44c7cd423d0da570baf69f9acb8744d749b10`. Matriz e evidências estão no diretório de validação. Este estado substitui os snapshots históricos subsequentes deste arquivo; a fonte de verdade da campanha é o SHA e o relatório ligados acima. O documento de reconciliação anterior em `DEV/validation/NEXUS_100_BRANCH_COMPANION_RECONCILIATION_20261022.md` é uma fotografia do SHA `9ff1889`, enquanto a confirmação atual foi refeita no HEAD `f62fdec0`.

---


## Estado atualizado — sincronização 1.0/1.1 e branches — 2026-10-22

`release/v1.1.0` = `c01cd04a`, com o hardening da 1.0 incorporado via PR #60. O sync também restaurou a buildabilidade da 1.1 (bloco `var` corrompido em `project_manifest.go`, `strings.ValidUTF8` inexistente, IPv6 entre colchetes no SSH bridge, literais quebrados em testes e `registeredAccountScope` faltando). `release/v1.0.0` = `0ac9d8ed` (docs-only sobre `f789db63`).

Registro histórico de 2026-10-22: PRs #59 (fix HUD, mergeable, aguardando review/homologação), #57 e #58 (sincronizados com a 1.0, ainda draft; o check "Sanitize self-hosted workspace" fica `queued`), #55 (Companion 1.1, retargetado para 1.1; merge bloqueado por conflito de arquitetura com o Guardian Mascot da 1.0). O estado atual da PR #55 é `CLOSED`, após a decisão do produto de manter apenas o NEX. `fix/beta8-manual-opaque-quota` não está na 1.0 e o PR #52 foi fechado sem merge; destino pendente. Veredito de release permanece `NO_GO_WINDOWS` naquele snapshot.

## Estado atualizado — popup independente/Mascote controlável @ f789db63 — 2026-10-22

`release/v1.0.0` em `f789db63` (código). O modo Mascote deixou de ser inalcançável: o popup independente virou preferência persistida (`HUDWindowState.DetachedPopover`) com toggle no painel do HUD (`Popup independente: Sim/Não`), aplicado em runtime sem reiniciar (segunda janela criada sob demanda; ao habilitar a cápsula volta ao tamanho compacto; ao desabilitar restaura BAR e o painel inline). Evidência real em `DEV/validation/mascot-toggle-f789db63/homologation/RESULT.json` (`PASS`, duas sessões com reinício).

Gates: `gofmt`, `go vet`, `go test -count=1 ./...` (Go 1.26.10), Web quality 97/599, build Web e build HUD. HUD SHA-256 `1f3ced07...7929de`.

Pendências inalteradas: click-through do popover destacado, confirmação visual humana, instalador assinado, 4 gates `NOT_RUN`, Codex interativo e matriz cross-platform. Veredito de release: `NO_GO_WINDOWS`. Relatório: `DEV/validation/mascot-toggle-f789db63/HOMOLOGATION.md`.

## Estado atualizado — click-through do HUD corrigido @ 047f4348 — 2026-10-21

`release/v1.0.0` em `047f4348` (código). O click-through do HUD foi corrigido: o renderer reporta as regiões interativas (`data-hud-panel`) e um watcher nativo de 30 ms alterna `WS_EX_TRANSPARENT` só fora delas, com fail-open. Evidência real: `CLICK_THROUGH=PASS` (canto transparente atravessa para `Nexus ClickTarget`, cápsula continua interativa) em `DEV/validation/local-hud-047f4348/click-through-official/RESULT.json`.

Gates: `gofmt`, `go vet`, `go test ./...` (Go 1.26.10), Web quality 97/598, `docs-verify` 192/33, HUD 20/20 (`PASS_FUNCTIONAL_PENDING_VISUAL`). HUD SHA-256 `19c5e299...a1e6a5`.

Pendências inalteradas: instalador assinado, 4 gates `NOT_RUN`, Codex interativo, matriz cross-platform, click-through do popover destacado e confirmação visual humana. Veredito de release: `NO_GO_WINDOWS`. Relatório: `DEV/validation/local-hud-047f4348/HOMOLOGATION.md`.


## Estado atualizado — homologação Windows 7d92b942 — 2026-10-21

`release/v1.0.0` em `42a6971b` (docs-only); código homologado `7d92b942`. PR #54 integrado (`c3c518ce`, head `3e140c52`). Gates verdes: `docs-verify` 192/33, contrato de versão, `gofmt`, `go vet`, `go test ./...` (Go 1.26.10), Web quality 96/593, builds Web/HUD e certificação oficial 9 PASS.

HUD nativo: 20/20 ciclos em janela única e 20/20 em popover destacado; visual carregado sem clipping. **Click-through FAIL**: a área transparente consome o clique em vez de repassá-lo à janela atrás — `docs/product/hud-native-visual-homologation.md` classifica isso como NO_GO.

Pendências externas: certificado Authenticode (`native-signing` com 0 secrets), NSIS/`signtool`, sessão Codex real, 4–5 contas autenticadas e desktop first-run manual. Veredito permanece `NO_GO_WINDOWS`. Relatório: `DEV/validation/local-hud-7d92b942/HOMOLOGATION.md`.

## Estado atualizado — homologação beta.10 — 2026-10-17

HEAD local `984c2b0fdbd7b4c4b4917c9de7f1a4d2a60a4b17` na `release/v1.0.0`; remoto `6552f3d0b834`. Três commits de remediação locais, sem push. Temp curto corrigiu os erros de worktree Git; suíte Go integral passou em 414,8s, exit 0. Golangci-lint pinned v2.12.2 passou em 5 min. Ainda faltam refresh oficial no SHA final, harness clean exact-SHA, NSIS, assinatura, Codex interativo, HUD e demais evidências externas. Veredito continua `NO_GO_WINDOWS`.
## Slice concluído — HUD nativo arraste/tamanhos — 2026-10-21

Worktree `C:\Dev\nexus-hud-validation`, base `f6098b8c684a97bf7e8e56804109ca491c78cfa2`, sem commit/push. Entregue: alça de arraste nativa de 24 px (clique do corpo preservado), movimento por setas e presets persistentes `compact`/`comfortable`/`large`, com primeiro paint corrigido.

Aceite final no rebuild `nexus-hud-diag-v4.exe` (SHA-256 `ae64668c…`): `npm run quality` PASS (93 arquivos/578 testes), `go vet`/`go test ./internal/desktop/...` PASS, presets e arraste medidos por UI Automation em Windows 11 `10.0.26200` (`-132,-88` px), reinício em `220×60` na posição persistida. Relatório: `DEV/validation/local-hud-f6098b8c/native-hud-drag-size/REPORT.md`. Linux/macOS `NOT_TESTED`; `docs-verify` `BLOCKED` por alterações visuais não commitadas. O slice **não** altera o veredito `NO_GO_WINDOWS` nem autoriza tag/release.

## Contexto de ambiente — PR #54 instalado no host — 2026-10-21

`%LOCALAPPDATA%\Programs\IAPro Nexus\nexus.exe` e `ai.exe` correspondem ao head do PR #54 (`3e140c52`, SHA-256 `4cb4a311…`), aprovado no GitHub e sem merge local. O `nexus-hud.exe` instalado não foi trocado; o slice de HUD permanece isolado em `.tmp/homolog/bin/nexus-hud-diag-v4.exe`.

## Contrato ativo — remediação/homologação Windows beta.10 — 2026-10-17

Escopo corrente é o plano `DEV/validation/current/WINDOWS_BETA10_CODEX_LOCAL_REMEDIATION_20261016.md`.
Checkout de homologação somente em D:, branch `release/v1.0.0`, HEAD-base
`5d5aea9211b5154e96b036c519a61de9723593b1`; remoto observado em `6552f3d0`.
Não usar `-SkipDesktop`/`-AllowDirty`, não alterar dados/perfis reais, não
consumir APIs pagas, não publicar nem criar assinatura/tag.

Estado verificável atual: frontend quality completo passou no worktree posterior
(89 arquivos/553 testes), testes direcionados terminal/control, interop,
version contract, fixtures offline release/update/uninstaller passaram. Gate
principal Go falhou pelo timeout padrão de 10 min da package `internal/nexus`;
golangci-lint falhou pelo timeout de loader em duas tentativas. Um teste a11y
falhou no SHA-base e passou três vezes após sincronização limitada de foco,
mantendo a asserção. NSIS, assinatura, updater real A→B, HUD visual completo,
Codex interativo, CI do SHA final e Linux nativo seguem sem evidência ou
bloqueados. Ver relatório e JSON no diretório de evidências desse SHA; decisão
atual `NO_GO_WINDOWS`.

## Atualização de homologação Windows beta.7 — 2026-10-07

Base local: branch release/v1.0.0, SHA-base 52f35c04181b85379219ab55fc3192c63a5440a8; VERSION=1.0.0-beta.7. Gates Go/Web/E2E, HUD/Desktop e instalador isolado passaram no Windows. O NSIS exato da árvore compilou com NSIS 3.13; a variante com HKCU/atalho isolados instalou/removeu o payload real. O smoke Desktop Wails/WebView2 passou por 10s após restringir cleanup ao perfil Nexus. A árvore segue dirty; docs-verify falha porque o manifesto visual está preso a 2892f301 e o gate exige recaptura em SHA limpo. Exact-SHA, execução do instalador exato, CI Windows remoto, assinatura e trust root permanecem pendentes. O host não tem runner Windows, Windows SDK/signtool ou certificado Authenticode. Nenhum gate Linux foi executado. A auditoria viva não encontrou branch Beta 7 nova nem merge pendente. Consulte DEV/validation/current/BETA7_WINDOWS_HOMOLOGATION_20261007.md e DEV/validation/current/RELEASE_STATUS.md.

## Programa ativo — Nexus 1.0 Product Closure — 2026-09-20

Baseline canônico: `main@7605f702cce220b4111d51d06a34b37f7e0a9a8d`, merge do PR #3 após
CI #149 totalmente verde. A partir deste ponto, o fechamento 1.0 é regido por
[`DEV/SPECS/NEXUS_1_0_CLOSURE.md`](./NEXUS_1_0_CLOSURE.md).

A campanha preserva as autoridades existentes (AgentSpec, ResourceScheduler,
Mission runner, IntelligenceMemory, Capacity Monitor, SessionHost/TerminalsHost,
Attention/interventions, entitlement boundary e integração opcional com Maestro)
e proíbe subsistemas paralelos. A ordem de execução é: truth alignment →
production Capacity probes → Agent Modes + canonical AgentMatcher → Skills v1 →
Cost Intelligence/budgets → Unified Work Mode → Mission certification/Evidence →
Memory 1.0 → Maestro contract v1 → commercial + native release certification.

Nenhum item histórico abaixo substitui o contrato atual desta seção.

## Limite do registro histórico

Tudo abaixo deste marcador é preservado como histórico datado. Termos como
“ativo”, “current”, “candidate” ou versões beta usados nos títulos/textos abaixo
descrevem o estado observado naquela data e **não** substituem a verdade atual.
Para estado de release use exclusivamente
[`docs/release-status.md`](../../docs/release-status.md). O arquivo
[`DEV/validation/current/RELEASE_STATUS.md`](../validation/current/RELEASE_STATUS.md)
é ledger de evidências históricas e aponta de volta para essa fonte atual.
Para arquitetura/escopo histórico do fechamento 1.0 use
[`DEV/SPECS/NEXUS_1_0_CLOSURE.md`](./NEXUS_1_0_CLOSURE.md); políticas de
versão/plataforma/publicação nele registradas não substituem os workflows e o
status de release atuais.

## Slice ativo — proteção permanente contra falhas de teclado — 2026-09-18

O terminal supervisionado/direct usa um controlador único de TTY que reaplica
reset seguro na entrada, após interrupção/perda de conexão e antes da
restauração. O attach valida geração, PIDs e identidade dos binários; sessões
antigas são marcadas `STALE` e recebem ação explícita de recriação, sem matar o
processo silenciosamente. `nexus doctor terminal [--json|--recover]` expõe o
estado e a recuperação. Filtros Web removem apenas metadados conhecidos,
preservando setas, Ctrl+C, colagem, UTF-8 e comandos literais.

## Beta Linux closure scope — 2026-09-18

The current closure candidate is locally certified for Linux only. GitHub-hosted
jobs are blocked before start by billing state and no Windows/macOS machines
are available. The executable beta CI contract is seven same-SHA Linux jobs:
frontend, security, browser, Linux Go, Linux Wails, GoReleaser/DEB snapshot
and DEB install smoke. Native Windows, macOS, NSIS and RPM evidence remain
pending and are not release claims.

## Closure update — 2026-09-17 — PR #2

Os blockers determinísticos identificados no Windows foram corrigidos no
worktree: seed cross-account em lote e sincronização determinística do worker
de recuperação de Mission. O CI agora evita a duplicação de `push`/`pull_request`
em branches de feature. Permanecem gates hosted/native: novo SHA commitado,
14 jobs verdes, Windows repetido verde, merge commit, CI da `main` e retag
`v1.0.0-beta.1`. Branch protection nativa permanece indisponível no plano
privado e será mitigada operacionalmente.

## Closure state — 2026-09-15 (v1.0.0-beta.1)

Alvo desta spec: Community Preview `v1.0.0-beta.1`, não 1.0.0 estável.
Slice de fechamento in-repo: lint, attach Composer, docs de install, changelog.
Gates humanos restantes: freeze commit, CI same-SHA, `beta-signing`, visibilidade
do repositório, tag no SHA verde, GitHub Release. Composer → Flow é o caminho Web
de planejamento; Conductor permanece CLI.

## Closure state — 2026-09-13

### P0 ativo — concorrência de runtimes supervisionados

O contrato de continuidade agora permite múltiplas TUIs Codex no mesmo perfil:
leases compartilhados protegem cada runtime, enquanto preparação, migração e
quota app-server exigem manutenção exclusiva. A seleção não trata perfil ativo
como singleton e Leads interativos são reivindicados atomicamente antes do
lançamento. O slice foi implementado e verificado localmente; a migração do
module path e a promoção adaptativa permanecem bloqueadas até revisão deste P0.

Após a revisão local, a migração do module path foi concluída e validada; a
promoção adaptativa (Fase A) continua pendente.

Observed candidate SHA: `eed65e5a7e46adc896165c94accb7fc73fc6750f`. The local
closure slice is implemented and its deterministic/Linux gates pass, but the
candidate is not frozen. Required release blockers remain: stale visual docs
manifest, production updater key provisioning, authenticated provider Mission
evidence, native Windows/macOS/installer execution, hosted same-SHA evidence
and overnight soak. Verdict remains `NOT_READY_FOR_OVERNIGHT_CERTIFICATION`.

## Slice ativo — Mission Teams / Autonomous Delivery Pipeline — 2026-09-13

Esta campanha implementa uma projeção data-driven de Mission Team sobre os
contratos canônicos existentes de Intent, Delegation, WorkPlan, MatchAgents,
ResourceScheduler, MissionRunner, ContextCapsule, WorkReceipt, ValidationEvidence
e Attention. O objetivo é selecionar DIRECT para trabalho pequeno e uma pipeline
explicável PLAN → BUILD → REVIEW → FIX → VERIFY para trabalho substancial, sem
criar outro scheduler, Mission engine, WorkPlan ou Agent model.

Contrato executável e critérios estão em
`../../.omx/plans/2026-09-13-mission-teams.md`; o relatório final ficará em
`DEV/validation/current/MISSION_TEAMS_REPORT.md`. Provider autenticado, native
platform e overnight evidence continuam sujeitos às limitações reais do
ambiente e serão classificados separadamente, nunca inferidos de fake fixtures.

## Slice de documentação orientada ao produto — 2026-09-13

README como landing page técnica, Quick Start, mapa de funcionalidades,
referência de CLI/API local/configuração, personas, troubleshooting, evidência
visual sintética e ledger/coverage. Não muda o status de release: provider
autenticado, Desktop nativo e Mission real continuam condicionados à evidência
dos relatórios de validação.

## Slice da branch `feat/nexus-auto-delegation` — 2026-09-12

O contrato específico desta branch está em
[`docs/superpowers/specs/2026-09-12-nexus-auto-delegation.md`](../../docs/superpowers/specs/2026-09-12-nexus-auto-delegation.md).
O objetivo é adicionar a política AUTO/ASK/OFF para o Lead Agent usar os
contratos existentes de Flow, WorkPlan, MatchAgents, scheduler e MissionRunner.
Não altera o veredito de release/hardening desta especificação.

## Slice ativo — registry progressivo de CLIs (2026-09-10)

O Core agora separa descoberta de instalação (`InstallationRegistry`) do
registro de contas. `nexus providers status [--json]` expõe os estados e
`nexus providers register` cria perfil isolado, com autenticação imediata ou
adiada via `--no-login`.

## Complemento de execução planejado — 2026-09-06

O plano solicitado para execução posterior pelo Luna está em
[`NEXUS_TERMINAL_CONTINUITY_LUNA.md`](NEXUS_TERMINAL_CONTINUITY_LUNA.md).
Cobre CI, quotas, pools, supervisão CLI e continuidade multiplataforma; adiciona
pacotes P0–P12 sem substituir o contrato Web/Desktop abaixo. Status: planejado,
não implementado nesta etapa. Maestro permanece instalação opcional.

## Objetivo

Tornar oficialmente o IAPro Nexus uma aplicação com duas superfícies de execução equivalentes:
1. Web (acessada pelo navegador via `nexus web` / `nexus serve`)
2. Desktop (aplicação nativa Wails v2 estável para Windows, macOS e Linux)

Ambas utilizando:
- O mesmo frontend React (`web/src`)
- O mesmo Nexus Core Go (`internal/app`, `internal/control`, `internal/core`, `internal/nexus`)
- Os mesmos contratos REST e WebSocket
- A mesma arquitetura de terminal (PTY / ConPTY -> WebSocket -> xterm.js)
- O mesmo Update Service unificado (`internal/update`) com suporte a InstallationMethod
- A mesma versão Nexus, canal e Git SHA
- Integração Maestro desacoplada e 100% opcional (sem instalação automática silenciosa)

## Complemento ativo — separação terminal/controle (2026-09-11)

O canal de entrada do terminal é byte-transparente e não reconhece comandos
Nexus. Ações de status, eventos, stop, handoff, continue e detach usam RPCs
tipados; `nexus control monitor [runtime-id]` é uma superfície TUI separada,
somente leitura. Reconnect não relança runtimes; recuperação exige ação
explícita.

## Aceitação

### Finalization autopilot status — 2026-09-07

The fresh release-candidate ledger is maintained in
[`DEV/NEXUS_1_FINAL_ACCEPTANCE.md`](../NEXUS_1_FINAL_ACCEPTANCE.md). Local
control-plane gates are green; native Windows/macOS, authenticated crash/provider
recovery, overnight acceptance and real dogfooding remain explicit blockers.

1. **Baseline Zero-Red**:
   - `make quality`, `web-verify`, `go test ./...` 100% verdes.
2. **Core Lifecycle & Discovery**:
   - Ciclo de vida desacoplado e reutilizável (`Core` / `ControlCenter`) inicializável tanto por CLI/Web quanto pela shell Desktop.
   - Descoberta e autenticação loopback segura via token/descritor de runtime.
3. **PlatformBridge Frontend**:
   - `PlatformBridge` abstrato em `web/src/platform/` consumido pela UI React.
   - `WebBridge` (browser) e `DesktopBridge` (Wails) sem `window.wails` solto no código.
   - Suporte nativo a seletores de arquivo/pasta, notificações nativas, deep links (`nexus://`), autostart, window management e system theme.
4. **Wails Desktop Shell**:
   - Entrypoint em `cmd/nexus-desktop/main.go` e pacote `internal/desktop/`.
   - Sem duplicação de React, runtime, PTY ou updater na shell Wails.
5. **Update Service Unificado**:
   - `internal/update/` gerencia manifestos assinados Ed25519, SHA256, canais e `InstallationMethod` (STANDALONE, NSIS, DEB, RPM, HOMEBREW, etc.).
   - Instalações gerenciadas por pacotes não sobrescrevem binários indevidamente.
   - CLI e Desktop UI utilizam exatamente o mesmo serviço.
6. **Maestro Isolado & Opcional**:
   - Removida instalação silenciosa do Maestro em `install.sh` e `install.ps1`.
   - Flag explícita `--with-maestro` / `-WithMaestro` nos instaladores.
   - Modo degradado gracioso (`MAESTRO_DEGRADED`) quando ausente, sem falhar o Nexus.
   - Separação clara de status e atualização entre Nexus e Maestro em Settings > Integrations e CLI.
7. **Suporte Multiplataforma**:
   - Windows (ConPTY, WebView2, NSIS), macOS (PTY, WKWebView, DMG/app), Linux (PTY, WebKitGTK, DEB/RPM).
   - Matriz de compatibilidade documentada e `nexus doctor` expandido com diagnósticos de desktop e SO.
8. **Documentação & ADRs**:
   - ADRs de Desktop (Wails v2), Update Architecture e Maestro Integration.
   - Relatórios em `DEV/validation/` e `docs/superpowers/reports/`.
Decisões executivas e pendências de promoção: `DEV/DECISIONS/NEXUS_TERMINAL_CONTINUITY.md`.

## Nexus Core consolidation status — 2026-09-10

## Final closure campaign — 2026-09-11

The current campaign audit and executable plan are tracked in
`DEV/validation/FINAL_CLOSURE_REALITY_AUDIT.md`,
`DEV/validation/FINAL_CLOSURE_CHECKPOINTS.md`, and
`docs/superpowers/plans/2026-09-11-nexus-final-closure.md`. The first native
Skill Catalog, bounded intelligence grounding, explicit intent router, runtime
affinity/routing decision slices, and runner integration with the canonical
ValidationEvidenceStream are implemented and locally tested. The global
release verdict remains NO-GO while an authenticated Mission stream instance,
complete live provider execution, overnight acceptance, and native
Windows/macOS validation are unavailable.

## Evolution corrective closure — 2026-09-11

The independent audit and corrective work are tracked in
[`docs/validation/EVOLUTION_FINAL_AUDIT.md`](../../docs/validation/EVOLUTION_FINAL_AUDIT.md)
and [`docs/validation/EVOLUTION_FINAL_VALIDATION.md`](../../docs/validation/EVOLUTION_FINAL_VALIDATION.md).
Persistent Agents now carry typed `AgentSpec` personality metadata from the
Web presets into revision config and compiled execution context. The canonical
`MatchAgents` path is used by Flow/Mission AUTO allocation, while provider
resource capabilities remain owned by `ResourceScheduler`. Natural-language
`nexus run "<goal>"` creates a classified Flow/WorkPlan and enters the same
pipeline. A same-provider handoff reports `NATIVE_RESUME_UNVERIFIED` unless a
provider-level confirmation exists; cross-provider handoff remains
`CONTEXT_HANDOFF`.

Local Linux gates are green in isolation, but the final verdict remains
`NO-GO` until required PTY/failover E2E, authenticated live-provider evidence,
same-SHA native Windows/macOS evidence and the full race gate are available.

### Final closure implementation continuation — 2026-09-11

The active contract now includes the source-agnostic SkillCatalog in the Agent
prompt path, generic `ExecutionGuidance` for Intelligence, canonical frontend
`skill_ids`, separation of legacy process gates from Skills, and persisted
desired-vs-actual Mission routing explainability. These are locally verified;
they do not waive the release evidence gates below.

Release remains `NO-GO` until an authenticated Mission produces a durable
ValidationEvidenceStream instance, live provider failover/PIN/model escalation
and semantic handoff are proven, native Windows/macOS runs exist for the same
SHA, and the overnight scenario reaches a verified terminal state.

The current continuation also records operational Project Intelligence facts
(commands, frameworks, workspace topology and CI run commands) through the
existing bounded scanner, and the run routing report projects the persisted
intent decision alongside durable allocation decisions. These local contracts
are tested, but do not replace authenticated/runtime/native evidence.

## Account isolation slice — 2026-09-10

Introduzido `model.AccountScope` com chave canônica
`provider/account_id/identity_version`. Perfis persistem o identificador
opaco e versionam mudanças de identidade; APIs scoped de quota recusam cache
sem correspondência. Cooldown, monitor de quota e eventos aceitam o mesmo
escopo. Registro progressivo de instalações permanece como próximo slice.

- Characterization baseline and capability matrix are versioned under
  `docs/refactoring/`.
- Agent identity remains separate from provider. Typed `AgentSpec` is persisted
  in `AgentRevision.Config` and normalized for legacy role-only Agents.
- The existing intelligence compiler now exposes provenance sections and is
  reused by custom direct, headless, and WorkPackage/Mission execution.
- CLI `plan compile`, `plan run`, and positional `agents PROJECT` behavior are
  wired/tested. Full CLI registry generation remains a documented follow-up
  because provider-direct commands retain native parsing.

## Consolidação arquitetural incremental — 2026-09-10

Esta campanha não adiciona uma leva de funcionalidades. A primeira fatia
concluída modulariza a composição das rotas HTTP e formaliza metadata aditiva
da API, preservando handlers, paths, CLI aliases e o contrato Web existente.
O plano completo e a baseline estão em `docs/superpowers/plans/` e
`docs/refactoring/`; os principais domínios HTTP já possuem arquivos próprios
de transporte, e extrações futuras devem ser guiadas por domínio e testes.

Projects, Resources, Agents, WorkPlan CRUD, Missions planning, Composer e o
boundary de transporte de MissionRun já possuem services de aplicação no Core,
com testes de cancelamento/CRUD/delegação e preservação dos contratos HTTP.
Correlation IDs opcionais já atravessam eventos duráveis nos fluxos de failover
e handoff. A campanha continua ativa: não declarar a Definition of Done global
enquanto a matriz completa de contratos API/CLI, a taxonomia integral de
eventos e as evidências nativas de Windows/macOS permanecerem pendentes.

Atualização: `RuntimeApplicationService` agora concentra também os controles
de runtime usados pela API (stop/respond/handoff), cleanup e espera cancelável;
`RunApplicationService` produz eventos correlacionados de MissionRun com
ownership de projeto/agente quando disponível. O lifecycle/process state ainda
é implementado pelo control plane e runner, conforme documentado na auditoria.

## Validação Windows Beta 7 — estado 2026-10-07

Project Hub passou na regressão 775×483, e gates web/E2E e smokes Windows passaram no worktree 52f35c04-dirty. Certificação de release aberta: exact-SHA d14154d2 não é HEAD; worktree sujo; signing/update trust root ausentes; a auditoria viva de branches não encontrou ramo Beta 7 novo nem delta de correção/teste pendente para integrar. Ver DEV/validation/current/BETA7_WINDOWS_HOMOLOGATION_20261007.md.

### Implantação — 2026-10-22

955b197f implantado localmente: servidor PID 24184 (HTTP 200, commit 955b197f) e HUD PID 21168 --linked com SHA-256 8364a942...4065, o mesmo artefato que passou no harness do Mascote. O estado do usuário estava em TRAY com o popup desligado; o toggle agora fica disponível no painel. Rollback documentado em DEV/validation/mascot-toggle-f789db63/DEPLOYMENT.md.

### Verificação real — 2026-10-22

Instalação exercitada no perfil do usuário: popup habilitado pelo painel, Mascote aplicado e Bandeja restaurada (real-profile/RESULT.json PASS); app desktop abriu e anexou ao Core existente. Estado final TRAY + detachedPopover: true.

### Entrega atual — 2026-10-22

Toggle do popup independente no topo do painel (inline e popup), validado por harness no build `9b78fb10` (commit `8d100e96`) e no perfil real; implantado localmente. Pendências inalteradas: assinatura/instalador, smokes interativos de Codex/multi-conta, confirmação visual humana e matriz Linux/macOS.

## Terminais e agentes — modo YOLO e scrollback — 2026-10-26

- O modo escolhido deve ser persistido na configuração do agente, convertido em flags nativas do provedor na inicialização e refletido no controle de modo do terminal.
- Mudar entre Safe e YOLO deve remover flags de modo conflitantes e preservar opções não relacionadas, inclusive argumentos nativos repetíveis.
- A rolagem manual deve permanecer no ponto escolhido quando a entrada reporta wheel do mouse ou PageUp/PageDown/Home/End. Isso vale para PTYs padrão e de agentes.
- Evidência e limites: `DEV/validation/TERMINALS_AGENTS_YOLO_SCROLL_20261026.md`.
## Objetivo ativo — fechar Nexus 1.0 e integração Maestro até GO

- Escopo integral mantido: fechar P0s, completar contratos Nexus↔Maestro, implementar balanceamento AGY seguro, revisar semanticamente as 48 capacidades/96 critérios e homologar no SHA final com evidência real. Sem branch alternativa e sem declarar GO com fixtures ou testes em outro SHA.
- Fatia concluída nesta continuação: commit `46f605b9` implementou pausa explícita de rolagem automática mantendo output; testes de sink/input, anúncio/tour e i18n EN/PT-BR/ES. `make quality-full` passou (131 Web files/823 tests; Go full/race/security/build). Capturas documentais sintéticas foram renovadas e `make docs-verify` passou, sem homologar visualmente a capability. Capability permanece partial/pending.
- Gates abertos: E2E interativo do AgentTerminal/lease em app publicado exact-SHA; A2 real com dois perfis e cleanup; integração estruturada A3/A4; 2 contas AGY com 5h LIVE e alternância; distribuição do binário Nexus final interoperando com Maestro; auditoria e homologação das 48 capacidades; gates de plataforma/assinatura.

## 2026-11-24 — Lane A: `device-preview` auditada — ativo

- **Lane A — estado** — 30 das 48 capabilities com todos os criterios `audited` (63/97 clausulas), 18 ainda com clausulas `partial`, 0 certificadas. Contrato: 32 `present`, 15 `partial`, 1 `missing`. Nesta onda: `device-preview` — os tres presets (390x844, 820x1180, 1280x800) sao aplicados na MESMA sessao browser, com a resposta do action refletida no state da sessao, foco de teclado retido no botao de alternancia e Axe (WCAG 2 AA) limpo por preset.
- **Provas** — `npm --prefix web run test:e2e:device-preview` PASS (3 presets, mesma sessao, Axe clean); `vitest BrowserSurface.test.ts` 18/18; `tsc --noEmit` exit 0; ESLint/Stylelint/Prettier limpos; `verify-agent-workspace-evidence-map.mjs` exit 0; `verify-agent-workspace-v1.mjs` exit 0.
- **CI** — lote ainda nao pushado; o novo step `device-preview-e2e` roda no job Browser E2E. A alteracao em `web/src` exige recaptura sintetica no SHA novo antes do gate de manifest visual.
- **Estado** — local com este lote; `origin/release/v1.0.0` = `7adb9393`; tag `v1.0.0` intacta (`d89797cd`), `v1.0.1` nao criada. Release **NO_GO** ate prova externa por capacidade no SHA exato.
- **Proximo** — push e acompanhamento do CI; coletar `workspace-acceptance-linux-amd64.json`; continuar Lane A por `remote-terminal` ou `contextual-hud`; Lane C aguarda aceite visual do owner em HUD+Site.
- **Bloqueios que exigem o maestro** — aceite visual NEX em HUD+Site, runner Windows/macOS nativo e chaves de assinatura, credencial do Named Tunnel, quota real AGY, hardware fisico, `memory-migrate apply` com Bridge ativo.

## 2026-11-24 — Lane A: `smart-layouts` auditada — ativo

- **Lane A — estado** — `smart-layouts` fechada localmente: sugestão derivada de atividade (`browser`→duas colunas, `terminal`→principal+fila, `review`→três colunas) e preset `automatic` aplicando layout sem spawn. `deriveArrangeActivity` reconhece `:agent-config` no fim do ID.
- **Provas** — `test:e2e:smart-layouts` PASS (preset automático, zero spawn, IDs preservados após reload, 1 `POST /shell`); `arrangePresets.test.ts` 12/12; `node --check` do script limpo.
- **Estado** — `origin/release/v1.0.0` = `b0bab66f`; CI em execução; capability `verification: pending`; tag `v1.0.1` não criada. Release **NO_GO**.
- **Proximo** — coletar `workspace-acceptance-linux-amd64.json` do SHA exato; continuar Lane A por `remote-terminal`/`contextual-hud`; Lane C bloqueada por aceite visual do owner.


## Remote Connect — contrato ativo 2026-12-07

Objetivo: consolidar IAPro-SDK na `main` com artefatos Go/React imutáveis e integrar/homologar Nexus somente em `release/v1.0.0`; Calango deve permanecer inalterado. GO exige runtime no startup distribuível, cofres suportados, painel SDK no build real, paridade tipada de operações Nexus, registry/domínio/PWA operacionais, persistência/reconexão/revogação real, revisão independente e evidências de segurança/plataforma no SHA exato. Estado de evidência atual e bloqueios em `docs/engineering/REMOTE_CONNECT_INTEGRATION.md`; status NO-GO.

Validação local adicional (2026-12-07): `/usr/bin/env -u NEXUS_REAL_HOME make quality` PASS (Go integral, lint, Web 179/1.115 e version contract). O ambiente hermético impede o uso acidental do profile real em testes com fixtures; esse PASS não fecha os gates de release/GO ou CI no SHA commitado.

### Revalidação do gate — 2026-12-07 19:17 UTC

SDK #34 permanece aberto sem aprovação independente, embora seus workflows
exatos estejam verdes. O Chromium hospedado usa Registry/host/vault sintéticos.
O scanner ainda aponta finding alto #1 na main; o candidato local contém correção
ParseInt validada localmente, mas sem novo scan hosted. Nenhum artefato foi
publicado e a integração comum do Nexus permanece pendente. Manter NO-GO e não
tratar o gate como concluído antes da revisão independente, artefatos
imutáveis, startup real e homologação por SHA.

### Cofres multiplataforma — avaliação 2026-12-07 19:27 UTC

Adoção direta de `zalando/go-keyring` e `keybase/go-keychain` não foi aprovada:
respectivamente, upsert sem cancelamento e cliente Secret Service com conexão
não fechável/timeout com goroutine retida. Secret Service `replace=false` não
fornece unicidade; Nexus precisa lock interprocessos por usuário, busca de
itens bloqueados e erro em duplicatas. Não adicionar dependências até escolher
uma integração com criação não sobrescritiva e chamadas limitadas; todo suporte
macOS/Linux exige round-trip no cofre real e reinício persistente.

### Cofre nativo Nexus — implementação local 2026-12-07 20:05 UTC

A implementação preliminar `nfx/go-keyring v0.1.1` e a lock de instalação já
estão no working tree. O Secret Service real do Linux passou round-trip opt-in;
testes focados do pacote e regressões de matrícula após cancelamento passaram.
A chave do cofre agora usa caminho físico canonicalizado. O helper subprocesso
foi removido após revisão independente identificar exportação de segredo por
invocação local. O backend ainda usa `Set` upsert e chamadas nativas podem
ultrapassar deadline; não integrar nem declarar suporte até trocar para escrita
nativa create-only, resolver cancelamento e obter revisão e teste em macOS.
HostRuntime do SDK não está no pin atual, então o startup padrão não ativa
presença Linux/macOS. Remote Connect permanece NO-GO.

### Remote Connect — revalidação 2026-12-08

Composição do HostRuntime ativa no startup (opt-in `NEXUS_REMOTE_CONNECT_SDK=1`), instalação tardia fail-closed no servidor já escutando, cofre Linux em Secret Service puro-Go (godbus, create-only) após o provider anterior segfaultar via purego/libsecret. E2E real no Linux: `tunnel provision` EXIT 0, host instalado, `remote_connect_sdk=true`, owner API 200, stream 503. SDK `e386120` segue sem revisão independente; produção NO-GO.

## 2026-12-15 — Primeiro uso e chat

[Plano para execução por outro modelo](PRIMEIRO_USO_E_CHAT.md) em 39a4e635. Inspeção estática de prontidão e contratos de coordenação. Próxima etapa é medir a jornada e confirmar a referência Pi Desktop. Sem mudança de runtime ou homologação.


## 2026-12-15 — Primeiro uso e chat — implementado

- **Novo contrato:** promoção de equipe pelo chat (`POST /projects/{id}/workspace-chat/sessions/{sid}/promote`,
  `approve`, `cancel`, `GET`) reusa Conductor → WorkPlan → MissionRunner; aprovação é o consentimento;
  proposta mostra papéis/dependências/permissões/limites/custo; admissão bloqueada = REJECTED sem run id;
  goal alterado = novo consentimento (409). Listagem de sessões expõe `active_run` para reattach.
- **UX:** `/p/{id}/chat` válido; guia no ProjectHub; CTA "Abrir Chat"; erro acionável; foco no compositor;
  cartão `ChatTeamProposalCard` + tracker + "Abrir no Flow"; anúncio/tour `chat`.
- Evidência: `DEV/validation/current/primeiro-uso-chat/RELATORIO.md`; vitest 185/1137; Go web full PASS.
- Pendências: execução real com provider/custo, Pi Desktop executado, iniciantes, E2E visual (NO_GO).

## 2026-12-15 — Criação de perfil AGY

Perfis AGY novos e recuperados deixam de adotar automaticamente a credencial do terminal, permitindo autenticação independente. Testes `go test ./internal/profile ./internal/app ./internal/control/driver -count=1` e build do CLI passaram. CLI local atualizado. A credencial já vinculada a omegaedu requer nova autenticação; balanced real permanece pendente.

## 2026-12-15 — Cadastro AGY no frontend

O modal orienta escolher a conta no login e deixa de prometer importação automática para AGY. Conexão rápida deixa de oferecer AGY, enquanto a importação explícita permanece disponível. `make web-verify` passou 10/10. A verificação visual com uma conta nova permanece pendente.

## 2026-12-16 — Primeiro uso/chat: execução real validada

- Sandbox OS + agente nativo read-only permitem OpenCode/DeepSeek no chat (consulta e equipe sequencial sem Mission).
- Jornada real A→B→síntese COMPLETED (detalhes em `DEV/validation/current/primeiro-uso-chat/RELATORIO.md` §9); gates web PASS, Go web PASS, nexus só com falha pré-existente do composer.
- Pendências inalteradas: Pi Desktop executado, iniciantes, E2E visual no SHA publicado (NO_GO).
