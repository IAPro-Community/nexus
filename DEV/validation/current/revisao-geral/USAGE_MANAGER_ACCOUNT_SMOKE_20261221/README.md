# Usage Manager — account smoke and local install (2026-12-21)

## Final local installation

- Installed atomically from the validated workspace into `/home/desenvolvedor/.local/bin` at `2026-12-21T00:53:10Z`.
- Nexus reports version `1.0.1`, build `2026-12-21T00:52:30Z`, commit `dd2b5910`.
- Installed executables match the workspace build byte for byte; `ldd` reports no unresolved dependency for CLI, Desktop, or HUD.
- Pre-install copies and the install manifest are preserved under `/tmp/nexus-usage-manager-preinstall-20261221T005046Z/`. No service was restarted and no shadow profile executable was touched.

| Artifact | Installed SHA-256 |
| --- | --- |
| `nexus` | `e9bed10472d7007ee34c5ed6283c32576acf94289f87500135d4c665bfcba510` |
| `nexus-desktop` | `7eb34fc0a9669f0aeb101e38fa61663914a2cec80984d217a95f9273806ca82d` |
| `nexus-hud` | `4ead407aa045b9a5bc308521659067ae2dba5058186565f592a5395d968e04a3` |

## Live account attempts

The user authorized use of any Nexus account. `nexus usage --refresh --json` returned exit 0 and the local account inventory had 19 usage records. Three Codex scopes were marked available by the refreshed projection. This projection did not prove that a launch was possible:

- `codex:balance` was refused because the selected profile already had an admission reservation.
- The other two quota-positive Codex profiles each reported an existing runtime from another generation. The reservation was not cleared and no session was stopped.
- A quota-positive Claude projection returned `NO DATA` and exit 8 when launched. The remaining Claude candidates were either also unconfirmed or had active sessions.
- The quota-positive AGY projection returned the launcher's unknown-quota failure (exit 8).
- The managed runtime count was 9 before and after these attempts. No attempt returned the smoke marker, and no successful post-install provider call is claimed.

An earlier, minimal ephemeral Codex balance smoke returned the exact marker before this final rebuild. That result belongs to the previous installed binary and is not evidence for this final build. These observations leave task 14 partial: no naturally exhausted quota and no same-session automatic continuation to a second account were available to verify. No existing reservation or runtime was changed.

## Safe retry condition

Repeat one minimal ephemeral prompt only after Nexus reports an unreserved, inactive account with provider-confirmed quota. Preserve the same-session context and verify the continuation without deliberately exhausting real credit. Keep account identifiers and credentials out of evidence.

## Quality-gate environment correction

The first `make quality` attempt inherited `NEXUS_REAL_HOME`. That variable takes precedence over `AI_REAL_HOME`, which the isolation fixtures set to temporary directories; several host-auth/isolation tests therefore resolved the real Nexus host home. I stopped that contaminated run (exit 143) and did not count it. With `NEXUS_REAL_HOME`, `USERPROFILE`, `AI_PROFILE`, `CODEX_HOME`, and XDG directory overrides removed only from the test child process, the four affected packages (`internal/core/security` and AGY/Claude/ZCode adapters) passed. The clean-environment aggregate completed with exit 0: 91 Go packages, 4,137 `RUN`, 3,222 `PASS`, 0 `FAIL`, plus 197 frontend files and 1,223 tests. Detailed report: `DEV/validation/current/revisao-geral/USAGE_MANAGER_QUALITY_20261221/README.md`.
