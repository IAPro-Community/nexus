#!/usr/bin/env node
// The daily journeys on a phone and a computer, with 12 projects and 32 agents.
// Every step goes through the screen; every result is checked where it matters:
// the agent's process, the server's record or the file the agent received.
//
//   NEXUS_E2E_BINARY=<nexus> node scripts/e2e-work-journeys.mjs
import AxeBuilder from '@axe-core/playwright';
import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { mkdirSync, writeFileSync } from 'node:fs';
import path from 'node:path';
import { startWorkBench } from './work-bench.mjs';

const output = path.resolve(
  process.env.NEXUS_E2E_ARTIFACTS_DIR ||
    path.join(import.meta.dirname, '../../.tempmediaStorage/journeys'),
);
mkdirSync(output, { recursive: true });
const only = new Set((process.env.NEXUS_JOURNEYS || '').split(',').filter(Boolean));

const bench = await startWorkBench({ projects: 12, agents: 32 });
const results = [];
const journey = async (id, title, run) => {
  if (only.size && !only.has(id)) return;
  const started = Date.now();
  const entry = { id, title };
  try {
    entry.evidence = (await run()) ?? '';
    entry.result = 'PASS';
  } catch (error) {
    entry.result = 'FAIL';
    entry.evidence = String(error.message).split('\n').slice(0, 4).join(' | ');
    for (const context of bench.browser.contexts()) {
      for (const page of context.pages().slice(-1)) {
        await page.screenshot({ path: path.join(output, `${id}-failure.png`) }).catch(() => {});
      }
    }
  }
  entry.ms = Date.now() - started;
  results.push(entry);
  console.log(`${entry.result} ${id} ${title}: ${entry.evidence}`);
};

const pageErrors = [];
const openPage = async ({ width = 390, height = 844, phone = true, prepare, start = '/' } = {}) => {
  const context = await bench.browser.newContext({
    storageState: await bench.context.storageState(),
    viewport: { width, height },
    isMobile: phone,
    hasTouch: phone,
    serviceWorkers: 'block',
  });
  await context.addInitScript(() => {
    localStorage.setItem('iapro:nexus:language:v1', 'pt-BR');
    localStorage.setItem('iapro:welcome:v1:seen', '1');
  });
  const page = await context.newPage();
  page.setDefaultTimeout(8000);
  page.on('pageerror', (error) => {
    // WebKit reports a request cancelled by a navigation this way. Everything
    // here is same-origin, where access control cannot refuse a request.
    const [, , host] = new URL(bench.origin).href.split('/');
    const cancelled =
      process.env.NEXUS_E2E_ENGINE === 'webkit' &&
      error.message.includes(`/${host}/`) &&
      error.message.endsWith('due to access control checks.');
    if (!cancelled) pageErrors.push(error.message);
  });
  await prepare?.(page);
  await page.goto(`${bench.origin}${start}`);
  return page;
};
const agent = (name) => bench.agents.find((entry) => entry.name === name);
const until = async (check, what, ms = 8000) => {
  const limit = Date.now() + ms;
  for (;;) {
    const value = await check();
    if (value) return value;
    if (Date.now() > limit) throw new Error(`not reached in ${ms} ms: ${what}`);
    await new Promise((resolve) => setTimeout(resolve, 100));
  }
};
const row = (page, name) =>
  page.locator('li', { has: page.getByText(name, { exact: true }) }).first();
const search = async (page, words) => {
  await page.getByRole('button', { name: /Buscar agente, conversa/ }).tap();
  await page.locator('.nx-command-palette input').fill(words);
  return page.locator('.nx-command-palette [role=option]');
};
const overflow = (page) =>
  page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);
const audit = async (page, where) => {
  const { violations } = await new AxeBuilder({ page }).analyze();
  const bad = violations.filter(({ impact }) => ['critical', 'serious'].includes(impact));
  assert.deepEqual(
    bad.map(({ id, nodes }) => `${where}: ${id} ${nodes[0].target}`),
    [],
  );
};
const turnsOf = (projectId, sessionId) =>
  bench.call('GET', `/projects/${projectId}/workspace-chat/sessions/${sessionId}/turns`);

const home = await openPage();
await home.locator('[data-tour="mobile-agent-inbox"]').first().waitFor();

await journey('J01', 'who waits is on the home screen', async () => {
  await home.getByText('Revisor de checkout', { exact: true }).waitFor();
  await home.getByText('Limpeza de matrículas', { exact: true }).waitFor();
  const box = await home.getByRole('button', { name: 'Sim (y)' }).first().boundingBox();
  assert.ok(box && box.y + box.height < 844, 'the answer must be on the first screen');
  assert.equal(await overflow(home), 0);
  await home.screenshot({ path: path.join(output, 'home.png') });
  return '0 interactions, answer button in the first screen';
});

await journey('J14', '32 agents without an endless list', async () => {
  const shown = await home.locator('[data-kind] li, li[data-kind]').count();
  await home
    .getByRole('button', { name: /Mostrar mais/ })
    .first()
    .waitFor();
  await home.getByRole('button', { name: /^Ativos/ }).tap();
  const working = bench.agents.filter(({ kind }) => kind === 'work').length;
  await until(
    async () => (await home.locator('[data-stop-state]').count()) >= working / 2,
    'the whole group',
  );
  await home.getByRole('button', { name: /^Todos/ }).tap();
  return `groups start with 5, ${shown} rows of 32`;
});

