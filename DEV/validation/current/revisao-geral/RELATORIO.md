# Revisão geral de uso — aplicação local

Rodada de revisão de usabilidade/qualidade pedida pelo owner ("revisar todos os locais
e toda a aplicação, localizar problemas e facilitar o uso"). Escopo: CLI (`cmd/nexus`,
`internal/app`, `internal/tui`), `nexus doctor` e o estado real da instalação local
(`~/.local/share/ai-manager`), gates do `web/`. Sem commit/push.

Ambiente: `release/v1.0.0`, base `39a4e635`, working tree local. Dados do usuário não
foram apagados: toda ação destrutiva do `doctor` foi executada apenas em dry-run.

## Correções aplicadas

### 1. `--help` em subcomandos não existia (e às vezes executava o comando)

Antes, `nexus <cmd> --help` era lido como operando:

| Comando | Comportamento observado |
| --- | --- |
| `projects`, `plan`, `update`, `completion` | erro "subcomando desconhecido" (rc=1) |
| `runtime` | erro "Unknown runtime command" |
| `accounts` | abria a tabela de quota/TUI (com adoção de credencial do terminal) |
| `doctor` | rodava o diagnóstico completo |
| `agents` | listava agentes do projeto |
| `sessions` | falhava com "could not open a new TTY" |
| `export` | despejava o payload do export no terminal |
| `resume` | encaminhava `--help` ao Codex como *session id* |
| `current` | lia `--help` como nome de provedor |
| `release` | iniciava a TUI interativa de release |

Agora as páginas de ajuda são resolvidas **antes** do handler (`internal/app/cmd_help.go`),
existe `nexus help <comando>` e as telas nativas mais ricas (`web`, `control`, `tunnel`)
são delegadas em vez de substituídas. Conteúdo localizado em pt-BR/en/es
(`help.cmd.*`, `help.flags_label`, `help.examples_label`, `help.see_all`).

Verificação: `nexus <cmd> --help` responde rc=0 em 41 comandos + aliases
(`ls`, `ps`, `start`, `stop`, `attach`, `handoff`, `continue`, `ui`, `open`, `serve`, `rm`).

### 2. `nexus release --help` executava a TUI de release

Coberto pela mesma interceptação; hoje apenas imprime a página de ajuda.

### 3. Autocomplete desatualizado em quatro shells

A lista era hardcoded por shell e já tinha divergido: sem `setup`, `projects`, `agents`,
`plan`, `cost`, `accounts`, `runtime`, `run`, `paths`, `import`, `export`,
`issue-report`, `bindings`, `workspaces`, `release`, e com `projects` duplicado no bash.

Correção: `completionCommands()` é a fonte única; bash/zsh/fish/powershell derivam dela,
e o zsh usa a descrição localizada do comando. Teste cobre a cobertura e a ausência de
chave i18n crua.

### 4. `nexus serve` era documentado, mas não existia

`DEV/SPECS/ACTIVE.md` e o relatório de desktop prometem `nexus web` / `nexus serve`.
`nexus serve` respondia `unknown command`. Adicionado como alias de `web` (mesma página
de ajuda), de modo que a documentação passou a ser verdadeira.

### 5. `doctor --storage` não conseguia recuperar vários resíduos reais

Estado real da instalação antes da correção:

- **9 368** arquivos órfãos `runtimes.json.tmp.*` (388 KB) — o registro de runtimes não
  removia o temporário quando o `rename` falhava e não podava sobras antigas.
- **17** arquivos `usage.tmp.*` vazios em perfis — `quota.SaveUsage` deixava o temporário
  para trás em caso de falha de `rename`.
- 3 perfis com nome inválido (`codex/--with` 95 MB, `cursor/--json`, `cursor/(sem perfil)`)
  e diretórios sem `profile.json` nunca entravam na lista de recicláveis.

Correções: `internal/control/registry` remove o temporário no erro e poda
`runtimes.json.tmp.*` com mais de 1 h **sob o flock**; `internal/core/quota` remove o
temporário no erro; `doctor` reconhece o prefixo `usage.tmp.`, `runtimes.json.tmp.` na
raiz dos dados e define *ghost* como **nome inválido ou (sem registro e sem dados)**,
sempre condicionado a nada referenciar o perfil (defaults/bindings/SQLite).

Uma primeira tentativa tratou "sem `profile.json`" como ghost e quebrou
`TestPruneProfileStorageStrictAllowlistAndSymlinkSafety` (fixture sem `profile.json` mas com
conteúdo real). A regra final preserva qualquer diretório com `home/` ou `runtime/`
populado. Verificado depois: 0 arquivos `runtimes.json.tmp.*` remanescentes e os 17
`usage.tmp.*` classificados como `temp_leak`.

O `runtimes.json` não é mais consultado para decidir referência: é host-global e
transitório, e a limpeza não deve depender da máquina onde a varredura roda.

### 6. `doctor` culpava o Nexus por zumbi de outro processo

`process.memory` reportava WARN com "2 defunct child process(es): codex, sh". O zumbi real
era filho do daemon do próprio Codex (`codex app-server daemon`, 5 dias), não de uma
superfície Nexus — e a remediação sugerida ("reiniciar a superfície") não teria efeito.

Correção: só conta zumbis cujo **pai** é uma superfície Nexus (`procRoot` ganhou seam de
teste). Resultado no host: `process.memory` WARN → PASS.

### 7. Mensagens do launcher induziam ao erro

- `nexus codex:naoexiste` imprimia `⚡ [nexus] iniciando codex…` e só depois falhava.
  O banner agora vem depois da validação de provedor/perfil.
- Com zero perfis, um nome explícito errado respondia "no profiles configured" em vez de
  nomear o perfil pedido.
- `nexus zcode` (CLI não instalado) mandava criar conta em vez de instalar o CLI.
  Agora: `zcode is not installed: zcode binary not found in PATH. Install the zcode CLI, then run 'nexus doctor'`.

### 8. `nexus explain <provider>` sem perfis não indicava como resolver

Passou a imprimir a instrução acionável (`nexus accounts add <provider> <name>`), em pt-BR/en/es.

### 9. `help all` documentava flag inexistente e omitia as reais

A linha do `doctor` prometia `--recover` no comando errado e não citava `--storage` nem
`--prune-caches --apply`. Corrigido, incluindo `doctor terminal [--json|--recover]`.

No mesmo arquivo, o corpo do `help all` usava 60 argumentos posicionais `%s` para 62
ocorrências — formatação frágil que já tinha divergido. Trocado por `{{.P}}` nomeado.

### 10. Auditoria de armazenamento sem próximo passo

`nexus doctor --storage` mostrava o total reciclável e terminava. Agora aponta o caminho
(`--prune-caches` para pré-visualizar, `--prune-caches --apply` para liberar) e marca
`[GHOST: invalid name]` / `[GHOST: no profile data]` na listagem de perfis.

### 11. Porta ocupada só repetia o erro do kernel

`nexus web --port P` com a porta em uso devolvia
`failed to bind to 127.0.0.1:P: ... address already in use`, sem próximo passo.
Agora completa com `Another process is using this port; start with --port <other> or --port 0
to pick a free one`. Verificado nos três alvos de build (linux/windows/darwin) e com teste
`TestNewServerExplainsPortConflict`.

