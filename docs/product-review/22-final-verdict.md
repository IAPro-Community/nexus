# 22 · Veredito

**REPOSITION. Confiança média na necessidade de foco e baixa na demanda pelo nicho proposto.** Continuar o investimento com limite de escopo. O posicionamento a testar é ajudar desenvolvedores que usam CLIs diferentes a identificar e retomar trabalho local interrompido e verificar o resultado antes de aceitá-lo. A estratégia técnica recomendada é incremental.

## Respostas às perguntas fundamentais

- **Problema correto?** Perder o contexto de uma tarefa entre ferramentas e decidir o que aceitar são problemas plausíveis. A [pesquisa](02-problem-discovery.md) não demonstra sua frequência no público do Nexus. A antiga motivação de gestão de contas explica a origem, sem justificar sozinha todo o portfólio.
- **Produto correto?** Há uma parte valiosa para testar. [Retorno ao shell e snapshots](10-testing-audit.md) funcionaram no laboratório. Ainda falta provar continuidade de tarefa real com um provedor e aceite humano. A plataforma completa é investimento prematuro enquanto uma rotina mais simples puder empatar.
- **Melhor abordagem?** [ALT-B com início ALT-A](12-greenfield-challenge.md) permite comparar o mínimo suficiente e reutilizar o que custa reconstruir. A escolha entre Nexus e a ferramenta atual continua com o usuário no piloto.
- **Diferencial real?** Sessões supervisionadas e evidência de estado têm implementação concreta. Exclusividade, preferência e vantagem econômica não foram demonstradas. A [matriz](03-market-research.md) refuta a tese de que paralelismo, worktrees ou acesso móvel bastam.
- **Capacidade de evolução?** Sim para incrementos delimitados. [Arquitetura](07-architecture-audit.md) e [testabilidade](10-testing-audit.md) favorecem evolução. A travessia UI → Core → executor e a concorrência de terminal precisam de provas de paridade.

## Divergências do conselho

| Perspectivas e evidência | Decisão fundamentada |
|---|---|
| [PM](evidence/parecer-produto.md) recomenda REFINE porque a prioridade Direct já existe. [Estratégia](evidence/pareceres-mercado.md) recomenda REPOSITION. | REFINE descreve bem a implementação. Escolho REPOSITION para mudar explicitamente quem deve instalar, por qual episódio e contra qual alternativa o produto precisa ganhar. Se o responsável já adota esse recorte comercial, a diferença se reduz à comunicação e à alocação. |
| Fundador prefere começar com uma CLI. O mercado já oferece boas opções nativas. | Começar com uma para reduzir custo inicial e comparar a segunda separadamente. Se só houver valor com uma, reconsiderar o diferencial heterogêneo. |
| [Engenharia](evidence/pareceres-engenharia.md) quer restaurar compatibilidade. Segurança exige autorização antes de efeitos. | Corrigir contra ponte controlada. Sem prova de consentimento não liberar envio. Não prejudicar Direct para desbloquear um modo optativo. |
| [Design e iniciante](evidence/pareceres-campo.md) pedem menos escolhas. Operadores avançados precisam de controle. | Dar destaque ao próximo passo, preservar acesso avançado explícito e testar o custo de descoberta. |
| [Investidor](21-anti-pitch.md) recusaria escala. Crescimento quer ampliar distribuição. | Financiar só a comparação com usuários e os reparos necessários. Conservar a opção de parar. |

## Balanço de portfólio

**Acertos.** Processo independente da janela, verificação de restauração sem relançamento, estado local inspecionável, separação de executor e telas e possibilidade de testar sem gastar com provedores.

**Erros.** Documentar uma cadeia avançada como caminho central embora dependa de opções desativadas, permitir que ajuda bloqueie operação, expor nomes de implementação no primeiro uso, apresentar informações de ramo divergentes e confiar em verificações isoladas para interfaces que precisam funcionar juntas. São [achados de produto](05-feature-inventory.md), [interação](06-ux-ui-audit.md) e [contrato](08-code-quality-audit.md). Não há evidência de que tenham provocado abandono mensurável.

**Retirar ou consolidar.** Retirar da distribuição a rota de spike de conversa FUN-081 só após verificar consumidores. Retirar da primeira experiência a obrigação percebida de configurar balanceamento, a recomendação de selecionar conta inexistente e rótulos de ramo ambíguos. Consolidar pontos de criação, retorno e revisão da mesma tarefa. Não apagar histórico, descontinuar provedores ou eliminar Composer/Flow com base apenas em falta de telemetria.

**Oportunidades.** Testar a explicação do que sobreviveu à interrupção, resumo de evidência vinculado à revisão e saída segura para a CLI original. Avaliar suporte de compatibilidade e relatórios para gestores separadamente. O comprador e os riscos de privacidade mudam.

**Riscos técnicos.** Estado divergente, múltiplos escritores, efeitos pagos sem autorização verificável, custo de adaptação a terceiros, rollback incompleto e pouca margem no orçamento CSS após regressão e recuperação no delta. [Riscos operacionais](09-security-audit.md). **Riscos de produto.** Problema raro, substituição pela CLI, excesso de escolhas, dependência de um mantenedor e ausência de retorno financeiro. [Pré-mortem](14-red-team.md).

## Cinco melhorias com maior impacto potencial

1. Alinhar instalação, disponibilidade e demonstração com o pacote real. REV-01.
2. Dar acesso a um primeiro resultado local, inclusive sem provedor. REV-05.
3. Garantir que a pessoa saiba onde vai agir e consiga controlar a leitura. REV-03/04.
4. Demonstrar retorno com identidade e evidência compreensíveis, medindo vantagem frente à CLI. REV-06.
5. Corrigir submissão e autorização com contrato único antes de promover automação. REV-02.

## Cinco decisões que exigem cautela

1. Ativar execução delegada ou fallback sem prova de revisão, custo e propriedade.
2. Prometer continuidade integral entre provedores com capacidades diferentes.
3. Retirar recursos, reduzir obrigações de aceite ou levar dados para outro proprietário sem paridade e restauração.
4. Assumir suporte multiplataforma, acesso remoto generalizado ou operação de equipes antes de demonstrar segurança e capacidade de suporte.
5. Financiar reescrita, SaaS ou crescimento pago com base em atividade do repositório.

## Se começássemos hoje

Começaria com um projeto, uma CLI, uma interrupção observável e uma decisão de aceite. Integraria Git e testes antes de desenhar um planejador. Preservaria a independência do processo, a distinção entre observação e controle, a rastreabilidade de custo desconhecido e a exigência de evidência.

**Condição de continuidade.** [EXP-01 a 06](19-validation-strategy.md) precisam mostrar incidência, esforço evitado, entendimento do contexto, retorno espontâneo e viabilidade de manutenção. Se o ganho desaparecer quando se contabilizam configuração, revisão e suporte, parar a expansão. Se o único valor observado for outro, reabrir a tese. Sem essa evidência, não declarar adequação ao mercado nem homologação integral.
