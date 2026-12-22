# Plano de finalização de Nexus Usage e Manager

O [plano Superpowers](../../docs/superpowers/plans/2026-12-18-usage-manager.md) é a fila de execução atual. Os 29 itens abaixo preservam os requisitos originais. A regressão de janela conhecida junto de desconhecida já passou nos seletores normal e balanceado. Falta a comparação das superfícies e do handoff.

**Estado atual (2026-12-22T08:12Z):** branch `release/v1.0.0`; HEAD local/remoto `9d7d0ec5365620af9c2bbe4420347e49ab52c518` (0 à frente/0 atrás), sem push. Matriz original **26/29**; M30–M38 seguem suplementares. T25 e T26 aceitas com o sysroot GTK3 `/tmp/nexus-usage-builddeps-DOYPhU/sysroot` exportado no shell: `make lint-go GO_TAGS=gtk3` 0 issues (base `git archive HEAD` e árvore local), `make security GO_TAGS=gtk3` exit 0 (0 alcançáveis), `make test-go GO_TAGS=gtk3` exit 0 (78 pacotes ok, 3343 PASS, 19 SKIP, 0 FAIL), race dos 9 pacotes 0 DATA RACE (7 em lote + nexus 837 e store 195 isolados), `make quality GO_TAGS=gtk3` exit 0, `make web-verify` 10/10 (Vitest 206/1258), HUD com `var(--nx-space-2)` e antes/depois preservado, E2E HUD PASS e E2E Manager exit 0 com seis capturas PT-BR/EN/ES desktop/mobile. O exit 2 anterior em `lint-go` era ausência do sysroot no ambiente do shell. Restam externos T14 (prova real), T27 (SHA candidato publicado) e T29 `EXTERNO/NO_GO`.

Revisão de 18/12/2026. Base local e remota consultada em `release/v1.0.0` no commit `dd2b591053e85891917fabc913f28ddd7b262667`. Há implementação local sem commit. O SHA identifica a base e não reproduz sozinho os resultados. Homologação de sistemas operacionais adiada por decisão do usuário.

**Objetivo de aceite** — a mesma leitura deve explicar o saldo exibido, a seleção da conta e a decisão de continuar ou pausar uma sessão. O Manager deve permitir reconciliar responsáveis, consumo observado e custos declarados sem duplicar contas ou conceder execução.

**Resolução suplementar da revisão Claude:** M30–M38 ampliam T20–T22/T25–T29 para retenção real de 90 dias, contas offline e não atribuídas, frescor real de amostra, estados de erro, consultas coordenadas, visão executiva acionável, renovações/navegação e DTO/API mínimos. A contagem M é suplementar e não altera os 29 IDs originais; não alegar conclusão dos novos itens sem critérios e testes no plano Superpowers.

## Diagnóstico e sequência

| Área | Já presente na árvore local | Lacuna que decide o aceite |
| --- | --- | --- |
| Usage | Validade, esgotamento por grupo, resultado individual da coleta, detalhe rolável | Duração inferida pela posição, colunas fixas, recriação e paridade |
| Balanceamento | Seleção por capacidade, cursor persistido, exclusão de primárias inelegíveis | Comparar seleção inicial e substituição sob a mesma política, carga concorrente e aliases |
| Continuidade | Preferência explícita, monitor e terminal, tentativa após falha, reserva atômica, descoberta do ID | Queda no meio da operação, troca manual simultânea, reanexação e prova real |
| Monitoramento exclusivo | Marcador e verificações em parte dos caminhos | Nenhum chamador de configuração fora dos testes, corrida com lançamento e cobertura incompleta |
| Manager | Atribuições, métricas, histórico 0052, inventário 0053, vínculo, CSV, renovação e projeção anual | Vínculo pelo navegador, permissões, agregados, cobertura das amostras e reconciliação |
| Entrega | Testes locais e cenário de navegador sintético | Falhas independentes de qualidade, validação com provedor e evidência visual publicada |