await journey('J17', 'the queue survives a 500 and a lost connection', async () => {
  const before = await home.getByRole('button', { name: 'Sim (y)' }).count();
  const route = /\/api\/v1\/runtimes(\?|$)/;
  await home.route(route, (call) => call.fulfill({ status: 500, body: '{"error":"x"}' }));
  await home.getByText('Lista desatualizada').waitFor({ timeout: 15_000 });
  assert.equal(await home.getByRole('button', { name: 'Sim (y)' }).count(), before);
  await home.unroute(route);
  await home.route(/\/api\/v1\/events/, (call) => call.abort());
  await home.getByRole('button', { name: 'Tentar novamente' }).first().tap();
  await home.getByText('Lista desatualizada').waitFor({ state: 'detached', timeout: 15_000 });
  await home.unroute(/\/api\/v1\/events/);
  const cold = await openPage({
    prepare: (page) => page.route(route, (call) => call.fulfill({ status: 500, body: '{}' })),
  });
  await cold.getByText('Ainda não foi possível ler os agentes.').waitFor({ timeout: 15_000 });
  assert.equal(await cold.getByText(/Nenhum agente/).count(), 0);
  await cold.context().close();
  return 'kept and marked outdated; a failed first read never says "no agents"';
});

await journey('J29', 'two devices answer the same question at once', async () => {
  const target = agent('Publicação do catálogo');
  const phone = await openPage();
  const tablet = await openPage({ width: 600, height: 900 });
  const yes = row(phone, target.name).getByRole('button', { name: 'Sim (y)' });
  const no = row(tablet, target.name).getByRole('button', { name: 'Não (n)' });
  await Promise.all([yes.waitFor(), no.waitFor()]);
  const answers = [];
  for (const page of [phone, tablet]) {
    page.on('response', (response) => {
      if (/respond-attention$/.test(response.url())) answers.push(response.status());
    });
  }
  await Promise.all([yes.tap(), no.tap()]);
  await until(() => answers.length === 2, 'both screens heard from the computer');
  await until(() => target.answer() !== null, 'the answer at the agent');
  await new Promise((resolve) => setTimeout(resolve, 1500));
  assert.deepEqual(
    answers.map((status) => status < 300).sort(),
    [false, true],
    `one accepted and one refused, got ${answers}`,
  );
  const first = target.answer();
  assert.ok(['y', 'n'].includes(first), `the agent read ${first}`);
  assert.equal(target.executed(), first === 'y');
  assert.equal(target.typed(), '', 'the refused answer must not reach the terminal');
  await phone.context().close();
  await tablet.context().close();
  return `one answer reached the agent (${first}), the other was refused`;
});

await journey('J03', 'approve and prove it ran', async () => {
  const target = agent('Revisor de checkout');
  await row(home, target.name).getByRole('button', { name: 'Sim (y)' }).tap();
  await until(() => target.executed(), 'the approved action');
  assert.equal(target.answer(), 'y');
  return '1 interaction, action executed by the process';
});

await journey('J04', 'deny and prove it did not run', async () => {
  const target = agent('Limpeza de matrículas');
  await row(home, target.name).getByRole('button', { name: 'Não (n)' }).tap();
  await until(() => target.answer() !== null, 'the denial');
  await new Promise((resolve) => setTimeout(resolve, 1500));
  assert.equal(target.answer(), 'n');
  assert.equal(target.executed(), false);
  return '1 interaction, action never executed';
});

await journey('J05', 'text answer, sent and then received', async () => {
  const target = agent('Analista de estornos');
  const card = row(home, target.name);
  await card.getByRole('textbox').fill('Até 200 reais');
  await card.getByRole('button', { name: /Enviar/ }).tap();
  await until(() => target.answer() !== null, 'the answer');
  assert.equal(target.answer(), 'Até 200 reais');
  await until(
    async () => (await home.getByRole('button', { name: /^Precisa de você/ }).count()) === 0,
    'nobody left waiting',
    15_000,
  );
  return 'the process read exactly the text, once';
});

await journey('J06', 'stop one agent and only that one', async () => {
  const target = agent('Fila de e-mails');
  const alive = bench.agents.filter((entry) => entry.alive()).length;
  await home.getByRole('button', { name: /^Ativos/ }).tap();
  await home.getByRole('button', { name: `Parar ${target.name}` }).tap();
  await home.getByRole('button', { name: 'Parar agente' }).tap();
  await until(() => !target.alive(), 'the end of the process', 15_000);
  await home.getByText(`${target.name} parou.`).waitFor();
  assert.equal(bench.agents.filter((entry) => entry.alive()).length, alive - 1);
  await home.getByRole('button', { name: /^Todos/ }).tap();
  return '2 interactions from the list, the other agents still run';
});

await journey('J02', 'open an agent of another project by name', async () => {
  const found = await search(home, 'rastreador');
  assert.match(await found.first().innerText(), /Rastreador de rotas/);
  await found.first().tap();
  const target = agent('Rastreador de rotas');
  await until(() => home.url().includes(target.runtimeId), 'its terminal');
  await home.getByRole('button', { name: 'Trocar de terminal' }).getByText(target.name).waitFor();
  return '2 taps and the name; right project and right terminal';
});

