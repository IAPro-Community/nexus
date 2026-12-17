# Frontend verification report

- Generated: `2026-12-17T21:32:58Z`
- Branch: `release/v1.0.0` @ `86a90b89`
- Verdict: **FAIL** (9 pass / 1 fail)
- Dirty web/dist tree: **yes**

## Gates

| Gate | Hard | Status | Duration | Detail |
| --- | --- | --- | --- | --- |
| Prettier (`prettier --check`) | yes | PASS | 139152ms | Checking formatting...<br>All matched files use Prettier code style! |
| TypeScript (`tsc --noEmit`) | yes | PASS | 103088ms | ok |
| ESLint (`eslint src`) | yes | PASS | 81443ms | ok |
| Stylelint (`stylelint "src/**/*.css"`) | yes | PASS | 4389ms | ok |
| Null-safe API array access | yes | PASS | 468ms | sem .length/.map direto em campos nullable conhecidos |
| Vitest (`vitest run`) | yes | FAIL | 80635ms | exit 1<br>RUN  v4.1.12 /projetos/nexus/web<br><br>stdout | src/i18n/i18nKeysAudit.test.ts > i18n key coverage > resolves every t() key against the en catalog (audit report)<br>STRICT-MISSING: ["manager.panelTitle"]<br><br> ❯ src/i18n/i18nKeysAudit.test.ts (1 test | 1 failed) 102ms<br>     × resolves every t() key against the en catalog (audit report) 99ms<br><br> Test Files  1 failed | 189 passed (190)<br>      Tests  1 failed | 1156 passed (1157)<br>   Start at  17:38:28<br>   Duration  79.16s  |
| i18n catalog parity | yes | PASS | 6604ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  1 passed (1)<br>      Tests  8 passed (8)<br>   Start at  17:39:50<br>   Duration  3.50s (transform 1.98s, setup 0ms, import 2.47s, tests 126ms, environment 0ms) |
| Build + embed (`node scripts/build.mjs`) | yes | PASS | 14638ms | bundle.js      185.1 KB /   220.0 KB  16% headroom<br>  nex-v2.js      247.6 KB /   270.0 KB  8% headroom<br>  nex-v2.css      45.8 KB /    50.0 KB  8% headroom<br>Nexus web build complete: /projetos/nexus/web/dist<br>≈ tailwindcss v4.3.3<br><br>Done in 1s<br><br>  dist/chunks/chunk-7IKJI45Q.js                   380.3kb<br>  dist/chunks/chunk-5OD3EKAH.js                   297.8kb<br>  dist/chunks/FlowRunsHistorySurface-SJ4JXPWI.js  261.1kb<br>  dist/chunks/chunk-3ZZNFH5Y.js                   192 |
| Embed sync (web/dist ≡ internal/.../embedded) | yes | PASS | 1ms | bundles idênticos (185139 bytes) |
| Critical UI markers in bundle | yes | PASS | 37ms | marcadores críticos presentes (7) |

## Residual risks / next operator steps

- Hard gates failed — do not claim frontend delivery until green.
  - Fix `test` then re-run `make web-verify`.

### Dirty paths

```
M web/src/App.tsx
 M web/src/features/settings/RemoteAccessTab.tsx
 M web/src/i18n/locales/en.ts
 M web/src/i18n/locales/es.ts
 M web/src/i18n/locales/pt-BR.ts
 M web/src/nexus/api.ts
?? web/src/app/ManagerPanelApp.module.scss
?? web/src/app/ManagerPanelApp.tsx
```

## How to regenerate

```bash
make web-verify
# or
npm --prefix web run verify
```
