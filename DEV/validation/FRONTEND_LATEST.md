# Frontend verification report

- Generated: `2026-12-26T06:51:50Z`
- Branch: `release/v1.0.0` @ `137054f8`
- Verdict: **PASS** (10 pass / 0 fail)
- Dirty web/dist tree: **yes**

## Gates

| Gate | Hard | Status | Duration | Detail |
| --- | --- | --- | --- | --- |
| Prettier (`prettier --check`) | yes | PASS | 24514ms | Checking formatting...<br>All matched files use Prettier code style! |
| TypeScript (`tsc --noEmit`) | yes | PASS | 42524ms | ok |
| ESLint (`eslint src`) | yes | PASS | 20580ms | ok |
| Stylelint (`stylelint "src/**/*.css"`) | yes | PASS | 3175ms | ok |
| Null-safe API array access | yes | PASS | 268ms | sem .length/.map direto em campos nullable conhecidos |
| Vitest (`vitest run`) | yes | PASS | 38179ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  277 passed (277)<br>      Tests  1734 passed (1734)<br>   Start at  02:53:22<br>   Duration  37.52s (transform 33.26s, setup 0ms, import 163.89s, tests 37.81s, environment 68.26s) |
| i18n catalog parity | yes | PASS | 1382ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  1 passed (1)<br>      Tests  8 passed (8)<br>   Start at  02:54:00<br>   Duration  920ms (transform 579ms, setup 0ms, import 710ms, tests 42ms, environment 0ms) |
| Build + embed (`node scripts/build.mjs`) | yes | PASS | 2989ms | bundle.js      185.5 KB /   220.0 KB  16% headroom<br>  nex-v2.js      248.3 KB /   270.0 KB  8% headroom<br>  nex-v2.css      46.8 KB /    50.0 KB  6% headroom<br>Nexus web build complete: /projetos/nexus/web/dist<br>≈ tailwindcss v4.3.3<br><br>Done in 351ms<br><br>  dist/chunks/chunk-BUVTLUPW.js                   380.8kb<br>  dist/chunks/chunk-V7OENINP.js                   295.0kb<br>  dist/chunks/chunk-JJ6FDA7X.js                   249.9kb<br>  dist/chunks/FlowRunsHistorySurface-22UZC2QV.js   |
| Embed sync (web/dist ≡ internal/.../embedded) | yes | PASS | 1ms | bundles idênticos (185457 bytes) |
| Critical UI markers in bundle | yes | PASS | 25ms | marcadores críticos presentes (7) |

## Residual risks / next operator steps

- Automated gates green.
- If UI still looks broken in the browser: restart `nexus web` so the new embedded bundle is loaded (`make build`).
- Manual smoke (not automated here): open Project Overview, Radar, one Agent terminal, and a second Project focus switch.

### Dirty paths

```
M web/scripts/e2e-attention-radar-focus.mjs
 M web/scripts/e2e-hardening-verify.mjs
 M web/scripts/e2e-nex-v2-guardian.mjs
 M web/scripts/e2e-workspace-snapshots.mjs
 M web/src/app/composerFlowFlag.ts
 M web/src/app/workspace-styles/04-shared-controls.css
 M web/src/design-system/primitives/index.tsx
 M web/src/features/settings/DiagnosticsSettings.tsx
 D web/src/features/settings/OptionalFeaturesPanel.module.scss
 D web/src/features/settings/OptionalFeaturesPanel.test.tsx
 D web/src/features/settings/OptionalFeaturesPanel.tsx
 M web/src/features/settings/SettingsSurface.tsx
 M web/src/features/settings/settingsSections.ts
 M web/src/features/work/featureAnnouncements.test.ts
 M web/src/features/work/featureAnnouncements.ts
 M web/src/features/work/featureReveal.test.ts
 M web/src/features/work/featureTourAnchors.test.ts
 M web/src/features/work/featureTourDefinitions.ts
 M web/src/i18n/locales/en.ts
 M web/src/i18n/locales/es.ts
 M web/src/i18n/locales/pt-BR.ts
 M web/src/nex-v2/NexAttentionTab.tsx
 M web/src/nex-v2/NexNotificationBubble.tsx
 M web/src/nex-v2/NexPresenceApp.tsx
 M web/src/nex-v2/i18n.ts
 M web/src/nex-v2/nexV2Client.ts
 M web/src/nex-v2/nexV2HudHelpers.ts
 M web/src/nex-v2/nexV2Types.ts
 M web/src/nexus/api.ts
 M web/src/notifications/attentionNotificationPolicy.test.ts
 M web/src/notifications/attentionPushCopy.test.ts
 M web/src/notifications/attentionPushCopy.ts
 M web/src/notifications/notificationPrefs.ts
?? web/src/features/settings/FeatureSwitches.test.tsx
?? web/src/features/settings/FeatureSwitches.tsx
?? web/src/nex-v2/nexV2HudFinished.test.ts
```

## How to regenerate

```bash
make web-verify
# or
npm --prefix web run verify
```
