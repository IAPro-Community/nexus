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

- `VERSION`, `web/package.json`, and `RELEASE_READINESS.json.release_target` consistently say `1.0.1`/`v1.0.1`. That tag already exists and peels to `7e110c64456309a8a8eb59259165fb8c45a1996c`; no `v1.0.2` or `v1.1.0` tag exists locally or remotely. Do not reuse or move `v1.0.1`. The next target remains undecided because the post-tag change set includes user-visible features; the owner must choose patch versus minor before the candidate freeze.
- Approval and `reference_commit` still name `1b588fdf`; neither approves the current candidate.
- The production Site at `https://nexus.iapro.club/` responds with HTTP 200 and its rendered home page has no NEX HUD markup. The Site release ref also has `public_enabled: false` and gates NEX components behind READY. No live GitHub Pages preview was found: the Pages API and expected preview URL return 404, with no recent run/deployment record.
- The remote Site preview ref `origin/feat/nex-companion-integration-20261113` still mounts `NexShowcase` from `src/layouts/Base.astro`; `pages-preview.yml` can deploy on pushes to that ref. The local Site feature checkout is 12 commits ahead and contains `09e7321` removing the showcase, but it is not a release checkout and its full diff includes unrelated work. Do not cherry-pick all 12 commits or push this branch. The remaining latent risk needs repo-admin handling (disable/retire that preview workflow/ref) or a narrowly scoped, validated reconciliation through the Site release process. A live exposure is not confirmed.

## Ordered next steps

1. Let the active `3c94036f` soak finish. Preserve its final log and inputs, then require both analyzers to pass with an unchanged final receipt.
2. Reconcile any remaining release-branch changes, settle the Site preview correction path, and obtain the owner decision on the next release version. Keep all public NEX gates closed.
3. Freeze and record one clean candidate SHA. Run full quality and P0–P3 E2E only after the soak window; record every artifact against that SHA.
4. On that SHA, run the real Linux Wayland HUD homologation and visual review; start a new 72-hour soak for that exact candidate.
5. Obtain real Linux X11, Windows, and macOS environments and physical mobile Site QA, or leave each explicitly `NOT_TESTED / BLOCKED` and retain `NO-GO`.
6. Obtain explicit owner visual approval for the exact candidate and the joint HUD + Site package. Only then can the 11 gates be reconsidered. Do not publish or set `READY` before that gate.

## Closeout update after the second audit

The Nexus Claude sub-session could only read source: its permission mode denied command execution and access to `/projetos/Nexus-Site`. Codex then rechecked the branch, soak, tests, remote tags, and Site state directly; the statements below are the combined verified result.

### Version target stays undecided

- `git ls-remote --tags origin` confirms `v1.0.1` exists and no `v1.0.2` or `v1.1.0` tag is present. Local tags show the same.
- `8d5a0b95` is 538 commits after `v1.0.1`, including user-visible feature work. Patch versus minor is a product-version decision; no version was changed and no tag was created.
- `release.yml` requires the release version to match `VERSION`. Any future version choice must update `VERSION`, `web/package.json` (and the root entries of `web/package-lock.json`), and `release_target` together before candidate freeze.

### `release.yml` prerequisites missing from the steps above

These apply to the candidate SHA in addition to the 11 NEX gates:

- A successful exact-SHA `ci.yml` run with the required jobs; the release event SHA must also equal the remote canonical `release/v1.0.0` HEAD.
- Exact-SHA Windows and macOS native certification (`native_policy=all`). A Linux-only release does not pass the workflow as written.
- A successful `Stable Certification` run for a stable version.
- Agent Workspace v1 evidence for all three platforms. The nominal waiver recorded for `v1.0.1` does not extend to a later version.
- `reference_commit` equal to the release SHA, or differing only under `docs/` and `DEV/`. A version bump touches `VERSION` and `web/package.json`, so it must land before the candidate is frozen and approved.
- The self-hosted `nexus-ci` runner online (`release.yml`, `stable-certification.yml`).

