# Usage Manager — evidência visual local (2026-12-21T16:11Z)

Capturas produzidas por `node web/scripts/e2e-manager-reports.mjs` na árvore atual
(`release/v1.0.0` @ `dd2b5910`, árvore local suja), com build do binário e do
`web/dist` a partir do código testado. Não há SHA publicado correspondente.

## Execução

```text
node web/scripts/e2e-manager-reports.mjs
exit 0
PASS Manager link: real authenticated API, synthetic verified account, disposable DB,
USD 12.00 -> 0 -> 12.00 -> 12.00 (never 24.00), drawer conflict/rebase, link concurrency,
existing price, offline account, reload, stale revision, injected write failure,
history/DB/CSV agreement, no fabricated telemetry and six drawer-closed Manager screenshots
across PT-BR/EN/ES desktop/mobile with no Axe violations or browser console/request failures.
```

Evidência bruta preservada em `/tmp/nexus-manager-link-evidence-xeGVoK` (cópia dos PNGs
neste diretório, `SHA256SUMS` ao lado).

## Capturas

| Arquivo | Idioma | Viewport | SHA-256 |
| --- | --- | --- | --- |
| `manager-pt-BR-desktop.png` | pt-BR | 1440×900 | `d67440094442bdee74e2c26b717d11ab4f5379602b3e96b0880b86060e24fee3` |
| `manager-pt-BR-390x844.png` | pt-BR | 390×844 | `0b3f0b2d78fc50758f9c93ee86e364b32b03179884e73620461e8b0d909592cb` |
| `manager-en-desktop.png` | en | 1440×900 | `e72ec0bb66b795de5c796fc3bf6a80242d7c588178cb2718c35ac99957a055e6` |
| `manager-en-390x844.png` | en | 390×844 | `6f3a31541fa1029229c52e748cf5ea724aecb95de628989e410e3f24e963409d` |
| `manager-es-desktop.png` | es | 1440×900 | `88a5e4490de42e1cd07cddde33774959263b2c97cbcd0ae9911734693ab3522e` |
| `manager-es-390x844.png` | es | 390×844 | `3ccaa8c71eaa381d5e4d531a43cbae0f842ff5d8716a053acae1effe1702ddcb` |

Inspeção visual em PT-BR desktop e mobile: identificação de conta, responsável,
valor declarado, `sem dados` quando não há cota medida, nenhum progressbar inventado,
cards empilhados no mobile sem rolagem horizontal e aviso de rodapé de que alocação
declarada não comprova consumo individual.

## Limite

Estas capturas certificam a superfície local com dados sintéticos. Não substituem a
tarefa 27: `node scripts/docs-verify.mjs` continua exigindo um manifesto visual ancorado
em SHA publicado que corresponda a esta árvore. Nenhum commit, push ou publicação foi
feito.