# Nexus Remote Connect integration — release/v1.0.0

Status: **integration candidate, NO-GO for publication**.

The release branch is the only Nexus development line. The shared SDK candidate
is IAPro-SDK PR #34, exact head `e38612070f4c70c8d86e7b440e24bcc38ba1fd38`;
it contains the latest PR #35 UI head `f9e16da9e1df23ab7d13fd14da582674e53eb393`
as an ancestor. The candidate's exact-head CI run `47872150409` and Registry/
WASM/Chromium/native run `47872150534` both pass. The earlier integrated
checkpoint `427563d16ec364f7cceb6722f43683c96e8cfa86` is historical. The
release's ordinary go.mod remains on its existing immutable SDK version until
the SDK review and release gates pass.

The Nexus candidate harness registers one typed product operation,
`workspace.list`, using the existing workspace store/DTO and viewer/controller
role semantics. It is registered only in `internal/control/web/testdata` and
the isolated candidate workflow; normal Nexus startup registers no typed peer
operation. The harness does not mint a cookie, proxy arbitrary HTTP, start a
tunnel or expose a new route. Production Remote Access UI and behavior remain
unchanged; this is internal integration work and does not merit a feature
announcement yet.

The historical GitHub-hosted Windows consumer workflow used an isolated module
file (no product dependency-lock change) and exercised DPAPI, SQLite, signed
publication, sequence persistence, WebSocket/TLS resume, `workspace.list`,
unknown-operation denial and revocation persistence. Registry delivery and
initial owner-approved grant were fixtures; this was not full OS-process
restart, live Cloudflare, full UI or operation parity. New current SDK CI adds
a real Chromium run against a synthetic registry and native test host; that is
strong SDK evidence, not proof of the Nexus distributed product path.

Next: obtain independent SDK review and approval; publish immutable Go and
React artifacts; consume those artifacts from the Nexus release; compose the
runtime into ordinary startup; finish the vault and authorized operation
adapters; prove live Registry and distributed restart/revocation; complete the
full parity and cleanup audit. Do not silently enable a partial replacement
or declare GO from candidate tests.

## Host lifecycle integration

The release now owns an explicit `RemoteConnectHost` composition port through CoreConfig and ServerOptions. The existing tunnel generation starts the SDK host and closes its admission synchronously on stop/exit/shutdown, preserving serialized withdrawal and preventing a second presence publisher. The canonical stream is only registered when an SDK host is supplied and only forwarded for the current public tunnel host. Existing product startup does not supply the candidate until the reviewed SDK is pinned; no new public route on ordinary installs. Internal wiring, no feature announcement. Prior candidate Windows job 47854453777 passed native DPAPI, SQLite and authenticated workspace operation. Full Windows homologation 47854453560 separately failed first-run web tests and documentation capture; general CI 47854453546 passed.

The dedicated candidate workflow now resolves SDK `747c0be289e7aaec77c0daf7d32809b892623062` (host lifecycle composition, including latest Maestro contracts). Its Windows test drives actual `HostRuntime` through `Server.AttachExternalTunnel`, the Nexus stream handler, real DPAPI/SQLite, and validates channel closure on tunnel exit. The loopback edge and Registry are fixtures; the official production dependency remains unchanged pending SDK independent review. New evidence must be taken from this SHA, not from the earlier green workflow.

## Local owner consent

Candidate SDK `aafac6484bb28bc8745a0430e54b2f7ec582d6bf` supplies a common OwnerApprovalQueue and OwnerHandler. Nexus mounts the owner API only with its SDK host, under existing origin, local session and CSRF enforcement. The Windows integration now starts with no pre-enrolled grant, requests a QR fragment via the local owner API, performs real TLS pairing, compares the peer and local codes, approves via the authenticated owner route, lists the durable redacted device, and revokes via the same route. Registry delivery and edge remain synthetic. Ordinary product dependency and startup remain unchanged until SDK review; no production exposure or new UI yet.

## React owner candidate

SDK candidate `e38612070f4c70c8d86e7b440e24bcc38ba1fd38` exports the common owner panel and local API client. Nexus RemoteAccessTab accepts the composed owner surface in place of the old QR/device list, retains tunnel start/stop controls and push configuration, and uses PT/EN/ES strings. The candidate adapter uses the existing authenticated request transport, without automatically retrying owner mutations. The consumer job packs the exact SDK source, installs the package into an isolated checkout and tests the real Settings component. Ordinary startup and the production package lock are unchanged until immutable SDK publication and review. No production activation or second frontend implementation is claimed.

## Revalidation — 2026-12-07 19:08 UTC

Current refs: Nexus `release/v1.0.0` at
`ebc0b1a8b83c50a642313dd8c229c38f3281a53b` (in sync with origin); SDK PR #34
candidate `e38612070f4c70c8d86e7b440e24bcc38ba1fd38`; Nexus still pins immutable
Go pseudo-version `v0.0.0-20261207105726-3c28c062b97e`. The candidate SDK is not
in `main` and has no independent approval. Its React package still declares
`private: true`, so no immutable React artifact exists to consume.

