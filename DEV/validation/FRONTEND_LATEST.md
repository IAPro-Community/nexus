# Frontend verification report

- Generated: `2026-12-22T22:09:34Z`
- Branch: `release/v1.0.0` @ `df461df8`
- Verdict: **PASS** (10 pass / 0 fail)
- Dirty web/dist tree: **yes**

## Gates

| Gate | Hard | Status | Duration | Detail |
| --- | --- | --- | --- | --- |
| Prettier (`prettier --check`) | yes | PASS | 26058ms | Checking formatting...<br>All matched files use Prettier code style! |
| TypeScript (`tsc --noEmit`) | yes | PASS | 45602ms | ok |
| ESLint (`eslint src`) | yes | PASS | 16680ms | ok |
| Stylelint (`stylelint "src/**/*.css"`) | yes | PASS | 2403ms | ok |
| Null-safe API array access | yes | PASS | 205ms | sem .length/.map direto em campos nullable conhecidos |
| Vitest (`vitest run`) | yes | PASS | 14664ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  209 passed (209)<br>      Tests  1275 passed (1275)<br>   Start at  18:11:06<br>   Duration  14.14s (transform 34.56s, setup 0ms, import 109.60s, tests 13.35s, environment 18.70s) |
| i18n catalog parity | yes | PASS | 1275ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  1 passed (1)<br>      Tests  8 passed (8)<br>   Start at  18:11:20<br>   Duration  854ms (transform 514ms, setup 0ms, import 641ms, tests 37ms, environment 0ms) |
| Build + embed (`node scripts/build.mjs`) | yes | PASS | 3181ms | bundle.js      185.1 KB /   220.0 KB  16% headroom<br>  nex-v2.js      247.6 KB /   270.0 KB  8% headroom<br>  nex-v2.css      45.8 KB /    50.0 KB  8% headroom<br>Nexus web build complete: /projetos/nexus/web/dist<br>≈ tailwindcss v4.3.3<br><br>Done in 382ms<br><br>  dist/chunks/chunk-2J7ZOHMH.js                   380.3kb<br>  dist/chunks/chunk-5OD3EKAH.js                   297.8kb<br>  dist/chunks/FlowRunsHistorySurface-YNMHXVVR.js  261.1kb<br>  dist/chunks/chunk-JY2CCBXC.js                    |
| Embed sync (web/dist ≡ internal/.../embedded) | yes | PASS | 1ms | bundles idênticos (185139 bytes) |
| Critical UI markers in bundle | yes | PASS | 17ms | marcadores críticos presentes (7) |

## Residual risks / next operator steps

- Automated gates green.
- If UI still looks broken in the browser: restart `nexus web` so the new embedded bundle is loaded (`make build`).
- Manual smoke (not automated here): open Project Overview, Radar, one Agent terminal, and a second Project focus switch.

### Dirty paths

