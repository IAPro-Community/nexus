# Usage Manager — aggregate quality gate (2026-12-21)

## Result

`make quality` completed with exit code 0 on `release/v1.0.0` at base SHA `dd2b591053e85891917fabc913f28ddd7b262667`.

- Go: 91 packages (77 with tests, 14 without), 4,137 `=== RUN`, 3,222 `--- PASS`, 0 `--- FAIL`.
- Frontend Vitest: 197 files passed, 1,223 tests passed.
- Format check: Prettier and `gofmt` passed.
- ESLint, Stylelint, TypeScript, Go lint and version check passed; Go lint reported 0 issues.
- The standalone gates `make web-verify` (10/10), `npm --prefix web run check:styles`, `make security`, focused race tests and Manager E2E also passed; see `DEV/VERIFY.md`.

## Environment and root cause

The project GTK3 profile was used with `GO_TAGS=gtk3`, `GOFLAGS=-p=1` and the temporary GTK3 pkg-config sysroot at `/tmp/nexus-usage-builddeps-DOYPhU/sysroot`.

The first aggregate attempt inherited `NEXUS_REAL_HOME`. That variable has higher precedence than the temporary `AI_REAL_HOME` set by several tests. The contaminated run was terminated with exit 143 and excluded. Removing `NEXUS_REAL_HOME`, `USERPROFILE`, `AI_PROFILE`, `CODEX_HOME` and XDG directory overrides only from the test child process made the four affected packages pass; the complete aggregate then passed in the same clean child environment. No code workaround or test suppression was added.

The sanitized run log is `/tmp/nexus-usage-manager-quality-final-20261221T0114Z.log`.
