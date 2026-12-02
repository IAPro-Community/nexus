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
- This is not owner approval. Formal visual homologation of the published build
  remains with the owner.
