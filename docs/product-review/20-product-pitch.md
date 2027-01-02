# 20 · Nexus — volte ao trabalho certo

Apresentação executiva para decisão de investimento. Proposta de posicionamento em teste. [Anti-pitch](21-anti-pitch.md) · [Veredito](22-final-verdict.md).

## 1 · O momento que importa

Você deixa duas ferramentas trabalhando em projetos diferentes. Quando volta, uma pede sua intervenção e outra diz que terminou. Qual processo ainda está vivo? Em que pasta? O que realmente mudou? Este é um cenário hipotético para demonstração, não uma história de cliente.

O público inicial proposto é quem desenvolve em Linux, alterna ferramentas de programação assistida e responde pelo resultado no Git. Reiniciar trabalho pode custar tempo, contexto, revisão e consumo. [Frequência e magnitude ainda precisam ser medidas](02-problem-discovery.md).

## 2 · Por que mudar

Hoje é possível combinar a CLI habitual, tmux, worktrees, Git e CI. Aplicativos de agentes também oferecem supervisão e retorno. Para alguém satisfeito com essa rotina, instalar Nexus exige uma razão concreta. [Alternativas pesquisadas](03-market-research.md).

Nossa hipótese é que um único lugar para identificar a sessão, entender a interrupção e conferir a entrega pode reduzir a repetição de instruções e a chance de agir no projeto errado. A origem e a confiabilidade do estado importam mais que o número de integrações.

## 3 · A demonstração

Abrir uma pasta. Escolher uma CLI já autorizada. Delegar uma alteração pequena com critério de aceite. Sair e voltar. Ver se é o mesmo processo, uma retomada nativa ou uma nova sessão. Ler o diff e conferir o teste correspondente. Recusar o resultado se a evidência não corresponder ao código atual.

![Saída preservada na recarga de um shell local de teste](evidence/telas/reload.png)

**A imagem demonstra apenas o shell local.** A experiência completa acima é o alvo de [validação](19-validation-strategy.md). A decisão de escrever ou mudar de provedor permanece com o operador.

## 4 · O que já existe

Há Core local, projetos, terminais, gestão de contas, snapshots, observação de consumo, Web, CLI, Desktop e caminhos avançados. A [publicação v1.0.1](https://github.com/IAPro-Community/nexus/releases/tag/v1.0.1) tem escopo Linux e exceção documentada. A [auditoria](10-testing-audit.md) verificou recuperação de shell e cenários de controle com dados descartáveis. O contrato completo de Agent Workspace continua sem prova.

## 5 · O que ainda pode nos derrotar

A CLI nativa pode resolver suficientemente bem a tarefa. O usuário pode não precisar trocar de ferramenta. A prova pode aumentar o trabalho de revisão. A delegação ao Maestro tem [falha reproduzível](evidence/eng-maestro.md). Não temos coorte, economia demonstrada ou receita validada.

## 6 · O investimento pedido

Financiar uma sequência limitada de correções e um piloto comparativo. Primeiro tornar confiáveis a instalação, a identificação do trabalho e os controles. Depois repetir a comparação sem ajuda e decidir se vale sustentar outros provedores e suporte. [Marcos e custos relativos](17-product-roadmap.md).

Medir desenvolvedores que retomam trabalho interrompido e aceitam resultado com evidência sem duplicação em uma semana. Acompanhar também exposição à interrupção, tempo ativo, falso aceite, custo e retorno voluntário. [Definição completa](19-validation-strategy.md).

**Vale continuar por um ciclo porque já existe uma base testável.** A decisão de escalar depende de provar uma vantagem sobre o dia a dia do usuário.
