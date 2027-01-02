# Git & worktrees — SDK migration

First backend slice for Nexus v1. Shared dependency pinned to `v0.0.0-20261201000536-6cec2c89e66f` using SDK CI consumer-pin checksums. Existing status and worktree discovery delegate to the shared SDK; project authorization and agent lifecycle remain in Nexus. The diff endpoint includes an optional conservative staged commit draft (metadata only; no AI, no mutation). Existing UI is unchanged; internal backend capability, no new feature announcement.

Scope: no embedded editor. Next slices: Git Manager, worktree creation/removal and concurrency gates, stage/commit/push and branch operations, human review, Smart Commit using approved SDK model paths, recipes, recovery and control center. Do not treat a read-only observation as permission to mutate. Summary mode remains a fast branch-only projection, not an authoritative status. No new release tag or publication.

Validation: SDK consumer-pin workflow https://github.com/IAPro-Community/IAPro-SDK/actions/runs/46542294458. Consumer compilation and full quality gates must pass on the exact new SHA. Rollback by reverting the migration commit and pin.

## Second slice

Pin updated to `v0.0.0-20261201002621-cdc9e7c79f3f` using SDK CI https://github.com/IAPro-Community/IAPro-SDK/actions/runs/46545211786 (all matrix jobs passed). The existing diff review dialog displays and copies the staged-only deterministic commit suggestion, without executing a commit or sending source to a model. No new editor, polling, or separate surface. Existing Git diff review discovery announcement is revised. Full consumer quality and exact-SHA platform validation remain pending. SDK staged fingerprints and admitted worktree creation are available for future host integration; worktree mutation routes are not enabled until host leases and authorization are implemented.

## Release gate reconciliation

The Windows terminal suite still expected automatic ConPTY for the Gemini CLI after its intentional retirement in 6b778fb0dd5a0db07228b32cd8d84bf8711db4bd. Align the test matrix with the supervised registry and explicitly assert generic policy for the retired ID. Do not re-enable the provider or bypass the Windows gate. The dependency inventory is synchronized with the pinned SDK; legal review remains open.

## Managed agent provisioning

The existing Nexus agent-worktree creation path now delegates new-branch creation to SDK `CreateWorktree`, with an exact base and host-managed admission. Existing branch attachment remains the established Git operation (no force). The host checks managed roots and target absence inside the admission, serializes provisioning in-process and rejects foreign repositories at existing managed paths by checking actual linked-worktree registration. Shared Git command factory preserves Windows process behavior and removes inherited Git overrides. This is not cross-process exclusion and does not enable a new mutation endpoint or cleanup; repository hooks/configuration remain subject to host trust. Consumer CI pending.

## Index and cleanup pin

Pin updated to `v0.0.0-20261201014408-028ae3a56c48` with all SDK matrix jobs successful (https://github.com/IAPro-Community/IAPro-SDK/actions/runs/46555695634). Stage, unstage, normal commit and conservative cleanup are now available to the host through SDK contracts. As of 2026-12-28, Nexus consumes 24 `IAPro-SDK` packages across 87 Go files (including live `gitops` index/worktree operations and `remoteconnect` default-on). All direct `git` subprocess calls are routed through hardened `executil.GitCommandContext`. Linux/Windows exact-SHA gates must still be verified on release candidates.

## Source Control review slice

The existing Git review dialog can select all, staged or unstaged changes. The API exposes independent index and working-tree statuses and uses the same scope for file filtering and patch/stat commands. Staged suggestions remain read-only; no write endpoints are exposed before authorization and concurrency contracts are integrated. Windows PATH fixture now sets both HOME and USERPROFILE and an empty inherited PATH, preserving its original precedence assertions. Exact-SHA tests pending; Windows first-run web test failure still requires diagnostics.

Windows first-run Web failure reporting now emits only tracked repository-relative test paths (never assertion messages, test titles, absolute paths or raw stderr), with sanitizer regressions. The private historical Web log was not available, so its root cause is still unverified. No gate is weakened.