| Gate | State | Evidence / remaining work |
|---|---|---|
| SDK source checks | VERIFIED for candidate only | PR #34 exact-head CI runs 47872150409 and 47872150534 succeeded; local `go test ./... -count=1` passed in the candidate checkout. This is not merge/release approval. |
| Independent SDK review | BLOCKED | PR #34 remains open without an independent APPROVED review; PR #35 remains open; PR #37 is still open against issue #36's full ownership/parity audit. SDK PR #41 remains open as a draft provider follow-up. Nexus issue #235 remains open. |
| Nexus runtime composition | PENDING | `CoreConfig` and `ServerOptions` expose injection ports, but normal CLI/Web/Desktop startup does not construct or pass the SDK `HostRuntime`. The default path creates only the enrollment presence publisher. The pinned SDK module lacks the candidate HostRuntime API. |
| React production integration | PENDING | `SettingsSurface` renders `RemoteAccessTab` without its optional persistent-owner panel; the shared panel is exercised only from `web/testdata`. No `@iapro/sdk-react` dependency or immutable package exists in the production lock. |
| Operations parity | BLOCKED | Only `workspace.list` is present as a typed product operation. Composer, Agents, development sessions, history, executions, terminal/events, attention/approvals, quotas, Capacity Monitor and Maestro have no demonstrated remote adapters or parity matrix. |
| Stable registry origin | BLOCKED | `https://connect.nexus.iapro.club/` and `/health` returned HTTP 503 `Remote Connect - Setup pending` on 2026-12-07. TLS is valid and Cloudflare DNS resolves through a proxied AAAA record. That body is not emitted by SDK candidate `services/remote-registry/src/index.mjs` (whose root is JSON 404 and exception path is JSON 503), so the deployed Worker/source provenance must be reconciled before launcher/WASM assets or a production registry are claimed. |
| Stable transport / rotation | BLOCKED | `nexus tunnel` can start a configured Named Tunnel, but current presence startup still calls `ValidateQuickTunnelURL`; named hostnames therefore cannot publish presence through this path. Quick Tunnel URLs change and are not production-stable. |
| Persistent OS vaults | IN_PROGRESS / NO-GO | Windows DPAPI remains; a local Linux/macOS Keychain/Secret Service adapter now exists and passed unit tests plus an opt-in Linux GNOME Keyring round trip, but its current library `Set` is upsert (violates SDK create-only), native calls are not consistently cancellable, macOS has not been exercised, and no distributed restart test exists. |
| End-to-end product homologation | NOT RUN | No live Registry pairing, distributed Nexus process restart, real host identity persistence, browser operation, active revocation or supported-OS product run is evidenced. |
| Calango isolation | VERIFIED (read-only audit) | No Calango code, configuration or resource was changed. Cloudflare D1 and rate-limit bindings remain separate by Worker. |

## Nexus × SDK operation parity ledger (source inventory)

The current tunnel Web surface and the SDK peer protocol are separate
consumers. When an owner starts the legacy tunnel and issues its local web
invitation, the existing authenticated Nexus HTTP application remains reachable
over that tunnel. That is `LEGACY` remote access; it does not mean that the SDK
has corresponding typed peer operations. The only `workspace.list` registration
is in the candidate Nexus test fixture at
`internal/control/web/testdata/remoteconnect_candidate_windows_test.go`; ordinary
startup registers no typed peer operations. The table records the product
surface and the minimum future operation contract; it is not a claim that the
legacy tunnel has been removed or that these adapters exist.