## Problemas identificados e não corrigidos

1. **Idioma misturado na CLI.** 87 literais em português hardcoded em `internal/app` e
   `internal/tui` (`"Projeto registrado com sucesso"`, `"Nenhuma sessão local encontrada"`…),
   enquanto a ajuda/erros seguem o locale resolvido (inglês neste host). Um usuário en/es vê
   as duas línguas no mesmo fluxo. Correção exige migrar essas strings para o catálogo —
   trabalho estrutural, fora desta rodada.
2. **`doctor` avisa (WARN) sobre provedor opcional não instalado** (`provider.zcode`).
   Para quem não usa zcode, é ruído; o status natural seria informativo.
3. **Perfis com nome inválido herdados de versões antigas** (`--with`, `--json`,
   `(sem perfil)`). A criação atual valida o nome (`profile name cannot start with '-'`),
   então o problema é legado; agora são recicláveis.
4. **`internal/nexus` não termina dentro do timeout padrão neste host.** Os testes do composer
   levam 7–36 s cada; o pacote estoura 10 min. Verificado em worktree limpo no HEAD `39a4e635`
   (também estoura `-timeout 180s`), e testes isolados passam — limitação do host, não da rodada.
   `TestCreateComposerSessionReturnsWhenIntelligenceHangs` é a mesma causa.
5. **`TestSessionHost_AttachedLeaseAcquireDoesNotLeakToPTY`** (20,11 s) falhou apenas na
   execução completa e passa isolado (0,07 s): flake por concorrência, não regressão.

## Números do estado local (dry-run, nada apagado)

- `nexus doctor --storage`: 26,4 GiB em `~/.local/share/ai-manager`, **11,98 GiB recicláveis**
  (caches de build dentro dos homes dos perfis, permitidos por allowlist estrita).
- Perfis: `codex/kiver.omegasistemas` 8,9 GB; `codex/kivergmail` 7,3 GB; `agy/kivervinicius-gmail` 4,0 GB.
- Resíduos detectados: 17 `temp_leak` (usage) + 3 `ghost_profile`; `runtimes.json.tmp.*` zerado.

## Gates

- `make web-verify`: **PASS 10/10** (`DEV/validation/FRONTEND_LATEST.md`).
- `go test ./internal/app ./internal/doctor ./internal/control/registry ./internal/core/quota ./internal/localization`: PASS.
- `gofmt -l` e `go vet` nos pacotes alterados: limpos.
- `golangci-lint`/`govulncheck`: indisponíveis no host (inalterado).
---

# Segunda rodada — superfícies do workspace Web

Método (tudo local, sem tocar dados reais):

- `node web/scripts/e2e-onboarding-accounts.mjs` — **PASS** (rail agrupada, "Em uso agora",
  toggle de troca automática, guia de 5 etapas).
- Smoke Playwright próprio (`/tmp/opencode/web-review.mjs`) sobre servidor de fixture isolado
  (`NEXUS_DATA_DIR` temporário): carrega `overview`, `chat`, `work`, `agents`, `sessions`,
  `resources`, `settings` em 1440×940, coleta erros de console/página, texto visível e
  screenshots; injeta falha 500 em `/api/v1/providers` para ler o estado de erro.
- `work` com `composerFlow: true` para revisar o Composer (vazio e diagnóstico de IA).
- Evidência visual: `/tmp/opencode/review/*.png` (antes/depois).

Resultado dos gates automáticos já existentes: **zero erros de console** nas sete superfícies
normais; o único erro é o 500 injetado de propósito.

## Correções aplicadas

### W1. Catálogo i18n com idioma trocado (en/es em português, pt em inglês)

Medido no próprio catálogo:

| Catálogo | Antes | Depois |
| --- | --- | --- |
| `en` com texto em português | 60 chaves | 0 (`language.ptBR` é o rótulo "Português (Brasil)", correto) |
| `es` com texto em português | 60 chaves | 0 |
| `pt-BR` com texto em inglês | 41 chaves (fora de `flow.*`) | 0 fora de `flow.*` |

Exemplos corrigidos: `common.actions` ("Ações" em inglês), `settings.fontDefault`
("Padrão"), `agents.advancedTitle` ("Avançado"), `settings.publicStatus*`,
`usage.claudeMultiAccountHint`, `shell.searchShortcut`, `nav.ptyCount`,
`hud.mascot.pendingCount`, `attention.*`, `terminal.retry`, `notifications.noNotifications`,
bloco `settings.cost*` (Cost Intelligence) e `settings.remote.*`.

Dívida residual medida: **40 chaves `flow.*`** continuam em português dentro de `en`/`es` e
**3 chaves `flow.*`** em inglês dentro de `pt-BR` (superfície Composer/Flow).

### W2. Data/hora seguia o idioma do navegador, não o da interface

`resources` mostrava "Atualizado: 2:36:59 PM" numa UI pt-BR (`toLocaleTimeString()` sem
locale). Criado `web/src/lib/localeDate.ts` (`formatLocaleTime`, `formatLocaleDateTime`,
`intlLocale`, datas inválidas → string vazia) com teste próprio, aplicado em
`UsageSurface`, `UsageAccountCard`, `ConsumptionBreakdownPanel`, `UsageDiagnosticsPanel`,
`OutputsSurface` e `BrowserSurface`.
Verificado: "Atualizado: 14:51:24".

### W3. "unknown" cru na interface

- Cabeçalho de Configurações: `vdev · unknown · Servidor local atualizado em unknown`.
  Agora só monta os fragmentos conhecidos (versão, commit, data localizada) — verificou-se
  "vdev".
- Barra de status, topbar e guia inicial exibiam "Nexus vunknown"/"vunknown". Agora a versão
  é omitida (ou "—" no guia) até o servidor informar uma real.
  Testes `versionHonesty.test.ts` e `taskbarHonesty.test.ts` atualizados para o novo contrato.

### W4. Erro de provedores com remediação errada

Com `/api/v1/providers` em 500, o banner dizia "Não foi possível verificar os provedores /
Você ainda pode adicionar um Projeto…" — texto herdado do fluxo antigo. Reescrito nos três
idiomas: "Contas, quota e sessões não puderam ser lidas agora. Verifique novamente; se o erro
persistir, reinicie o servidor local."

### W5. Abas de Configurações cortadas

Sete abas em `overflow-x: auto` sem indicação de rolagem deixavam "Notificações" e
"Acesso Remoto" fora da tela em 1440 px (e pior em 1280). Passaram a quebrar linha
(`flex-wrap: wrap`) — todas visíveis.

### W6. Rótulos truncados nos selects do Chat

`max-inline-size: 14rem` cortava "Automático (o Nexus escolhe)" e "Seguro — escrita fica com
o Lead". Largura para 18rem e `title` com o rótulo completo no `Select` compartilhado.

### W7. Topbar quebrava em três linhas a 1280 px

O botão "Pesquisar e executar comandos" quebrava e sobrepunha controles. Rótulo curto
("Pesquisar"/"Search"/"Buscar") + `white-space: nowrap`; o `title` mantém a descrição
completa.

### W8. Estilo inline em componente

