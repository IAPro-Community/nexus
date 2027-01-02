# Contrato do Agent Workspace na 1.1.0, item a item

Base: `docs/reference/agent-workspace-v1.json`, 48 capacidades, todas marcadas
como obrigatórias para a release. São 97 frases de aceite.

Método: leitura do código e dos testes. **COMPROVADO** quer dizer que existe um
teste que falharia se o comportamento sumisse, não que ele rodou agora.
**PARCIAL** é implementado com prova incompleta ou com parte faltando.
**AUSENTE** é o que a frase pede e o produto não faz. **SEM PROVA** é
implementado sem teste que o sustente.

| Resultado | Frases |
|---|---|
| COMPROVADO | 39 |
| PARCIAL | 56 |
| AUSENTE | 0 |
| SEM PROVA | 2 |

## O que estava ausente

A primeira conferência achou dez frases que o produto não cumpria. Situação
depois da implementação:

| Capacidade | Frase | Resultado |
|---|---|---|
| consult-another-agent | Solicitar segunda opinião com contexto e escopo do Maestro | PARCIAL: pedido no Review, com as mudanças como escopo. O roteiro do Maestro só vai junto quando a etapa Maestro, ainda experimental, está ligada |
| consult-another-agent | Evitar loops, auto-delegação e ações externas | COMPROVADO: o servidor recusa o próprio autor, o turno é somente leitura e não inicia outro |
| parallel-challenge | Distribuir uma especificação a vários Agents e comparar | COMPROVADO: um agente por conta, cada um em sua worktree, e comparação sem merge nem classificação. Não rodou com CLIs reais |
| workspace-sharing | Compartilhar observação por projeto ou Agent | COMPROVADO: o link abre uma página de leitura, com projeto inteiro ou um agente |
| maestro-canonical-memory | O Nexus guarda só checkpoint, sem segunda memória | PARCIAL: depois de migrada, a memória local não informa prompt nem plano. Antes da migração, que só a pessoa autoriza, ela continua valendo |
| browser-studio | Navegador integrado a terminal, diff e inspetor do Agent | PARCIAL: a barra do navegador abre o inspetor e o Review; o teste cobre os botões, não a abertura das janelas |
| floating-inspector | Inspetor destacável com estado, identidade, prova e linhagem | COMPROVADO: fica em janela ao lado do trabalho |
| follow-agent | Não assumir o teclado sem consentimento | COMPROVADO: abrir só observa; escrever assume o teclado livre |
| agent-command-center | Estado do agente sem deduzir do texto do terminal | COMPROVADO: só o relatório do CLI vira estado. Hoje, no terminal, só o `agy` relata; os demais aparecem como ativos e a pergunta lida na tela como "parece esperar você" |
| agent-timeline | Linha do tempo com o início, anexos, cota, passagem e recuperação | COMPROVADO: o início passa a ser gravado |

## Sem prova

| Capacidade | Frase |
|---|---|
| browser-pane | Sem iframe no lugar da automação de navegador |
| maestro-managed-dependency | O Maestro continua funcionando sem o Nexus (é verificação do repositório dele) |

## Parciais com parte faltando

Além de provas incompletas, estas frases têm parte não implementada:

- remote-terminal: não há credencial própria do terminal; usa a da sessão.
- change-collision-detector e change-radar: só mudanças ainda sem commit; a
  tela não mostra trechos, agente nem commit de base.
- release-desk: não junta provas nem diff; os critérios não são impostos.
- resource-recommendations: recomenda conta, não modelo.
- runtime-health: o diagnóstico aparece no inspetor do agente; não há ação de
  recuperação a partir dele.
- agent-compare: critérios explícitos não aparecem na tela.
- review-handoff: o diff segue para o revisor pela segunda opinião do Review;
  a resposta fica em uma conversa, sem registro ligado ao dono do Run.
- browser-automation: não há trilha de auditoria.
- visual-diff: não guarda a imagem de antes nem o resultado.
- remote-generated-outputs: não há prazo de expiração.
- maestro-canonical-memory: desfazer a migração é pela linha de comando
  (`nexus maestro memory-migrate rollback`), não pela interface.

## Corrigido durante a conferência

- O inspetor de elementos recortava outro ponto em página rolada, e as máscaras
  dos campos sensíveis não caíam sobre eles.
- O acesso temporário ao navegador copiava um comando que não existe.
- O teste de que a comparação não altera o projeto olhava o arquivo errado.

## Só o dono consegue ver

Conferir em aparelho real: celular pelo Connect (controle único, revogação,
continuidade entre aparelhos, voz), HUD do Nex na área de trabalho, e os pacotes
instalados. Windows e macOS ficam como NÃO TESTADO nesta versão.