Executar F0 → F1 → F2 → F3 como caminho crítico. Após F0, avançar F4 em paralelo lógico com F1. Integrar F4 com F2 e F3 antes de expor o controle. F5 depende de F1 para métricas e de F4 para o estado de monitoramento. F6 pode ser investigada desde o início. F7 encerra o conjunto. Em cada etapa marcar apenas itens com teste, resultado, revisão e caminho da evidência em DEV/VERIFY.md. Falha externa em uma frente não paralisa as demais.

## F0 · Reprodução e isolamento

- [x] Conferir remoto e diferenças locais, preservar trabalho alheio, identificar arquivos novos e migrações. Usar somente a release. Registrar versões de Go, Node, SDK, SHA e identificação do diff que foi testado.
- [x] Criar um conjunto compartilhado de amostras sintéticas com relógio controlado, duas contas verificadas A/B, alias de A, conta auxiliar C, grupos independentes e uma assinatura manual. Isolar HOME, diretórios Nexus e legados, banco, registro e portas. A execução de `nexus usage --json` pode preparar credenciais e deduplicar perfis. Usar apenas o ambiente descartável para reprodução.
- [x] Converter cada defeito em caso reproduzível ou indicar o teste já existente. Registrar valor recebido, projeção, motivo da decisão e resultado, sem conteúdo de sessão, credenciais ou identificadores reais.

**Saída** — cenário repetível que compara antes/depois, inclusive os [casos P0 e P1](../validation/current/revisao-geral/USAGE_MANAGER_20261218.md), sem depender de perfis do host.

## F1 · P0 — Cotas, GPT Pro e atualização

Responsáveis no código — `internal/core/provider/adapters/codex`, `internal/core/quota`, `internal/profile/usage.go`, `internal/tui/usage_table*.go`, `web/src/features/usage`.

- [x] Corrigir a leitura de histórico em `codex.go`. Hoje `windowKindFromMinutes` aceita 300 e 10080, mas para outras durações pode escolher 5h ou semanal pela posição. Comparar com a resposta do app-server e o cache. Preservar duração explícita, origem, grupo, reset, instante, estado e identidade. Se a duração faltar e não houver contrato inequívoco, mostrar duração desconhecida. Auditar cache anterior com rótulo inferido e renovar sem apagar histórico.
- [x] Usar uma projeção comum para JSON, TUI, Web, Manager e seleção. Exibir as janelas observadas com duração real, inclusive diária, mensal e personalizada. Adaptar cabeçalhos e resumo em largura estreita, com detalhe acessível por teclado. Separar sem medição, janela ausente, ilimitada explicitamente, dado expirado e zero medido. Não deduzir limites pelo nome Pro ou Prolite.
- [x] Vincular carga inicial, polling, atualização individual e lote à geração do perfil e à identidade. Invalidar resultados, contadores, indicador de atividade e cache antigos após remoção, recriação, novo login ou troca de identidade. Uma resposta parcial não deve remover outras linhas. Verificar gravação tardia no disco e reabertura.
- [x] Medir chamadas com provedor falso, incluindo `--refresh`, múltiplas ondas, cancelamento, timeout e perfil ocupado. Uma consulta inicial por perfil, resumo coerente entre atualizado, cache, limitado, login, sem suporte e falha. Localizar mensagens restantes.

| Amostra de aceite | Resultado esperado em todas as superfícies |
| --- | --- |
| Codex só semanal, recente e atribuível | Exibir só semanal. Avaliar a capacidade conforme contrato Codex, sem exigir 5h por analogia com AGY |
| Primária de 1440 minutos, outra de duração incomum | Diária e duração observada, sem conversão por posição |
| 5h em 0% e semana em 80% | Grupo bloqueado. Grupo independente utilizável continua disponível |
| RATE_LIMITED com e sem percentual | Preservar limitação. Mostrar 0% somente se medido. Distinguir falha da consulta de esgotamento da conta |
| Reset vencido, valor inválido, estimativa antiga ou ausência de evidência | Sem barra enganosa, sem decisão automática baseada nessa leitura |
| A removida e recriada como B durante lote | Nenhuma resposta de A restaura linha, saldo, cache ou estado de B |

