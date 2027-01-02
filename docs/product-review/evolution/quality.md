# Verificação do candidato local

24/12/2026. [Execuções selecionadas e contagens](evidence/gates.json) · [antes](../evidence/testes.md) · [resultados de produto](README.md). A decisão de lançamento é **NO-GO**. PASS se aplica à condição na mesma linha. A compilação não substitui a homologação.

## Proveniência

- Diagnóstico em `8b6eb504`. O controle de implementação usou `d86e39c5` em cópia isolada enquanto o diretório compartilhado passava por integração concorrente. Aplicamos os commits próprios na sequência de `d74cba59`. `54417859` é trabalho paralelo preservado. Os deltas entre fotografias não isolam o efeito de um único autor.
- Primeira bateria completa no produto `e1e24230`. Revisão do Hub em `f1858843`. Controle de resposta incerta em `41662217`. O [manifesto](../../assets/screenshots/manifest.json) foi gerado em `12301862` com o produto de `41662217` e o ajuste do script de captura. Dez cenas Web sintéticas. A referência de desktop é histórica. Sem nova mudança de renderização no candidato.
- Aplicação entregue em `f7d597d6b0b62410a742c503357d73954f00e785`, incluindo seleção do executável do Bridge. `VERSION` continua 1.0.1. A [distribuição pública](../../release-status.md) corresponde a outro SHA. As alterações concorrentes de quotas e a migração 57 observadas no diretório compartilhado estão fora do ensaio do candidato. Executar os testes numa cópia limpa do SHA indicado. Não usar bancos reais.
- Servidor local em loopback, HOME e diretórios de dados descartáveis, sem contas de produção. Chrome 159.0.8154.112 headless, Node 22.17.0, Bun 1.3.9, Go 1.26.12, Linux amd64, GTK3 e WebKitGTK 4.1 em sysroot local. Para reprodução seguir [BUILD](../../../BUILD.md). O navegador acessa apenas a instância de teste. Sem disparo pago, push, merge ou deploy por esta equipe.

## Matriz de saída