`UsageAccountCard` usava `style={{ color: 'var(--nx-warning)' }}`; trocado por classe
`.cooldown` no SCSS Module (regra do AGENTS.md).

## Confirmado como correto (sem alteração)

- Composer vazio: "Configure uma IA para criar ou revisar planejamentos" com botões
  "Configurar Nexus Intelligence" e "Verificar IA novamente".
- Chat vazio: "Conversa vazia — escreva a primeira mensagem."
- Estados vazios de Agentes, Sessões, Recursos e Overview com instrução de próximo passo.
- `work` cair no terminal quando `COMPOSER_FLOW` está desligado é comportamento de flag, não
  bug de rota (verificado com a flag ligada).

## Gates desta rodada

- `make web-verify` — ver `DEV/VERIFY.md`.
- `node web/scripts/e2e-onboarding-accounts.mjs` — PASS.
- `tsc --noEmit`, `eslint` nos arquivos alterados — limpos.
- `vitest`: `localeDate`, `i18n`, `versionHonesty`, `taskbarHonesty` — PASS.

---

# Terceira rodada — fechar a dívida i18n de `flow.*`

Escopo pedido: traduzir as 40 chaves `flow.*` em português dentro de `en`/`es` e as 3 chaves
que continuavam em inglês dentro de `pt-BR`.

- `en.ts` / `es.ts`: 40 chaves `flow.*` traduzidas (`continueRecent`, `costConfirmation*`,
  `executionPreview*`, `leader*`, `maestro*`, `preflightReady`, `readyForExecution`,
  `recentRequests`, `revisionN`, `runHistoryUnavailable`, `runStarted`, `step*`, `stillWaiting`,
  `unsavedChanges`, `yourRequest`…), preservando placeholders `{{n}}`, `{{revision}}`,
  `{{budget}}`, `{{id}}` e termos de produto (Flow, Maestro, Agent, Composer, worktree,
  Execution Preview, GO, Preflight).
- `pt-BR.ts`: `flow.node.after` → "após {{dependencies}}", `flow.node.connectFrom` →
  "Conectar de {{title}}", `flow.deleteDraftConfirm` → "Excluir este rascunho? O objetivo, o
  contexto e o histórico serão descartados."

Medição (mesmo medidor das rodadas anteriores):

| Direção | Antes | Depois |
| --- | --- | --- |
| `en` com texto em português | 40 (`flow.*`) | **0** |
| `es` com texto em português | 40 (`flow.*`) | **0** |
| `pt-BR` com texto em inglês | 3 (`flow.*`) | **0** |

Varredura ampla (sem depender de igualdade com `en`) confirma: nenhum valor em `pt-BR` com
padrão de frase inglesa; nenhum valor acentuado português em `en`/`es` fora de
`language.ptBR` ("Português (Brasil)", rótulo correto).

`TestCatalogParity` continua verde (mesmo número de chaves nos três catálogos).

---

# Quarta rodada — literais pt-BR na CLI (primeiro lote)

Ajuda e erros da CLI seguem o locale resolvido, mas várias mensagens de comando eram
português fixo: um `nexus projects add` em inglês respondia em português.

Lote migrado para o catálogo (`internal/localization`, 17 chaves novas × 3 idiomas):

- `projects` — cabeçalho da lista, mensagem de sucesso, subcomando desconhecido e todos os
  erros de `add` (`pathRequired`, `nameRequiresValue`, `nameRepeated`,
  `isolationRequiresValue`, `isolationInvalid`, `unknownOption`).
- `resume` — "Buscando histórico…", "Nenhuma sessão local encontrada.", título e filtro do
  seletor, "perfil padrão" e "sessão selecionada não encontrada".
- `web open` — erro de instância não iniciada.
- Novo `resume.pickerNeedsTTY`: sem terminal o seletor respondia com o erro cru
  `could not open a new TTY`; agora explica as alternativas (`nexus sessions`,
  `nexus resume <id>`) no idioma ativo.

Verificado com o binário de auditoria:

```
$ nexus projects add            → provide the project path, e.g. nexus projects add /path/to/project --isolation worktree
$ nexus --lang pt-BR projects add → informe o caminho do projeto, ex: ...
$ nexus web open                → nexus web is not running for this user. Start it with `nexus web` ...
$ nexus --lang pt-BR web open   → nexus web não está em execução neste usuário. ...
$ nexus resume (sem TTY)        → The interactive session picker needs a terminal. Use `nexus sessions` ... `nexus resume <id>`.
$ nexus --lang pt-BR resume     → A escolha interativa de sessão precisa de um terminal. ...
```

Medição: literais com acento em `internal/app` + `internal/tui` caíram de **87 para 78**.
Testes: `internal/localization` (paridade dos três catálogos) e `internal/app` completos PASS,
incluindo `cmd_locale_test.go` (novo) que fixa o contrato en/pt-BR de `projects` e do seletor
de sessões.

Dívida remanescente medida nesse eixo:

- **TUI** (`internal/tui`, `internal/control/tui`) é português por desenho (cabeçalhos,
  atalhos, tabelas). Migrar a TUI inteira é projeto próprio; a decisão de produto precisa ser
  explícita antes.
- **`nexus cost summary/analytics`** imprime rótulos em português (`internal/app/cost_cmd.go`).
- Avisos de launch/failover e de Mission (`busy_failover.go`, `provider_supervised.go`,
  `control_cmd.go`) seguem em português.

## Achado bloqueante para o próximo lote de i18n da CLI (risco real)

Os avisos de launch/failover **não podem ser traduzidos isoladamente**: a classificação de
motivo em `internal/app/busy_failover.go` casa o texto das mensagens de outro pacote.

```
internal/app/busy_failover.go:143  strings.Contains(lower, "atualize antes de selecionar automaticamente")
internal/app/busy_failover.go:144  strings.Contains(lower, "inelegível para alocação automática")
internal/core/quota/eligibility.go:85  Message: "Quota desatualizada; atualize antes de selecionar automaticamente"
```

Traduzir `eligibility.go` (ou o texto casado) quebraria a decisão de fallback silenciosamente —
o `strings.Contains` deixaria de casar. A correção certa é substituir o casamento por texto por
um motivo tipado (`Reason` enum) em `quota.Eligibility`, e só então localizar as mensagens.
Isso fica registrado como próximo passo, não foi alterado nesta rodada para não introduzir
regressão de failover.

## Gate da terceira rodada

`make web-verify` — **PASS 10/10** (format, typecheck, lint, stylelint, null-arrays, test, i18n,
build, embed-sync, ui-markers). Relatório: `DEV/validation/FRONTEND_2026-12-16T19-19-15Z.md`.
A máquina estava sob carga extrema durante a execução (load average ~1500–2500), por isso os
tempos por etapa ficaram bem acima do normal (format 158 s, typecheck 91 s, test 76 s); nenhuma
etapa falhou.

---

# Quinta rodada — HUD E2E vermelho, tabela de `usage` e `sessions` sem TTY

## H1. `npm run test:e2e:hud` estava vermelho no HEAD (teste, não produto)

O suíte falhava em `locator.click: Timeout 30000ms exceeded` ao clicar na aba de
terminais: um `nx-dialog` interceptava todos os cliques.