```
M web/scripts/e2e-fixture.mjs
 M web/scripts/e2e-manager-reports.mjs
 M web/scripts/e2e-onboarding-accounts.mjs
 M web/src/app/ManagerPanelApp.test.tsx
 M web/src/app/ManagerPanelApp.tsx
 M web/src/app/components/ProductUpdatesCenter.tsx
 M web/src/app/tour/ProductTour.tsx
 M web/src/app/tour/tourTargets.test.ts
 M web/src/features/settings/CostIntelligenceSettings.module.scss
 M web/src/features/settings/CostIntelligenceSettings.tsx
 D web/src/features/settings/externalClaudeAvailability.test.ts
 D web/src/features/settings/externalClaudeAvailability.ts
 M web/src/features/usage/ManagerAccountsMetrics.test.tsx
 M web/src/features/usage/ManagerAccountsPanel.reveal.test.tsx
 M web/src/features/usage/ManagerAccountsPanel.sync.test.tsx
 M web/src/features/usage/ManagerAccountsPanel.tsx
 M web/src/features/usage/ManagerHistoryPanel.tsx
 M web/src/features/usage/ManagerManualSubscriptions.test.tsx
 M web/src/features/usage/ManagerManualSubscriptions.tsx
 M web/src/features/usage/ManagerOverviewAttentionCard.tsx
 M web/src/features/usage/ManagerOverviewCommitmentsCard.tsx
 M web/src/features/usage/ManagerOverviewForecastCard.tsx
 M web/src/features/usage/ManagerOverviewPanel.module.scss
 M web/src/features/usage/ManagerOverviewPanel.test.tsx
 M web/src/features/usage/ManagerOverviewPanel.tsx
 M web/src/features/usage/ManagerOverviewUsageCard.tsx
 M web/src/features/usage/ManagerReportGroups.test.tsx
 M web/src/features/usage/ManagerReportGroups.tsx
 M web/src/features/usage/ManagerReportsPanel.cost.test.tsx
 M web/src/features/usage/ManagerReportsPanel.module.scss
 M web/src/features/usage/ManagerReportsPanel.tsx
 M web/src/features/usage/UsageBalancingPanel.tsx
 M web/src/features/usage/UsageSurface.tsx
 M web/src/features/usage/managerAccountsModel.test.ts
 M web/src/features/usage/managerAccountsModel.ts
 M web/src/features/usage/managerOverviewModel.ts
 M web/src/features/usage/managerReportModel.test.ts
 M web/src/features/usage/managerReportModel.ts
 M web/src/features/work/featureAnnouncements.test.ts
 M web/src/features/work/featureAnnouncements.ts
 M web/src/features/work/featureReveal.test.ts
 M web/src/features/work/featureReveal.ts
 M web/src/features/work/featureTourDefinitions.ts
 M web/src/i18n/locales/en.ts
 M web/src/i18n/locales/es.ts
 M web/src/i18n/locales/pt-BR.ts
 M web/src/nexus/api.ts
 M web/src/typeDefs/usage.ts
?? web/scripts/e2e-manager-usage.mjs
?? web/scripts/e2e-manager-workspace.mjs
?? web/src/app/tour/ProductTour.test.tsx
?? web/src/features/settings/LocalUsageSettings.test.tsx
?? web/src/features/settings/LocalUsageSettings.tsx
?? web/src/features/usage/AccountUsageHistory.tsx
?? web/src/features/usage/ManagerCollectionNotice.tsx
?? web/src/features/usage/ManagerFleetCard.tsx
?? web/src/features/usage/ManagerHistoryPanel.test.tsx
?? web/src/features/usage/ManagerOverviewTeamsCard.tsx
?? web/src/features/usage/ManagerReadinessCard.module.scss
?? web/src/features/usage/ManagerReadinessCard.tsx
?? web/src/features/usage/ManagerTokensCard.module.scss
?? web/src/features/usage/ManagerTokensCard.tsx
?? web/src/features/usage/ManagerTrendChart.module.scss
?? web/src/features/usage/ManagerTrendChart.tsx
?? web/src/features/usage/ManagerUsagePanel.module.scss
?? web/src/features/usage/ManagerUsagePanel.test.tsx
?? web/src/features/usage/ManagerUsagePanel.tsx
?? web/src/features/usage/UsageBalancingPanel.test.tsx
?? web/src/features/usage/UsageDailyHeatmap.module.scss
?? web/src/features/usage/UsageDailyHeatmap.tsx
?? web/src/features/usage/UsageTimelineChart.module.scss
?? web/src/features/usage/UsageTimelineChart.tsx
?? web/src/features/usage/managerReadRequests.test.ts
?? web/src/features/usage/managerReadRequests.ts
?? web/src/features/usage/managerUsageModel.test.ts
?? web/src/features/usage/managerUsageModel.ts
?? web/src/features/usage/useWindowKindLabel.ts
?? web/tsconfig.tsbuildinfo
```

## How to regenerate

```bash
make web-verify
# or
npm --prefix web run verify
```