At SHA `8d5a0b95`, `release.yml` did not call `verify-nex-release-readiness.mjs --require-ready`; it only read `reference_commit`. The Codex follow-up now adds a conditional fail-closed step for releases whose version equals the manifest's declared NEX `release_target`. This keeps unrelated release versions out of that gate while preventing the declared NEX package from shipping unless all 11 gates and exact-SHA approval pass. The current target is still the already-used `v1.0.1`; the owner must select the next target before candidate freeze. This new workflow step is local and has not been pushed or published.

## Update — 2026-12-29 19:15 UTC

- The upstream `release/v1.0.0` advanced to `3ceaf767` with `758b5c76` and `3ceaf767`, both test reliability fixes. The local docs and release-gate commits were rebased onto that head; the release branch is clean and two local commits ahead. Nothing was pushed.
- Focused tests passed for the ZCode admission regression and both mission-worker handoff cases. The earlier focused systemd and browser-profile tests also passed.
- At this earlier snapshot, the NEX-target workflow called `scripts/verify-nex-release-target.mjs`; matching `release_target` invoked `--require-ready`, while a non-target release skipped the NEX gate. The helper rejected malformed targets, including boolean/object/invalid strings. Its initial cases passed 6/6, with `docs-verify` and a YAML parse passing; the later hardening and test results are recorded below. `actionlint` is not installed.
- Site audit confirmed the live production home page has no NEX HUD markup and no GitHub Pages preview deployment was found. The old remote feature ref remains a latent deploy path only; it was left untouched under the release-only branch rule.

## Update — release gate hardening (2026-12-29 19:42 UTC)

This update supersedes the earlier test status above. Claude's session could not run commands; Codex ran the focused checks after the edits.

Fixed locally in `release.yml` and `verify-nex-release-target.mjs`:

- The helper now applies strict SemVer 2.0.0 to both the release version and `release_target`, ignores build metadata when matching, and still runs when invoked through a symlink instead of exiting 0.
- `same-sha-gate` checks out with `fetch-depth: 0`. The shallow checkout did not contain `reference_commit` when `--require-ready` ran, so a legitimate `READY` release would always have failed.
- The docs/DEV-only delta check uses `--no-renames` and no longer passes when `git diff` fails.
- The version or ref name is no longer interpolated into the shell script, and `gh` receives `GH_REPO` because it runs before checkout.
- Any release version that differs from `release_target` now fails instead of skipping the NEX gate. The unsigned preview may still build and upload acceptance evidence, but its public preview-release job now requires NEX `--require-ready` and an exact `reference_commit` matching the triggering SHA.

Checks run on this update:

- `node --test scripts/release-version.test.mjs`: PASS, 7/7.
- `node scripts/docs-verify.mjs --defer-visual-provenance`: PASS, 331 Markdown files and 33 required files/assets.
- Python YAML parse: PASS for `.github/workflows/release.yml` and `.github/workflows/unsigned-preview.yml`.
- `git diff --check`: PASS.
- `node scripts/verify-nex-release-target.mjs v1.0.1`: expected exit 1 because readiness is BLOCKED.
- `node scripts/verify-nex-release-target.mjs v1.0.2`: expected exit 1 because the version differs from the declared target; no version can skip the gate.
- `actionlint` is unavailable and was not run.

Remaining blockers:

- `release_target` remains the already-tagged `v1.0.1`. Patch versus minor is still an owner decision; no version or target was changed. The gate now fails closed until the chosen future version and target are updated together.
- `release_artifact_sha256` names the source archive of `reference_commit` in `release_artifact_note`, but its byte encoding was not exact and its recorded value did not reproduce under common formats. Codex added a canonical method and a READY-time comparison below; the historical digest remains unchanged.
- The remote Nexus-Site preview ref still mounts its stale NEX showcase and permits manual workflow dispatch. The repository currently has no Pages site/deployment record; repository-admin handling is still needed to retire the dormant path. No Site push/deploy was made.
- The active soak and exact-candidate work remain pending. Linux Wayland is the only available local homologation environment; Linux X11, Windows, macOS, and physical mobile QA remain unavailable.
- Exact-SHA human visual approval and admin checks for the self-hosted `nexus-ci` runner and `beta-signing` environment remain outstanding.