| Gate | Resultado | Critério e prova |
|---|---|---|
| Integridade funcional local | PASS | Onze scripts de navegador concluídos, incluindo importação, cancelamento, isolamento, retorno, mobile, configurações e Composer. [Resultados](evidence/gates.json) |
| Build e execução | PASS | `make build build-desktop build-hud`. CLI iniciou o Web e serviu os artefatos incorporados. Desktop e HUD compilados. |
| Qualidade e manutenção | PASS | `make quality` inclui formato, ESLint, Stylelint, TypeScript, lint Go, testes e versão. `check:styles` adicional. [Contagens e skips](evidence/gates.json) |
| Testes concorrentes | PASS | `make e2e` em `41662217` com 630 aprovações de primeiro nível e 4 skips. Contrato repetido com detector de corridas após alteração apenas no teste. Testes dirigidos dos quatro pacotes afetados repetidos no candidato com `-race`. |
| Jornada local, teclado e telas | PASS | [E2E real](../../../web/scripts/e2e-local-first.mjs). Terminal sem provedor, foco, pasta inválida, ramo, recarga e CTA em 320 e 390 px. [Painel móvel](evidence/depois/mobile.png) e [controle por consentimento](../../../web/scripts/e2e-agent-terminal-follow.mjs). |
| Acessibilidade integral | FAIL | [Guia anterior](evidence/antes/inicio.json) tinha aria-required-children crítico e ordem de títulos. [Atual](evidence/depois/inicio.json), [Hub](evidence/depois/hub.json), [erro](evidence/depois/erro.json), [projeto](evidence/depois/projeto.json) e [sessão](evidence/depois/sessao.json) sem violações detectadas. [Terminal](evidence/depois/mobile.json) mantém um alerta moderado region associado ao elemento de medição do xterm. Há verificações incompletas. Não ocultar o alerta nem alterar o pacote instalado. Avaliar com leitor de tela e na próxima atualização do componente. |
| Arquitetura | PASS | Sem ciclo de importação de valor no grafo TypeScript medido. [Métricas](evidence/metricas.json) e [método](../evidence/eng-metodo.md). A pontuação por decisões do HandleWebSocket cai de 129 para 122 em 653 linhas. Proxy estático, com referências não resolvidas. |
| Segurança das dependências | PASS | `bun audit` completo e de produção, `go mod verify`, `make vet security`, varredura detalhada Go e [inventário](../../legal/GO_LICENSES.md). Sem alertas restantes na execução medida. Não é atestado de segurança integral. |
| Consentimento e isolamento local | PASS | CSRF, viewer, identidade da sessão, projeto, revisão, rota, orçamento, artefato e repetição testados em [rota autenticada](../../../internal/control/web/maestro_admission_test.go). A [ADR-02](ADR-02.md) delimita a resposta perdida. |
| Compatibilidade do Bridge | PASS no perfil durável 1.3.1 | Negociação real e prévia sem provedor confirmaram bloqueio e identidade Git. [Testes de interoperabilidade](../../../internal/control/handoff/maestro_interop_test.go). |
| Perfil legado de validação | FAIL nas duas instalações | 1.1.0 sem métodos suficientes. 1.3.1 anuncia envio e não satisfaz o perfil estritamente sem fila. O [teste legado](../../../internal/nexus/maestro_test.go) continua exigindo ausência de envio. |
| Despacho com fornecedor real | BLOCKED | Exige executor, autorização de custo e prova de reconciliação. O [cenário do navegador](../../../web/scripts/e2e-maestro-review.mjs) usa Bridge e inteligência sintéticos com Store e servidor reais. |
| Performance do pacote | PASS | Limites respeitados. Inicialização em carga representativa permanece BLOCKED por ausência de cenário controlado e orçamento aprovado. |
| Documentação | PASS local | `make docs-verify`, checksum dos dois conjuntos e [manifesto visual](../../assets/screenshots/manifest.json). Sem dispensa da verificação de origem. |
| Instalação por fonte | PASS no ambiente Linux | Lock congelado, CLI e recursos Web. Dependências nativas já disponíveis no ambiente de build. |
| Distribuição e homologação | BLOCKED | Instalador e atualizador completos, SHA publicado, homologação física, 48 obrigações de Agent Workspace e testes específicos de release permanecem pendentes. |
| Recuperação de falha | PASS no Store | [44 → 55 interrompido → 56 e duas restaurações do 44](restore.md). Recuperação integral com processos ativos BLOCKED. |
| Migração de nuvem ou cobrança | NOT_APPLICABLE | A execução local não provisionou serviços nem migrou clientes ou faturamento. |

## Desempenho e custo

Medianas com um perfil novo por passagem, incluindo a espera do comando que descobre a URL. Guia e Hub medidos desde o início do processo. RSS é do servidor em KiB. Rede usa Resource Timing e varia com a janela de captura. Há builds e testes concorrentes no host.

| Série | n | URL ms | Guia ms | Hub ms | Reabrir ms | RSS | Recursos | Bytes transferidos |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| [Base](evidence/inicial.jsonl) | 5 | 313 | 1391 | 1412 | 995 | 53640 | 60 | 472664 |
| [Intermediária](evidence/intermediaria.jsonl) | 5 | 379 | 2093 | 2140 | 804 | 53952 | 61 | 648243 |
| [41662217 primeiro](evidence/final.jsonl) | 5 | 428 | 2773 | 2807 | 1337 | 53280 | 60 | 338163 |
| [Base em seguida](evidence/controle-antes.jsonl) | 5 | 387 | 2138 | 2187 | 1416 | 54356 | 59 | 643850 |
| [Base alternada](evidence/alternado.jsonl) | 6 | 321 | 1633 | 1679,5 | 1005,5 | 51544 | 60 | 644127,5 |
| [41662217 alternado](evidence/alternado.jsonl) | 6 | 274 | 1428 | 1460,5 | 818 | 53422 | 61 | 646833,5 |

