# IAPro Nexus · Auditoria estratégica e de produto

24 de dezembro de 2026 · [Base 8b6eb504](https://github.com/IAPro-Community/nexus/tree/8b6eb504fe1e8b29a00c4bf09071d57d8d7ab59d) · release/v1.0.0 · **REPOSITION**, confiança média na necessidade de foco. **NO_GO** para homologação integral.

**[Integração na release e revisão funcional no código](functional-review/README.md)** · [82 capacidades e testes relacionados](functional-review/mapa.md)

**[Evolução implementada e decisão atual](evolution/README.md)** · [Gates e reprodução](evolution/quality.md) · [Scorecard comparativo](evolution/scorecard.md) · [Estado recuperável](evolution/state.json)

Para a fotografia inicial, comece pelo [resumo executivo](00-executive-summary.md) e pelo [veredito](22-final-verdict.md). Para questionar a recomendação, leia o [anti-pitch](21-anti-pitch.md). O [backlog](backlog/iniciativas.md) registra os critérios propostos antes da implementação.

## Índice das 18 fases

| Fases | Resultado |
|---|---|
| 0 | [Baseline e reprodução](evidence/testes.md) · [Execuções](evidence/execucao.txt) · [Ecossistema](evidence/ecossistema.md) · [Checkpoints](evidence/checkpoints.md) |
| 1–3 | [01 História](01-project-history.md) · [02 Problema](02-problem-discovery.md) · [03 Mercado](03-market-research.md) · [04 Estratégia](04-product-strategy.md) |
| 4–5 | [05 Portfólio](05-feature-inventory.md) · [06 Experiência e capturas](06-ux-ui-audit.md) |
| 6–8 | [07 Arquitetura](07-architecture-audit.md) · [08 Código](08-code-quality-audit.md) · [09 Segurança e operação](09-security-audit.md) |
| 9–10 | [10 Testes](10-testing-audit.md) · [11 Performance e custos](11-performance-costs.md) |
| 11–14 | [12 Alternativas](12-greenfield-challenge.md) · [13 Lacunas](13-gap-analysis.md) · [14 Pré-mortem](14-red-team.md) · [15 Scorecard](15-product-scorecard.md) |
| 15 | [16 Arquitetura proposta](16-target-architecture.md) · [17 Roadmap](17-product-roadmap.md) · [18 Refatoração](18-refactoring-plan.md) |
| 16–17 | [19 Validação](19-validation-strategy.md) · [20 Pitch](20-product-pitch.md) · [21 Anti-pitch](21-anti-pitch.md) · [22 Decisão](22-final-verdict.md) |

## Método e rastreabilidade

Os pareceres são 15 perspectivas analíticas distribuídas entre quatro revisores de IA, sem pretensão de representar 15 pessoas ou uma amostra de usuários. Cada lente registra seu julgamento. A coordenação recebeu achados técnicos durante a investigação. A independência entre lentes não é cega nem estatística. [Mercado, estratégia, fundador, investidor e crescimento](evidence/pareceres-mercado.md) · [PM](evidence/parecer-produto.md) · [UX Research, design, iniciante, QA e custos](evidence/pareceres-campo.md) · [Arquitetura, Staff, segurança e DevOps](evidence/pareceres-engenharia.md).

| Problema ou hipótese | Fonte da decisão | Ação e verificação |
|---|---|---|
| HIP-01 a 05, MKT-01 a 14 | [ALT-A/B/C](12-greenfield-challenge.md) e [lacunas](13-gap-analysis.md) | REV-06/11 → EXP-01 a 06 |
| FUN-001 a 082 e UX-01 a 06 | [Percurso real](06-ux-ui-audit.md) e [reprodução](evidence/percurso.mjs.txt) | REV-01/03/04/05/06/10 → [primeiro resultado](specs/primeiro-resultado.md) |
| ENG-01/02 | [Caracterização](evidence/eng-maestro.md), [ADR-01](decisions/ADR-01-continuidade.md) | REV-02 → [contrato de delegação](specs/delegacao.md) |
| ENG-03 a 06 | [Arquitetura atual](diagrams/arquitetura-atual.md) e [alvo](diagrams/arquitetura-alvo.md) | REV-07 a 10 → [paridade por fatia](18-refactoring-plan.md) |

**Leitura das afirmações.** Resultados observados e documentos datados são fatos no respectivo escopo. Interpretações de causalidade ou impacto são inferências. HIP e propostas ainda não ensaiadas são hipóteses. Notas, prioridades e destino das funções são julgamentos, sem aprovação de release. N/A expressa falta de evidência. Um teste com fixture não prova uma entrega real de IA.

**Controle de versão.** Os links para o produto nos pareceres originais se referem à base indicada ou ao SHA associado a cada controle no [registro de ensaios](evidence/testes.md). O diagnóstico inicial foi separado da etapa posterior de mudanças autorizadas. A [evolução](evolution/README.md) distingue os resultados por versão.

**Integridade local.** Em `docs/product-review`, executar `sha256sum -c evidence/SHA256SUMS` para o dossiê inicial com este índice atualizado. Em `evolution`, executar `sha256sum -c SHA256SUMS` para a execução. Os manifestos identificam conjuntos locais sem certificar autoria ou publicação.
