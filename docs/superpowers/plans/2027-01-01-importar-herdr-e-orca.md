# Trazer pastas e conversas do Herdr e do Orca: plano de implementação

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** numa tela só, escolher pastas do Herdr e do Orca e continuar as conversas delas em terminais do Nexus.

**Architecture:** `internal/toolimport` lê os arquivos das ferramentas e nada mais. `internal/conversation` lista as conversas de uma pasta e diz quais estão abertas. `ToolImportService`, em `internal/nexus`, junta os dois com projetos e contas e abre os terminais; a Web só mostra e escolhe.

**Tech Stack:** Go, `modernc.org/sqlite` (já no projeto), React, SCSS Modules, i18next, Vitest, Playwright. Nenhuma dependência nova.

**Spec:** `docs/superpowers/specs/2027-01-01-importar-herdr-e-orca-design.md`

## Global Constraints

- Nada é gravado no Herdr nem no Orca, nem arquivo ao lado dos deles.
- Do Herdr só `spaces[].name` e `spaces[].folder`; do Orca só os domínios `repos` e `folderWorkspaces`, pedidos pelo nome. Senha, chave, token e login nunca são lidos.
- Logs e erros não levam nome de pasta, título nem ID de conversa.
- Conversas vêm desmarcadas; no máximo 5 por importação; uma por vez; nenhuma mensagem é enviada.
- Conversa aberta, ou sem certeza, não pode ser trazida. A verificação se repete ao abrir.
- Só no próprio computador e nunca para quem só visualiza. Fora do Linux, só pastas.
- Trabalhar em `release/v1.0.0`. Commits Conventional, pequenos, terminados com `Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>`.
- SCSS Modules, tokens `--nx-*`, sem `!important`, um componente por arquivo, `asArray()`, textos em PT-BR, EN e ES.
- Envio só depois de avisar a sessão `revisar-nexus-release-1-1-0`; quem instala é ela.

## Review Focus

1. **Dois cliques ou duas janelas trazendo a mesma conversa:** o agente demora a se registrar como aberto; a segunda tentativa precisa ser recusada (T3).
2. **Orca fechado:** ler sem criar `-shm` ou `-wal` na pasta dele (T1).
3. **A mesma pasta no Herdr e no Orca, ou por um link simbólico:** um projeto só (T3).
4. **Pasta com centenas de conversas automáticas:** aparecem só as de pessoas, e rápido (T2). Medido: 97 de 117 numa pasta eram automáticas.
5. **Fechar a janela no meio:** a conversa em andamento termina; as seguintes não começam (T3, T4).

## Arquivos

| Arquivo | Responsabilidade |
| --- | --- |
| `internal/toolimport/{toolimport,herdr,orca}.go` | Ler as pastas das ferramentas |
| `internal/core/provider/adapters/claude/open_everywhere.go` | Claude: histórico e sessões do login do computador |
| `internal/core/provider/adapters/codex/open_threads_{linux,other}.go` | Codex: conversas com trava |
| `internal/conversation/folder.go` | Conversas de uma pasta e quais estão abertas |
| `internal/nexus/tool_import.go` | Prévia, contas, recusas e abertura |
| `internal/control/web/handlers_tool_import.go` | HTTP e limites de acesso |
| `web/src/features/projects/toolImport/*` | Tela |
| `web/scripts/e2e-tool-import.mjs` | Roteiro de navegador |

---

### Task 1: Ler as pastas do Herdr e do Orca

**Files:**
- Create: `internal/toolimport/toolimport.go`, `herdr.go`, `orca.go`
- Test: `internal/toolimport/toolimport_test.go`

**Interfaces:**
- Produces:
  - `type Tool string`; `Herdr Tool = "herdr"`, `Orca Tool = "orca"`
  - `type Status string`; `Ready = "ready"`, `Unsupported = "unsupported"`, `OpenOnce = "open_once"`
  - `type Folder struct { Name, Path string; Remote bool }`
  - `type Source struct { Tool Tool; Status Status; Folders []Folder }`
  - `func Read(ctx context.Context, home string) []Source`, só com as ferramentas que têm dados, Herdr antes de Orca

