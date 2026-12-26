# Continuidade do trabalho no Nexus

24 de dezembro de 2026 · Linux amd64 · `release/v1.0.0` · aplicação `f7d597d6`

**Recomendo investir em um piloto local de retomada de trabalho e suspender a expansão da orquestração até provar o benefício.** O usuário que alterna entre ferramentas de terminal precisa reconhecer o projeto e o ramo, reencontrar o processo certo e conferir o que ocorreu. A nova jornada permite começar sem configurar IA. A vantagem frente à CLI habitual ainda é uma hipótese.

| Decisão | Veredito e confiança | O que faria a decisão mudar |
|---|---|---|
| Técnica, lançamento integral | **NO-GO**, alta | Verificar distribuição e recuperação com os binários reais, contratos pendentes de Agent Workspace, plataformas prometidas e testes de produção autorizados no SHA exato. O recorte local está disponível para avaliação supervisionada. [Gates](quality.md) |
| Produto | **NEEDS VALIDATION**, alta quanto à falta de evidência | Observar retorno espontâneo, retomada correta e benefício líquido frente à ferramenta habitual. Não há dados de uso, retenção, pagamento ou adesão neste ensaio. [Experimentos](../19-validation-strategy.md) |
| Direção | **REPOSITION**, média | Priorizar continuidade verificável para desenvolvedores Linux que alternam entre sessões. Se retomada for rara ou a CLI resolver com menos esforço, concentrar em revisão ou encerrar a expansão. [Alternativas A/B/C](../12-greenfield-challenge.md) |

[Antes e depois](scorecard.md) · [Revisão independente](red-team.md) · [Decisão técnica](ADR-02.md) · [Recuperação](restore.md) · [Estado retomável](state.json) · [Reprodução](quality.md). A [auditoria original](../README.md) preserva o diagnóstico, as entrevistas propostas e os critérios das onze iniciativas. Esta atualização prevalece quanto à execução.

## Resultado para quem usa

1. **Primeiro acesso.** No [guia inicial](evidence/antes/inicio.png), avançar sem provedor levava a [contas](evidence/antes/contas.png). O [guia atual](evidence/depois/inicio.png) oferece entrada local. Enter leva o foco à pasta. Uma [pasta inválida](evidence/depois/erro.png) fica disponível para correção. Falha de consulta e [ausência de conta](evidence/depois/sessao.png) têm saídas distintas. Revalidar as instalações no guia atualiza o Hub. O diagnóstico do sistema pode terminar depois.
2. **Escolha do contexto.** Compare [ramo anterior](evidence/antes/ramo.png) e [subpasta atual](evidence/depois/ramo.png). O topo e a barra de estado usam a observação de Git, com estado desconhecido quando necessário. Em telas pequenas as três ações passam de [ícones](evidence/antes/projeto-390.png) para [rótulos a 390 px](evidence/depois/projeto-390.png) e [320 px](evidence/depois/projeto-320.png).
3. **Retorno.** O teste abre um PTY, escreve um marcador, recarrega, [retoma pela visão geral](evidence/depois/retomada.png) quando aplicável e confere [um único shell com o marcador](evidence/depois/reload.png). O caminho direto já funcionava na base. A falha de duplicação foi reproduzida na rota pela visão geral. [Acompanhamento antes](evidence/antes/agent-terminal-follow-failure.png) e [depois](evidence/depois/agent-terminal-follow.png). Ler e pausar preservam o papel de observador. Digitar exige controle.
4. **Delegação opcional.** [Composição](evidence/depois/01-composer.png), [edição](evidence/depois/02-edited.png), [revisão salva](evidence/depois/02-saved.png) e [prévia](evidence/depois/03-review.png). O navegador usou inteligência local simulada e Bridge sintético. A prévia de cinco tarefas retornou 200, o envio sem consentimento retornou 403 e a troca de orçamento invalidou a prévia. [Zero submissões, execuções ou agentes](evidence/depois/review.json). A execução externa permanece fora da promessa.

## Plano diretor atualizado

A classificação se refere ao recorte descrito. O [backlog original](../backlog/iniciativas.md) detalha dependências, esforço, alternativas, validação e reversão. As decisões seguintes incorporam os achados da implementação.

