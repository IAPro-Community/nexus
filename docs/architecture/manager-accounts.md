# Nexus Manager: connected-account inventory

Use one Nexus installation as the administrative manager. Register and connect accounts through the existing provider/profile flow. No mandatory collector, separate server, second login system or organization service is introduced in this slice.

The Manager tab uses existing resource listings and refresh actions; each provider remains responsible for whether its quota can actually be queried. Existing background Capacity Monitor may be enabled on the manager host; it observes registered accounts only. Provider-wide quotas cannot prove which person made individual requests, nor grant a right to share individual subscriptions. Use authorized provider credentials and supported interfaces. Personal account monitoring requires the account holder's authorization; no transfer of personal credentials or external telemetry is implemented.

Manager metadata is a declared assignee, ownership, team and optional plan label, stored separately from credentials by verified account scope. A new identity version cannot inherit the old allocation. A stale concurrent edit returns a conflict. No allocation can authenticate, dispatch, change provider-side access, or affect routing. Managers use existing controller sessions for this initial single-installation mode. This is not a dedicated least-privilege manager role: remote controller grants broader Nexus access. Do not grant it solely for viewing this inventory. Dedicated read/manager permissions, revocation of retained assignment metadata, member directory and audit history are follow-up gates.

No collector or new organization onboarding is necessary for accounts whose supported quota probe can run on the manager host. Manual/offline subscription inventory and optional remote metric enrollment are not implemented here. Unavailable or stale quota is unknown, never fabricated.

## Goals and capacity intelligence

Goals are advisory percentages per quota window, persisted through the same optimistic concurrency contract. They never impose a usage quota. Historical mean is the average observed maximum in completed reset cycles with two or more recorded samples after the current assignment began, within 30 days. It is a sampled lower bound, not measured final consumption or per-person activity. Reassigning an account resets the history boundary; changing only the goal does not. Existing assignments have no historical boundary until next saved. Forecasts use the existing Capacity Monitor and appear only for a fresh observation and the same account, profile, group, window and reset. No second collector, no usage-based productivity ranking.

## Reports and reference traceability

The Manager report is separate from live quota cards: historical sampled cycles remain available when a live observation expires. The read-only report uses current verified account identity and declared assignment boundary, collapses duplicate profile aliases at each sample bucket, keeps independent pools separate, and never exports raw prompts, credentials or account scope identifiers. CSV is user-triggered; spreadsheet formula prefixes are neutralized. A period selector requests up to 90 days, not a promise of retention. Missing history is explicitly unknown. Repeated observed exhaustion triggers advisory capacity review, not a plan change or individual performance score.

See [reference matrix](manager-reference-matrix.md) for feature-level mapping and outstanding integration work. The manager-only role permits report GET, not provider refresh or credential administration. The standalone panel refreshes the inventory cache while visible; actual provider polling remains the Capacity Monitor's responsibility.

## Declared subscription amounts

Connected accounts can store an optional monthly subscription amount (integer minor units), currency (BRL/USD/EUR/GBP), and renewal date in the existing CAS-protected manager metadata. Missing is not free; zero is explicit. An omitted subscription object preserves existing metadata for older clients; an explicit empty object clears it. These values are declared, not provider invoices or metered API costs. The report includes current verified accounts, including unassigned ones; history is attributed only when a declared allocation has a known start. Finance totals reflect filtered accounts and are separate by currency. Subscription CSV has one row per account, never per quota window. Manual disconnected subscription inventory and historical invoice/price tracking remain separate work.
