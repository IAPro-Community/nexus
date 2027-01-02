# Experiência de trabalho no celular e no computador — evidências de 27/12/2026

Primeira fase: base `9448d9f2`, código homologado em `318504091c09`. Segunda
fase, que fechou os itens pendentes: base `b9327483`, código homologado em
`fb6c3e60`. Depois do envio, o CI levou a duas correções: `logo.png` de volta ao
pacote (`bbdc27a8`) e a barra de teclas do terminal (`d652bf82`). Decisão de navegação: [ADR](../architecture/ADR-phone-navigation.md).

## Veredictos

| Escopo | Veredicto | Motivo |
|---|---|---|
| Técnico local | **GO** | web, Go, desktop Linux nativo, análise estática e 30 suítes E2E passam no mesmo código |
| UX automatizada | **GO** | 25/25 jornadas em dois motores; 27/27 objetivos cegos, conferidos no servidor |
| E2E remoto controlado | **NÃO VERIFICADO** | exige ambiente externo autorizado; `remote-access` não foi executada |
| Aparelho físico | **NÃO VERIFICADO** | o WebKit usado é o do Playwright em Linux, não um iPhone |
| Desktop Windows e macOS | **NÃO VERIFICADO** | a homologação local do Windows, sem assinatura, passou no CI em `13043dc6` e `f6794df2`; a certificação nativa dos dois sistemas foi pulada |
| CI no código final | **GO** | todos os fluxos passaram em `f6794df2`; só foram pulados a certificação nativa e a prévia de publicação |
| Distribuição | **BLOCKED** | nada foi publicado nem assinado |

## Segunda fase: itens que estavam pendentes

| Item | Antes | Agora |
|---|---|---|
| Desktop nativo | não compilava nesta máquina | compila, passa em `go vet` e nos testes em contêiner, com GTK3 e GTK4; abre e desenha a tela inicial em tela virtual |
| Motores | só Chromium | 25/25 jornadas em Chromium e em WebKit |
| `browser-design-inspect` | falhava | passa sem mudar o teste: o telefone mostra o navegador que está aberto |
| `docs-search` | não executado | passa contra o site local |
| `web/dist` | 7999,3 de 8000 KB | 7538,9 de 8000 KB (6% livres), mesmo limite |
| Conversa em outro projeto | exigia trocar de projeto antes | pela busca, pelo botão Novo ou pelo seletor acima da mensagem; o texto escrito vai junto |
| Parar um agente | 5 ações na avaliação cega | 4 ações, contando digitar o nome; visível com a palavra "Parar" (2 toques) ou pela busca; a confirmação continua |
| Limite de conta | nunca exercitado | medido, vencido e nunca lido, pela leitura oficial `account/rateLimits/read` de um servidor Codex de teste e pelo SDK real |

O espaço veio de não publicar ícones repetidos e de compartilhar bibliotecas
entre a página e a janela do Nex. O custo: a janela do Nex passou a carregar
373,3 KB ao abrir, eram 337,6 KB. A página principal caiu de 745 para 740,6 KB.
O build agora também limita o que é carregado ao abrir.

### Defeitos achados nesta fase

| Prioridade | Defeito | Prova |
|---|---|---|
| P1 | Parar uma resposta logo depois de enviar não parava o agente: o pedido era recusado enquanto ele abria, e o erro era descartado. Falhava em todas as primeiras tentativas medidas | `sandbox_early_stop_linux_test.go`: 20 s antes, 0,05 s depois; J21 para três vezes no primeiro instante |
| P1 | Parada pedida pela busca fechava antes da resposta; uma falha passaria em silêncio | `StopAgentButton.test.tsx`; J25 perde o primeiro pedido de propósito |
| P1 | O resultado de uma segunda tentativa de parar podia não aparecer | visto só no WebKit; J25 |
| P2 | Ao abrir conversa de outro projeto, a tela podia voltar ao projeto anterior | J26 |
| P2 | Mensagem que falhou ao enviar se perdia ao trocar de projeto | `ChatLink.test.tsx` |
| P2 | Conta nunca lida mostrava horário de leitura | `usageModel.test.ts`; J12 |
| P3 | O seletor de projeto trocava na primeira seta do teclado | `ChatLink.test.tsx` |

