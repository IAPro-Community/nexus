# Frontend verification report

- Generated: `2026-12-02T17:15:52Z`
- Branch: `release/v1.0.0` @ `09e1f653`
- Verdict: **PASS** (10 pass / 0 fail)
- Dirty web/dist tree: no

## Gates

| Gate | Hard | Status | Duration | Detail |
| --- | --- | --- | --- | --- |
| Prettier (`prettier --check`) | yes | PASS | 17702ms | Checking formatting...<br>All matched files use Prettier code style! |
| TypeScript (`tsc --noEmit`) | yes | PASS | 30418ms | ok |
| ESLint (`eslint src`) | yes | PASS | 16215ms | ok |
| Stylelint (`stylelint "src/**/*.css"`) | yes | PASS | 2754ms | ok |
| Null-safe API array access | yes | PASS | 152ms | sem .length/.map direto em campos nullable conhecidos |
| Vitest (`vitest run`) | yes | PASS | 18574ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  178 passed (178)<br>      Tests  1109 passed (1109)<br>   Start at  13:16:59<br>   Duration  18.00s (transform 16.96s, setup 0ms, import 59.17s, tests 5.29s, environment 1.09s) |
| i18n catalog parity | yes | PASS | 1221ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  1 passed (1)<br>      Tests  8 passed (8)<br>   Start at  13:17:18<br>   Duration  802ms (transform 481ms, setup 0ms, import 595ms, tests 28ms, environment 0ms) |
| Build + embed (`node scripts/build.mjs`) | yes | PASS | 3553ms | bundle.js      185.0 KB /   220.0 KB  16% headroom<br>  nex-v2.js      247.5 KB /   270.0 KB  8% headroom<br>  nex-v2.css      45.8 KB /    50.0 KB  8% headroom<br>Nexus web build complete: /projetos/nexus/web/dist<br>≈ tailwindcss v4.3.3<br><br>Done in 375ms<br><br>  dist/chunks/chunk-RQUT27NB.js                   286.4kb<br>  dist/chunks/chunk-33QX736V.js                   285.3kb<br>  dist/chunks/FlowRunsHistorySurface-EZ6XIJBS.js  261.1kb<br>  dist/bundle.js                                   |
| Embed sync (web/dist ≡ internal/.../embedded) | yes | PASS | 1ms | bundles idênticos (184992 bytes) |
| Critical UI markers in bundle | yes | PASS | 21ms | marcadores críticos presentes (7) |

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