Diagnóstico com sonda Playwright (`/tmp/opencode/dialog-probe.mjs`): o diálogo aberto é o
**guia de primeiro uso** (`Bem-vindo ao IAPro Nexus… Iniciar Tour Interativo`). Ele é um modal
legítimo de primeira execução, mas o script nunca o dispensava — `e2e-onboarding-accounts.mjs`
semeia a dispensa, `e2e-hud.mjs` não.

Confirmado que **não é regressão desta rodada**: `git show HEAD:web/scripts/e2e-hud.mjs` não
contém `iapro:welcome:v1:seen` e `git show HEAD:web/src/app/NexusWorkspaceSession.tsx` já tinha
o gate do modal na linha 515.

Correção no fixture (não no produto): semear `iapro:welcome:v1:seen=1` no `addInitScript` que já
ligava a HUD, com comentário explicando que onboarding é coberto pelo outro suíte.

```
$ SKIP_BUILD=1 node web/scripts/e2e-hud.mjs
Nexus HUD Web E2E: PASS      (antes: FAIL, rc=1)
```

## H2. `nexus usage` em português sob qualquer locale

A tabela não-interativa é a saída inteira do comando e estava fixa em português:

```
$ nexus --lang en usage
Nexus · Uso por grupo de modelo
PROVEDOR   PERFIL   CONTA   PLANO   5H   SEMANA   STATUS
```

17 chaves novas em `internal/localization/locales/active.*.json` (título, 8 cabeçalhos,
`(sem perfil)`, 4 estados, 2 estados vazios, dica de login). Os valores internos de status
(`SEM DADOS`, `SEM LOGIN`, `ESGOTADA`) continuam iguais — a tradução é só de exibição, para não
quebrar ordenação nem testes.

```
$ nexus --lang en usage
Nexus · Usage by model group
PROVIDER   PROFILE   ACCOUNT   PLAN   5H   WEEK   STATUS
...
$ nexus --lang es usage
PROVEEDOR  PERFIL  CUENTA  PLAN  5H  SEMANA  ESTADO
```

## H3. Rótulo de CLI instalada perdia a versão no truncamento

A coluna CONTA montava `nome + " · " + versão-detectada` com 20 caracteres e truncamento no
meio, produzindo `Claude Co…aude Code)` e `Codex · c…li 0.177.4` — o nome repetido aparecia e a
versão, que é a informação útil, era cortada.

Agora o rótulo extrai só o token de versão (`installedCLILabel`) e a coluna tem 21 caracteres:
`Claude Code 2.1.301`, `Codex 0.177.4`, `OpenCode 2.4.6`, `Cursor CLI 2026.08.11` (quando a
detecção do binário responde — ela é intermitente para o Cursor neste host).

## H4. `nexus sessions` sem TTY devolvia erro cru

`nexus sessions` em pipe/CI respondia `could not open a new TTY: open /dev/tty: no such device
or address`. Mesma classe do `resume`, que já tinha sido corrigida.

```
$ nexus sessions </dev/null
nexus: The session list needs a terminal. Use `nexus sessions --json` to see it as JSON
or `nexus resume <id>` to open a session.
$ nexus --lang pt-BR sessions </dev/null
nexus: A lista de sessões precisa de um terminal. Use `nexus sessions --json` para ver em JSON
ou `nexus resume <id>` para abrir uma sessão.
```

Aproveitado para localizar o resto da tela, que também estava fixa: título
("Nexus · Sessões recentes"), placeholder do filtro, colunas e o vazio — este último estava
`No sessions found.` **em inglês** dentro da UI pt-BR. 8 chaves novas.

## Evidência

```
$ go vet ./internal/tui/ ./internal/app/
$ go test ./internal/tui ./internal/app ./internal/localization -count=1
ok  internal/tui 0.120s
ok  internal/app 30.300s
ok  internal/localization 0.022s

$ go test ./internal/tui -run 'TestUsageTableFollowsTheLocale|TestInstalledCLILabel' -v
--- PASS: TestUsageTableFollowsTheLocale (pt-BR, en, es)
--- PASS: TestInstalledCLILabelKeepsTheVersion
```

Catálogos: 165 chaves idênticas nos três idiomas (`TestCatalogParity` verde).
Literais com acento em `internal/app` + `internal/tui`: 87 → 78 na rodada anterior; esta rodada
removeu os da tabela de uso (contagem abaixo).

## Dívida remanescente medida

- `internal/tui/usage_table_view.go` (TUI interativa) ainda tem atalhos e textos em português
  (`↑↓ ⏎ lançar…`, `Sessões %d`, `SEM DADOS — aguardando evidência…`).
- `internal/app/cost_cmd.go` (rótulos de `cost summary/analytics`) e avisos de failover seguem
  em português; os de failover estão bloqueados pelo casamento por texto documentado acima.

## H5. `projects prune` e dedupe de contas em português fixo

`projects prune` descreve uma operação destrutiva e o cabeçalho, o aviso de dry-run, o
"nada a remover" e a explicação de "mantido: N agente(s), layout=…" eram português fixo — um
operador em inglês lia a explicação em português antes de decidir passar `--apply`. O mesmo
para as linhas de `accounts dedupe` (removidos / perfis em uso / nenhuma conta duplicada).

10 chaves novas; verificado com o binário nos três idiomas:

```
$ nexus --lang en projects prune
=== Projects without usage evidence (0) ===
nothing to remove
$ nexus --lang pt-BR projects prune
=== Projetos sem evidência de uso (0) ===
nada a remover
$ nexus --lang en projects prune --nope
nexus: unknown option: --nope (use --apply, --include-opened or --json)
```

Teste novo `TestProjectPruneOutputFollowsTheLocale` fixa o contrato en/pt-BR.

## Medição final dos literais

| Momento | Literais com acento em `internal/app` + `internal/tui` (sem testes) |
| --- | --- |
| Início da rodada CLI | 87 |
| Após primeiro lote | 78 |
| Após tabela de uso + sessions + prune/dedupe | **71** |

Catálogos Go: **175 chaves** nos três idiomas (`TestCatalogParity` verde); catálogo web segue
com paridade (8 testes de `src/i18n` verdes).

O que resta são superfícies específicas, já catalogadas: `cost summary/analytics`
(12 rótulos), avisos de continuidade/Mission em `control_cmd.go` (12), a TUI interativa
(`usage_table_view.go`, atalhos e cabeçalhos), `tunnel_cmd.go` (4) e o bloco bloqueado de
failover.

---

# Sexta rodada — `nexus cost` localizado

`nexus cost summary` e `nexus cost analytics` são relatórios de **dinheiro** e estavam inteiros
em português sob qualquer locale — inclusive o `cost` sem argumentos (a ajuda) e o erro de
subcomando desconhecido.

Antes (com `--lang en`):

```
Usage: nexus cost summary ...
  Resumo local de custo sobre o ledger canônico de observações (somente leitura).
=== Resumo de custo (7 dias) ===
Projeto: / Fonte: / Desde: / Observações: / Taxa de erro: / Duração média: / TTFT médio:
Custo reportado (provedor): ... / Equivalente API: ...; inferido: ...; não classificado: ...
Top modelos: / falhas: N (P%) / custo não medido
```

