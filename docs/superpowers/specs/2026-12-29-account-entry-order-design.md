# Ordem de entrada das contas (CLI e web)

Status: aguardando aprovação.

## Intenção
`nexus <provider>` e a interface web devem indicar a mesma conta, e mostrar a
ordem em que as demais entram. Hoje são duas regras: `scheduler.Selector` (CLI)
e `nexus.RecommendResources` (web).

## Regra (por provider)
1. Só entram contas elegíveis. A elegibilidade é a da CLI, que é quem abre a sessão.
2. Vínculo do projeto (respeitando o piso de quota atual).
3. Prioridade configurada pelo usuário.
4. Menos sessões abertas: contas livres primeiro. No Codex, as sessões de um
   plano Pro pesam conforme o tamanho dele (5x ou 20x o Plus), arredondando
   para cima (ajuste de 02/01/2027, pedido pelo dono).
5. Maior quota restante, o mesmo percentual exibido na web (a janela mais apertada).
6. Conta padrão e, por fim, nome.

O bônus de "renova logo" deixa de influenciar a ordem. Consequência aceita:
quota prestes a renovar já não é gasta primeiro.

## Abordagens consideradas
- Mais quota primeiro, sessões só no desempate: é o que a web faz, mas concentra
  aberturas seguidas na mesma conta.
- **Contas livres primeiro, depois quota (escolhida):** distribui o uso.
- Web adota a regra atual da CLI: consistente, mas mantém o bônus de renovação.

## O que muda
- Uma única função de ordenação no scheduler.
- `POST /api/v1/resources/recommend` passa a devolver a ordem por provider
  calculada por ela.
- Tela de uso: posição numerada (1º, 2º, …), sessões abertas e, nas contas fora
  da fila, o motivo. Selo "melhor escolha" e sugestão dos lançadores de sessão
  (desktop e celular) seguem a mesma ordem.
- `nexus explain <provider>` lista na ordem, numerada; `--json` inclui a posição.
- Textos em PT-BR, EN e ES e entrada em `featureAnnouncements.ts`.

## Fora do escopo
- Escolha de recurso por missões, delegação e continuidade (usam requisitos de
  tarefa e continuam em `RecommendResources`).
- Alterar o IAPro-SDK.

## Critérios de aceite
- Com os mesmos dados, o 1º da web é a conta que a CLI abre, fora disputa
  simultânea por uma conta.
- Uma conta livre vem antes de uma ocupada, mesmo com menos quota (com mesmo
  vínculo e prioridade).
- A ia1 e a ia2, hoje "desconhecidas" na web e aceitas na CLI, aparecem com o
  mesmo estado nas duas.

## A cargo da implementação (decisões minhas)
- `:balance` continua rodiziando entre contas empatadas na nova ordem.
- A causa da divergência da ia1 e ia2 ainda não foi investigada.