| P3 | A idade da leitura do limite ficava escondida em "Detalhes" | três avaliadores; J12 |
| P3 | "Copiar" aparecia sob uma resposta ainda vazia | `assistantMarkdown.test.tsx` |

Uma revisão independente do código encontrou parte deles; os outros vieram da
execução das jornadas e dos avaliadores.

### Falhas do CI em `b9327483`

| Falha | Causa | Correção |
|---|---|---|
| Community PR Checks, testes de isolamento | o Ubuntu 24.04 do executor bloqueia namespaces sem privilégio | o fluxo libera no executor descartável, como o CI principal já fazia |
| CI, teste de navegador | `workspace-snapshots` media antes de a tela se ajustar; em `mobile-flow` a causa era outra (ver `13043dc6`) | o primeiro espera o ajuste e passou no CI |
| Homologação Windows, `TestMissionAdmissionSettingsReadFailure…` | o cenário do teste não produz erro de leitura no Windows | o cenário agora vale nos dois sistemas e verifica a si mesmo |

Nenhuma verificação foi desligada.

### Falhas do CI em `7dfcce58`

Cinco fluxos falharam pelo mesmo teste, `export-nex-art.test.mjs`: a redução do
pacote tinha retirado `logo.png`, que o contrato do build mantém por
compatibilidade. O arquivo voltou (107 KB) e o teste não mudou. A verificação
do navegador interno (que não roda os E2E), o CodeQL, o AgentWire e o Remote Connect passaram nesse commit.
A falha interrompeu a homologação do Windows e impediu, no CI principal, os
testes de navegador e o desktop Linux, que só rodaram em `13043dc6`.

O defeito passou aqui porque `make web-verify` roda só o `vitest`; os testes
Node e `check:styles` só rodam em `npm run quality:full`, que é o que o CI usa.

### Falha do CI em `13043dc6`

`mobile-flow` acusou a tecla Tab fora de uma tela de 320 px. Era defeito do
produto: as teclas diretas e as do editor dividem a mesma barra rolável, e sair
do editor mantinha a rolagem. Com as fontes daqui, Tab ficava a 1 px da borda e
o teste passava; com as do CI, sumia. A barra agora volta ao início ao trocar de
modo, e o teste força a rolagem para não depender da fonte. A espera colocada
antes nesse ponto partia de um diagnóstico errado.

No mesmo commit passaram a homologação do Windows (sem assinatura), o desktop
Linux, os testes de isolamento e a suíte Go com detector de corrida.

### Repetição após `d652bf82`

As 25 jornadas passaram no Chromium (p95 do toque 48 ms) e duas vezes no WebKit
(48 e 56 ms). Antes disso, com a máquina em carga 30 a 46 para 10 núcleos por
causa de outro projeto, houve duas falhas que não se repetiram: toque de 152 ms
no Chromium e, no WebKit, o botão Enviar desativado por 8 s depois de uma parada
(J21). Em 24 repetições dirigidas ele voltou em cerca de 1,5 s. A causa dessa
segunda falha não foi provada. As execuções cegas não foram refeitas: valem para
`fb6c3e60`, e a única mudança de tela desde então é a posição da barra de teclas.

### Aviso de tarefa concluída sobre o Enviar

O aviso ficava embaixo, à direita, em todas as telas, sobre o Enviar do chat e as
abas do telefone. Agora fica no topo. Nas listas do telefone, Agentes e Projeto,
fica acima das abas: no topo ele cobria o botão Novo, falha achada pela J26 na
primeira tentativa de correção. A nova jornada J27 termina uma tarefa de verdade
e confere o Enviar, o Novo e as abas em sete telas; falhou antes e passa depois.
As 26 jornadas passaram no Chromium (p95 do toque 72 ms) e no WebKit (56 ms), e
`npm run quality:full` passou com 1834 testes. Duas execuções do WebKit ao lado
de outra tarefa pesada não abriram a primeira página em 8 s; sozinhas, abriram.
O CI ainda não rodou nesta mudança.

