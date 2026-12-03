# Frontend verification report

- Generated: `2026-12-02T20:19:44Z`
- Branch: `release/v1.0.0` @ `859498a2`
- Verdict: **PASS** (10 pass / 0 fail)
- Dirty web/dist tree: **yes**

## Gates

| Gate | Hard | Status | Duration | Detail |
| --- | --- | --- | --- | --- |
| Prettier (`prettier --check`) | yes | PASS | 19711ms | Checking formatting...<br>All matched files use Prettier code style! |
| TypeScript (`tsc --noEmit`) | yes | PASS | 32039ms | ok |
| ESLint (`eslint src`) | yes | PASS | 15511ms | ok |
| Stylelint (`stylelint "src/**/*.css"`) | yes | PASS | 2859ms | ok |
| Null-safe API array access | yes | PASS | 157ms | sem .length/.map direto em campos nullable conhecidos |
| Vitest (`vitest run`) | yes | PASS | 16384ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  178 passed (178)<br>      Tests  1110 passed (1110)<br>   Start at  16:20:55<br>   Duration  15.76s (transform 14.74s, setup 0ms, import 53.84s, tests 4.01s, environment 1.02s) |
| i18n catalog parity | yes | PASS | 1351ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  1 passed (1)<br>      Tests  8 passed (8)<br>   Start at  16:21:11<br>   Duration  858ms (transform 519ms, setup 0ms, import 653ms, tests 30ms, environment 0ms) |
| Build + embed (`node scripts/build.mjs`) | yes | PASS | 3241ms | bundle.js      185.0 KB /   220.0 KB  16% headroom<br>  nex-v2.js      247.5 KB /   270.0 KB  8% headroom<br>  nex-v2.css      45.8 KB /    50.0 KB  8% headroom<br>Nexus web build complete: /projetos/nexus/web/dist<br>≈ tailwindcss v4.3.3<br><br>Done in 391ms<br><br>  dist/chunks/chunk-RQUT27NB.js                   286.4kb<br>  dist/chunks/chunk-33QX736V.js                   285.3kb<br>  dist/chunks/FlowRunsHistorySurface-EZ6XIJBS.js  261.1kb<br>  dist/bundle.js                                   |
| Embed sync (web/dist ≡ internal/.../embedded) | yes | PASS | 1ms | bundles idênticos (184992 bytes) |
| Critical UI markers in bundle | yes | PASS | 18ms | marcadores críticos presentes (7) |

## Residual risks / next operator steps

- Automated gates green.
- If UI still looks broken in the browser: restart `nexus web` so the new embedded bundle is loaded (`make build`).
- Manual smoke (not automated here): open Project Overview, Radar, one Agent terminal, and a second Project focus switch.

### Dirty paths

```
M web/src/features/agents/AgentsSurface.module.scss
 M web/src/features/sessions/SessionsSurface.module.scss
```

## How to regenerate

```bash
make web-verify
# or
npm --prefix web run verify
```