await journey('J07', 'terminal, chat and back', async () => {
  const before = new URL(home.url()).pathname;
  await home.locator('[data-tab="chat"]').tap();
  await home.locator('[data-workspace-chat]').waitFor();
  await home.goBack();
  await until(() => new URL(home.url()).pathname === before, 'the same terminal');
  await home.reload();
  await home.getByRole('button', { name: 'Trocar de terminal' }).waitFor();
  assert.equal(new URL(home.url()).pathname, before);
  return 'back and reload return to the same terminal';
});

await journey('J20', 'the terminal reconnects without repeating input', async () => {
  const target = agent('Rastreador de rotas');
  await home.context().setOffline(true);
  await new Promise((resolve) => setTimeout(resolve, 1200));
  await home.context().setOffline(false);
  const type = home.getByRole('button', { name: 'Digitar', exact: true });
  await until(async () => (await type.count()) && (await type.isEnabled()), 'control', 15_000);
  await type.tap();
  // Keys typed before the computer grants the keyboard are not sent.
  await home.locator('section[data-status="typing"]').waitFor();
  await home
    .getByRole('button', { name: 'Pronto' })
    .or(home.getByRole('button', { name: 'Concluir' }))
    .waitFor();
  await home.locator('.xterm-helper-textarea').first().focus();
  await home.keyboard.type('uma vez');
  await home.keyboard.press('Enter');
  const { readFileSync } = await import('node:fs');
  const file = path.join(bench.root, 'results', `${target.profile}.input`);
  const lines = await until(() => {
    try {
      return readFileSync(file, 'utf8').trim().split('\n');
    } catch {
      return null;
    }
  }, 'the typed line');
  assert.deepEqual(lines, ['uma vez']);
  return 'one line typed, one line received';
});

await journey('J13', 'one search for everything', async () => {
  await home.goto(`${bench.origin}/agents`);
  const kinds = {};
  for (const [words, kind] of [
    ['conciliador', 'agent'],
    ['502', 'conversation'],
    ['portal do aluno', 'project'],
    ['configurações', 'action'],
  ]) {
    const found = await search(home, words);
    await found.first().waitFor();
    kinds[words] = await home.locator(`.nx-command-palette [data-kind="${kind}"]`).count();
    assert.ok(kinds[words] > 0, `${kind} for "${words}"`);
    await home.keyboard.press('Escape');
  }
  return JSON.stringify(kinds);
});

const chatOf = bench.conversations.find(({ title }) => title === 'Erro 502 no gateway');
await journey('J08', 'conversation by search, kept after reloading', async () => {
  const found = await search(home, '502');
  await found.first().tap();
  await until(() => home.url().endsWith(chatOf.id), 'its address');
  await home.getByText('Primeira nota: Erro 502 no gateway').first().waitFor();
  await home.reload();
  await home.getByText('Primeira nota: Erro 502 no gateway').first().waitFor();
  assert.ok(home.url().endsWith(chatOf.id));
  return '2 taps and the words; the address survives';
});

// The automatic choice has no measured account to use here: the screen itself
// offers, in one tap, an account that can answer.
const chooseCodex = async (page) => {
  await page.locator('[data-chat-alternatives] button', { hasText: /codex.* chat/i }).tap();
  await page
    .locator('[data-chat-resolved-account][data-eligible="true"]')
    .getByText(/codex/)
    .waitFor();
};
const say = async (page, text) => {
  await page.getByRole('textbox', { name: 'Escreva uma mensagem…' }).fill(text);
  await page.getByRole('button', { name: 'Enviar', exact: true }).click();
};
const chatTurns = () => turnsOf(chatOf.project.id, chatOf.id);

await journey('J11', 'another account, same history', async () => {
  const before = (await chatTurns()).map(({ id }) => id);
  await chooseCodex(home);
  await home
    .locator('[data-chat-quota]')
    .getByText(/sem leitura atual/)
    .waitFor();
  await until(async () => {
    const list = await bench.call('GET', `/projects/${chatOf.project.id}/workspace-chat/sessions`);
    const saved = list.find(({ id }) => id === chatOf.id);
    return saved.provider === 'codex' && saved.profile === 'chat';
  }, 'the saved choice');
  assert.deepEqual(
    (await chatTurns()).map(({ id }) => id),
    before,
  );
  return 'choice saved on the server, turns untouched';
});

