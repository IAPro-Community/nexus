# Frontend verification report

- Generated: `2026-12-17T20:09:52Z`
- Branch: `release/v1.0.0` @ `7f4e5fe4`
- Verdict: **PASS** (10 pass / 0 fail)
- Dirty web/dist tree: no

## Gates

| Gate | Hard | Status | Duration | Detail |
| --- | --- | --- | --- | --- |
| Prettier (`prettier --check`) | yes | PASS | 58308ms | Checking formatting...<br>All matched files use Prettier code style! |
| TypeScript (`tsc --noEmit`) | yes | PASS | 67806ms | ok |
| ESLint (`eslint src`) | yes | PASS | 43349ms | ok |
| Stylelint (`stylelint "src/**/*.css"`) | yes | PASS | 5793ms | ok |
| Null-safe API array access | yes | PASS | 471ms | sem .length/.map direto em campos nullable conhecidos |
| Vitest (`vitest run`) | yes | PASS | 62691ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  190 passed (190)<br>      Tests  1157 passed (1157)<br>   Start at  16:12:49<br>   Duration  61.24s (transform 64.23s, setup 0ms, import 214.45s, tests 22.65s, environment 12.40s) |
| i18n catalog parity | yes | PASS | 3577ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  1 passed (1)<br>      Tests  8 passed (8)<br>   Start at  16:13:51<br>   Duration  2.30s (transform 1.32s, setup 0ms, import 1.75s, tests 158ms, environment 0ms) |
| Build + embed (`node scripts/build.mjs`) | yes | PASS | 10026ms | bundle.js      185.0 KB /   220.0 KB  16% headroom<br>  nex-v2.js      247.6 KB /   270.0 KB  8% headroom<br>  nex-v2.css      45.8 KB /    50.0 KB  8% headroom<br>Nexus web build complete: /projetos/nexus/web/dist<br>≈ tailwindcss v4.3.3<br><br>Done in 1s<br><br>  dist/chunks/chunk-7IKJI45Q.js                   380.3kb<br>  dist/chunks/chunk-5OD3EKAH.js                   297.8kb<br>  dist/chunks/FlowRunsHistorySurface-SJ4JXPWI.js  261.1kb<br>  dist/chunks/chunk-OOZF6MTE.js                   191 |
| Embed sync (web/dist ≡ internal/.../embedded) | yes | PASS | 1ms | bundles idênticos (184952 bytes) |
| Critical UI markers in bundle | yes | PASS | 65ms | marcadores críticos presentes (7) |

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