| Product capability; current route symbols/files | Canonical Nexus service / data owner | Legacy tunnel consumer | Typed SDK peer operation now | Intended type / minimum scope | Adapter and authorization rule | Required parity evidence |
|---|---|---|---|---|---|---|
| Workspaces/projects; `routes.go` `handleWorkspaces`, `handlers_projects.go` (`handleProjectsList`, summaries) | `internal/control/workspace` + Nexus Store | LEGACY | Test fixture only (`workspace.list`) | query / `viewer` | Candidate fixture binds a handler to the Nexus workspace list function; ordinary startup has no registration. SDK gate checks entitlement, admitted device grant and non-revoked session; DTO-only result | Candidate peer test checks one seeded ID/name and denial of an unregistered mutation. Authenticated local HTTP-vs-peer DTO comparison and empty/null-safe and viewer/controller contract fixtures remain pending. |
| Composer; `handlers_workspace_chat.go`, `composer_application.go`, `/composer-sessions/`, `/clarifications/`, `/prompt-artifacts/` | `internal/nexus/composer*`, Store composer conversations and existing Composer executor | LEGACY | MISSING_SDK | query, mutation, streaming / read=`viewer`; run/cancel=`controller` only after explicit policy | Reuse Composer application/execution services; no HTTP forwarding; no implicit prompt execution; bounded input and idempotency key; preserve Maestro context/skills | Compare same persisted conversation/run state; prove cancel/revoke terminates active work, no double submit and no extra provider invocation. |
| Agents and agent groups; `handlers_agents.go`, `handlers_agent_groups.go`, `handlers_agent_projections.go`, `/agents/`, `/agent-projections/` | Nexus agent projection service, `RuntimeApplicationService`, RuntimeRegistry | LEGACY | MISSING_SDK | query/events / `viewer`; start/respond/control=`controller` if explicitly allowed | Typed adapters over application services; never accept executable command, provider credential or filesystem path from the peer; owner policy for destructive actions | Projection parity; negative scope tests; operation count/idempotency and revoke-during-call; Maestro/skills context preserved. |
| Development sessions and runtimes; `/runtimes`, `/runtimes/`, `handlers_nexus.go`, `internal/control/host` | RuntimeRegistry, host lifecycle and Nexus runtime application service | LEGACY | MISSING_SDK | query/events / `viewer`; attach/stop=`controller` under explicit consent | Reuse runtime/session services, bind every request to the same admitted device/session; cancellation and active revoke close stream; no raw host API | Same runtime IDs/states as local API; cross-device isolation, reconnect does not relaunch, immediate revoke. |
| Conversation/history; `handlers_conversation.go`, Composer session routes | Conversation/Composer stores and existing provider-history integration | LEGACY | MISSING_SDK | query / `viewer` | Read-only projection from canonical stores; bound page size and redact secrets/provider auth data | Compare pages/cursors and access boundaries against local authenticated API; no private credential exposure. |
| Executions/Missions; `/runs`, `/runs/`, `mission_service.go`, `handlers_maestro_runs.go` | Nexus Mission service, runner and durable run store; Maestro remains methodology/skill authority | LEGACY | MISSING_SDK | query/events=`viewer`; create/cancel/respond=`controller` only when enabled and consented | Call existing Mission/runner service; carry cancellation, resource budget and idempotency; preserve Maestro-managed context, skill selection and assisted execution | State/result parity, exactly-once admission, stop on revoke, budget/backpressure tests, Maestro contract tests. |
| Terminals and permitted development commands; `handlers_git.go`, `handlers_git_worktrees.go`, `handlers_fs.go`, `handlers_nexus.go` desktop commands | Existing Git/worktree/file/runtime application services | LEGACY | MISSING_SDK | narrowly typed read or mutation / no generic `shell`, raw PTY, arbitrary path or command scope | Define per-operation allowlist; service authorization and workspace-root validation; `controller` only for explicit safe actions; no desktop-control API | Root escape/command injection negative tests, operation-specific diff and approval, cancel/revoke, resource limits. |
| Events and live status; `handleEvents`, `/nex/events`, runtime event stream handlers | Nexus event recorder, Store events, existing event buses | LEGACY | MISSING_SDK | event/stream / `viewer` | Product-owned subscriptions with bounded queues, backpressure and sequence/cursor; redact before delivery | Ordering/replay/cursor tests, bounded slow-reader behavior, stream closure on revoke and host shutdown. |
| Attention and approvals; `handleAttentionCenter`, runner attention center, local approval handlers | Nexus attention/approval services and runtime gates | LEGACY | MISSING_SDK | query=`viewer`; answer/approve=`controller` or local-owner-only by policy | Distinguish notification from privileged local approval; sensitive approval remains on host unless a separately reviewed capability permits remote approval | Local-vs-remote permission matrix; replay, expiry, wrong-scope, duplicate decision and revoke tests. |
| Notifications/push; `/push/state`, `/push/subscribe`, `/push/unsubscribe`, `/push/test`, Mission notifications | Push subscription store and Nexus notification delivery services | LEGACY | MISSING_SDK | read=`viewer`; subscription mutation requires explicit product consent; test-send is local-only | Do not expose subscription secret or dispatch implicit test notifications; use existing service | Subscription ownership, consent, replay and device revocation tests; verify no push side effect on read. |
| Quota and Capacity Monitor; `/capacity/*`, `/cost/*`, `handlers_capacity.go`, `capacitymonitor` | `QuotaMonitorService`, Capacity Monitor, cost observation store | LEGACY | MISSING_SDK | query/history=`viewer`; preferences/ack/snooze=`controller` if supported | Read canonical projections; no provider refresh or spend-triggering operation unless separately consented and budgeted | Snapshot parity, freshness, scope denial, rate limits, no-provider-call-on-read and null-array tolerance. |
| Context management and project intelligence; `/intelligence`, `/intelligence/memories*`, project intelligence | Nexus project-intelligence/context snapshot, memory and Store services | LEGACY | MISSING_SDK | query=`viewer`; edits/deletes=`controller` with explicit confirmation | Reuse bounded context compiler and canonical memory APIs; preserve Maestro ownership; redact paths/secrets according to existing disclosure policy | Context-source parity, limit/redaction tests, no hidden prompt execution, delete scope, cancellation and audit evidence. |
| Maestro status/advice/skills/verify; `/maestro*`, Maestro integration handlers | External Maestro runtime integration (single canonical Maestro runtime); Nexus adapter only | LEGACY | MISSING_SDK | query/advice preview=`viewer`; apply/sync/update/execute remain local-owner-only until reviewed | Call existing Maestro client/contracts; do not duplicate runtime, memory, skills, token economy or execution engine in SDK/Nexus remote layer | Contract parity with local integration; prove skills/context/token-saving/assisted execution remain intact and remote requests cannot bypass local consent. |
| Settings, accounts, providers, auth/session, filesystem admin, feature flags and system updates | Product-specific Nexus settings/security/update services | LEGACY | MISSING_SDK / PRODUCT_SPECIFIC | owner-only or unavailable remotely | Do not automatically expose route handlers; retain local session, CSRF, origin checks and device management on Nexus owner surface | Negative tests against every administrative route; no remote auth/session issuance, account mutation, provider secret access or update/install. |

Classification for this inventory: `ADAPTER` = product-specific composition over a
canonical SDK contract; `LEGACY` = existing tunnel HTTP surface; `MISSING_SDK` =
no typed peer contract/registered operation demonstrated; `PRODUCT_SPECIFIC` =
authority remains in Nexus by design. This source inventory is scoped to current
top-level product capabilities and route families; a symbol-by-symbol review of
all nested route dispatches and UI consumers is still required before #36 closes.

