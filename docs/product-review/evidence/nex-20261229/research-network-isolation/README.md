# NEX browser research isolation

Evidence captured from source commit `ab6d27c2c808d2e504e1a53e26d5487fb13c911a` on 2026-12-29.

The Playwright Chromium run used the isolated local Core fixture and stubbed only `/api/v1/nex/research`. It exercised list, preview, cancel, preview, read, and comparison at 320, 390, 768, 1024, 1280, and 1440 px. The report records no blocked unexpected requests, no horizontal overflow, and 44 px controls through 820 px (32 px above that width). The preview and comparison captures are retained beside `report.json`; their SHA-256 hashes are in `manifest.json`.

This is synthetic UI and local integration evidence. The page URL and text are fixtures; the run does not use a real external page or production research endpoint and does not establish native Wails, cross-platform, or public-site homologation.

The final clean-worktree frontend gate passed with `npm --prefix web run verify`. Focused race tests passed for `internal/browsercontrol` and `internal/control/web`; focused `golangci-lint` and `go vet` passed for those packages. The full repository Go lint gate remains unverified in this host because the GTK 3 development package (`gtk+-3.0`) is unavailable. The global screenshot set was also recaptured on clean release SHA `f76598cdd0f5475673ba5e6ff5ef04392851ea57`; `make docs-verify` passed there.
