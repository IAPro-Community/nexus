# 12 · O que construir hoje

Experimento conceitual a partir do [problema](02-problem-discovery.md) e dos [substitutos](03-market-research.md). Premissas para comparar as três opções — um mantenedor principal apoiado por agentes, usuários que já dispõem de CLIs, controle local e ausência de comprovação de receita. Custos e prazos são relativos e inferidos.

## ALT-A · Retomada de terminal

**Visão.** Para quem trabalha em uma CLI por vez, oferecer a menor distância entre voltar ao computador e saber o que fazer. Distribuir um utilitário local com diagnóstico e instruções de saída. Primeiro contato em um projeto descartável.

- Selecionar projeto, localizar sessão, reanexar se viva ou pedir retomada nativa suportada e conferir alterações no Git. Opcionalmente abrir o teste associado.
- Comando local sobre terminal, Git e descoberta nativa, com índice mínimo de referências. Sem conta central, planejador, fila, orquestração, galeria ou serviço remoto.
- Suporte comunitário calculado em horas por versão compatível. Medir tempo e erros frente a tmux e CLI. Risco dominante de substituição por uma instrução de documentação.

## ALT-B · Continuidade e revisão local

**Visão.** Para quem supervisiona ferramentas distintas, mostrar onde o trabalho parou, o que se perdeu e qual resultado merece confiança. Distribuir pacote Linux com CLI e interface Web local para o mesmo estado. Começar por ALT-A e apresentar coordenação apenas durante a segunda necessidade.

- Identificar projeto e recurso elegível, abrir sessão, explicar o estado após interrupção, permitir continuar ou cancelar, inspecionar diff e evidência de teste. Preservar distinção entre retorno ao processo, retomada nativa e nova sessão com contexto autorizado.
- Um serviço local, estado transacional leve, terminal supervisionado e adaptadores com capacidades explícitas. Conectar o Git existente. Contratar execução delegada somente sob demanda por interface pública. Git e testes determinísticos independem do modelo.
- Opcionais conforme demanda — worktrees, alerta de intervenção e visualização remota restrita. Excluir IDE própria, billing central, inferência de sucesso e transferência silenciosa para outro provedor.
- Comunidade completa com possível suporte de compatibilidade. Medir pessoas que recuperam trabalho e aceitam o resultado, tempo humano, falhas e manutenção por integração. Risco de variações entre versões.

## ALT-C · Coordenação de entregas entre equipes

**Visão.** Organizações que precisam delegar vários trabalhos e justificar aprovações poderiam coordenar uma entrega do pedido ao aceite, com rastreabilidade entre máquinas e papéis.

- Receber demanda da ferramenta da equipe, definir critérios e orçamento, aprovar plano, executar em ambientes isolados, encaminhar divergências e submeter evidência ao revisor. Relatórios e políticas específicas seriam opcionais.
- Integrar provedor de identidade, autorização por projeto, executor externo, CI e armazenamento de evidências com retenção definida. Evitar duplicar executor e plataforma de issues. Implementar primeiro uma integração manual de ponta a ponta.
- Distribuição por piloto assistido e possível contrato de suporte. Medir horas de revisão, correções após aceite, renovação e custo de operação. Requer comprador e capacidade de resposta a incidentes, ambos não demonstrados.

## Escolha em condições equivalentes

| Critério | ALT-A | ALT-B | ALT-C |
|---|---|---|---|
| Benefício possível | Poupar passos | Evitar perda ou aceite incorreto entre ferramentas | Rastrear responsabilidade entre pessoas |
| Prazo até primeiro valor | Mais curto | Curto pelo caminho A | Longo, depende de integração |
| Complexidade e custo recorrente | Baixos | Médios, sensíveis à matriz de CLIs | Altos, isolamento e suporte |
| Diferenciação potencial | Baixa frente a MKT-12 | Moderada se superar MKT-03 | Incerta frente a MKT-09/10/13 |
| Reversibilidade | Alta | Alta com exportação e integrações opcionais | Menor por compromissos operacionais |
| Adequação à equipe assumida | Alta | Condicional ao foco | Baixa |

**Escolha ALT-B em etapas.** Testar primeiro se A supera o uso nativo. Se A empatar, só testar a segunda ferramenta quando as entrevistas revelarem perda específica nessa transição. Se a segunda etapa não justificar manutenção e A entregar valor recorrente, ficar com A. C depende de compromisso de compradores e capacidade operacional. Se A e B forem substituíveis, reduzir o investimento. A escolha conceitual não autoriza reescrita ou retirada de recursos. Ver [avaliação das lacunas](13-gap-analysis.md) e [validação](19-validation-strategy.md).
