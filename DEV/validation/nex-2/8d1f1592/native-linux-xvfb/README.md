# NEX native Linux partial smoke — 2026-12-29

- Source SHA: `3c94036fc1f6e376a58285032b00dba68a0d0fc8`.
- Binary SHA-256: `1630855ce512231328989e8824d2d7f4fd5a323fd5acf5a45ec51b40c3afa82b`.
- Build tags: `production,gtk3`; isolated D-Bus and Xvfb 1440×900×24.
- Result: process and embedded Core started, initial window 160×160, click
  opened 440×620 panel with NEX visible, no critical GTK error, controlled stop
  exited cleanly. See `summary.json` and the two PNGs here.
- The initial capsule capture is black because Xvfb has no compositor. This is
  a partial functional smoke only; it does not certify transparency, Wayland,
  focus, occlusion, monitor hotplug, or Windows/macOS. The formal `runtime_qa`
  gate remains waived/blocked.