Depois (33 chaves novas × 3 idiomas, total 208 por catálogo):

```
$ nexus --lang en cost summary
=== Cost summary (7 days) ===
Source:            LOCAL_COST_OBSERVATIONS
Observations:      0 (failures: 0)
Provider-reported cost: 0 µUSD
API equivalent: 0 µUSD; inferred: 0 µUSD; unclassified: 0 µUSD

$ nexus --lang es cost summary
=== Resumen de costo (7 días) ===
Fuente: / Observaciones: / Costo reportado (proveedor):

$ nexus --lang pt-BR cost summary
=== Resumo de custo (7 dias) ===
Observações:       0 (falhas: 0)

$ nexus --lang en cost
  Local cost summary over the canonical observation ledger (read-only).
  Full cost analytics report (same schema as the /api/v1/cost/analytics endpoint).

$ nexus --lang en cost nope
nexus: unknown cost subcommand "nope"; Usage: nexus cost summary ...
```

Detalhes que exigiram código, não só tradução:

- **Alinhamento das colunas.** `Observações:   %d` fixava o padding em português; "Observations"
  é mais longo e desalinhava. Novo `costField` calcula o padding a partir do rótulo já traduzido
  (`%-18s`).
- **Classes de custo por modelo.** O sufixo `", falhas: N (P%)"` e o prefixo `"custo: "` viraram
  chaves; `costAnalyticsModelCostLabel` agora itera as classes com chave de catálogo em vez de
  `fmt.Sprintf("reportado %d µUSD")`.

Testes ajustados de propósito (o contrato mudou de rótulo fixo para i18n):
`cost_summary_test.go` e `cost_analytics_cmd_test.go` fixam `localization.Set("pt-BR")` e
verificam conteúdo (`3 (falhas: 1)`, `33.3%`), não o padding. Teste novo
`TestCostHumanOutputFollowsTheLocale` cobre pt-BR/en/es.

## Medição final dos literais

| Momento | Literais com acento em `internal/app` + `internal/tui` (sem testes) |
| --- | --- |
| Início da rodada CLI | 87 |
| Após primeiro lote | 78 |
| Após tabela de uso + sessions + prune/dedupe | 71 |
| Após `cost summary/analytics` (sexta rodada) | **60** |

O único resíduo em `cost_cmd.go` é um **comentário** de código ("custo não medido" citado na
doc da função), não saída de usuário.

Restante por arquivo: `internal/tui/usage_table.go` 15 (TUI interativa),
`internal/app/control_cmd.go` 12 (avisos de continuidade/Mission), `internal/app/app.go` 8,
`internal/tui/usage_table_view.go` 6, `internal/app/tunnel_cmd.go` 4,
`internal/app/interactive_delegation.go` 4.

---

# Sétima rodada — TUI interativa, avisos de launch e bug de tradução no render

## T1. Bug real encontrado ao traduzir: render decidia colunas pelo título exibido

`toUsageTableRowsForWidth` e `renderAccountCells` escolhiam as células comparando o **texto do
cabeçalho** (`c.Title == "CONTA"`, `"SEMANA"`, `"5H"`). Ao traduzir os títulos, nada mais casava:
em `en`/`es` a coluna de conta vinha vazia e a de semana/status saía deslocada.

Evidência (TUI 100×40, mesma base de dados):

```
en:  1    AGY                                   —              OFF      ← conta vazia
pt:  1    AGY      AGY 1.5.32                    —              OFF
```

Corrigido introduzindo identidade estável (`colSpec.id`) separada de `title`:
`usageColumnSpecs`/`sessionColumnSpecs` são a única fonte de ordem, o render casa por `id`, e
`columnIDs()` expõe os ids para a view. Verificado depois nas três línguas (mesma base):

```
en:  1    AGY      AGY 1.5.32   | ACCOUNT | WEEK-AUSENTE | OFF
es:  1    AGY      AGY 1.5.32   | CUENTA  | SEMANA      | OFF
pt:  1    AGY      AGY 1.5.32   | CONTA   | SEMANA      | OFF
```

## T2. TUI localizada

Cabeçalho (`Contas/Sessões`, `/ filtro`, `c Continuar:on|off`), cabeçalhos de coluna
(`PROV`, `CONTA`, `5H`, `SEMANA`, `STATUS`, `SESSÃO`, `TÍTULO`, `MODIFICADO`, `WORKSPACE`),
mensagens de status (`Modo alterado para…`, perfil padrão, `não está configurado`, atualização de
cotas), ajuda de teclas, placeholders de filtro/perfil, modal de detalhe vazio e de remoção de
conta — todos por catálogo (39 chaves novas).

## T3. Avisos de launch/failover seguros

Traduzidos os avisos que **não** participam do casamento por texto: STICKY_LEAD
(indisponível/persistência), probe de quota Codex interrompido, `--accept-unverified-quota`
(fail-closed) e a mensagem de quota não verificável. Também `goal`/`run` (`nenhum projeto ativo`,
`decidir intenção`, `classificar e decompor`, `persistir plano`) e a linha de `projects agents`.

## Testes

- `internal/tui` ganhou `locale_testmain_test.go`: o pacote fixa **pt-BR** (as asserções existentes
  são do catálogo pt) e ganhou `useLocale(t, …)` com restauração — antes um `localization.Set("en")`
  vazava e fazia o resultado depender da ordem dos testes.
- `internal/app`: `useLocale` + asserções por conteúdo; `TestGoalModeIsDisabledWithoutOptIn` cobre
  pt-BR/en; `TestTunnelBoxKeepsItsFrame` garante que a caixa do túnel continua com 65 colunas em
  qualquer idioma.

## Medição final

| Momento | Literais com acento em `internal/app` + `internal/tui` (sem testes) |
| --- | --- |
| Início | 87 |
| Após `cost` | 60 |
| Após TUI/launch (sétima rodada) | **6** |

Catálogos: **312 chaves** idênticas nos três idiomas.

Os 6 restantes são conhecidos e justificados:

1. `cost_cmd.go` — **comentário** de código, não saída.
2. `busy_failover.go` — literal de **classificação** (`"inelegível para alocação automática"`)
   que casa o texto vindo de `quota/eligibility.go`; traduzir aqui ou lá quebra o failover.
3-6. `interactive_delegation.go` — **prompts enviados ao modelo** (instruções ao Lead), não UI:
   traduzi-los mudaria o comportamento do agente e deve ser decidido à parte.

Dívida remanescente visível (fora da métrica de acentos): o modal de detalhe de cota ainda tem
rótulos fixos (`Quota:`, `Leitura:`, `MODELOS & CAPACIDADE:`, `Configurar Provedor ·`,
`Informe o nome do novo perfil…`) e as mensagens de dedupe de contas sem acento em `app.go`.

---

# Oitava rodada — modais da TUI, dedupe de contas e avisos restantes

## O1. Modal de detalhe de quota e modal de novo perfil

`Limites & Quota`, `Conta:`, `Status:`, `Quota:`, `Leitura:`, `MODELOS & CAPACIDADE:` e todo o
modal "Configurar Provedor" eram português fixo — numa tela de quota/dinheiro.

