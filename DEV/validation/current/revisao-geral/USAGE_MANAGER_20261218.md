# Pendências funcionais de Usage e Manager

Avaliação de 18/12/2026 em release/v1.0.0, código 10ff1022. Casos sintéticos isolados. As prioridades abaixo orientam a correção. A frequência em contas reais ainda é desconhecida.

## P0 — Evitar decisões com base em cotas incorretas

| Caso reproduzido | Resultado observado | Critério de correção |
| --- | --- | --- |
| Grupo LIVE com 5h em 0% e semana em 80% | formatGroupStatus retorna OK | Indicar a janela esgotada e considerar as restrições simultâneas do grupo, sem bloquear grupos independentes. |
| Janela LIVE com reset há uma hora e 85% restantes | Status SEM DADOS junto de uma barra com 85% | Aplicar a mesma validade ao status, à barra e ao resumo. |
| Atualização em lote com CACHED de uma hora atrás | A TUI contabiliza sucesso sem comprovar nova leitura | Usar o resultado individual da consulta e a data da amostra. Mostrar cache, falha e atualização separadamente. |
| Manager com RATE_LIMITED recente e 0% medido | managerWindows devolve lista vazia, enquanto LIVE com 0% mantém a janela | Preservar a limitação explícita. Exibir percentual apenas com medição válida. Testar também limitação sem percentual. |

## P1 — Coerência da interface e dos relatórios

- **Ciclo da conta.** Uma resposta de lote para um perfil ausente reinseriu uma linha em um modelo com zero perfis. Testar remoção durante consulta, recriação com mesmo nome e retorno de cache posterior à leitura nova. Descartar respostas de gerações anteriores. O ensaio só demonstrou o efeito em memória.
- **Duração.** Na TUI, daily com 70% aparece em 5H e monthly com 40% produz OK e duas células vazias. Exibir a duração real e tornar todas as janelas acessíveis em largura reduzida.
- **Contagem.** Dois perfis do mesmo escopo geraram duas linhas em managerRows. O resumo conta perfis e o relatório deduplica contas verificadas. Identificar os dois totais e garantir uma cobrança por escopo no CSV e nos totais por moeda.
- **Histórico.** ManagerObservedPeak filtra por perfil e ManagerReportWindows agrega o escopo. Validar com dois perfis da mesma conta, cada um com uma observação em horários distintos do mesmo ciclo. A média histórica por conta deve coincidir em 30 dias com o mesmo corte de atribuição. Preservar a previsão específica por perfil.
- **Qualidade da leitura.** managerWindows converte -1 em 0. Confirmar o significado por provedor antes de classificar como esgotamento. Separar dados inválidos de consumo medido.

## Riscos encontrados por leitura do código

- Em internal/tui/usage_table.go, ForceLiveRefresh consulta na carga e a conclusão não silenciosa dispara novo lote. Medir chamadas com provedor falso. Comparar o limite fixo de 10 segundos para quatro consultas simultâneas com o orçamento por ondas de internal/profile/usage.go.
- Em ManagerAccountsPanel, atribuições são carregadas na montagem e métricas a cada minuto. Testar mudança de responsável em outra sessão, conflito de revisão e preservação do formulário aberto. Exibir indisponibilidade quando a consulta de métricas falhar.
- Reconciliar docs/architecture/manager-accounts.md com o papel restrito já implementado. Verificar descoberta do Manager e relatórios nos três idiomas. Inventário manual, histórico de preços e integração ccusage seguem como evolução separada.

## Verificação

Testes Go filtrados por Usage ou Manager em tui, control/web e nexus/store passaram. Vitest passou em 16 arquivos com 82 testes de usage. Os casos adicionais foram executados com overlay temporário Go e Bun em memória, sem testes permanentes. Converter os casos em regressões antes das correções. Falta comparar CLI JSON, TUI, Web e Manager com a mesma amostra e executar E2E no navegador. Sem homologação visual ou de SO.

## Matriz de reconciliação com a amostra compartilhada

O conjunto `testdata/usage-manager.json` define relógio e entradas sintéticas;
`TestUsageSharedFixtureGroupStatus` e `managerAccountsModel.test.ts` exercitam
as projeções Go e Manager. A tabela registra o comportamento observado e a
tarefa responsável por lacunas ainda não demonstradas; não representa aceite
transversal das superfícies.

| Entrada | Projeção / motivo | Resultado reproduzido ou lacuna | Teste e tarefa dona |
| --- | --- | --- | --- |
| 5h 0%, semanal 80%, mesmo grupo | Ambas as janelas restringem o grupo | Mesma amostra sintética: JSON, CLI, PTY, card e Manager conservam 0/80; grupo indisponível/esgotado, outro independente elegível | `TestUsageSharedFixtureGroupStatus`, testes Web e capturas 05; revalidar após 07/16 |
| Grupo esgotado e outro independente com 30% | Grupos não compartilham restrição | TUI: esgotado e OK; Manager conserva ambos | mesmos testes; seleção 08 |
| Reset vencido, saldo 85% | Observação anterior ao reset não é capacidade atual | Manager omite janela; TUI já cobre barra vencida | `TestUsageWindowValidityAndExhaustion`, `managerAccountsModel.test.ts`; paridade 05 |
| Cache de uma hora | Amostra antiga não comprova refresh | Manager omite; classificação de lote permanece a integrar | `TestClassifyRefreshOutcome`, `managerAccountsModel.test.ts`; 07 |
| -1 ou percentual nulo | Ausência ou valor inválido não é zero medido | Manager omite; semântica específica por provedor pendente | `managerAccountsModel.test.ts`; 04–05 |
| RATE_LIMITED com 0 ou sem percentual | Limitação explícita, percentual só com medição | Manager preserva zero medido; sem percentual ou sem janelas indica limitação e quota desconhecida sem barra; ilimitado limitado mantém ambos estados | `managerAccountsModel.test.ts`, `ManagerAccountsPanel.test.tsx`, capturas sintéticas 05; revalidar integração 18 |
| Perfil removido, recriado com outra identidade | Geração anterior não deve escrever no cache novo | Persistência e reabertura sintéticas recusam escrita antiga; TUI preserva linha, metadados e spinner atuais | `TestUsageRecreatedProfileRejectsLateWrite`, `TestUsageRecreatedProfileIgnoresLateResponse`, smoke de geração 06; revalidar se 07/16 alterarem os caminhos |
| Alias com janelas complementares | Uma conta verificada, sem misturar ciclos | Deduplicação básica coberta; mescla e custo único ainda pendentes | `managerAccountsModel.test.ts`; 18–20 |
| Janela diária/mensal e largura reduzida | Duração real, não posição fixa | TUI de 90 min coberta a 60/90/140 colunas; amostra CLI/card/Manager mostra 90 min/75%; diária/mensal ainda exigem comparação transversal | `TestUsageObservedWindowsAcrossWidths`, `TestQuotaModalScrollShowsLastWindowAndStopsAtEnd`, capturas 05; paridade integral 05 |
| Histórico de aliases e atribuição | Deduplicar por ciclo e cortar na atribuição | Casos parciais existentes; comparação entre aliases em horários distintos pendente | `TestManagerReportWindowsSeparatesDimensionsAndDeduplicatesAliases`, `TestManagerObservedPeakSeparatesCyclesAndAssignments`; 18–21 |

Revisar esta matriz ao finalizar 29. Consultas duplicadas, sincronização de
sessões, erro de métricas, discovery, acessibilidade e traduções pertencem
respectivamente às tarefas 07, 18 e 22.