- [ ] **Step 1: Escrever os testes que falham**, com pastas e bancos criados em `t.TempDir()`:
  - `TestReadHerdrSpaces`: `docs.json` com dois espaços devolve nome e caminho na ordem; a mesma pasta em dois espaços aparece uma vez, com o primeiro nome.
  - `TestReadOrcaReposAndFolders`: `repos` (`path`, `displayName`) e `folderWorkspaces` (`folderPath`, `name`, ignorando `isArchived`); `.config/orca` e `.config/orca-mobile` se somam sem repetir; `connectionId` preenchido vira `Remote: true`.
  - `TestReadOrcaNeverTouchesOtherDomains`: o domínio `settings` tem `"SEGREDO-FALSO"` e JSON inválido; a leitura dá `Ready` e `fmt.Sprintf("%+v", sources)` não contém `SEGREDO-FALSO`.
  - `TestReadOrcaLeavesItsFolderAlone`: nomes, tamanhos, horários e conteúdo da pasta iguais antes e depois, nos casos sem `-wal` e com o banco aberto por outra conexão em WAL; neste, a linha que só está no `-wal` aparece.
  - `TestReadOrcaAsksToOpenOnce`: `-wal` não vazio sem `-shm` dá `OpenOnce`, sem pastas.
  - `TestReadRejectsUnknownFormats`, em tabela: JSON cortado, `spaces` que não é lista, `docs.json` acima de 8 MiB, banco sem `profile_state_documents`, `domain_version` diferente de 1, arquivo que é link para fora da pasta da ferramenta. Todos dão `Unsupported`, sem pastas.
  - `TestReadLimitsNames`: nome de 5.000 letras ou com caracteres de controle sai com até 200 runas e sem controles; caminho relativo ou com `\x00` é descartado; no máximo 500 pastas por ferramenta.
  - `TestReadNothingInstalled`: pasta pessoal vazia devolve lista vazia.
- [ ] **Step 2: Ver falhar.** Run: `go test ./internal/toolimport/` · Expected: FAIL, pacote sem `Read`.
- [ ] **Step 3: Implementar.** Herdr em `<home>/.local/state/herdr-core/*/docs.json`, caminho `herdr-app.value.spaces`. Orca em `<home>/.config/orca*/profiles/*/profile-state.db`, com `SELECT payload, domain_version FROM profile_state_documents WHERE domain IN ('repos','folderWorkspaces')`. Abertura do banco: com `-shm`, `mode=ro`; sem `-wal` ou com `-wal` vazio, `mode=ro&immutable=1`; `-wal` com conteúdo e sem `-shm`, `OpenOnce`. Tempo limite de 3 s por ferramenta. Uma falha em um perfil do Orca torna a ferramenta inteira `Unsupported`.
- [ ] **Step 4: Ver passar.** Run: `go test -race ./internal/toolimport/` · Expected: `ok`.
- [ ] **Step 5: Commit** `feat(workspace): lê as pastas do Herdr e do Orca sem alterar nada`

---

### Task 2: Conversas de uma pasta e quais estão abertas

**Files:**
- Create: `internal/core/provider/adapters/claude/open_everywhere.go`, `codex/open_threads_linux.go`, `codex/open_threads_other.go`, `internal/conversation/folder.go`
- Modify: `internal/core/provider/adapters/claude/claude.go` (`ListConversations` passa a usar `listTranscripts(projectsDir, profile, workspace string) []model.Session`, sem mudar o resultado)
- Test: `claude/open_everywhere_test.go`, `codex/open_threads_linux_test.go`, `internal/conversation/folder_test.go`

**Interfaces:**
- Consumes: `codex.ListUnifiedResumeSessions(ctx)`, `codex.LockedInodes(procRoot)`, `security.FindHostHome()`
- Produces:
  - `claude.ListHostConversations(workspace string) []model.Session`, com `ProfileID` vazio
  - `claude.OpenEverywhere() map[string]bool`: contas do Nexus mais o login do computador, inclusive as que rodam em segundo plano
  - `codex.OpenThreads() (open map[string]bool, known bool)`; fora do Linux, `nil, false`
  - `type FolderConversation struct { Provider, ID, Title, Profile string; UpdatedAt time.Time; Codex *codex.UnifiedResumeSession }`
  - `func InFolder(ctx context.Context, folder string) ([]FolderConversation, error)`, mais recentes primeiro
  - `func Open() (open map[string]bool, known bool)`, com chaves `"claude:<id>"` e `"codex:<id>"`