```
pt-BR:  Conta:    ()   Status:   Quota:   SEM DADOS   Leitura: SEM DADOS · sem fonte · agora
en:     Account:  ()   Status:   Quota:   NO DATA     Reading: NO DATA · no source · now
es:     Cuenta:   ()   Estado:   Quota:   SIN DATOS   Lectura: SIN DATOS · sin fuente · ahora
```

Dois detalhes exigiram código:

- **Alinhamento**: `Conta:` (6) e `Leitura:` (8) têm larguras diferentes por idioma. O padding
  agora é calculado sobre os rótulos renderizados (`labelWidth`), então a coluna de valores fica
  alinhada nos três idiomas.
- **Cor da disponibilidade**: `availColor` comparava `availLabel == "SEM DADOS"`. Com o rótulo
  traduzido, todo status viraria vermelho. Agora decide por `AvailReasons.UnknownQuota` /
  `IsAvailable()`.

Novo `QuotaView.AvailabilityLabelKey()` mapeia o rótulo fixo do SDK (módulo externo) para chave de
catálogo, mantendo um único vocabulário e permitindo traduzir também o aviso de launch
(`✗ provider: SEM DADOS`) sem tocar no SDK.

## O2. Dedupe de contas duplicadas

`Contas duplicadas removidas em …`, `⚠ Contas duplicadas detectadas no mesmo provedor:` e
`Use \`nexus remove …\`` apareciam em português sob `--lang en` na listagem de contas e em
`nexus usage` (antes da tabela, em stderr).

## O3. Outros avisos de launch/CLI

`⚡ [nexus] Usando perfil: …` (com `quota inteligente` / `balanceamento round-robin`),
`revalidando N conta(s) … desatualizada(s)`, `Codex: N/M perfil(is) com quota atual validada`,
`Conta X vinculada ao perfil …`, `flow desativado: habilite …` / `mission desativada: habilite …`,
`Nenhum projeto encontrado.`, `=== WorkPlans do Projeto (…) ===`, as linhas de work plan e os três
erros de `plan show|compile|run` sem ID.

## Testes

- Novo `internal/tui/usage_modals_locale_test.go`: abre o modal de quota e o de novo perfil por
  tecla, em pt-BR/en/es, e exige título, os quatro rótulos de campo e o bloco de modelos em cada
  idioma.
- `TestCatalogParity` verde com **359 chaves** por catálogo.

## Medição e o que sobra

| Momento | Literais com acento em `internal/app` + `internal/tui` |
| --- | --- |
| Início | 87 |
| Após `cost` | 60 |
| Após TUI/launch (sétima) | 6 |
| Após modais/dedupe (oitava) | **6** (sem mudança na métrica de acento) |

A métrica de acento já não capta o restante: o que sobrou nesta rodada não tinha acento
(`Conta:`, `Limites & Quota`, `mesma conta`, `agora`). Varredura complementar por padrões
portugueses (`informe`, `nenhum`, `Usando`, `sem dados`, `desatualizad`) volta vazia fora de
comentários.

Sobram, por decisão:

1. `cost_cmd.go` — comentário de código.
2. `busy_failover.go` — literal de **classificação** de failover (casar por texto; traduzir
   quebra o roteamento). Precisa antes de motivo tipado em `quota.Eligibility`.
3. `interactive_delegation.go` — 4 **prompts enviados ao modelo**, não UI.

---

# Nona rodada — failover por motivo tipado e primeira revisão do HUD nativo

## N1. Classificação de failover deixou de casar por texto

`isStaleOrUnknownQuotaError` em `busy_failover.go` decidia a recuperação de quota comparando o
texto do erro (`strings.Contains(lower, "atualize antes de selecionar automaticamente")` etc.).
Isso era o bloqueio que impedia de localizar os avisos de failover: traduzir a mensagem de
`quota.Eligibility` quebraria a decisão em silêncio.

Mudança estrutural:

- `scheduler.CandidateEvaluation` ganhou `RejectReasonCode quota.EligibilityReason` (o motivo
  tipado já existia; agora é propagado em todos os caminhos de rejeição, incluindo
  `rotation.go`, que recomputa o código com o mesmo gate de `SelectBestProfile`).
- `SelectionResult.QuotaUnverifiable()` responde "seleção automática falhou por falta de quota
  verificável" lendo o código, não a mensagem.
- O launcher (`busy_failover.go`) usa o predicado tipado e o casamento por texto foi **removido**.

Avisos que antes não podiam ser traduzidos agora seguem o locale:

```
$ nexus --lang en codex   (com quota não verificável)
⚠ [nexus] realtime quotas unavailable; automatic selection refused (fail-closed).
  → use nexus codex:<profile> to pick an account explicitly, or nexus codex --accept-unverified-quota ...
$ nexus --lang pt-BR codex
⚠ [nexus] quotas em tempo real indisponíveis; seleção automática recusada (fail-closed).
  → use nexus codex:<perfil> para escolher uma conta explicitamente, ...
```

Teste novo `TestSelectionResultQuotaUnverifiableUsesTheTypedCode` fixa o contrato: `STALE_QUOTA`/
`UNKNOWN_QUOTA` acionam a recuperação; texto igual, sem código, **não** aciona mais; `AUTH_REQUIRED`
não aciona; resultado nulo é seguro. Os stubs de teste passaram a expressar o motivo tipado
(em vez de simular o texto português).

Aviso `⚠ …: todas as quotas principais chegaram a 0%; usando fallback auxiliar` também entrou no
catálogo (360 chaves por idioma).

## N2. HUD nativo — primeira revisão com evidência

Anteriormente registrado como "bloqueado por falta de gtk4/webkitgtk-6.0". Descoberta: isso vale
apenas para as **tags padrão**; com `DESKTOP_TAGS=production,gtk3` (o fluxo do `make build-hud`)
o build passa neste host:

```
$ go build -tags "production,gtk3" -o /tmp/opencode/nexus-hud ./cmd/nexus-hud
rc=0   (47 MB)
```

Execução sob Xvfb (:95–:99, 1440×900, xfwm4 como WM, `WEBKIT_DISABLE_COMPOSITING_MODE=1`,
dados isolados em `/tmp/opencode/emptyenv`):

- Processo inicia: `Nexus HUD started an embedded Core at http://127.0.0.1:34xxx` e o WARN
  esperado de tunnel não provisionado.
- Em uma das execuções o `xwininfo` mostrou uma janela `nexus-hud` com geometria **10×10+10+10**
  e captura de tela toda preta.
- Execuções seguintes não criaram janela visível; capturas ficaram pretas (296 bytes, 1-bit).

Conclusão honesta: **build e boot verificados**; a verificação **visual** não é conclusível neste
host (Xvfb sem compositor, janela sem conteúdo renderizado — não é possível distinguir bug do
produto de artefato do ambiente headless). Não toquei na sessão gráfica real do usuário.
Registro o bloqueio explícito: revisão visual do HUD exige sessão gráfica real (ou Xvfb com
compositor/llvmpipe funcional).

Toda execução foi encerrada (`pkill`); não restaram processos `nexus-hud`/`Xvfb`.

---

# Décima rodada — binário desktop (nexus-desktop) revisado visualmente

## D1. O desktop nunca havia sido exercitado; agora tem evidência

