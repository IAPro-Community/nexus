# v1.1.0 — o que o owner dispensou (02/01/2027)

## Decisão

- **Pergunta:** a `v1.1.0` estável era recusada por duas travas: 7 dos 11 itens
  do NEX estavam só dispensados, e nenhum item do contrato Agent Workspace
  estava marcado como verificado. Como seguir?
- **Resposta do owner:** "Exceção só para v1.1.0".
- **Pergunta:** a estável também exige a certificação de 8 horas com IA real no
  commit final. Autoriza as mensagens aos provedores?
- **Resposta do owner:** "Dispensar a certificação".

## O que fica sem prova

- **NEX:** `behavior_8`, `operational_5`, `interaction_safety`,
  `hud_integration`, `site_integration`, `runtime_qa` e `site_qa` continuam
  dispensados, sem evidência. O site público continua sem o NEX.
- **Agent Workspace:** nenhuma das 48 capacidades está marcada como verificada
  (38 presentes e 10 parciais no código). A conferência item a item achou 39
  frases comprovadas, 56 parciais e 2 sem prova
  ([contrato](../validation/CONTRACT_1.1.0.md)).
- **Provedores reais:** a certificação de 8 horas com Codex, Claude e agy não
  roda. A missão autônoma real falhou em 01/01/2027, foi corrigida com teste e
  não foi repetida. O teste de 8 horas feito foi sem IA.

## O que continua obrigatório

- CI completo no commit exato, com a prova automática de cada item do contrato.
- Instalar, atualizar e desinstalar a partir de um manifesto assinado.
- Aprovação do NEX no commit exato do código.
- Confirmação do owner antes da tag.

## Alcance

Vale só para a tag `v1.1.0`. Qualquer outra versão volta às regras anteriores.
Este registro não afirma que o que foi dispensado foi testado.