- [ ] **Step 1: Escrever os testes que falham**
  - `TestOpenEverywhereIncludesTheComputerLogin`: registro vivo em `<home>/.claude/sessions` com o PID do teste e o `procStart` real aparece; com `procStart` de outro processo, não.
  - `TestOpenThreadsSeesTheSharedService`: trava `<CODEX_HOME>/thread-writer-locks/<id>.lock` segurada por um processo filho conta como aberta, também quando o processo é `app-server --listen unix://`; trava sem dono não conta.
  - `TestInFolderListsOnlyPeople`: 30 conversas automáticas e 2 de pessoas devolvem 2; a do login do computador entra; a mesma conversa na conta e no computador aparece uma vez, com a conta; conversa de outra pasta não entra; link simbólico para a pasta dá o mesmo resultado.
  - `TestInFolderSkipsWhatCannotBeResumed`: Codex com `UnavailableReason` e Claude com `ConversationEmpty` não aparecem.
  - `TestInFolderReadsCodexOnce`: dez pastas em sequência chamam a lista do Codex uma vez; depois de 30 s, de novo.
- [ ] **Step 2: Ver falhar.** Run: `go test ./internal/conversation/ ./internal/core/provider/adapters/claude/ ./internal/core/provider/adapters/codex/` · Expected: FAIL por funções que não existem.
- [ ] **Step 3: Implementar.** A lista completa do Codex leva cerca de 5 s e não filtra por pasta: guardar por 30 s, uma leitura por vez, e filtrar por `Workspace` com os links resolvidos. `OpenConversations` continua como está, para não mudar a tela de terminal. `Open()` tem `known=false` fora do Linux.
- [ ] **Step 4: Ver passar.** Mesmo comando com `-race` · Expected: `ok` nos três.
- [ ] **Step 5: Commit** `feat(workspace): lista as conversas de uma pasta e as que estão abertas`

---

### Task 3: Prévia, recusas e abertura

**Files:**
- Create: `internal/nexus/tool_import.go`, `internal/control/web/handlers_tool_import.go`
- Modify: `internal/nexus/typed_agent.go` (separar `codexCarries(s codex.UnifiedResumeSession, profile string, needsCreator bool) string` de `carriesConversation`), `internal/control/web/routes.go`, `handlers_nexus.go`
- Test: `internal/nexus/tool_import_test.go`, `internal/control/web/handlers_tool_import_test.go`

**Interfaces:**
- Consumes: `toolimport.Read`, `conversation.InFolder`, `conversation.Open`, `connectedAccounts`, `carriesConversation`, `driver.ResumeCommand`, `ProjectApplicationService.Create/List`, `Nexus.StartProjectShellWithOptions`
- Produces:
  - `GET /api/v1/tool-import` → `{"tools":[{"id","status","folders":[ToolFolder]}],"conversations":bool}`
  - `GET /api/v1/tool-import/conversations?path=` → `{"conversations":[ToolConversation]}`
  - `POST /api/v1/tool-import` com `{"items":[{"path","provider","conversation_id","profile_id"}]}` → `{"items":[{"path","conversation_id","result","code","project_id","runtime_id"}]}`
  - `ToolFolder`: `name`, `path`, `kind` (`repo`, `worktree`, `folder`, `home`), `worktree_of`, `project_id`, `suggested`, `blocked`
  - `ToolConversation`: `provider`, `id`, `title`, `updated_at`, `accounts` (`[]TypedAgentAccount`), `blocked`
  - `result`: `added`, `existing`, `opened`, `refused`
  - Códigos: `FOLDER_MISSING`, `FOLDER_REMOTE`, `FOLDER_BLOCKED`, `FOLDER_UNKNOWN`, `OPEN_ELSEWHERE`, `OPEN_UNKNOWN`, `NO_ACCOUNT`, `ACCOUNT_UNAVAILABLE`, `CONVERSATION_BOUND`, `CONVERSATION_MISSING`, `TERMINAL_FAILED`, `STOPPED`; no pedido inteiro, `TOO_MANY` (400) e `IMPORT_RUNNING` (409)

