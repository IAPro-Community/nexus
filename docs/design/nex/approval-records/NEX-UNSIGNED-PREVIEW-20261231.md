# Canal de teste sem assinatura com o NEX — 1.1.0-beta.2 (31/12/2026)

## O que o dono disse

> "publica uma nova beta sem assinatura"

A frase respondeu à recomendação de publicar uma nova beta sem assinatura, como
a `1.1.0-beta.1`, já com as correções de segurança de 31/12.

## Alcance

- Vale para a pré-versão `v1.1.0-beta.2`, publicada como teste sem assinatura.
- Vale para o código em `preview_channel.candidate_commit` do
  `RELEASE_READINESS.json` (`72562c09d908ea48c7bdf3cfb5d9c12f332ca888`), seguido apenas
  de mudanças em `docs/` e `DEV/`.
- Desde a `1.1.0-beta.1`, o NEX mudou no commit `2751e33d`, que corrige o corte
  ao trocar o modo pela bandeja.
- O dono não fez uma nova avaliação visual do NEX. Os portões
  `WAIVED_BY_OWNER` continuam assim, o status continua `BLOCKED` e isto não é
  homologação.

## Fora do alcance

- Versão estável, assinatura e canal de atualização: continuam exigindo
  `--require-ready`.
- Página pública do NEX (`AGENTS.md` §8).
- Identidade `NEX-ID-v1`.
