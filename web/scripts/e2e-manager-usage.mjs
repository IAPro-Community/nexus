#!/usr/bin/env node
// Manager usage tab over a disposable Nexus server: synthetic quota history
// and token counters in a temporary database, checked as the local controller
// and over the passwordless internal network. Nothing is read from the host.
import assert from 'node:assert/strict';
import AxeBuilder from '@axe-core/playwright';
import { mkdirSync, mkdtempSync, rmSync } from 'node:fs';
import { DatabaseSync } from 'node:sqlite';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { launchFixtureBrowser, startFixtureServer, terminateProcess } from './e2e-fixture.mjs';

const HOUR = 3_600_000;
const DAY = 24 * HOUR;
const PROJECT = 'synthetic-secret-project';
const now = Date.now();
const evidence = mkdtempSync(path.join(tmpdir(), 'nexus-manager-usage-evidence-'));
const WIDTHS = [
  [390, 844],
  [768, 1024],
  [1440, 900],
];

function seed(dataDir) {
  const db = new DatabaseSync(path.join(dataDir, 'nexus.db'));
  try {
    db.exec('PRAGMA busy_timeout=5000; BEGIN');
    const pace = db.prepare(
      'INSERT OR IGNORE INTO capacity_pace_samples(provider,profile,account_scope,quota_group,window_kind,reset_at,observed_at,used_percent,source) VALUES(?,?,?,?,?,?,?,?,?)',
    );
    const accounts = [
      ['claude', 'studio', 1.0],
      ['claude', 'backup-account-with-a-long-name', 0.45],
      ['codex', 'team', 0.8],
    ];
    for (const [provider, profile, weight] of accounts) {
      for (let time = now - 24 * DAY; time < now; time += 2 * HOUR) {
        const age = (now - time) / DAY;
        if (age > 9 && age < 12) continue; // nothing was observed for three days
        for (const [kind, length] of [
          ['weekly', 7 * DAY],
          ['5h', 5 * HOUR],
        ]) {
          const cycle = Math.floor(time / length) * length;
          const used = Math.min(100, (100 * weight * (time - cycle)) / length);
          pace.run(
            provider,
            profile,
            `${provider}/${profile}/1`,
            '',
            kind,
            new Date(cycle + length).toISOString(),
            new Date(time).toISOString(),
            used,
            'OFFICIAL_API',
          );
        }
      }
    }
    const token = db.prepare(
      'INSERT INTO local_usage_events(provider,event_hash,model,project,session_hash,input_tokens,output_tokens,cache_read_tokens,cache_write_tokens,observed_at) VALUES(?,?,?,?,?,?,?,?,?,?)',
    );
    for (let index = 0; index < 60; index += 1) {
      const codex = index % 3 === 0;
      token.run(
        codex ? 'codex' : 'claude',
        `event-${index}`,
        codex ? 'gpt-synthetic' : index % 2 ? 'claude-synthetic-large' : 'claude-synthetic-small',
        index % 4 ? PROJECT : 'other',
        index < 10 ? 'owned' : `session-${index}`,
        1000 * (index % 7),
        500,
        90_000,
        100,
        Math.floor((now - (index / 60) * 20 * DAY) / 1000),
      );
    }
    db.prepare(
      'INSERT INTO local_usage_runs(runtime_id,provider,session_hash,profile,started_at) VALUES(?,?,?,?,?)',
    ).run('run', 'claude', 'owned', 'studio', Math.floor((now - 30 * DAY) / 1000));
    db.exec('COMMIT');
  } finally {
    db.close();
  }
}

async function checkPage(page, name) {
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - window.innerWidth,
  );
  assert.ok(overflow <= 0, `${name}: the page overflows by ${overflow}px`);
  const clipped = await page.evaluate(() =>
    [...document.querySelectorAll('[data-tour="manager-usage"] section, figure')]
      .filter((node) => node.scrollWidth > node.clientWidth + 1)
      .map((node) => node.getAttribute('aria-labelledby') ?? node.textContent.slice(0, 40)),
  );
  assert.deepEqual(clipped, [], `${name}: content wider than its card`);
  const axe = await new AxeBuilder({ page }).analyze();
  assert.deepEqual(
    axe.violations.map(({ id, nodes }) => ({ id, targets: nodes.map((node) => node.target) })),
    [],
    `${name}: accessibility`,
  );
  // The panel owns its scroll, so grow the viewport to see all of it.
  const size = page.viewportSize();
  const height = await page.evaluate(() => {
    const panel = document.querySelector('[data-tour="manager-usage"]');
    return Math.ceil(window.innerHeight + panel.scrollHeight - panel.clientHeight);
  });
  await page.setViewportSize({ width: size.width, height });
  await page.screenshot({ path: path.join(evidence, `${name}.png`) });
  await page.setViewportSize(size);
}

