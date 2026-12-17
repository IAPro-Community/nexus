# Capacity and external usage follow-up

Reference behavior: https://github.com/durandom/token-burn (projected percentage at reset, including overshoot), https://ccusage.com/guide/json-output (focused daily token summaries). No third-party code imported.

Capacity status now carries an optional absolute reset timestamp independently of the observation expiry. The pace forecast exposes projected percent used at reset, potentially above 100, as an advisory estimate; known reset cycles must match historical samples. Legacy rows with no reset are not backfilled from a countdown. Expired observations remain unknown.

SDK main includes the externalusage.ParseCCUsageDaily decoder. Nexus's existing consented Claude scanner remains authoritative for its own local view. Integration is pending an immutable SDK version and verified go.sum; do not introduce a second scanner, automatically execute npm tools, or add daily aggregates to managed invocation totals. The Teams control plane and dashboard are not yet implemented.

The Usage account card shows the selected monitor window's reset and estimated usage at reset, without treating a forecast as measured capacity. Stale, malformed and unknown observations are hidden. This minor refinement of the existing Usage surface is not a separate feature announcement.