- [ ] **Step 1: Escrever os testes que falham** do serviço, trocando por variáveis de pacote as leituras e a abertura do terminal:
  - `TestToolPreviewMarksOnlyNewRepositories`: `suggested` só no repositório novo; falso para a pasta pessoal, worktree (com `worktree_of`), pasta sem Git e projeto existente, este com `project_id`; `/etc` sai `FOLDER_BLOCKED`, a inexistente `FOLDER_MISSING`, a remota `FOLDER_REMOTE`.
  - `TestToolConversationsSuggestTheOwningAccount`: a conta da conversa vem sugerida; sendo do computador, a `SameAsComputer`; senão a padrão; senão a primeira. Conta que dá `CONVERSATION_BOUND` não aparece; sem conta, `blocked` é `NO_ACCOUNT`.
  - `TestToolImportTypesTheCommandOnce`: o terminal recebe `nexus claude:ia1 --resume <id>`, com `SlotID` vazio, `RestoreSnapshot` falso e a pasta do projeto; para o Codex, `nexus codex:ia1 resume <id>`.
  - `TestToolImportRefusesWhatOpenedMeanwhile`: livre na prévia e aberta no pedido dá `OPEN_ELSEWHERE`; nenhum terminal é aberto e o projeto também não é criado só por ela.
  - `TestToolImportRefusesTheSameConversationTwice`: dois pedidos seguidos, sem o agente registrado ainda, abrem um terminal; o segundo dá `OPEN_ELSEWHERE`. Dois ao mesmo tempo: um segue, o outro recebe `IMPORT_RUNNING`.
  - `TestToolImportAcceptsOnlyWhatThePreviewShows`: pasta fora das ferramentas dá `FOLDER_UNKNOWN`; conversa de outra pasta, `CONVERSATION_MISSING`.
  - `TestToolImportKeepsGoingAfterARefusal`: três itens, o do meio falha; os outros saem `opened` e a ordem se mantém.
  - `TestToolImportStopsWhenThePersonLeaves`: cancelar durante o primeiro item deixa-o terminar e devolve `STOPPED` nos seguintes.
  - `TestToolImportTwiceKeepsOneProject`: a mesma pasta pelo Herdr, pelo Orca e por um link cria um projeto; repetir dá `existing`.
- [ ] **Step 2: Escrever os testes que falham** do HTTP: as três rotas dão 403 para quem só visualiza e para sessão remota; corpo acima de 64 KiB ou inválido dá 400; 6 conversas dão 400 `TOO_MANY`; listas vazias saem `[]`; o log de uma recusa não contém a pasta, o título nem o ID.
- [ ] **Step 3: Ver falhar.** Run: `go test ./internal/nexus/ -run ToolImport\|ToolPreview\|ToolConversations` e `go test ./internal/control/web/ -run ToolImport` · Expected: FAIL.
- [ ] **Step 4: Implementar.** Item sem `conversation_id` só cria o projeto. Ordem por conversa: pasta, conversa na lista da pasta, conta, `carriesConversation`, `conversation.Open()`, projeto, terminal com `StartupCommand`. Um `sync.Mutex` com `TryLock` guarda o pedido. Conversa aberta pelo serviço fica marcada por 2 minutos, para cobrir a demora do agente em se registrar. Cada item roda com `context.WithoutCancel`. Com `known=false`, a prévia responde `conversations: false` e qualquer conversa dá `OPEN_UNKNOWN`. Acesso: `projectRegistrationAllowed` mais recusa explícita de `RoleViewer`, também no GET.
- [ ] **Step 5: Ver passar**, com `-race`, e a regressão da troca de conta: `go test -race ./internal/nexus/ -run 'Tool|TypedAgent'` e `go test -race ./internal/control/web/ -run 'Tool|TypedAgent|Project'` · Expected: `ok`.
- [ ] **Step 6: Commit** `feat(workspace): traz pastas e conversas de outra ferramenta`

---

### Task 4: Tela

**Files:**
- Create, em `web/src/features/projects/toolImport/`: `toolImportModel.ts`, `useToolImport.ts`, `ToolImportButton.tsx`, `ToolImportDialog.tsx`, `ToolImportFolder.tsx`, `ToolImportConversation.tsx`, `ToolImportResults.tsx`, `ToolImport.module.scss`
- Modify: `web/src/types.ts`, `web/src/nexus/api.ts`, `web/src/features/projects/{AddProjectModal,ProjectHub,ProjectManagerSurface}.tsx`, `web/src/i18n/locales/{pt-BR,en,es}.ts`, `web/src/features/work/{featureAnnouncements,featureTourDefinitions}.ts`, `docs/product/surfaces.md`
- Test: `toolImportModel.test.ts`, `ToolImportDialog.test.tsx`

**Interfaces:**
- Consumes: as rotas da T3
- Produces:
  - `nexus.toolImport()`, `nexus.toolImportConversations(path)`, `nexus.bringFromTool(items)`
  - `<ToolImportButton onImported={(projectId: string) => void} />`, que contém o diálogo e não aparece sem ferramenta
  - `selectionItems(selection): ToolImportItem[]` e `MAX_CONVERSATIONS = 5`

