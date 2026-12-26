# NEX Companion 2D Lab — evidência

- Data: 2026-12-25T09:29:03.413Z
- SHA: 35f41b6c
- Script: `web/scripts/e2e-companion-lab.mjs` (fixture Core isolado por contexto de browser)
- Comportamentos capturados: ambient, greet, look, thinking, attention, error, resolved, offline-still.
- `rest` (drowse 180s): validado por `nexIdleDirector.test.ts` com clock injetado; sem captura visual em tempo real.
- O mock vive apenas em `context.route`; nenhuma rota de produção é tocada e nenhum estado é inferido.
- Status: histórico de uma execução anterior ao gate rígido. A frase sobre
  fallback não comprova que o rig atual foi validado. Use a execução estrita em
  [`strict-default-20261225/`](strict-default-20261225/).

## Capturas

- `captures/01-ambient.png`
- `captures/02-greet.png`
- `captures/03-look.png`
- `captures/04-thinking.png`
- `captures/05-attention.png`
- `captures/06-error.png`
- `captures/07-resolved.png`
- `captures/08-offline-still.png`
