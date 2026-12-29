# NEX release closeout — status snapshot

**Snapshot:** 2026-12-29 18:45 UTC  
**Nexus branch / SHA:** `release/v1.0.0` / `291e5c277dd5df8e2a28a46d46d802f87ed265a8`  
**Release verdict:** `NO-GO`; keep readiness `BLOCKED` and public NEX disabled.

This file records the current closeout state. It does not certify a release or replace evidence tied to a frozen candidate SHA.

## Checks completed on this snapshot

| Check | Result |
|---|---|
| `node scripts/verify-nex-release-readiness.mjs` | Exit 0; `BLOCKED` (4 `PASSED`, 7 `WAIVED_BY_OWNER`), public site false |
| `node scripts/verify-nex-release-readiness.mjs --require-ready` | Expected exit 1; full joint release is blocked |
| `node scripts/verify-nex-identity-lock.mjs` | Exit 0; `NEX-ID-v1 FROZEN`; selected reference binary is not versioned and retro pixel-art production master remains pending |
| `node scripts/verify-nex-visual.mjs` | Exit 0; structural parity passes; native/visual certification remains separate |
| `node scripts/docs-verify.mjs --defer-visual-provenance` | Exit 0; 331 Markdown files and 33 required files/assets |
| Focused Linux systemd parser test | Exit 0; `TestGetStatusLinuxParsesSystemdAndLinger` |
| Focused browser profile tests | Exit 0; profile directory preservation and permission repair |

The worktree was clean after the fast-forward from `7aef6005` to the current SHA. The upstream commits incorporated were `af33b59c` (Linux-only systemd readers) and `291e5c27` (Windows-safe browser profile test).

Read-only P0/P1 and P2/P3 audits at `7aef6005` found no concrete product-code gap safe to fix during the active soak. The exact-SHA audit found that the remaining blockers are release evidence and owner/platform gates; the two fast-forwarded commits do not change NEX product behavior.

## Evidence status

| Gate | Manifest | Evidence available | Exact final candidate covered? |
|---|---|---|---|
| `master_source` | `PASSED` | Approved master/source hashes and identity lock | Asset bytes only; no final package attestation |
| `site_hero` | `PASSED` | Approved hero assets and historical visual review | Asset bytes only; no final Site integration |
| `hud_compact` | `PASSED` | Approved compact atlas and provenance | Asset bytes only; no final HUD package |
| `behavior_8` | `WAIVED_BY_OWNER` | Web E2E on `3c94036f` | No |
| `operational_5` | `WAIVED_BY_OWNER` | State and cancellation E2E on `3c94036f` | No |
| `interaction_safety` | `WAIVED_BY_OWNER` | Earlier security/E2E evidence; focused browser profile tests now pass on this snapshot | No combined exact-candidate E2E |
| `hud_integration` | `WAIVED_BY_OWNER` | Web shell and partial Xvfb smoke | No real Wayland/native HUD evidence |
| `site_integration` | `WAIVED_BY_OWNER` | Noindex lab and fail-closed guard | No approved atomic Site/HUD package |
| `runtime_qa` | `WAIVED_BY_OWNER` | Partial Xvfb smoke | No; real Wayland, X11, Windows, and macOS are incomplete |
| `site_qa` | `WAIVED_BY_OWNER` | Browser QA for older Site commits and removal-gate captures | No final integrated candidate or physical mobile evidence |
| `owner_visual_approval` | `PASSED` | Approval record tied to `1b588fdf` | No; owner acceptance for this SHA is missing |

The manifest history dated 2026-12-25 says historical waivers do not satisfy the 11 evidence-backed PASS requirement. Do not convert the readiness manifest to `READY` or enable public NEX without all required evidence and explicit owner approval for the exact candidate SHA.

## Soak currently running

