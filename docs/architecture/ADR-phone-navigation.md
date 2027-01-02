# ADR: Navegação do Nexus no celular centrada em atenção, busca e conversa

## Status

Aceito e implementado em 27/12/2026. Validação em aparelho físico pendente.

## Contexto

O telefone é usado para acompanhar agentes que trabalham em vários projetos ao
mesmo tempo. No SHA `9448d9f2`, com 12 projetos e 32 agentes, três avaliadores
automáticos sem acesso ao código receberam só os objetivos:

- aprovaram a migração nas três vezes, mas uma aprovou antes o pedido errado:
  o cartão não dizia qual agente perguntava;
- abrir um agente pelo nome levou 2, 11 e 17 ações, e falhou em uma das vezes;
- achar uma conversa sem saber o projeto levou 21, 12 e 14 ações, com duas
  falhas;
- ninguém conseguiu mandar uma imagem no chat.

O problema dominante era localizar algo sem saber em que projeto estava.

## Alternativas

| Critério | A. Incremental | B. Áreas de trabalho como no Herdr | C. Atenção, busca e conversa |
|---|---|---|---|
| Ideia | manter as abas e acrescentar filtros | escolher a área e depois o painel | início mostra quem espera; busca acha o resto |
| Ver quem espera em outro projeto | imediato | exige abrir a área ou ler um selo | imediato |
| Achar agente sem saber o projeto | percorrer a lista filtrada | percorrer áreas uma a uma | nome digitado, 2 toques |
| Achar conversa sem saber o projeto | trocar de projeto até achar | trocar de área até achar | título digitado, 2 toques |
| 30+ agentes | lista longa | divide por área | grupos recolhidos, filtros e busca |
| Custo | baixo | alto: segunda hierarquia ao lado de projetos | médio: reutiliza a paleta e a lista existentes |

A versão medida em `9448d9f2` representa A sem os filtros. **B foi avaliada por
análise de passos, não por protótipo**: não há medição dela aqui.

## Decisão

Adotar C e aproveitar de A os filtros por estado, projeto e agente.

1. O início lista todos os agentes por necessidade. Quem espera vem primeiro e é
   respondido ali mesmo, com nome do agente e do projeto.
2. A mesma busca do computador fica no topo do início e em todas as telas.
3. Chat ganha aba própria. Contas aparecem em uma linha no início.
4. O terminal tem um seletor com busca e grupos por estado, a parte do Herdr que
   resolve um problema real, sem criar outra hierarquia.
5. Lista que não pôde ser lida continua na tela, marcada como desatualizada.

## Resultado medido

Mesmos objetivos, nomes e limite de 18 ações; avaliadores novos em cada rodada.

| Objetivo | Antes | Depois |
|---|---|---|
| Aprovar o pedido certo | 3/3 (3, 1, 2), uma com aprovação errada antes | 3/3 (2, 2, 2), sem erro |
| Abrir agente pelo nome | 2/3 (2, 11, 17) | 3/3 (3, 3, 3) |
| Parar só um agente | 3/3 (8, 7, 11) | 3/3 (5, 5, 5), com confirmação |
| Achar conversa | 1/3 (21, 12, 14) | 3/3 (3, 3, 3) |
| Responder com texto | 3/3 (3, 5, 3) | 3/3 (4, 4, 3) |
| Mandar imagem no chat | 0/3 (18, 14, 12) | 3/3 (18, 9, 14) |
| Limite restante de uma conta | 0/3 | 0/3: a bancada não tinha limite medido |

Segunda rodada, em `fb6c3e60`, com contas medida e vencida e conversa em outro
projeto. O resultado foi conferido no servidor, não só no relato.

| Objetivo | Resultado |
|---|---|
| Aprovar o pedido certo | 3/3 (2, 2, 2) |
| Abrir agente pelo nome | 3/3 (3, 3, 3) |
| Parar só um agente | 3/3 (4, 4, 4), com confirmação |
| Achar conversa | 3/3 (3, 3, 3) |
| Responder com texto | 3/3 (3, 3, 4) |
| Mandar imagem no chat | 3/3 (13, 8, 13) |
| Limite restante de uma conta medida | 3/3 (2, 2, 2) |
| Conta com leitura vencida: a tela não inventa número | 3/3 (7, 6, 7) |
| Conversa nova em outro projeto | 3/3 (9, 9, 9) |

São três rodadas por versão, com avaliadores automáticos. Mostram direção, não
significância estatística, e não substituem pessoas com um telefone na mão.

## Consequências

- Uma área nova do produto precisa entrar na busca, em
  `web/src/app/commands/searchEntries.ts`.
- O servidor passa a fornecer nomes de agentes e conversas de todos os projetos
  em uma leitura só.
- Uma conversa nova tem endereço próprio, `/p/<projeto>/chat/new`, usado pela
  busca, pelo botão Novo e pelo seletor de projeto acima da mensagem.
- "Parar" só aparece na busca quando o nome do agente foi digitado, e abre a
  mesma confirmação da lista.
- Mandar imagem e começar conversa continuam os caminhos mais longos: a aba Chat
  abre a última conversa.
