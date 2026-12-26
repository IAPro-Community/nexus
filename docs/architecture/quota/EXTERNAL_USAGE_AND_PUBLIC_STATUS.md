# Uso local de tokens e status público — Nexus 1.0.0

Este módulo foi implementado com código próprio do Nexus. O TokenBar é
referência de arquitetura, sem cópia de código GPL-3.0-or-later.

## Tokens locais do Claude Code e do Codex

Desde a migração 0056, a leitura é contínua e **ligada por padrão** enquanto o
servidor Nexus está aberto. Substitui a importação manual com consentimento a
cada varredura. As fontes são os registros locais do Claude Code e do Codex do
usuário do sistema operacional que executa o backend, incluindo os perfis Nexus.

- `GET /api/v1/usage/local` devolve resumo e preferência, sem ler registros.
- `PUT` desliga a partir de qualquer sessão autorizada; **ligar** exige pedido
  local ao backend. `DELETE` desliga e apaga, pois apagar com a leitura ligada
  faria tudo ser lido de novo.
- O leitor nunca aceita um caminho vindo da requisição, ignora symlinks de
  arquivo e não escreve nos diretórios dos provedores.
- São guardados: contagens, modelo, nome da pasta do projeto, data e hashes de
  sessão e mensagem. Não são guardados prompts, respostas, credenciais, caminhos
  completos ou e-mails. Retenção de 90 dias.
- Mensagens repetidas, inclusive em sessões bifurcadas, contam uma vez.
- A conta é derivada na consulta, somente quando uma execução do Nexus era dona
  da sessão naquele momento. O restante fica não atribuído, sem rateio.
- Nada entra em `cost_observations`, orçamento ou no Resource Scheduler, e
  nenhum valor em dólar é estimado.
- `NEXUS_LOCAL_USAGE=off` impede a leitura no processo (usado pelos testes E2E).

## Incidentes de serviços públicos

- GET /api/v1/providers/public-status, autenticado e somente leitura.
- Fontes fixas: OpenAI, Claude e GitHub Status, via HTTPS, sem repasse de
  tokens, cookies ou identidade de contas do Nexus.
- Timeout por fonte de 3 segundos, consultas concorrentes, limite de leitura
  JSON, sem redirecionamentos e cache local de 5 minutos.
- Cada fonte falha de forma isolada. Falha de rede é UNKNOWN/stale.
- O estado público do serviço não altera a quota canônica, a autenticação,
  o monitor de capacidade ou o roteamento.

## Gates pendentes

O CI GitHub Actions está sem evidência verde no SHA integrado. Executar com
Go 1.25 e Node compatível, no mesmo SHA da release:

```shell
go test ./internal/nexus/externalusage ./internal/nexus/store ./internal/control/web ./internal/nexus/capacitymonitor ./internal/nexus
cd web && npm run quality:full
```

Certificar a interface Usage, Cost e HUD, verificar CSRF, isolamento entre
contas e smoke Windows WebView2/ConPTY. A validação não está concluída apenas
porque o GitHub aceitou os commits.

## Exportação de custo canônico

O endpoint autenticado `GET /api/v1/cost/observations.csv?days=30`
exporta no máximo 1.000 observações recentes do ledger canônico (até 365
dias mediante parâmetro). Não expõe `account_scope`, caminhos, prompts,
identificadores de execução ou credenciais. Um custo desconhecido aparece
como célula vazia, jamais como zero. Os textos são protegidos contra fórmulas
em CSV. Os dados externos do Claude continuam fora desse relatório.

As exportações CSV de custo e capacidade usam o mesmo helper frontend que
anexa o Bearer token no Desktop/Wails; links HTML diretos não garantem esse
cabeçalho. Em Web convencional a autenticação da sessão segue pelo cookie.

O parser descarta timestamps no futuro distante ou anteriores a 2000 e limita
rótulos de modelo a 128 bytes para evitar persistir metadados arbitrários.

### Homologação reproduzível sem CI

Na própria branch `release/v1.0.0`, sem alterações locais, execute:

- Windows PowerShell: `./scripts/certify-tokenbar-integration.ps1 -WithBrowser`
- Linux/macOS: `./scripts/certify-tokenbar-integration.sh --browser`

Esses scripts exigem Go >=1.25, validam `gofmt`, executam testes Go
focados e `npm run quality:full`. Com a opção de navegador executam
`test:e2e:capacity` (somente HTTP), **mais** Playwright real nas suítes
`test:e2e:surface` (responsividade e acessibilidade) e
`test:e2e:composer-themes` (temas e componentes de aparência). Os
smokes nativos Windows ConPTY/WebView2 e assinatura de release continuam
obrigatórios fora desses scripts. Enquanto o runner estiver na fila, o
resultado é **NÃO CERTIFICADO**.

