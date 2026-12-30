# Nex 2.0 como HUD padrão do Desktop — decisão do dono (30/12/2026)

## Decisão

> "pode deixar o 2.0 ativado para todos excluir oq não vamos usar e nas proximas
> versões validamos, vamos entender que ele está pronto"

## O que mudou

- `NEX_V2` vem ligado por padrão. Quem tinha desligado continua desligado.
- O HUD anterior do Desktop (cápsula, mascote em janela própria, popup destacado e
  click-through) foi removido. Desligar `NEX_V2` deixa o Desktop sem HUD nativo.
- O canto e o "sempre visível" salvos no HUD anterior passam para o Nex 2.0 na
  primeira abertura.
- O HUD da página Web não mudou: o Nex 2.0 só existe como janela nativa.
- Saiu também `web/scripts/e2e-companion-lab.mjs`, que testava o HUD removido.
  As evidências antigas que o citam continuam como histórico.

## O que esta decisão não faz

- Não homologa o Nex 2.0. Não há validação visual em Windows, macOS nem Wayland.
- Não altera `RELEASE_READINESS.json`: o que está sem prova continua
  `WAIVED_BY_OWNER`, nunca `PASSED`.
- Não muda a política da página pública (`AGENTS.md` §8) nem a identidade
  `NEX-ID-v1`.

## Como voltar atrás

Para uma pessoa: iniciar o Nexus com `NEXUS_FEATURE_NEX_V2=false` (sem HUD
nativo). Para o projeto: reverter o commit que remove o HUD anterior e o que liga
`NEX_V2` por padrão.
