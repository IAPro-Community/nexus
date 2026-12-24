#!/usr/bin/env node
// Browser E2E of the phone flow over a real server and real terminals. Only
// the attention state of the runtimes is controlled, so no AI provider runs.
import assert from 'node:assert/strict';
import { mkdirSync, rmSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import {
  launchFixtureBrowser,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const repoRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..');
const artifacts =
  process.env.NEXUS_E2E_ARTIFACTS_DIR || path.join(repoRoot, '.tempmediaStorage/mobile-flow');
mkdirSync(artifacts, { recursive: true });

const VIEWPORTS = [
  { width: 360, height: 740 },
  { width: 390, height: 844 },
  { width: 430, height: 932 },
  { width: 768, height: 1024 },
];
const LANGUAGES = ['pt-BR', 'en', 'es'];
const THEMES = ['dark', 'light'];

const QUESTIONS = [
  {
    title: 'Revisor de checkout',
    attention_reason: 'QUESTION',
    attention_kind: 'needs_user',
    prompt_kind: 'yn',
    attention_context: 'Posso aplicar a migração que altera a tabela de pedidos? [y/N]',
    attention_source: 'INFERRED',
  },
  { title: 'Documentação da API', attention_reason: 'WORKING', attention_kind: 'working' },
];

async function startShells(context, apiOrigin, project, count) {
  const session = await (await context.request.get(`${apiOrigin}/api/v1/session`)).json();
  const ids = [];
  for (let index = 0; index < count; index += 1) {
    const response = await context.request.post(`${apiOrigin}/api/v1/projects/${project.id}/shell`, {
      headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': session.csrf_token },
      data: {},
    });
    assert.equal(response.status(), 201, 'project shell must start');
    ids.push((await response.json()).runtime.runtime_id);
  }
  return ids;
}

/** Presents real shells as agents: terminals stay real, attention is scripted. */
async function presentAsAgents(context, ids) {
  await context.route('**/api/v1/runtimes', async (route) => {
    const response = await route.fetch();
    const runtimes = (await response.json()) || [];
    for (const runtime of runtimes) {
      const index = ids.indexOf(runtime.runtime_id);
      if (index < 0) continue;
      Object.assign(runtime, {
        provider_id: 'claude',
        provider: 'claude',
        state: 'RUNNING',
        attention_fingerprint: `fixture-${index}`,
        attention_revision: 1,
        attention_generation: 'fixture:1',
        ...QUESTIONS[index],
      });
    }
    await route.fulfill({ response, body: JSON.stringify(runtimes) });
  });
}

async function noSidewaysScroll(page, label) {
  const overflow = await page.evaluate(
    () => document.documentElement.scrollWidth - document.documentElement.clientWidth,
  );
  assert.ok(overflow <= 0, `${label}: page scrolls sideways by ${overflow}px`);
}

async function smallTargets(page, scope) {
  return page.evaluate((selector) => {
    const found = [];
    for (const element of document.querySelectorAll(
      `${selector} button, ${selector} input, ${selector} textarea`,
    )) {
      const box = element.getBoundingClientRect();
      if (box.width > 0 && (box.height < 43.5 || box.width < 43.5))
        found.push(
          `${element.getAttribute('aria-label') || element.textContent.trim().slice(0, 30)} ${Math.round(box.width)}x${Math.round(box.height)}`,
        );
    }
    return found;
  }, scope);
}

async function phonePage(browser, storageState, { width, height, language, theme }) {
  const context = await browser.newContext({
    storageState,
    viewport: { width, height },
    hasTouch: true,
    isMobile: true,
    deviceScaleFactor: 2,
    serviceWorkers: 'block',
  });
  await context.addInitScript(
    ([lang, mode]) => {
      localStorage.setItem('iapro:welcome:v1:seen', '1');
      localStorage.setItem('iapro:nexus:language:v1', lang);
      localStorage.setItem('iapro:nexus:theme:v1', JSON.stringify({ scheme: mode, preset: `nexus-${mode}` }));
    },
    [language, theme],
  );
  const page = await context.newPage();
  const errors = [];
  page.on('pageerror', (error) => errors.push(String(error?.message || error)));
  return { context, page, errors };
}

async function checkList(browser, storageState, ids, apiOrigin, variant) {
  const { context, page, errors } = await phonePage(browser, storageState, variant);
  const label = `${variant.width}-${variant.theme}-${variant.language}`;
  try {
    await presentAsAgents(context, ids);
    await page.goto(`${apiOrigin}/`, { waitUntil: 'domcontentloaded' });
    await page.waitForURL('**/agents', { timeout: 15000 });
    const rows = page.locator('[data-tour="mobile-agent-inbox"] li');
    await rows.first().waitFor({ state: 'visible', timeout: 15000 });
    await page.screenshot({ path: path.join(artifacts, `list-${label}.png`) });
    assert.equal(await rows.first().getAttribute('data-kind'), 'needs_user', label);
    assert.equal(await rows.count(), 2, label);
    await noSidewaysScroll(page, label);
    assert.deepEqual(await smallTargets(page, '[data-tour="mobile-agent-inbox"]'), [], label);
    assert.deepEqual(await smallTargets(page, 'nav'), [], label);
    assert.deepEqual(errors, [], label);
  } finally {
    await context.close();
  }
}

async function checkReply(browser, storageState, ids, apiOrigin) {
  const { context, page } = await phonePage(browser, storageState, {
    ...VIEWPORTS[1],
    language: 'pt-BR',
    theme: 'dark',
  });
  try {
    await presentAsAgents(context, ids);
    const sent = [];
    await context.route('**/respond-attention', async (route) => {
      sent.push(route.request().postDataJSON());
      await route.fulfill({ status: 202, json: { status: 'submitted', runtime_id: ids[0] } });
    });
    await page.goto(`${apiOrigin}/agents`, { waitUntil: 'domcontentloaded' });
    await page.getByRole('button', { name: 'Sim (y)' }).tap();
    await page.getByText(/Resposta enviada/).waitFor({ timeout: 5000 });
    assert.equal(sent.length, 1, 'one tap sends one answer');
    assert.equal(sent[0].input, 'y');
    assert.equal(sent[0].attention_fingerprint, 'fixture-0');
    assert.ok(await page.getByRole('button', { name: 'Sim (y)' }).isDisabled());
    await page.screenshot({ path: path.join(artifacts, 'reply-sent.png') });
  } finally {
    await context.close();
  }
}

async function main() {
  const started = Date.now();
  const { server, bootstrapUrl, isolatedDataDir, isolatedProjectPath, getOutput } =
    await startFixtureServer({ composerFlow: true });
  let browser;
  try {
    const launched = await launchFixtureBrowser(bootstrapUrl, { clearStorage: false });
    browser = launched.browser;
    const { project, apiOrigin } = await seedFixtureProject(
      launched.context,
      bootstrapUrl,
      isolatedProjectPath,
    );
    const ids = await startShells(launched.context, apiOrigin, project, 2);
    const storageState = await launched.context.storageState();
    const variants = VIEWPORTS.flatMap((viewport) =>
      LANGUAGES.flatMap((language) => THEMES.map((theme) => ({ ...viewport, language, theme }))),
    );
    for (let index = 0; index < variants.length; index += 6) {
      await Promise.all(
        variants
          .slice(index, index + 6)
          .map((variant) => checkList(browser, storageState, ids, apiOrigin, variant)),
      );
    }
    console.log(`PASS agent list in ${variants.length} size, theme and language combinations`);
    await checkReply(browser, storageState, ids, apiOrigin);
    console.log('PASS a question is answered once, from the list, under the server guard');
    console.log(`done in ${Math.round((Date.now() - started) / 1000)}s`);
  } catch (error) {
    console.error(getOutput().replace(/nexus_bootstrap=[a-f0-9]+/gi, '[REDACTED]').slice(-2000));
    throw error;
  } finally {
    if (browser) await browser.close().catch(() => {});
    await terminateProcess(server);
    if (!process.env.NEXUS_E2E_DATA_DIR) rmSync(isolatedDataDir, { recursive: true, force: true });
  }
}

main().catch((error) => {
  console.error(error);
  process.exitCode = 1;
});