**Saída** — comparar a matriz com o mesmo instante em todas as superfícies e uma leitura atual autorizada de Pro, sanitizada na origem. Se só houver Prolite ou estimativa, registrar a lacuna específica de Pro.

## F2 · P0 — Balanceamento previsível

- [x] Comparar `SelectBestProfile`, `SelectNextBalancedProfile` e `selectContinuityTarget`. O último usa `RecommendResources` com tarefa coding. Verificar requisitos de modelo, grupo, capacidade e preferência da sessão original. Compartilhar critérios de elegibilidade e explicar diferenças de ordenação intencionais.
- [x] Garantir uma unidade de capacidade por identidade verificada. Excluir aliases da origem esgotada e das contas já tentadas, cooldown, login inválido, bloqueio de execução, leitura expirada e incompatibilidade. Preservar regras específicas de cada provedor e fallback auxiliar quando nenhuma primária for elegível.
- [x] Manter o comportamento testado de priorizar maior disponibilidade e alternar empates. Medir concentração com leituras iguais, diferentes e defasadas sob várias sessões simultâneas. Se houver concentração causada por dados antigos, testar reserva de capacidade em andamento com liberação em falha antes de mudar a ordenação.

**Saída** — três contas equivalentes recebem um ciclo completo sem repetição antes da volta, inclusive após reiniciar o seletor. Nenhuma conta inelegível é escolhida. Com todas esgotadas, informar motivo e próximo reset conhecido. Registrar distribuição por identidade e motivos de rejeição em execução concorrente.

## F3 · P0 — Troca automática e recuperação

- [x] No monitor, controlador, registro e serviço de handoff, alinhar os gatilhos de terminal, monitor e troca manual. Revalidar preferência, identidade, geração ativa e destino imediatamente antes da troca. Exigir confirmação atual de esgotamento aplicável. Um erro de rede, login ou limitação da coleta não prova saldo zero.
- [x] Persistir operação, etapa, origem, destino e sucessor quando conhecido. Reconciliar reserva órfã no reinício pelo estado de processos, registro e checkpoint. Antes do lançamento, liberar somente se comprovadamente abandonada. Se o sucessor existir, concluir os metadados e reanexar. Em estado ambíguo, pausar e indicar recuperação. Nunca iniciar outro processo só porque passou um prazo.
- [x] Exercitar processo real em pseudoterminal com provedor de teste, descoberta tardia do ID, falha de persistência, checkpoint, pausa, retomada, saída, cancelamento e rollback. Injetar queda antes e depois de criar o sucessor e antes de registrar a substituição. Cobrir sessões anexadas, destacadas e agentes, limite de saltos, ausência de destino, revogação e eventos duplicados.
- [x] Consultar cota oficial de duas identidades Codex distintas sem enviar prompt. Ambas tinham quota positiva; evidência em `DEV/validation/current/revisao-geral/USAGE_MANAGER_LIVE_QUOTA_20261220/README.md`.
- [ ] Validar com sessão descartável de provedor autorizado quando houver duas contas elegíveis e suporte à retomada. Aproveitar esgotamento observado, sem gastar saldo deliberadamente. Separar sinal injetado de esgotamento real. Terminal permanece no mesmo provedor. Sem identificação segura da sessão, preservar a origem e explicar a impossibilidade.

**Saída** — A esgota, B assume uma única vez, contexto e terminal continuam utilizáveis, sem repetir pedido nem manter dois processos escrevendo. Falha recuperável permite nova tentativa sem depender de nova notificação. Registrar sequência sanitizada e resultado após reinício.

## F4 · P0 — Perfil somente para monitoramento

