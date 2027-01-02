# Homologação do Nexus Manager — 2026-12-17

Ambiente: Linux, Go 1.26.12 (toolchain do `go.mod`), Bun 1.3.9 (`packageManager`),
Node 22.17.0, Chrome via Playwright. Branch `release/v1.0.0`.

## Como abrir

```bash
cd /projetos/nexus
make build
./nexus web --port 7788 --no-open
./nexus web open      # abre com o token de bootstrap; sem ele a UI mostra 403
```

URL: `http://127.0.0.1:7788` → projeto → **Contas** → aba **Manager**.

O token de bootstrap é de uso único e nunca vai para URL de log ou histórico do servidor
(`#nexus_bootstrap=…` é fragmento do cliente).

## O que foi corrigido nesta rodada (com evidência)

### 1. Barras de quota sobrepostas na tabela do Manager

Medição antes/depois no DOM real:

| Medida | Antes | Depois |
| --- | --- | --- |
| altura do container da janela | 29 px | 49 px |
| altura do `Progress` | 7 px | 26 px |
| sobreposição entre janelas | sim | não |

Causa: `.nx-progress` tinha `height: 7px` fixo e continha o `<small>` do rótulo (17 px), que
transbordava para a linha seguinte do grid. Trilha passou a ser `::before` com 7 px; o
elemento mede a altura real.

### 2. Estado vazio da tabela

Antes: cabeçalho da tabela e a mensagem jogada **abaixo** dela — lia-se como tela em branco.
Depois: mensagem dentro do `<tbody>` com `colSpan`, centralizada. Quatro testes novos cobrem
o caso (`ManagerAccountsPanel.test.tsx`).

### 3. `caption` acessível na tabela

Adicionado com `.nx-sr-only` (utilitário global existente). Auditoria: 0 controles sem nome
acessível, todos os `th` com `scope`, contraste do rótulo secundário 14.24:1, setas movem o
foco entre as abas (`role="tab"` + `aria-selected`).

### 4. Autorização do Manager validada no backend (não na UI)

Os dois handlers checavam disponibilidade **antes** de autenticar, devolvendo 503 a clientes
sem sessão (vazamento de estado interno + 403 mascarado). Ordem corrigida e teste novo:

```
TestManagerAssignmentsRequireControllerSession
  viewer session is forbidden      → 403 em GET e PUT
  unauthenticated request          → 403
  manager response never carries   → sem token/cookie/secret/password
```

`go test -tags "gtk3" ./internal/control/web` → ok (191 s).

### 5. Notices de dependências e manifesto visual

- `docs/legal/THIRD_PARTY_NOTICES.md` ganhou `dompurify` 3.5.1, `marked` 18.4.2 e
  `xterm-addon-search` 0.13.0 (erro real de `verify-release-docs.mjs`).
- Manifesto visual recapturado no SHA do HEAD; `docs-verify` completo passa
  (270 Markdown, 33 assets).
- Bug no `docs-capture.mjs`: a promise de `waitForResponse('/shell')` era criada antes do
  `try/catch`, então o Node encerrava por *unhandled rejection* e o diagnóstico rico nunca
  rodava. Corrigido com `.catch` na criação.

## O que foi homologado de fato

