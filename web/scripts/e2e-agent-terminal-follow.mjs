#!/usr/bin/env node
// Browser E2E for AgentTerminal follow/lease consent. The API and xterm are
// real Nexus code; only the provider WebSocket is controlled by the harness.
import assert from 'node:assert/strict';
import { existsSync, mkdirSync, rmSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import {
  launchFixtureBrowser,
  meaningfulFixtureRequestFailures,
  seedFixtureProject,
  startFixtureServer,
  terminateProcess,
} from './e2e-fixture.mjs';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, '..', '..');
const artifacts =
  process.env.NEXUS_E2E_ARTIFACTS_DIR || path.join(repoRoot, '.tempmediaStorage/follow-agent');
if (!existsSync(artifacts)) mkdirSync(artifacts, { recursive: true });

async function main() {
  console.log('=== Agent terminal follow and lease consent E2E ===');
  const { server, bootstrapUrl, isolatedDataDir, isolatedProjectPath, getOutput } =
    await startFixtureServer();
  let browser;
  let context;
  let page;
  let collectors;
  const sockets = [];
  const seeded = new WeakSet();
  const socketUrls = [];
  const clientFrames = [];
  let runtimeActive = false;
  let launchRequests = 0;
  const waitForSocketCount = async (expected) => {
    const deadline = Date.now() + 5000;
    while (sockets.length < expected && Date.now() < deadline) await page.waitForTimeout(50);
    assert.equal(sockets.length, expected, `expected ${expected} terminal socket(s)`);
  };
  try {
    ({ browser, context, page, collectors } = await launchFixtureBrowser(bootstrapUrl, {
      clearStorage: false,
    }));
    await page.setViewportSize({ width: 1440, height: 900 });
    const { project, apiOrigin } = await seedFixtureProject(
      context,
      bootstrapUrl,
      isolatedProjectPath,
    );
    const sessionResponse = await context.request.get(`${apiOrigin}/api/v1/session`);
    assert.equal(sessionResponse.status(), 200, 'fixture session must be authenticated');
    const session = await sessionResponse.json();
    const createAgent = await context.request.post(
      `${apiOrigin}/api/v1/projects/${project.id}/agents`,
      {
        headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': session.csrf_token },
        data: { name: 'Follow Agent E2E', role: 'developer' },
      },
    );
    assert.equal(createAgent.status(), 201, 'Agent must be created through the real API');
    const agent = await createAgent.json();
    const terminalPath = `/api/v1/agents/${agent.id}/terminal`;

    page.on('request', (request) => {
      if (request.method() !== 'POST') return;
      const pathname = new URL(request.url()).pathname;
      if (/^\/api\/v1\/agents\/[^/]+\/(start|recover|ask)$/.test(pathname)) {
        launchRequests += 1;
      }
      if (pathname === '/api/v1/runtimes') launchRequests += 1;
    });

    // Model the server's runtime projection so this browser E2E can exercise
    // live and stopped attach states without starting a real provider process.
    await page.route('**/api/v1/runtimes*', async (route) => {
      const runtimes = runtimeActive
        ? [
            {
              runtime_id: 'runtime_e2e_active',
              agent_id: agent.id,
              provider_id: 'fake',
              profile_id: 'default',
              state: 'RUNNING',
            },
          ]
        : [];
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify(runtimes),
      });
    });

    await page.routeWebSocket(
      (url) => {
        if (url.pathname !== terminalPath) return false;
        socketUrls.push(new URL(url.toString()));
        return true;
      },
      (socket) => {
        sockets.push(socket);
        socket.onMessage((message) => {
          try {
            clientFrames.push(JSON.parse(String(message)));
          } catch {
            clientFrames.push({ type: 'invalid-frame' });
          }
          const latest = clientFrames[clientFrames.length - 1];
          if (latest?.type === 'lease_acquire') {
            socket.send(JSON.stringify({ type: 'lease', role: 'CONTROL' }));
          }
        });
        setTimeout(() => {
          socket.send(JSON.stringify({ type: 'lease', role: 'VIEW_ONLY' }));
          socket.send(
            JSON.stringify({
              type: 'output',
              data: Array.from({ length: 70 }, (_, index) => `FOLLOW_E2E_BASE_${index}\r\n`).join(
                '',
              ),
            }),
          );
          seeded.add(socket);
        }, 20);
      },
    );

    await page.goto(`${apiOrigin}/p/${encodeURIComponent(project.id)}/agents/${agent.id}`, {
      waitUntil: 'domcontentloaded',
      timeout: 15000,
    });
    await page.locator('.nx-agent-terminal__xterm .xterm').waitFor({
      state: 'visible',
      timeout: 15000,
    });
    await page
      .getByText(/Agent disconnected|Agente desconectado/i)
      .waitFor({ state: 'visible', timeout: 10000 });
    assert.equal(sockets.length, 0, 'stopped Agent must not attempt a terminal WebSocket attach');
    assert.equal(launchRequests, 0, 'viewing a stopped Agent must not launch or recover a runtime');

    const initialPrompt = 'Investigue a falha inicial uma única vez';
    const initialPromptId = 'initial-prompt-follow-e2e';
    const workspaceKey = `iapro:nexus:workbench:${project.id}:v4`;
    await page.waitForTimeout(650);
    const persistedLayoutResponse = await context.request.get(
      `${apiOrigin}/api/v1/projects/${project.id}/layout`,
    );
    assert.equal(persistedLayoutResponse.status(), 200, 'fixture workspace layout must load');
    const persistedLayout = await persistedLayoutResponse.json();
    const localLayout = await page.evaluate((key) => localStorage.getItem(key), workspaceKey);
    const model = JSON.parse(persistedLayout.layout || localLayout || '{}');
    const findSurface = (node) => {
      if (!node) return undefined;
      if (node.kind === 'stack') {
        return node.tabs.find(
          (item) => item.type === 'terminal' && item.data?.agentId === agent.id,
        );
      }
      return findSurface(node.first) || findSurface(node.second);
    };
    const surface = findSurface(model.model?.root || model.root);
    assert.ok(surface, 'Agent terminal surface must be present in the saved workspace');
    surface.data = {
      ...surface.data,
      initialPrompt,
      initialPromptId,
    };
    const saveLayoutResponse = await context.request.put(
      `${apiOrigin}/api/v1/projects/${project.id}/layout`,
      {
        headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': session.csrf_token },
        data: { layout: JSON.stringify(model), revision: persistedLayout.revision || 0 },
      },
    );
    assert.equal(saveLayoutResponse.status(), 200, 'fixture one-shot prompt must persist');

    // Reload from an inactive generation to a live projection. The first
    // unmount also exercises xterm teardown before mounting a live terminal.
    runtimeActive = true;
    await page.reload({ waitUntil: 'domcontentloaded', timeout: 15000 });
    await page.locator('.nx-agent-terminal__xterm .xterm').waitFor({
      state: 'visible',
      timeout: 15000,
    });
    await page.getByRole('button', { name: /Take control|Assumir controle/i }).waitFor({
      state: 'visible',
      timeout: 10000,
    });
    assert.equal(sockets.length, 1, 'Agent terminal must attach one WebSocket');
    assert.equal(
      clientFrames.some((frame) => frame.type === 'lease_acquire'),
      false,
      'WebSocket attach must not request input lease',
    );

    const follow = page.locator('[data-tour="agent-terminal-follow"]');
    await follow.waitFor({ state: 'visible', timeout: 5000 });
    await page.waitForFunction(() =>
      document.querySelector('.xterm-rows')?.textContent?.includes('FOLLOW_E2E_BASE_69'),
    );
    // Both the live view action and the optional tour must be independently reachable.
    assert.ok(
      await follow.evaluate((button) => {
        const rect = button.getBoundingClientRect();
        return button.contains(
          document.elementFromPoint(rect.x + rect.width / 2, rect.y + rect.height / 2),
        );
      }),
      'follow button must be unobstructed without scrolling the toolbar',
    );
    await page.screenshot({ path: path.join(artifacts, 'agent-terminal-live.png') });

    // A small terminal window keeps every action in sight, on more rows if needed.
    const toolbar = page.locator('.nx-agent-terminal__toolbar--actions');
    const narrow = (width) =>
      toolbar.evaluate((bar, value) => (bar.parentElement.style.width = value), width);
    await narrow('360px');
    const hidden = await toolbar.evaluate((bar) => {
      const box = bar.getBoundingClientRect();
      return [...bar.querySelectorAll('button, select')]
        .filter((control) => {
          const own = control.getBoundingClientRect();
          return own.width > 0 && (own.left < box.left - 1 || own.right > box.right + 1);
        })
        .map((control) => control.getAttribute('aria-label') || control.textContent.trim());
    });
    await toolbar.screenshot({ path: path.join(artifacts, 'agent-terminal-narrow-toolbar.png') });
    assert.deepEqual(hidden, [], 'a narrow window must not push actions out of sight');
    await narrow('');
    await follow.focus();
    await page.keyboard.press('Space');
    assert.equal(await follow.getAttribute('aria-pressed'), 'false');
    await page.keyboard.press('Enter');
    assert.equal(await follow.getAttribute('aria-pressed'), 'true');
    await follow.click();
    assert.equal(await follow.getAttribute('aria-pressed'), 'false');
    const viewport = page.locator('.xterm-viewport');
    const before = await viewport.evaluate((element) => ({
      top: element.scrollTop,
      max: element.scrollHeight - element.clientHeight,
    }));
    assert.ok(
      before.max > 0,
      `fixture output must make scrollback measurable: ${JSON.stringify(before)}`,
    );

    sockets[0].send(
      JSON.stringify({
        type: 'output',
        data: Array.from({ length: 25 }, (_, index) => `FOLLOW_E2E_PAUSED_${index}\r\n`).join(''),
      }),
    );
    await page.waitForFunction(
      () => (document.querySelector('.xterm-viewport')?.scrollHeight || 0) > 0,
    );
    await page.waitForTimeout(150);
    const paused = await viewport.evaluate((element) => ({
      top: element.scrollTop,
      max: element.scrollHeight - element.clientHeight,
    }));
    assert.ok(
      Math.abs(paused.top - before.top) <= 2,
      `paused view must stay at its prior scroll position: ${JSON.stringify({ before, paused })}`,
    );

    await follow.click();
    assert.equal(await follow.getAttribute('aria-pressed'), 'true');
    await page.waitForFunction(() => {
      const element = document.querySelector('.xterm-viewport');
      return Boolean(
        element && element.scrollTop >= element.scrollHeight - element.clientHeight - 2,
      );
    });

    await page.locator('.nx-agent-terminal__xterm .xterm-screen').click();
    await page.keyboard.type('z');
    await page.waitForTimeout(100);
    assert.equal(
      clientFrames.some((frame) => frame.type === 'input'),
      false,
      'typing in VIEW_ONLY must not forward PTY input',
    );
    assert.equal(
      clientFrames.some((frame) => frame.type === 'lease_acquire'),
      false,
      'typing in VIEW_ONLY must not acquire an input lease',
    );

    await page.getByRole('button', { name: /Take control|Assumir controle/i }).click();
    await page.waitForFunction(() => !document.querySelector('[data-role="VIEW_ONLY"]'));
    assert.equal(
      clientFrames.filter((frame) => frame.type === 'lease_acquire').length,
      1,
      'the explicit control button must request one lease',
    );
    await page.locator('.nx-agent-terminal__xterm .xterm-screen').click();
    await page.keyboard.type('q');
    await page.waitForTimeout(100);
    assert.equal(
      clientFrames.some((frame) => frame.type === 'input' && frame.data === 'q'),
      true,
      'input must be forwarded only after the explicit lease is granted',
    );
    const initialPromptDeadline = Date.now() + 5000;
    while (
      clientFrames.filter((frame) => frame.type === 'input' && frame.data === `${initialPrompt}\n`)
        .length !== 1 &&
      Date.now() < initialPromptDeadline
    ) {
      await page.waitForTimeout(50);
    }
    assert.equal(
      clientFrames.filter((frame) => frame.type === 'input' && frame.data === `${initialPrompt}\n`)
        .length,
      1,
      'initial Agent prompt is delivered once after control is granted',
    );
    assert.equal(
      clientFrames.find((frame) => frame.type === 'input' && frame.data === `${initialPrompt}\n`)
        ?.id,
      initialPromptId,
      'initial prompt input must carry its stable delivery ID',
    );
    await context.route(`**/api/v1/projects/${project.id}/layout`, async (route) => {
      if (route.request().method() === 'PUT') {
        return route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({ revision: persistedLayout.revision || 0 }),
        });
      }
      return route.continue();
    });
    sockets[0].send(JSON.stringify({ type: 'input_ack', id: initialPromptId }));
    await page.waitForFunction(
      ({ key, targetAgentId }) => {
        const saved = localStorage.getItem(key);
        if (!saved) return false;
        const findSurface = (node) => {
          if (!node) return undefined;
          if (node.kind === 'stack') {
            return node.tabs.find(
              (item) => item.type === 'terminal' && item.data?.agentId === targetAgentId,
            );
          }
          return findSurface(node.first) || findSurface(node.second);
        };
        const model = JSON.parse(saved);
        const surface = findSurface(model.model?.root || model.root);
        return !surface?.data?.initialPrompt && !surface?.data?.initialPromptId;
      },
      { key: workspaceKey, targetAgentId: agent.id },
    );
    const receiptKey = `iapro:nexus:terminal-initial-prompt:v1:${encodeURIComponent(agent.id)}:${encodeURIComponent(initialPromptId)}`;
    assert.equal(
      await page.evaluate((key) => localStorage.getItem(key), receiptKey),
      'acknowledged',
    );
    const staleRemoteLayout = await context.request.get(
      `${apiOrigin}/api/v1/projects/${project.id}/layout`,
    );
    assert.equal(staleRemoteLayout.status(), 200);
    assert.match(
      (await staleRemoteLayout.json()).layout,
      /Investigue a falha inicial uma única vez/,
      'the fixture must retain the stale remote prompt during the reload check',
    );

    // The fixture intentionally leaves the server layout stale. Reload must
    // consult the durable receipt before any prompt can be sent again.
    await page.reload({ waitUntil: 'domcontentloaded', timeout: 15000 });
    await page.locator('.nx-agent-terminal__xterm .xterm').waitFor({
      state: 'visible',
      timeout: 15000,
    });
    const reloadedPromptState = await page.evaluate((key) => {
      const saved = localStorage.getItem(key);
      if (!saved) return null;
      const findSurface = (node) => {
        if (!node) return undefined;
        if (node.kind === 'stack') {
          return node.tabs.find((item) => item.type === 'terminal' && item.data?.initialPrompt);
        }
        return findSurface(node.first) || findSurface(node.second);
      };
      const layout = JSON.parse(saved);
      const surface = findSurface(layout.model?.root || layout.root);
      return surface?.data
        ? { id: surface.data.initialPromptId || '', prompt: surface.data.initialPrompt || '' }
        : null;
    }, workspaceKey);
    await page.getByRole('button', { name: /Take control|Assumir controle/i }).click();
    await page.waitForFunction(() => !document.querySelector('[data-role="VIEW_ONLY"]'));
    assert.equal(
      clientFrames.filter((frame) => frame.type === 'input' && frame.data === `${initialPrompt}\n`)
        .length,
      1,
      `a stale server layout must not resend an acknowledged prompt after reload; receipt=${await page.evaluate((key) => localStorage.getItem(key), receiptKey)}; prompt=${JSON.stringify(reloadedPromptState)}`,
    );

    sockets[1].send(JSON.stringify({ type: 'lease', role: 'VIEW_ONLY' }));
    await page.locator('[data-role="VIEW_ONLY"]').waitFor({ state: 'visible', timeout: 5000 });
    sockets[1].send(
      JSON.stringify({
        type: 'promotion',
        role: 'STARTING',
        id: 'runtime-change-e2e-mission',
        prompt: 'Crie uma Mission preservada durante troca de runtime',
      }),
    );
    sockets[1].send(
      JSON.stringify({
        type: 'runtime_changed',
        data: JSON.stringify({ new_runtime_id: 'runtime_e2e_next' }),
      }),
    );
    await waitForSocketCount(3);
    assert.equal(
      socketUrls[2]?.searchParams.get('runtime_id'),
      'runtime_e2e_next',
      'runtime_changed must attach to the runtime id supplied by the server',
    );
    assert.equal(
      clientFrames.filter((frame) => frame.type === 'input' && frame.data === `${initialPrompt}\n`)
        .length,
      1,
      'runtime rebind must never resend an initial prompt already delivered to the Agent',
    );
    await page.waitForFunction(() => document.querySelectorAll('.xterm').length > 0);
    const dismissRecovery = page.getByRole('button', {
      name: /Discard preserved Mission request|Descartar solicitud preservada de Mission|Descartar pedido preservado da Mission/i,
    });
    await dismissRecovery.waitFor({ state: 'visible', timeout: 5000 });
    assert.equal(
      await page
        .getByRole('textbox', {
          name: /Preserved request|Solicitud conservada|Pedido preservado/i,
        })
        .inputValue(),
      'Crie uma Mission preservada durante troca de runtime',
      'runtime rebinding must preserve the in-flight Mission prompt',
    );
    assert.equal(
      clientFrames.filter((frame) => frame.type === 'lease_acquire').length,
      2,
      'runtime rebinding must not silently reacquire the input lease',
    );
    await dismissRecovery.click();
    await dismissRecovery.waitFor({ state: 'detached' });

    const terminalBeforeRecovery = await page
      .locator('.nx-agent-terminal__xterm .xterm')
      .boundingBox();
    const terminalRowsBeforeRecovery = await page.locator('.xterm-rows > div').count();
    // Every frame counts: a resize that reverts still redraws the CLI twice.
    await page.evaluate(() => {
      const seen = (window.__terminalRows = new Set());
      const watch = () => {
        seen.add(document.querySelectorAll('.xterm-rows > div').length);
        window.__terminalRowsWatch = requestAnimationFrame(watch);
      };
      watch();
    });
    sockets[2].send(
      JSON.stringify({
        type: 'promotion',
        role: 'STARTING',
        id: 'recovery-e2e-mission',
        prompt: 'Crie uma Mission preservada no E2E',
      }),
    );
    await sockets[2].close({ code: 1001, reason: 'exercise reconnect' });
    await waitForSocketCount(4);
    await page.waitForFunction(() => document.querySelectorAll('.xterm').length > 0);
    await dismissRecovery.waitFor({ state: 'visible', timeout: 5000 });
    const terminalAfterRecovery = await page
      .locator('.nx-agent-terminal__xterm .xterm')
      .boundingBox();
    assert.equal(
      Math.round(terminalAfterRecovery.height),
      Math.round(terminalBeforeRecovery.height),
      'Mission recovery overlay must not shrink the live terminal grid',
    );
    assert.equal(
      await page.locator('.xterm-rows > div').count(),
      terminalRowsBeforeRecovery,
      'Mission recovery overlay must not change terminal row count',
    );
    // Long enough for the transport message to come and go after the reconnect.
    await page.waitForTimeout(3000);
    assert.deepEqual(
      await page.evaluate(() => {
        cancelAnimationFrame(window.__terminalRowsWatch);
        return [...window.__terminalRows];
      }),
      [terminalRowsBeforeRecovery],
      'reconnecting must not resize the terminal, not even for a moment',
    );
    await page.screenshot({ path: path.join(artifacts, 'agent-terminal-recovery-overlay.png') });

    await page.getByRole('button', { name: /Take control|Assumir controle/i }).click();
    await page.waitForFunction(() => !document.querySelector('[data-role="VIEW_ONLY"]'));
    await page
      .getByRole('button', {
        name: /Put request back in terminal|Devolver la solicitud al terminal|Reinserir pedido no terminal/i,
      })
      .click();
    await page.waitForFunction(() =>
      Boolean(
        document
          .querySelector('.nx-agent-terminal__xterm .xterm')
          ?.contains(document.activeElement),
      ),
    );
    await dismissRecovery.waitFor({ state: 'visible', timeout: 5000 });
    await dismissRecovery.click();
    await dismissRecovery.waitFor({ state: 'detached' });
    await page.waitForFunction(() =>
      Boolean(
        document
          .querySelector('.nx-agent-terminal__xterm .xterm')
          ?.contains(document.activeElement),
      ),
    );

    const reconnectPrompt = 'Crie uma Mission enquanto o terminal reconecta';
    sockets[3].send(
      JSON.stringify({
        type: 'promotion',
        role: 'STARTING',
        id: '',
        prompt: reconnectPrompt,
      }),
    );
    await sockets[3].close({ code: 1001, reason: 'exercise Mission completion after reconnect' });
    await waitForSocketCount(5);
    await dismissRecovery.waitFor({ state: 'visible', timeout: 5000 });
    sockets[4].send(
      JSON.stringify({
        type: 'promotion',
        role: 'PROMOTED',
        id: '',
        prompt: reconnectPrompt,
      }),
    );
    await dismissRecovery.waitFor({ state: 'detached', timeout: 5000 });

    const blockedPrompt = 'Revise o pedido da Mission bloqueada';
    sockets[4].send(
      JSON.stringify({
        type: 'promotion',
        role: 'BLOCKED',
        code: 'MISSION_ADMISSION_BLOCKED',
        id: 'blocked-reload-e2e',
        prompt: blockedPrompt,
      }),
    );
    await dismissRecovery.waitFor({ state: 'visible', timeout: 5000 });
    await page.reload({ waitUntil: 'domcontentloaded', timeout: 15000 });
    await page.locator('.nx-agent-terminal__xterm .xterm').waitFor({
      state: 'visible',
      timeout: 15000,
    });
    const restoredBlockedPrompt = page.getByRole('textbox', {
      name: /Preserved request|Solicitud conservada|Pedido preservado/i,
    });
    await restoredBlockedPrompt.waitFor({ state: 'visible', timeout: 5000 });
    assert.equal(await restoredBlockedPrompt.inputValue(), blockedPrompt);
    const dismissPersistedRecovery = page.getByRole('button', {
      name: /Discard preserved Mission request|Descartar solicitud preservada de Mission|Descartar pedido preservado da Mission/i,
    });
    await dismissPersistedRecovery.click();
    await dismissPersistedRecovery.waitFor({ state: 'detached' });

    await sockets[5].close({ code: 1001, reason: 'verify dismissed recovery stays cleared' });
    await waitForSocketCount(7);
    assert.equal(
      await dismissRecovery.count(),
      0,
      'a dismissed or promoted Mission prompt must not reappear after another disconnect',
    );

    // A keyboard nobody holds: looking takes nothing, writing takes it once.
    const acquires = () => clientFrames.filter((frame) => frame.type === 'lease_acquire').length;
    assert.equal(socketUrls[0].searchParams.get('mode'), 'view', 'attach must be view only');
    const acquiredBefore = acquires();
    // Sent before the opening frames, it would be undone by them.
    const seedDeadline = Date.now() + 5000;
    while (!seeded.has(sockets[6]) && Date.now() < seedDeadline) await page.waitForTimeout(20);
    assert.ok(seeded.has(sockets[6]), 'the last socket never sent its opening frames');
    sockets[6].send(JSON.stringify({ type: 'lease', role: 'VIEW_ONLY', code: 'LEASE_FREE' }));
    await page
      .getByText(/TYPE TO TAKE OVER|DIGITE PARA ASSUMIR|ESCRIBE PARA TOMARLO/i)
      .first()
      .waitFor({ state: 'visible', timeout: 5000 });
    assert.equal(acquires(), acquiredBefore, 'a free keyboard must not be taken by looking');
    await page.screenshot({ path: path.join(artifacts, 'agent-terminal-keyboard-free.png') });
    await page.locator('.nx-agent-terminal__xterm .xterm-screen').click();
    assert.equal(acquires(), acquiredBefore, 'clicking the terminal must not take the keyboard');
    await page.keyboard.type('k');
    const freeDeadline = Date.now() + 5000;
    while (
      !clientFrames.some((frame) => frame.type === 'input' && frame.data === 'k') &&
      Date.now() < freeDeadline
    ) {
      await page.waitForTimeout(50);
    }
    assert.equal(acquires(), acquiredBefore + 1, 'writing takes the free keyboard once');
    assert.equal(
      clientFrames.filter((frame) => frame.type === 'input' && frame.data === 'k').length,
      1,
      'what was typed to take the keyboard is delivered once',
    );

    // The ended projection must not reattach or issue any start/recover call.
    runtimeActive = false;
    await page.reload({ waitUntil: 'domcontentloaded', timeout: 15000 });
    await page
      .getByText(/Agent disconnected|Agente desconectado/i)
      .waitFor({ state: 'visible', timeout: 10000 });
    assert.equal(sockets.length, 7, 'ended runtime must not create another terminal WebSocket');
    assert.equal(launchRequests, 0, 'terminal viewing must not launch or revive a runtime');

    const updateInitialPrompt = async (id, prompt) => {
      const response = await context.request.get(
        `${apiOrigin}/api/v1/projects/${project.id}/layout`,
      );
      assert.equal(response.status(), 200, 'current remote layout must load before prompt setup');
      const current = await response.json();
      const nextLayout = JSON.parse(current.layout || '{}');
      const findTerminal = (node) => {
        if (!node) return undefined;
        if (node.kind === 'stack') {
          return node.tabs.find(
            (item) => item.type === 'terminal' && item.data?.agentId === agent.id,
          );
        }
        return findTerminal(node.first) || findTerminal(node.second);
      };
      const terminal = findTerminal(nextLayout.model?.root || nextLayout.root);
      assert.ok(terminal, 'remote workspace must retain the Agent terminal surface');
      terminal.data = { ...terminal.data, initialPrompt: prompt, initialPromptId: id };
      const saved = await context.request.put(`${apiOrigin}/api/v1/projects/${project.id}/layout`, {
        headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': session.csrf_token },
        data: { layout: JSON.stringify(nextLayout), revision: current.revision || 0 },
      });
      assert.equal(saved.status(), 200, 'updated initial prompt must persist on the remote layout');
      await page.evaluate((key) => localStorage.removeItem(key), workspaceKey);
    };

    const attachInitialPrompt = async (id, prompt) => {
      await updateInitialPrompt(id, prompt);
      await page.reload({ waitUntil: 'domcontentloaded', timeout: 15000 });
      await page.locator('.nx-agent-terminal__xterm .xterm').waitFor({
        state: 'visible',
        timeout: 15000,
      });
      await page.getByRole('button', { name: /Take control|Assumir controle/i }).click();
      await page.waitForFunction(() => !document.querySelector('[data-role="VIEW_ONLY"]'));
      const deadline = Date.now() + 5000;
      while (
        !clientFrames.some((frame) => frame.type === 'input' && frame.id === id) &&
        Date.now() < deadline
      ) {
        await page.waitForTimeout(50);
      }
      assert.equal(
        clientFrames.filter((frame) => frame.type === 'input' && frame.id === id).length,
        1,
        'each new initial prompt ID must be sent once before its receipt is resolved',
      );
      return sockets[sockets.length - 1];
    };

    runtimeActive = true;
    const rejectedPromptId = 'initial-prompt-rejected-recovery-e2e';
    const rejectedPrompt = 'Revise a solicitação inicial rejeitada';
    const rejectedSocket = await attachInitialPrompt(rejectedPromptId, rejectedPrompt);
    rejectedSocket.send(JSON.stringify({ type: 'input_rejected', id: rejectedPromptId }));
    const restoreInitialPrompt = page.getByRole('button', {
      name: /Put request back in terminal|Devolver la solicitud al terminal|Reinserir pedido no terminal/i,
    });
    await restoreInitialPrompt.waitFor({ state: 'visible', timeout: 5000 });
    await restoreInitialPrompt.click();
    await page.waitForFunction(() =>
      Boolean(
        document
          .querySelector('.nx-agent-terminal__xterm .xterm')
          ?.contains(document.activeElement),
      ),
    );
    await page.keyboard.press('Enter');
    const rejectedReceiptKey = `iapro:nexus:terminal-initial-prompt:v1:${encodeURIComponent(agent.id)}:${encodeURIComponent(rejectedPromptId)}`;
    await page.waitForFunction(
      (key) => localStorage.getItem(key) === 'discarded',
      rejectedReceiptKey,
    );
    assert.ok(
      clientFrames.some((frame) => frame.type === 'input' && frame.data === '\r'),
      'pressing Enter after restoring a rejected prompt must forward the manual terminal input',
    );
    assert.equal(
      clientFrames.filter((frame) => frame.type === 'input' && frame.id === rejectedPromptId)
        .length,
      1,
      'manual reinsertion must not cause a later automatic retry of the rejected request',
    );

    const lostAckPromptId = 'initial-prompt-lost-ack-e2e';
    const lostAckPrompt = 'Revise o pedido com confirmação perdida';
    const lostAckSocket = await attachInitialPrompt(lostAckPromptId, lostAckPrompt);
    const lostAckSocketIndex = sockets.length - 1;
    await lostAckSocket.close({ code: 1001, reason: 'lose initial prompt ACK' });
    const recoveryPrompt = page.getByRole('textbox', {
      name: /Preserved request|Solicitud conservada|Pedido preservado/i,
    });
    await recoveryPrompt.waitFor({ state: 'visible', timeout: 5000 });
    assert.equal(await recoveryPrompt.inputValue(), lostAckPrompt);
    const lostAckReceiptKey = `iapro:nexus:terminal-initial-prompt:v1:${encodeURIComponent(agent.id)}:${encodeURIComponent(lostAckPromptId)}`;
    assert.equal(
      await page.evaluate((key) => localStorage.getItem(key), lostAckReceiptKey),
      'pending',
    );
    await waitForSocketCount(lostAckSocketIndex + 2);
    await page.waitForTimeout(350);
    assert.equal(
      clientFrames.filter((frame) => frame.type === 'input' && frame.id === lostAckPromptId).length,
      1,
      'reconnect must preserve an unconfirmed request without resending it',
    );
    const recoveredAckSocket = sockets.at(-1);
    assert.ok(recoveredAckSocket, 'reconnected terminal socket must be available');
    recoveredAckSocket.send(
      JSON.stringify({
        type: 'promotion',
        role: 'PROMOTED',
        id: lostAckPromptId,
        admission_id: `admission-${lostAckPromptId}`,
        prompt: lostAckPrompt,
      }),
    );
    await page.waitForFunction(
      (key) => localStorage.getItem(key) === 'acknowledged',
      lostAckReceiptKey,
    );
    await page.waitForFunction(
      ({ key, targetAgentId }) => {
        const saved = localStorage.getItem(key);
        if (!saved) return false;
        const findSurface = (node) => {
          if (!node) return undefined;
          if (node.kind === 'stack') {
            return node.tabs.find(
              (item) => item.type === 'terminal' && item.data?.agentId === targetAgentId,
            );
          }
          return findSurface(node.first) || findSurface(node.second);
        };
        const model = JSON.parse(saved);
        const surface = findSurface(model.model?.root || model.root);
        return !surface?.data?.initialPrompt && !surface?.data?.initialPromptId;
      },
      { key: workspaceKey, targetAgentId: agent.id },
    );
    assert.equal(await recoveryPrompt.count(), 0, 'confirmed Mission delivery clears recovery UI');

    const timedOutPromptId = 'initial-prompt-ack-timeout-e2e';
    const timedOutPrompt = 'Revise o pedido sem ACK do servidor';
    const timedOutSocket = await attachInitialPrompt(timedOutPromptId, timedOutPrompt);
    const timedOutRecoveryPrompt = page.getByRole('textbox', {
      name: /Preserved request|Solicitud conservada|Pedido preservado/i,
    });
    await page.waitForTimeout(7000);
    timedOutSocket.send(
      JSON.stringify({
        type: 'promotion',
        role: 'STARTING',
        id: timedOutPromptId,
        prompt: timedOutPrompt,
      }),
    );
    await page.waitForTimeout(4000);
    assert.equal(
      await timedOutRecoveryPrompt.count(),
      0,
      'active Mission admission must extend the initial prompt ACK deadline',
    );
    await timedOutRecoveryPrompt.waitFor({ state: 'visible', timeout: 15000 });
    assert.equal(await timedOutRecoveryPrompt.inputValue(), timedOutPrompt);
    const timedOutReceiptKey = `iapro:nexus:terminal-initial-prompt:v1:${encodeURIComponent(agent.id)}:${encodeURIComponent(timedOutPromptId)}`;
    assert.equal(
      await page.evaluate((key) => localStorage.getItem(key), timedOutReceiptKey),
      'pending',
    );
    assert.equal(
      clientFrames.filter((frame) => frame.type === 'input' && frame.id === timedOutPromptId)
        .length,
      1,
      'ACK timeout must surface recovery and never resend the request automatically',
    );

    assert.equal(collectors.pageErrors.length, 0, collectors.pageErrors.join(' | '));

    await page.screenshot({ path: path.join(artifacts, 'agent-terminal-follow.png') });
    console.log('PASS stopped Agent does not attach or launch; live Agent attaches without launch');
    console.log('PASS ended Agent does not reconnect or revive after terminal teardown');
    console.log('PASS attach is VIEW_ONLY; no lease is requested automatically');
    console.log('PASS a free keyboard is taken only by writing, and only once');
    console.log('PASS explicit pause preserves scroll position and resume follows live output');
    console.log('PASS keyboard input requires explicit lease; revoke/reconnect remains VIEW_ONLY');
    console.log(
      'PASS Mission recovery can be dismissed offline and does not return on later disconnects',
    );
    console.log('PASS slow desktop Mission admission renews the initial-prompt ACK deadline');
    assert.equal(collectors.pageErrors.length, 0, collectors.pageErrors.join(' | '));
    assert.deepEqual(meaningfulFixtureRequestFailures(collectors.requestFailures), []);
  } catch (error) {
    const publicUrl = (() => {
      try {
        const url = new URL(page?.url() || bootstrapUrl);
        url.hash = '';
        return url.toString();
      } catch {
        return '(unparsable url)';
      }
    })();
    const redact = (value) =>
      String(value).replace(/nexus_bootstrap=[a-f0-9]+/gi, 'nexus_bootstrap=[REDACTED]');
    writeFileSync(
      path.join(artifacts, 'agent-terminal-follow-failure.json'),
      `${JSON.stringify({ url: publicUrl, error: redact(error?.stack || error), server: redact(getOutput()) }, null, 2)}\n`,
    );
    if (page)
      await page
        .screenshot({ path: path.join(artifacts, 'agent-terminal-follow-failure.png') })
        .catch(() => {});
    throw error;
  } finally {
    if (context) await context.close().catch(() => {});
    if (browser) await browser.close().catch(() => {});
    await terminateProcess(server);
    if (!process.env.NEXUS_E2E_DATA_DIR && isolatedDataDir) {
      rmSync(isolatedDataDir, { recursive: true, force: true });
    }
  }
}

main().catch((error) => {
  console.error(`Agent terminal follow E2E: FAIL: ${error?.stack || error}`);
  process.exit(1);
});