await journey('J10', 'image, document and audio reach the agent and stay', async () => {
  const note = Buffer.from('# Nota\nO erro 502 começou ontem.\n');
  const picture = await home.screenshot({ clip: { x: 0, y: 0, width: 80, height: 60 } });
  // One second of silence: 8 kHz, 8 bits, mono.
  const sound = Buffer.alloc(8044, 0x80);
  sound.write('RIFF', 0);
  sound.writeUInt32LE(8036, 4);
  sound.write('WAVEfmt ', 8);
  sound.writeUInt32LE(16, 16);
  sound.writeUInt16LE(1, 20);
  sound.writeUInt16LE(1, 22);
  sound.writeUInt32LE(8000, 24);
  sound.writeUInt32LE(8000, 28);
  sound.writeUInt16LE(1, 32);
  sound.writeUInt16LE(8, 34);
  sound.write('data', 36);
  sound.writeUInt32LE(8000, 40);
  await home.locator('input[type=file]').setInputFiles([
    { name: 'nota.md', mimeType: 'text/markdown', buffer: note },
    { name: 'tela.png', mimeType: 'image/png', buffer: picture },
    { name: 'recado.wav', mimeType: 'audio/wav', buffer: sound },
  ]);
  await home.getByText(/Os agentes não ouvem áudio/).waitFor();
  await say(home, 'Leia os arquivos');
  await home.getByText('Resposta do agente de teste.').first().waitFor({ timeout: 15_000 });
  const turns = await chatTurns();
  const answer = turns.at(-1).content;
  for (const content of [note, sound]) {
    const hash = createHash('sha256').update(content).digest('hex').slice(0, 16);
    assert.ok(answer.includes(hash), `the agent read other bytes: ${answer}`);
  }
  assert.match(answer, /imagem recebida: .+\.png/);
  const kept = JSON.parse(turns.at(-2).payload_json).attachments.map(({ kind }) => kind);
  assert.deepEqual(kept, ['text', 'image', 'audio']);
  await home.reload();
  await home.getByRole('img', { name: 'tela.png' }).waitFor();
  await home.getByText('Sem transcrição: o agente não ouviu este áudio.').waitFor();
  const seconds = await home.locator('audio').evaluate(
    (audio) =>
      new Promise((resolve, reject) => {
        audio.onloadedmetadata = () => resolve(audio.duration);
        audio.onerror = () => reject(new Error(`audio blocked: ${audio.error?.message}`));
        audio.load();
        audio.preload = 'metadata';
        setTimeout(() => reject(new Error('audio never loaded')), 5000);
      }),
  );
  assert.equal(Math.round(seconds), 1);
  assert.equal(await overflow(home), 0);
  await home.screenshot({ path: path.join(output, 'chat-files.png') });
  return 'hashes read by the agent match; files shown again after reload';
});

await journey('J15', 'an error is understood and recovered', async () => {
  await say(home, 'FALHE por favor');
  const again = home.getByRole('button', { name: 'Enviar de novo' });
  await again.waitFor({ timeout: 15_000 });
  await say(home, 'SIGA em frente');
  await until(
    async () => (await chatTurns()).at(-1).content.includes('Resposta do agente'),
    'an answer after the error',
    15_000,
  );
  return 'failure said on screen, next message answered';
});

await journey('J21', 'stop an answer in the middle', async () => {
  const stop = home.getByRole('button', { name: 'Parar resposta' });
  // The instant after sending, while the agent is still opening, three times.
  for (let turn = 1; turn <= 3; turn += 1) {
    await say(home, `DEMORE ${turn}`);
    await stop.tap();
    await until(
      async () => (await chatTurns()).at(-1).kind === 'cancelled',
      'the stop of an agent that was opening',
      8000,
    );
    await stop.waitFor({ state: 'detached' });
  }
  await say(home, 'DEMORE bastante');
  await stop.waitFor();
  await home.getByText(/está respondendo/).waitFor();
  await stop.tap();
  await until(async () => (await chatTurns()).at(-1).kind === 'cancelled', 'the stop', 15_000);
  await home.getByText('Você parou esta resposta.').last().waitFor();
  const turns = await chatTurns();
  assert.equal(turns.filter(({ content }) => content === 'DEMORE bastante').length, 1);
  assert.equal(turns.at(-1).kind, 'cancelled');
  return 'cancelled on the server while opening and while working, one message recorded';
});

await journey('J30', 'a lost reply from the computer does not send twice', async () => {
  const route = /\/workspace-chat\/sessions\/[^/]+\/run$/;
  let sent = 0;
  await home.route(route, async (call) => {
    sent += 1;
    if (sent > 1) return call.fallback();
    // The computer takes the message; only its reply is lost on the way back.
    await call.fetch();
    await call.abort('connectionreset');
  });
  const words = 'SIGA sem repetir';
  await say(home, words);
  await until(() => sent === 1, 'the message leaving');
  const again = home.getByRole('button', { name: 'Enviar de novo' });
  await again.waitFor({ timeout: 15_000 });
  await again.tap();
  await until(() => sent === 2, 'the second attempt');
  await until(
    async () => (await chatTurns()).at(-1).content.includes('Resposta do agente'),
    'the answer',
    15_000,
  );
  await new Promise((resolve) => setTimeout(resolve, 2500));
  const turns = await chatTurns();
  assert.equal(turns.filter(({ content }) => content === words).length, 1);
  await home.unroute(route);
  return 'two attempts, one message and one answer';
});

await journey('J09', 'a new conversation belongs to the open project', async () => {
  const base = `/projects/${chatOf.project.id}/workspace-chat/sessions`;
  const before = (await bench.call('GET', base)).length;
  await home.getByRole('button', { name: 'Conversas', exact: true }).tap();
  await home.getByRole('button', { name: 'Nova conversa' }).first().tap();
  await chooseCodex(home);
  await say(home, 'Qual projeto é este?');
  await until(async () => (await bench.call('GET', base)).length === before + 1, 'the new record');
  await until(() => /\/chat\/wchat_/.test(home.url()), 'its own address');
  assert.ok(home.url().includes(chatOf.project.id));
  return 'saved in the right project with its own address';
});

