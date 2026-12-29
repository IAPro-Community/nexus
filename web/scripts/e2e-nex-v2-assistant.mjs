#!/usr/bin/env node
import assert from 'node:assert/strict';
import { existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { request as pwRequest } from 'playwright';
import {
  launchFixtureBrowser,
  meaningfulFixtureRequestFailures,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const __filename = fileURLToPath(import.meta.url);
const __dirname = path.dirname(__filename);
const repoRoot = path.resolve(__dirname, '..', '..');
const outDir =
  process.env.NEXUS_E2E_ARTIFACTS_DIR ||
  path.resolve(repoRoot, 'DEV', 'validation', 'nex-2', '8d1f1592', 'p4-p5-assistant');
if (!existsSync(outDir)) mkdirSync(outDir, { recursive: true });

async function main() {
  console.log('=== Nex 2.0 P4/P5 Assistant, Memory & Audited Actions E2E ===');
  const { server, bootstrapUrl, isolatedProjectPath, getOutput } = await startFixtureServer();

  let browser;
  let context;
  let page;
  let collectors;
  let unauthApi;
  try {
    ({ browser, context, page, collectors } = await launchFixtureBrowser(bootstrapUrl, { blockServiceWorkers: true }));
    const { apiOrigin, project } = await seedFixtureProject(
      context,
      bootstrapUrl,
      isolatedProjectPath,
    );

    // The Go fixture binary may contain the last committed web assets. Serve
    // the just-built NEX bundle from web/dist while keeping API traffic on the
    // fixture Core and the same authenticated browser origin.
    const distRoot = path.resolve(process.env.NEXUS_E2E_DIST_DIR || path.join(repoRoot, 'web', 'dist'));
    await page.route('**/*', async (route) => {
      const requestUrl = new URL(route.request().url());
      if (requestUrl.origin !== apiOrigin) return route.abort();
      if (requestUrl.pathname.startsWith('/api/')) {
        await route.continue();
        return;
      }
      const assetPath = path.resolve(distRoot, `.${decodeURIComponent(requestUrl.pathname)}`);
      if (!assetPath.startsWith(`${distRoot}${path.sep}`) || !existsSync(assetPath)) {
        await route.continue();
        return;
      }
      await route.fulfill({ path: assetPath });
    });

    // 1. Real server auth, CSRF, forbidden action policy, and idempotent confirm
    unauthApi = await pwRequest.newContext();
    const unauthActions = await unauthApi.get(`${apiOrigin}/api/v1/nex/actions`);
    assert.equal(
      unauthActions.status(),
      401,
      'Unauthenticated /api/v1/nex/actions must return 401',
    );
    const unauthMemory = await unauthApi.get(`${apiOrigin}/api/v1/nex/memory`);
    assert.equal(unauthMemory.status(), 401, 'Unauthenticated /api/v1/nex/memory must return 401');

    const sessionRes = await context.request.get(`${apiOrigin}/api/v1/session`);
    assert.equal(sessionRes.status(), 200);
    const sessionBody = await sessionRes.json();
    const csrfToken = sessionBody.csrf_token;
    assert.ok(csrfToken, 'Authenticated session must expose csrf_token');

    const noCsrfRes = await context.request.post(`${apiOrigin}/api/v1/nex/actions/propose`, {
      headers: { 'Content-Type': 'application/json' },
      data: { action_id: 'read_hud_summary' },
    });
    assert.equal(noCsrfRes.status(), 403, 'Missing CSRF token must return 403');

    for (const forbidden of ['shell', 'push', 'paid_fallback']) {
      const forbiddenRes = await context.request.post(`${apiOrigin}/api/v1/nex/actions/propose`, {
        headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
        data: { action_id: forbidden },
      });
      assert.equal(forbiddenRes.status(), 403, `Forbidden action ${forbidden} must return 403`);
    }

    const delegatePropose = await context.request.post(`${apiOrigin}/api/v1/nex/actions/propose`, {
      headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
      data: { action_id: 'delegate_agent_task', params: { target: 'agents' } },
    });
    assert.equal(delegatePropose.status(), 201);
    const { receipt: delegateProposed } = await delegatePropose.json();
    assert.equal(delegateProposed.status, 'PROPOSED');

    const delegateConfirm1 = await context.request.post(`${apiOrigin}/api/v1/nex/actions/confirm`, {
      headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
      data: { receipt_id: delegateProposed.receipt_id, approved: true },
    });
    assert.equal(delegateConfirm1.status(), 200);
    const { receipt: delegateDone1 } = await delegateConfirm1.json();
    assert.equal(delegateDone1.status, 'UNAVAILABLE');

    const delegateConfirm2 = await context.request.post(`${apiOrigin}/api/v1/nex/actions/confirm`, {
      headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
      data: { receipt_id: delegateProposed.receipt_id, approved: true },
    });
    assert.equal(delegateConfirm2.status(), 200);
    const { receipt: delegateDone2 } = await delegateConfirm2.json();
    assert.equal(delegateDone2.receipt_id, delegateDone1.receipt_id);
    assert.equal(delegateDone2.status, 'UNAVAILABLE');

    // 2. Durable chat & proposal confirm/dismiss in /nex-v2.html
    const chatApiResponses = [];
    page.on('response', (response) => {
      const endpoint = new URL(response.url()).pathname;
      if (/^\/api\/v1\/nex\/(?:threads\/)?(?:conversation|assistant)$/.test(endpoint)) {
        chatApiResponses.push({ endpoint, method: response.request().method(), status: response.status() });
      }
    });
    await page.route('**/api/v1/hud', async (route) => {
      const response = await route.fetch();
      const payload = await response.json();
      if (payload.state) payload.state.project_id = project.id;
      await route.fulfill({ response, body: JSON.stringify(payload) });
    });
    await page.setViewportSize({ width: 520, height: 680 });
    await page.goto(`${apiOrigin}/nex-v2.html`, { waitUntil: 'networkidle', timeout: 15000 });
    await page.waitForFunction(
      () => Boolean(window.__nexV2PresenceMetrics) && window.__nexV2Metrics?.rigReady === true,
      null,
      { timeout: 10000 },
    );

    const openPanel = async () => {
      await page.locator('[data-nex-ready] button:not([data-wails-draggable])').click();
      await page.locator('[data-nex-tab="chat"]').click();
      await page.waitForSelector('[data-nex-chat]', { timeout: 5000 });
    };

    await openPanel();
    await page.locator('[data-nex-chat-input]').fill('status');
    await page.locator('[data-nex-chat-send]').click();
    await page.waitForFunction(
      () =>
        Array.from(document.querySelectorAll('[data-role="assistant"]')).some((el) =>
          (el.textContent || '').includes('snapshot'),
        ),
      null,
      { timeout: 5000 },
    );
    const answerSource = page.locator('[data-nex-chat-source="nexus_snapshot"]');
    await answerSource.waitFor({ state: 'visible', timeout: 5000 });
    assert.equal(await answerSource.isVisible(), true, 'Snapshot responses must show their source');
    await page.evaluate(() => {
      Object.defineProperty(navigator, 'clipboard', {
        configurable: true,
        value: { writeText: async (text) => { window.__copiedNexReply = text; } },
      });
    });
    const copyReply = page.locator('[data-nex-chat-copy]').first();
    const copyMetrics = await copyReply.evaluate((element) => ({
      display: getComputedStyle(element).display,
      direction: getComputedStyle(element).flexDirection,
      height: element.getBoundingClientRect().height,
    }));
    assert.ok(['flex', 'inline-flex'].includes(copyMetrics.display));
    assert.equal(copyMetrics.direction, 'row');
    assert.ok(copyMetrics.height >= 44, `Copy button is too small: ${copyMetrics.height}`);
    await copyReply.focus();
    await copyReply.press('Enter');
    assert.ok((await page.evaluate(() => window.__copiedNexReply)).includes('snapshot'));
    assert.equal(await page.locator('[data-role="assistant"] [role="status"]').first().innerText(), 'Resposta copiada');
    for (const width of [320, 390, 768, 820, 821, 1024, 1280, 1440]) {
      await page.setViewportSize({ width, height: width < 400 ? 844 : 900 });
      await page.screenshot({ path: path.join(outDir, `nex-copy-reply-${width}.png`) });
    }
    await page.setViewportSize({ width: 520, height: 680 });
    await page.evaluate(() => {
      Object.defineProperty(navigator, 'clipboard', {
        configurable: true,
        value: { writeText: async () => { throw new Error('denied'); } },
      });
    });
    await copyReply.click();
    await page.locator('[data-role="assistant"] [role="status"]').first().filter({ hasText: 'Não foi possível copiar' }).waitFor();
    for (const width of [320, 768, 1440]) {
      await page.setViewportSize({ width, height: width < 400 ? 844 : 900 });
      await page.screenshot({ path: path.join(outDir, `nex-copy-error-${width}.png`) });
    }
    await page.setViewportSize({ width: 520, height: 680 });
    await page.screenshot({ path: path.join(outDir, 'p4-p5-assistant-chat.png') });

    await page.locator('[data-role="assistant"] [role="status"]').first()
      .filter({ hasText: 'Não foi possível copiar' }).waitFor({ state: 'hidden' });
    // Regeneration must be a confirmed replacement, never an extra exchange.
    const historyUrl = `${apiOrigin}/api/v1/nex/conversation?project_id=${encodeURIComponent(project.id)}`;
    const beforeRegeneration = (await (await context.request.get(historyUrl)).json()).turns;
    const regenerate = page.locator('[data-nex-regenerate]');
    const cancelRegeneration = page.locator('[data-nex-regenerate-cancel]');
    const confirmRegeneration = page.locator('[data-nex-regenerate-confirm]');
    const sends = () => chatApiResponses.filter((response) => response.method === 'POST').length;
    const previousSends = sends();
    await regenerate.press('Enter');
    await cancelRegeneration.waitFor();
    assert.equal(await cancelRegeneration.evaluate((button) => button === document.activeElement), true);
    await cancelRegeneration.press('Escape');
    assert.equal(await regenerate.evaluate((button) => button === document.activeElement), true);
    assert.equal(sends(), previousSends);
    await regenerate.click();
    for (const width of [320, 390, 768, 820, 821, 1024, 1280, 1440]) {
      await page.setViewportSize({ width, height: width < 400 ? 844 : 900 });
      await confirmRegeneration.scrollIntoViewIfNeeded();
      const metrics = await confirmRegeneration.evaluate((button) => {
        const log = button.closest('[data-nex-chat-messages]');
        const box = button.getBoundingClientRect();
        return {
          height: box.height,
          inside: box.left >= 0 && box.right <= window.innerWidth && box.bottom <= window.innerHeight,
          overflow: log.scrollWidth - log.clientWidth,
        };
      });
      assert.ok(metrics.height >= 44 && metrics.inside && metrics.overflow <= 1,
        `Regenerate at ${width}px: ${JSON.stringify(metrics)}`);
      await page.screenshot({ path: path.join(outDir, `nex-regenerate-${width}.png`) });
    }
    await page.setViewportSize({ width: 520, height: 680 });
    const replaced = page.waitForResponse(
      (response) => response.url().endsWith('/api/v1/nex/assistant') && response.request().method() === 'POST',
    );
    await confirmRegeneration.press('Enter');
    const replacedResponse = await replaced;
    assert.equal(replacedResponse.status(), 200);
    assert.equal(replacedResponse.request().postDataJSON().replace_user_sequence,
      beforeRegeneration.at(-2).sequence);
    await regenerate.waitFor();
    const afterRegeneration = (await (await context.request.get(historyUrl)).json()).turns;
    assert.equal(sends(), previousSends + 1);
    assert.equal(afterRegeneration.length, beforeRegeneration.length);
    assert.equal(afterRegeneration.at(-2).content, beforeRegeneration.at(-2).content);
    assert.ok(afterRegeneration.at(-2).sequence > beforeRegeneration.at(-2).sequence);

    for (let turn = 0; turn < 3; turn += 1) {
      const assistantCount = await page.locator('[data-role="assistant"]').count();
      await page.locator('[data-nex-chat-input]').fill('status');
      await page.locator('[data-nex-chat-send]').click();
      await page.waitForFunction(
        (expected) => document.querySelectorAll('[data-role="assistant"]').length > expected,
        assistantCount,
        { timeout: 5000 },
      );
    }
    await page.locator('[data-nex-chat-messages]').evaluate((element) => {
      element.scrollTop = 0;
      element.dispatchEvent(new Event('scroll', { bubbles: true }));
    });
    const goToLatest = page.locator('[data-nex-chat-go-latest]');
    await goToLatest.waitFor({ state: 'visible', timeout: 3000 });
    for (const width of [320, 390, 768, 1440]) {
      await page.setViewportSize({ width, height: width < 400 ? 844 : 900 });
      await page.screenshot({ path: path.join(outDir, `nex-chat-go-latest-${width}.png`) });
    }
    await page.setViewportSize({ width: 520, height: 680 });
    await goToLatest.click();
    await goToLatest.waitFor({ state: 'detached', timeout: 3000 });

    // The latest persisted question can be replaced without clearing earlier
    // turns; capture the edit state at mobile, tablet and desktop widths.
    const editLatest = page.locator('[data-nex-chat-edit-latest]');
    await editLatest.waitFor({ state: 'visible', timeout: 3000 });
    const turnsBeforeEditResponse = await context.request.get(
      `${apiOrigin}/api/v1/nex/conversation?project_id=${encodeURIComponent(project.id)}`,
    );
    assert.equal(turnsBeforeEditResponse.status(), 200);
    const turnsBeforeEdit = (await turnsBeforeEditResponse.json()).turns;
    const visibleUserTurnCount = await page.locator('[data-role="user"]').count();
    await editLatest.click();
    const revisedQuestion = 'resumo do nexus';
    await page.locator('[data-nex-chat-input]').fill(revisedQuestion);
    await page.locator('[data-nex-chat-editing]').waitFor({ state: 'visible', timeout: 3000 });
    for (const width of [320, 768, 1440]) {
      await page.setViewportSize({ width, height: width < 400 ? 844 : 900 });
      await page.screenshot({ path: path.join(outDir, `nex-chat-editing-${width}.png`) });
    }
    await page.setViewportSize({ width: 520, height: 680 });
    await page.locator('[data-nex-chat-send]').click();
    try {
      await page.waitForFunction(
        (expectedQuestion) => {
          const messages = Array.from(
            document.querySelectorAll('[data-nex-chat-messages] > [data-role]'),
          );
          const latest = messages.at(-1);
          const previous = messages.at(-2);
          return (
            latest?.getAttribute('data-role') === 'assistant' &&
            previous?.getAttribute('data-role') === 'user' &&
            previous.querySelector('p')?.textContent === expectedQuestion
          );
        },
        revisedQuestion,
        { timeout: 5000 },
      );
    } catch (error) {
      const debugHistory = await context.request.get(
        `${apiOrigin}/api/v1/nex/conversation?project_id=${encodeURIComponent(project.id)}`,
      );
      console.error(
        'Edit flow diagnostics:',
        JSON.stringify({
          chatApiResponses,
          editError: await page.locator('[data-nex-chat-edit-error]').allTextContents(),
          requestError: await page.locator('[data-nex-chat-request-error]').allTextContents(),
          input: await page.locator('[data-nex-chat-input]').inputValue(),
          turns: (await debugHistory.json()).turns,
        }),
      );
      throw error;
    }
    const editedUserTurns = page.locator('[data-role="user"] p');
    assert.equal(
      await page.locator('[data-role="user"]').count(),
      visibleUserTurnCount,
      'Editing must replace the latest exchange',
    );
    assert.equal(await editedUserTurns.last().innerText(), revisedQuestion);
    const persistedConversation = await context.request.get(
      `${apiOrigin}/api/v1/nex/conversation?project_id=${encodeURIComponent(project.id)}`,
    );
    assert.equal(persistedConversation.status(), 200);
    const persistedTurns = (await persistedConversation.json()).turns;
    assert.equal(
      persistedTurns.length,
      turnsBeforeEdit.length,
      'Earlier persisted exchanges must remain intact',
    );
    assert.equal(persistedTurns.at(-2).content, revisedQuestion);

    const persistenceToggle = page.locator('[data-nex-chat-persistence-toggle]');
    await persistenceToggle.click();
    assert.equal(
      await page.locator('[data-nex-chat-mode]').getAttribute('data-nex-chat-mode'),
      'temporary',
    );
    await page.locator('[data-nex-chat-input]').fill('rascunho privado');
    await page.locator('[data-nex-tab="resources"]').click();
    assert.equal(await page.locator('[data-nex-chat-input]').isVisible(), false);
    await page.locator('[data-nex-tab="chat"]').click();
    assert.equal(await page.locator('[data-nex-chat-input]').inputValue(), 'rascunho privado');
    assert.equal(await page.locator('[data-nex-chat-mode]').getAttribute('data-nex-chat-mode'), 'temporary');
    const settingsButton = page.locator('[data-nex-panel-settings]');
    await settingsButton.click();
    await page.waitForSelector('[data-nex-settings-close]:focus');
    assert.equal(await page.locator('[data-nex-panel]').isVisible(), false);
    await page.keyboard.press('Escape');
    await page.waitForSelector('[data-nex-panel-settings]:focus');
    assert.equal(await page.locator('[data-nex-settings]').count(), 0);
    assert.equal(await page.locator('[data-nex-chat-input]').inputValue(), 'rascunho privado');
    assert.equal(await page.locator('[data-nex-chat-mode]').getAttribute('data-nex-chat-mode'), 'temporary');
    const temporaryQuestion = 'ajuda';
    await page.locator('[data-nex-chat-input]').fill(temporaryQuestion);
    await page.locator('[data-nex-chat-send]').click();
    await page.waitForFunction(
      (expectedQuestion) => {
        const messages = Array.from(
          document.querySelectorAll('[data-nex-chat-messages] > [data-role]'),
        );
        return (
          messages.at(-1)?.getAttribute('data-role') === 'assistant' &&
          messages.at(-2)?.querySelector('p')?.textContent === expectedQuestion
        );
      },
      temporaryQuestion,
      { timeout: 5000 },
    );
    for (const width of [320, 768, 1440]) {
      await page.setViewportSize({ width, height: width < 400 ? 844 : 900 });
      await page.screenshot({ path: path.join(outDir, `nex-chat-temporary-${width}.png`) });
    }
    await page.setViewportSize({ width: 520, height: 680 });
    const temporaryHistoryResponse = await context.request.get(
      `${apiOrigin}/api/v1/nex/conversation?project_id=${encodeURIComponent(project.id)}`,
    );
    const temporaryPersistedTurns = (await temporaryHistoryResponse.json()).turns;
    assert.deepEqual(
      temporaryPersistedTurns.map((turn) => turn.content),
      persistedTurns.map((turn) => turn.content),
      'Temporary turns must not be written to saved history',
    );
    await page.locator('[data-nex-chat-clear]').click();
    const afterTemporaryClear = await context.request.get(
      `${apiOrigin}/api/v1/nex/conversation?project_id=${encodeURIComponent(project.id)}`,
    );
    assert.deepEqual(
      (await afterTemporaryClear.json()).turns.map((turn) => turn.content),
      persistedTurns.map((turn) => turn.content),
      'Clearing a temporary conversation must preserve saved history',
    );
    // Setting up a model does not authorize a new send. Keep the question
    // editable, even when setup completes while the user is typing.
    const setupCalls = [];
    const awaitingSetup = 'Explique esta mensagem';
    await page.route('**/api/v1/nex/assistant', (route) => {
      setupCalls.push(route.request().postDataJSON());
      return route.fulfill({
        status: 503,
        json: {
          error: 'nex_model_unavailable',
          detail: 'Perfil disponível para configuração.',
          setup_assistance: {
            reason: 'intelligence_unconfigured',
            can_auto_configure: true,
            recommended_provider: 'codex',
            recommended_profile: 'fixture',
          },
        },
      });
    });
    const configured = [];
    await page.route('**/api/v1/nex/intelligence/auto-configure', (route) => {
      configured.push(route.request().postDataJSON());
      return route.fulfill({ status: 200, json: { ok: true } });
    });
    await page.locator('[data-nex-chat-input]').fill(awaitingSetup);
    await page.locator('[data-nex-chat-send]').click();
    await page.locator('[data-nex-setup-auto]').click();
    await page.getByText(/Configuração aplicada/).waitFor({ timeout: 5000 });
    assert.equal(await page.locator('[data-nex-chat-input]').inputValue(), awaitingSetup);
    assert.deepEqual(configured, [{ mode: 'AUTO', provider: 'codex', profile: 'fixture' }]);
    for (const width of [320, 768, 1440]) {
      await page.setViewportSize({ width, height: width < 400 ? 844 : 900 });
      await page.screenshot({ path: path.join(outDir, `nex-setup-draft-${width}.png`) });
    }
    assert.equal(setupCalls.length, 1);
    assert.equal(setupCalls[0].persist, false);
    await page.unroute('**/api/v1/nex/intelligence/auto-configure');
    await page.unroute('**/api/v1/nex/assistant');
    await page.setViewportSize({ width: 520, height: 680 });
    await page.locator('[data-nex-chat-input]').fill('');
    await page.locator('[data-nex-chat-clear]').click();

    await persistenceToggle.click();
    assert.equal(
      await page.locator('[data-nex-chat-mode]').getAttribute('data-nex-chat-mode'),
      'saved',
    );
    assert.equal(await page.locator('[data-role="user"] p').last().innerText(), revisedQuestion);

    // The unsubmitted text moves to Workspace Chat only after an explicit
    // click, and remains in the HUD when the Desktop window is unavailable.
    const handoffText = 'continuar investigando a falha do CI';
    const desktopCommandCalls = [];
    await page.route('**/api/v1/desktop/commands', async (route) => {
      desktopCommandCalls.push(await route.request().postDataJSON());
      await route.fulfill({
        status: 409,
        contentType: 'application/json',
        body: JSON.stringify({ error: 'desktop window unavailable' }),
      });
    });
    await page.locator('[data-nex-chat-input]').fill(handoffText);
    await page.locator('[data-nex-chat-open-workspace]').click();
    await page
      .locator('[data-nex-chat-handoff-error]')
      .waitFor({ state: 'visible', timeout: 5000 });
    assert.equal(desktopCommandCalls.length, 1);
    assert.equal(desktopCommandCalls[0].action, 'open-chat');
    assert.equal(desktopCommandCalls[0].project_id, project.id);
    assert.ok(desktopCommandCalls[0].draft.includes(handoffText));
    assert.ok(desktopCommandCalls[0].draft.includes('Contexto da conversa com o NEX'));
    assert.ok(desktopCommandCalls[0].draft.includes('Você: status'));
    assert.equal(await page.locator('[data-nex-chat-input]').inputValue(), handoffText);
    await page.screenshot({ path: path.join(outDir, 'nex-chat-handoff-error-520.png') });

    for (const width of [320, 390, 768, 1440]) {
      await page.setViewportSize({ width, height: width < 400 ? 844 : 900 });
      await page.locator('[data-nex-chat-messages]').evaluate((element) => {
        element.scrollTop = element.scrollHeight;
      });
      await page.screenshot({ path: path.join(outDir, `nex-chat-handoff-error-${width}.png`) });
    }

    await page.route('**/api/v1/nex/assistant', async (route) => {
      if (route.request().method() !== 'POST') {
        await route.continue();
        return;
      }
      await route.fulfill({
        status: 400,
        contentType: 'application/json',
        body: JSON.stringify({ error: 'invalid Nex request' }),
      });
    });
    const rejectedRequest = 'resumir o estado do CI';
    await page.locator('[data-nex-chat-input]').fill(rejectedRequest);
    await page.locator('[data-nex-chat-send]').click();
    await page
      .locator('[data-nex-chat-request-error]')
      .waitFor({ state: 'visible', timeout: 5000 });
    assert.equal(await page.locator('[data-nex-chat-input]').inputValue(), rejectedRequest);
    assert.equal(await page.locator('[data-nex-chat-handoff-error]').count(), 0);
    assert.equal(await page.locator('[data-nex-chat-request-retry]').isVisible(), true);
    assert.equal(
      await page
        .locator('[data-nex-chat-messages]')
        .innerText()
        .then((text) => text.includes('invalid Nex request')),
      false,
      'Raw Core errors must not be shown as assistant messages',
    );
    for (const width of [320, 768, 1440]) {
      await page.setViewportSize({ width, height: width < 400 ? 844 : 900 });
      await page.screenshot({ path: path.join(outDir, `nex-chat-request-error-${width}.png`) });
    }
    await page.unroute('**/api/v1/nex/assistant');

    // A budget refusal must preserve the draft and describe the block locally.
    await page.route('**/api/v1/nex/assistant', async (route) => {
      if (route.request().method() !== 'POST') {
        await route.continue();
        return;
      }
      await route.fulfill({
        status: 402,
        contentType: 'application/json',
        body: JSON.stringify({ error: 'paid_fallback_denied', detail: 'Automatic paid model fallback is disabled by policy.' }),
      });
    });
    await page.locator('[data-nex-chat-request-retry]').click();
    await page.locator('[data-nex-chat-request-error]').filter({ hasText: 'Perfil alternativo bloqueado' }).waitFor();
    assert.equal(await page.locator('[data-nex-chat-input]').inputValue(), rejectedRequest);
    for (const width of [320, 768, 1440]) {
      await page.setViewportSize({ width, height: width < 400 ? 844 : 900 });
      await page.screenshot({ path: path.join(outDir, `nex-budget-refusal-${width}.png`) });
    }
    await page.unroute('**/api/v1/nex/assistant');

    await page.reload({ waitUntil: 'networkidle', timeout: 15000 });
    await page.waitForFunction(
      () => Boolean(window.__nexV2PresenceMetrics) && window.__nexV2Metrics?.rigReady === true,
      null,
      { timeout: 10000 },
    );
    await openPanel();
    await page.waitForFunction(
      () =>
        Array.from(document.querySelectorAll('[data-role="assistant"]')).some((el) =>
          (el.textContent || '').includes('snapshot'),
        ),
      null,
      { timeout: 5000 },
    );
    await page.locator('[data-nex-chat-source="nexus_snapshot"]').first().waitFor({
      state: 'visible',
      timeout: 5000,
    });

    await page.locator('[data-nex-chat-input]').fill('abrir agentes');
    await page.locator('[data-nex-chat-send]').click();
    await page.waitForSelector('[data-nex-proposal="nexus.open.agents"]', { timeout: 5000 });
    await page
      .locator('[data-nex-proposal="nexus.open.agents"] [data-nex-proposal-confirm]')
      .click();
    await page.waitForSelector('[data-nex-proposal="nexus.open.agents"]', {
      state: 'detached',
      timeout: 5000,
    });

    await page.locator('[data-nex-chat-input]').fill('abrir alertas');
    await page.locator('[data-nex-chat-send]').click();
    await page.waitForSelector('[data-nex-proposal="nexus.open.usage"]', { timeout: 5000 });
    await page
      .locator('[data-nex-proposal="nexus.open.usage"] [data-nex-proposal-dismiss]')
      .click();
    await page.waitForSelector('[data-nex-proposal="nexus.open.usage"]', {
      state: 'detached',
      timeout: 5000,
    });

    // 3. Personal memory (@personal) CRUD & reload persistence
    await page.locator('[data-nex-memory-toggle]').click();
    await page.waitForSelector('[data-nex-memory-panel]', { timeout: 5000 });
    await page.locator('[data-nex-memory-key]').fill('idioma');
    await page.locator('[data-nex-memory-value]').fill('pt-BR');
    await page.locator('[data-nex-memory-save]').click();
    await page.waitForFunction(
      () => {
        const text = document.querySelector('[data-nex-memory-panel]')?.textContent || '';
        return text.includes('idioma:') && text.includes('pt-BR');
      },
      null,
      { timeout: 5000 },
    );

    await page.reload({ waitUntil: 'networkidle', timeout: 15000 });
    await page.waitForFunction(
      () => Boolean(window.__nexV2PresenceMetrics) && window.__nexV2Metrics?.rigReady === true,
      null,
      { timeout: 10000 },
    );
    await openPanel();
    await page.locator('[data-nex-memory-toggle]').click();
    await page.waitForFunction(
      () =>
        (document.querySelector('[data-nex-memory-panel]')?.textContent || '').includes('pt-BR'),
      null,
      { timeout: 5000 },
    );
    await page.locator('[data-nex-memory-delete]').first().click();
    await page.waitForFunction(
      () => document.querySelectorAll('[data-nex-memory-delete]').length === 0,
      null,
      { timeout: 5000 },
    );
    await page.locator('[data-nex-memory-toggle]').click();

    // 4. Audited receipts UI, read_hud_summary execution, and Privacy Mode masking
    await page.locator('[data-nex-receipts-toggle]').click();
    await page.waitForSelector('[data-nex-receipts-panel]', { timeout: 5000 });
    await page.waitForFunction(
      () => {
        const list = document.querySelector('[data-nex-receipts-list]');
        if (!list) return false;
        const noFalseSuccess = !list.querySelector('[data-receipt-status="EXECUTED"]');
        const hasDenied = Boolean(list.querySelector('[data-receipt-status="DENIED"]'));
        const hasUnavailable = Boolean(list.querySelector('[data-receipt-status="UNAVAILABLE"]'));
        return noFalseSuccess && hasDenied && hasUnavailable;
      },
      null,
      { timeout: 5000 },
    );

    await page.locator('[data-nex-action-read-hud]').click();
    await page.waitForFunction(
      () =>
        Array.from(
          document.querySelectorAll('[data-nex-receipts-list] [data-receipt-status="EXECUTED"]'),
        ).some((el) => (el.textContent || '').includes('read_hud_summary')),
      null,
      { timeout: 5000 },
    );
    await page.screenshot({ path: path.join(outDir, 'p4-p5-assistant-receipts.png') });

    await page.locator('[data-nex-receipts-toggle]').click();
    await page.locator('[data-nex-threads]').click();
    const threads = page.locator('[data-nex-thread-list]');
    await threads.locator('option[value=""]').waitFor({ state: 'attached' });
    await page.locator('[data-nex-thread-title]').fill('Revisão');
    for (const width of [320,390,768,820,821,1024,1280,1440]) {
      await page.setViewportSize({width,height:width<400?844:900});
      await page.screenshot({path:path.join(outDir,`threads-${width}.png`)});
    }
    await page.setViewportSize({width:520,height:680});
    await page.locator('[data-nex-thread-create]').click();
    await page.locator('[data-nex-threads]').filter({hasText:'Revisão'}).waitFor();
    await settingsButton.click();
    await page.locator('[data-nex-settings-back]').click();
    await page.locator('[data-nex-threads]').filter({hasText:'Revisão'}).waitFor();
    await page.locator('[data-nex-chat-input]').fill('Onde parei ontem?');
    // Synchronize with the specific thread request before checking the response log.
    await Promise.all([
      page.waitForResponse(
        (response) =>
          new URL(response.url()).pathname === '/api/v1/nex/threads/assistant' &&
          response.request().method() === 'POST',
      ),
      page.locator('[data-nex-chat-send]').click(),
    ]);
    await page.locator('[data-nex-chat-source="nexus_snapshot"]').waitFor();
    assert.equal(await page.locator('[data-role="user"]').count(),1);
    assert.deepEqual(
      chatApiResponses.filter(({ endpoint }) => endpoint === '/api/v1/nex/threads/assistant'),
      [{ endpoint: '/api/v1/nex/threads/assistant', method: 'POST', status: 200 }],
    );
    await page.locator('[data-nex-threads]').click();
    await threads.selectOption('');
    await page.locator('[data-nex-thread-open]').click();
    await page.waitForFunction(()=>document.querySelectorAll('[data-role="user"]').length>1);
    assert.ok(!(await page.locator('[data-nex-chat-messages]').innerText()).includes('Onde parei ontem?'));

    // Manage only the synthetic secondary thread. Assert the downloaded
    // contents, not just the existence of a button or a successful response.
    const picker = page.locator('[data-nex-threads]');
    const threadButton = (name) => page.getByRole('button', { name, exact: true });
    await picker.click();
    await page.getByRole('searchbox').fill('Onde parei ontem?');
    await threads.selectOption({ label: 'Revisão' });
    const reviewId = await threads.inputValue();
    assert.ok(reviewId && reviewId !== '_');
    await page.locator('[data-nex-thread-title]').fill('Revisão local');
    await threadButton('Renomear').click();
    await picker.filter({ hasText: 'Revisão local' }).click();
    const [download] = await Promise.all([
      page.waitForEvent('download'),
      threadButton('Exportar').click(),
    ]);
    assert.equal(download.suggestedFilename(), 'nex-conversation.json');
    const exported = JSON.parse(readFileSync(await download.path(), 'utf8'));
    assert.deepEqual(exported.turns.map((turn) => turn.role), ['user', 'assistant']);
    assert.equal(exported.turns[0].content, 'Onde parei ontem?');
    assert.ok(exported.turns[1].content.trim());
    await threadButton('Arquivar').click();
    await picker.click();
    await threads.selectOption(reviewId);
    assert.equal(await page.locator('[data-nex-thread-open]').count(), 0);
    await threadButton('Restaurar').click();
    await page.locator('[data-role="user"]').filter({ hasText: 'Onde parei ontem?' }).waitFor();
    await picker.click();
    await threadButton('Excluir').click();
    await threadButton('Confirmar exclusão').click();
    await picker.click();
    await threads.locator('option[value=""]').waitFor({ state: 'attached' });
    assert.equal(await threads.locator('option').filter({ hasText: 'Revisão local' }).count(), 0);
    await threadButton('Voltar ao chat').click();
    await page.waitForFunction(() => document.querySelectorAll('[data-role="user"]').length > 1);
    const receiptToggle = page.locator('[data-nex-receipts-toggle]');
    await receiptToggle.click();
    const receipts = page.locator('[data-nex-receipts-list] [data-nex-receipt]');
    await receipts.nth(3).waitFor();
    const receiptCount = await receipts.count();
    const privateDraft = 'Rascunho privado de teste';
    const draft = page.locator('[data-nex-chat-input]');
    await draft.fill(privateDraft);
    const privateHistory = await page.locator('[data-role="user"]').allTextContents();
    const sendsBeforePrivacy = sends();
    await settingsButton.click();
    await page.locator('[data-nex-toggle="privacy-mode"]').click();
    await page.locator('[data-nex-settings-close]').click();
    const hiddenChat = page.locator('[data-nex-chat-private]');
    await hiddenChat.waitFor({ state: 'visible' });
    assert.ok((await hiddenChat.innerText()).includes('O chat está oculto'));
    const markup = await hiddenChat.evaluate((node) => node.outerHTML);
    for (const fragment of [privateDraft, ...privateHistory, project.id]) {
      assert.ok(fragment && !markup.includes(fragment), 'Private content must leave the DOM');
    }
    assert.equal(
      await page.locator(
        '[data-nex-chat-input], [data-nex-chat-messages], [data-nex-receipt], [data-nex-chat-open-workspace], [data-nex-writing-open], [data-nex-memory-toggle], [data-nex-threads], [data-nex-cost-confirm]',
      ).count(),
      0,
    );
    await page.screenshot({ path: path.join(outDir, 'p4-p5-assistant-privacy.png') });
    for (const [width, height] of [
      [320, 568], [390, 844], [768, 1024], [820, 900],
      [821, 900], [1024, 768], [1280, 800], [1440, 900],
    ]) {
      await page.setViewportSize({ width, height });
      await hiddenChat.getByRole('button').focus();
      const fits = await hiddenChat.evaluate((node) => {
        const box = node.getBoundingClientRect();
        const action = node.querySelector('button').getBoundingClientRect();
        return node.scrollWidth <= node.clientWidth && box.left >= 0 && box.right <= innerWidth &&
          action.top >= box.top && action.bottom <= box.bottom && action.height >= 44;
      });
      assert.ok(fits, 'Private Chat must fit at ' + width);
      await page.screenshot({ path: path.join(outDir, `nex-chat-private-${width}.png`) });
    }
    assert.equal(sends(), sendsBeforePrivacy);
    await hiddenChat.getByRole('button').press('Enter');
    await page.locator('[data-nex-toggle="privacy-mode"]').click();
    await page.locator('[data-nex-settings-back]').click();
    await draft.waitFor();
    assert.equal(await draft.inputValue(), privateDraft);
    assert.deepEqual(await page.locator('[data-role="user"]').allTextContents(), privateHistory);
    assert.equal(await receipts.count(), receiptCount);
    assert.equal(sends(), sendsBeforePrivacy);

    assert.equal(chatApiResponses.filter((response) => response.method === 'POST' && response.status === 402).length, 1, 'Expected exactly one simulated budget refusal');
    const requestFailures = meaningfulFixtureRequestFailures(collectors.requestFailures);
    assert.equal(chatApiResponses.filter((response) => response.status === 503).length, 1, 'Only the setup fixture should return 503');
    // These deliberate 409/400/402/503 responses exercise the offline Desktop and
    // recoverable chat request error states.
    const consoleErrors = collectors.consoleErrors.filter(
      (error) =>
        !(error.includes('/api/v1/desktop/commands') && /\b409\b/.test(error)) &&
        !(error.includes('/api/v1/nex/assistant') && /\b(?:400|402|503)\b/.test(error)),
    );
    assert.equal(
      collectors.pageErrors.length,
      0,
      `Page errors: ${collectors.pageErrors.join('; ')}`,
    );
    assert.equal(consoleErrors.length, 0, `Console errors: ${consoleErrors.join('; ')}`);
    assert.equal(requestFailures.length, 0, `Request failures: ${requestFailures.join('; ')}`);

    const summary = {
      authVerified: true,
      csrfEnforced: true,
      forbiddenBlocked: 3,
      idempotentConfirmVerified: true,
      durableChatVerified: true,
      personalMemoryCrudVerified: true,
      receiptsVerified: receiptCount,
      privacyMaskingVerified: true,
      chatPrivacyNoSensitiveDOM: true,
      chatPrivacyRestoresDraftWithoutResend: true,
      workspaceHandoffDraftVerified: true,
      handoffFailurePreservesDraft: true,
      setupPreservesDraftWithoutResend: true,
      regenerateConfirmedOnce: true,
      regenerateCancelAndFocusVerified: true,
      regenerateReplacesSavedPair: true,
      copyReplyVerified: true,
      copyFailureVerified: true,
      chatRequestErrorPreservesDraft: true,
      budgetRefusalPreservesDraft: true,
      editLatestPersistedExchangeVerified: true,
      conversationIsolationVerified: true,
      conversationSearchRenameExportArchiveRestoreDeleteVerified: true,
      temporaryModeAndDraftSurviveTabSwitch: true,
      settingsPreserveDraftModeSelectionAndFocus: true,
      temporaryChatNotPersistedVerified: true,
      temporaryClearPreservesSavedHistory: true,
      goToLatestAfterScrollVerified: true,
      pageErrors: collectors.pageErrors.length,
      consoleErrors: consoleErrors.length,
      requestFailures: requestFailures.length,
    };
    writeFileSync(path.join(outDir, 'summary.json'), `${JSON.stringify(summary, null, 2)}\n`);
    console.log('Nex 2.0 P4/P5 Assistant & Actions E2E: PASS', JSON.stringify(summary));
  } catch (error) {
    console.error('Nex 2.0 P4/P5 Assistant & Actions E2E: FAIL:', error);
    console.error('Server output:\n' + getOutput());
    process.exitCode = 1;
  } finally {
    if (unauthApi) await unauthApi.dispose().catch(() => {});
    if (context) await context.close().catch(() => {});
    if (browser) await browser.close().catch(() => {});
    await terminateProcess(server);
  }
}

await main();