- [ ] **Step 1: Escrever os testes que falham**
  - Modelo: marcar só a conversa de uma pasta nova inclui a pasta; com 5 marcadas, as demais ficam indisponíveis; desmarcar a pasta desmarca as conversas dela.
  - Diálogo: as pastas aparecem com as conversas ainda carregando, e dá para trazer só pastas; nenhuma conversa vem marcada; a aberta mostra "Aberta em outro lugar: feche lá primeiro" ligada à caixa por `aria-describedby`; 10 por pasta e "Ver mais"; `unsupported` e `open_once` mostram o texto próprio; `folders: null` não quebra; durante o envio o botão fica ocupado e não envia duas vezes; o resultado lista cada item com o motivo; o foco vai para o resultado.
  - Botão: some para quem só visualiza e sem ferramenta; em acesso remoto mostra que só funciona no próprio computador.
- [ ] **Step 2: Ver falhar.** Run: `npx vitest run src/features/projects/toolImport` · Expected: FAIL.
- [ ] **Step 3: Implementar** com `Dialog`, `Select`, `Badge`, `Button` e `InlineAlert` do projeto e `<input type="checkbox">` dentro de `<label>`, pois não há primitiva de caixa. Pedir conversas de até 2 pastas ao mesmo tempo, as visíveis primeiro, e cancelar ao fechar. O título da lista é "Conversas nesta pasta". Alvos de 44 px no toque. `ProjectHub.tsx` já passa de 400 linhas: recebe só a linha do botão.
- [ ] **Step 4: Anúncio e documentação.** Anúncio `tool-import`, revisão 1, superfície `projects`, alvo `[data-tour="tool-import"]`, com etapa de tour no mesmo alvo, presente só quando o botão existe. Seção "Trazer de outra ferramenta" em `surfaces.md`, com o que é lido, os limites e como desfazer.
- [ ] **Step 5: Ver passar.** Run: `npx vitest run src/features/projects src/features/work src/i18n`, depois `npm run lint`, `lint:styles`, `check:styles`, `format:check`, `typecheck` · Expected: tudo verde.
- [ ] **Step 6: Commit** `feat(web): escolhe o que trazer do Herdr e do Orca`

---

### Task 5: Prova no navegador, uso real e entrega

**Files:**
- Create: `web/scripts/e2e-tool-import.mjs`
- Modify: `web/package.json` (`test:e2e:tool-import`), `.github/workflows/ci.yml` (passo `tool-import-e2e` após `typed-agent-e2e` e a conferência dele no fim)

**Interfaces:**
- Consumes: tudo acima; o agente de mentira e a preparação de `e2e-typed-agent.mjs`

- [ ] **Step 1: Escrever o roteiro**, com `HOME` temporário, `docs.json` e `profile-state.db` inventados e `claude` de mentira. Ele prova: a prévia das duas ferramentas; a conversa aberta fora do Nexus recusada; duas conversas trazidas, com `--resume` e a conta certa em cada chamada; nenhuma mensagem enviada ao agente; reabrir o diálogo mostra "já está no Nexus" e a conversa como aberta; pastas do Herdr e do Orca idênticas no fim; recarregar a página não repete o comando.
- [ ] **Step 2: Rodar e ver as capturas.** Run: `NEXUS_E2E_SHOTS=<pasta> npm run test:e2e:tool-import` · Expected: `"status":"PASS"`. Abrir as imagens de 320, 390, 768, 1024 e 1440 px, tema claro e escuro: prévia, carregando, recusa, resultado e vazio. Corrigir o que estiver errado e repetir.
- [ ] **Step 3: Uso real nesta máquina.** Com um Nexus de dados temporários e a pasta pessoal do dono só para leitura: a prévia mostra 8 pastas do Herdr e 11 do Orca, e as conversas abertas agora no Herdr aparecem bloqueadas. Registrar só contagens e tempos. Não trazer nada pelo dono.
- [ ] **Step 4: Verificação completa**, em partes simultâneas: testes Go (com `-race` nos pacotes tocados), lint Go, `go vet` para Windows e macOS, testes Web, build, `e2e-typed-agent` e `e2e-terminal-editing`.
- [ ] **Step 5: Commit** `test(workspace): prova a importação do Herdr e do Orca no navegador` e revisão da diferença inteira.
- [ ] **Step 6: Entrega.** Avisar a sessão `revisar-nexus-release-1-1-0`, enviar quando ela liberar, acompanhar o CI e combinar com ela a instalação.

## Ruling do plano

- A lista aceita só pastas que a ferramenta mostra, para a rota não virar leitura de títulos de qualquer pasta. Se estiver errado, custa pouco: é ampliar a validação.
- O agente que abriu e ainda não se registrou é coberto por 2 minutos de marca na memória do Nexus; reiniciar o Nexus nesse intervalo perde a marca.
- O comando digitado continua visível nos dados daquele terminal, como qualquer comando inicial, mas não entra no layout e não se repete.
