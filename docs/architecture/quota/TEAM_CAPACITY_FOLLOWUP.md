# Capacity and external usage follow-up

Reference behavior: https://github.com/durandom/token-burn (projected percentage at reset, including overshoot), https://ccusage.com/guide/json-output (focused daily token summaries). No third-party code imported.

Capacity status now carries an optional absolute reset timestamp independently of the observation expiry. The pace forecast exposes projected percent used at reset, potentially above 100, as an advisory estimate; known reset cycles must match historical samples. Legacy rows with no reset are not backfilled from a countdown. Expired observations remain unknown.

SDK main includes the externalusage.ParseCCUsageDaily decoder. Nexus's existing consented Claude scanner remains authoritative for its own local view. **Integração resolvida em 2026-12-21 (tarefa 24):** o PR #34 foi mesclado em `main` (`a871489849f4e0e130c72642522db2c4b470e51c`) e o Nexus está pinado em `v0.0.0-20261221125803-a871489849f4`, primeira revisão imutável com `externalusage/ccusage.go`, `capacity/team_report.go`, `remoteconnect/host_runtime.go` e `remoteconnect/wsadapter` juntos; consumer consentido implementado em `internal/control/web/handlers_ccusage.go` com limite de corpo, consentimento por operação e deduplicação idempotente. Permanecem fora de escopo: introduzir um segundo scanner, executar npm automaticamente, acrescentar agregados diários aos totais de invocações gerenciadas, e o control plane/dashboard de Teams, que continua não implementado. Ver "Merge of PR #34 and new pin — 2026-12-21" abaixo.

The Usage account card shows the selected monitor window's reset and estimated usage at reset, without treating a forecast as measured capacity. Stale, malformed and unknown observations are hidden. This minor refinement of the existing Usage surface is not a separate feature announcement.

## SDK revision inventory — task 23 (2026-12-18, release/v1.0.0)

Method: read-only. `git ls-remote --heads --tags origin` against the IAPro-SDK origin (exit 0), a bare temporary clone and two archive extracts. The SDK checkout was not altered. Package-level compilation evidence is described below.

Remote inventory (exact SHAs):

