# Frontend verification report

- Generated: `2026-12-27T02:49:35Z`
- Branch: `unknown` @ `unknown`
- Verdict: **PASS** (10 pass / 0 fail)
- Dirty web/dist tree: no

## Gates

| Gate | Hard | Status | Duration | Detail |
| --- | --- | --- | --- | --- |
| Prettier (`prettier --check`) | yes | PASS | 24738ms | Checking formatting...<br>All matched files use Prettier code style! |
| TypeScript (`tsc --noEmit`) | yes | PASS | 41567ms | ok |
| ESLint (`eslint src`) | yes | PASS | 20901ms | ok |
| Stylelint (`stylelint "src/**/*.css"`) | yes | PASS | 2938ms | ok |
| Null-safe API array access | yes | PASS | 199ms | sem .length/.map direto em campos nullable conhecidos |
| Vitest (`vitest run`) | yes | PASS | 39585ms | RUN  v4.1.12 /tmp/iapro-design-qa/nexus-check/web<br><br><br> Test Files  281 passed (281)<br>      Tests  1789 passed (1789)<br>   Start at  22:51:06<br>   Duration  38.96s (transform 37.31s, setup 0ms, import 171.59s, tests 38.76s, environment 70.51s) |
| i18n catalog parity | yes | PASS | 1473ms | RUN  v4.1.12 /tmp/iapro-design-qa/nexus-check/web<br><br><br> Test Files  1 passed (1)<br>      Tests  8 passed (8)<br>   Start at  22:51:46<br>   Duration  1.00s (transform 640ms, setup 0ms, import 765ms, tests 51ms, environment 0ms) |
| Build + embed (`node scripts/build.mjs`) | yes | PASS | 3307ms | bundle.js      185.5 KB /   220.0 KB  16% headroom<br>  nex-v2.js      248.5 KB /   270.0 KB  8% headroom<br>  nex-v2.css      46.8 KB /    50.0 KB  6% headroom<br>Nexus web build complete: /tmp/iapro-design-qa/nexus-check/web/dist<br>≈ tailwindcss v4.3.3<br><br>Done in 359ms<br><br>  dist/chunks/chunk-BUVTLUPW.js                   380.8kb<br>  dist/chunks/chunk-V7OENINP.js                   295.0kb<br>  dist/chunks/chunk-3YNKCLNQ.js                   254.7kb<br>  dist/chunks/es-PALJJ5JR.js      |
| Embed sync (web/dist ≡ internal/.../embedded) | yes | PASS | 0ms | bundles idênticos (185457 bytes) |
| Critical UI markers in bundle | yes | PASS | 16ms | marcadores críticos presentes (7) |

## Residual risks / next operator steps

- Automated gates green.
- If UI still looks broken in the browser: restart `nexus web` so the new embedded bundle is loaded (`make build`).
- Manual smoke (not automated here): open Project Overview, Radar, one Agent terminal, and a second Project focus switch.

### Notes

- Binário `nexus` local não encontrado neste check — após PASS, rode `make build` para instalar.

## How to regenerate

```bash
make web-verify
# or
npm --prefix web run verify
```
