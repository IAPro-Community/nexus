# Frontend verification report

- Generated: `2026-12-17T19:02:21Z`
- Branch: `release/v1.0.0` @ `3368ec6c`
- Verdict: **FAIL** (9 pass / 1 fail)
- Dirty web/dist tree: **yes**

## Gates

| Gate | Hard | Status | Duration | Detail |
| --- | --- | --- | --- | --- |
| Prettier (`prettier --check`) | yes | FAIL | 163247ms | exit 1<br>Checking formatting...<br>[warn] src/features/usage/capacityProjectionModel.test.ts<br>[warn] src/features/usage/managerAccountsModel.test.ts<br>[warn] src/features/usage/managerAccountsModel.ts<br>[warn] src/features/usage/UsageAccountCard.tsx<br>[warn] Code style issues found in 4 files. Run Prettier with --write to fix. |
| TypeScript (`tsc --noEmit`) | yes | PASS | 313200ms | ok |
| ESLint (`eslint src`) | yes | PASS | 160215ms | ok |
| Stylelint (`stylelint "src/**/*.css"`) | yes | PASS | 28581ms | ok |
| Null-safe API array access | yes | PASS | 1347ms | sem .length/.map direto em campos nullable conhecidos |
| Vitest (`vitest run`) | yes | PASS | 196174ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  190 passed (190)<br>      Tests  1157 passed (1157)<br>   Start at  15:13:33<br>   Duration  189.95s (transform 231.45s, setup 0ms, import 694.00s, tests 54.44s, environment 30.26s) |
| i18n catalog parity | yes | PASS | 12099ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  1 passed (1)<br>      Tests  8 passed (8)<br>   Start at  15:16:47<br>   Duration  8.06s (transform 5.79s, setup 0ms, import 7.01s, tests 161ms, environment 0ms) |
| Build + embed (`node scripts/build.mjs`) | yes | PASS | 30314ms | bundle.js      185.0 KB /   220.0 KB  16% headroom<br>  nex-v2.js      247.6 KB /   270.0 KB  8% headroom<br>  nex-v2.css      45.8 KB /    50.0 KB  8% headroom<br>Nexus web build complete: /projetos/nexus/web/dist<br>≈ tailwindcss v4.3.3<br><br>Done in 2s<br><br>  dist/chunks/chunk-7IKJI45Q.js                   380.3kb<br>  dist/chunks/chunk-5OD3EKAH.js                   297.8kb<br>  dist/chunks/FlowRunsHistorySurface-SJ4JXPWI.js  261.1kb<br>  dist/chunks/chunk-OOZF6MTE.js                   191 |
| Embed sync (web/dist ≡ internal/.../embedded) | yes | PASS | 1ms | bundles idênticos (184952 bytes) |
| Critical UI markers in bundle | yes | PASS | 192ms | marcadores críticos presentes (7) |

## Residual risks / next operator steps

- Hard gates failed — do not claim frontend delivery until green.
  - Fix `format` then re-run `make web-verify`.

### Dirty paths

```
M web/src/app/workspace-styles/04-shared-controls.css
 M web/src/features/usage/ManagerAccountsPanel.module.scss
 M web/src/features/usage/ManagerAccountsPanel.tsx
 M web/src/i18n/locales/en.ts
 M web/src/i18n/locales/es.ts
 M web/src/i18n/locales/pt-BR.ts
?? web/src/features/usage/ManagerAccountsPanel.test.tsx
```

## How to regenerate

```bash
make web-verify
# or
npm --prefix web run verify
```