### CI em `f6794df2`

Todos os fluxos passaram, inclusive o E2E de navegador que tinha acusado a tecla
escondida. Um job do Community PR Checks (`Windows Web TypeScript`) estourou o
tempo baixando o repositório, antes de verificar qualquer coisa, e passou na
segunda tentativa, no mesmo commit.

## Primeira fase: diagnóstico e correções

| Prioridade | Defeito | Situação |
|---|---|---|
| P1 | O cartão de decisão não dizia qual agente perguntava; um avaliador aprovou o pedido errado | corrigido |
| P1 | "Parar" era confirmado com o agente vivo depois de uma troca manual de conta | corrigido, RED/GREEN em `agent_stop_handoff_test.go` |
| P1 | A lista de agentes sumia com erro ou lentidão do servidor | corrigido: fica na tela, marcada como desatualizada |
| P1 | O chat não aceitava imagem, arquivo nem áudio | corrigido, bytes conferidos no processo do agente |
| P2 | Escolha automática de conta sem saída quando o limite não foi medido | corrigido: oferece até 3 contas que servem |
| P2 | "Cota atualizada com sucesso" sem leitura alguma | corrigido |
| P2 | Link de conversa antiga abria outra conversa | corrigido |
| P2 | Repetir o envio descartava arquivo novo; áudio não tocava; arquivo removido ficava no servidor | corrigido |
| P2 | Sem busca global, filtros e parada no telefone | corrigido |
| P3 | Vários áudios longos podiam exceder o tamanho de um argumento do sistema | corrigido |

## Baterias de teste

**Jornadas determinísticas** (`npm --prefix web run test:e2e:work-journeys`):
servidor, SQLite, Git e PTY reais, 12 projetos e 32 agentes, CLIs de teste.

| | Chromium | WebKit |
|---|---|---|
| Jornadas | 25/25 | 25/25 |
| Resposta ao toque, p95 com 30 agentes | 56 a 96 ms | 48 a 72 ms |

O maior valor veio com os dois motores rodando ao mesmo tempo. J18 confere só a
tela, com papel simulado; a autorização é coberta pelos testes Go. J19, a
atualização do PWA, está em `test:e2e:pwa-lifecycle`. Numa execução com três
bancadas simultâneas, o WebKit passou de 8 s para abrir uma página em J23; passou
nas execuções com menos carga.

Acessibilidade: nenhuma violação crítica ou séria do axe no início e na busca (320,
360, 820 e 844 px), na busca do computador e no chat (320 px). Estouro horizontal:
zero no início nessas larguras e no chat em 320 e 390 px.

**Demais suítes E2E locais:** as 30 passam em Chromium. Na rodada final, 28 passaram
de primeira. `smart-layouts` recarregava antes de o servidor gravar o modo
dividido; agora espera por isso e passou 4 de 4. `hardening-verify` exige que o
foco volte em 250 ms; falhou uma vez com cinco suítes em paralelo e passou 7 de 7 ao
repetir, sem mudança. Outras duas (`project-intelligence`
e `composer-vague`) falharam antes disso porque a bancada encontrava o Maestro
instalado na máquina, preso numa trava deixada por um processo encerrado. A
bancada agora usa sempre o Maestro de teste.

## Gates em `fb6c3e60`

| Comando | Saída |
|---|---|
| `make web-verify` | 0 |
| `npm run quality:full`, após devolver `logo.png` | 0 |
| `go test`, 78 pacotes com teste | 0 |
| `go build`, `go vet` e `go test` de `cmd/nexus-desktop`, `cmd/nexus-hud` e `internal/desktop`, GTK3 e GTK4 | 0 |
| `golangci-lint`, sem os três pacotes acima | 0 |
| `govulncheck`, sem os três pacotes acima | 0, nenhuma vulnerabilidade |
| `node scripts/docs-verify.mjs`, depois das novas capturas | 0 |

