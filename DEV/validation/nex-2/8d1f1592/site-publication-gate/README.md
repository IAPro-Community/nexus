# Public NEX regression check — 2026-12-29

- Nexus-Site code SHA: `21b7f8e60e748c2d61e6e07064322e0ebcbd8b18`.
- Current UI-removal commit: `09e7321b31a59a220d5df4cdbfd7da495f17a414`.
- Follow-up noindex/asset-guard commit: `21b7f8e60e748c2d61e6e07064322e0ebcbd8b18`.
- Site mirror commit: `0caa70844cce1d87dcbeb2d4056ff59b10d59549`.
- Canonical Nexus manifest source SHA in the initial mirror: `5f0afbabed0ec82e4bd449873e5ca47ae620f0b6` (**invalid; no such commit exists**).
- Correct source commit: `5f0afbab3bb475aacf56fc7b62ac727de20f979f`; manifest Git blob: `88e6fa13b5db7276516b60cc5453fe17cfbf3afc`.
- Follow-up correction is in the Nexus-Site working tree: it stores a byte-for-byte canonical manifest snapshot, verifies its Git blob/SHA-256, compares all 11 mirrored gates/evidence/notes, and checks the pinned source commit/blob through a Nexus checkout in CI. Publication tests pass 11/11; built-output guard passes; `--require-ready` still fails because the release remains BLOCKED.

## Finding and correction

The pre-fix production HTML rendered the legacy `NexShowcase` from
`Base.astro` on both public homepages while the publication mirror was
`BLOCKED`. The existing source guard did not recognize that component or the
`/img/nex/nex-*.svg` assets. The component, its header anchor, and the four
derived SVG files were removed from public source and output.

The publication guard checks public Astro, CSS and script source and, after
the official `npm run build`, walks emitted HTML/CSS/JS for NEX sections,
components, identity markers, accessible art labels and asset paths. It
checks every public and built static file against SHA-256 values for the four
withdrawn SVGs, so a byte-for-byte copy is blocked even after renaming. It
also rejects any remaining file under `dist/img/nex`. The only demo outputs
excluded from public marker checks are the three documented lab routes and
their assets, and only while the associated HTML has a unique, active
`robots=noindex` meta in its `<head>`.

## Visual and interaction review

- Chrome screenshots: PT and EN at 320, 390, 768, 1024, 1280 and 1440 px.
- `after/*-home.png` shows the responsive header and home hero.
- `after/*-transition.png` shows the flow following `#como-escolher`, where
  removing the section must not leave a blank gap.
- `after/results.json` records zero horizontal overflow, no `#nex` section,
  no `/img/nex/` image, no NEX nav link and zero page errors at all 12
  locale/viewport combinations. The mobile/tablet menu opened and closed
  with Escape in PT and EN at 320, 390, 768 and 1024 px.
- The screenshots were opened and inspected at mobile, tablet and desktop
  sizes. The existing design system and surrounding sections remain intact.
- The broad `scripts/visual-smoke.mjs` run did not complete: Chrome closed
  during its long-form route pass. The focused regression capture above
  completed in all six locale/viewport combinations; the earlier 22-check
  smoke at the unchanged product code remains recorded in the NEX Site QA.

## Gates

- `npm run test:nex:publication`: 8/8 passed, including malformed/head-scope
  `noindex` probes, duplicate attributes, raw-text elements and retired asset
  digests.
- `npm run test:nex:turntable`: 3/3 passed.
- `npm run check:content`: passed.
- `npm run build`: passed; the post-build public-output guard reports clean.
- `NEXUS_PAGES_PREVIEW=true npm run build`,
  `node scripts/prepare-pages-preview.mjs` and
  `node scripts/verify-pages-preview.mjs`: passed; all 34 bilingual routes
  retain Pages-safe paths and both public homepages contain no blocked NEX.
- `node scripts/verify-nex-publication.mjs --require-ready` fails as expected:
  the joint HUD + Site release remains BLOCKED.

The SHA denylist detects byte-for-byte copies of the four withdrawn SVGs even
after a path or extension change. It is not a general image classifier; the
current source and built output were also reviewed through the recorded
homepage captures. The lab's NEX art remains in noindex routes and is not
approved for public publication by this evidence.

The noindex lab remains available for review. This correction closes the
public-homepage leak; it does not approve the current visual revision, certify
native runtime behavior or change release readiness.