- [x] Mapear seleção automática e explícita, retomada, fallback, agentes, comandos customizados, sandbox, protocolos estruturados, execução remota e handoff. Aplicar a política na admissão e antes de executar. Verificar aliases e documentar se a proteção vale por perfil ou conta. Na proposta atual o marcador é por perfil.
- [x] Serializar alteração da política e admissão entre processos. Recusar ativação enquanto houver sessão ativa ou lançamento reservado, sem interromper trabalho. Testar falha de leitura, reinício, remoção, renomeação e concorrência.
- [x] Expor leitura de estado no inventário e alteração autenticada somente para controlador autorizado, com proteção CSRF, confirmação ao reabilitar execução e histórico. Manager restrito não pode habilitar execução. Manter coleta autorizada de cotas funcionando sem iniciar tarefas.

**Saída** — repetir a matriz de execução com política ligada e desligada. Com proteção ligada, nenhum processo de trabalho é iniciado, o saldo continua consultável e a interface explica a exclusão. Habilitar a opção somente após essa prova.

## F5 · P1 — Manager e relatórios

- [x] Reconciliar perfis, contas únicas e assinaturas manuais. Testar aliases com janelas complementares e divergentes sem misturar ciclos, identidades ou amostras vencidas. Confirmar sincronização entre duas sessões, edição preservada, conflito de revisão e indisponibilidade de métricas.
- [x] Executar pelo navegador criação, edição, arquivo, reativação e vínculo a conta verificada. Conferir banco, histórico, recarga, CSV e totais antes/depois, inclusive conta offline, preço existente, vínculo duplicado, falha intermediária e revisão concorrente. Validar migração de banco anterior a 0052 e restauração de cópia descartável.
- [x] Consolidar por pessoa, equipe e provedor em 7/30/90 dias. Aplicar corte de atribuição, comparar média e picos com as observações, mostrar cobertura, ciclos e lacunas. Distinguir histórico de preços declarados, projeção anual e gasto medido. Separar moedas, zero e preço ausente. Nenhum dado anterior à primeira revisão deve ser inventado.
- [x] Exibir previsão no reset e ociosidade apenas com cobertura suficiente. Proposta para teste — sinalizar uso médio de pico abaixo de 30% em pelo menos cinco ciclos completos com amostras representativas. Documentar a regra de cobertura e testar os limites antes de ativar recomendações. Exibir insuficiência quando faltarem dados. Mapa de calor deve diferenciar ausência de amostra de uso zero.
- [x] Conferir matriz controlador, manager e viewer por rota e método. Manager administra metadados permitidos, sem executar, renovar credenciais ou consultar provedor diretamente. Verificar filtros, exportações sem fórmulas ou identificadores privados, teclado, foco, contraste, telas pequenas, traduções PT-BR/EN/ES e descoberta opt-in pelo tour compartilhado.

**Saída** — reconciliar manualmente um conjunto conhecido com totais da API, interface e CSV. Dois aliases e uma assinatura vinculada resultam em uma cobrança. Exportação de uso não atribui consumo a assinatura manual sem telemetria.

## F6 · Dependência externa — SDK e uso externo

- [x] Revalidar versão imutável que reúna `externalusage`, `capacity/team_report`, `remoteconnect/host_runtime` e `wsadapter`. Desbloqueado em 2026-12-21: PR #34 mesclado em `main` (`a871489849f4e0e130c72642522db2c4b470e51c`); proxy resolve `v0.0.0-20261221125803-a871489849f4`, pinado no Nexus. Rechecks anteriores (52 refs, `pr/34` merge não resolvível, `main` sem wsadapter) ficam como histórico.
- [x] Com revisão compatível, validar go.sum, build limpo, Remote Connect e importação consentida de JSON ccusage. Sem segundo scanner ou execução automática de ferramentas npm. Testar duplicatas, entrada inválida e separação entre uso externo e invocações gerenciadas.

**Saída** — evidência reproduzível da integração ou dependência externa explicitamente aberta. Não bloquear os testes locais do Manager. Painel Teams remoto, OTLP e emissão de faturas são extensões distintas dos relatórios locais.

## F7 · Verificação final e reversão