await journey('J12', 'limits before running', async () => {
  await home.goto(`${bench.origin}/agents`);
  const line = home.locator('[data-kind="quota"]');
  // Nobody read anything yet: said, and never shown as zero or unlimited.
  await line.getByText(/sem leitura atual dos limites/).waitFor();
  assert.equal(await line.getByText(/0\s?%|ilimitad/).count(), 0);

  // The three situations, through the provider's official read and the SDK.
  await bench.addCodexAccount('medida', 28);
  await bench.addCodexAccount('antiga', 60);
  await bench.addCodexAccount('muda');
  for (const profile of ['medida', 'antiga', 'muda']) await bench.readLimits(profile);
  bench.setLimits('antiga', null);
  bench.ageLimits('antiga', 3);
  await home.reload();
  await line
    .getByText(/Codex · medida: restam 72\s?% .*renova .*lido .*sem leitura atual/)
    .waitFor();
  await line.tap();
  await until(() => home.url().endsWith('/resources'), 'the accounts');
  const account = (name) =>
    home.locator('article', { has: home.getByText(`codex (${name})`, { exact: true }) }).first();
  await account('medida').getByText('72% livre').waitFor();
  await account('medida')
    .getByText(/^Limites lidos (há|agora)/)
    .waitFor();
  await account('antiga').getByText('Última leitura há 3 h.', { exact: false }).waitFor();
  await account('muda').getByText('Ainda não há leitura de limite desta conta.').waitFor();
  for (const name of ['antiga', 'muda']) {
    assert.equal(
      await account(name)
        .getByText(/\d\s?% livre/)
        .count(),
      0,
      `${name} shows a number`,
    );
  }
  await home.screenshot({ path: path.join(output, 'accounts.png'), fullPage: true });

  // Reading again tells the truth in both directions.
  bench.setLimits('antiga', 91);
  await account('antiga').getByRole('button', { name: 'Ler limite' }).tap();
  await account('antiga').getByText('9% livre').waitFor({ timeout: 20_000 });
  await account('muda').getByRole('button', { name: 'Ler limite' }).tap();
  await home.getByText('A conta foi consultada, mas não informou o limite.').waitFor();
  return '1 interaction; measured with reset and time, expired without a number, never read said so';
});

await journey('J25', 'stop an agent found by name', async () => {
  await home.goto(`${bench.origin}/agents`);
  const target = agent('Guardião de sessões');
  const others = bench.agents.filter((entry) => entry !== target && entry.alive());
  const found = await search(home, 'guardiao');
  assert.match(await found.first().innerText(), /^Guardião de sessões/, 'opening comes first');
  await home.getByRole('option', { name: /^Parar Guardião/ }).tap();
  assert.ok(target.alive(), 'nothing stops before the confirmation');
  await home.getByText('Projeto Autenticação única.', { exact: false }).waitFor();
  // The first try is lost on the way: the screen must say so, not close quietly.
  const lost = (route) => (route.request().method() === 'GET' ? route.fallback() : route.abort());
  await home.route(/\/agents\/[^/]+(\/stop)?$/, lost);
  await home.getByRole('button', { name: 'Parar agente' }).tap();
  await home.getByText('Parada não confirmada').waitFor();
  assert.ok(target.alive(), 'the lost request stopped nothing');
  await home.unroute(/\/agents\/[^/]+(\/stop)?$/, lost);
  await home.getByRole('button', { name: 'Tentar de novo' }).tap();
  await home.getByText('Guardião de sessões parou.', { exact: false }).waitFor({ timeout: 20_000 });
  await until(() => !target.alive(), 'the process to end');
  assert.ok(
    others.every((entry) => entry.alive()),
    'another agent was stopped',
  );
  return 'search, name, stop, confirm; a lost request is said; only that process ended';
});

await journey('J26', 'a new conversation in another project', async () => {
  const projectOf = (name) => bench.projects.find((entry) => entry.name === name);
  const count = async (project) =>
    (await bench.call('GET', `/projects/${project.id}/workspace-chat/sessions`)).length;
  // By search, straight from the home screen.
  const reports = projectOf('Relatórios internos');
  const before = await count(reports);
  await home.goto(`${bench.origin}/agents`);
  await search(home, 'relatórios');
  await home.getByRole('option', { name: /^Nova conversa em Relatórios internos/ }).tap();
  await until(() => home.url().endsWith(`/p/${reports.id}/chat`), 'the chat of the project');
  assert.equal(await count(reports), before, 'nothing is saved before the first message');
  await say(home, 'Quais relatórios existem?');
  await until(async () => (await count(reports)) === before + 1, 'the conversation there');

  // From "New", with what was already written.
  const site = projectOf('Site institucional');
  await home.goto(`${bench.origin}/agents`);
  await home.locator('[data-tour="mobile-new-agent"]').tap();
  const form = home.getByRole('dialog');
  await form.getByLabel('Projeto').selectOption({ label: site.name });
  await form.getByRole('textbox').first().fill('Revise a página inicial');
  await form.getByRole('button', { name: 'Só conversar neste projeto' }).tap();
  const field = home.getByRole('textbox', { name: 'Escreva uma mensagem…' });
  await until(async () => (await field.inputValue()) === 'Revise a página inicial', 'the text');

  // And from inside a new conversation, keeping the text.
  const lab = projectOf('Laboratório de busca');
  await home.locator('[data-chat-project] select').selectOption({ label: lab.name });
  await until(() => home.url().includes(`/p/${lab.id}/chat`), 'the other project');
  await until(async () => (await field.inputValue()) === 'Revise a página inicial', 'the text');
  // The project left behind must not pull the person back.
  await home.waitForTimeout(1500);
  assert.ok(home.url().includes(`/p/${lab.id}/chat`), `pulled back to ${home.url()}`);
  assert.equal(await field.inputValue(), 'Revise a página inicial');
  assert.equal(await overflow(home), 0);
  await home.screenshot({ path: path.join(output, 'chat-new.png') });
  const had = await count(lab);
  await home.getByRole('button', { name: 'Enviar', exact: true }).tap();
  await until(async () => (await count(lab)) === had + 1, 'the conversation in the last one');
  return 'by search 3 interactions, from New and inside the chat; text kept, project right';
});