- 22 heads, 0 tags. No immutable semver tag exists upstream, so only pseudo-versions pinned by SHA are possible.
- `main` advanced on 18/12: tip `3152b57f648de0681808d83dc87413091520085d` (merge PR #21, `fix/4-coordination-canonical-replay`; diff from `0e4525228fb9cd4937a37f4b5c59429b49bf8454` touches only `NOTICE`, `coordination/{concrete.go,concrete_test.go,lifecycle_test.go,request.go}`). The plan's note `main 0e452522` is outdated.
- `feat/24-peer-proof` tip unchanged: `7168451dcf755c3b7a0fd59aa47ff32d98b250f5`.
- Pin `e38612070f4c70c8d86e7b440e24bcc38ba1fd38` is an ancestor of `7168451` and is NOT an ancestor of `main`. Both lines are divergent.

Required-file inventory (`git cat-file -e <sha>:<path>` + `git ls-tree -r --name-only`):

| Candidate | externalusage/ccusage.go | capacity/team_report.go | remoteconnect/host_runtime.go | remoteconnect/wsadapter |
|---|---|---|---|---|
| main `3152b57` (also `0e45252`, `934204e`) | yes (3819 B) | yes (3520 B) | no | no |
| `237a960` / `feat/team-capacity-foundation 80dbdc4b` | no | yes | no | no |
| pin `e386120` and `feat/24-peer-proof 7168451` | no | no | yes (9816 B) | yes (`adapter.go`, `Upgrade`, `ReadFrame`, `WriteFrame`, `Close`) |
| all other heads (19) | no | no | no | no |

Exhaustive scan of the 386 commits reachable from the 22 heads: no commit contains all four surfaces. `externalusage/ccusage.go` (package `externalusage`, `ParseCCUsageDaily(data []byte, agent string) ([]DailyUsage, error)`, agent allowlist `all|claude|codex|gemini|opencode`, 4 MiB cap, ignores cost fields) and `capacity/team_report.go` (package `capacitymonitor`, `TeamBinding`, `ProjectTeamCapacity(TeamBinding, model.UsageSnapshot, time.Time, time.Duration) (TeamCapacityReport, error)`, versioned JSON payload) exist only on the `main` line; the Remote Connect owner/host/operation surface exists only on the `feat/24-remote-connect` line.

Incompatibilities (static exported-API diff of `/tmp/x_pin` vs `/tmp/x_main`, top-level `func/type/var/const`, tests excluded):

- `remoteconnect` on `main` lacks every pin-only symbol of the pairing/host surface (91 removed at top level, incl. methods), specifically `NewHostRuntime`, `NewOperationRouter`, `NewOwnerApprovalQueue`, `NewOwnerHandler`, `Operation`, `OwnerAPIPath` (`/api/v1/remote-connect/owner/`) and `RemoteStreamPath` (`/remote-connect/v1/stream`, pin `remoteconnect/resume_handler.go:16`, `host_runtime.go:55`, `operations.go:70`, `owner_approval.go:43`, `owner_handler.go:25`). Nexus references these in `internal/app/remote_connect_sdk.go` and `internal/control/web/remoteconnect_owner.go`, `remoteconnect_stream.go`, `testdata/remoteconnect_candidate_windows_test.go:149` — a `main` pin would not compile.
- `remoteconnect/wsadapter` (`wsadapter.Upgrade`, used in `internal/app/remote_connect_sdk.go:114`) does not exist on `main`; with it disappears the pin's only external require `github.com/coder/websocket v1.8.14` (pin go.mod) — present in Nexus go.sum as indirect.
- `capacity` and `externalusage` on `main` are purely additive: no symbol Nexus uses was removed or signature-changed (diff 0 in every other package). `main`'s `coordination` addition `ValidateConcreteRequest` is new only.

Conclusion: no demonstrated compatible candidate. Pin `e38612070f4c` preserved; integration task 24 stays blocked until upstream merges the Remote Connect line and the usage/capacity line into one reachable revision (condition to re-evaluate: a branch or `main` tip containing all four paths above).

`go mod verify` on the current tree: exit 0, "all modules verified" (also run by the coordinator). It verifies the cached pin `v0.0.0-20261207165404-e38612070f4c`; it does not validate any candidate.

## Recheck on 2026-12-20

Fetched all SDK remotes and tags without modifying the working tree. The fetch advanced `origin/integration/overnight-linux` from `e70a3f4f471419e09950404458aa4053cfbffdf8` to `acdcf596f235a07ddd7224ed416873258a20b5cb`. The SDK checkout stayed clean at local branch `feat/nexus-parity-runtime-classifier-flags`, HEAD `b9ce2682bb591f6f72ced03765e7e5c0157e9901`. `git rev-list --all --count` found 400 reachable revisions. An exhaustive `git ls-tree -r --name-only <revision>` scan found zero containing `externalusage/ccusage.go`, `capacity/team_report.go`, `remoteconnect/host_runtime.go`, and any `remoteconnect/wsadapter/*` path together. Current `origin/main` is `e70a3f4f471419e09950404458aa4053cfbffdf8` and has ccusage/team_report only. Current `origin/feat/24-peer-proof` is `7168451dcf755c3b7a0fd59aa47ff32d98b250f5` and has host_runtime/wsadapter only. `go mod verify` exits 0 with `all modules verified`. The SDK integration remains externally blocked. Re-run the scan after any relevant upstream push or tag.

The coordinator built isolated modules with `-mod=readonly`: main `3152b57` builds `externalusage` but cannot resolve `remoteconnect/wsadapter`; pin `e386120` builds `wsadapter` after fetching its dependency but cannot resolve `externalusage`. These probes establish package-level compatibility, not a full Nexus build. Temporary modules are under `/tmp/nexus-sdk-compile-wdn_a5nm`.

## Remote recheck — task 24 (2026-12-21)

Read-only audit in a temporary bare repository; no SDK checkout, Nexus `go.mod`, or `go.sum` was changed. Refs and trees were read directly from the SDK remote:

| Ref | SHA | `externalusage/ccusage.go` | `capacity/team_report.go` | `remoteconnect/host_runtime.go` | `remoteconnect/wsadapter/*` |
|---|---|---:|---:|---:|---:|
| `main` | `931e8709a4ab58abbe26e034318b9cf9f3e9d815` | yes | yes | no | no |
| `feat/24-peer-proof` / PR #34 head | `7168451dcf755c3b7a0fd59aa47ff32d98b250f5` | no | no | yes | yes |
| PR #34 synthetic merge ref | `3d1f47dfde690406bed60aa21026e76ee1e9f4dc` | yes | yes | yes | yes |

The SDK PR #43 merged the Linux candidate to `main` on Dec 19, but its stated scope excludes Remote Connect PRs #34/#35. PR #34 remained open at the time of this recheck. The synthetic merge ref contains the four file surfaces, but a disposable `go mod download` by its SHA fails with `unknown revision`; it is not currently a Go-resolvable module version. The `main` and PR head then each contained only half of the required surfaces. No new pin was safe at that moment, so task 24 remained externally blocked until a reachable immutable SDK revision contained all four surfaces and passed the consumer build. **Superseded by the merge section below** — PR #34 is now merged into `main` and Nexus pins the resulting revision.

## Merge of PR #34 and new pin — 2026-12-21

PR #34 (`feat/24-peer-proof`) conflicted with `main` only in `NOTICE` (both
lines added provenance entries). The conflict was resolved by keeping both
entries, and the branch received a merge commit from `main`:
`f226afbc24852c57bdb0118d2c340de49e5324b2`. `gofmt -l`, `go vet ./...`,
`go test ./...` and `go test -race ./...` pass on the merged tree, including
`externalusage`, `capacity`, `remoteconnect` and `remoteconnect/wsadapter`.

The Go proxy resolves the new revision as
`v0.0.0-20261221125803-a871489849f4`; Nexus `go.mod` now pins it. This is the
first revision containing both `externalusage/ccusage.go` and
`remoteconnect/wsadapter` + `host_runtime.go`, so task 24 is no longer blocked
by the SDK. PR #34 was merged into `main` (`a871489849f4e0e130c72642522db2c4b470e51c`), so the published
`main` revision contains ccusage and the Remote Connect runtime together.
