#!/usr/bin/env node
// Answers an agent's yes/no question from its notice. The agent is a script in
// a real Nexus terminal that asks and records what was typed. The server
// encrypts the push, the service worker shows it, a tap answers it. Only the
// browser vendor's relay is replaced, by a local receiver. Nothing leaves here.
import assert from 'node:assert/strict';
import crypto from 'node:crypto';
import { spawnSync } from 'node:child_process';
import { existsSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { createServer } from 'node:http';
import { tmpdir } from 'node:os';
import path from 'node:path';

const home = mkdtempSync(path.join(tmpdir(), 'nexus-notice-'));
const shell = path.join(home, 'nexus-e2e-shell');
writeFileSync(shell, '#!/bin/sh\nexec /bin/bash --noprofile --norc "$@"\n', { mode: 0o755 });
// Asks what its folder says and keeps the answer. No AI provider runs.
const bin = path.join(home, 'bin');
mkdirSync(bin);
writeFileSync(
  path.join(bin, 'claude'),
  `#!/bin/bash
case " $* " in *" --version "*) echo '2.1.301 (Claude Code)'; exit;; esac
case "$1" in auth|mcp|config) echo '{"loggedIn":true}'; exit;; esac
# No agent asks before Nexus has registered its terminal.
sleep 2
read -r -p "$(cat question)" reply
printf 'got=%s' "$reply" > answer
sleep 60
`,
  { mode: 0o755 },
);
// The agent must not see the account of whoever runs this.
for (const key of Object.keys(process.env)) {
  if (/^XDG_|^NEXUS_(?!E2E)|^AI_|^CLAUDE|TOKEN|SECRET|API_KEY|CREDENTIAL/.test(key))
    delete process.env[key];
}
Object.assign(process.env, {
  PATH: `${bin}${path.delimiter}${process.env.PATH}`,
  DISPLAY: '',
  DBUS_SESSION_BUS_ADDRESS: 'disabled:',
  SHELL: shell,
  HOME: home,
  USERPROFILE: home,
  NEXUS_REAL_HOME: home,
  AI_REAL_HOME: home,
  NEXUS_E2E_DATA_DIR: path.join(home, 'data'),
  PS1: 'nexus-e2e$ ',
});
mkdirSync(process.env.NEXUS_E2E_DATA_DIR);
const { nexusBinaryPath } = await import('./e2e-platform.mjs');
const nexusBin = nexusBinaryPath(path.resolve(import.meta.dirname, '../..'));
const { launchFixtureBrowser, seedFixtureProject, startFixtureServer, terminateProcess } =
  await import('./e2e-fixture.mjs');

/** RFC 8291: what a browser does with the bytes it receives. */
function decrypt(body, device, auth) {
  const salt = body.subarray(0, 16);
  const keyLength = body[20];
  const serverKey = body.subarray(21, 21 + keyLength);
  const hkdf = (secret, saltBytes, info, size) =>
    Buffer.from(crypto.hkdfSync('sha256', secret, saltBytes, info, size));
  const info = Buffer.concat([
    Buffer.from('WebPush: info\0'),
    device.getPublicKey(),
    Buffer.from(serverKey),
  ]);
  const secret = hkdf(device.computeSecret(serverKey), auth, info, 32);
  const key = hkdf(secret, salt, 'Content-Encoding: aes128gcm\0', 16);
  const nonce = hkdf(secret, salt, 'Content-Encoding: nonce\0', 12);
  const data = body.subarray(21 + keyLength);
  const cipher = crypto.createDecipheriv('aes-128-gcm', key, nonce);
  cipher.setAuthTag(data.subarray(-16));
  const plain = Buffer.concat([cipher.update(data.subarray(0, -16)), cipher.final()]);
  return plain.subarray(0, plain.lastIndexOf(2)).toString();
}

async function until(label, read, timeout = 20_000) {
  const end = Date.now() + timeout;
  for (;;) {
    const value = await read();
    if (value) return value;
    assert.ok(Date.now() < end, `timed out: ${label}`);
    await new Promise((resolve) => setTimeout(resolve, 150));
  }
}

const device = crypto.createECDH('prime256v1');
device.generateKeys();
const auth = crypto.randomBytes(16);
const received = [];
const relay = createServer((request, response) => {
  const chunks = [];
  request.on('data', (chunk) => chunks.push(chunk));
  request.on('end', () => {
    received.push(decrypt(Buffer.concat(chunks), device, auth));
    response.writeHead(201).end();
  });
});
await new Promise((resolve) => relay.listen(0, '127.0.0.1', resolve));
const endpoint = `http://127.0.0.1:${relay.address().port}/device`;

const fixture = await startFixtureServer();
let browser;
let stopTerminals = async () => {};
try {
  const launched = await launchFixtureBrowser(fixture.bootstrapUrl, { clearStorage: false });
  browser = launched.browser;
  const { context, page } = launched;
  const { project, apiOrigin } = await seedFixtureProject(
    context,
    fixture.bootstrapUrl,
    fixture.isolatedProjectPath,
  );
  await context.grantPermissions(['notifications'], { origin: apiOrigin });
  await page.goto(`${apiOrigin}/`, { waitUntil: 'domcontentloaded' });
  await page.evaluate(() => navigator.serviceWorker.ready.then(() => undefined));
  const worker =
    context.serviceWorkers()[0] ?? (await context.waitForEvent('serviceworker', { timeout: 5000 }));
  await worker.evaluate((address) => {
    self.registration.pushManager.getSubscription = async () => ({ endpoint: address });
  }, endpoint);

  const devtools = await context.newCDPSession(page);
  const registration = new Promise((resolve) => {
    devtools.on('ServiceWorker.workerRegistrationUpdated', ({ registrations }) => {
      if (registrations[0]) resolve(registrations[0].registrationId);
    });
  });
  await devtools.send('ServiceWorker.enable');
  const registrationId = await registration;
  const deliver = (data) =>
    devtools.send('ServiceWorker.deliverPushMessage', { origin: apiOrigin, registrationId, data });

  const { csrf_token: csrf } = await (
    await context.request.get(`${apiOrigin}/api/v1/session`)
  ).json();
  const post = (route, data) =>
    context.request.post(`${apiOrigin}/api/v1${route}`, {
      headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrf },
      data,
    });
  // Terminals outlive the server by design, so a test must end its own.
  stopTerminals = async () => {
    // Agents still waiting for an answer; the folder is unique to this run.
    spawnSync('pkill', ['-KILL', '-f', path.join(bin, 'claude')]);
    const running = await (await context.request.get(`${apiOrigin}/api/v1/runtimes`)).json();
    await Promise.all(running.map((item) => post(`/runtimes/${item.runtime_id}/stop`, {})));
  };
  /** Types a line into a terminal the way the screen does: take control, then input. */
  const typeLine = (runtimeId, line) =>
    page.evaluate(
      ([id, text]) =>
        new Promise((resolve) => {
          const socket = new WebSocket(
            `${location.origin.replace(/^http/, 'ws')}/api/v1/runtimes/${id}/terminal`,
          );
          const done = (sent) => {
            socket.close();
            resolve(sent);
          };
          let typed = false;
          socket.onopen = () => socket.send(JSON.stringify({ type: 'lease_acquire' }));
          socket.onerror = () => done(false);
          socket.onmessage = (event) => {
            const message = JSON.parse(event.data);
            // The server says who has the keyboard on attach and again when it
            // is asked for: the line is typed once.
            if (typed || message.type !== 'lease' || message.role === 'VIEW_ONLY') return;
            typed = true;
            socket.send(JSON.stringify({ type: 'input', data: `${text}\r` }));
            setTimeout(() => done(true), 500);
          };
          setTimeout(() => done(false), 5000);
        }),
      [runtimeId, line],
    );
  const choose = async (answer) => {
    const response = await post('/push/subscribe', {
      endpoint,
      keys: { p256dh: device.getPublicKey('base64url'), auth: auth.toString('base64url') },
      language: 'pt-BR',
      include_question: true,
      answer_from_notice: answer,
    });
    assert.ok(response.ok(), 'subscription');
  };

  /** Asks in a new terminal and returns the notice as the phone shows it. */
  const ask = async (name, question) => {
    const folder = path.join(fixture.isolatedProjectPath, name);
    const file = path.join(folder, 'answer');
    mkdirSync(folder);
    writeFileSync(path.join(folder, 'question'), question);
    const account = await post('/providers', { provider: 'claude', profile: name });
    assert.ok(account.ok(), 'account');
    const started = await post(`/projects/${project.id}/shell`, {});
    assert.equal(started.status(), 201, 'shell');
    const shellId = (await started.json()).runtime.runtime_id;
    const from = received.length;
    await until(`${name} terminal`, () =>
      typeLine(shellId, `cd "${folder}" && "${nexusBin}" claude:${name}`),
    );
    const payload = await until(`${name} notice`, () => received[from]).catch(async (error) => {
      const response = await context.request.get(`${apiOrigin}/api/v1/runtimes`);
      const seen = (await response.json()).map(
        (item) => `${item.provider_id} ${item.state} ${item.prompt_kind} ${item.attention_context}`,
      );
      throw new Error(`${error.message}\n${seen.join('\n')}`);
    });
    const tag = JSON.parse(payload).tag;
    const shown = () =>
      worker.evaluate(async (wanted) => {
        const [notice] = await self.registration.getNotifications({ tag: wanted });
        return notice && { body: notice.body, actions: notice.actions.map((item) => item.title) };
      }, tag);
    // Chromium's debugging channel sometimes drops a push; the same tag makes
    // a second one replace the first.
    let sentAt = 0;
    const deliverUntilShown = async () => {
      if (Date.now() - sentAt > 3000) {
        await deliver(payload);
        sentAt = Date.now();
      }
      return shown();
    };
    await until(`${name} shown`, deliverUntilShown).catch(async (error) => {
      const all = await worker.evaluate(async () =>
        (await self.registration.getNotifications()).map((item) => `${item.tag} ${item.body}`),
      );
      throw new Error(`${error.message}\n${payload}\n${all.join('\n')}`);
    });
    const tap = (action) =>
      worker.evaluate(
        async ([wanted, chosen]) => {
          const [notification] = await self.registration.getNotifications({ tag: wanted });
          const event = new NotificationEvent('notificationclick', {
            notification,
            action: chosen,
          });
          // Only the browser's own events may extend the worker's life.
          Object.defineProperty(event, 'waitUntil', { value: () => undefined });
          self.dispatchEvent(event);
        },
        [tag, action],
      );
    const asked = JSON.parse(payload).answer;
    return {
      question: asked,
      shown,
      tap,
      answer: () => existsSync(file) && readFileSync(file, 'utf8'),
    };
  };

  await choose(false);
  const quiet = await ask('quiet', 'Apagar a pasta quiet? [y/N] ');
  assert.deepEqual((await quiet.shown()).actions, [], 'off by default');
  console.log('PASS no buttons while the choice is off');

  await choose(true);
  const vague = await ask('vague', 'Do you want to proceed? [y/N] ');
  assert.deepEqual((await vague.shown()).actions, [], 'vague question');
  console.log('PASS a vague question has no buttons');
  const asked = await ask('asked', 'Apagar a pasta dist? [y/N] ');
  const notice = await asked.shown();
  assert.deepEqual(notice.actions, ['Sim', 'Não']);
  assert.match(notice.body, /Apagar a pasta dist\?/);
  await Promise.all([asked.tap('no'), asked.tap('no')]);
  assert.equal(await until('answer in the terminal', asked.answer), 'got=n');
  await until('notice closed', async () => !(await asked.shown()));
  assert.equal(quiet.answer(), false, 'another terminal was answered');
  assert.equal(vague.answer(), false, 'another terminal was answered');
  const before = received.length;
  await new Promise((resolve) => setTimeout(resolve, 7000)); // one full watch cycle
  assert.equal(received.length, before, 'the answered question was announced again');
  console.log('PASS "Não" reached that terminal only, and the notice closed');

  const late = await ask('late', 'Apagar a pasta late? [y/N] ');
  const { runtime_id: agent, guard } = late.question;
  const onScreen = await post(`/runtimes/${agent}/respond-attention`, { input: 'n', ...guard });
  assert.equal(onScreen.status(), 202, 'answer in the interface');
  assert.equal(await until('answered on the computer', late.answer), 'got=n');
  await late.tap('yes');
  const refused = await until('refusal', async () => {
    const now = await late.shown();
    return now?.actions.length === 0 && now;
  });
  assert.match(refused.body, /mudou ou já foi respondida/);
  console.log('PASS a late answer is refused and the notice says so');
} finally {
  await stopTerminals().catch(() => undefined);
  await browser?.close();
  await terminateProcess(fixture.server);
  relay.closeAllConnections();
  relay.close();
  rmSync(home, { recursive: true, force: true, maxRetries: 5, retryDelay: 200 });
}