await journey('J18', 'a viewer sees and cannot act', async () => {
  const viewer = await openPage({
    prepare: (page) =>
      page.route(/\/api\/v1\/session$/, async (call) => {
        const response = await call.fetch();
        await call.fulfill({ json: { ...(await response.json()), role: 'viewer' } });
      }),
  });
  await viewer.getByText('Fechamento mensal', { exact: true }).waitFor();
  assert.equal(await viewer.locator('[data-stop-state]').count(), 0);
  assert.equal(await viewer.getByRole('button', { name: 'Sim (y)' }).count(), 0);
  await viewer.context().close();
  return 'screen only: the server side is covered by the Go suite';
});

await journey('J22', 'double taps and old answers act once', async () => {
  const extra = agent('Conciliador bancário');
  const list = await bench.call('GET', '/runtimes');
  const done = list.find(({ agent_id: id }) => id === agent('Revisor de checkout').id);
  const refused = await bench
    .call('POST', `/runtimes/${done.runtime_id}/respond-attention`, {
      text: 'y',
      fingerprint: 'an-old-question',
      revision: 1,
    })
    .then(
      () => false,
      (error) => /: 4\d\d /.test(error.message),
    );
  assert.ok(refused, 'an answer to an old question must be refused');
  await home.goto(`${bench.origin}/agents`);
  const stop = home.getByRole('button', { name: `Parar ${extra.name}` });
  if (!(await stop.count())) await home.getByRole('button', { name: /^Ativos/ }).tap();
  let calls = 0;
  home.on('request', (request) => {
    if (request.method() === 'POST' && /\/stop$/.test(request.url())) calls += 1;
  });
  await stop.tap();
  await home.getByRole('button', { name: 'Parar agente' }).dblclick();
  await until(() => !extra.alive(), 'the end of the process', 15_000);
  assert.equal(calls, 1);
  return 'old question refused by the server; double tap sent one stop';
});

await journey('J23', 'keyboard, names, contrast and small screens', async () => {
  const desk = await openPage({ width: 1440, height: 900, phone: false });
  await desk.locator('.nx-workspace-host').waitFor();
  await desk.waitForTimeout(1500);
  await desk.keyboard.press('Control+k');
  await desk.locator('.nx-command-palette input').waitFor();
  await audit(desk, 'desktop search');
  await desk.keyboard.type('erro 502');
  await desk.keyboard.press('Enter');
  await until(() => desk.url().endsWith(chatOf.id), 'the conversation by keyboard');
  await desk.context().close();
  const widths = [];
  await Promise.all(
    [
      [320, 640],
      [360, 740],
      [820, 1180],
      [844, 390],
    ].map(async ([width, height]) => {
      const page = await openPage({ width, height });
      await page.getByRole('button', { name: /Buscar agente, conversa/ }).waitFor();
      await page.locator('[data-kind="quota"]').waitFor();
      assert.equal(await overflow(page), 0, `overflow at ${width}`);
      await audit(page, `home ${width}`);
      await page.getByRole('button', { name: /Buscar agente, conversa/ }).tap();
      await page.locator('.nx-command-palette input').waitFor();
      await audit(page, `search ${width}`);
      await page.context().close();
      widths.push(width);
    }),
  );
  const chat = await openPage({
    width: 320,
    height: 640,
    start: `/p/${chatOf.project.id}/chat/${chatOf.id}`,
  });
  await chat.getByRole('img', { name: 'tela.png' }).waitFor();
  assert.equal(await overflow(chat), 0, 'chat overflow at 320');
  await audit(chat, 'chat 320');
  await chat.context().close();
  return `no serious violation, no overflow at ${widths.sort((a, b) => a - b).join(', ')}`;
});