async function run(managerInternal) {
  const mode = managerInternal ? 'internal' : 'local';
  const root = mkdtempSync(path.join(tmpdir(), `nexus-manager-usage-${mode}-`));
  mkdirSync(path.join(root, 'home'));
  process.env.NEXUS_E2E_DATA_DIR = path.join(root, 'data');
  process.env.NEXUS_REAL_HOME = path.join(root, 'home');
  const { server, bootstrapUrl, isolatedDataDir } = await startFixtureServer({ managerInternal });
  let browser;
  try {
    const origin = new URL(bootstrapUrl).origin;
    const fixture = await launchFixtureBrowser(bootstrapUrl, {
      blockServiceWorkers: true,
      clearStorage: false,
    });
    browser = fixture.browser;
    const { page } = fixture;
    if (!managerInternal) {
      await page.goto(origin + '/manager' + new URL(bootstrapUrl).hash);
      await page.locator('nav button[aria-current="page"]').waitFor();
    }
    await page.setViewportSize({ width: 1440, height: 900 });
    await page.goto(origin + '/manager?view=usage');
    const panel = page.locator('[data-tour="manager-usage"]');
    await panel.getByText(/Ainda não há histórico|There is no quota history/).waitFor();
    await checkPage(page, `${mode}-empty`);

    seed(isolatedDataDir);
    await page.reload();
    await panel.locator('figure').first().waitFor();
    const body = await page.evaluate(async () =>
      (await fetch('/api/v1/manager/usage?days=30')).text(),
    );
    const report = JSON.parse(body);
    assert.equal(report.series.length, 6);
    for (const series of report.series) assert.ok(series.points.length <= 401);
    assert.equal(report.projects_hidden, managerInternal);
    assert.equal(body.includes(PROJECT), !managerInternal, `${mode}: project names`);
    assert.equal(report.collection.can_change, !managerInternal);
    assert.equal(await panel.getByRole('switch').count(), managerInternal ? 0 : 1);
    assert.equal(
      report.tokens.reduce((sum, row) => sum + row.messages, 0),
      60,
    );
    assert.ok(report.tokens.some((row) => row.profile === 'studio'));
    assert.ok(report.tokens.some((row) => !row.profile));
    assert.equal(await panel.locator('figure').count(), 3, 'one chart per account by default');

    // The same readout is reachable without a pointer.
    const scrubber = panel.locator('figure input[type="range"]').first();
    const before = await scrubber.getAttribute('aria-valuetext');
    await scrubber.focus();
    await page.keyboard.press('ArrowLeft');
    assert.notEqual(await scrubber.getAttribute('aria-valuetext'), before);

    for (const theme of ['dark', 'light']) {
      await page.evaluate((scheme) => {
        const key = 'iapro:nexus:theme:v1';
        const preset = scheme === 'dark' ? 'nexus-dark' : 'nexus-light';
        localStorage.setItem(key, JSON.stringify({ scheme, preset }));
      }, theme);
      await page.reload();
      await page.waitForFunction(
        (scheme) => document.documentElement.dataset.theme === scheme,
        theme,
        { timeout: 5000 },
      );
      await panel.locator('figure').first().waitFor();
      for (const [width, height] of WIDTHS) {
        if (managerInternal && width !== 390) continue;
        await page.setViewportSize({ width, height });
        await checkPage(page, `${mode}-${theme}-${width}`);
      }
    }

    // Filters live in the address, so a view can be shared and reopened.
    await page.goto(origin + '/manager?view=usage&days=7&usage_account=claude%3Astudio');
    await panel.locator('figure').first().waitFor();
    assert.equal(await panel.locator('figure').count(), 2, 'both windows of the account');
    assert.deepEqual(fixture.collectors.pageErrors, []);
    assert.deepEqual(
      fixture.collectors.consoleErrors.filter((message) => !message.startsWith('[http] ')),
      [],
    );
  } finally {
    await browser?.close();
    await terminateProcess(server);
    rmSync(root, { recursive: true, force: true });
  }
}

await run(false);
await run(true);
console.log('PASS Manager usage: local controller and internal network');
console.log('Evidence directory: ' + evidence);
