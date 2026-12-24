# Scorecard após cada rodada

A [escala, a justificativa inicial e as metas por dimensão](../15-product-scorecard.md) continuam valendo. A coluna A corresponde ao diagnóstico em `8b6eb504`. B inclui a primeira recuperação local, a proteção de revisão e as correções de dependências até `e1e24230`. C incorpora respostas ao Red Team, controles de reenvio e interoperabilidade até `f7d597d6`. Notas ordinais de julgamento técnico e de produto, sem média geral. A avaliação posterior considera o efeito cumulativo, inclusive contribuições paralelas.

| Dimensão | A | B | C | Confiança e limite | Evidência e condição para subir |
|---|---:|---:|---:|---|---|
| Relevância | 6 | 6 | 6 | Baixa, incidência desconhecida | [Interrupções](../02-problem-discovery.md). Demonstrar recorrência natural com consequência concreta. |
| Proposta de valor | 5 | 6 | 6 | Média na clareza, baixa na disposição de mudar | [Entrada sem conta](evidence/depois/inicio.png). Medir resultado aceito frente à CLI. |
| Diferenciação | 4 | 4 | 4 | Média, mercado sobreposto | [Comparação](../03-market-research.md). Demonstrar menos retrabalho entre ferramentas do que a melhor alternativa. |
| Estratégia | 4 | 5 | 5 | Média, foco proposto | [Decisão](README.md). Financiar a próxima etapa só com evidência do piloto. |
| Experiência | 5 | 6 | 6 | Média, navegador sintético | [Retomar](evidence/depois/retomada.png) e [corrigir](evidence/depois/erro.png). Verificar conclusão sem ajuda em dispositivos reais. |
| Design | 5 | 6 | 6 | Média, amostra de telas | [Ações compactas](evidence/depois/projeto-320.png). Confirmar zoom, leitura assistiva, idiomas e temas nas jornadas completas. |
| Completude | 5 | 6 | 6 | Média, sem envio real | [Revisão](evidence/depois/review.json). Confirmar envio controlado, observação e cancelamento reais. |
| Arquitetura | 6 | 6 | 7 | Média, responsabilidades persistem | [Autoridade e transação](ADR-02.md). Provar reconciliação e manter dependências acíclicas ao mudar o protocolo. |
| Código | 6 | 6 | 6 | Média, complexidade residual alta | [Métricas](evidence/metricas.json). Reduzir decisões no handler com paridade de mensagens e sem transferir a complexidade ao chamador. |
| Testabilidade | 7 | 7 | 8 | Alta no recorte Linux | [Falhas controladas](red-team.md) e [restauração](restore.md). Reproduzir por outra equipe, inclusive atualização e clientes nativos. |
| Segurança | 5 | 6 | 6 | Média, sem auditoria de campo | [Gates](quality.md) e [aprovação](ADR-02.md). Comprovar revogação, isolamento e deduplicação com serviços reais. |
| Performance | 6 | 6 | 6 | Baixa, variação alta | [Séries alternadas](evidence/alternado.jsonl). Medir sem carga concorrente, com projetos representativos e orçamento de espera aceito. |
| Manutenibilidade | 5 | 6 | 6 | Média, sem custo longitudinal | [Detecção única](../../../web/src/shared/useProviderReadiness.ts) e [resolvedor](../../../internal/runtime/maestro.go). Outro mantenedor deve diagnosticar e estender um contrato sem apoio do criador. |
| Operação | 5 | 6 | 6 | Média, Store apenas | [Ensaio](restore.md). Validar instalador, interrupção abrupta, retomada e reversão com executáveis finais. |
| Sustentabilidade | N/A | N/A | N/A | Insuficiente | [Custos](../11-performance-costs.md). Determinar suporte, consumo por resultado aceito e capacidade de manutenção. |
| Potencial de adoção | N/A | N/A | N/A | Insuficiente | [EXP-01 a 06](../19-validation-strategy.md). Medir ativação, frequência e retorno voluntário em outra tarefa. |

O risco de produto continua maior que a incerteza sobre compilação. Melhorar novamente o editor sem observar usuários tem custo de oportunidade alto. O risco técnico prioritário é perder a confirmação do trabalho externo e ficar sem uma forma verificável de reconciliação.
