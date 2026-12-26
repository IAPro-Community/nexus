// Run only against a fresh browser context. All requests are fulfilled locally.
import { readFileSync } from 'node:fs';
import assert from 'node:assert/strict';
import { chromium } from 'playwright';
import { playwrightExecutablePath } from './e2e-fixture.mjs';

const source = readFileSync(
  new URL('../../internal/browsercontrol/usage_evidence.js', import.meta.url),
  'utf8',
);
const browser = await chromium.launch({
  executablePath: playwrightExecutablePath(),
  headless: true,
});
try {
  const ctx = await browser.newContext({ serviceWorkers: 'block' });
  const page = await ctx.newPage();
  const target = 'https://claude.ai/settings/usage';
  const form = '<section>Five-hour and weekly limits <button>Reset for free</button></section>';
  await ctx.route('**/*', (route) =>
    route.fulfill({ status: 200, contentType: 'text/html', body: '<html><body></body></html>' }),
  );
  await page.goto(target);
  const devtools = await ctx.newCDPSession(page);
  const { frameTree } = await devtools.send('Page.getFrameTree');
  const { executionContextId } = await devtools.send('Page.createIsolatedWorld', {
    frameId: frameTree.frame.id,
    worldName: 'nexus-private-usage',
  });
  async function check(step = 'read', prior = {}, change = {}) {
    const args = [
      change.target ?? target,
      change.id ?? 'demo',
      change.org ?? 'org',
      change.email ?? 'test@example.invalid',
      step,
      prior,
    ];
    const resp = await devtools.send('Runtime.evaluate', {
      expression: '(' + source + ')(...' + JSON.stringify(args) + ')',
      contextId: executionContextId,
      returnByValue: true,
    });
    assert(!resp.exceptionDetails, resp.exceptionDetails?.exception?.description);
    return resp.result.value;
  }
  const set = (content) =>
    page.evaluate((html) => {
      document.body.innerHTML = '<header>test@example.invalid</header><main>' + html + '</main>';
    }, content);
  await set(form);
  assert.equal((await check()).Status, 'organization');
  await page.evaluate(async () => {
    await (await fetch('/api/organizations/org/usage')).text();
  });
  const offer = await check();
  assert.deepEqual(offer, {
    Status: 'offer',
    FiveHour: true,
    Weekly: true,
    Fable: false,
    Expires: 0,
  });
  await page.evaluate(() => {
    window.attempts = 0;
    document.addEventListener('click', () => {
      window.attempts++;
    });
  });
  for (const [html, status] of [
    [form + form, 'ambiguous'],
    [form.replace('weekly', 'checkout weekly'), 'payment'],
    ['<input type="password">' + form, 'login'],
    ['<p>No available resets</p>', 'empty'],
    ['<p>10 resets</p>', 'verified'],
    ['<button>Reset for free</button>', 'ambiguous'],
    ['<nav data-account-id="other">other</nav>' + form, 'mismatch'],
    [form + '<div role="dialog">other</div>', 'ambiguous'],
  ]) {
    await set(html);
    assert.equal((await check()).Status, status);
    assert.notEqual((await check('open', offer)).Status, 'opened');
  }
  await set(form);
  for (const [change, status] of [
    [{ org: 'unrelated' }, 'mismatch'],
    [{ email: 'x@example.invalid' }, 'mismatch'],
    [{ target: 'https://example.invalid/settings/usage' }, 'login'],
  ]) {
    assert.equal((await check('open', offer, change)).Status, status);
  }
  assert.equal((await check('open', { ...offer, Weekly: false })).Status, 'ambiguous');
  await page.evaluate(() => {
    document.title = 'Just a moment';
  });
  assert.equal((await check('open', offer)).Status, 'challenge');
  await page.evaluate(() => {
    document.title = 'Usage';
  });
  assert.equal(await page.evaluate(() => window.attempts), 0);
  assert.equal((await check('open', offer)).Status, 'opened');
  assert.equal((await check('confirm', offer)).Status, 'waiting');
  await set('<div role="dialog">Purchase ' + form + '</div>');
  assert.equal((await check('confirm', offer)).Status, 'payment');
  await set('<div role="dialog">' + form + '</div>');
  assert.equal((await check('confirm', offer)).Status, 'sent');
  assert.equal(await page.evaluate(() => window.attempts), 2);
  console.log('Private usage checks passed in isolated Chromium world');
} finally {
  await browser.close();
}
