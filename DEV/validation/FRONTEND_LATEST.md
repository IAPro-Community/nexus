# Frontend verification report

- Generated: `2026-12-02T20:11:47Z`
- Branch: `release/v1.0.0` @ `6acb5048`
- Verdict: **PASS** (10 pass / 0 fail)
- Dirty web/dist tree: no

## Gates

| Gate | Hard | Status | Duration | Detail |
| --- | --- | --- | --- | --- |
| Prettier (`prettier --check`) | yes | PASS | 16959ms | Checking formatting...<br>All matched files use Prettier code style! |
| TypeScript (`tsc --noEmit`) | yes | PASS | 31662ms | ok |
| ESLint (`eslint src`) | yes | PASS | 15036ms | ok |
| Stylelint (`stylelint "src/**/*.css"`) | yes | PASS | 2653ms | ok |
| Null-safe API array access | yes | PASS | 189ms | sem .length/.map direto em campos nullable conhecidos |
| Vitest (`vitest run`) | yes | PASS | 24053ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  178 passed (178)<br>      Tests  1110 passed (1110)<br>   Start at  16:12:54<br>   Duration  23.46s (transform 21.42s, setup 0ms, import 78.91s, tests 7.37s, environment 1.58s) |
| i18n catalog parity | yes | PASS | 1474ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  1 passed (1)<br>      Tests  8 passed (8)<br>   Start at  16:13:18<br>   Duration  949ms (transform 550ms, setup 0ms, import 712ms, tests 42ms, environment 0ms) |
| Build + embed (`node scripts/build.mjs`) | yes | PASS | 4181ms | bundle.js      185.0 KB /   220.0 KB  16% headroom<br>  nex-v2.js      247.5 KB /   270.0 KB  8% headroom<br>  nex-v2.css      45.8 KB /    50.0 KB  8% headroom<br>Nexus web build complete: /projetos/nexus/web/dist<br>≈ tailwindcss v4.3.3<br><br>Done in 503ms<br><br>  dist/chunks/chunk-RQUT27NB.js                   286.4kb<br>  dist/chunks/chunk-33QX736V.js                   285.3kb<br>  dist/chunks/FlowRunsHistorySurface-EZ6XIJBS.js  261.1kb<br>  dist/bundle.js                                   |
| Embed sync (web/dist ≡ internal/.../embedded) | yes | PASS | 1ms | bundles idênticos (184992 bytes) |
| Critical UI markers in bundle | yes | PASS | 19ms | marcadores críticos presentes (7) |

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