| # | Critério do goal | Estado | Evidência |
| --- | --- | --- | --- |
| 1 | Abertura do Manager | PASS | aba Manager renderiza com dados reais |
| 2 | Contas existentes | PASS | 8 contas do host (agy×3, claude×2, codex×2, opencode) |
| 3 | Cadastro de assinatura | PARCIAL | botão "Cadastrar conta" abre o modal de perfil; metadados de assinatura (valor/moeda/renovação) não existem no schema atual |
| 4 | Conexão de conta | PASS | "Conectar com 1 clique" para sessão de CLI detectada (cursor) |
| 5 | Edição de responsável | PASS | "Kiver Omega" salvo e persistido |
| 6 | Alteração de titularidade | PASS | "Empresa" salvo e exibido como badge |
| 7 | Definição de meta | PASS | "Meta: 80%" por janela, persistida |
| 8 | Atualização manual | PASS | "Atualizar alocações" / "Atualizar cota" recarregam |
| 9 | Atualização periódica | PASS (existente) | Capacity Monitor do host, estado em `quota-monitor-state.json` |
| 10 | Resets | PASS | "Próximo reset: 21/12/2026, 12:00" / "Reset: …" |
| 11 | Previsões | PASS | `usage.paceForecast` com `{{time}}`/`{{confidence}}` |
| 12 | Filtros e pesquisa | PASS | busca "claude" → 2 linhas; filtros reduzem conjunto |
| 13 | Gráficos históricos | PASS | aba Consumo: 7/30/90 dias, "Nenhuma observação atribuída" honesto |
| 14 | Persistência após reinício | PASS | alocação sobreviveu a restart do processo |
| 15 | Troca de identidade | PASS (existente) | `hostAccountChanged` + escopo por conta; histórico não migra |
| 16 | Falhas de autenticação | PASS | 403 da UI e 403 do handler com teste |
| 17 | Estados sem informação | PASS | "Indisponível ou desatualizada" + estado vazio corrigido |
| 18 | Contas exclusivamente monitoradas | NÃO IMPLEMENTADO | ver bloqueios |
| 19 | Permissões remotas restritas | PARCIAL | backend exige `CanControl()`; **não existe** papel somente-Manager |
| 20 | Responsividade e acessibilidade | PASS | 390/1024/1440 sem overflow horizontal; auditoria acima |

## Bloqueios reais (não maquiados)

1. **Papel de Manager somente-leitura.** Hoje o Manager exige sessão controller, que dá acesso
   amplo ao Nexus. O goal pede autorização restrita; a doc de arquitetura também registra isso
   como follow-up. Implementar exige um novo papel no store de sessões + trilha de auditoria.
2. **Contas somente-monitoradas.** Não há distinção persistida entre conta de execução e conta
   de monitoramento; hoje toda conta registrada entra no mesmo inventário e pode ser alvo do
   scheduler. Exige campo no perfil + exclusão explícita do scheduler/fallback.
3. **Assinaturas manuais (valor/moeda/renovação).** O schema guarda `plan_label`, meta e
   alocação; não guarda preço. O goal pede registro de valor e moeda sem somar moedas
   diferentes — trabalho de schema + UI, não feito.
4. **Pin do SDK.** A `main` removeu o host runtime do Remote Connect; atualizar quebra o build.
   Detalhe e as duas saídas possíveis em `SDK_PIN_DECISION.md`.
5. **Desktop nativo.** Homologado antes (janela 1280×800), não reexecutado nesta rodada.

## Provedores homologados

| Provedor | Quota consultada | Contas | Observação |
| --- | --- | --- | --- |
| agy (Google AI Pro) | sim | 3 | 3 janelas (semanal, 5h, Claude&GPT), uma conta sem auth |
| claude | sim | 2 | reset e janela semanal |
| codex | sim | 2 | quota por janela |
| opencode | não | 1 | "Indisponível ou desatualizada" — limitação do provedor, exibida como tal |
| cursor | sessão detectada | 0 | oferece "Conectar com 1 clique" |

Nenhuma chamada paga foi feita: as quotas vieram do monitor local já configurado.

## Resultados de teste

```
make web-verify              PASS 10/10 — 190 arquivos, 1157 testes
vitest src/features/usage    78/78 (4 novos do estado vazio)
go test ./internal/control/web  ok (191 s) — inclui o teste de autorização
go build -tags "production,gtk3" ./...  rc=0
make security                No vulnerabilities found (0)
node scripts/docs-verify.mjs docs verification passed
node scripts/verify-release-docs.mjs  passed
```

## Capturas

`/tmp/opencode/manager/final/`

1. `1-manager-desktop.png` — panorama + tabela
2. `2-editor.png` — editor de alocação
3. `3-risk-filter.png` — filtro de risco
4. `4-consumption.png` — consumo e custo
5. `5-manager-mobile.png` — 390 px
6. `6-manager-1024.png` — 1024 px

## Commits

```
f42915c9 fix(usage): barras sobrepostas, estado vazio e notices do Manager
b99286ab docs(visual): recaptura do manifesto + fix do docs-capture
7f4e5fe4 docs(visual): congela capturas no SHA
fc73675c fix(web): autoriza o Manager antes de revelar estado interno
```
---

## Adendo — papel restrito e painel separado (implementado)

