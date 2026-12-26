# Nexus Teams — capacity foundation (candidate)

Base: release/v1.0.0. SDK owns provider contracts and privacy-minimized projection; Nexus owns organization, enrollment, allocation, authorization, persistence, dashboard and transport. Existing Capacity Monitor (including pace samples, adaptive scheduling and alert delivery) remains the sole observation source. Remote Connect is not automatically a team telemetry permission.

## Delivery order

1. Keep local observations truthful across expiry/reset; do not infer refill. Current slice changes only internal monitor and status freshness, not user consent or transmission.
2. Review/merge SDK team telemetry contract, pin reviewed immutable SDK version and checksums, then adapt verified usage snapshots at existing probe boundary. No second probe loop or local SDK replace in release.
3. Create organization/membership/device/assignment inventory and explicit personal opt-in. Server-issued assignment UUID mapped to local verified account scope; do not infer identity from email or profile alias. Revocation terminates future telemetry; historical access/retention is separately governed.
4. Add self-hosted authenticated ingestion, tenant-bound device credentials scoped to report-only, idempotency, stale/reordered samples, retention and audit. Use TLS; no prompts, source code, raw identities, credentials or private paths. Device auth must not grant Remote Connect or dispatch capabilities.
5. Build Teams dashboard in existing design system: accounts, assignment, source/freshness, reset timestamps, unknown/offline, costs by subscription and API separately, alert preferences. Keep personal mode unchanged; do not average unlike quota pools or treat individual provider-wide usage as work-only.
6. Apply advisory policies to managed Nexus operations only, with explicit approval and existing execution gates. No provider-wide blocking, credential redistribution or quota bypass. Do not modify Maestro or Calango in this work.

## Reuse evaluation

Token Monitor (multi-device sync), Usage Monitor (headless collector/server), Claude Tuner (organization UX), CodexBar (provider adapters), token-burn (OTel/pace). Reference only in this slice. Verify upstream licensing and data paths; no code copied. Reuse SDK provider adapters, existing local store/forecast and enrollment where its scopes permit. Prefer official quota interfaces. No external service is required.

## GO gates

SDK tests and review, Nexus monitor/store/API regression, identity drift, reset boundary, stale/offline, no data leakage, cross-tenant denial, enrollment/revocation, replay and retention, Linux/Windows/macOS, UI i18n/accessibility and local pilot. Unexecuted gates remain NO_GO. No telemetry is activated by this commit.