## Limites conhecidos

- No chat e no terminal do telefone, o aviso de tarefa concluída cobre por até
  7 s a barra do topo. Dá para fechá-lo antes.
- No computador, os cartões de pergunta de outros agentes ficam à direita até
  serem respondidos ou fechados. Com três deles, cobrem o Enviar do chat. Ainda
  não corrigido.
- A aba Chat abre a última conversa; uma nova exige "Conversas" e "Nova conversa".
- Nomes de projeto são cortados no cabeçalho do telefone.
- A divisão da tela é gravada no servidor meio segundo depois da mudança.
  Recarregar antes disso volta à divisão anterior.

- Nenhum provedor de IA real foi chamado: arquivos e limites foram provados com
  CLIs de teste que falam o mesmo protocolo.
- Uma trava órfã do Maestro 1.3.1 no projeto (`.orquestrador/runtime/*.lock*`)
  faz cada consulta de estado esperar 5 s, e criar um plano passou de 30 s. A
  correção cabe ao Maestro.
- `SandboxAvailable()` responde que há isolamento quando o `bwrap` existe, mesmo
  que o sistema o bloqueie, como o Ubuntu 24.04 faz por padrão.
- A janela do Nex não se recupera sozinha se um arquivo da versão anterior sumir.
- `:global(...)` aninhado em SCSS Modules não funciona neste build. Há usos
  antigos sem efeito em `UsageDiagnosticsPanel`, `AccessCodeGate`,
  `ComposerSurface`, `DirectorAgentPanel` e `NexusShell`.

## Adendo de 28/12/2026 — Pílula da versão e remoção dos limites conhecidos

Todas as alterações foram aplicadas na `release/v1.0.0` preservando o WIP pré-existente do workspace (`internal/core/provider/adapters/codex/`, `nex-v2/`, `browser/`, `auto-restore` e `remote-recovery`).

| Item | Antes | Agora |
|---|---|---|
| Pílula da versão | removida do cabeçalho | restaurada no cabeçalho do menu lateral (`ProjectRail`, `[data-testid="rail-version-pill"]`), clicável para *Configurações → Geral*, ocultando `unknown`, com indicador de atualização e leitura unificada via `useSystemInfo()`; a versão na taskbar também ficou clicável |
| Deck de Atenção no desktop | até 4 cartões expandidos empilhados podiam cobrir `Enviar` | `AttentionNotificationManager` exibe no máximo 1 cartão expandido (`APPROVAL` > `QUESTION` > `ERROR`) + barra compacta de fila (`Anterior`/`Próxima`/`Recolher`), mantendo o `<Toaster>` do Sonner intacto; `Enviar` livre em `1280×720`, `1440×900` e zoom `200%` |
| Aviso de tarefa concluída | podia cobrir a barra do topo no chat e no terminal do celular | `noticePlacement` explícito (`below-topbar`, `below-terminal-header`, `below-chat-bar`, `above-tabs`), timeout de 5 s para avisos de sucesso sem ação e `X` com alvo de 44 px no mobile; Sonner alinhado ao mesmo deslocamento |
| Nomes longos no celular | cortados por `max-width: 130px` (`90px` em 360 px) | removidos os limites fixos em `06-responsive-core.css` e `15-context-and-responsive.css`, corrigida a especificidade de `.nx-topbar__context.nx-topbar__context`, `flex: 0 0 auto` em `.nx-topbar__status`, avatar oculto em `<= 480 px`, chevrons ocultos em `<= 360 px`, `ProductUpdatesCenter` movido para o menu `...` (`ProductUpdatesDialog`) no celular e quebra em até 2 linhas (`114 px` úteis em `320 px`, `179 px` em `390 px`, zero corte dos botões da direita) |
| Nova conversa no chat do celular | exigia *Conversas → Nova conversa* | botão direto `+ Nova` (`[data-tour="chat-phone-new"]`) na `.phoneBar` (ícone com `aria-label` em `< 380 px`), abrindo nova conversa em 1 toque |
| `:global(...)` em SCSS Modules | 8 arquivos com regras descartadas no build | `web/scripts/css-module-scope.mjs` agora desempacota `:global(...)` sem hashear classes globais nem vazar `:global(` (asserção adicionada em `build.mjs`; 0 ocorrências em `bundle.css` e `nex-v2.css`) |
| Minificação de `calc()` | `.replace(/ ?\) ?/g, ')')` em `build.mjs` removia espaço antes de `+`/`-`, invalidando 6 regras (incluindo `top:` do Deck) | regex corrigida para preservar espaço antes de `+`/`-` + asserção de build contra `/(?:var|env)\([^)]*\)[+-]/` (`broken calc ops: 0`) |
| Outros atritos corrigidos | contraste de `.badgeCount` e alvos `< 44 px` no Browser interno; ausência de *Novo Agente* na barra de Agentes com lista populada; erro global sem botão fechar; persistência de split aguardando 500 ms; clipping da taskbar e da pílula em zoom `200%` | todos corrigidos no escopo |

