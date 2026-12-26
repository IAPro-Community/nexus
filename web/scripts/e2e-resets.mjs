// Local-only fixture. Real authenticated controller and 12 empty profile
// homes first, then synthetic provider balances. No external mutation.
import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { tmpdir } from 'node:os';
import {
  launchFixtureBrowser,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const root = mkdtempSync(join(tmpdir(), 'nexus-reset-test-'));
const shots = process.env.NEXUS_E2E_ARTIFACTS_DIR || mkdtempSync(join(tmpdir(), 'reset-shots-'));
mkdirSync(shots, { recursive: true });
process.env.NEXUS_E2E_DATA_DIR = join(root, 'data');
process.env.NEXUS_E2E_PROJECT_PATH = join(root, 'project');
process.env.NEXUS_REAL_HOME = join(root, 'home');
process.env.AI_REAL_HOME = process.env.NEXUS_REAL_HOME;
mkdirSync(process.env.NEXUS_REAL_HOME);
for (let i = 0; i < 12; i++) {
  const provider = i < 9 ? 'claude' : 'codex',
    name = 'demo-' + ((i % 9) + 1);
  const dir = join(root, 'data', 'profiles', provider, name);
  mkdirSync(join(dir, 'home'), { recursive: true });
  writeFileSync(join(dir, 'profile.json'), JSON.stringify({ provider, name }));
}
const { server, bootstrapUrl, isolatedProjectPath } = await startFixtureServer();
let browser;
try {
  const fixture = await launchFixtureBrowser(bootstrapUrl, { blockServiceWorkers: true });
  browser = fixture.browser;
  const { page, context, collectors } = fixture;
  page.setDefaultTimeout(12000);
  const { apiOrigin, project } = await seedFixtureProject(
    context,
    bootstrapUrl,
    isolatedProjectPath,
  );
  await page.setViewportSize({ width: 1366, height: 950 });
  await page.goto(new URL('/p/' + encodeURIComponent(project.id) + '/resources', apiOrigin).href);
  await page.locator('#usage-tab-resets').click();
  const panel = page.locator('[data-tour="quota-resets"]');
  await panel.getByText('claude:demo-1', { exact: true }).waitFor();
  const endpoint = '/api/v1/capacity/resets';
  const response = page.waitForResponse(
    (r) => r.url().endsWith(endpoint) && r.request().method() === 'POST',
  );
  await panel.getByRole('button', { name: 'Consultar todas' }).click();
  const res = await response;
  assert.equal(res.status(), 200);
  assert.match(res.headers()['cache-control'], /no-store/);
  const data = await res.json();
  assert.equal(data.rows.length, 12);
  assert.equal(data.policy.automatic, false);
  assert.ok(data.rows.every((r) => !r.next));
  const now = Math.floor(Date.now() / 1000);
  for (const [i, row] of data.rows.entries()) {
    row.browser = true;
    row.browserState = i === 1 ? 'mismatch' : i === 0 ? 'offer' : 'disconnected';
    row.status = i === 1 ? 'surface' : 'ready';
    row.windows = [
      { kind: '5h', used: i === 0 ? 85 : 32, renews: now + 13200 },
      { kind: 'weekly', used: 62, renews: now + 82500 },
    ];
    if (i === 0 || i === 9) {
      row.count = 1;
      row.next = {
        key: String(i),
        program: i === 0 ? 'web' : 'codex',
        count: 1,
        expires: now + 2700 + i * 900,
        usable: true,
        windows: row.windows,
      };
      row.grants = [row.next];
    }
  }
  data.policy.claude = true;
  let submitted = 0;
  await page.route('**' + endpoint, async (route) => {
    const payload = route.request().postDataJSON();
    const view = { ...data };
    if (payload?.operation === 'preview') {
      assert.equal(payload.accounts.length, 2);
      view.preview = payload.accounts;
      view.token = 'fixture';
    }
    if (payload?.operation === 'apply') {
      assert.equal(payload.token, 'fixture');
      submitted++;
      view.results = { 'codex:demo-1': 'used', 'claude:demo-1': 'uncertain' };
    }
    await route.fulfill({ json: view });
  });
  await panel.getByRole('button', { name: 'Consultar todas' }).click();
  const simulate = panel.getByRole('button', { name: 'Simular todas as elegíveis' });
  await simulate.click();
  assert.equal(submitted, 0);
  const confirm = panel.getByRole('button', { name: 'Confirmar resgate' });
  await confirm.waitFor();
  await page.screenshot({ path: join(shots, 'resets-review.png') });
  await panel.getByRole('button', { name: 'Voltar sem usar' }).click();
  await confirm.waitFor({ state: 'hidden' });
  assert.equal(submitted, 0);
  await page.screenshot({ path: join(shots, 'resets-desktop.png') });
  await page.setViewportSize({ width: 390, height: 844 });
  await panel.scrollIntoViewIfNeeded();
  await panel.waitFor();
  assert.ok(await panel.evaluate((el) => el.scrollWidth <= el.clientWidth + 1));
  await page.screenshot({ path: join(shots, 'resets-mobile.png') });
  await simulate.click();
  await confirm.click();
  await panel.getByText(/Resgate confirmado/).waitFor();
  assert.equal(submitted, 1);
  assert.deepEqual(collectors.pageErrors, []);
  console.log('Resets verified', shots);
} finally {
  await browser?.close();
  await terminateProcess(server);
  rmSync(root, { recursive: true, force: true });
}