O bloqueio "permissões remotas restritas" foi resolvido. Antes, um gestor remoto precisava de
sessão **controller** (acesso a terminais, arquivos, agentes e dispatch) só para ler o
inventário.

### O que existe agora

**Papel `manager`** (`RoleManager`) — sessão remota com allowlist fechada no backend:

| Permitido | Recusado (403, inclusive GET) |
| --- | --- |
| `GET/PUT /api/v1/manager/assignments` | `/api/v1/runtimes`, `/projects`, `/projects/*/shell` |
| `GET /api/v1/manager/metrics` | `/api/v1/agents/*`, `/api/v1/events` |
| `GET /api/v1/session` | `/api/v1/system/*`, `/api/v1/workspaces` |
| `GET /api/v1/capacity/status`, `/history` | `/api/v1/plans/*`, `/api/v1/maestro` |
| `GET /api/v1/cost/summary`, `/resources` | `/api/v1/resources/refresh`, `/remote/devices` |

`enforceControl` recusa qualquer rota fora da allowlist **antes** do handler. Escrita é
permitida apenas em alocações declaradas — o papel nunca altera estado do workspace.

**Painel `/manager`** — superfície standalone, chunk próprio, sem rail, topbar ou abas.
Medido por Playwright: `hasRail=false`, `hasTopbar=false`, `hasTabs=0`, `hasTable=true`,
0 erros de console. Badges explícitos: "Acesso restrito" e "Sem acesso ao workspace".

**Convite** — nova opção "Manager (somente contas e alocações)" ao lado de viewer e
controller, com aviso de consentimento próprio.

### Teste que prova o contrato

`internal/control/web/manager_role_test.go`:

- 14 rotas de workspace recusadas para sessão manager (todas 403);
- 8 rotas do Manager permitidas;
- viewer segue sem permissão de gestão (não regride);
- controller mantém acesso total (não regride);
- papel desconhecido continua rejeitado.

```
go test -tags "gtk3" ./internal/control/web -run "Manager|Role|Tunnel"  → ok
```

### Como usar

1. Configurações → Acesso remoto → escolher "Manager (somente contas e alocações)".
2. Compartilhar o link com o gestor.
3. Ele abre `/manager` e vê **apenas** inventário, cotas e alocações.

### Limitação remanescente

O acesso remoto ainda depende de um túnel ativo (`nexus tunnel provision` / Cloudflare) para
o convite existir; sem túnel ou origem privada publicada, não há endereço alcançável para
parear. O painel em si não exige workspace, mas a entrega do convite exige o túnel.

---

## Adendo 2 — disposição e scroll do painel (corrigido)

O painel crescia até ~2100px dentro de um shell que fixa `body{overflow:hidden}`,
então o conteúdo não rolava de forma alguma.

| Defeito | Causa medida | Correção |
| --- | --- | --- |
| Nada rolava | `min-height:100dvh` no container + `body{overflow:hidden}` | grid `100dvh`, filhos com `min-height:0`, rolagem só na tabela |
| Barra em 4 linhas | `.nx-input`/`.nx-select` com `width:100%` em flex | seletores-filho devolvem largura intrínseca (36px, uma linha) |
| Linha vazando sob o cabeçalho | `border-collapse:collapse` + `thead` sticky | `separate` + `box-shadow` interno |
| Tablet ilegível | 6 colunas comprimidas a 768px | cartões abaixo de 860px, com rótulos inline |

Medições (Playwright, Chrome headless):

| Viewport | Linha | Barra | Rolagem | Overflow X |
| --- | --- | --- | --- | --- |
| 1440x900 | 51px (tabela) | 36px | 0 → 357 | 0 |
| 1280x620 | 51px (tabela) | 36px | 0 → 336 | 0 |
| 768x720 | 187px (cartão) | 96px | 0 → 2511 | 0 |
| 390x844 | 187px (cartão) | 132px | 0 → 2427 | 0 |

Edição em drawer lateral de 420px (420 → 100vw no mobile), com foco preso:
40 Tab sem escapar do diálogo, foco inicial no primeiro controle e retorno ao
gatilho no ESC. O `thead` é recortado e não `display:none`, para não sair da
árvore de acessibilidade.

`make web-verify` PASS 10/10 (190 arquivos, 1157 testes). Zero erros de console
nas quatro larguras.