`cmd/nexus-desktop` compila com as tags de produção:

```
$ go build -tags "production,gtk3" -o /tmp/opencode/nexus-desktop ./cmd/nexus-desktop
rc=0   (47 MB)
```

Execução sob Xvfb 1600×1000 + xfwm4 + `WEBKIT_DISABLE_COMPOSITING_MODE=1`,
`LIBGL_ALWAYS_SOFTWARE=1`, dados e `HOME`/`XDG_DATA_HOME` isolados em `/tmp/opencode/desk`:

- Janela real **1280×800** criada (`xwininfo`: `0x400004 "IAPro Nexus"`).
- Log limpo: só o WARN esperado de tunnel não provisionado, sem erro de WebKit/GTK.
- Capturas: `/tmp/opencode/desk/welcome.png` (guia) e `/tmp/opencode/desk/after.png`
  (tela principal).

Interação foi exercitada: clique sintético via XTest fechou o guia e a tela principal
renderizou. A navegação das 5 etapas do guia por eventos sintéticos mostrou-se instável no
ambiente headless (alguns cliques caem na borda do botão quando o layout muda durante
"Verificando provedores…"); **não** tratei isso como bug de produto — é limitação do método.

## D2. Bug de i18n encontrado pela captura: "1 Providers"

O guia de primeiro uso mostrava a etapa em inglês no meio das outras em português:

```
antes:  1 Providers | 2 Contas | 3 Seu uso | 4 Balanceamento | 5 Pronto
depois: 1 Provedores | 2 Contas | 3 Seu uso | 4 Balanceamento | 5 Pronto
```

Corrigido em `onboarding.steps.providers` (pt-BR e es) e no bloco `onboarding.providers`:

| Chave | Antes (pt-BR) | Depois |
| --- | --- | --- |
| `onboarding.steps.providers` | `Providers` | `Provedores` |
| `onboarding.providers.title` | `Providers nesta máquina` | `Provedores nesta máquina` |
| `onboarding.providers.checking` | `Verificando providers…` | `Verificando provedores…` |
| `onboarding.providers.none` | `Nenhuma CLI de provider…` | `Nenhuma CLI de provedor…` |
| `onboarding.mode.projects.body` | `projetos, agents e tarefas` | `projetos, agentes e tarefas` |

Espanhol idem (`Proveedores`, `Verificando proveedores…`, `CLI de proveedor`).

Verificado na captura pós-build: `/tmp/opencode/desk/welcome.png` mostra
"1 Provedores" e "Provedores nesta máquina".

## D3. `nexus usage --json` carregava copy localizada

O JSON trazia `"error": "sem perfil configurado"` e
`quota_view.diagnostic_message: "sem perfil configurado"` — contrato de máquina dependente do
idioma da interface.

Agora `Error` e `DiagnosticCode` carregam o token estável **`PROFILE_NOT_CONFIGURED`**:

```
$ nexus usage --json | jq '.[0] | {error, diagnostic_code, unconfigured, qd: .quota_view.diagnostic_code}'
{"error":"PROFILE_NOT_CONFIGURED","diagnostic_code":"PROFILE_NOT_CONFIGURED",
 "unconfigured":true,"qd":"PROFILE_NOT_CONFIGURED"}
```

`TestUnconfiguredUsageRowsKeepInstalledProviderVisible` passou a falhar se qualquer copy
localizada reaparecer no payload.

## O que segue em aberto (explícito)

- **4 prompts de LLM** em `interactive_delegation.go` continuam em português. Não são UI: são
  instruções enviadas ao modelo que sintetiza a delegação. Traduzi-las muda o comportamento do
  agente e exige decisão de produto — registrado, não alterado.
- Navegação completa das 5 etapas do guia no desktop por evento sintético: instável no host
  headless. Revisão manual numa sessão gráfica real continua recomendada.

## Fechamento da décima rodada

- `make web-verify` **PASS 10/10** — `DEV/validation/FRONTEND_2026-12-16T23-36-29Z.md`
  (Vitest 1142/1142, paridade i18n 8/8, build/embed/ui-markers).
- A rodada anterior do gate havia falhado em `test` porque `OnboardingGuide.test.tsx` ainda
  exigia `Nenhuma CLI de provider encontrada`; o teste foi corrigido junto com o catálogo e
  passou a verde (7/7 isolado, 1142/1142 no gate).
- `node web/scripts/e2e-onboarding-accounts.mjs` → **PASS**, cobrindo as asserções novas
  (`Provedores nesta máquina` e o item de etapa via `getByRole('listitem')`, porque número e
  rótulo são spans separados — concatenar "1 Provedores" casaria só por acidente).

---

# Décima primeira rodada — HUD nativo: bloqueio de ambiente comprovado

Tentativa com o mesmo método que funcionou no desktop (Xvfb 1600×1000 + xfwm4 +
`LIBGL_ALWAYS_SOFTWARE=1` + `WEBKIT_DISABLE_COMPOSITING_MODE=1` + `HOME`/`XDG_DATA_HOME`
isolados + espera de 28 s), com diretório de estado **novo** para descartar estado residual.

## Resultado

```
0x400001 "nexus-hud": ("nexus-hud" "Nexus-hud")  10x10+10+10  +10+10
root6.png: 1600x1000, 1-bit, conteúdo todo preto (332 bytes)
h6.log: "Nexus HUD started an embedded Core at http://127.0.0.1:39025"
        + WARN esperado de tunnel; nenhum erro de WebKit/GTK
```

## Por que é bloqueio de ambiente, e não (só) bug

O HUD é **transparente por design**, e o próprio código declara a dependência de compositor:

```
cmd/nexus-hud/window_options.go
  Linux: application.LinuxWindow{ WindowIsTranslucent: true }
         // "GTK still needs the compositor for alpha blending. This is not
         //  equivalent to disabling theme/compositor shadows."
  BackgroundType:   application.BackgroundTypeTransparent
  BackgroundColour: application.NewRGBA(15, 17, 23, 0)
```

Neste host **não existe compositor**:

- `xcompmgr`, `picom` e `compton` não estão instalados;
- `xfwm4 --compositor=on` recusa ativar:
  `xfwm4-WARNING: Unsupported GL renderer (llvmpipe)` e `_NET_WM_CM_S0` continua ausente
  (testado também com `MESA_GL_VERSION_OVERRIDE=4.5`).

Sem compositor o alpha não é combinado: a janela translúcida não pinta conteúdo legível, e a
captura sai preta. A geometria 10×10 observada é consistente com a janela GTK sem pintura
(o estado default é 224×158, confirmado em `defaultHUDWindowState`).

## Alternativa de verificação tentada

Carregar a superfície nativa pelo servidor embutido do HUD (`?nativeHud=1`) com Playwright
também não serve: a rota exige bootstrap autenticado do desktop e responde **401**
(`aside[aria-label="Nexus HUD"]` count = 0), renderizando o shell comum.

## Conclusão

- HUD nativo: **build + boot verificados**; **verificação visual bloqueada pelo ambiente**
  (falta compositor; instalar `xcompmgr`/`picom` exige `sudo`, o que requer autorização do owner).
