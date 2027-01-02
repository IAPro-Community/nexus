# NEX-ID-v2 — registro de aprovação (31/12/2026)

## Decisão do dono

> "aprovo o robô em 3D, pode seguir com o resto do plano"

A aprovação veio depois da [prancha](../model-v2/prancha-aprovacao.png), com o robô
em 3D ao lado do anterior, em vários tamanhos e em fundo claro e escuro.

## O que foi aprovado

- O robô original refeito como modelo 3D, com o código em `model-v2/src/nexModel.ts`.
- Mesma anatomia: 2 aletas, 2 acoplamentos, visor escuro, 1 núcleo, 4 módulos e anel.
- As poses prontas em `web/public/nex/v2/nex-atlas.webp`, usadas pela janela nativa.
- Expressões só no visor, sem boca nem braços.

Os hashes estão em [`identity-lock.json`](../identity-lock.json).

## O que esta aprovação não faz

- Não homologa o Nex no Windows nem no macOS: ninguém o viu rodar lá.
- Não muda `RELEASE_READINESS.json` nem libera o Nex no site público.
- Não aprova giro de 360°: o modelo só tem as poses de frente que o app usa.
- Não autoriza a entrada em uma nova beta.
