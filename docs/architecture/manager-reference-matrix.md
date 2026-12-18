# Nexus Manager — open-source reference matrix

This is a feature-level comparison, not a claim of imported upstream code. Review upstream licenses and exact revisions before copying anything. Existing provider adapters and the Capacity Monitor are the primary evidence source.

| Reference | Concrete upstream behavior | Nexus implementation / gap |
| --- | --- | --- |
| [Token Burn](https://github.com/durandom/token-burn) | Provider-owned quotas, reset, burn rate and exhaustion forecast | Existing Capacity Monitor, pace forecasts, Manager reports. More provider adapters and OTLP remain gaps. |
| [Claude Tuner](https://github.com/chaehyun2/claudetuner) | Team views, per-member analysis, limit breaches, plan optimization, CSV/Excel | Declared assignee inventory, report by responsible person, observed exhausted cycles, CSV, advisory review. No exact person attribution, automated plan optimization or directory yet. |
| [ccusage](https://github.com/ccusage/ccusage) | Local daily/monthly token and estimated cost reports, JSON | SDK parser exists; Nexus import blocked by incompatible SDK pin. Not a quota source. |
| [AI Limits Tracker](https://rauan228.github.io/AI-Limits-Tracker/) | Prior reference for multi-provider limits and history | Current inventory and reset history. Heatmaps and idle capacity pending; upstream implementation not re-audited in this slice. |
| [Token Monitor](https://github.com/Javis603/token-monitor) | Prior reference for multi-device monitoring | No mandatory collector or external sync. Adapter coverage review pending. |
| [Usage Monitor](https://github.com/edilsonvilarinho/usage-monitor) | Prior reference for aggregation and headless use | Manager-host polling; optional collector not implemented. |
| [CodexBar](https://github.com/steipete/codexbar) | Prior reference for provider quota adapters | Compare provider implementations against SDK, not imported. |
| [Tokenmeter](https://github.com/serkankorkut/tokenmeter) | Prior reference for usage/cost reporting | Declared monthly price, renewal, separate currency totals and subscription CSV for connected accounts; manual inventory and historical cost attribution pending. |
| [LiteLLM](https://github.com/BerriAI/litellm) | API gateway | Optional future integration only, not subscription quota management. |

Report: 7/30/90 day selection, current verified allocations, separate quota dimensions, observed peaks and exhaustion counts, sample coverage, CSV export. A review suggestion requires at least five completed sampled cycles and two observed exhausted cycles (at least 20%). Threshold is an advisory heuristic, not a validated optimizer. No recommendation for low usage from incomplete coverage. Retention may be shorter than requested. No external code copied.

Outstanding: manual subscription inventory and historical costs, monitoring-only profile exclusion across all execution paths, allocation history, provider parity, report-only remote role refinement, full browser and OS homologation, SDK pin resolution.
