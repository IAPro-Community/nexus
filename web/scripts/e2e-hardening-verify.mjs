#!/usr/bin/env node
import { spawn, spawnSync } from 'node:child_process';
import assert from 'node:assert/strict';
import { existsSync, mkdirSync, rmSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { tmpdir } from 'node:os';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright';
import AxeBuilder from '@axe-core/playwright';
import { ensureNexusBinary, fixtureFeatureEnvironment, nexusBinaryPath } from './e2e-platform.mjs';
import { cleanupIsolatedHosts, registerServerCleanup, terminateProcess } from './e2e-fixture.mjs';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const webDir = path.resolve(__dirname, '..');
const repoRoot = path.resolve(webDir, '..');
const binPath = nexusBinaryPath(repoRoot);
const screenshotDir = path.resolve(repoRoot, '.tempmediaStorage');

if (!existsSync(screenshotDir)) {
  mkdirSync(screenshotDir, { recursive: true });
}

console.log('=== Nexus E2E Hardening & Responsiveness Verification ===');
console.log('1. Rebuilding nexus binary from the current checkout...');
ensureNexusBinary(repoRoot);
assert.ok(existsSync(binPath), 'current-checkout nexus binary must exist after build');

async function main() {
  console.log('2. Starting Nexus Web Server on ephemeral port (--port 0)...');
  const isolatedDataDir =
    process.env.NEXUS_E2E_DATA_DIR || path.join(tmpdir(), `nexus-browser-e2e-${process.pid}`);
  const isolatedProjectPath =
    process.env.NEXUS_E2E_PROJECT_PATH || path.join(isolatedDataDir, 'project');
  if (!process.env.NEXUS_E2E_DATA_DIR) rmSync(isolatedDataDir, { recursive: true, force: true });
  mkdirSync(isolatedProjectPath, { recursive: true });
  if (!existsSync(path.join(isolatedProjectPath, '.git'))) {
    const gitInit = spawnSync('git', ['init', '-q', isolatedProjectPath], { encoding: 'utf8' });
    assert.equal(gitInit.status, 0, `browser E2E fixture git init failed: ${gitInit.stderr || ''}`);
  }
  const serverEnv = {
    ...fixtureFeatureEnvironment(process.env),
    NEXUS_DATA_DIR: isolatedDataDir,
    NEXUS_CONFIG_DIR: path.join(isolatedDataDir, 'config'),
    NEXUS_STATE_DIR: path.join(isolatedDataDir, 'state'),
    AI_MANAGER_DATA_DIR: isolatedDataDir,
    NEXUS_E2E_PROJECT_PATH: isolatedProjectPath,
  };
  let serverOutput = '';
  const server = spawn(binPath, ['web', '--port', '0', '--listen', '127.0.0.1', '--no-open'], {
    cwd: repoRoot,
    detached: true,
    stdio: ['ignore', 'pipe', 'pipe'],
    env: serverEnv,
  });
  registerServerCleanup(server, () => cleanupIsolatedHosts(serverEnv, binPath));

  let bootstrapUrl = '';
  let urlResolved = false;
  const portPromise = new Promise((resolve, reject) => {
    const timer = setTimeout(() => {
      clearInterval(poll);
      reject(new Error('Timed out waiting for server bootstrap URL (12s)'));
    }, 12000);

    // The CLI intentionally prints only the public URL. The one-time bootstrap
    // token is persisted in the local listen state and exposed through the
    // authenticated `nexus web url` command, so tests must resolve it there
    // instead of requiring the server to echo secrets to stdout.
    const resolveFromListenState = () => {
      const result = spawnSync(binPath, ['web', 'url'], {
        cwd: repoRoot,
        encoding: 'utf8',
        timeout: 1000,
        env: serverEnv,
      });
      const candidate = String(result.stdout || '').trim();
      if (!/#nexus_bootstrap=[a-f0-9]+$/i.test(candidate)) return false;
      clearTimeout(timer);
      clearInterval(poll);
      bootstrapUrl = candidate;
      urlResolved = true;
      resolve(candidate);
      return true;
    };

    const poll = setInterval(() => {
      if (!urlResolved) resolveFromListenState();
    }, 100);

    let output = '';
    server.stdout.on('data', (chunk) => {
      output += chunk.toString();
      serverOutput += chunk.toString();
      const match = output.match(/Bootstrap:\s*(http:\/\/127\.0\.0\.1:\d+\/\?token=[a-f0-9]+)/i);
      if (match && !urlResolved) {
        // Do NOT resolve from stdout alone — it lacks the #nexus_bootstrap
        // hash fragment that initSession() needs. Wait for `nexus web url`
        // to provide the full URL with the bootstrap token.
        console.log(
          `  (stdout bootstrap URL detected, waiting for nexus web url for hash token...)`,
        );
      }
    });

    server.stderr.on('data', (chunk) => {
      output += chunk.toString();
      serverOutput += chunk.toString();
    });

    server.on('exit', (code) => {
      clearTimeout(timer);
      clearInterval(poll);
      reject(new Error(`Server exited prematurely with code ${code}. Output:\n${output}`));
    });
  });

  let browser;
  let context;
  let page;
  const consoleErrors = [];
  const requestFailures = [];
  const responses = [];
  const pageErrors = [];

  try {
    await portPromise;
    const redactedBootstrapUrl = bootstrapUrl.replace(
      /#nexus_bootstrap=[a-f0-9]+/i,
      '#nexus_bootstrap=[REDACTED]',
    );
    console.log(`Server bound successfully! Bootstrap URL: ${redactedBootstrapUrl}`);

    console.log('3. Launching headless browser...');
    const browserExecutable =
      process.env.PLAYWRIGHT_EXECUTABLE_PATH ||
      (process.platform === 'win32'
        ? 'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe'
        : existsSync('/usr/bin/google-chrome')
          ? '/usr/bin/google-chrome'
          : undefined);
    browser = await chromium.launch({
      executablePath:
        browserExecutable && existsSync(browserExecutable) ? browserExecutable : undefined,
      headless: true,
      args: ['--no-sandbox', '--disable-setuid-sandbox', '--disable-dev-shm-usage'],
    });

    const viewports = [
      { width: 320, height: 568, name: 'mobile-se' },
      { width: 390, height: 844, name: 'mobile-iphone' },
      { width: 768, height: 1024, name: 'tablet' },
      { width: 1024, height: 768, name: 'laptop-compact' },
      { width: 1280, height: 800, name: 'laptop-regression' },
      { width: 1366, height: 768, name: 'laptop-risk' },
      { width: 1440, height: 900, name: 'desktop' },
    ];

    context = await browser.newContext();
    page = await context.newPage();
    // Deterministic clean onboarding/layout state (no timeout-driven residue).
    await context.addInitScript(() => {
      try {
        window.localStorage.clear();
        window.sessionStorage.clear();
        // The first-run guide opens by itself and would cover the controls under test.
        window.localStorage.setItem('iapro:welcome:v1:seen', '1');
      } catch (_) {
        /* ignore quota/security errors in headless */
      }
    });
    page.on('pageerror', (error) => pageErrors.push(String(error?.message || error)));
    page.on('console', (message) => {
      if (message.type() === 'error') consoleErrors.push(message.text());
    });
    page.on('requestfailed', (request) => {
      requestFailures.push(
        `${request.method()} ${request.url()} → ${request.failure()?.errorText || 'unknown'}`,
      );
    });
    page.on('response', (response) => {
      if (response.url().includes('/api/'))
        responses.push(`${response.status()} ${response.url()}`);
    });
    const authenticatedProjects = page.waitForResponse(
      (response) =>
        new URL(response.url()).pathname === '/api/v1/projects' && response.status() === 200,
      { timeout: 30000 },
    );
    // If navigation or the bootstrap asserts below throw before the await,
    // this promise would otherwise reject unhandled after the context closes.
    authenticatedProjects.catch(() => {
      // Rejection surfaces at the await below; this only marks it handled.
    });

    console.log(`Navigating to ${redactedBootstrapUrl}...`);
    const mainResponse = await page.goto(bootstrapUrl, {
      waitUntil: 'domcontentloaded',
      timeout: 15000,
    });
    assert.ok(mainResponse, 'bootstrap navigation must return a main response');
    assert.ok(mainResponse.ok(), `bootstrap navigation returned HTTP ${mainResponse.status()}`);
    await page.waitForFunction(
      () => document.readyState === 'interactive' || document.readyState === 'complete',
    );
    // The fragment bootstrap is exchanged asynchronously by the app after
    // document readiness. Wait for the authenticated browser request before
    // making fixture requests through Playwright's shared cookie context.
    await authenticatedProjects;
    // A clean data directory legitimately opens the global Project Hub. Seed
    // one project through the authenticated API, then exercise the real shell.
    const apiOrigin = new URL(bootstrapUrl).origin;
    const projectsResponse = await context.request.get(`${apiOrigin}/api/v1/projects`);
    assert.equal(projectsResponse.status(), 200, 'project list must be available after bootstrap');
    let projects = await projectsResponse.json();
    if (!Array.isArray(projects) || projects.length === 0) {
      console.log(
        '3.1. Testing Project Hub error layout at the Windows WebView minimum viewport...',
      );
      await page.setViewportSize({ width: 775, height: 483 });
      const createCard = page.getByTestId('project-hub-create');
      // Cold fixture boot (fragment exchange + provider/usage sync) lands the
      // hub at ~5.5s on this suite's shared runner; 5s was tighter than real.
      await createCard.waitFor({ state: 'visible', timeout: 15000 });
      const projectHubRoot = page.getByTestId('project-hub-root');
      const initialLayout = await projectHubRoot.evaluate((root) => ({
        headlineTop: root.querySelector('h1')?.getBoundingClientRect().top ?? -1,
        createBottom:
          root.querySelector('[data-testid="project-hub-create"]')?.getBoundingClientRect()
            .bottom ?? -1,
        scrollHeight: root.scrollHeight,
        clientHeight: root.clientHeight,
      }));
      assert.ok(
        initialLayout.headlineTop >= 0 && initialLayout.headlineTop < 483,
        'Project Hub must open with its headline visible at 775x483: ' +
          JSON.stringify(initialLayout),
      );
      assert.ok(
        initialLayout.createBottom <= 483,
        'Project Hub create form must fit at 775x483: ' + JSON.stringify(initialLayout),
      );
      assert.ok(
        initialLayout.scrollHeight > initialLayout.clientHeight,
        'Project Hub must provide internal scrolling at 775x483: ' + JSON.stringify(initialLayout),
      );
      const projectCreationRoute = '**/api/v1/projects';
      await page.route(projectCreationRoute, async (route) => {
        if (route.request().method() === 'POST') {
          await route.fulfill({
            status: 403,
            contentType: 'application/json',
            body: JSON.stringify({ error: 'invalid origin' }),
          });
          return;
        }
        await route.continue();
      });
      const projectInputs = createCard.locator('.nx-input');
      const projectPathPlaceholder = await projectInputs.nth(0).getAttribute('placeholder');
      const browserUserAgent = await page.evaluate(() => navigator.userAgent.toLowerCase());
      const expectedPathPattern = browserUserAgent.includes('windows')
        ? /^[a-z]:\\/i
        : browserUserAgent.includes('macintosh') || browserUserAgent.includes('mac os')
          ? /^\/Users\//
          : /^\/home\//;
      assert.match(
        projectPathPlaceholder || '',
        expectedPathPattern,
        'Repository placeholder must use the current OS path convention',
      );
      await projectInputs.nth(0).fill(isolatedProjectPath);
      await projectInputs.nth(1).fill('Browser E2E Fixture');
      await createCard.locator('button[data-tone="brand"]').click();
      const creationError = createCard.getByRole('alert');
      await creationError.waitFor({ state: 'visible', timeout: 5000 });
      assert.equal(await creationError.innerText(), 'invalid origin');
      await projectHubRoot.evaluate((root) => {
        root.scrollTop = 0;
      });
      const projectHubLayout = await createCard.evaluate((card) => {
        const submit = card.querySelector('button[data-tone="brand"]');
        const textNode = Array.from(submit?.childNodes || []).find(
          (node) => node.nodeType === Node.TEXT_NODE && node.textContent?.trim(),
        );
        const range = document.createRange();
        if (textNode) range.selectNodeContents(textNode);
        const error = card.querySelector('[role="alert"]');
        const root = card.closest('[data-testid="project-hub-root"]');
        const headline = root?.querySelector('h1');
        const readiness = root?.querySelector('[data-testid="project-hub-readiness"]');
        const readinessCopy = {
          exists: Boolean(readiness),
          status: readiness?.querySelector('[role="status"]')?.textContent?.trim() || '',
          hasRecheck: [...(readiness?.querySelectorAll('button') || [])].some((button) =>
            /verificar novamente|check again|recheck/i.test(button.textContent || ''),
          ),
        };
        return {
          cardWidth: card.getBoundingClientRect().width,
          cardBottom: card.getBoundingClientRect().bottom,
          buttonTextLines: range.getClientRects().length,
          errorWidth: error?.getBoundingClientRect().width || 0,
          rootClientHeight: root?.clientHeight || 0,
          rootScrollHeight: root?.scrollHeight || 0,
          rootClientWidth: root?.clientWidth || 0,
          rootScrollWidth: root?.scrollWidth || 0,
          headlineTop: headline?.getBoundingClientRect().top ?? -1,
          readinessCopy,
        };
      });
      assert.equal(
        projectHubLayout.buttonTextLines,
        1,
        'Add Project label must remain on one line at 775px',
      );
      assert.ok(
        projectHubLayout.errorWidth >= projectHubLayout.cardWidth - 48,
        `Project Hub error must use the form width: ${JSON.stringify(projectHubLayout)}`,
      );
      assert.ok(
        projectHubLayout.cardBottom <= 483,
        'Project Hub form including origin error must fit at 775x483: ' +
          JSON.stringify(projectHubLayout),
      );
      assert.ok(
        projectHubLayout.headlineTop >= 0 && projectHubLayout.headlineTop < 483,
        'Project Hub headline must not be clipped at the top: ' + JSON.stringify(projectHubLayout),
      );
      assert.ok(
        projectHubLayout.rootScrollHeight > projectHubLayout.rootClientHeight,
        'Project Hub must scroll vertically when content exceeds 483px: ' +
          JSON.stringify(projectHubLayout),
      );
      assert.ok(
        projectHubLayout.rootScrollWidth <= projectHubLayout.rootClientWidth,
        'Project Hub must not overflow horizontally: ' + JSON.stringify(projectHubLayout),
      );
      // Starter templates were intentionally removed because they did not
      // scaffold projects or select real directories. The actual first-run
      // contract is an actionable, readable environment readiness assessment.
      assert.ok(
        projectHubLayout.readinessCopy.exists && projectHubLayout.readinessCopy.status.length > 0,
        'Project Hub must explain real first-run environment readiness: ' +
          JSON.stringify(projectHubLayout.readinessCopy),
      );
      assert.ok(
        projectHubLayout.readinessCopy.hasRecheck,
        'Project Hub must allow retrying real provider detection',
      );
      const readinessPanel = page.getByTestId('project-hub-readiness');
      // The panel grows when provider detection finishes, which can happen between
      // the scroll and the measurement. Scroll again until it fits or time runs out.
      const readinessDeadline = Date.now() + 10000;
      let readinessBounds;
      let readinessReachable = false;
      do {
        await readinessPanel.scrollIntoViewIfNeeded();
        readinessBounds = await readinessPanel.boundingBox();
        readinessReachable = Boolean(
          readinessBounds &&
          readinessBounds.y >= 0 &&
          readinessBounds.y + readinessBounds.height <= 484,
        );
        if (!readinessReachable) await page.waitForTimeout(100);
      } while (!readinessReachable && Date.now() < readinessDeadline);
      assert.ok(
        readinessReachable,
        'Environment readiness must be reachable in the scrollable Project Hub: ' +
          JSON.stringify(readinessBounds),
      );
      await page.getByTestId('project-hub-root').evaluate((root) => {
        root.scrollTop = 0;
      });
      await page.screenshot({
        path: path.join(screenshotDir, 'e2e_project_hub_error_775x483.png'),
      });
      await page.unroute(projectCreationRoute);
      await page.setViewportSize({ width: 1280, height: 800 });
      console.log('  ✓ Error spans the form and Add Project stays on one line');

      const browserCreateResponse = page.waitForResponse(
        (response) =>
          new URL(response.url()).pathname === '/api/v1/projects' &&
          response.request().method() === 'POST',
        { timeout: 10000 },
      );
      browserCreateResponse.catch(() => {});
      await createCard.locator('button[data-tone="brand"]').click();
      const createResponse = await browserCreateResponse;
      assert.equal(
        createResponse.status(),
        201,
        `Wails-origin browser create must succeed, received HTTP ${createResponse.status()}`,
      );
      projects = [await createResponse.json()];
    }
    const project = projects[0];
    assert.ok(project?.id, 'browser E2E fixture project must have an id');
    const shellUrl = new URL(`/p/${encodeURIComponent(project.id)}/overview`, apiOrigin);
    await page.goto(shellUrl.toString(), { waitUntil: 'domcontentloaded', timeout: 15000 });
    try {
      await page.waitForSelector('.nx-os-shell', { timeout: 30000 });
    } catch (error) {
      const pageState = await page
        .evaluate(() => ({
          readyState: document.readyState,
          title: document.title,
          bodyText: document.body?.innerText.slice(0, 500) || '',
          rootElements: Array.from(document.body?.children || []).map((element) => ({
            tag: element.tagName,
            className: typeof element.className === 'string' ? element.className : '',
          })),
        }))
        .catch((diagnosticError) => ({ diagnosticError: String(diagnosticError) }));
      console.error(
        'Workspace shell did not mount after project navigation: ' +
          JSON.stringify({
            url: page.url(),
            pageState,
            pageErrors: pageErrors.slice(-10),
            consoleErrors: consoleErrors.slice(-10),
            requestFailures: requestFailures.slice(-10),
            apiResponses: responses.slice(-10),
          }),
      );
      throw error;
    }

    console.log('3.1. Testing Overview → Terminal tab persistence...');
    const overviewProductTab = page.locator('.nx-workspace-tab[data-kind="overview"]').first();
    const terminalsProductTab = page.locator('.nx-workspace-tab[data-kind="terminals"]').first();
    await overviewProductTab.waitFor({ state: 'visible', timeout: 10000 });
    await terminalsProductTab.waitFor({ state: 'visible', timeout: 10000 });
    await overviewProductTab.click();
    await page.waitForFunction(
      () =>
        document
          .querySelector('.nx-workspace-tab[data-kind="overview"]')
          ?.getAttribute('aria-selected') === 'true',
    );
    await page.waitForSelector('[aria-labelledby="overview-resume-title"]', { timeout: 10000 });
    assert.ok(
      await page.locator('#overview-resume-title').isVisible(),
      'Overview must expose the Resume-first panel',
    );
    assert.match(
      new URL(page.url()).pathname,
      /\/overview$/,
      'Overview tab must own the overview route',
    );
    await terminalsProductTab.click();
    await page.waitForFunction(
      () =>
        document
          .querySelector('.nx-workspace-tab[data-kind="terminals"]')
          ?.getAttribute('aria-selected') === 'true',
    );
    assert.match(
      new URL(page.url()).pathname,
      /\/terminals$/,
      'Terminal tab must own the terminals route',
    );
    await page.waitForFunction(
      () =>
        document
          .querySelector('.nx-workspace-tab[data-kind="terminals"]')
          ?.getAttribute('aria-selected') === 'true',
      undefined,
      { timeout: 5000 },
    );
    assert.equal(
      await terminalsProductTab.getAttribute('aria-selected'),
      'true',
      'Terminal must remain active after persisted layout synchronization',
    );
    assert.equal(
      pageErrors.some((message) => /dimensions|Viewport\._innerRefresh/i.test(message)),
      false,
      `Terminal tab must not raise xterm viewport errors: ${pageErrors.join(' | ')}`,
    );

    // ANSI foreground/background pairs are emitted by the user's shell inside
    // xterm and are not Nexus-owned UI styling. Keep the terminal in the
    // interaction assertions below, but exclude its arbitrary output from the
    // product chrome contrast audit.
    const axeResults = await new AxeBuilder({ page }).exclude('.xterm').analyze();
    const seriousViolations = axeResults.violations.filter((violation) =>
      ['serious', 'critical'].includes(violation.impact),
    );
    if (seriousViolations.length > 0) console.error(JSON.stringify(seriousViolations, null, 2));
    assert.equal(
      seriousViolations.length,
      0,
      `critical/serious accessibility violations: ${seriousViolations.map((item) => item.id).join(', ')}`,
    );
    const minorViolations = axeResults.violations.filter(
      (violation) => !['serious', 'critical'].includes(violation.impact),
    );
    if (minorViolations.length > 0) {
      console.warn(
        `  ⚠ Axe non-blocking findings: ${minorViolations
          .map(
            (item) =>
              `${item.id} (${item.impact || 'unknown'}) ${item.nodes
                .map((node) => node.target.join(' '))
                .join(', ')}`,
          )
          .join(', ')}`,
      );
    }
    console.log(
      `  ✓ Axe accessibility scan passed (${axeResults.violations.length} minor violations)`,
    );
    console.log('4. Testing semantic global deep-links...');
    const routeUrl = (pathname) => {
      const url = new URL(pathname, bootstrapUrl);
      // Bootstrap authentication is carried by the one-time URL token in this
      // headless smoke test. Preserve it while exercising deep links.
      url.search = new URL(bootstrapUrl).search;
      return url;
    };
    const updatesUrl = routeUrl('/updates');
    await page.goto(updatesUrl.toString(), { waitUntil: 'domcontentloaded', timeout: 15000 });
    await page.locator('#settings-panel').waitFor({ state: 'visible', timeout: 10000 });
    assert.equal(
      new URL(page.url()).pathname,
      '/updates',
      'updates deep-link must remain canonical',
    );
    const welcomeUrl = routeUrl('/welcome');
    await page.goto(welcomeUrl.toString(), { waitUntil: 'domcontentloaded', timeout: 15000 });
    await page
      .locator('.nx-tour-layer, .nx-welcome-modal')
      .first()
      .waitFor({ state: 'visible', timeout: 10000 });
    assert.equal(
      new URL(page.url()).pathname,
      '/welcome',
      'welcome deep-link must remain canonical',
    );
    await page.goBack({ waitUntil: 'domcontentloaded' });
    assert.equal(
      new URL(page.url()).pathname,
      '/updates',
      'browser back must restore previous semantic route',
    );
    await page.goForward({ waitUntil: 'domcontentloaded' });
    assert.equal(
      new URL(page.url()).pathname,
      '/welcome',
      'browser forward must restore deep-link',
    );
    // Return to the project shell route instead of the bare root: the root
    // route redirects to the Project Hub whenever no project is selected, and
    // the Project Hub does not mount the workspace shell. Re-presenting the
    // bootstrap URL would also re-exchange the one-time bootstrap token for a
    // fresh session, which drops the selected-project state. The deep-link
    // assertions above already proved the bootstrap session is authenticated.
    await page.goto(shellUrl.toString(), { waitUntil: 'domcontentloaded', timeout: 15000 });
    await page.waitForSelector('.nx-os-shell', { timeout: 30000 });

    console.log('5. Testing Breakpoints and Create Menu Button...');
    for (const vp of viewports) {
      await page.setViewportSize({ width: vp.width, height: vp.height });
      // Wait for shell to remain mounted after viewport change (deterministic).
      await page.waitForSelector('.nx-os-shell', { state: 'visible', timeout: 5000 });
      // Crossing the phone breakpoint slides the side menu out; measure after it settles.
      await page.evaluate(async () => {
        const rail = document.querySelector('.nx-project-rail');
        await Promise.allSettled((rail?.getAnimations() ?? []).map((motion) => motion.finished));
      });

      const createBtn = page.locator('[data-testid="topbar-create-menu-btn"]').first();
      await createBtn.waitFor({ state: 'visible', timeout: 5000 });
      assert.equal(
        await createBtn.isVisible(),
        true,
        `Create menu button must be visible at ${vp.width}x${vp.height}`,
      );

      const box = await createBtn.boundingBox();
      assert.ok(box, `Create menu button must have bounding box at ${vp.width}px`);
      assert.ok(
        box.width >= 30,
        `Create menu button width (${box.width}) must be >= 30 at ${vp.width}px`,
      );
      assert.ok(
        box.height >= 26,
        `Create menu button height (${box.height}) must be >= 26 at ${vp.width}px`,
      );

      // Verifica ausência física de sobreposição (elementFromPoint)
      const elementAtPoint = await page.evaluate(
        ({ x, y }) => {
          const el = document.elementFromPoint(x, y);
          const describe = (node) =>
            node
              ? {
                  tag: node.tagName,
                  className: typeof node.className === 'string' ? node.className : null,
                  testId: node.getAttribute('data-testid'),
                  id: node.id || null,
                  rect: (() => {
                    const rect = node.getBoundingClientRect();
                    return { x: rect.x, y: rect.y, width: rect.width, height: rect.height };
                  })(),
                  zIndex: getComputedStyle(node).zIndex,
                  pointerEvents: getComputedStyle(node).pointerEvents,
                  position: getComputedStyle(node).position,
                }
              : null;
          const button = document.querySelector('[data-testid="topbar-create-menu-btn"]');
          const layers = document.elementsFromPoint(x, y);
          return {
            // Chromium may report a positioned ancestor as the hit-test target
            // for a static descendant. Reject only unrelated overlay siblings.
            matches: Boolean(
              button &&
              layers.every(
                (layer) => layer === button || layer.contains(button) || button.contains(layer),
              ),
            ),
            button: describe(document.querySelector('[data-testid="topbar-create-menu-btn"]')),
            ancestors: (() => {
              const out = [];
              let node = document.querySelector('[data-testid="topbar-create-menu-btn"]');
              while (node && out.length < 6) {
                const style = getComputedStyle(node);
                const rect = node.getBoundingClientRect();
                out.push({
                  tag: node.tagName,
                  className: typeof node.className === 'string' ? node.className : null,
                  rect: { x: rect.x, y: rect.y, width: rect.width, height: rect.height },
                  pointerEvents: style.pointerEvents,
                  transform: style.transform,
                  opacity: style.opacity,
                  visibility: style.visibility,
                });
                node = node.parentElement;
              }
              return out;
            })(),
            topmost: describe(el),
            layers: layers.slice(0, 8).map(describe),
            point: { x, y },
            scroll: { x: window.scrollX, y: window.scrollY },
          };
        },
        { x: box.x + box.width / 2, y: box.y + box.height / 2 },
      );
      assert.equal(
        elementAtPoint.matches,
        true,
        `Create menu button must be topmost element at ${vp.width}px: ${JSON.stringify(elementAtPoint)}`,
      );

      // Bilateral guard (topbar overlap regression): when the update
      // indicator is present it must also own its own center point, and the
      // two controls must not intersect. Geometry is dumped on failure so
      // the next overlap (if any) is diagnosable from CI artifacts alone.
      const updateBtn = page.locator('.nx-update-indicator').first();
      if ((await updateBtn.count()) > 0 && (await updateBtn.isVisible())) {
        const updateBox = await updateBtn.boundingBox();
        assert.ok(updateBox, `Update indicator must have bounding box at ${vp.width}px`);
        const updateHit = await page.evaluate(
          ({ x, y }) => {
            const el = document.elementFromPoint(x, y);
            if (!el) return null;
            return {
              inside: Boolean(el.closest?.('.nx-update-indicator')),
              tag: el.tagName,
              className: typeof el.className === 'string' ? el.className : null,
            };
          },
          { x: updateBox.x + updateBox.width / 2, y: updateBox.y + updateBox.height / 2 },
        );
        assert.ok(
          updateHit?.inside,
          `Update indicator must own its center at ${vp.width}px (hit: ${JSON.stringify(updateHit)}, update: ${JSON.stringify(updateBox)}, create: ${JSON.stringify(box)})`,
        );
        const disjoint =
          updateBox.x >= box.x + box.width - 1 || box.x >= updateBox.x + updateBox.width - 1;
        assert.ok(
          disjoint,
          `Create button and update indicator must not intersect at ${vp.width}px (create: ${JSON.stringify(box)}, update: ${JSON.stringify(updateBox)})`,
        );
      }

      const shotPath = path.join(screenshotDir, `e2e_bp_${vp.width}.png`);
      await page.screenshot({ path: shotPath });
      console.log(
        `  ✓ Breakpoint ${vp.width}x${vp.height} verified (Zero obstruction, shot: ${shotPath})`,
      );
    }

    console.log('5.1 Testing shared Radix menus...');
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.waitForSelector('.nx-os-shell', { state: 'visible', timeout: 5000 });

    const createMenuTrigger = page.locator('[data-testid="topbar-create-menu-btn"]').first();
    await createMenuTrigger.click();
    const createMenu = page.locator('.nx-create-menu__panel').first();
    await createMenu.waitFor({ state: 'visible', timeout: 5000 });
    assert.equal(
      await createMenu.getAttribute('role'),
      'menu',
      'Create menu must expose menu semantics',
    );
    assert.equal(
      await createMenuTrigger.getAttribute('aria-expanded'),
      'true',
      'Create menu trigger must expose expanded state',
    );
    assert.ok(
      (await createMenu.getByRole('menuitem').count()) >= 1,
      'Create menu must expose at least one actionable menu item',
    );
    await page.keyboard.press('Escape');
    await createMenu.waitFor({ state: 'hidden', timeout: 5000 });
    assert.equal(
      await createMenuTrigger.getAttribute('aria-expanded'),
      'false',
      'Escape must close create menu and restore collapsed state',
    );
    await page.waitForFunction(
      () => document.activeElement?.getAttribute('data-testid') === 'topbar-create-menu-btn',
      undefined,
      { timeout: 250 },
    );
    assert.equal(
      await page.evaluate(
        () => document.activeElement?.getAttribute('data-testid') === 'topbar-create-menu-btn',
      ),
      true,
      'Create menu Escape must restore focus to its trigger',
    );

    const terminalsTab = page.locator('.nx-workspace-tab[data-kind="terminals"]').first();
    await terminalsTab.waitFor({ state: 'visible', timeout: 5000 });
    await terminalsTab.click();
    const windowsMode = page.getByRole('radio', { name: /^(Janelas|Windows)$/ }).first();
    await windowsMode.waitFor({ state: 'visible', timeout: 5000 });
    await windowsMode.click();

    // Arranging windows is only offered once there is a window.
    await page
      .getByRole('button', { name: /^(Novo terminal|New terminal)$/ })
      .first()
      .click();
    const arrangeTrigger = page.locator('.nx-arrange-menu__trigger').first();
    await arrangeTrigger.waitFor({ state: 'visible', timeout: 5000 });
    await arrangeTrigger.click();
    const arrangeMenu = page.locator('.nx-arrange-menu__panel').first();
    await arrangeMenu.waitFor({ state: 'visible', timeout: 5000 });
    assert.equal(
      await arrangeMenu.getAttribute('role'),
      'menu',
      'Arrange menu must expose menu semantics',
    );
    assert.ok(
      (await arrangeMenu.getByRole('menuitemradio').count()) >= 1,
      'Arrange menu must expose radio menu items',
    );
    await page.keyboard.press('Escape');
    await arrangeMenu.waitFor({ state: 'hidden', timeout: 5000 });
    assert.equal(
      await arrangeTrigger.getAttribute('aria-expanded'),
      'false',
      'Escape must close arrange menu',
    );
    // Radix restores trigger focus asynchronously after the panel unmounts;
    // grant the same short grace window the Create menu assertion uses.
    await page.waitForFunction(
      () => document.activeElement?.classList.contains('nx-arrange-menu__trigger'),
      undefined,
      { timeout: 250 },
    );
    assert.equal(
      await page.evaluate(() =>
        document.activeElement?.classList.contains('nx-arrange-menu__trigger'),
      ),
      true,
      'Arrange menu Escape must restore focus to its trigger',
    );
    console.log('  ✓ Shared Radix menus open, expose semantics and close with Escape');

    console.log('6. Testing Settings sections, themes and Density Delta...');
    await page.setViewportSize({ width: 1280, height: 800 });
    const settingsBtn = page
      .locator('.nx-project-rail')
      .getByRole('button', { name: /^(configurações|settings|ajustes)$/i });
    await settingsBtn.waitFor({ state: 'visible', timeout: 5000 });
    await settingsBtn.click();

    const settingsTab = page.locator('.nx-workspace-tab[data-kind="settings"]').first();
    await settingsTab.waitFor({ state: 'visible', timeout: 5000 });
    await settingsTab.click();
    await page.waitForFunction(
      () =>
        document
          .querySelector('.nx-workspace-tab[data-kind="settings"]')
          ?.getAttribute('aria-selected') === 'true',
    );

    const settingsTabs = page.locator('[id^="settings-tab-"]');
    assert.ok((await settingsTabs.count()) >= 5, 'Settings must expose its section tabs');
    for (let i = 0; i < (await settingsTabs.count()); i += 1) {
      const tab = settingsTabs.nth(i);
      assert.ok(await tab.getAttribute('aria-controls'), `settings tab ${i} must control a panel`);
      assert.ok(await tab.getAttribute('id'), `settings tab ${i} must have a stable id`);
    }
    await settingsTabs.first().focus();
    assert.equal(
      await page.evaluate(() => document.activeElement?.getAttribute('role')),
      'tab',
      'keyboard focus must land on a settings tab',
    );
    await page.keyboard.press('ArrowRight');
    assert.equal(
      await page.evaluate(() => document.activeElement?.getAttribute('role')),
      'tab',
      'arrow navigation must remain within settings tabs',
    );
    await settingsTabs.first().click();
    await page.waitForFunction(
      () =>
        document.querySelector('[id^="settings-tab-"]')?.getAttribute('aria-selected') === 'true',
    );

    await page.locator('#settings-tab-features').click();
    const featureSwitches = page.locator('[data-tour="feature-switches"]');
    await featureSwitches.waitFor({ state: 'visible', timeout: 5000 });
    const featureControls = featureSwitches.locator('[role="switch"]');
    assert.equal(await featureControls.count(), 10, 'Settings must show the registered features');
    assert.equal(
      await featureControls.evaluateAll((controls) => controls.every((control) => control.disabled)),
      true,
      'environment-controlled features must stay read-only in this E2E fixture',
    );
    const featuresShot = path.join(screenshotDir, 'e2e_features.png');
    await page.screenshot({ path: featuresShot });
    console.log(`  ✓ Feature settings render and respect environment locks (shot: ${featuresShot})`);

    // Temas: quatro à vista e todos sob demanda, com miniatura das cores.
    await page.locator('#settings-tab-appearance').click();
    const themeOptions = page.locator('[data-theme-option]');
    await themeOptions.first().waitFor({ state: 'visible', timeout: 15000 });
    const featured = await themeOptions.count();
    await page.getByRole('button', { name: /Ver todos os temas|See all themes/i }).click();
    assert.ok((await themeOptions.count()) > featured, 'All themes must be one click away');
    const themeRadio = themeOptions.first();
    assert.equal(
      await themeRadio.locator('[aria-hidden="true"]').count(),
      1,
      'Theme radio must display a color preview',
    );

    const themeChoiceGroups = page.locator('.nx-choice-group:visible', {
      has: page.locator('[data-theme-option]'),
    });
    const themeRovingState = await themeChoiceGroups.evaluateAll((groups) =>
      groups.map((group) => {
        const radios = [...group.querySelectorAll('button[role="radio"]:not(:disabled)')];
        return {
          radios: radios.length,
          tabbable: radios.filter((radio) => radio.tabIndex === 0).length,
        };
      }),
    );
    assert.ok(themeRovingState.length >= 1, 'At least one theme ChoiceGroup must be visible');
    for (const state of themeRovingState) {
      assert.ok(state.radios >= 1, 'Visible theme ChoiceGroup must expose radio options');
      assert.equal(state.tabbable, 1, 'Each ChoiceGroup must expose exactly one tabbable radio');
    }

    await themeRadio.focus();
    await page.keyboard.press('ArrowRight');
    assert.equal(
      await page.evaluate(() => document.activeElement?.getAttribute('role')),
      'radio',
      'arrow navigation must keep focus inside the theme choice group',
    );
    assert.equal(
      await page.evaluate(() => document.activeElement?.getAttribute('aria-checked')),
      'true',
      'arrow navigation must select the focused theme option',
    );
    await page.keyboard.press('ArrowLeft');

    // Validação Quantitativa de Densidade (Compact vs Comfortable)
    const card = page.locator('#settings-panel section').nth(1);
    const densityCompBtn = page
      .locator('button:has-text("Compacta"), button:has-text("Compact")')
      .first();
    const densityComfBtn = page
      .locator('button:has-text("Confortável"), button:has-text("Comfortable")')
      .first();

    await densityComfBtn.waitFor({ state: 'visible', timeout: 5000 });
    await densityCompBtn.waitFor({ state: 'visible', timeout: 5000 });
    const readableMinHeight = () =>
      page.evaluate(() => {
        const item = document.querySelector('#settings-panel .nx-segmented__item');
        return item ? Number.parseFloat(getComputedStyle(item).minHeight) : Number.NaN;
      });
    await densityComfBtn.click();
    await page.waitForFunction(() => document.documentElement.dataset.density === 'comfortable');
    await page.waitForTimeout(250);
    const boxComf = await card.boundingBox();
    const itemComf = await readableMinHeight();
    await densityCompBtn.click();
    await page.waitForFunction(() => document.documentElement.dataset.density === 'compact');
    await page.waitForTimeout(250);
    const boxComp = await card.boundingBox();
    const itemComp = await readableMinHeight();
    assert.ok(boxComf && boxComp, 'density cards must have measurable bounds');
    assert.ok(
      Number.isFinite(itemComf) && Number.isFinite(itemComp),
      'segmented density control must expose a computed min-height',
    );
    console.log(
      `  Measured Card Height - Comfortable: ${boxComf.height.toFixed(1)}px, Compact: ${boxComp.height.toFixed(1)}px`,
    );
    console.log(
      `  Measured Segmented min-height - Comfortable: ${itemComf.toFixed(1)}px, Compact: ${itemComp.toFixed(1)}px`,
    );
    assert.ok(
      boxComf.height > boxComp.height,
      'Comfortable card height must be strictly greater than Compact',
    );
    assert.ok(
      itemComf >= itemComp + 3.5,
      'Comfortable segmented item must grow past the Compact touch minimum',
    );
    assert.ok(itemComp >= 31.5, 'Compact segmented item must keep the 32px touch minimum');

    console.log('6.1. Testing system theme follows OS color scheme...');
    await page.emulateMedia({ colorScheme: 'light' });
    await page.evaluate(() => {
      localStorage.setItem(
        'iapro:nexus:theme:v1',
        JSON.stringify({
          scheme: 'system',
          accent: 'purple',
          density: 'compact',
          reducedMotion: false,
          preset: 'nexus-dark',
          isCustomized: false,
          fontScale: 1,
        }),
      );
    });
    await page.reload({ waitUntil: 'domcontentloaded' });
    await page.waitForSelector('.nx-os-shell', { state: 'visible', timeout: 10000 });
    await page.waitForFunction(
      () =>
        document.documentElement.dataset.theme === 'light' &&
        getComputedStyle(document.documentElement).getPropertyValue('--nx-bg').trim() === '#f5f5f5',
    );
    assert.equal(
      await page.evaluate(() => document.documentElement.style.colorScheme),
      'light',
      'system theme must expose a light browser color-scheme when the OS is light',
    );

    await page.emulateMedia({ colorScheme: 'dark' });
    await page.waitForFunction(() => document.documentElement.dataset.theme === 'dark');
    assert.notEqual(
      await page.evaluate(() =>
        getComputedStyle(document.documentElement).getPropertyValue('--nx-bg').trim(),
      ),
      '#f5f5f5',
      'system theme must leave the light palette when the OS switches to dark',
    );

    const settingsShot = path.join(screenshotDir, 'e2e_settings.png');
    await page.screenshot({ path: settingsShot });
    console.log(`  ✓ Settings and themes verified (shot: ${settingsShot})`);

    console.log('✓ All E2E Hardening assertions PASSED successfully!');
  } catch (error) {
    const diagnostics = {
      url: page?.url() || bootstrapUrl,
      title: page ? await page.title().catch(() => '') : '',
      pageErrors,
      consoleErrors,
      requestFailures,
      responses,
      serverOutput: serverOutput.replace(/token=[a-f0-9]+/gi, 'token=[REDACTED]'),
      storageKeys: page
        ? await page
            .evaluate(() => ({
              local: Object.keys(localStorage),
              session: Object.keys(sessionStorage),
            }))
            .catch(() => ({ local: [], session: [] }))
        : { local: [], session: [] },
      cookies: page
        ? await page
            .context()
            .cookies()
            .then((items) =>
              items.map(({ name, domain, path, secure, httpOnly, sameSite }) => ({
                name,
                domain,
                path,
                secure,
                httpOnly,
                sameSite,
              })),
            )
            .catch(() => [])
        : [],
      bodyExcerpt: page
        ? await page
            .locator('body')
            .innerText({ timeout: 1000 })
            .then((value) => value.slice(0, 2000))
            .catch(() => '')
        : '',
      error: String(error?.stack || error),
    };
    writeFileSync(
      path.join(screenshotDir, 'e2e-failure-diagnostics.json'),
      `${JSON.stringify(diagnostics, null, 2)}\n`,
    );
    if (page)
      await page
        .screenshot({ path: path.join(screenshotDir, 'e2e-failure.png'), fullPage: true })
        .catch(() => {});
    throw error;
  } finally {
    if (context) await context.close().catch(() => {});
    if (browser) await browser.close().catch(() => {});
    console.log('6. Terminating test server...');
    await terminateProcess(server);
  }
}

main().catch((err) => {
  console.error('E2E Verification FAILED:', err);
  process.exit(1);
});
