# Usage Manager E2E visual — 2026-12-20

`node web/scripts/e2e-manager-reports.mjs` terminou com exit 0. O E2E usou API autenticada do app local, conta sintética verificada e banco descartável; conferiu vínculo financeiro, recarga, conflito/rebase, concorrência, histórico, banco e CSV. Não consultou provedor real nem atribuiu telemetria fictícia.

O Playwright cobriu PT-BR, EN e ES em desktop e 390×844, com zero violações Axe e zero erros de console/rede. Foram preservadas as seis capturas abaixo. Elas pertencem à árvore local em `release/v1.0.0`; não são evidência do SHA publicado e não encerram T27.

| Captura | SHA-256 |
| --- | --- |
| `manager-en-390x844.png` | `6f15ed4f6072190b4f821f2e44b4994773c7498876dbf0bb251ed7a0e2774627` |
| `manager-en-desktop.png` | `08c84e04db38bc9ae0b6be9e1fae0781a73a348ff4f21b1472a856f2de65eee8` |
| `manager-es-390x844.png` | `9b7c5d47615d431354ef1202185519ef0b7e834a59403217f5910713e50736e7` |
| `manager-es-desktop.png` | `c4681506b0b79b14c86db166f6e575325e0e7c9bd4a3c5736e8233ed5ded1a74` |
| `manager-pt-BR-390x844.png` | `ac5755e7c41fc1372e9473d88008b723fa5967247b7ef6ba17d71487781bc65e` |
| `manager-pt-BR-desktop.png` | `751c273be6cf9535132a343601fe33c4aaf469ddef5f467ca2693561e3a38e00` |
