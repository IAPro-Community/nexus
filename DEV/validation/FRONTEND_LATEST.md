# Frontend verification report

- Generated: `2026-12-29T05:54:53Z`
- Branch: `release/v1.0.0` @ `498b104d`
- Verdict: **PASS** (10 pass / 0 fail)
- Dirty web/dist tree: **yes**

## Gates

| Gate | Hard | Status | Duration | Detail |
| --- | --- | --- | --- | --- |
| Prettier (`prettier --check`) | yes | PASS | 25179ms | Checking formatting...<br>All matched files use Prettier code style! |
| TypeScript (`tsc --noEmit`) | yes | PASS | 45981ms | ok |
| ESLint (`eslint src`) | yes | PASS | 23196ms | /projetos/nexus/web/src/features/browser/BrowserSurface.tsx<br>  921:6  warning  React Hook useEffect has a missing dependency: 'session'. Either include it or remove the dependency array  react-hooks/exhaustive-deps<br><br>✖ 1 problem (0 errors, 1 warning) |
| Stylelint (`stylelint "src/**/*.css"`) | yes | PASS | 2631ms | ok |
| Null-safe API array access | yes | PASS | 252ms | sem .length/.map direto em campos nullable conhecidos |
| Vitest (`vitest run`) | yes | PASS | 67296ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  324 passed (324)<br>      Tests  2217 passed (2217)<br>   Start at  01:56:31<br>   Duration  66.66s (transform 51.85s, setup 0ms, import 277.74s, tests 78.10s, environment 130.55s) |
| i18n catalog parity | yes | PASS | 1861ms | RUN  v4.1.12 /projetos/nexus/web<br><br><br> Test Files  1 passed (1)<br>      Tests  8 passed (8)<br>   Start at  01:57:39<br>   Duration  1.29s (transform 854ms, setup 0ms, import 1.03s, tests 51ms, environment 0ms) |
| Build + embed (`node scripts/build.mjs`) | yes | PASS | 4043ms | Web build size budget:<br>  dist/         7919.9 KB /  8000.0 KB  1% headroom<br>  bundle.css     459.9 KB /   500.0 KB  8% headroom<br>  bundle.js        4.9 KB /   220.0 KB  98% headroom<br>  nex-v2.js       39.3 KB /   270.0 KB  85% headroom<br>  nex-v2.css      49.1 KB /    50.0 KB  2% headroom<br>  app startup    752.7 KB /   820.0 KB  8% headroom<br>  Nex startup    403.5 KB /   410.0 KB  2% headroom<br>Nexus web build complete: /projetos/nexus/web/dist<br>≈ tailwindcss v4.3.3<br><br>Done  |
| Embed sync (web/dist ≡ internal/.../embedded) | yes | PASS | 1ms | bundles idênticos (4890 bytes) |
| Critical UI markers in bundle | yes | PASS | 50ms | marcadores críticos presentes (7) |

## Residual risks / next operator steps

- Automated gates green.
- If UI still looks broken in the browser: restart `nexus web` so the new embedded bundle is loaded (`make build`).
- Manual smoke (not automated here): open Project Overview, Radar, one Agent terminal, and a second Project focus switch.

### Dirty paths

```
M web/package.json
 M web/scripts/e2e-nex-research.mjs
 M web/src/app/NexusShell.tsx
 M web/src/app/NexusUnauthorized.module.scss
 M web/src/app/NexusUnreachable.tsx
 M web/src/app/NexusWorkspaceSession.tsx
 M web/src/app/WorkspaceSurfaceHost.tsx
 M web/src/app/surfaces.test.ts
 M web/src/app/surfaces.ts
 M web/src/app/tour/tourTargets.test.ts
 M web/src/components/TerminalPane.tsx
 M web/src/features/browser/BrowserSurface.module.scss
 M web/src/features/browser/BrowserSurface.test.ts
 M web/src/features/browser/BrowserSurface.tsx
 M web/src/features/sessions/SessionLog.tsx
 M web/src/features/settings/GeneralSettings.tsx
 M web/src/features/settings/remote/RemoteConnectAccess.tsx
 M web/src/features/settings/remote/RemoteTunnelAccess.tsx
 M web/src/features/shell/ProjectShellSurface.tsx
 M web/src/features/work/featureAnnouncements.test.ts
 M web/src/features/work/featureAnnouncements.ts
 M web/src/features/work/featureTourAnchors.test.ts
 M web/src/features/work/featureTourDefinitions.ts
 M web/src/i18n/locales/en.ts
 M web/src/i18n/locales/es.ts
 M web/src/i18n/locales/pt-BR.ts
 M web/src/nex-v2/NexResearchPicker.test.tsx
 M web/src/nex-v2/NexResearchPicker.tsx
 M web/src/nex-v2/nexSourceMessages.ts
 M web/src/nexus/api.ts
 M web/src/typeDefs/workspace.ts
 M web/src/workspace/WorkspaceRenderer.tsx
 M web/src/workspace/WorkspaceTaskbar.tsx
 M web/src/workspace/terminals/TerminalWindows.tsx
 M web/src/workspace/terminals/TerminalsToolbar.tsx
?? web/scripts/e2e-remote-recovery.mjs
?? web/scripts/e2e-workspace-auto-restore.mjs
?? web/src/app/NexusUnreachable.test.tsx
?? web/src/app/remoteRecovery.test.ts
?? web/src/app/remoteRecovery.ts
?? web/src/features/sessions/SessionLog.test.tsx
?? web/src/features/settings/remote/RemoteRecoveryCard.module.scss
?? web/src/features/settings/remote/RemoteRecoveryCard.test.tsx
?? web/src/features/settings/remote/RemoteRecoveryCard.tsx
?? web/src/features/shell/ShellStartupCommandModal.module.scss
?? web/src/features/shell/ShellStartupCommandModal.tsx
?? web/src/workspace/useWorkspaceAutoRestore.test.tsx
?? web/src/workspace/useWorkspaceAutoRestore.ts
?? web/src/workspace/workspaceRestorePrefs.ts
```

## How to regenerate

```bash
make web-verify
# or
npm --prefix web run verify
```
