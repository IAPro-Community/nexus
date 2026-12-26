# Revisão funcional e integração da release

24/12/2026 · `release/v1.0.0` · código e binário Linux `fa961b0ce849b9970b5a88133ed70df1a6fc213d`

**A decisão é preparar um piloto local de continuidade de trabalho.** O risco de perder uma edição, repetir uma solicitação ou confiar numa confirmação sem persistência justifica prioridade sobre ampliar os modos de execução. O [mapa das 82 capacidades](mapa.md) relaciona cada entrada do inventário a código, um teste pertinente e uma condição de aceite. Os [pareceres](pareceres.md) preservam as conclusões independentes por domínio. O [registro de validação](validacao.md) distingue as execuções locais da certificação externa.

## Como o trabalho foi reconciliado

A única worktree de desenvolvimento é a da release. O commit `82c4b03b` é ancestral do código testado. A árvore de implementação final que estava na cópia de validação tinha o mesmo identificador Git de `82c4b03b^{tree}`, `5978de3d6c3769c724f9a07f754f2d50d426435e`. Também comparei, por caminho e objeto Git, as versões intermediárias.

| Cópia antiga | Caminhos alterados desde a base | Com conteúdo diferente na consolidação | Ausentes na consolidação |
|---|---:|---:|---:|
| `d86e39c5..b37cff32` | 167 | 24 | 0 |
| `49dbb3e0..0aed6515` | 88 | 22 | 0 |

Os conjuntos se sobrepõem. As variantes incluem promoções no terminal, consentimento do Maestro, onboarding, traduções e testes. Prevaleceu a versão consolidada, que também inclui os roteiros `e2e-local-first` e `e2e-maestro-review`. Não reapliquei snapshots mais antigos, relatórios DEV efêmeros ou a remoção de um arquivo de reserva gerada pelo build. As mudanças concorrentes de perfis, resets, extensões e traduções permaneceram na release. Não houve push, merge ou alteração de `main`. A referência local de `origin/release/v1.0.0` ainda tem três commits exclusivos, dois de capturas históricas e um de CI. Comparar com o remoto antes de publicar.

## O que mudou e como contestar o resultado

IDs com indicação VALIDATED foram testados no escopo local indicado. Os testes exercitam dados descartáveis. Nenhum resgate, provedor pago ou conta real foi usado.

| ID e prioridade | Problema observado e decisão | Evidência e critério |
|---|---|---|
| B01 P0 · VALIDATED | Uma branch apagada com nome igual a arquivo restaurava o arquivo. `13ae1366` usa `git switch`, confirma HEAD e falha de forma segura. | [Teste real de Git](../../../internal/control/web/handlers_git_test.go) conserva a edição, valida criação, upstream, subdiretório e referência inesperada. Git com suporte a switch é necessário. |
| RT3 P1 · VALIDATED | O rótulo de isolamento podia esconder uma execução no repositório canônico. `8cb58cd5` compartilha a guarda do índice e do checkout e compara a identidade do diretório Git. | [Regressão de isolamento](../../../internal/control/web/handlers_git_index_test.go) bloqueia mesma árvore e isolamento incerto, admite árvores diferentes verificadas. A guarda alcança agentes do projeto consultado. |
| B02 e QUO-05 P1 · VALIDATED | O guia perdia o destino sem projeto. JSON válido de tipo inesperado ocultava a conta recém-conectada. `9d795a6f` foca a ação existente e normaliza a lista de preferências. | [Contas](contas.png) e [E2E](../../../web/scripts/e2e-first-run-import.mjs). Antes, o foco expirou e o perfil desapareceu com `{}`. Depois, conexão única e perfil visível. |
| B03 P1 e B04 P2 | `de4a2d5b` separa branch observada da preferência, descarta retornos de outro formulário e identifica corretamente o atalho que abre o terminal. | [E2E local](../../../web/scripts/e2e-local-first.mjs) comprovou que renomear gravava `fixture/other` sobre `main`. Agora preserva ambas, B03 VALIDATED. B04 IMPLEMENTED por inspeção e build, falta ensaio específico com duas gerações. |
| AG1 e AG2 P1 · VALIDATED | Cancelamento tardio marcava execução ativa como cancelada. Zero tentativas apagava escolhas explícitas. `e44f9684` condiciona o UPDATE, conserva os limites e retira o token da resposta. | [Contrato HTTP](../../../internal/control/web/handlers_mission_schedules_test.go) cobre lista vazia, cancelamento repetido, disputa, conflito e política. |
| QUO-01 e QUO-02 P1 · VALIDATED | Perfis alternativos podiam consumir um benefício excluído. `54914bcd` exige evidência da geração atual antes da automação e preserva exclusões órfãs enquanto habilitada. | [Resets](../../../internal/nexus/resets/exclusion_test.go) bloqueiam saldo ambíguo no provedor afetado. Saldo distinto comprovado e outros provedores seguem elegíveis. |
| QUO-06 P1 · VALIDATED | Ensaio congelado na versão 56 falhou na 57. `984bae0d` verifica as duas interrupções, novos objetos e política inicial. | [Resultado](restauracao.json) e [ensaio](../../../scripts/test-store-restore.py). Backup íntegro, fonte e WAL inalterados, nenhuma tentativa criada. |
| MA1 P1 e RT1 P2 · VALIDATED | Polls a cada 4 s descartavam respostas de 5 s. Na primeira correção, importar consumo lentamente ainda parava a fila. `1ede931f` e `827ca073` serializam consultas, suspendem o painel fechado e desacoplam a importação. | [Testes com relógio controlado](../../../web/src/features/work/MaestroMissionPanel.test.tsx) cobrem recuperação, troca de projeto e importação pendente. [Painel real com fila vazia](missoes.png). |
| US1 P2 · VALIDATED | Um índice parcial de mil IDs mascarava conflitos e contava replays antigos como novas importações. `ac43df43` usa o resultado da transação. | [Importador](../../../internal/nexus/maestro_usage_import_test.go) e [livro de custos](../../../internal/nexus/store/cost_test.go). Repetir uma observação igual preserva a linha. Dados conflitantes são contabilizados separadamente. |
| ME1 P1 · VALIDATED | Uma falha na gravação podia confirmar exclusão de memória que reaparecia ao reiniciar. `5d0a35fd` publica a alteração somente após persistir. | [Domínio](../../../internal/nexus/nex_personal_memory_test.go) e [HTTP](../../../internal/control/web/handlers_nex_memory_test.go). A API sinaliza falha sem expor o caminho local. |
| CH1 P1 · VALIDATED | O chat podia notificar sucesso sem gravar a resposta. `570ad996` vincula a conclusão à inserção da resposta e protege o cancelamento. | [Falha de INSERT e disputa](../../../internal/control/web/handlers_workspace_chat_run_test.go). Uma execução cancelada não volta a RUNNING por callback. |
| CH2 e RT2 P1 · VALIDATED | Oito POSTs simultâneos chegaram a produzir dois aceites e duas mensagens. `fa961b0c` grava USER e execução sob a mesma reserva de escrita. Só o vencedor despacha. | [HTTP](../../../internal/control/web/handlers_workspace_chat_run_test.go) e [duas conexões](../../../internal/nexus/store/workspace_chat_test.go). Uma admissão, replay pela mesma chave, conflito 409 com outra chave ativa e nenhuma mensagem órfã em rollback. |
| CH3 P1 · VALIDATED | A suíte em `ac43df43` leu o estado final da equipe antes da síntese. `50d48a7a` grava transição condicional e síntese na mesma transação. | [Teste de falha forçada e repetição](../../../internal/control/web/handlers_workspace_chat_promote_race_test.go). Uma síntese no sucesso e erro explícito se o INSERT falhar. O teste original de consentimento foi preservado. |