## Update — archive integrity and public preview artifacts (2026-12-29 19:50 UTC)

- The canonical archive method is now explicit in `RELEASE_READINESS.json`: SHA-256 of the uncompressed, unprefixed `git archive --format=tar <reference_commit>` stream. The readiness verifier compares this digest whenever a manifest claims `READY`; the isolated verifier tests pass for a matching archive and reject a mismatch.
- The historic `f878c898...` digest does not match the defined plain-tar form for `1b588fdf8ec2111babca7367800c2ce40b1ddcad`; local output was `33867c377fd28b8df48da26776b01e6fd395d9d16c7209a9e5b52d6cef1a3f3d`. Tar.gz, zip, gzip, and common prefix variants did not reproduce the recorded value. The value and approval are unchanged; a future exact candidate needs a fresh owner-approved digest.
- The Nexus repository is public. Linux, Windows, and macOS `preview-*` binary artifacts are now uploaded only if readiness passes and `reference_commit` equals the triggering SHA. Separate workspace-acceptance JSON artifacts remain available while blocked.
- `node --test scripts/release-version.test.mjs`: PASS, 7/7. `node --test web/scripts/verify-nex-release-readiness.node-test.mjs`: PASS, 4/4. `docs-verify`: PASS (331 Markdown files, 33 required files/assets). YAML parses and `git diff --check` pass.

## Update — Nexus-Site preview state (2026-12-29 20:02 UTC)

- GitHub reports `IAPro-Community/Nexus-Site` as private. Remote ref `feat/nex-companion-integration-20261113` still mounts `NexShowcase`, and its `pages-preview.yml` allows manual dispatch. Its push trigger targets a different ref (`feat/nex-showcase-capabilities-20261024`).
- The Pages API and deployments API return 404; no workflow run was found for `feat/nex-companion-integration-20261113`. Recent listed runs were in October on the other branch and failed/cancelled. No active preview deployment was confirmed; the old source ref and manual dispatch path remain a repository-admin cleanup item.

## Update — static review of `bf2a8b0d..902b8869` (2026-12-29)

`origin/release/v1.0.0` is at `902b8869` in the local tracking ref, seven commits ahead of this checkout. The remote was not queried again. The checkout was not updated because it holds uncommitted `scheduler`/`profilepolicy` work from another session. This was a read-only source review; no test, build or script ran.

Open defects at `902b8869`, fixed by `post-902b8869-workflows.patch` in this directory (**not applied, not tested**):

- `unsigned-preview.yml` seal job calls `assemble` without `--native-certification-job-url`, which the script has required since `461b86ac`. The job would fail.
- `unsigned-preview.yml` Windows job installs Go 1.26.12 but requires `go1.26.11` in the binaries. The job would fail.
- `unsigned-preview.yml` Windows NEX gate step leaves `$LASTEXITCODE=1` when blocked, so the step fails instead of only skipping the upload.
- `unsigned-preview.yml` publish job still pins Node 22.14.0.
- `scripts/workspace-acceptance-e2e.test.mjs` runs in no workflow.

`5f4c3367` (launch intent): no defect found by reading `launch_intent*.go`, `runtime.go` and the Unix PTY backend. The uncommitted scheduler work relies on profile admission to exclude a surviving runtime, so it should be reconciled on top of this commit and tested there.

After the other session's work is committed or set aside:

1. `git merge --ff-only origin/release/v1.0.0`
2. `git apply DEV/validation/nex-2/release-closeout-20261229/post-902b8869-workflows.patch`
3. `node --test scripts/release-version.test.mjs scripts/workspace-acceptance-e2e.test.mjs`

## Update — independent patch validation and CI artifact review (2026-12-29 20:20 UTC)

