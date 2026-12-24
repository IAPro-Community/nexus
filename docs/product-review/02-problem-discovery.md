# 02 · Redescoberta do problema

**Problema candidato.** Quando o trabalho delegado a uma CLI para, quem responde pela entrega precisa reconstruir o que aconteceu, decidir se é seguro continuar e provar que o resultado serve. Projeto, conversa, processo, conta, permissões e testes podem estar em lugares diferentes. A consequência possível é repetir trabalho, aceitar uma alteração incompleta ou desistir. A frequência e o tamanho dessa perda no público do Nexus permanecem desconhecidos.

## Partir da situação, sem assumir um produto

A tarefa humana é decidir com segurança o próximo passo. Uma sessão persistente resolve a queda do cliente enquanto o processo permanece vivo. Um comando de retomada pode recuperar uma conversa depois da morte do processo. Um diff e um teste podem bastar para reconstruir o trabalho quando a conversa se perdeu. Um processo novo com contexto resumido exige outra decisão, especialmente se mudar o destinatário dos dados. A ferramenta ideal pode ser tão pequena quanto uma instrução de uso desses mecanismos.

| Segmento hipotético | Situação e solução atual | Risco e frequência a levantar | Decisão de pesquisa |
|---|---|---|---|
| Desenvolvedor Linux com CLIs de origens diferentes e projetos locais | Alterna terminais, usa histórico e compara alterações no Git | Retomada no projeto ou conta errada. Contar incidentes por sessão e semana | Primeiro segmento, por exposição a fronteiras entre ferramentas e [plataforma publicada](../release-status.md) |
| Pessoa com uma CLI e uma tarefa por vez | Usa retomada nativa e testes locais | Instalar outra ferramenta pode custar mais que uma eventual reexplicação | Controle negativo indispensável |
| Mantenedor que revisa trabalho paralelo | Junta branches, testes e decisões em PRs | Espera por revisão, conflitos ou falsa conclusão por entrega | Segundo segmento se o problema principal for revisão |
| Equipe que já opera ambientes descartáveis | Delega issues e usa CI e políticas internas | Duplicação de governança e custo de suporte | Adiar até identificar comprador e lacuna concreta |

**Sinal externo.** Em [Stack Overflow 2026, confiança](https://survey.stackoverflow.co/2026/ai/data), 6.872 de 14.304 respondentes (48%) escolheram a alternativa de confiar quando a saída é fácil de verificar. A [metodologia](https://survey.stackoverflow.co/2026/methodology) e a pergunta não medem incidentes de sessão, clientes do Nexus ou propensão a pagar. A divergência entre percepção e tempo observado no [estudo METR de 2025](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/) e o [viés de seleção do acompanhamento](https://metr.org/blog/2026-02-24-uplift-update/) tornam inadequada qualquer projeção direta de ganho.

## Hipóteses e evidências

A ordem indica prioridade de descoberta. No SHA `8b6eb504`, encontrar um mecanismo permite planejar um teste. A eficácia para pessoas reais está em aberto em todas as linhas.

| ID | Necessidade e custo potencial | Evidência disponível | O que refutaria a hipótese |
|---|---|---|---|
| HIP-01 | Continuar após interrupção evitando reexplicar ou duplicar ações | [Contrato de continuidade](../architecture/session-continuity.md) e [verificação do runtime](../../internal/control/handoff/resume_verify.go). Processo vivo e argumentos de retomada não atestam contexto recuperado no provedor | Poucos incidentes naturais, ou retomada nativa tão eficaz e mais simples |
| HIP-02 | Encontrar a sessão que pede intervenção entre várias ativas | [Política de atenção](../../internal/nexus/runner/attention_policy.go) e alternativas MKT-03/05 | Alternar janelas custa menos que filtrar alertas |
| HIP-03 | Evitar decisões com conta errada ou limite desconhecido | [Estados de quota](../product/providers-and-usage.md) e [decisão de continuidade](../../internal/nexus/continuity_controller.go) | Dados úteis raros ou escolha manual tão confiável |
| HIP-04 | Reconhecer um resultado correto e barrar o incompleto | [Contrato de Mission](../product/missions.md), [flags](../../internal/nexus/feature_flags.go) e pesquisa externa acima | Diff e CI bastam, ou o resumo aumenta aceites incorretos |
| HIP-05 | Resolver um bloqueio longe do computador | [Papéis remotos e consentimento](../product/remote-access.md) e alternativas MKT-01/02 | Esperar a volta ao computador custa menos que configurar acesso, ou política do projeto o proíbe |

## Árvore de oportunidades

- **Resultado procurado** — reduzir esforço humano até um resultado aceito após uma interrupção.
  - Antes da falha, tornar visível projeto, sessão e estado observável. Comparar uma instrução de uso nativo com o Direct.
  - Durante a falha, explicar o que permanece vivo e apresentar uma ação reversível. Comparar reanexação com reabertura manual.
  - Após a retomada, ligar a alteração ao critério de aceite. Comparar um resumo local com diff e teste separados.
  - Se ainda houver espera, experimentar alertas e somente depois intervenção a distância.

O Nexus pode tratar a fragmentação de estado que causa retrabalho. Não resolve indisponibilidade do provedor nem garante qualidade de inferência. Exigir que a pessoa modele agentes, planos e missões antes da primeira tarefa pequena introduziria outro custo. Proposta a testar — **“Retome seu trabalho local, saiba o que foi preservado e confira o resultado antes de seguir.”** A [matriz competitiva](03-market-research.md) e os [experimentos](19-validation-strategy.md) distinguem plausibilidade de demanda observada.
