# E2E: accounts balancing, grouped navigation and onboarding

- Date: 2026-12-02
- SHA under test: `7e56e03a` (`release/v1.0.0`, as pushed to origin)
- Method: clean `git worktree` of that SHA, web and Core built from it by the
  fixture, Playwright with the system Chrome, `NEXUS_REAL_HOME` cleared.

| Suite | Result |
| --- | --- |
| `npm run test:e2e:onboarding-accounts` | PASS |
| `npm run test:e2e-hardening` | PASS |
| `npm run test:e2e:surface` | PASS |
| `npm run test:e2e:first-run-import` | PASS |
| `npm run test:e2e:capacity` | PASS |

`onboarding-accounts` covers the grouped rail (Projeto, Execução, Sistema), the
"Em uso agora" panel fed by provider-scoped runtimes (`?scope=all`), the
automatic switching toggle (PUT `/api/v1/accounts/preferences`), the visible
"Remover conta" button and the five onboarding steps.

Scope and limits:

- Host-dependent reads (providers, resources, runtimes, preferences) are mocked;
  the Core serves the app.
- Screenshots were reviewed by hand; there is no pixel baseline.
- This section predates the owner approval recorded below; formal visual homologation of the published build
  was approved by the owner on 2026-12-02 (see Owner approval).

## Owner approval

- Visual homologation: **approved** by the owner ("aprovado"), 2026-12-02.
- Approved SHA: `6acb5048`, which includes `b1314d7f`, `b1e25e9d`, `7c3b6081`,
  `d01eca58` and `6acb5048` (account grid width, drawer layering fix, accounts
  table reset times, work desktops full width, Accounts and Maestro layout).
- Re-run on that SHA before recording: `make web-verify` PASS (format, typecheck,
  lint, stylelint, null-arrays, test, i18n, build, embed-sync, ui-markers);
  `test:e2e:onboarding-accounts` PASS; `test:e2e:first-run-import` PASS.
- Not covered by this approval: the native Wails window (reviewed in a headless
  browser only), Agents and Sessions surfaces (still capped at 1400px), and the
  plain-text accounts table in narrow terminals.
