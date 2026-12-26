# Parecer independente · Product Manager

Corte em 24/12/2026, [8b6eb504](https://github.com/IAPro-Community/nexus/tree/8b6eb504fe1e8b29a00c4bf09071d57d8d7ab59d). Elaborado a partir do contrato, código e histórico antes da síntese dos demais pareceres. A unidade de análise é o desfecho da tarefa do desenvolvedor.

## Decisão proposta

**REFINE, confiança moderada quanto à prioridade e baixa quanto à demanda.** Testar como proposta principal a possibilidade de deixar uma sessão trabalhando e voltar ao contexto certo quando ela exigir uma decisão. Para quem usa um agente em uma única máquina sem interrupções, a CLI original pode resolver tudo. O segmento candidato precisa enfrentar interrupções frequentes, múltiplas sessões ou trocas de dispositivo. Ainda falta provar que a dor é representativa.

| Observação verificável | Interpretação de produto | Decisão que pode contrariá-la |
|---|---|---|
| O [README da origem](https://github.com/IAPro-Community/nexus/blob/1ca349a0/README.md) destaca continuidade e contas. [Direct](../../product/direct.md) e a [retomada recente](https://github.com/IAPro-Community/nexus/commit/54fcb826) ainda tratam o mesmo problema. | Há uma linha de valor coerente pela qual experimentar adoção. Esse histórico mede investimento da equipe. | Despriorizar se usuários com mais de uma CLI já recuperam o mesmo trabalho com esforço equivalente e sem perda. |
| [As opções avançadas](../../../internal/nexus/feature_flags.go) começam desligadas. A [UI reúne três delas](../../../web/src/app/composerFlowFlag.ts). O [README](../../../README.md) destaca justamente o fluxo complexo. | O primeiro contato pode vender uma jornada indisponível e esconder o benefício diário. | Se ambas as jornadas tiverem públicos independentes, separar materiais de descoberta e testar a escolha de entrada. |
| O [relatório Manager](../../../internal/control/web/handlers_manager_report.go) traz times, assinaturas e histórico. O [Chat](../../../internal/control/web/handlers_workspace_chat_run.go) executa turnos. O [terminal](../../../internal/control/web/handler_terminal.go) preserva processos. | Há pelo menos duas decisões de compra ou adoção, do operador e do gestor. Um painel para o gestor adiciona responsabilidade sobre dados de terceiros. | Financiar a frente gerencial separadamente se relatórios repetidamente mudarem uma decisão legítima de assinatura ou alocação. |
| O [benchmark #93](https://github.com/IAPro-Community/nexus/issues/93) foi consolidado em [#232](https://github.com/IAPro-Community/nexus/issues/232). | O histórico registra um desenho de pesquisa. Não localizei nessa triagem uma amostra concluída. | Recuperar resultados posteriores rastreáveis antes de recrutar novamente. |

## Sequência para decidir investimento

1. Convidar, com consentimento, pessoas dos perfis de #93 e observar a última interrupção real. Guardar o procedimento e o resultado, sem prompts ou credenciais.
2. Reproduzir uma tarefa com a ferramenta habitual e outra equivalente no Nexus. Alternar a ordem. Medir instalação, primeira sessão útil, tempo até a intervenção correta, repetição de instruções, reinício, erro de destino e entrega aceita.
3. Repetir em uso recorrente sem auxílio. Verificar se há retorno voluntário quando a próxima interrupção ocorre. Uma demonstração guiada não determina retenção.
4. Se a recuperação for equivalente ou pior e o custo de configuração maior, interromper a expansão dessa tese. Se a equipe rejeitar o operador mas adotar os relatórios, tratar isso como hipótese de reposicionamento, com consentimento e estudo próprio.
5. Resguardar sessões, históricos e meios de cancelar antes de fundir ou retirar interfaces. Exigir compatibilidade e retorno à apresentação anterior. A [política de aceite](../../reference/agent-workspace-v1-profiles.json) ainda depende de aprovação para mudar.

O custo de oportunidade central é gastar exposição, suporte e validação de versões em várias portas de entrada quando a [primeira configuração](https://github.com/IAPro-Community/nexus/issues/77) e a [confiabilidade de Direct](https://github.com/IAPro-Community/nexus/issues/78) continuam sendo questões abertas. O estado de uma issue por si só não demonstra a persistência do defeito.
