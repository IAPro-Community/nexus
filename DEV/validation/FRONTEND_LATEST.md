# Frontend verification report

- Generated: `2026-12-21T22:37:33Z`
- Branch: `release/v1.0.0` @ `df5127cc`
- Verdict: **PASS** (10 pass / 0 fail)
- Dirty web/dist tree: **yes**

## Gates

| Gate | Hard | Status | Duration | Detail |
| --- | --- | --- | --- | --- |
| Prettier (`prettier --check`) | yes | PASS | 19519ms | Checking formatting...<br>All matched files use Prettier code style! |
| TypeScript (`tsc --noEmit`) | yes | PASS | 34666ms | ok |
| ESLint (`eslint src`) | yes | PASS | 16400ms | ok |
| Stylelint (`stylelint "src/**/*.css"`) | yes | PASS | 3283ms | ok |
| Null-safe API array access | yes | PASS | 224ms | sem .length/.map direto em campos nullable conhecidos |
| Vitest (`vitest run`) | yes | PASS | 15049ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  203 passed (203)<br>      Tests  1243 passed (1243)<br>   Start at  18:38:48<br>   Duration  14.45s (transform 37.19s, setup 0ms, import 114.60s, tests 11.07s, environment 18.51s) |
| i18n catalog parity | yes | PASS | 1245ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  1 passed (1)<br>      Tests  8 passed (8)<br>   Start at  18:39:03<br>   Duration  805ms (transform 490ms, setup 0ms, import 607ms, tests 33ms, environment 0ms) |
| Build + embed (`node scripts/build.mjs`) | yes | PASS | 3195ms | bundle.js      185.1 KB /   220.0 KB  16% headroom<br>  nex-v2.js      247.6 KB /   270.0 KB  8% headroom<br>  nex-v2.css      45.8 KB /    50.0 KB  8% headroom<br>Nexus web build complete: /projetos/nexus/web/dist<br>≈ tailwindcss v4.3.3<br><br>Done in 372ms<br><br>  dist/chunks/chunk-2J7ZOHMH.js                   380.3kb<br>  dist/chunks/chunk-5OD3EKAH.js                   297.8kb<br>  dist/chunks/FlowRunsHistorySurface-CVKXOABT.js  261.1kb<br>  dist/chunks/chunk-4Y4WF2PG.js                    |
| Embed sync (web/dist ≡ internal/.../embedded) | yes | PASS | 0ms | bundles idênticos (185139 bytes) |
| Critical UI markers in bundle | yes | PASS | 16ms | marcadores críticos presentes (7) |

## Residual risks / next operator steps

- Automated gates green.
- If UI still looks broken in the browser: restart `nexus web` so the new embedded bundle is loaded (`make build`).
- Manual smoke (not automated here): open Project Overview, Radar, one Agent terminal, and a second Project focus switch.

### Dirty paths

```
M web/scripts/e2e-fixture.mjs
 M web/scripts/e2e-manager-reports.mjs
 M web/src/api.test.ts
 M web/src/api.ts
 M web/src/app/ManagerPanelApp.module.scss
 M web/src/app/ManagerPanelApp.test.tsx
 M web/src/app/ManagerPanelApp.tsx
 M web/src/app/tour/tourTargets.test.ts
 M web/src/features/usage/ManagerAccountsPanel.module.scss
 M web/src/features/usage/ManagerAccountsPanel.sync.test.tsx
 M web/src/features/usage/ManagerAccountsPanel.tsx
 M web/src/features/usage/ManagerCostEvidence.test.tsx
 M web/src/features/usage/ManagerCostEvidence.tsx
 M web/src/features/usage/ManagerManualSubscriptions.tsx
 M web/src/features/usage/ManagerReportGroups.test.tsx
 M web/src/features/usage/ManagerReportGroups.tsx
 M web/src/features/usage/ManagerReportsPanel.tsx
 M web/src/features/usage/managerReportModel.test.ts
 M web/src/features/usage/managerReportModel.ts
 M web/src/features/work/featureAnnouncements.test.ts
 M web/src/features/work/featureAnnouncements.ts
 M web/src/features/work/featureReveal.test.ts
 M web/src/features/work/featureTourAnchors.test.ts
 M web/src/features/work/featureTourDefinitions.ts
 M web/src/i18n/locales/en.ts
 M web/src/i18n/locales/es.ts
 M web/src/i18n/locales/pt-BR.ts
?? web/src/features/usage/ManagerAccountsMetrics.test.tsx
?? web/src/features/usage/ManagerManualSubscriptions.test.tsx
?? web/src/features/usage/ManagerOverviewAttentionCard.tsx
?? web/src/features/usage/ManagerOverviewCommitmentsCard.tsx
?? web/src/features/usage/ManagerOverviewForecastCard.tsx
?? web/src/features/usage/ManagerOverviewPanel.module.scss
?? web/src/features/usage/ManagerOverviewPanel.test.tsx
?? web/src/features/usage/ManagerOverviewPanel.tsx
?? web/src/features/usage/ManagerOverviewUsageCard.tsx
?? web/src/features/usage/managerOverviewModel.ts
```

## How to regenerate

```bash
make web-verify
# or
npm --prefix web run verify
```