- A UI do HUD no navegador já é coberta por `web/scripts/e2e-hud.mjs` (**PASS**), que valida
  DOM, acessibilidade e persistência do nó — o que falta é apenas a camada de transparência/
  posicionamento nativa.

## Localização dos 4 prompts de LLM (autorizado pelo owner)

Os prompts de `interactive_delegation.go` são instruções enviadas ao modelo, não UI — por isso
ficaram de fora até aqui. Com a decisão do owner, passaram ao catálogo (6 chaves × 3 idiomas):
`delegation.singleTurnFailed`, `delegation.result`, `delegation.missionSettled`,
`delegation.missionFailure`, `delegation.actionWait`, `delegation.actionComplete`.

Detalhe que exigiu código, não só tradução: o prompt de falha interpola um token interno em
inglês (`"complete Mission"`, `"wait for Mission"`), que em português produzia a frase quebrada
"não conseguiu complete Mission". Novo `delegationActionLabel` mapeia o token para o verbo
localizado no prompt, mantendo o token cru na linha de log estruturada (em inglês).

```
pt-BR: "A Mission run_1 já foi admitida, mas o Nexus não conseguiu concluir a Mission. ..."
en:    "Mission run_1 was already admitted, but Nexus could not complete the Mission. ..."
```

Teste novo `TestDelegationPromptsFollowTheLocale` cobre pt-BR/en e garante que token desconhecido
passa intacto (sem inventar tradução).

### Situação final dos literais

| Momento | Literais com acento em `internal/app` + `internal/tui` |
| --- | --- |
| Início | 87 |
| Após `cost` | 60 |
| Após TUI/launch | 6 |
| Após prompts de LLM | **1** |

O único restante é um **comentário** em `cost_cmd.go` citando "custo não medido" na doc da
função — não é saída de usuário. Não há mais texto de interface ou prompt fixo em português.

## HUD nativo — decisão do owner e bloqueio de ferramenta

O owner autorizou instalar um compositor para completar a captura. A instalação **não pôde ser
executada por mim**: `sudo` neste host exige autenticação interativa
(`sudo: interactive authentication is required`), e `apt` sem root não instala.

Comando exato para o owner executar:

```
sudo apt-get install -y xcompmgr
```

Depois disso a captura fica reproduzível com
`/tmp/opencode/hud/run6.sh` mais `xcompmgr -a &` no lugar do `xfwm4`.

---

# Décima segunda rodada — HUD nativo capturado e i18n do HUD

Com o compositor instalado pelo owner, a captura do HUD nativo passou a funcionar, e ela
expôs dois problemas reais que nenhuma revisão anterior tinha visto.

## R1. HUD nativo finalmente capturado (o bloqueio era real, não bug)

Método que funciona: `Xvfb :78 -screen 0 1600x1000x24 +extension Composite` + `xfwm4`
(para dimensionamento) + `xcompmgr -a -r 8` (para alpha) + `NEXUS_FEATURE_NEX_V2=false`
(presenter legado, que usa o tamanho do estado) + `WEBKIT_DISABLE_COMPOSITING_MODE=1`.

```
0x400004 "nexus-hud"  260x64    (BAR)
0x400004 "nexus-hud"  360x520   (painel expandido após clique via XTest)
0x400004 "nexus-hud"  360x860   (conteúdo completo)
```

`xwd` da janela + `convert` produz capturas legíveis: barra com ícone, "Nexus", grip de
arraste, minimizar, anel de capacidade e chevron; painel com abas Barra/Mascote/Bandeja,
"Popup independente", cartão de capacidade, aviso "Quota não confirmada", "Tamanho do HUD"
e o rodapé. **A camada nativa (transparência, posicionamento, dimensionamento) está
verificada.** O presenter NexV2 sob Xvfb cria a janela 10×10 porque depende do work area do
monitor via Wails; o legado resolve o rect direto do estado — registrado como limitação do
presenter V2 em headless, não como bug de produção.

## R2. "Personalizado" cortado na borda do painel (corrigido)

A captura de 360 px mostrou o valor de `HudSizeControls` cortado no último glifo. Causa:
o texto alinhado à direita caía sob a faixa do scrollbar. Corrigido com
`scrollbar-gutter: stable` no `.popover`, `flex-wrap` + `padding-right: 8px` no `.header` e
`white-space: nowrap` no `.current` — recaptura mostra **"Personalizado" completo**.

## R3. Catálogos EN/ES contaminados com português (corrigido)

O teste `i18nKeysAudit` só valida existência de chave, nunca o idioma do valor. Resultado:
**74 chaves em inglês e 76 em espanhol continham português**, incluindo botões globais:

```
en.common.close = 'Fechar'     es.common.close = 'Fechar'
en.common.delete = 'Excluir'   es.common.clear = 'Limpar'
en.common.retry = 'Tentar novamente'
en.flow.createManual = 'Criar manual'   en.browser.title = 'Navegador Nexus'
```

Corrigidas por mapa explícito (`/tmp/opencode/i18n/fix_leaks*.py`) com verificação por
léxico: sobraram **0** valores iguais ao pt-BR com marcadores portugueses em en e es.

## R4. O HUD inteiro estava em português (corrigido)

59 literais fixos em 6 arquivos, além de 5 chaves `t()` referenciando keys inexistentes.
Novo bloco no catálogo (5 grupos × 3 idiomas, 105 chaves): `hud.shell`, `hud.capacity`,
`hud.settings`, `hud.assistant`, `hud.proactivity`, `hud.actions`.

Detalhe que exigiu código: `formatSource` recebia o token e devolvia `'Sessão'` fixo —
agora mapeia para `hud.capacity.sourceSession` via `t`. E `NexProactivityControls` /
`HudCapacityCard` não tinham `useTranslation`; adicionado.

Teste novo `hudLocale.test.tsx` (5 casos) renderiza capacidade, settings e proatividade em
en e es e falha se qualquer palavra portuguesa reaparecer.

```
vitest run src/features/hud src/i18n   → 18 files, 107 tests passed (+5 novos)
tsc --noEmit                            → limpo
eslint src/features/hud src/i18n        → limpo
```

## R5. Ainda há 201 literais crus em 45 arquivos (não corrigido nesta rodada)

Varredura do resto do app (excluindo `t('key','fallback pt')`, que é permitido):
Settings/RemoteAccess (27), BrowserSurface (17), SettingsSurface (17), NewAgentModal (14),
VoiceSettings (9), useFlowDraftEditor (9)… Esses arquivos **não têm namespace de catálogo**
(`remote` nem existe), então cada um exige criar chaves, não só substituir. Registrado como
dívida quantified, não como resolvido.

## Fechamento da décima segunda rodada

- `make web-verify` **PASS 10/10** — `DEV/validation/FRONTEND_2026-12-17T13-15-15Z.md`
  (187 arquivos de teste, 1147 testes, paridade i18n 8/8).
- 13 literais adicionais corrigidos porque a chave já existia no catálogo
  (`SettingsSurface`, `BrowserSurface`, `ComposerReadOnlyHistory`), com `useTranslation`
  adicionado onde faltava. `vitest` dessas três áreas: 217/217.
- Dívida restante medida e não maquiada: 201 literais crus em 45 arquivos, sem namespace de
  catálogo correspondente — trabalho de criação de chaves, não de substituição.