- Unit: `nex-soak-72h-3c94036f-final.service`; active with `Restart=no`.
- Soak revision: `3c94036fc1f6e376a58285032b00dba68a0d0fc8`, earlier than this release snapshot.
- Start: `2026-12-29T11:24:21.665Z`; scheduled end: `2027-01-01T11:24:21.665Z`.
- Live report at approximately 18:44 UTC: `PARTIAL`, 440 HUD samples and about 7.33 hours; combined analysis also `PARTIAL` and has no completion footer or validated final receipt.
- Current observations: zero domain writes and zero unexpected failures; seven expected offline poll failures; seven unchanged wake receipts; `finalReceiptsUnchanged=false` while the run is incomplete.
- Inputs originally lived under `/tmp`. A read-only copy now exists beside the persistent evidence: `candidate-input/nexus`, `candidate-input/dist/`, `candidate-input/dist-manifest.json`, `preservation.json`, and a filtered `hud.log` snapshot. SHA-256 for the preserved binary is `4edf83f6049b54fb5b93cb536c02a6114e31a166f6f86b769959574dedf4a105`.
- The journal and the combined JSON files are written asynchronously while the soak runs. Live snapshots may differ by one sample; collect and analyze the final set only after the unit exits and the completion marker is present.

The current soak does not certify `291e5c27`. Do not interrupt it or run a browser, compositor, full build, or broad test suite during the run. After it completes, archive the final log and inputs, run both soak analyzers, and then freeze a candidate before starting a new 72-hour soak.

## Platform matrix

| Platform / surface | Current state | Release effect |
|---|---|---|
| Linux Wayland | Environment available; not run on the final candidate | `BLOCKED` pending candidate freeze, real HUD run, captures, and visual review |
| Linux X11 | No environment available | `NOT_TESTED / BLOCKED`; do not infer from Xvfb |
| Windows | No environment available | `NOT_TESTED / BLOCKED`; no native visual evidence |
| macOS | No environment available | `NOT_TESTED / BLOCKED`; no native visual evidence |
| Physical mobile Site QA | No device evidence recorded for the final integration | `NOT_TESTED / BLOCKED` |

The aggregate release verdict is `NO-GO` because required evidence is unavailable. This is an incomplete-gate result, not a confirmed product defect; preserve the manifest as `BLOCKED`.

## Release target and Site preview

- `docs/design/nex/RELEASE_READINESS.json` and `VERSION` say `v1.0.1`, while the existing `v1.0.1` tag points to the older certified history. Do not move/reuse that tag. The owner must choose the next version before release packaging.
- Approval and `reference_commit` still name `1b588fdf`; neither approves the current candidate.
- The Site production refs inspected (`origin/main` and `origin/release/v1.0.0`) do not mount `NexShowcase`.
- The remote Site preview ref `origin/feat/nex-companion-integration-20261113` still mounts `NexShowcase` from `src/layouts/Base.astro`; `pages-preview.yml` deploys on pushes to that ref. The local Site branch is 12 commits ahead and contains `09e7321` removing the blocked showcase, but Site work must be reconciled through the required release branch before any external update. A read-only GitHub check found no recent run for this preview branch and no Pages deployment record; the Pages API returned 404. A live preview is therefore **not confirmed**. Keep the code path treated as a potential exposure and prevent a new preview deployment until the safe removal is reconciled.

## Ordered next steps

1. Let the active `3c94036f` soak finish. Preserve its final log and inputs, then require both analyzers to pass with an unchanged final receipt.
2. Reconcile any remaining release-branch changes, settle the Site preview correction path, and obtain the owner decision on the next release version. Keep all public NEX gates closed.
3. Freeze and record one clean candidate SHA. Run full quality and P0–P3 E2E only after the soak window; record every artifact against that SHA.
4. On that SHA, run the real Linux Wayland HUD homologation and visual review; start a new 72-hour soak for that exact candidate.
5. Obtain real Linux X11, Windows, and macOS environments and physical mobile Site QA, or leave each explicitly `NOT_TESTED / BLOCKED` and retain `NO-GO`.
6. Obtain explicit owner visual approval for the exact candidate and the joint HUD + Site package. Only then can the 11 gates be reconsidered. Do not publish or set `READY` before that gate.
