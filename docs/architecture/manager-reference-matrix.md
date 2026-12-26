# Nexus Manager — open-source reference matrix

This is a feature-level comparison, not a claim of imported upstream code. Review upstream licenses and exact revisions before copying anything. Existing provider adapters and the Capacity Monitor are the primary evidence source.

| Reference | Concrete upstream behavior | Nexus implementation / gap |
| --- | --- | --- |
| [Token Burn](https://github.com/durandom/token-burn) | Provider-owned quotas, reset, burn rate and exhaustion forecast | Existing Capacity Monitor, pace forecasts, Manager reports. More provider adapters and OTLP remain gaps. |
| [Claude Tuner](https://github.com/chaehyun2/claudetuner) | Team views, per-member analysis, limit breaches, plan optimization, CSV/Excel | Declared assignee inventory, report by responsible person, observed exhausted cycles, CSV, advisory review. No exact person attribution, automated plan optimization or directory yet. |
| [ccusage](https://github.com/ccusage/ccusage) | Local daily/monthly token and estimated cost reports, JSON | Manual JSON import with per-request consent, 4 MiB cap and idempotent `(agent, day)` rows; unattributed external usage, never a quota or billing source. |
| [AI Limits Tracker](https://rauan228.github.io/AI-Limits-Tracker/) | Prior reference for multi-provider limits and history | Current inventory and reset history. Heatmaps and idle capacity pending; upstream implementation not re-audited in this slice. |
| [Token Monitor](https://github.com/Javis603/token-monitor) | Prior reference for multi-device monitoring | No mandatory collector or external sync. Adapter coverage review pending. |
| [Usage Monitor](https://github.com/edilsonvilarinho/usage-monitor) | Prior reference for aggregation and headless use | Manager-host polling; optional collector not implemented. |
| [CodexBar](https://github.com/steipete/codexbar) | Prior reference for provider quota adapters | Compare provider implementations against SDK, not imported. |
| [Tokenmeter](https://github.com/serkankorkut/tokenmeter) | Prior reference for usage/cost reporting | Declared monthly price, renewal, manual inventory, recorded price revisions, separate currency totals and subscription CSV. Invoice attribution remains pending. |
| [LiteLLM](https://github.com/BerriAI/litellm) | API gateway | Optional future integration only, not subscription quota management. |

Report: 7/30/90 day selection, current verified allocations, separate quota dimensions, observed peaks and exhaustion counts, sample coverage, CSV export. A review suggestion requires at least five completed sampled cycles and two observed exhausted cycles (at least 20%). Threshold is an advisory heuristic, not a validated optimizer. No recommendation for low usage from incomplete coverage. Retention may be shorter than requested. No external code copied.

Outstanding (atualizado 2026-12-21): provider parity beyond the current Codex/AGY/Claude probes; report-only remote role refinement; shared-history invoice attribution; and OS homologation. Resolved in this cycle: monitoring-only exclusion across all execution paths (tasks 15/16, `profilepolicy.CheckExecution` and admission), SDK pin resolution (`v0.0.0-20261221125803-a871489849f4`, PR #34 merged into `main`), and local browser validation of the Manager (synthetic verified account, disposable SQLite, Axe clean, six PT-BR/EN/ES desktop/mobile captures). Still externally blocked: T14 (real provider exhaustion/continuity proof) and T27 (visual evidence against a published SHA); local captures exist in `DEV/validation/current/revisao-geral/USAGE_MANAGER_VISUAL_20261221T1611Z/`. Source-of-truth matrix: `DEV/VERIFY.md` ("Usage Manager 29 — reconciliação final da rodada").