Ordem ABBA repetida três vezes na última série. Mediana de zero ticks de CPU em repouso por três segundos em todas as séries. A direção da diferença de abertura mudou. Sem evidência robusta de ganho nem regressão. Em ABBA, 24 leituras locais por endpoint e versão deram medianas de 7,05 → 7,45 ms para projetos, 7,3 → 9,2 para provedores, 7,45 → 7,1 para recursos e 7,5 → 8,25 para sessão. Não há teste de carga de agentes. O último ajuste, de seleção do Bridge, foi testado funcionalmente depois dessas séries.

O build passou de 7897,3 para 7931,4 KB de 8000, CSS de 494,8 para 497,5 de 500 e JS principal de 185,6 para 185,5 de 220. Antes de outra tela grande, medir por chunk. Se o orçamento estourar, adiar o módulo opcional até a abertura com teste de primeira navegação. Não aumentar o limite para acomodá-lo.

A redução comprovada é de duas consultas de detecção para uma na montagem conjunta do Hub e guia. A prévia repetida no envio traz custo extra de processo para validar contexto. Sem tokens faturados nos cenários controlados. Preço por tarefa real, acerto do roteamento, custo de suporte e benefício de IA são N/A. [Critérios de medição](../11-performance-costs.md).

## Diagnóstico e dependências