await journey('J27', 'the notice of a finished task leaves the main controls free', async () => {
  const done = agent('Importador de fotos');
  const start = `/p/${done.projectId}/chat/new`;
  const screens = await Promise.all(
    [
      { width: 390, height: 844, kind: 'chat' },
      { width: 320, height: 640, kind: 'chat' },
      { width: 844, height: 390, kind: 'chat' },
      { width: 820, height: 1180, kind: 'chat' },
      { width: 1440, height: 900, phone: false, kind: 'desktop-chat' },
      { width: 390, height: 844, list: '/agents', kind: 'list' },
      { width: 390, height: 844, list: `/p/${done.projectId}`, kind: 'list' },
      {
        width: 390,
        height: 844,
        list: `/p/${done.projectId}/terminals/${done.runtimeId}`,
        kind: 'terminal',
      },
    ].map(async ({ list, kind, ...size }, index) => {
      const page = await openPage({ ...size, start });
      const send = page.getByRole('button', { name: 'Enviar', exact: true });
      await send.waitFor({ timeout: 20_000 });
      if (list) {
        await page.goto(`${bench.origin}${list}`);
        await page
          .locator(kind === 'terminal' ? '[data-tour="mobile-terminal"]' : '[data-tab="more"]')
          .waitFor();
      }
      return { page, width: size.width, kind, name: `${index}-${size.width}-${kind}` };
    }),
  );
  // A notice is only for what finishes while the page is open.
  await bench.call('POST', `/agents/${done.id}/stop`, {});
  await bench.call('POST', `/agents/${done.id}/start`, {});
  const covered = await Promise.all(
    screens.map(async ({ page, width, kind, name: screen }) => {
      const notice = page.locator('.nx-notification-toast', { hasText: 'Tarefa concluída' });
      await notice.waitFor({ timeout: 20_000 });
      const box = await notice.boundingBox();
      assert.ok(box.x >= 0 && box.y >= 0 && box.x + box.width <= width, `cut at ${width}`);
      const under = await page.evaluate(
        ({ x, y, width: w, height: h, kind: screenKind }) => {
          const selector =
            screenKind === 'terminal'
              ? '[data-tour="mobile-terminal"] header button, [data-tour="mobile-terminal"] footer button, [data-tab]'
              : 'button[aria-label="Enviar"], [data-tab], [data-tour="mobile-new-agent"], [data-tour="chat-phone-new"], .nx-topbar';
          return [...document.querySelectorAll(selector)]
            .filter((control) => {
              const own = control.getBoundingClientRect();
              return (
                own.width && own.left < x + w && own.right > x && own.top < y + h && own.bottom > y
              );
            })
            .map(
              (control) =>
                control.getAttribute('aria-label') || control.className || control.textContent,
            );
        },
        { ...box, kind },
      );
      await page.screenshot({ path: path.join(output, `notice-${screen}.png`) });
      await page.context().close();
      return under.map((name) => `${screen}: ${name}`);
    }),
  );
  assert.equal(covered.flat().length, 0, `controls under the notice: ${covered.flat().join(', ')}`);
  return `nothing covered on ${screens.length} screens: chat at five sizes, both phone lists, phone terminal`;
});

await journey(
  'J28',
  'version pill, one-tap new chat, compact attention deck and mobile header',
  async () => {
    const firstChat = bench.conversations[0];
    const anyProject = bench.projects[0];

    // 1. Desktop rail version pill + Attention deck (1280x720)
    const desktop = await openPage({
      width: 1280,
      height: 720,
      phone: false,
      start: `/p/${firstChat.project.id}/chat/${firstChat.id}`,
    });
    const pill = desktop.getByTestId('rail-version-pill');
    await pill.waitFor();
    const pillText = (await pill.textContent())?.trim() || '';
    // A build from source has no number; a published one has.
    assert.match(pillText, /^v(\d+\.\d+\.\d+|dev$)/, `unexpected version pill text: ${pillText}`);
    const deck = desktop.locator('[data-attention-deck]');
    if ((await deck.count()) > 0) {
      assert.equal(
        await desktop.locator('.nx-uui-notification').count(),
        1,
        'at most one expanded card',
      );
      const sendBox = await desktop
        .getByRole('button', { name: 'Enviar', exact: true })
        .boundingBox();
      const deckBox = await deck.boundingBox();
      if (sendBox && deckBox) {
        const overlaps =
          sendBox.x < deckBox.x + deckBox.width &&
          sendBox.x + sendBox.width > deckBox.x &&
          sendBox.y < deckBox.y + deckBox.height &&
          sendBox.y + sendBox.height > deckBox.y;
        assert.equal(overlaps, false, 'attention deck overlaps chat Send button');
      }
      const nextBtn = desktop.getByRole('button', { name: 'Próxima pergunta' });
      if ((await nextBtn.count()) > 0) await nextBtn.click();
      await desktop.getByRole('button', { name: 'Recolher perguntas' }).click();
      assert.equal(
        await desktop.locator('.nx-uui-notification').count(),
        0,
        'collapsed hides card',
      );
    }
    await pill.click();
    await desktop.getByText('Versões').first().waitFor({ timeout: 8000 });
    await desktop.context().close();

    // 2. Phone chat 1-tap new conversation
    const phoneChat = await openPage({
      width: 390,
      height: 844,
      start: `/p/${firstChat.project.id}/chat/${firstChat.id}`,
    });
    const newBtn = phoneChat.locator('[data-tour="chat-phone-new"]');
    await newBtn.waitFor();
    await newBtn.tap();
    await until(
      () => phoneChat.url().endsWith(`/p/${firstChat.project.id}/chat`),
      'new chat opened',
    );
    assert.equal(await newBtn.count(), 0, 'new button hides while already in a new draft');
    await phoneChat.context().close();

    // 3. Mobile topbar project button width, right controls visible & zero overflow at 320px and 390px
    for (const [width, minWidth] of [
      [320, 100],
      [390, 150],
    ]) {
      const mobile = await openPage({
        width,
        height: 844,
        start: `/p/${anyProject.id}/overview`,
      });
      await mobile.locator('.nx-topbar__project-btn').waitFor();
      const metrics = await mobile.evaluate(() => {
        const btn = document.querySelector('.nx-topbar__project-btn');
        const status = document.querySelector('.nx-topbar__status');
        const rect = btn?.getBoundingClientRect();
        const statusRect = status?.getBoundingClientRect();
        return {
          overflow: document.documentElement.scrollWidth - document.documentElement.clientWidth,
          btnWidth: rect?.width ?? 0,
          statusRight: statusRect?.right ?? 0,
          viewportWidth: window.innerWidth,
        };
      });
      assert.equal(metrics.overflow, 0, `overflow at ${width}`);
      assert.ok(
        metrics.btnWidth >= minWidth,
        `project btn width ${metrics.btnWidth} < ${minWidth} at ${width}`,
      );
      assert.ok(
        metrics.statusRight > 0 && metrics.statusRight <= metrics.viewportWidth + 1,
        `topbar right controls clipped at ${width}: right=${metrics.statusRight}`,
      );
      await mobile.context().close();
    }

    return `pill ${pillText}, deck <= 1 card & Send free, 1-tap new chat, roomy mobile header`;
  },
);

