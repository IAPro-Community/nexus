#!/usr/bin/env node
// Lets someone who has never seen the code use Nexus on a phone or computer,
// one action at a time. It shows what a person would see (a picture and the
// visible words) and never exposes selectors, routes or source.
//
//   node usability-driver.mjs serve <dir> [phone|desktop] [seed]   starts it
//   node usability-driver.mjs <dir> look | tap X Y | press "Words" | type "..."
//        | key Enter | scroll 400 | back | attach <file> | goal <id> | report "..."
import assert from 'node:assert/strict';
import { appendFileSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { createServer, request } from 'node:http';
import path from 'node:path';

const [, , first, ...rest] = process.argv;

if (first !== 'serve') {
  const port = Number(readFileSync(path.join(first, 'port'), 'utf8'));
  const body = JSON.stringify(rest);
  const req = request({ host: '127.0.0.1', port, method: 'POST' }, (res) => {
    res.setEncoding('utf8');
    res.on('data', (chunk) => process.stdout.write(chunk));
  });
  req.end(body);
} else {
  const [dir, device = 'phone', seed = '0'] = rest;
  mkdirSync(dir, { recursive: true });
  const { startWorkBench } = await import('./work-bench.mjs');
  const bench = await startWorkBench({ projects: 12, agents: 32, seed: Number(seed) });
  // One account read now and one whose last reading is old, both through the
  // provider's own protocol: what Nexus knows, and what it no longer knows.
  await bench.addCodexAccount('principal', 28);
  await bench.readLimits('principal');
  await bench.addCodexAccount('reserva', 40);
  await bench.readLimits('reserva');
  // The provider stops answering for this one: only the old reading is left.
  bench.setLimits('reserva', null);
  bench.ageLimits('reserva', 3);
  const phone = device === 'phone';
  const context = await bench.browser.newContext({
    storageState: await bench.context.storageState(),
    viewport: phone ? { width: 390, height: 844 } : { width: 1440, height: 900 },
    isMobile: phone,
    hasTouch: phone,
    serviceWorkers: 'block',
  });
  await context.addInitScript(() => {
    localStorage.setItem('iapro:nexus:language:v1', 'pt-BR');
    localStorage.setItem('iapro:welcome:v1:seen', '1');
  });
  const page = await context.newPage();
  await page.goto(`${bench.origin}/`);
  await page.waitForTimeout(3500);
  let picker = null;
  page.on('filechooser', (chooser) => (picker = chooser));
  let goal = 'start';
  let goalAt = Date.now();
  let count = 0;
  const log = path.join(dir, 'steps.jsonl');
  const record = (entry) =>
    appendFileSync(
      log,
      `${JSON.stringify({ goal, n: count, ms: Date.now() - goalAt, url: new URL(page.url()).pathname, ...entry })}\n`,
    );
  const look = async () => {
    const file = path.join(dir, `${goal}-${String(count).padStart(2, '0')}.png`);
    await page.screenshot({ path: file });
    const seen = await page.evaluate(() => {
      const visible = (element) => {
        const box = element.getBoundingClientRect();
        if (box.width < 2 || box.height < 2 || box.bottom < 0 || box.top > innerHeight) return null;
        const x = box.x + box.width / 2;
        const y = Math.min(Math.max(box.y + box.height / 2, 1), innerHeight - 1);
        const top = document.elementFromPoint(x, y);
        return top && (element.contains(top) || top.contains(element))
          ? [Math.round(x), Math.round(y)]
          : null;
      };
      const query =
        'button,a,input,textarea,select,summary,[role=option],[role=menuitem],[role=tab]';
      return [...document.querySelectorAll(query)]
        .map((element) => {
          const at = visible(element);
          if (!at) return null;
          const words = (
            element.getAttribute('aria-label') ||
            element.innerText ||
            element.placeholder ||
            element.title ||
            ''
          )
            .replace(/\s+/g, ' ')
            .trim()
            .slice(0, 90);
          return `${at.join(',')}  ${element.tagName.toLowerCase()}  ${words}`;
        })
        .filter(Boolean)
        .slice(0, 70);
    });
    return `picture: ${file}\ncontrols on screen (x,y kind words):\n${seen.join('\n')}\n`;
  };
  const chats = async () => {
    const found = [];
    for (const { id, name } of bench.projects) {
      const base = `/projects/${id}/workspace-chat/sessions`;
      for (const { id: chat, title } of await bench.call('GET', base)) {
        const turns = await bench.call('GET', `${base}/${chat}/turns`);
        found.push({ project: name, title, turns: (turns ?? []).map(({ content }) => content) });
      }
    }
    return found;
  };
  const truth = async () => ({
    agents: bench.agents.map(({ name, kind, projectId, runtimeId, answer, executed, alive }) => ({
      name,
      kind,
      projectId,
      runtimeId,
      answer: answer(),
      executed: executed(),
      alive: alive(),
    })),
    conversations: await chats(),
  });
  const actions = {
    look: async () => '',
    tap: async (x, y) => {
      if (phone) await page.touchscreen.tap(Number(x), Number(y));
      else await page.mouse.click(Number(x), Number(y));
      return '';
    },
    press: async (words) => {
      const target = page
        .locator('button,a,summary,[role=option],[role=menuitem],[role=tab]')
        .filter({ hasText: words })
        .locator('visible=true')
        .first();
      if (!(await target.count())) return `nothing on screen says "${words}"\n`;
      await target.click({ timeout: 3000 });
      return '';
    },
    type: async (text) => {
      await page.keyboard.type(text, { delay: 5 });
      return '';
    },
    key: async (name) => {
      await page.keyboard.press(name);
      return '';
    },
    scroll: async (amount) => {
      const size = page.viewportSize();
      await page.mouse.move(size.width / 2, size.height / 2);
      await page.mouse.wheel(0, Number(amount));
      return '';
    },
    back: async () => {
      await page.goBack().catch(() => undefined);
      return '';
    },
    attach: async (file) => {
      if (!picker) return 'no file picker is open\n';
      await picker.setFiles(file);
      picker = null;
      return '';
    },
  };
  const server = createServer((req, res) => {
    res.setHeader('Content-Type', 'text/plain; charset=utf-8');
    res.setHeader('X-Content-Type-Options', 'nosniff');
    let body = '';
    req.on('data', (chunk) => (body += chunk));
    req.on('end', async () => {
      const [verb, ...args] = JSON.parse(body);
      try {
        if (verb === 'goal') {
          [goal] = args;
          goalAt = Date.now();
          count = 0;
          // Every goal starts from the same place, as if the app was reopened.
          await page.goto(`${bench.origin}/`);
          await page.waitForTimeout(2500);
          record({ verb });
          res.end(await look());
        } else if (verb === 'report') {
          record({ verb, args, truth: await truth() });
          res.end('recorded\n');
        } else if (verb === 'quit') {
          writeFileSync(path.join(dir, 'truth.json'), JSON.stringify(await truth(), null, 1));
          res.end('bye\n');
          await bench.stop();
          process.exit(0);
        } else {
          assert.ok(actions[verb], `unknown action ${verb}`);
          if (verb !== 'look') count += 1;
          const note = await actions[verb](...args);
          await page.waitForTimeout(verb === 'look' ? 0 : 900);
          record({ verb, args, note: note || undefined });
          res.end(note + (await look()));
        }
      } catch (error) {
        record({ verb, args, error: String(error.message).split('\n')[0] });
        res.statusCode = 400;
        res.end(`that did not work (see driver log)\n${await look()}`);
      }
    });
  });
  server.listen(0, '127.0.0.1', () => {
    writeFileSync(path.join(dir, 'port'), String(server.address().port));
    console.log(`ready ${dir}`);
  });
}