- O relógio padrão de 10 minutos interrompeu o pacote Web com detector de corridas. Uma execução isolada completou em 903,195 s. `b8dd283b` limita esse alvo a 25 minutos por pacote e preserva as verificações. O novo ensaio completo levou 488 s incluindo preparação. Um aviso staticcheck no teste foi corrigido por `988a17e8`.
- O build nativo falhou uma vez por reconstrução simultânea dos recursos incorporados. Rodar builds em sequência por cópia. `12301862` preserva a sessão do Playwright e cria o projeto sintético uma vez, mesmo durante a navegação. As capturas requerem o ffmpeg do Playwright disponível.
- Quatro avisos no tooling Web incluíam [es-toolkit](https://github.com/advisories/GHSA-mc5p-3gj7-h877), [minimatch](https://github.com/advisories/GHSA-g3hv-75wg-m249), [escape](https://github.com/advisories/GHSA-c859-jr93-m5j4) e [parser de seletores](https://github.com/advisories/GHSA-67xj-gfww-g738). A varredura detalhada Go indicou quatro registros no módulo indireto x/net 0.60.0, sem função alcançável detectada. [7052](https://pkg.go.dev/vuln/GO-2026-7052), [7051](https://pkg.go.dev/vuln/GO-2026-7051), [6866](https://pkg.go.dev/vuln/GO-2026-6866) e [6860](https://pkg.go.dev/vuln/GO-2026-6860) motivaram 0.64.0 e ajustes de versões requeridas. Sem troca de licença. `5fdac86d` adota [ProxyRequest.SetURL](https://pkg.go.dev/net/http/httputil#ProxyRequest.SetURL) e [ParseRawPrivateKey](https://pkg.go.dev/crypto/ecdsa#ParseRawPrivateKey) da biblioteca padrão.

## Reprodução segura

Usar cópia descartável da revisão avaliada com histórico Git local, navegador instalado e sem provedores, agentes ou chaves. Os scripts de Composer podem escrever evidência em DEV. Não apontar uma fixture para o perfil habitual.

```bash
set -eu
export HOME="$(mktemp -d)" NEXUS_LOCAL_USAGE=off
export PLAYWRIGHT_EXECUTABLE_PATH=/usr/bin/google-chrome
export GOMAXPROCS=6
unset NEXUS_E2E_PROJECT_PATH NEXUS_E2E_DATA_DIR NEXUS_MAESTRO_BIN
(cd web && bun install --frozen-lockfile && bun audit && bun audit --prod)
make build build-desktop build-hud
./nexus version
make quality
npm --prefix web run check:styles
make vet security
make e2e
python3 -I scripts/test-store-restore.py
make docs-verify
for s in local-first agent-terminal-follow maestro-review mobile-flow first-run-import onboarding-accounts surface-isolation workspace-snapshots hardening-verify composer-workspace composer-execution-spine
do
  SKIP_BUILD=1 NEXUS_E2E_TIMEOUT_MS=50000 NEXUS_E2E_ARTIFACTS_DIR="$HOME/$s" node "web/scripts/e2e-$s.mjs"
done
```

Para o Bridge real, apontar `NEXUS_MAESTRO_DURABLE_TEST_PATH` para o executável absoluto 1.3.1. Definir `ORQUESTRADOR_MAESTRO_SKIP_CLI_UPDATE=1` e `ORQUESTRADOR_MAESTRO_TELEMETRY=off`. Rodar `go test -tags=gtk3 -v -count=1 ./internal/control/handoff ./internal/nexus -run '^TestMaestro(InstalledRoutingPreview|DurableBridgeInterop)$'`. O teste verifica um repositório vazio de dados privados e nenhuma CLI de IA disponível. Não iniciar worker.

Para medir, copiar o [roteiro original](../evidence/bench.mjs.txt) ou o [alternado](evidence/alternado.mjs.txt) com extensão .mjs para pasta que resolva Playwright. Rodar na raiz compilada. No alternado, apontar BASELINE_ROOT e FINAL_ROOT para duas raízes absolutas com seus respectivos binários. Para a [jornada inicial](evidence/antes/percurso.mjs.txt), usar cópia de `d86e39c5`, HOME vazio com `git init -b fixture/local-first "$HOME/projeto"` e diretórios de dados, configuração e estado abaixo desse HOME. O ensaio do Store requer cache de módulos de ambas as revisões e acesso ao commit publicado.

## Reconciliação com o diretório compartilhado

O candidato em cópia isolada passou em 79 pacotes Go, com 3.450 testes de primeiro nível aprovados e 23 pulados no gate normal. Dois testes opcionais do Bridge passaram em execução separada com a CLI 1.3.1. Vitest aprovou 1.364 testes em 229 arquivos. A verificação de documentação conferiu 320 Markdown e 33 ativos ou arquivos obrigatórios. Os nomes dos skips e tempos estão no [registro local](evidence/gates.json).

**FAIL no diretório compartilhado em 24/12, 15h40 UTC.** A mesma verificação de procedência recusou mudanças visuais sem commit, entre elas activityModel, CapacityMonitorSettings e UsageSurface, de uma frente paralela. O verificador não foi desativado. A árvore rastreada no candidato tem resultado distinto da cópia em edição. A referência remota local também tinha três commits fora da linha local no momento da verificação. Não houve sincronização externa desta entrega. Após resolver a divergência com autorização do responsável, reexecutar os gates na revisão integrada e recapturar as telas. Ensaiar a migração de quotas em cópia antes de qualquer atualização de dados.

Para inspecionar só o produto avaliado com o executável compilado, na raiz do projeto e em um terminal local de confiança, abrir um perfil descartável. A URL de entrada é privada.

```bash
./nexus version
H=$(mktemp -d)
HOME="$H" NEXUS_DATA_DIR="$H/data" NEXUS_CONFIG_DIR="$H/config" NEXUS_STATE_DIR="$H/state" NEXUS_LOCAL_USAGE=off ./nexus web --listen 127.0.0.1 --port 0 --no-open
```

Conferir o SHA f7d597d6 antes do uso. Para encerrar, usar Ctrl+C. Uma pasta de testes pode receber comandos do terminal local. Não reutilizar um perfil ativo. Em caso de regressão, suspender a respectiva função, preservar uma cópia consistente e aplicar a reversão da iniciativa em cópia de trabalho limpa conforme o [backlog](../backlog/iniciativas.md). Nunca abrir uma base já atualizada com o executável antigo sem o procedimento de [restauração](restore.md).
