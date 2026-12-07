# Nexus Remote Connect integration — release/v1.0.0

Status: **integration candidate, NO-GO for publication**.

The release branch is the only Nexus development line. The shared SDK candidate
is IAPro-SDK PR #34, exact SHA `427563d16ec364f7cceb6722f43683c96e8cfa86` (CI
and Chromium E2E passed). The release's ordinary go.mod remains on its existing
immutable SDK version until the SDK review and release gates pass.

This commit adds the first typed product operation, `workspace.list`, using
the existing Nexus workspace store/DTO and viewer/controller role semantics.
It does not mint a cookie, proxy arbitrary HTTP, start a tunnel or expose
a new route. Existing Remote Access UI and behavior remain unchanged; this is
internal integration work and does not merit a feature announcement yet.

The dedicated GitHub-hosted Windows workflow checks the exact SDK revision in
an isolated module file (no changes to the product dependency lock). It
exercises native Windows DPAPI, actual SQLite migrations, signed publication,
monotonic sequence after reopen, real WebSocket/TLS resume, the actual Nexus
workspace operation, unknown operation denial, and revocation persistence.
Registry delivery and initial owner-approved grant are synthetic fixtures.
It does not certify live Cloudflare, OS process restart, full UI or operations
parity. No deployment, release tag, billing change or Calango integration.

Next: verify exact candidate CI and checksum; consolidate SDK on main after
review; bind one SDK SessionGate to the ready tunnel generation and close it
on stop/exit; wire owner approval and registry outbox; integrate the shared
React UI and existing Nexus API/streaming operations, then remove the
superseded remote path only after full parity. Never silently enable a partial
replacement or declare GO based on the candidate test alone.