O script não modifica arquivos: um erro de `gofmt` requer formatação
explícita e novo commit antes de retentar o gate no mesmo SHA.

## Incremental hardening after initial integration

- Cost and capacity CSV now use a shared spreadsheet-formula neutralizer,
  including Unicode BOM and zero-width prefixes, with regression tests.
- Capacity HTTP E2E validates consent, CSRF, exported CSV headers and public
  provider state independently. The `--browser` certification option runs
  real Playwright surface and theme suites as well as the HTTP suite.
- CSV downloads have frontend unit tests for desktop Bearer authorization,
  restricted URLs and handling of HTTP 401.

All of these gates are **specified but not recorded as passed** until run
against the exact final release SHA. GitHub Actions cancellation is not success.

## Importação ccusage consentida

A importação manual de JSON do ccusage está implementada em
`internal/control/web/handlers_ccusage.go` sobre o parser
`externalusage.ParseCCUsageDaily` do SDK. Nada é executado pelo Nexus: nenhum
`ccusage`, npm, watcher ou varredura de arquivos. O documento é fornecido pelo
usuário e o resultado fica fora do ledger canônico, marcado como uso externo
não atribuído.

`POST /api/v1/cost/external-ccusage` recebe
`{"consent":true,"agent":"codex","report":{...}}`. Regras verificadas por
`TestCCUsageConsentAndDeduplication`:

- consentimento explícito em cada pedido; sem ele, 400 e nada é gravado;
- autenticação, origem e CSRF aplicados pelo middleware da sessão; papel
  viewer não muta e o Manager não alcança a rota;
- `report` limitado a 4 MiB (envelope 4 MiB + 64 KiB); excesso responde 413;
- allowlist de agente do SDK (`all`, `claude`, `codex`, `gemini`,
  `opencode`); agente desconhecido responde 400;
- corpo inválido, data inválida, data repetida e linha sem evidência de
  tokens respondem 400 sem alterar linhas anteriores;
- persistência idempotente por `(agent, day)` na tabela
  `external_ccusage_daily` (migração 0055): reimportar o mesmo documento não
  duplica linhas; métricas ausentes ficam NULL e zero explícito continua zero;
- `GET ?days=N` resume as linhas com `source=LOCAL_DEFAULT_UNVERIFIED`,
  `unattributed=true`; `DELETE` revoga o consentimento e apaga as linhas;
- campos de custo do ccusage são ignorados e nenhuma linha entra em
  `cost_observations`, então o uso externo nunca vira gasto medido nem
  consumo de invocação gerenciada.

Amostra válida (zero medido, métrica omitida preservada):

```json
{"daily":[{"date":"2026-12-17","inputTokens":0,"outputTokens":3,"cacheReadTokens":9}]}
```

Amostra inválida (rejeitada sem alterar dados anteriores):

```json
{"daily":[{"date":"2026-02-31","inputTokens":-1}]}
```

### Contrato do parser verificado em módulo temporário (2026-12-21)

Contrato conferido inicialmente em módulo descartável com `IAPro-SDK@v0.0.0-20261220211916-931e8709a4ab` e revalidado com o pin atual `v0.0.0-20261221125803-a871489849f4`, que reúne `externalusage` e o runtime Remote Connect no mesmo commit (merge de `main` na linha do PR #34 do SDK).

| Entrada | `ParseCCUsageDaily` | Consequência para o Nexus |
| --- | --- | --- |
| Relatório focado (`agent=codex`) com duas datas | 2 linhas, ordenadas por data, contadores preservados | Handler deve mapear `DailyUsage` para a observação diária sem somar contadores |
| `agent=all` com linhas focadas | `expected unified daily aggregate` | Importação unificada exige `agent:"all"` + `period:"YYYY-MM-DD"`, sem `date` |
| `agent=cursor`, `agent=""` | `unsupported external usage agent` | Allowlist: `all`, `claude`, `codex`, `gemini`, `opencode` |
| JSON inválido | `invalid external daily usage report` | Corpo inválido não produz linha |
| Corpo > 4 MiB | `external usage report size out of bounds` | Limite de corpo é 4 MiB; o handler deve recusar antes de ler mais |
| Data repetida ou inválida | `invalid or duplicate daily usage date` | Deduplicação por data já ocorre no parser; o ledger do Nexus ainda precisa ser idempotente por (data, agente) |
| Linha sem nenhum contador | `daily usage row has no token evidence` | Zero medido (`0`) difere de ausência de evidência |
| Campos de custo presentes | ignorados | Nenhum custo ccusage entra como gasto medido |

O handler e os testes cobrem consentimento por operação, autenticação/CSRF, limite HTTP e persistência idempotente. O resumo usa o mesmo formato de uso externo já apresentado em Settings; não há nova superfície visual, então o catálogo de discovery não muda e o teste W permanece aplicável.
