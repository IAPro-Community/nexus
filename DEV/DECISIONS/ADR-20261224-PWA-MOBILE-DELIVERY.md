# ADR-20261224 — Cache PWA e integridade de envio mobile

- **Status:** aceita localmente; não publicada.
- **Data:** 2026-12-24.
- **Contexto:** o telefone pode trocar de rede entre um envio e sua resposta. Assets estáticos também podem atualizar entre a navegação e o carregamento de chunks lazy.

## Decisões

1. Calcular a identidade de um service worker a partir de todos os assets que entram no shell, incluindo JavaScript e CSS. Só ativar a versão nova quando o precache inteiro estiver gravado. Manter a versão anterior para abas que ainda executam seus chunks.
2. A API de pedido ao agente aceita `request_id`. O servidor guarda hash e resultado por agente durante sete dias. Uma repetição do mesmo pedido devolve o resultado; uma repetição ambígua não dispara o agente de novo. A tabela não armazena o texto do pedido.
3. A entrada do terminal só é declarada confirmada quando o servidor responde `input_ack`. Clientes/servidores sem ACK comunicam estado não confirmado. O cliente nunca repete input sozinho.
4. Rascunhos de comentário ficam apenas no armazenamento local do navegador, separados por projeto, agente e arquivo, expiram em 24 horas e podem ser apagados individualmente.

## Alternativas consideradas

- Cache-first sem precache completo: rejeitada por permitir mistura de releases e cache parcial.
- Reenvio automático após timeout: rejeitado porque uma resposta perdida não prova que o computador não aceitou o conteúdo.
- Deduplicação só em memória: rejeitada porque reinício do servidor reabriria a janela de duplicação.
- Armazenar o texto no backend para recuperar o rascunho: rejeitado por ampliar retenção de código/solicitação sem necessidade.

## Consequências

- Adiciona a migração `0058_agent_ask_requests.sql` e exige limpeza após sete dias.
- Um envio sem confirmação mantém o rascunho e exige inspeção humana antes de tentar novamente.
- Cache local ocupa espaço de duas versões; novas telas precisam respeitar o orçamento Web já próximo do limite.
- O ACK prova recebimento/admissão pelo computador, não execução nem sucesso pelo agente.

## Validação

Ver [execução e gates PWA](../validation/pwa-review/IMPLEMENTATION.md), incluindo E2E de sete cenários, E2E mobile de treze fluxos e testes Go/TypeScript.