- [x] Executar testes Go focados com `-race` para scheduler, fallback, profilepolicy, registry, host, handoff, nexus, store e control/web. Conferir que o filtro selecionou testes. Rodar `make test-go`, `make lint-go` e `make security`. Comparar os 26 achados anteriores de lint com a base limpa e corrigir sem supressão ampla.
- [x] Rodar `npm --prefix web run check:styles` separadamente. Corrigir o valor anterior de 8px em HudSizeControls com token equivalente conforme as regras do HUD, sem mudar o baseline. Rodar `make web-verify`, `make quality`, testes de anúncios, reveal e tourTargets, e `node web/scripts/e2e-manager-reports.mjs`. Serializar builds Web e compilação Go que usa arquivos embutidos.
- [x] Para mudanças visíveis, atualizar catálogo e tour no mesmo conjunto de alterações. Capturar evidências desktop e móvel no SHA publicado, verificar manifestos, console e acessibilidade. **Feito:** manifesto visual publicado como `df5127cc` com `source_sha 74eaa63e`; `docs-verify` e E2E Manager exit 0 em clone limpo do SHA publicado; `VIS-011` permanece `HISTORICAL`. Não confundir publicação do candidato com lançamento.
- [x] Antes de aplicar migrações em dados reais, testar backup e restauração. Em regressão de continuidade, suspender novas trocas, reconciliar as operações pendentes e preservar a sessão ativa. Reverter por conjunto pequeno e compatível com o esquema. Não apagar histórico nem retirar proteção de monitoramento na reversão.
- [x] Atualizar documentação, WORKLOG, VERIFY e HANDOFF com SHA, comandos, resultados, cenários reais versus simulados e pendências. Não publicar ou fazer commit automático.

**Critério final** — aceitar separadamente implementação local, integração com provedor, SDK e evidência visual. Só declarar o plano integralmente encerrado quando todas as entregas previstas tiverem evidência. A [revisão geral](2026-12-17-finalizacao-revisao.md) mantém o acompanhamento de i18n fora de Usage, onboarding com iniciantes, HUD nativo e demais temas da release.

## Evidência disponível antes desta revisão

[Relatório Web](../validation/FRONTEND_LATEST.md) com 10 verificações aprovadas e 1.165 testes em 191 arquivos. [Registro de validação](../VERIFY.md) com pacotes Go selecionados, race direcionado, segurança e E2E autenticado com dados sintéticos. O relatório Web não cobre o check de tokens independente. Esses resultados pertencem à árvore local anterior e não comprovam a troca real nem o vínculo pelo navegador. Esta revisão é documental.

## Execução Goal — estado consolidado (2026-12-21T20:42Z)

