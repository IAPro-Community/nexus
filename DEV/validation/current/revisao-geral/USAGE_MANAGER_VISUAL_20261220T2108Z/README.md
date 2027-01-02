# Usage Manager visual E2E — local candidate

- Run: 2026-12-20, `node web/scripts/e2e-manager-reports.mjs`, exit 0.
- Branch: `release/v1.0.0`, source HEAD `dd2b591053e85891917fabc913f28ddd7b262667`; working tree dirty.
- Fixture: disposable SQLite database, synthetic verified accounts and local authenticated API.
- Result: create/edit/archive/restore/link flows, revision conflict/rebase, concurrent link, offline account, failed write, DB/history/CSV consistency; six desktop/mobile screenshots in PT-BR/EN/ES; axe reported zero violations; no browser console or unexpected request failures.
- These captures verify the current local tree only. They do not certify the immutable published SHA: visual provenance remains NO_GO while the required UI files are uncommitted.

`SHA256SUMS` records each image digest.
