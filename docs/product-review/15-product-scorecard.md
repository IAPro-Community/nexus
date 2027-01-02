# 15 · Scorecard da base 8b6eb504

Notas são juízos relativos à proposta atual, não métricas de mercado. 0–2 crítico, 3–4 insuficiente, 5–6 funcional com limitações, 7–8 consistente e competitivo, 9–10 excelente e demonstrado. Confiança alta exige observação repetível no escopo citado. Média admite extrapolação limitada. Baixa indica sinal indireto. Sem base defensável, N/A. Não há média geral que possa compensar um bloqueador de segurança com variedade de funcionalidades.

| Dimensão | Nota / confiança | Evidência e limite | Próximo patamar verificável |
|---|---|---|---|
| Relevância do problema | 6 / baixa | [HIP-01/04](02-problem-discovery.md) e alternativas ativas. Frequência no nicho desconhecida | Episódios recorrentes e consequência mensurável confirmados no diário, inclusive fora da comunidade |
| Proposta de valor | 5 / média | [Guia](evidence/telas/inicio.png), [README](../../README.md) e [release](../release-status.md) oferecem portas diferentes | Participantes identificam uma promessa realizável e chegam ao mesmo resultado pela instalação indicada |
| Diferenciação | 4 / média | [Matriz](03-market-research.md) registra sobreposição. Sem comparação instrumental externa | Comparação pareada vence alternativa habitual em esforço ou erro sem piorar qualidade |
| Estratégia de produto | 4 / média | [História](01-project-history.md) mostra expansão e priorização divergente. Não há dados de alocação orçamentária | Definir segmento, ordem de investimento e critério de abandono com responsável |
| Experiência do usuário | 5 / média | [Shell retomado e caminho sem provedor](06-ux-ui-audit.md). Não há teste humano | Resolver destino ambíguo e demonstrar primeira tarefa sem orientação em perfis distintos |
| Design | 5 / média | [Controle obstruído](evidence/telas/agent-terminal-follow-failure.png), [axe](evidence/telas/inicio.json), menus funcionais | Clique, teclado, leitura assistida e zoom passam no fluxo completo, inclusive guia |
| Completude funcional | 5 / média | [82 registros](05-feature-inventory.md), falha ENG-01 e obrigações sem prova. Flags não equivalem a ausência | Entregar o recorte anunciado de ponta a ponta com evidência por versão e exceções explícitas |
| Arquitetura | 6 / média | [Propriedade de execução e sessão](07-architecture-audit.md) bem delimitada no conceito. Contratos divergentes | Contratos cruzados verificam executor único, revisão e reconciliação após perda de resposta |
| Qualidade de código | 6 / média | [Métricas e causas](08-code-quality-audit.md). Complexidade é proxy | Resolver inconsistência de representação e reduzir um ponto de concentração mantendo traços equivalentes |
| Testabilidade | 7 / alta na base Linux | [Gates, overlay e fixtures](10-testing-audit.md) reproduzíveis. Integração real parcial | Integrar fronteiras críticas e estado inicial aos gates e reproduzir em runner independente |
| Segurança | 5 / média | [Controles e lacunas](09-security-audit.md). Revisão defensiva sem auditoria externa | Verificar consentimento, revogação e autorização de ponta a ponta. Tratar cadeia de ferramentas |
| Performance | 6 / baixa | [Cinco amostras locais](11-performance-costs.md). Sem carga real de agentes | Repetir em projetos representativos e várias sessões, com distribuição de latência e custo de pior caso |
| Manutenibilidade | 5 / média | [Handlers, ciclos e fronteiras](08-code-quality-audit.md). Sem série de horas por mudança | Outra pessoa muda um adaptador e recupera ambiente só com o guia e testes |
| Operação | 5 / média | [Build e instalação](evidence/testes.md) e [waiver](../release-status.md). Reversão de dados não provada | Ensaio completo de atualização e retorno com estado em runner limpo |
| Sustentabilidade | N/A / insuficiente | [Custos](11-performance-costs.md) sem receita, tempo de suporte ou consumo por entrega aceitos | Estabelecer primeira nota com esforço por integração, custos observados, financiamento e substituição do mantenedor |
| Potencial de adoção | N/A / insuficiente | [#93](https://github.com/IAPro-Community/nexus/issues/93) define pesquisa. Não há coorte observada aqui | Medir ativação, retorno voluntário e abandono com denominador e alternativa atual |

**Implicação.** Testabilidade sustenta um experimento de produto a custo menor que uma reconstrução. As duas dimensões sem nota podem inverter a decisão de investir. [Validação](19-validation-strategy.md).