- F0–F7 implementadas e verificadas; evidências em `DEV/VERIFY.md`. Matriz: **27/29 aceites**. `make quality` exit 0 (Go completo, lint 0 issues, Vitest 200 arquivos/1.231 testes); `make web-verify` 10/10; E2E Manager PASS com seis capturas PT-BR/EN/ES e painel de custo (`ManagerCostEvidence`: relatado, equivalente de API e inferido separados; CSV com cinco células). Gate race reexecutado nos 11 pacotes com sysroot GTK3: exit 0, sem data race. `make security`: exit 0 com 0 vulnerabilidades alcançáveis.
- **T27 ACEITA** no SHA publicado `df5127cc` em `origin/release/v1.0.0` (CI recapturou as 10 superfícies sintéticas para `source_sha 74eaa63e`; diff desde `74eaa63e` só em `docs/assets/**`, 0 arquivos de código). Em clone descartável limpo desse SHA: `docs-verify.mjs` exit 0 (273 Markdown, 33 assets), `e2e-manager-reports.mjs` exit 0, 66 testes de tour/anúncios/Manager verdes. Manifesto com 11 capturas; `VIS-011` permanece `HISTORICAL`.
- **T14 (EXTERNO/PARCIAL):** sonda somente leitura de 20:14Z: `codex:kivergmail` CACHED elegível (5h 100%, semanal 16%) sem runtime; `codex:ia`/`codex:kiver.omegasistemas` ESTIMATED `UNKNOWN_QUOTA` com runtimes ativos; `claude:ia1` CACHED `EXHAUSTED` (5h 0%, reset 22:40Z) com runtime ativo (sessão de trabalho); `claude:ia3` e demais Claude com quota positiva. Existe identidade elegível e inativa e identidade Claude naturalmente esgotada, mas não há sessão descartável autorizada nem esgotamento observado durante sessão descartável — produzi-lo exigiria consumo forçado, proibido. Evidência em `DEV/validation/current/revisao-geral/USAGE_MANAGER_REAL.md`.
- **T23/T24 aceitas** após o PR #34 do SDK mesclado em `main` (`a871489849f4e0e130c72642522db2c4b470e51c`), pin `v0.0.0-20261221125803-a871489849f4`.
- **T29 (EXTERNO/NO_GO):** relatório em `DEV/VERIFY.md` ("Usage Manager 29 — reconciliação final da rodada") com matriz de 29 linhas. Conclusão integral **não declarada** — falta apenas T14. Nenhum commit, push ou publicação foi feito por este agente; o avanço remoto veio de ação externa/CI. Corrigida a ferramenta `verify-ledger.mjs` para que entradas após o marcador do gate sobrevivam a `make web-verify`.

## Revalidação e entrega do Manager interno (2026-12-21T22:13Z)

Atendida a decisão do usuário: a página Manager fica acessível sem login/senha somente pela rede interna indicada explicitamente pelo operador.

- Inicialização suportada: `nexus web --listen <IP privado do servidor> --manager-internal --manager-allow-cidr <CIDR privado dos clientes>`. Bloqueia bind público/wildcard, CIDR público e publicação por túnel/Remote Connect. A sessão Manager é efêmera, não emite cookie reutilizável, não recebe acesso Workspace e exige origem e CSRF nas mutações.
- Instância local instalada e ativa: `http://192.168.30.195:13001/manager`, permitida apenas a `192.168.30.0/24`. Está sob a unidade transitória `nexus-manager-internal.service` do systemd de usuário, sem autostart; para parar, `systemctl --user stop nexus-manager-internal.service`. Smoke do binário instalado: Manager 200, sessão `role=manager` sem `Set-Cookie`, relatório e métricas 200, `/api/v1/workspaces` 401. A instância usa os dados locais reais; E2E/capturas usam apenas fixture sintética.
- `npm run quality:full`: exit 0 — style allowlist/token parity, Prettier, ESLint, Stylelint, TypeScript, 14 testes Node, Vitest 203 arquivos/1.243 testes e build Web. `node web/scripts/e2e-manager-reports.mjs`: PASS; seis capturas PT-BR/EN/ES desktop/mobile, Axe e console/rede sem falhas, reconciliação USD 12 → 0 → 12 → 12. Capturas em `DEV/validation/current/revisao-geral/USAGE_MANAGER_INTERNAL_E2E_20261221/`.
- `go vet ./internal/control/web ./internal/app ./internal/nexus/store`: exit 0. `go test -json -count=1 ./internal/control/web`: PASS (104,35 s). `go test -race -count=3` para testes Manager de web e app: PASS (80,83 s e 1,14 s); testes Manager de atribuição/histórico do store: PASS (42,30 s). A tentativa de race das suítes completas foi encerrada pelo ambiente com exit 143 e não conta como gate aprovado.
- Build/install: `make build` produziu Nexus 1.0.1, commit `df5127cc`, SHA-256 `4b3bc78c74534756a1d808217eabc8f2ca2d16f3c8e15e82d104df57d29b8adb`, instalado em `/home/desenvolvedor/.local/bin/nexus`; binário anterior preservado em `/tmp/nexus-manager-internal-20261221/nexus.before`.
- `verify-release-docs.mjs` e `git diff --check`: PASS. O gate de manifesto visual publicado não certifica estas alterações locais não commitadas; as capturas acima são evidência E2E da árvore atual, não homologação de SHA publicado. Sem commit, push ou publicação.
- Reexecução posterior de `make quality`: `internal/app/control_cmd.go` já usa “máquinas” no help, mas o processo encerrou com exit 143 durante `lint-go`; logo, a qualidade Go completa segue sem resultado atual conclusivo. A nota anterior de misspell para `clientes` descreve snapshot antigo.

