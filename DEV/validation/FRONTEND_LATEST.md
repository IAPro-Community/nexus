# Frontend verification report

- Generated: `2026-12-17T14:36:28Z`
- Branch: `release/v1.0.0` @ `3d5b23e3`
- Verdict: **PASS** (10 pass / 0 fail)
- Dirty web/dist tree: no

## Gates

| Gate | Hard | Status | Duration | Detail |
| --- | --- | --- | --- | --- |
| Prettier (`prettier --check`) | yes | PASS | 37797ms | Checking formatting...<br>All matched files use Prettier code style! |
| TypeScript (`tsc --noEmit`) | yes | PASS | 57503ms | ok |
| ESLint (`eslint src`) | yes | PASS | 39486ms | ok |
| Stylelint (`stylelint "src/**/*.css"`) | yes | PASS | 5889ms | ok |
| Null-safe API array access | yes | PASS | 433ms | sem .length/.map direto em campos nullable conhecidos |
| Vitest (`vitest run`) | yes | PASS | 53302ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  187 passed (187)<br>      Tests  1147 passed (1147)<br>   Start at  10:38:50<br>   Duration  52.10s (transform 52.49s, setup 0ms, import 174.35s, tests 17.96s, environment 9.88s) |
| i18n catalog parity | yes | PASS | 3791ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  1 passed (1)<br>      Tests  8 passed (8)<br>   Start at  10:39:44<br>   Duration  2.33s (transform 1.42s, setup 0ms, import 1.82s, tests 93ms, environment 0ms) |
| Build + embed (`node scripts/build.mjs`) | yes | PASS | 8546ms | bundle.js      185.0 KB /   220.0 KB  16% headroom<br>  nex-v2.js      247.6 KB /   270.0 KB  8% headroom<br>  nex-v2.css      45.8 KB /    50.0 KB  8% headroom<br>Nexus web build complete: /projetos/nexus/web/dist<br>≈ tailwindcss v4.3.3<br><br>Done in 935ms<br><br>  dist/chunks/chunk-7IKJI45Q.js                   380.3kb<br>  dist/chunks/chunk-5OD3EKAH.js                   297.8kb<br>  dist/chunks/FlowRunsHistorySurface-XHBJZ46Z.js  261.1kb<br>  dist/chunks/chunk-AGSYKSAZ.js                    |
| Embed sync (web/dist ≡ internal/.../embedded) | yes | PASS | 1ms | bundles idênticos (184952 bytes) |
| Critical UI markers in bundle | yes | PASS | 45ms | marcadores críticos presentes (7) |

## Residual risks / next operator steps

- Automated gates green.
- If UI still looks broken in the browser: restart `nexus web` so the new embedded bundle is loaded (`make build`).
- Manual smoke (not automated here): open Project Overview, Radar, one Agent terminal, and a second Project focus switch.

## How to regenerate

```bash
make web-verify
# or
npm --prefix web run verify
```