- Rechecked `origin/release/v1.0.0` at `902b8869`; the active checkout remains seven commits behind and still has concurrent uncommitted scheduler/profilepolicy files. No branch update or changes to those files were made.
- Extended `post-902b8869-workflows.patch` to gate the Linux desktop/HUD and Windows/macOS native binary artifact uploads on `verify-nex-release-target.mjs` for the exact artifact SHA. JSON workspace acceptance records remain uploadable while BLOCKED. The native certificate seal job skips unless both platform binary outputs were approved.
- GitHub currently lists `desktop-linux-902b88690297489b6cc00e0db9bf325e21cab355` (34,707,387 bytes, expires 2026-12-31T20:17Z) and `hud-web-evidence-902b88690297489b6cc00e0db9bf325e21cab355` (401,254 bytes, expires 2027-01-12T20:20Z). The former is a release input with Linux desktop and HUD archives. The latter is test evidence, not a product installer. `snapshot-dist` is the CLI-only GoReleaser output and is not part of this binary gate patch. Existing artifacts were not deleted; authenticated repository readers can still retrieve them until expiration.
- Patch application to a temporary copy of the exact `902b8869` workflows: `git apply --check` and apply passed. PyYAML parsing of both modified workflows passed. The current temporary-source `workspace-acceptance-e2e.test.mjs` passed 18/18; `release-version.test.mjs` passed 7/7. No GitHub Actions run, PowerShell execution, build, HUD, browser, or compositor validation was performed.
- The workflow patch is ready for review but is not applied to the active branch. It must be applied after the concurrent worktree changes are safely reconciled and the release branch is fast-forwarded.

## Update — patch applied and focused checks (2026-12-29 20:28 UTC)

This update supersedes the earlier statement that the workflow patch was not applied.

- Fast-forwarded `release/v1.0.0` from `bf2a8b0d` to `902b8869`. SHA-256 values for all four concurrent Go paths matched before/after; they remain unchanged and unstaged.
- Applied `post-902b8869-workflows.patch` to `.github/workflows/ci.yml` and `.github/workflows/unsigned-preview.yml`. CI now gates the Linux desktop/HUD and Windows/macOS native binary artifact uploads on NEX readiness for the exact SHA, and the native certification seal is skipped unless both native artifacts are approved. Acceptance JSON records still upload while BLOCKED. The unsigned preview fixes its required provenance URL, Windows Go version check, PowerShell blocked-gate exit, and publish-job Node version; CI now runs the workspace-acceptance contract tests.
- Focused checks on the applied checkout: release-version tests 7/7 PASS; workspace-acceptance tests 18/18 PASS; readiness verifier tests 4/4 PASS; `docs-verify` PASS (331 Markdown, 33 required files/assets); YAML parsing PASS for both workflows; Bash and PowerShell gate scripts PASS in the BLOCKED path (each outputs `allowed=false` and exits 0).
- `verify-nex-visual.mjs` PASS; identity-lock verifier PASS with `NEX-ID-v1 FROZEN` and the existing master/versioning caveats; readiness reports `BLOCKED` (4 PASSED + 7 WAIVED_BY_OWNER, public site false); `--require-ready` fails as expected.
- `shellcheck -s bash` and `bash -n` pass for the four new bash gate snippets; the blocked Windows gate was also exercised with local `pwsh` and exited 0 with `allowed=false`. `actionlint` is not installed. No GitHub Actions workflow dispatch, native Windows/macOS run, build, browser, HUD, compositor, E2E-wide suite, or new soak was run. No artifact was deleted; the existing 902b8869 desktop artifact remains until its scheduled expiry. No commit, push, tag, release, or deployment was made.

Still open: active soak completion, final candidate/version decision, same-SHA quality/E2E and real Wayland review, external X11/Windows/macOS/mobile evidence, exact-SHA owner visual approval, and a fresh 72-hour soak for the final candidate. Keep release readiness BLOCKED/NO-GO.