Verdict remains **NO-GO**. Do not merge or publish the candidate, activate the
feature, or describe the 503 endpoint as available until independent review,
immutable artifacts, normal-startup runtime, persistent vaults, operation
parity, and exact-SHA real product evidence are complete.

## Local follow-up verification

`make lint-go` passed with 0 issues after moving the Windows-only Registry
origin constant into the Windows file and correcting `unrecognised` to
`unrecognized`. `GOOS=windows GOARCH=amd64 go test -c ./internal/app` passed;
`go vet ./internal/app ./internal/control/web ./internal/nexus/store` passed.
Tests for those three Go packages passed before the lint-only changes. Web
passed Prettier, ESLint, Stylelint, style allowlist, token parity, TypeScript,
the complete Node/Vitest suite (179 files, 1,115 tests), and `npm run build`.
`docs-verify` was run and failed because edited visible sources have no screenshot
manifest anchored to a commit; exact-SHA capture and CI remain pending. Do not
substitute uncommitted synthetic evidence. Nexus HEAD `ebc0b1a8` currently has
no GitHub Actions run recorded.

The known workflow failures were re-read from exact runs: CI 47872849709 failed
the visual-manifest gate (still pending exact-SHA captures) and Go lint (the
lint cause is corrected locally); Linux
smoke 47872849790 and Windows first-run 47872849679 failed the same
`workspaceSurfaceStyles.test.ts` assertion, while Windows capture was skipped
after preflight failure. Pages run 47872849664 successfully uploaded artifact
16083396871 (3,680,755 bytes; SHA256
`5cacc74b7cf4c3ce4ce06821084f1b3a0dcdb3c011a638e3a7530966d8abb9d4`) and then
the deploy action immediately reported zero artifacts. This matches the
documented `actions/deploy-pages` same-job artifact visibility race
([upstream issue #451](https://github.com/actions/deploy-pages/issues/451));
rerunning the upload can instead create duplicate artifacts. The docs workflow
was changed to upload in a `build` job and deploy in a dependent `deploy` job.
Its YAML parses and `npm --prefix docs-site run check:docs` passes locally; a
hosted exact-SHA Pages run is still required to verify the workflow change.

The complete `make quality` gate passed locally with the developer profile
variable excluded: `/usr/bin/env -u NEXUS_REAL_HOME make quality`. This ran the
full Go suite with `gtk3`, Go lint (0 issues), Web formatting/lint/style/typecheck,
179 Vitest files / 1,115 tests, and the version-contract check. A plain invocation
inside this AI Manager profile inherits `NEXUS_REAL_HOME=/home/desenvolvedor`
and causes isolated host-auth fixtures to consult the real profile; this
environment-dependent failure was reproduced. The focused
`TestResolveE2EProfileSourceUsesHostHomeNotProviderHome` fixture now clears the
override and passes. This verification is local and uncommitted; no CI evidence
exists for the modified tree.

The local product build also passed with
`/usr/bin/env -u NEXUS_REAL_HOME make build`; it compiled the current Nexus
HEAD and its embedded web assets against the existing SDK pin. It does not
prove Remote Connect runtime composition or an official SDK distribution.
The full `make race` run produced no reported data race, but two wall-clock
budgets failed under full-suite load: Composer bootstrap took 5.55 s and the
10k-observation reconciliation took 78.78 s (budget 60 s). Re-running each
case alone with `-race -tags=gtk3` passed in 6.966 s and 48.597 s. No test
budget was changed; the full-run performance gate remains unverified.

`govulncheck -show verbose -tags=gtk3 ./...` completed with zero reachable
vulnerabilities and zero vulnerable imported symbols. It listed eight module
advisories for required `golang.org/x/net@v0.56.0`, which `go mod why` traces
through `internal/browsercontrol` → `gorilla/websocket` → `x/net/proxy`;
govulncheck did not find calls to the vulnerable symbols. The fixed versions
reported by the database range from `v0.57.0` to `v0.62.0`; a dependency
upgrade should be assessed separately. Remote Connect remains NO-GO.

The local diffs received an independent static review. No functional regression
was found in the Go runtime/Cursor, Settings composition, or Pages workflow
changes. Review findings were fixed: the visual capture gate remains pending;
`workspace.list` is only registered in the candidate fixture, not regular Nexus
startup; its current test checks a seeded ID/name and a denied unregistered
mutation, while authenticated local HTTP-vs-peer DTO comparison remains pending;
the CSS assertions are now scoped to their own declaration blocks; and the E2E
fixture uses `t.TempDir()` while clearing `NEXUS_REAL_HOME`. Focused regression
checks passed (CSS 5/5 and the profile-source test). This local review does not
satisfy independent approval of SDK PR #34.

## Cloudflare transport and indicative control-plane costs — 2026-12-07

Live probe at 2026-12-07 19:08 UTC: both `/` and `/health` returned HTTP 503
with plain text `Remote Connect - Setup pending` through Cloudflare. TLS was
valid; this response still does not identify the deployed Worker source.

Cloudflare's current Quick Tunnel documentation explicitly scopes Quick
Tunnels to testing/development: no uptime guarantee, 200 in-flight requests,
no SSE, and a hostname that changes on each start. A named Cloudflare Tunnel is
the documented production option and is available on all plans, but publishing
an individual customer's Nexus requires a Cloudflare account/domain and a
hostname route managed for that customer's origin. That is not automatically
provided by the shared `connect.nexus.iapro.club` launcher. The current
Registry code accepts only `trycloudflare.com`, so the candidate's transport
policy and Nexus named-tunnel path are not production-ready or compatible.
A stable launcher URL is separate from a stable per-host transport URL.

The following is a **scenario calculation, not a bill or measured forecast**.
There is no production traffic: the deployed Registry endpoint returned 503,
and no live D1 row metrics or Worker CPU measurements were available. Assumptions:
one shared Worker and one shared D1 database; 30-day month; each host publishes
once per SDK's 15-minute refresh interval (2,880 calls/host-month); one active
reader per host performs one Registry presence lookup every five minutes
(8,640 calls/host-month; illustrative assumption, not a current default); no
retries, initial pairing/grant changes, launcher loads, or abuse traffic.
Candidate Worker SQL implies an approximate 1 D1 row written and 1 row read per
publish, and about 2 rows read per presence lookup when indexed. Actual D1
`meta.rows_read`/`rows_written`, index effects, grant load, cache hit rate and
CPU must be measured in a disposable live deployment before forecasting bills.

| Hosts | Worker invocations/month | Approx. D1 rows read/month | Approx. D1 rows written/month | Standard Workers Paid estimate* | D1 usage estimate** |
|---:|---:|---:|---:|---:|---:|
| 10 | 0.1152 M | 0.2016 M | 0.0288 M | $5.00/month | $0 usage overage |
| 100 | 1.152 M | 2.016 M | 0.288 M | $5.00/month | $0 usage overage |
| 1,000 | 11.52 M | 20.16 M | 2.88 M | $5.46/month | $0 usage overage |
| 10,000 | 115.2 M | 201.6 M | 28.8 M | about $41.03/month | $0 usage overage |

\* Includes the documented $5 Workers Paid subscription and $0.30 per million
requests after 10 M/month. The table assumes 2.2 ms CPU per dynamic request,
Cloudflare's published platform average, solely for an illustrative CPU
calculation: 30 M CPU-ms/month included, then $0.02 per additional million
CPU-ms. This yields no CPU overage through 1,000 hosts and about $4.47 overage
at 10,000; **the actual Worker CPU/request has not been measured**. The request
overage at 10,000 is $31.56. Free Workers allows 100,000 requests/day, so the
assumed model exceeds that at 1,000 hosts.

\** Paid D1 includes 25 B rows read, 50 M rows written and 5 GB aggregate
storage; the model's row volumes remain below read/write allowances even at
10,000 hosts, before grant churn and other account workloads. Free D1 allows 5
M rows read/day and 100,000 rows written/day: at 1,000 hosts the assumed 96,000
publish writes/day are near the write limit and Worker requests already exceed
Free; at 10,000 hosts the estimate exceeds both Free D1 daily limits. No
production storage size or actual account plan was verified. Do not call this
zero cost: Paid Workers has a subscription, and transport/user bandwidth,
account configuration, monitoring and any future relay are outside this model.

The SDK launcher build was about 8.06 MB uncompressed and candidate code lazy
loads WASM only when pairing/resume is explicitly started. At 10,000 cold
browser downloads that is roughly 80.6 GB transferred; static asset requests
and asset storage are listed as free/unlimited on Workers Static Assets, but
this is candidate build evidence, not proof that production assets are deployed.
Track actual usage through Worker analytics and D1 `meta`/Row Metrics before
changing limits or activating production.

Sources: [Quick Tunnel limitations](https://developers.cloudflare.com/tunnel/get-started/quick-tunnels/),
[Cloudflare Tunnel](https://developers.cloudflare.com/tunnel/),
[Workers pricing](https://developers.cloudflare.com/workers/platform/pricing/),
[D1 pricing and metering](https://developers.cloudflare.com/d1/platform/pricing/),
[Workers Static Assets billing](https://developers.cloudflare.com/workers/static-assets/billing-and-limitations/).

Decision: the Quick Tunnel implementation cannot meet a production GO as
configured. Named Tunnel is viable for an explicitly configured owner-managed
domain, but not established for arbitrary Nexus installations; do not label it
the universal alternative or enable it without provisioning, stable host naming,
secret handling, reconnection and end-to-end tests. Production transport remains
BLOCKED, with no extra Cloudflare service purchased or Calango resource changed.

## Revalidation — 2026-12-07 19:17 UTC

The current SDK branch refs and review state were rechecked. Main remains
`5a3fa468b7a22f8898519af0feadd89b61c99865`; PR #34 is still open at
`e38612070f4c70c8d86e7b440e24bcc38ba1fd38`, with no independent APPROVED
review. Its exact-head CI workflows `47872150409` and `47872150534` remain
successful; the latter's `Native Chromium launcher and storage conformance`
step passed against synthetic Registry/native-host/vault fixtures. PR #35's
head `f9e16da9e1df23ab7d13fd14da582674e53eb393` is included in #34's ancestry.
PR #37 is draft, issue #36 remains open P0, PR #41 is draft, and Nexus issue
#235 remains open. This does not establish approval, live D1, distributed Nexus
persistence, or complete operation parity.

Code scanning shows candidate PR-ref alerts #4 (disabled certificate check),
#5 (path injection) and #6 (ReDoS) fixed. Main still has open high alert #1,
`go/incorrect-integer-conversion`, in the shared SDK classifier. A local
uncommitted SDK candidate patch replaces its bounded `ParseUint` conversion
with bounded `ParseInt`; focused bounds tests, classifier race tests, `go vet`
and full SDK `go test ./... -count=1` pass. The hosted scanner has not evaluated
that local diff, so the finding remains an open release gate. No change to SDK
main or Nexus's immutable SDK pin was made.

The Nexus source changes and docs in this checkout remain uncommitted on
`release/v1.0.0`; there is no workflow for this local tree. The public Registry
probe still returns HTTP 503 `Remote Connect - Setup pending`. The corrections
to Go lint, CSS selector matching, profile-test environment isolation and Pages
artifact job ordering are locally verified, but hosted release/Pages evidence
and visual captures tied to a committed SHA remain outstanding. This does not
change any Remote Connect production behavior: ordinary startup still does not
construct the candidate SDK HostRuntime; production Settings still does not
mount the shared owner panel; only the candidate test fixture registers
`workspace.list`.

No change was made to Calango or Cloudflare resources. The costs above are
scenario estimates, not measured billing; the SDK completion record now marks
the previous 96-publish/four-discovery scenario as superseded by the 15-minute
publisher plus illustrative five-minute reader model in this document.

**Current verdict: NO-GO.** Outstanding gates include independent SDK approval,
hosted security scan of the local patch, SDK main consolidation and immutable
Go/React artifacts, actual Nexus startup and UI adoption, authorized operation
parity, persistent supported-OS vaults, Registry/transport provenance and
availability, distributed browser-to-host restart/revocation evidence, and
hosted SHA-bound release checks.

## Native-vault dependency gate — 2026-12-07 19:27 UTC

A bounded dependency assessment was made before adding non-Windows vault code.
`github.com/zalando/go-keyring` latest observed release is v0.2.8 (2026-03-23),
with an MIT package license, macOS `/usr/bin/security` Keychain access, and
Linux Secret Service over D-Bus. The repository documents GNOME Keyring as the
usual Linux service and relies on a pre-existing default `login` collection.
The selected version's module dependencies include `godbus/dbus/v5`,
`danieljoos/wincred`, and `x/sys`; `godbus` and `x/sys` already occur in Nexus's
dependency graph. Sources: [release](https://github.com/zalando/go-keyring/releases/tag/v0.2.8),
[README and platform requirements](https://github.com/zalando/go-keyring/tree/v0.2.8),
[go.mod](https://raw.githubusercontent.com/zalando/go-keyring/v0.2.8/go.mod),
[license](https://raw.githubusercontent.com/zalando/go-keyring/v0.2.8/LICENSE).

Decision: **do not adopt v0.2.8 unchanged**. Its `Set` semantics overwrite an
existing macOS item (`security add-generic-password -U`); callers do not receive
context cancellation, which is unsuitable for an identity read on background
startup if the OS prompts or blocks. Linux requires a reachable Secret Service
session and initialized collection. A safe adapter would need create-only
semantics under the existing single-instance lock, bounded/cancelable OS calls,
precise missing-item mapping (all other vault errors fail closed), size limits,
and real per-platform persistence/restart tests. Do not represent mock keyring
tests or cross-compilation as platform homologation. No package, lockfile,
vault code, or platform support declaration was changed by this assessment.

### Follow-up research on create-only vault APIs

The `keybase/go-keychain` v0.0.1 MIT API exposes native macOS `SecItemAdd`
with duplicate detection, and its Linux Secret Service API exposes
`ReplaceBehaviorDoNotReplace`. However, its Linux client uses a separate fork
of D-Bus, opens a connection per `NewService` without an exported connection
close, has a prompt wait that is not thread-safe, and its session-open timeout
can leak a goroutine until the D-Bus call returns. It is therefore not accepted
as-is for a repeated long-running Nexus runtime. Sources: [tagged module](https://github.com/keybase/go-keychain/tree/v0.0.1),
[Linux Secret Service implementation](https://github.com/keybase/go-keychain/blob/v0.0.1/secretservice/secretservice.go),
[macOS API implementation](https://github.com/keybase/go-keychain/blob/v0.0.1/keychain.go).

The Secret Service specification allows `CreateItem(replace=false)` to add
another item with matching attributes; it does not itself provide
compare-and-create. The consumer must coordinate all Nexus identity creators
with one per-user interprocess lock, search all matches (including locked
items), reject ambiguous duplicates, and only then create with replacement
disabled. This prevents duplicates among cooperating Nexus processes, not
arbitrary software using the same account. Linux should use the existing
godbus/v5 module with context-aware calls and explicit prompt bounds rather
than creating a new D-Bus connection that cannot be closed. Source:
[Secret Service Collection specification](https://specifications.freedesktop.org/secret-service/latest/org.freedesktop.Secret.Collection.html).

A macOS alternative `lds.li/keychain v0.3.0` has a BSD license, pure-Go Keychain
access and a `PasswordStore.Create` duplicate error, but declares Go 1.26 while
Nexus declares `go 1.25.0` (with toolchain 1.26.12); adopting it would require
checking whether raising the module minimum is acceptable. `keybase/go-keychain`
uses CGO and Apple frameworks. No package or module requirement was added.

## Local native-vault implementation follow-up — 2026-12-07 20:05 UTC

The first prototype used a Linux/macOS adapter using
`github.com/nfx/go-keyring v0.1.1`; the dependency is pinned by `go.sum` and
classified as direct by `go mod tidy`. It stores one identity per canonical
physical data directory and uses the existing persistent interprocess lock for
creation. Linux focused tests passed, including an opt-in real round trip
against the running GNOME Keyring Secret Service through the vault's
`IdentityVault.Load/Create` methods (missing, create, read, duplicate rejection,
cleanup). This validates the local provider connection only; it is not a
restart test of the Nexus executable or a product distribution test.

An independent review found a critical issue in the initial helper-process
design: another local process could invoke the Nexus executable and request the
raw identity payload. The helper entrypoints and pipe protocol were removed;
vault reads and writes now remain in-process, and enrollment output stays
limited to public enrollment fields. The review then identified that the
selected library's `Set` is an upsert on Linux and macOS, so a race can replace
an identity after the preflight read; its native calls also cannot honor every
caller deadline. The code is therefore still **not safe to integrate** until
platform-native create-only operations and bounded behavior are implemented
and reviewed. Reconciliation has since been restricted to the ambiguous
post-write path; lock, open and lookup failures now fail closed without
accepting a pre-existing matching payload as a successful creation. The Unix
lock retries only a confirmed lock-contention errno. Tests cover that failure
path. A separate enrollment fix completes sequence registration and
verification under a fresh short context if cancellation races after a
confirmed vault commit; regression test passes.

`NewSystemRemoteIdentityVault` canonicalizes symlink aliases before deriving
the per-installation keyring account, and the alias regression passes. No
macOS device, hosted test, runtime HostRuntime, operation parity, artifact, or
production registry evidence was produced. Verdict remains **NO-GO**.

## SDK host composition behind an explicit opt-in — 2026-12-07

Nexus has a real composition path for the candidate SDK host runtime.
**Owner decision (2026-12-08, evening): the SDK flow is now the default remote
access path** — ordinary startup composes it without any flag, and
`NEXUS_REMOTE_CONNECT_SDK=0` is the explicit kill-switch for recovery or
diagnosis. Without an enrolled identity the composition still fails closed
(run `nexus tunnel provision`) and the legacy tunnel/QR flow keeps serving, so
installations without enrollment are unchanged in behavior.

Composition order (`internal/app/remote_connect_sdk.go`):

1. platform vault via `newRemoteEnrollmentVault` (Linux/darwin keyring,
   Windows DPAPI path), then `localEnrollment(ctx, vault, store, false)`.
   Startup **never** provisions an identity: a missing key or an unregistered
   sequence fails closed with an instruction to run `nexus tunnel provision`.
2. `LoadIdentity` → `RemoteConnectSequences` / `RemoteConnectDeviceGrants`
   (migrations 0043/0044) → `NewRegistryClient` for the canonical
   `https://connect.nexus.iapro.club` origin.
3. `web.RemoteConnectOperations` registers exactly one typed product operation,
   `workspace.list`, scoped to `viewer`/`controller`, reusing the existing
   workspace store and DTO. No HTTP forwarding, bearer reuse or session cookie
   is involved.
4. `NewOperationRouter` → `wsadapter.Upgrade` → `NewOwnerApprovalQueue` →
   `NewHostRuntime` → `NewOwnerHandler`.

The host is installed **after** the server is already listening. The OS
credential store can block without honoring any deadline (observed with the
GTK/libsecret clash in a GTK-linked binary), so composition runs in a bounded
background goroutine and installation is the only mutation point
(`Server.InstallRemoteConnect`). Until installation the peer stream and owner
API are registered unconditionally and fail closed with 503; `/api/v1/system/info`
reports `remote_connect_sdk` from the same snapshot. A blocked composition can
neither delay readiness nor expose a half-configured owner API, and it never
replaces the legacy presence publisher.

The owner panel consumes `@iapro/sdk-react`, an alias for the MIT package
`@iapro-community/sdk-react@0.2.0`. Use `bun install --frozen-lockfile` with
lifecycle scripts enabled. Without GitHub Packages access, postinstall uses
Go to retrieve the same published files from IAPro-SDK v0.2.0. It verifies
the Go module checksum and a digest of the package contents. The build fails
if neither source can provide the verified files.
`SettingsSurface` still passes no `persistentOwnerPanel`; `RemoteAccessTab`
renders the SDK panel only when `/api/v1/system/info` reports the SDK host and
an active HTTPS tunnel origin exists. Because the surface is opt-in and not
released, no `featureAnnouncements.ts` entry was added; this is a deliberate
internal-only exclusion, to be reconsidered when the flag becomes a product
feature.

Evidence: `TestComposeRemoteConnectHostRequiresExplicitEnrollment`,
`TestComposeRemoteConnectHostAfterEnrollment`,
`TestInstallRemoteConnectRequiresCompleteSingleHost`,
`TestRemoteConnectStreamFailsClosedBeforeInstall`,
`TestRemoteWorkspaceListEnforcesGrantAndPayload`,
`TestRemoteConnectOperationsAreExplicit`,
`TestSystemInfoReportsRemoteConnectSDK`; full
`./internal/control/web`, `./internal/app`, `./internal/core/security` suites,
web typecheck/lint/build and Vitest 179 files / 1115 tests pass on the local
SHA.

Verdict is still **NO-GO** for production: the pin is a pseudo-version from the
unmerged `feat/24-peer-proof` branch (`e386120`), with no independent review,
no macOS/Windows HostRuntime proof, no registry/launcher evidence, and the
React panel consumed from a private package. The live proof in this round
covered fail-closed routes and composition with an injected vault; the GTK
keyring block remains an environment defect to resolve before any release.

## Pure-Go Secret Service backend replaces the crashing provider — 2026-12-08

The live round-trip against the real GNOME Keyring reproduced the Linux
failure as a hard crash, not a hang: `nfx/go-keyring` dlopens libsecret
through `purego` and segfaults during `newLinuxBackend`
(`SIGSEGV ... during cgo execution`, backend_linux.go:261) in this
environment. The provider's native calls were also never cancellable.

The Linux adapter now uses a pure-Go freedesktop Secret Service client
(`internal/core/security/remoteconnect_keyring_linux.go`) built on
`github.com/godbus/dbus/v5` (BSD-2-Clause, now direct): private session bus,
plain OpenSession, `SearchItems` on the default collection,
`CreateItem(replace=false)` for create-only semantics, bounded prompt
resolution that fails closed, and exhaustive-search "missing" detection that
never mistakes a D-Bus failure for an absent identity. `nfx/go-keyring`
was subsequently removed. macOS now uses SecItemAdd directly via purego.
Run the native duplicate and round-trip tests on macOS before distribution.

Evidence: `NEXUS_TEST_REMOTE_NATIVE_VAULT=1 go test -run
'^TestRemoteIdentityVaultLiveSecretService$'` PASS against the real Secret
Service (previously SIGSEGV); `nexus tunnel provision` now completes and emits
the public enrollment DTO; a live isolated server with
`NEXUS_REMOTE_CONNECT_SDK=1` composed the host after readiness
(`remote_connect_sdk = true` in `/api/v1/system/info`), answered the owner API
with the pairing projection (200, `pairable:false` with no tunnel active) and
kept the peer stream fail-closed (503). The environment defect that previously
blocked the positive path is resolved on this host.

Verdict remains **NO-GO** for production: candidate pin without independent
review, macOS unexercised, no registry/launcher evidence and no distributed
restart proof. The opt-in composition itself is now functionally proven
end-to-end on Linux.

## Asynchronous SDK host ownership hardening

InstallRemoteConnect now serializes publisher replacement with the tunnel lifecycle mutex and refuses installation after shutdown. If a ready tunnel already exists, the old publisher is canceled and the new SDK host starts only after the previous withdrawal completes. Expired asynchronous composition is discarded instead of being installed. Regression tests cover late installation, generation transfer and shutdown. No feature activation, package promotion or public deployment is implied by these internal changes.

The composed SDK host now uses the existing OS installation lock through a small product adapter. A running SDK generation owns it until the SDK returns from withdrawal/reconciliation; local owner requests share that ownership, or acquire the same lock temporarily while offline. A competing process cannot revoke a grant behind another live gate. Regression coverage checks simultaneous runtime ownership, cross-process-equivalent offline denial, and release on shutdown. No change to the legacy default or SDK release gates.

## 2026-12-09 — Isolated Linux restart and production prerequisite

At Nexus `6c7511a8`, the isolated native Secret Service persisted the public
identity across separate CLI processes sharing a data directory. The local
web bootstrap and owner state each returned 200. The CSRF-authenticated
pairing offer returned 409 without a live transport. The pinned registry and
browser fixtures passed 34 tests at SDK `e38612070f4c`; production
`/health` still returned 503.

The pin's `HostRuntime.Run` requires `ValidateQuickTunnelURL`. Use a Quick
Tunnel as the transport for the live test once the registry is healthy,
the host is enrolled in D1, and the launcher assets are served. The stable
origin is the launcher audience. Keep transport parity in the scope of
[SDK #36](https://github.com/IAPro-Community/IAPro-SDK/issues/36).
The local composition review and tests leave the independent review pending
on the exact pin. [SDK PR #34](https://github.com/IAPro-Community/IAPro-SDK/pull/34)
had no APPROVED review, and its current head differs from the pin.

## 2026-12-23 — Connect opens the full Nexus interface

`session.open` (scopes `viewer` and `controller`, payload `null`) returns
`{"url", "machine"}`. The URL carries an invitation that is single-use, bound to
the tunnel host and to the device grant, valid for 60 seconds and limited to one
pending invitation per device. This replaces the earlier rule that Connect never
mints web sessions. The launcher navigates only when the URL origin equals the
signed endpoint of the admitted channel.

- Operation handlers run under the SDK gate lock and must never take the tunnel
  manager lock; the public address is therefore read from an atomic pointer.
- Owner revocation ends the web sessions and pending invitations of the device,
  including when the SDK result is ambiguous.
- `remote_auto_connect` is opt-in. The loop checks every 15 seconds and backs
  off from 10 seconds to 5 minutes. An explicit stop pauses it until the next
  start, and a second process never opens a competing tunnel.
- The process bootstrap keeps local-owner semantics while a tunnel is active
  only for direct loopback requests without any proxy header.

Evidence: a real Nexus server, the real registry Worker over SQLite and the
packaged launcher were exercised in Chrome at 390 px. Pairing, reopening,
`viewer`, `controller` and revocation passed. The Cloudflare edge was simulated
locally. The launcher and registry Worker were then published from IAPro-SDK
`8148a0df4219`, and every live asset matched that build. Still pending: a
pairing through the real Cloudflare edge from a physical phone.