### Evidências executadas em 28/12/2026

> **Nota sobre compilação Go:** o `go build` direto no working tree falhou por erro pré-existente no WIP não commitado em `internal/core/provider/adapters/codex/shared_store.go` e `shared_sqlite.go` (não alterado por esta tarefa). O binário de verificação foi compilado de forma isolada a partir de `HEAD` limpo + `internal/control/web/embedded` recém-gerado (`IAPro Nexus 1.0.1`).

| Verificação | Resultado |
|---|---|
| `check:styles`, `lint`, `lint:styles`, `typecheck` | **0 erros** (1 aviso pré-existente em `BrowserSurface.tsx:921`; 0 regressões de token parity) |
| `format:check` | passou nos arquivos desta tarefa; 5 arquivos alterados simultaneamente no WIP (`nex-v2` e `locales`) não foram reformatados |
| `npm --prefix web run test` | **31/31** testes Node e **297/297** arquivos Vitest (**1866/1866** testes) |
| `npm --prefix web run build:check-budget` | **PASS** (`dist/` `7619.0 KB / 8000.0 KB`, `0` `:global(`, `0` `calc()` quebrado) |
| `test:e2e:design-review` | **24/24** capturas, 0 overflow, 0 recorte, 0 alvo `< 44 px`, 0 violação axe |
| `test:e2e:mobile-flow` | **23/23 PASS** |
| `test:e2e:smart-layouts` | **PASS** (split e isolamento persistidos após reload) |
| `test:e2e:composer-themes` | **20/20 temas PASS** |
| `test:e2e:notice-answer` | **4/4 PASS** |
| `test:e2e:work-journeys` | **26/26** jornadas funcionais/acessibilidade/layout **PASS**, incluindo **J27** (8 telas com terminal mobile e chat `+ Nova`) e **J28** (`v1.0.1`, Deck `<= 1` cartão e `Enviar` livre, `+ Nova` em 1 toque, topbar mobile `320`/`390`). `P95`: `64 ms` na rodada anterior e `152–184 ms` sob carga do host (`load average: 33.60`) |
| Visual QA (`320–1440 px`, zoom `200%`, `flat`, `light`, `high-contrast`) | **34/34** capturas, 0 overflow, 0 erros de página/console; capturas inspecionadas visualmente |

## Como reproduzir

```bash
npm --prefix web run build
go build -trimpath -o nexus ./cmd/nexus
NEXUS_E2E_BINARY=$PWD/nexus npm --prefix web run test:e2e:work-journeys
```

Avaliação cega: `node web/scripts/usability-driver.mjs serve <pasta> phone <0|1|2>`
abre a bancada. WebKit: `NEXUS_E2E_ENGINE=webkit`. Quem avalia usa só `look`, `tap`, `type` e `report`.
