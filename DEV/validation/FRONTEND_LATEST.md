# Frontend verification report

- Generated: `2026-12-26T04:53:08Z`
- Branch: `release/v1.0.0` @ `07fbc74f`
- Verdict: **PASS** (10 pass / 0 fail)
- Dirty web/dist tree: **yes**

## Gates

| Gate | Hard | Status | Duration | Detail |
| --- | --- | --- | --- | --- |
| Prettier (`prettier --check`) | yes | PASS | 22448ms | Checking formatting...<br>All matched files use Prettier code style! |
| TypeScript (`tsc --noEmit`) | yes | PASS | 40038ms | ok |
| ESLint (`eslint src`) | yes | PASS | 21911ms | ok |
| Stylelint (`stylelint "src/**/*.css"`) | yes | PASS | 5484ms | ok |
| Null-safe API array access | yes | PASS | 289ms | sem .length/.map direto em campos nullable conhecidos |
| Vitest (`vitest run`) | yes | PASS | 58438ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  276 passed (276)<br>      Tests  1718 passed (1718)<br>   Start at  00:54:39<br>   Duration  57.16s (transform 149.84s, setup 0ms, import 486.24s, tests 68.45s, environment 117.83s) |
| i18n catalog parity | yes | PASS | 3593ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  1 passed (1)<br>      Tests  8 passed (8)<br>   Start at  00:55:38<br>   Duration  2.41s (transform 1.49s, setup 0ms, import 1.75s, tests 55ms, environment 0ms) |
| Build + embed (`node scripts/build.mjs`) | yes | PASS | 8302ms | bundle.js      185.5 KB /   220.0 KB  16% headroom<br>  nex-v2.js      247.6 KB /   270.0 KB  8% headroom<br>  nex-v2.css      46.8 KB /    50.0 KB  6% headroom<br>Nexus web build complete: /projetos/nexus/web/dist<br>≈ tailwindcss v4.3.3<br><br>Done in 850ms<br><br>  dist/chunks/chunk-DUK2LE4H.js                   380.8kb<br>  dist/chunks/chunk-V7OENINP.js                   295.0kb<br>  dist/chunks/chunk-2DAAQKYI.js                   247.8kb<br>  dist/chunks/FlowRunsHistorySurface-Y6YTI2EH.js   |
| Embed sync (web/dist ≡ internal/.../embedded) | yes | PASS | 0ms | bundles idênticos (185457 bytes) |
| Critical UI markers in bundle | yes | PASS | 24ms | marcadores críticos presentes (7) |

## Residual risks / next operator steps

- Automated gates green.
- If UI still looks broken in the browser: restart `nexus web` so the new embedded bundle is loaded (`make build`).
- Manual smoke (not automated here): open Project Overview, Radar, one Agent terminal, and a second Project focus switch.

### Dirty paths

