# NEX rig asset packaging validation

This directory keeps fixture-browser captures for the NEX rig build fix. The
`before/` captures were previously written under `web/DEV/`; they now live in
the project-level validation tree. The legacy `after/captures/` set is kept as
historical evidence; the strict-by-default rerun is `after/strict-default-20261225/`.

## Reproduction

```sh
NEXUS_E2E_ARTIFACTS_DIR="$PWD/DEV/validation/nex-rig-asset-fix/after/strict-default-20261225" \
  npm --prefix web run test:e2e:companion-lab
```

The companion lab now requires the rig by default. Set
`NEXUS_E2E_ALLOW_RIG_FALLBACK=1` only when deliberately diagnosing the atlas
fallback; that run cannot certify the rig.

The strict rerun passed with the rig required by default and reduced-motion
stillness checked from ambient. Its captures come from an isolated Playwright
fixture on dirty worktree `35f41b6c`; they do not certify a native Wails window,
final NEX identity approval, or a published SHA. The visual/native gates in the
project NEX contracts remain separate.

Capture hashes are recorded in [`SHA256SUMS`](SHA256SUMS).