Para o código-fonte local atual, **27/29 tarefas estão aceitas**: T27 aceita no SHA publicado `6826c801` (`source_sha c212638e`; `docs-verify` e E2E Manager exit 0 em clone limpo); T14 continua `EXTERNO/PARCIAL` por faltar a prova autorizada de esgotamento natural e retomada real. Não se força consumo de conta. T29 continua `EXTERNO/NO_GO`.

## Revisão Claude e estado recontado (2026-12-22T00:58Z)

Esta nota substitui o parágrafo anterior para o estado de hoje. `release/v1.0.0` local e remoto permanecem em `6826c801cc745642c08cc7a90b4c220c27e2a587`. O working tree tem mudanças de fonte não commitadas que não foram cobertas pelos gates Go completos anteriores. Integrando também os achados confirmados na revisão de design, reabri 08, 09, 10, 11, 12, 13, 15, 16, 17, 18, 20, 21, 22, 25, 26 e 27; a fila agora registra **11/29 aceites**. 27 continua evidência válida do SHA publicado `6826c801`, mas fica reaberta como gate do próximo candidato após T26.

A revisão estática de Claude confirmou que o middleware LAN verifica o IP, mas não o Host nas leituras e no gate da SPA; isso torna plausível leitura via DNS rebinding, ainda sem PoC. Também confirmou que o modo atual pode reconciliar/cancelar runs Workspace de outra instância, enquanto o Core pode iniciar monitores e limpeza no processo Manager. A revisão de design anterior apontou defeitos na agregação por provedor, ciclos de ociosidade, custos/CSV, falha de métricas e preservação de drafts; esses itens reabrem 18, 20 e 21. `systemctl --user is-active nexus-manager-internal.service` retornou `inactive`.

A resposta bruta, prompt e resumo ficam em `.omx/artifacts/claude-usage-manager-resolution-20261222T0058Z.md`. O plano Superpowers agora especifica boundary de Host, mux deny-by-default, modo passivo, testes de side effects, revisão dos arquivos dirty de continuidade, reaceite sequencial, comandos de validação e gates externos. `docs-verify` e `e2e-manager-reports` passaram antes da revisão; não provam o comportamento novo. T14 exige sessão descartável autorizada com esgotamento natural. Não alterar produto, instalar, iniciar serviço, publicar ou fazer push nesta rodada.

## D2/T20 e documentação operacional — 2026-12-22T02:35Z

- D2: `preventive_switching` tem consentimento próprio, permanece desligado por padrão e não é ativado por `automatic_fallback`. O texto PT-BR/EN/ES informa limiar e troca entre turnos. Testes focados cobrem o valor inicial e a mutação própria; 25 testes Web focados, TypeScript e Prettier passaram.
- T20 parcial: custo reportado pelo provedor é agregado uma vez por conta e apresentado em grupos, inclusive USD 0 com observação real. O dado de uma conta com várias janelas não multiplica o total. Faltam W/E2E e a suite Go race do candidato.
- Docs LAN corrigidas: os exemplos agora informam `--listen` com IP privado do servidor; removeram o falso default loopback de allowlist, pois o código exige `--manager-allow-cidr` explícito. Mudança de responsável/equipe/ownership reseta `assigned_at`; mudança apenas de meta/plano não.
- `docs-verify` falha de forma esperada porque não pode certificar arquivos visuais alterados antes de SHA publicado. Não alterar manifesto nem chamar a captura histórica de atual. 27 e 29 permanecem NO_GO para esta árvore; sem publicação/push autorizado.
