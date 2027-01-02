# Pareceres de campo

Corte de 24/12/2026. Cinco leituras analíticas do mesmo ensaio, com critérios próprios. São avaliações do auditor. Nenhuma corresponde ao depoimento de uma pessoa recrutada. [Protocolo](testes.md) e [medições](medicoes.jsonl).

## Usuário iniciante

**Decisão sugerida • Simplificar a primeira tela.** O [guia](telas/inicio.png) me orienta a instalar uma CLI, mas já posso abrir um projeto e executar comandos locais. Avançar levou a [contas sem provedor](telas/contas.png). A alternativa útil ficou evidente quando fechei o guia. Eu procuraria uma escolha explícita entre trabalhar localmente agora e conectar uma CLI. O teste decisivo é conseguir abrir um terminal e explicar o próximo passo sem receber instruções do moderador.

## UX Research

**Decisão sugerida • Testar o problema antes de redesenhar.** [Retomar a tela](telas/reload.png) dá uma pista de valor de continuidade. A amostra é uma única máquina com uma pessoa operando por automação. Não há inferência defensável de tempo humano, dificuldade ou preferência. Recrutar quem alternou tarefas ontem e também quem desistiu no primeiro dia. Pedir que reproduzam um episódio recente com a própria ferramenta. Se o esforço estiver em revisar o resultado, a prioridade muda de retomada para revisão.

## Product Designer

**Decisão sugerida • Preservar o espaço de trabalho, diminuir a competição entre controles.** O [terminal do agente](telas/agent-terminal-follow-failure.png) comprime ações de modo, tipografia, controle, instruções, descoberta e acompanhamento. A ajuda interceptou uma ação operacional. O [guia](telas/inicio.json) também tem semântica inconsistente. Testaria uma barra com estado, controle e acompanhamento sempre acessíveis, secundários em menu nativo do sistema existente. Manter atalhos para especialistas. Validar por foco visível e clique sem sobreposição.

## Qualidade e automação

**Decisão sugerida • Bloquear afirmações amplas de paridade.** A verificação Web aprova componentes e o cenário padrão. A [reprodução da submissão](eng-maestro-result.txt) falha entre camadas. A alternativa mais barata é usar o corpo produzido pelo cliente num teste de contrato com o handler e uma ponte falsa que contabilize admissões. Confirmar ACK, rejeição e nenhuma execução duplicada. Não inferir que os testes do runner local cobrem o executor externo.

## Performance e custos

**Decisão sugerida • Medir por resultado útil.** O [ensaio sem provedor](medicoes.jsonl) sugere que inicialização e chamadas simples são viáveis nesta máquina. O orçamento de CSS tem pouca folga e merece prevenção. Não há amostra de custo por tarefa aceita, minutos de revisão ou uso sob vários provedores. Comparar a mesma classe de mudança com CLI e Nexus, incluindo tentativas descartadas, falhas e tempo humano. Uma economia de tokens que aumenta o retrabalho não justifica investimento.
