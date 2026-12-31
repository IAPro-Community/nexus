# Canal de teste sem assinatura com o NEX — autorização do dono (30/12/2026)

## O que o dono disse

> "pode deixar o 2.0 ativado para todos excluir oq não vamos usar e nas proximas
> versões validamos, vamos entender que ele está pronto"

> "Push e publicação liberados"

> "pode seguir, depois do merge faça os instaladores"

O dono também aprovou o plano desta rodada, que descreve o canal de teste sem
certificados e a mudança da regra de publicação para aceitar dispensas
registradas.

## Alcance

- Vale para a pré-versão `v1.1.0-beta.1`, publicada como teste sem assinatura.
- Vale para o código indicado em `preview_channel.candidate_commit` do
  `RELEASE_READINESS.json`, seguido apenas de mudanças em `docs/` e `DEV/`.
- Os portões `WAIVED_BY_OWNER` continuam assim. Nenhum vira `PASSED`, o status
  continua `BLOCKED` e isto não é homologação.

## Fora do alcance

- Versão estável, assinatura e canal de atualização: continuam exigindo
  `--require-ready`.
- Página pública do NEX (`AGENTS.md` §8).
- Identidade `NEX-ID-v1`.
