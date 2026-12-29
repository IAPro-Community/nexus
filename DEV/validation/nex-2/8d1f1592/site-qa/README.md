# Nexus-Site NEX QA — 2026-12-29

- Site code SHA: `c67c80fda9e0425dcaf1649d09634ad293374c2b`.
- Site evidence/docs HEAD: `f085087b6fa1d922c27cc2f5c2aad7ca36dab75f`.
- Toolchain: Node.js 22.23.4, Astro 7.5.4, Playwright 1.63.0.
- `npm ci`, `npm audit` (0 vulnerabilities), `npm run check:content`, production
  build, Pages build, `prepare-pages-preview.mjs`, `verify-pages-preview.mjs`
  passed.
- `scripts/visual-smoke.mjs`: 22 PT/EN checks, zero violations.
- `scripts/nex-hero-qa.mjs http://127.0.0.1:4321 all`: Chrome, Firefox and
  WebKit passed at 320/390/768/1024/1440 px; overflow zero; 11 behavior
  observations; reduced motion disabled animation; LCP 124/103/75 ms.
- `results.json` and `site-smoke-results.json` are the raw result files.
  Chrome captures at 320, 768 and 1440 px are included here. Full captures for
  all engines are in the Site repo at
  `DEV/validation/current/nex-hero-qa/captures/{chrome,firefox,webkit}/`.
- This evidence uses emulated browser viewports. Physical mobile, additional
  device/browser combinations and owner acceptance of this exact lab revision
  remain pending. The site publication mirror stays BLOCKED and public NEX is
  disabled.
