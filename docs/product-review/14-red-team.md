# 14 · Como o Nexus poderia fracassar

**Pré-mortem hipotético.** Um ano depois, o mantenedor ainda atualiza integrações, mas os usuários voltam ao terminal após uma demonstração. A equipe confundiu sessões abertas com trabalho salvo. O modo de coordenação consumiu a capacidade de suporte, enquanto o aplicativo do provedor passou a resolver o caso mais comum.

| Razão plausível | Contraevidência ou limite | Sinal precoce e ação preventiva |
|---|---|---|
| O usuário precisa de uma CLI apenas. Instalar outra camada custa mais que retomar a sessão. | [Alternativas MKT-01/02/12](03-market-research.md) já oferecem parte da experiência. Não temos frequência de troca. | Comparar a rotina real no EXP-01/02. Sem vantagem recorrente, reduzir o escopo a instruções ou integração. |
| Adicionar orquestração aumenta o trabalho de supervisão. | [Falha ENG-01](evidence/eng-maestro.md) é técnica. Mesmo corrigida, resta definir se houve ganho. | Medir tempo ativo de revisão e replanejamento. Oferecer Direct antes da delegação. |
| Retomar parece seguro, mas o usuário age sobre a pasta errada. | [Divergência de ramo](evidence/telas/ramo.png) observada. Nenhuma operação incorreta comprovada. | Distinguir configuração e HEAD. Interromper piloto ao primeiro erro de destino com efeito real. |
| O recibo vira mais burocracia, ou convence a aceitar resultado incompleto. | [Teste de atenção](evidence/telas/mission-attention-opened-mission.png) verifica UI, não discernimento humano. | Inserir exemplo propositalmente insuficiente em exercício fictício do EXP-04. Remover o resumo se induzir falso aceite. |
| Um rival copia a retomada ou fecha uma integração. | [Paradev e alternativas nativas](03-market-research.md) limitam o valor defensável da interface. | Medir compatibilidade por versão, concentrar em poucos adaptadores, permitir saída para CLI e nunca prometer transcrição integral. |
| O acesso remoto vira ônus de suporte e confiança. | Convites e papéis exigem [controles próprios](09-security-audit.md). O uso real fora da rede local não foi testado. | EXP-05 sem túnel, testar compreensão e revogação. Manter desligado e não expandir se a necessidade for rara. |
| A manutenção depende de conhecimento tácito do criador. | O repositório tem [procedimentos](../operations/platform-support.md), sem exercício independente observado de recuperação completa. | Segundo mantenedor deve reproduzir build, diferenciar falha e degradação e restaurar snapshot em laboratório sem auxílio. Registrar intervenções e horas. |
| A comunidade gosta da ferramenta, mas não cobre seus custos. | A [história da bloop](https://www.vibekanban.com/blog/shutdown) é um alerta contextual, não uma previsão de mercado. | EXP-06. Exigir compromisso concreto antes de custear serviço contínuo, plantão ou novas plataformas. |

**Ataque à própria recomendação.** Direcionar o produto a interrupções pode fazer a North Star subir quando a confiabilidade piora. Quem conclui sem interrupções desaparece da métrica. Por isso medir incidência natural, taxa de falha, trabalho aceito sem interrupção e esforço total por tarefa. Um projeto com poucas interrupções e bons resultados pode dispensar o Nexus por completo.

**Critério de abandono.** Se não surgir episódio repetido e relevante ou houver paridade com a CLI após contar instalação, revisão e suporte, suspender a expansão. Se os usuários só quiserem decidir gastos, testar separadamente a hipótese de observabilidade. Seria outra proposta de produto, com outro comprador e novos requisitos de privacidade.