await journey('J24', 'the chat and the queue do not depend on optional features', async () => {
  const page = await openPage({
    prepare: (target) =>
      target.route(/system\/features/, (call) =>
        call.request().resourceType() === 'fetch'
          ? call.fulfill({ status: 500, body: '{}' })
          : call.continue(),
      ),
  });
  await page.getByText('Rastreador de rotas', { exact: true }).waitFor();
  await page.locator('[data-tab="chat"]').tap();
  await page.locator('[data-workspace-chat]').waitFor();
  await page.context().close();
  return 'flags off, and their read failing, keep both working';
});

await journey('J31', 'an expired session is said on screen', async () => {
  const page = await openPage();
  await page.locator('[data-tab="chat"]').waitFor();
  await page.context().clearCookies();
  await page.getByRole('heading', { name: /Sessão Expirada/ }).waitFor({ timeout: 30_000 });
  await page.context().close();
  return 'the screen says the session ended instead of freezing';
});

await journey('J32', 'the computer sleeps and wakes with a terminal open', async () => {
  const target = agent('Emissor de notas');
  const page = await openPage({ start: '/agents' });
  // Kept to say, on a failure, what the screen and the computer told each other.
  const frames = [];
  const note = (direction, payload) => {
    const text = String(payload);
    if (!/"type":"(data|output|replay)"/.test(text)) {
      frames.push(`${new Date().toISOString().slice(11, 23)} ${direction} ${text.slice(0, 160)}`);
    }
  };
  page.on('websocket', (socket) => {
    note('open', socket.url().split('?')[0]);
    socket.on('framesent', (frame) => note('>', frame.payload));
    socket.on('framereceived', (frame) => note('<', frame.payload));
    socket.on('close', () => note('close', ''));
  });
  await (await search(page, 'emissor')).first().tap();
  const type = page.getByRole('button', { name: 'Digitar', exact: true });
  await until(async () => (await type.count()) && (await type.isEnabled()), 'control', 15_000);
  // Server, terminals and agents all stop, as when the lid closes.
  const everything = (signal) => {
    spawnSync('pkill', [`-${signal}`, '-f', bench.root]);
    bench.fixture.server.kill(`SIG${signal}`);
  };
  everything('STOP');
  try {
    await new Promise((resolve) => setTimeout(resolve, 45_000));
  } finally {
    everything('CONT');
  }
  assert.ok(target.alive(), 'the agent is still running');
  await until(
    async () => (await type.count()) && (await type.isEnabled()),
    'control again',
    40_000,
  );
  await type.tap();
  // Keys typed before the computer grants the keyboard are not sent.
  await page.locator('section[data-status="typing"]').waitFor();
  await page.locator('.xterm-helper-textarea').first().focus();
  await page.keyboard.type('acordei');
  await page.keyboard.press('Enter');
  await until(() => target.typed().includes('acordei'), 'the typed line', 20_000).catch((error) => {
    console.log(frames.slice(-40).join('\n'));
    throw error;
  });
  await new Promise((resolve) => setTimeout(resolve, 1500));
  assert.equal(target.typed(), 'acordei\n');
  await page.locator('.xterm-rows').getByText('Analisando acordei').first().waitFor();
  await page.context().close();
  return '45 s asleep; the terminal returned and one line was received once';
});

await journey('P95', 'touch feedback', async () => {
  await home.goto(`${bench.origin}/agents`);
  await home.getByRole('button', { name: /^Todos/ }).waitFor();
  await home.evaluate(() => {
    window.__taps = [];
    new PerformanceObserver((list) => {
      for (const entry of list.getEntries()) {
        if (entry.name === 'click') window.__taps.push(entry.duration);
      }
    }).observe({ type: 'event', durationThreshold: 16, buffered: false });
  });
  for (let index = 0; index < 12; index += 1) {
    await home.getByRole('button', { name: /^Ativos/ }).tap();
    await home.getByRole('button', { name: /^Todos/ }).tap();
  }
  await home.waitForTimeout(300);
  const taps = (await home.evaluate(() => window.__taps)).sort((a, b) => a - b);
  // Taps faster than the 16 ms floor of the browser API are not reported.
  const p95 = taps[Math.ceil(24 * 0.95) - 1 - (24 - taps.length)] ?? 16;
  assert.ok(p95 <= 100, `p95 ${p95} ms`);
  return `p95 ${p95} ms in 24 taps with 30 agents`;
});

await bench.stop();
if (pageErrors.length) console.log(`page errors: ${[...new Set(pageErrors)].join(' | ')}`);
writeFileSync(path.join(output, 'journeys.json'), JSON.stringify({ results, pageErrors }, null, 1));
const failed = results.filter(({ result }) => result === 'FAIL');
console.log(`${results.length - failed.length}/${results.length} journeys passed`);
process.exit(failed.length || pageErrors.length ? 1 : 0);