```
M web/package.json
 M web/public/manifest.webmanifest
 M web/public/nex/rig-v1/nex-rig-player.mjs
 M web/public/sw.js
 M web/scripts/build.mjs
 M web/scripts/e2e-agent-groups-live-session.mjs
 M web/scripts/e2e-agent-terminal-follow.mjs
 M web/scripts/e2e-companion-lab.mjs
 M web/scripts/e2e-fixture.mjs
 M web/scripts/e2e-hardening-verify.mjs
 M web/scripts/e2e-mobile-flow.mjs
 M web/scripts/e2e-project-intelligence-composer.mjs
 M web/scripts/e2e-smart-layouts.mjs
 M web/scripts/e2e-workspace-snapshots.mjs
 M web/scripts/export-nex-art.test.mjs
 M web/scripts/service-worker-build-id.mjs
 M web/scripts/service-worker-build-id.node-test.mjs
 M web/src/api.test.ts
 M web/src/api.ts
 M web/src/app/AccessCodeGate.tsx
 M web/src/app/NexusWorkspaceSession.tsx
 M web/src/app/WorkspaceSurfaceHost.tsx
 M web/src/app/surfaces.test.ts
 M web/src/app/surfaces.ts
 M web/src/app/tour/tourTargets.test.ts
 M web/src/app/useNexusData.test.tsx
 M web/src/app/workspace-styles/06-responsive-core.css
 M web/src/app/workspace-styles/11-notifications-and-composer.css
 M web/src/app/workspace-styles/14-desktop-windows.css
 M web/src/app/workspace-styles/16-splash-and-settings.css
 M web/src/app/workspace-styles/17-appearance-presets.css
 M web/src/components/AttentionReply.tsx
 M web/src/components/TerminalPane.module.scss
 M web/src/components/TerminalPane.tsx
 M web/src/design-system/primitives/index.tsx
 M web/src/features/agents/PhoneDiffAsk.tsx
 M web/src/features/agents/PhoneDiffCommit.tsx
 M web/src/features/agents/PhoneDiffReview.tsx
 M web/src/features/agents/ProjectDiffDialog.tsx
 M web/src/features/chat/ChatTeamProposalCard.tsx
 M web/src/features/mobile/AgentInbox.tsx
 M web/src/features/mobile/AgentInboxRow.tsx
 M web/src/features/mobile/PhoneTerminal.module.scss
 M web/src/features/mobile/PhoneTerminalScreen.tsx
 M web/src/features/mobile/PhoneTerminalSwitcher.tsx
 M web/src/features/mobile/PhoneTerminals.tsx
 M web/src/features/mobile/TerminalComposer.tsx
 M web/src/features/mobile/TerminalKeyRow.tsx
 M web/src/features/mobile/phoneTerminalConnection.test.ts
 M web/src/features/mobile/phoneTerminalConnection.ts
 M web/src/features/mobile/phoneTerminalViewport.test.ts
 M web/src/features/mobile/phoneTerminalViewport.ts
 M web/src/features/mobile/terminalDraft.ts
 M web/src/features/mobile/terminalKeys.test.ts
 M web/src/features/mobile/terminalKeys.ts
 M web/src/features/mobile/terminalSuggestions.test.ts
 M web/src/features/mobile/terminalSuggestions.ts
 M web/src/features/mobile/usePhoneTerminal.ts
 M web/src/features/projects/ProjectSwitcher.tsx
 M web/src/features/work/ComposerDestinations.tsx
 M web/src/features/work/FlowStepEditor.tsx
 M web/src/features/work/featureAnnouncements.test.ts
 M web/src/features/work/featureAnnouncements.ts
 M web/src/features/work/featureReveal.test.ts
 M web/src/features/work/featureReveal.ts
 M web/src/features/work/featureTour.test.ts
 M web/src/features/work/featureTourAnchors.test.ts
 M web/src/features/work/featureTourDefinitions.ts
 M web/src/i18n/locales/en.ts
 M web/src/i18n/locales/es.ts
 M web/src/i18n/locales/pt-BR.ts
 M web/src/nexus/AgentTerminal.module.scss
 M web/src/nexus/AgentTerminal.tsx
 M web/src/nexus/agentTerminalModel.test.ts
 M web/src/nexus/agentTerminalModel.ts
 M web/src/nexus/api.ts
 M web/src/notifications/InAppNotificationCenter.tsx
 M web/src/services/WorkspaceLayoutService.test.ts
 M web/src/services/WorkspaceLayoutService.ts
 M web/src/shared/usePushNotifications.ts
 M web/src/styles/_tokens.scss
 M web/src/typeDefs/missions.ts
 M web/src/typeDefs/workspace.ts
 M web/src/workspace/ArrangeLayoutMenu.tsx
 M web/src/workspace/PtyTabs.module.scss
 M web/src/workspace/TerminalSplit.module.scss
 M web/src/workspace/WindowChromeMenu.tsx
 M web/src/workspace/WorkspaceRenderer.tsx
 M web/src/workspace/arrangePresets.test.ts
 M web/src/workspace/arrangePresets.ts
 M web/src/workspace/presentation.test.ts
 M web/src/workspace/presentation.ts
 M web/src/workspace/surfaceAttention.test.ts
 M web/src/workspace/surfaceAttention.ts
?? web/public/nexus-icon-maskable-512.png
?? web/scripts/e2e-pwa-lifecycle.mjs
?? web/scripts/service-worker-push.node-test.mjs
?? web/scripts/verify-nex-release-readiness.node-test.mjs
?? web/src/app/NexusUnreachable.tsx
?? web/src/components/TerminalPane.recovery.test.tsx
?? web/src/components/terminalPaneLease.test.ts
?? web/src/components/terminalPaneLease.ts
?? web/src/features/agents/PhoneDiffAsk.test.tsx
?? web/src/features/agents/PhoneDiffReview.test.tsx
?? web/src/features/agents/diffAskDrafts.ts
?? web/src/features/mobile/InstallAppInvite.test.tsx
?? web/src/features/mobile/InstallAppInvite.tsx
?? web/src/features/mobile/PhoneTerminalScreen.test.tsx
?? web/src/features/mobile/PhoneTerminals.test.tsx
?? web/src/features/mobile/TerminalCommandSheet.module.scss
?? web/src/features/mobile/TerminalCommandSheet.test.tsx
?? web/src/features/mobile/TerminalCommandSheet.tsx
?? web/src/features/mobile/TerminalKeyRow.test.tsx
?? web/src/features/mobile/TerminalReadCopySheet.module.scss
?? web/src/features/mobile/TerminalReadCopySheet.test.tsx
?? web/src/features/mobile/TerminalReadCopySheet.tsx
?? web/src/features/mobile/terminalDraft.test.tsx
?? web/src/features/mobile/terminalProfiles.test.ts
?? web/src/features/mobile/terminalProfiles.ts
?? web/src/features/mobile/usePhoneTerminalMission.ts
?? web/src/features/mobile/usePwaInstall.ts
?? web/src/features/projects/ProjectSwitcher.test.tsx
?? web/src/features/work/ComposerDestinations.test.tsx
?? web/src/features/work/FlowStepEditor.test.tsx
?? web/src/shared/localStorageNamespace.ts
?? web/src/shared/usePushNotifications.test.tsx
?? web/src/workspace/terminals/
```

## How to regenerate

```bash
make web-verify
# or
npm --prefix web run verify
```
