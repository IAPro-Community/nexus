# Canal de teste sem assinatura com o NEX — 1.1.0-beta.2 (31/12/2026)

## O que o dono disse

> "publica uma nova beta sem assinatura"

A frase respondeu à recomendação de publicar uma nova beta sem assinatura, como
a `1.1.0-beta.1`, já com as correções de segurança de 31/12.

## Alcance

- Vale para a pré-versão `v1.1.0-beta.2`, publicada como teste sem assinatura.
- Vale para o código em `preview_channel.candidate_commit` do
  `RELEASE_READINESS.json` (`36f2af7aaa278898327af6e0d45c4c5eb5a36fbd`), seguido apenas
  de mudanças em `docs/` e `DEV/`.
- Desde a `1.1.0-beta.1`, o NEX mudou no commit `2751e33d`, que corrige o corte
  ao trocar o modo pela bandeja.
- O dono não fez uma nova avaliação visual do NEX. Os portões
  `WAIVED_BY_OWNER` continuam assim, o status continua `BLOCKED` e isto não é
  homologação.

## Segunda geração

A primeira geração, no commit `2115621f`, não foi publicada: o GitHub recusou
criar a release. O número `1.1.0-beta.2` foi mantido, e o código passou a incluir
a correção da troca de conta no Windows (`109b5fc3`), que o dono pediu em
seguida: "corrige o teste intermitente do Windows". O NEX não mudou entre as
duas gerações.

## Terceira geração

A segunda geração, no commit `972ec159`, também não foi publicada: o GitHub não
tinha máquina macOS arm64 disponível. O código passou a incluir a troca do
terminal do Windows para o IAPro-SDK (`eb300bef`) e a correção da tela de sessão
expirada no Desktop (`36f2af7a`), relatada pelo dono. O NEX não mudou.

## Fora do alcance

- Versão estável, assinatura e canal de atualização: continuam exigindo
  `--require-ready`.
- Página pública do NEX (`AGENTS.md` §8).
- Identidade `NEX-ID-v1`.
