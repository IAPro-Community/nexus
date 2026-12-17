# Frontend verification report

- Generated: `2026-12-17T13:54:43Z`
- Branch: `release/v1.0.0` @ `39a4e635`
- Verdict: **PASS** (10 pass / 0 fail)
- Dirty web/dist tree: **yes**

## Gates

| Gate | Hard | Status | Duration | Detail |
| --- | --- | --- | --- | --- |
| Prettier (`prettier --check`) | yes | PASS | 70515ms | Checking formatting...<br>All matched files use Prettier code style! |
| TypeScript (`tsc --noEmit`) | yes | PASS | 97797ms | ok |
| ESLint (`eslint src`) | yes | PASS | 39284ms | ok |
| Stylelint (`stylelint "src/**/*.css"`) | yes | PASS | 7916ms | ok |
| Null-safe API array access | yes | PASS | 362ms | sem .length/.map direto em campos nullable conhecidos |
| Vitest (`vitest run`) | yes | PASS | 85914ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  187 passed (187)<br>      Tests  1147 passed (1147)<br>   Start at  09:58:20<br>   Duration  84.35s (transform 106.50s, setup 0ms, import 304.92s, tests 29.36s, environment 12.71s) |
| i18n catalog parity | yes | PASS | 4462ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  1 passed (1)<br>      Tests  8 passed (8)<br>   Start at  09:59:46<br>   Duration  3.21s (transform 2.04s, setup 0ms, import 2.53s, tests 77ms, environment 0ms) |
| Build + embed (`node scripts/build.mjs`) | yes | PASS | 12233ms | bundle.js      185.0 KB /   220.0 KB  16% headroom<br>  nex-v2.js      247.6 KB /   270.0 KB  8% headroom<br>  nex-v2.css      45.8 KB /    50.0 KB  8% headroom<br>Nexus web build complete: /projetos/nexus/web/dist<br>≈ tailwindcss v4.3.3<br><br>Done in 1s<br><br>  dist/chunks/chunk-7IKJI45Q.js                   380.3kb<br>  dist/chunks/chunk-5OD3EKAH.js                   297.8kb<br>  dist/chunks/FlowRunsHistorySurface-XHBJZ46Z.js  261.1kb<br>  dist/chunks/chunk-AGSYKSAZ.js                   189 |
| Embed sync (web/dist ≡ internal/.../embedded) | yes | PASS | 0ms | bundles idênticos (184952 bytes) |
| Critical UI markers in bundle | yes | PASS | 55ms | marcadores críticos presentes (7) |

## Residual risks / next operator steps

- Automated gates green.
- If UI still looks broken in the browser: restart `nexus web` so the new embedded bundle is loaded (`make build`).
- Manual smoke (not automated here): open Project Overview, Radar, one Agent terminal, and a second Project focus switch.

### Dirty paths

```
M web/scripts/e2e-hud.mjs
 M web/scripts/e2e-onboarding-accounts.mjs
 M web/src/app/NexusShell.tsx
 M web/src/app/NexusWorkspaceSession.tsx
 M web/src/app/WorkspaceSurfaceHost.tsx
 M web/src/app/modals/OnboardingGuide.test.tsx
 M web/src/app/modals/WelcomeModal.tsx
 M web/src/app/routes.ts
 M web/src/app/versionHonesty.test.ts
 M web/src/app/workspace-styles/02-shell-and-rail.css
 M web/src/app/workspace-styles/16-splash-and-settings.css
 M web/src/design-system/primitives/index.tsx
 M web/src/features/browser/BrowserSurface.tsx
 M web/src/features/chat/ChatSurface.module.scss
 M web/src/features/chat/ChatSurface.tsx
 M web/src/features/hud/HudCapacityCard.tsx
 M web/src/features/hud/HudSettings.tsx
 M web/src/features/hud/HudSizeControls.module.scss
 M web/src/features/hud/NexAssistantActions.tsx
 M web/src/features/hud/NexAssistantPanel.test.tsx
 M web/src/features/hud/NexAssistantPanel.tsx
 M web/src/features/hud/NexProactivityControls.test.tsx
 M web/src/features/hud/NexProactivityControls.tsx
 M web/src/features/hud/NexusHud.tsx
 M web/src/features/hud/_hudCapsule.scss
 M web/src/features/outputs/OutputsSurface.tsx
 M web/src/features/overview/ProjectOverviewSurface.tsx
 M web/src/features/projects/ProjectHub.tsx
 M web/src/features/settings/SettingsSurface.tsx
 M web/src/features/usage/ConsumptionBreakdownPanel.tsx
 M web/src/features/usage/RegisterProviderModal.tsx
 M web/src/features/usage/UsageAccountCard.module.scss
 M web/src/features/usage/UsageAccountCard.tsx
 M web/src/features/usage/UsageDiagnosticsPanel.tsx
 M web/src/features/usage/UsageSurface.tsx
 M web/src/features/work/ComposerReadOnlyHistory.tsx
 M web/src/features/work/featureAnnouncements.test.ts
 M web/src/features/work/featureAnnouncements.ts
 M web/src/features/work/featureTour.test.ts
 M web/src/features/work/featureTourAnchors.test.ts
 M web/src/features/work/featureTourDefinitions.ts
 M web/src/i18n/locales/en.ts
 M web/src/i18n/locales/es.ts
 M web/src/i18n/locales/pt-BR.ts
 M web/src/nexus/api.ts
 M web/src/nexus/terminalFitController.ts
 M web/src/workspace/WorkspaceTaskbar.tsx
 M web/src/workspace/taskbarHonesty.test.ts
?? web/src/app/routes.chat.test.ts
?? web/src/features/chat/ChatSurface.test.tsx
?? web/src/features/chat/ChatTeamProposalCard.tsx
?? web/src/features/hud/hudLocale.test.tsx
?? web/src/lib/localeDate.test.ts
?? web/src/lib/localeDate.ts
```

## How to regenerate

```bash
make web-verify
# or
npm --prefix web run verify
```