| ID e prioridade | Ação e estado | Entrega, evidência e próximo critério |
|---|---|---|
| REV-01 P0 | FIX · VALIDATED no Nexus | `148acea6` e `7eee0a2e` alinham [instalação](../../getting-started/installation.md), builds e avisos. Site externo, atualização e instalação física ainda exigem comparação com a distribuição autorizada. |
| REV-02 P0 condicional | FIX · BLOCKED para despacho real | `ab8af91c` e `41662217` implementam revisão e admissão autenticada. [ADR-02](ADR-02.md) exige reconciliação no executor antes de promover. Manter os recursos avançados opcionais. |
| REV-03 P1 | FIX · VALIDATED | `089224b2` e `8e61a094` corrigem hit target e descartam resize depois da perda de controle. [E2E de acompanhamento](../../../web/scripts/e2e-agent-terminal-follow.mjs) e testes concorrentes. Revalidar em toque físico. |
| REV-04 P1 | FIX · VALIDATED | `f430210d` e `f5df9846` compartilham [HEAD](../../../web/src/nexus/useProjectHead.ts) e reanexam o runtime selecionado. Verificar visibilidade e tempo de detecção em repositórios remotos grandes. |
| REV-05 P1 | SIMPLIFY · VALIDATED | `dd2971a2`, `f1858843` e `9acd39cc`. [Percurso](../../../web/scripts/e2e-local-first.mjs), recuperação de conta e teclado. Falta avaliar autonomia humana e leitura assistiva. |
| REV-06 P1 | VALIDATE · BLOCKED | Nenhum participante recrutado. Usar EXP-01/02 antes de investir em resumo de retomada. Não instrumentar conteúdo privado. |
| REV-07 P1 | FIX · CLOSED para os alertas medidos | `f78c1199` e `e1e24230`. Lock, inventários e varreduras [verificados](quality.md). Reabrir a cada alerta novo. |
| REV-08 P2 | REFACTOR · VALIDATED na primeira extração | `f016a489`, `8e61a094`. Fila e respostas de promoção protegidas por testes. Próxima divisão somente ao tocar o protocolo, preservando leases, replay e encerramento. |
| REV-09 P2 | ADD · BLOCKED para atualização integral | `99d5cec6`. [Store restaurado](restore.md) em bases novas. Ainda falta ensaio do atualizador com processos ativos. |
| REV-10 P3 | REMOVE e CONSOLIDATE · IMPLEMENTED | `22fe679d` elimina ciclo e experimento do pacote de produção. Rota de demonstração preservada. Novos rótulos e controles consomem margem. [Medição](quality.md) exige reavaliar antes de ampliar o bundle. |
| REV-11 P4 | DEFER · DEFERRED | Expansão remota, cobrança e suporte dependem de demanda e revogação verificável. Sem piloto conectado nesta rodada. |
| RT-01 a RT-09 | FIX · estados individuais | [Contestação e testes](red-team.md). As pendências de autoridade externa são bloqueadoras do modo avançado. |

**O que manter.** Monólito Go, SQLite, terminais locais, React, flags e a autoridade externa do Maestro. **O que rejeitar.** Segundo motor, reescrita, importação automática de credenciais, promessa multiplataforma e remoção de fluxos públicos sem evidência. A correção interna da detecção e a exposição dos rótulos das ações existentes preservam o catálogo de ações. Os fluxos materiais de sessão, terminal e Maestro estão no [catálogo compartilhado](../../../web/src/features/work/featureAnnouncements.ts). O primeiro guia já é a superfície de descoberta antes do projeto.

## Próxima decisão de investimento

**Pitch atualizado.** Retome o terminal no projeto certo, confira o ramo e decida quando conceder controle ou envolver IA. Agora é possível demonstrar isso sem contratar um provedor. [Apresentação completa](../20-product-pitch.md).

**Anti-pitch.** Uma equipe que já resolve interrupções com terminal persistente e CLI evita o custo de instalar, atualizar e confiar em outro controlador local. Os controles de consentimento são requisitos básicos. A vantagem competitiva e a sustentabilidade continuam sem comprovação. [Argumentos contrários](../21-anti-pitch.md).

**Regra de decisão.** Contar semanalmente desenvolvedores que retomam uma tarefa interrompida e aceitam o resultado com evidência, sem duplicação. Reportar também exposição a interrupções, rejeições corretas, retrabalho, falhas, esforço e custo por entrega aceita. Aplicar o [protocolo de comparação](../19-validation-strategy.md) com consentimento. Investir na alternativa B em etapas enquanto houver valor observado. Adotar A se o benefício vier só da sessão local. C depende de vantagem adicional, executor verificável e capacidade de suporte.
