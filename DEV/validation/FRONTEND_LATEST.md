# Frontend verification report

- Generated: `2026-12-18T00:04:20Z`
- Branch: `release/v1.0.0` @ `9229d852`
- Verdict: **PASS** (10 pass / 0 fail)
- Dirty web/dist tree: **yes**

## Gates

| Gate | Hard | Status | Duration | Detail |
| --- | --- | --- | --- | --- |
| Prettier (`prettier --check`) | yes | PASS | 69986ms | Checking formatting...<br>All matched files use Prettier code style! |
| TypeScript (`tsc --noEmit`) | yes | PASS | 54721ms | ok |
| ESLint (`eslint src`) | yes | PASS | 28018ms | ok |
| Stylelint (`stylelint "src/**/*.css"`) | yes | PASS | 6536ms | ok |
| Null-safe API array access | yes | PASS | 377ms | sem .length/.map direto em campos nullable conhecidos |
| Vitest (`vitest run`) | yes | PASS | 40981ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  190 passed (190)<br>      Tests  1157 passed (1157)<br>   Start at  20:07:02<br>   Duration  39.16s (transform 39.32s, setup 0ms, import 131.55s, tests 13.33s, environment 8.68s) |
| i18n catalog parity | yes | PASS | 3337ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  1 passed (1)<br>      Tests  8 passed (8)<br>   Start at  20:07:42<br>   Duration  2.14s (transform 1.38s, setup 0ms, import 1.68s, tests 79ms, environment 0ms) |
| Build + embed (`node scripts/build.mjs`) | yes | PASS | 9747ms | bundle.js      185.1 KB /   220.0 KB  16% headroom<br>  nex-v2.js      247.6 KB /   270.0 KB  8% headroom<br>  nex-v2.css      45.8 KB /    50.0 KB  8% headroom<br>Nexus web build complete: /projetos/nexus/web/dist<br>≈ tailwindcss v4.3.3<br><br>Done in 1s<br><br>  dist/chunks/chunk-7IKJI45Q.js                   380.3kb<br>  dist/chunks/chunk-5OD3EKAH.js                   297.8kb<br>  dist/chunks/FlowRunsHistorySurface-SJ4JXPWI.js  261.1kb<br>  dist/chunks/chunk-XXMGZHAA.js                   193 |
| Embed sync (web/dist ≡ internal/.../embedded) | yes | PASS | 0ms | bundles idênticos (185139 bytes) |
| Critical UI markers in bundle | yes | PASS | 27ms | marcadores críticos presentes (7) |

## Residual risks / next operator steps

- Automated gates green.
- If UI still looks broken in the browser: restart `nexus web` so the new embedded bundle is loaded (`make build`).
- Manual smoke (not automated here): open Project Overview, Radar, one Agent terminal, and a second Project focus switch.

### Dirty paths

```
M web/src/app/ManagerPanelApp.module.scss
 M web/src/features/usage/ManagerAccountsPanel.module.scss
 M web/src/features/usage/ManagerAccountsPanel.tsx
 M web/src/i18n/locales/en.ts
 M web/src/i18n/locales/es.ts
 M web/src/i18n/locales/pt-BR.ts
```

## How to regenerate

```bash
make web-verify
# or
npm --prefix web run verify
```
