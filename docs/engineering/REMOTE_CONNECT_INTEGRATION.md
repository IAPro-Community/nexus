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

## Host lifecycle integration

The release now owns an explicit `RemoteConnectHost` composition port through CoreConfig and ServerOptions. The existing tunnel generation starts the SDK host and closes its admission synchronously on stop/exit/shutdown, preserving serialized withdrawal and preventing a second presence publisher. The canonical stream is only registered when an SDK host is supplied and only forwarded for the current public tunnel host. Existing product startup does not supply the candidate until the reviewed SDK is pinned; no new public route on ordinary installs. Internal wiring, no feature announcement. Prior candidate Windows job 47854453777 passed native DPAPI, SQLite and authenticated workspace operation. Full Windows homologation 47854453560 separately failed first-run web tests and documentation capture; general CI 47854453546 passed.

The dedicated candidate workflow now resolves SDK `747c0be289e7aaec77c0daf7d32809b892623062` (host lifecycle composition, including latest Maestro contracts). Its Windows test drives actual `HostRuntime` through `Server.AttachExternalTunnel`, the Nexus stream handler, real DPAPI/SQLite, and validates channel closure on tunnel exit. The loopback edge and Registry are fixtures; the official production dependency remains unchanged pending SDK independent review. New evidence must be taken from this SHA, not from the earlier green workflow.

## Local owner consent

Candidate SDK `aafac6484bb28bc8745a0430e54b2f7ec582d6bf` supplies a common OwnerApprovalQueue and OwnerHandler. Nexus mounts the owner API only with its SDK host, under existing origin, local session and CSRF enforcement. The Windows integration now starts with no pre-enrolled grant, requests a QR fragment via the local owner API, performs real TLS pairing, compares the peer and local codes, approves via the authenticated owner route, lists the durable redacted device, and revokes via the same route. Registry delivery and edge remain synthetic. Ordinary product dependency and startup remain unchanged until SDK review; no production exposure or new UI yet.

## React owner candidate

SDK candidate `e38612070f4c70c8d86e7b440e24bcc38ba1fd38` exports the common owner panel and local API client. Nexus RemoteAccessTab accepts the composed owner surface in place of the old QR/device list, retains tunnel start/stop controls and push configuration, and uses PT/EN/ES strings. The candidate adapter uses the existing authenticated request transport, without automatically retrying owner mutations. The consumer job packs the exact SDK source, installs the package into an isolated checkout and tests the real Settings component. Ordinary startup and the production package lock are unchanged until immutable SDK publication and review. No production activation or second frontend implementation is claimed.