## Decisões técnicas e limites

- Preservar SQLite e usar a transação como autoridade para admissão, idempotência e conclusão. Uma trava de processo não protege duas conexões independentes. Disputas reais podem produzir espera curta pela escrita. Acompanhar erros de banco bloqueado e latência antes de trocar a arquitetura.
- Separar observação de autorização. O Nexus acompanha a execução do Maestro, sem assumir o despacho. O custo é atualizar a lista depois da resposta anterior e adiar a importação enquanto o painel está fechado. Não há garantia de importação contínua em segundo plano.
- As mudanças desta revisão corrigem comportamentos de ações já anunciadas e guardas internas. Nenhuma superfície ou ação opcional nova foi introduzida. Manter o catálogo já atualizado na release evita anunciar correções como novos recursos.
- Para reverter, identificar o conjunto afetado na tabela e aplicar reversões locais em ordem inversa após conferir as mudanças concorrentes. RT3 depende de B01, RT1 de MA1 e as três correções de chat compartilham a persistência de turnos. Revalidar o conjunto. Não voltar binários sobre banco migrado nem reativar operações de custo sem as guardas. Restaurar em diretório separado conforme o [ensaio de recuperação](../evolution/restore.md), considerando a versão 57 desta rodada.

## Pendências e decisão

| Estado | Próxima evidência necessária |
|---|---|
| AG3 · DEFERRED | Ligar reserva e run por identificador durável e interromper o processo entre as duas gravações. Exigir reconciliação sem redisparo cego quando já existir execução. |
| B05, B06, B07 · DEFERRED | Decidir retenção de rascunhos em telefones compartilhados, medir envelhecimento do resumo de diff e testar dois cadastros separados sobre a mesma árvore. Mudanças externas ao projeto não são serializadas pela guarda. |
| QUO-03 e QUO-04 · DEFERRED | Interromper a etapa de aviso de resgate e verificar retomada sem gasto. Validar cancelamento durante outra prévia antes de mudar consentimento. O contrato de expiração deve continuar obrigatório. |
| MA2 · DEFERRED | O painel observa até 20 submissões. Verificar necessidade de paginação com histórico real e ordenação do Bridge, sem iniciar trabalho adicional ao navegar. |
| Distribuição · BLOCKED | Homologar o SHA publicado com clientes e sistemas reais. Os [requisitos de release](../../reference/agent-workspace-v1.json) permanecem em vigor. |
| Produto · BLOCKED | Executar o [piloto de retomada](../19-validation-strategy.md) com usuários, observando se chegam à tarefa certa com menos esforço e sem duplicidade. |

O [scorecard anterior](../evolution/scorecard.md) continua válido nas 16 dimensões. A rodada aumentou a evidência de testabilidade e consistência de gravação. Mantive testabilidade em 8, arquitetura em 7, experiência, segurança e operação em 6 e adoção e sustentabilidade sem nota. Não houve ensaio multiplataforma nem observação de usuários que justifique aumentar essas notas.

**Direção REPOSITION** com confiança média. **Produto NEEDS VALIDATION**. **Lançamento integral NO-GO**. Recomendo limitar o próximo investimento à continuidade verificável em um piloto Linux, com perfis controlados e automações de consumo desativadas até a validação externa.