## Update — local workflow fix committed (2026-12-29 20:34 UTC)

The workflow and closeout changes above are now recorded in a local Conventional Commit, `fix(release): gate NEX binary artifact uploads`, on `release/v1.0.0`. It has not been pushed. The four concurrent Go changes remain outside the commit and unchanged. No tag, release, public deployment, artifact deletion, readiness change, or owner approval was performed.

## Update — pushed workflow gate and exact-SHA CI result (2026-12-29 21:29 UTC)

- `fix(release): gate NEX binary artifact uploads` is now the remote `release/v1.0.0` head at `c3b6c2e3a24fb3d7169910d39e4c0841bbb787e5`. The 20:34 UTC entry above records the state at that time; it was pushed later.
- GitHub Actions run `52609672327` completed successfully on that exact SHA. Security, frontend format/lint/styles/typecheck/unit/build, cross-platform compile guard, Linux E2E, browser E2E/Axe/visual smoke, Linux desktop build, GoReleaser snapshot build, and DEB installation smoke passed. Windows/macOS native certification and native seal were skipped because NEX readiness did not pass.
- The run produced `nexus-v1-workspace-acceptance-c3b6c2e3a24fb3d7169910d39e4c0841bbb787e5`. Its Linux record is `blocked`: 47 features passed, zero failed, and only `cross-platform-exact-sha` is blocked. This is Linux Agent Workspace evidence, not NEX native HUD certification or cross-platform release approval.
- Artifacts are the workspace acceptance JSON, CLI-only `snapshot-dist`, HUD Web test evidence, and documentation visual captures. There is no `desktop-linux`, `native-windows`, or `native-macos` binary artifact for this SHA; the NEX upload gate held them back.
- The readiness verifier still reports `BLOCKED` (4 `PASSED`, 7 `WAIVED_BY_OWNER`) and public Site false. The user-scoped soak remains active on older SHA `3c94036f`; it does not certify `c3b6c2e`.
- No NEX readiness, release target/version, identity, approval, tag, release, or Site deployment was changed. The local branch has since advanced beyond `c3b6c2e` with concurrent quota/web work; those changes are outside this snapshot and must be validated before any later candidate freeze.

## Update — Linux partial homologation review (2026-12-29 21:39 UTC)

- The available local session reports `XDG_SESSION_TYPE=wayland`, and `gnome-shell --version` reports 50.1, satisfying the Wayland probe's GNOME major-version prerequisite.
- Safe current checks passed without launching a HUD, browser, compositor, or build: `verify-nex-identity-lock.mjs` (`NEX-ID-v1 FROZEN`), `verify-nex-visual.mjs` (structural parity), and 26 focused Python contract tests for the Wayland probe and cross-platform native evidence verifier. These checks validate provenance and fail-closed behavior; they are not native runtime homologation.
- The exact-SHA Linux desktop job for `c3b6c2e` passed GTK transparency contract checks, Wails desktop build, native launch/resource smoke, and packaging. Its smoke log explicitly says `session=x11`; it is not evidence from this host's real Wayland session. The NEX gate then rejected upload because manifest `reference_commit` is still `1b588fdf`.
- The existing Xvfb record remains limited to `PASS_XVFB_SMOKE_ONLY` on older SHA `3c94036f`. Its binary digest and both screenshot digests match the checked-in summary. It does not prove real Wayland transparency, focus, occlusion, or hotplug.
- Do not run `homologate-hud-native-wayland.py` during the active 72-hour soak. The probe starts a private GNOME Wayland compositor and HUD; the active soak itself runs `e2e-nex-soak.mjs` on `3c94036f`, and the closeout procedure explicitly defers compositor, browser, full-build, and broad-test work until the soak ends.
- After the soak, freeze and build one clean exact candidate, run the Wayland probe against its matching HUD binary, inspect the captured screenshots manually, then aggregate evidence. Keep `runtime_qa` and `hud_integration` blocked until their required evidence and exact-SHA owner approval exist.
