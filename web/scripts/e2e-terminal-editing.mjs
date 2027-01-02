#!/usr/bin/env node
// Issue #196: a real shell in a real PTY, edited through the real browser
// terminal at 60, 80 and 120 columns. After every burst of keys the screen must
// show exactly the line a terminal would: no leftovers, no overlap.
import assert from 'node:assert/strict';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import path from 'node:path';

const scratch = mkdtempSync(path.join(tmpdir(), 'nexus-editing-'));
const shell = path.join(scratch, 'shell');
writeFileSync(shell, "#!/bin/sh\nPS1='$ ' exec /bin/bash --noprofile --norc -i\n", { mode: 0o755 });
Object.assign(process.env, { SHELL: shell, LANG: 'C.UTF-8', LC_ALL: 'C.UTF-8' });

const fx = await import('./e2e-fixture.mjs');
const { server, bootstrapUrl, isolatedProjectPath } = await fx.startFixtureServer();
let browser;

// Deterministic, so a failure can be replayed.
let seed = 196;
const random = (limit) => {
  seed = (seed * 1103515245 + 12345) % 2 ** 31;
  return Math.floor((seed / 2 ** 31) * limit);
};
const WORDS = ['git ', 'status', ' --all', 'ação', ' café ', '日本', 'x', '/tmp/a-b_c ', "'q q'"];

try {
  const session = await fx.launchFixtureBrowser(bootstrapUrl, { clearStorage: false });
  browser = session.browser;
  const { context, page, collectors } = session;
  const { project, apiOrigin } = await fx.seedFixtureProject(
    context,
    bootstrapUrl,
    isolatedProjectPath,
  );
  // The pane width decides the columns; the rule survives a reload.
  await page.addInitScript(() => {
    window.addEventListener('DOMContentLoaded', () => {
      const style = document.head.appendChild(document.createElement('style'));
      style.id = 'e2e-width';
      const width = sessionStorage.getItem('e2e-width');
      if (width)
        style.textContent = `div:has(> .xterm){width:${width}px !important;flex:none !important}`;
    });
  });
  await page.setViewportSize({ width: 1600, height: 900 });
  await page.goto(`${apiOrigin}/p/${project.id}/terminals`, { waitUntil: 'domcontentloaded' });
  await page.getByRole('button', { name: /^(Novo terminal|New terminal)$/ }).click();
  await page.locator('.xterm').first().waitFor({ timeout: 30000 });

  const rows = page.locator('.xterm-rows').first();
  const screen = async () =>
    (await rows.locator('> div').allTextContents()).join('').replace(/[\s ]/g, '');
  const shows = async (expected, label) => {
    const wanted = expected.replace(/\s/g, '');
    const deadline = Date.now() + 8000;
    let seen = await screen();
    while (seen !== wanted && Date.now() < deadline) {
      await page.waitForTimeout(40);
      seen = await screen();
    }
    assert.equal(seen, wanted, label);
  };
  const focus = () => page.locator('.xterm-screen').first().click();
  const run = async (command) => {
    await focus();
    await page.keyboard.type(command);
    await page.keyboard.press('Enter');
  };
  const ready = async () => {
    await page.locator('[data-terminal-role="CONTROL"]').first().waitFor({ timeout: 20000 });
    await focus();
  };

  const setWidth = (width) =>
    page.evaluate((value) => {
      sessionStorage.setItem('e2e-width', String(value));
      document.getElementById('e2e-width').textContent =
        `div:has(> .xterm){width:${value}px !important;flex:none !important}`;
    }, width);
  const columns = async () => {
    await run('clear; stty size');
    await page.waitForTimeout(500);
    const match = (await rows.locator('> div').allTextContents()).join('\n').match(/^\d+ (\d+)/m);
    return match ? Number(match[1]) : 0;
  };
  const widthFor = async (wanted) => {
    let width = wanted * 8 + 20;
    for (let attempt = 0; attempt < 8; attempt += 1) {
      await setWidth(width);
      await page.waitForTimeout(700);
      const got = await columns();
      if (got === wanted) return width;
      width += Math.round((wanted - got) * 7.8) || Math.sign(wanted - got);
    }
    throw new Error(`no width gives ${wanted} columns`);
  };

  await ready();
  let events = 0;
  for (const wanted of [60, 80, 120]) {
    const width = await widthFor(wanted);
    await run('clear');
    let line = [];
    let cursor = 0;
    const expected = () => `$ ${line.join('')}`;
    await shows(expected(), `${wanted}: clean prompt`);
    const edit = async () => {
      const choice = random(12);
      if (line.length > 150 || choice === 0) {
        await page.keyboard.press('Control+u');
        line = line.slice(cursor);
        cursor = 0;
      } else if (choice <= 3) {
        const word = [...WORDS[random(WORDS.length)]];
        await page.keyboard.insertText(word.join(''));
        line.splice(cursor, 0, ...word);
        cursor += word.length;
      } else if (choice === 4) {
        await page.keyboard.press('Backspace');
        if (cursor > 0) line.splice(--cursor, 1);
      } else if (choice === 5) {
        await page.keyboard.press('Delete');
        line.splice(cursor, 1);
      } else if (choice === 6) {
        await page.keyboard.press('ArrowLeft');
        cursor = Math.max(0, cursor - 1);
      } else if (choice === 7) {
        await page.keyboard.press('ArrowRight');
        cursor = Math.min(line.length, cursor + 1);
      } else if (choice === 8) {
        await page.keyboard.press(random(2) ? 'Home' : 'Control+a');
        cursor = 0;
      } else if (choice === 9) {
        await page.keyboard.press(random(2) ? 'End' : 'Control+e');
        cursor = line.length;
      } else if (choice === 10) {
        // Ctrl+K and Ctrl+B belong to the shell.
        await page.keyboard.press('Control+k');
        line = line.slice(0, cursor);
      } else {
        await page.keyboard.press('Control+b');
        cursor = Math.max(0, cursor - 1);
      }
      events += 1;
    };
    // A marker typed at the cursor proves the cursor is where it should be.
    const marker = async (label) => {
      await page.keyboard.type('§');
      line.splice(cursor, 0, '§');
      await shows(expected(), label);
      await page.keyboard.press('Backspace');
      line.splice(cursor, 1);
      await shows(expected(), `${label}, after erasing the marker`);
    };

    for (let burst = 0; burst < 10; burst += 1) {
      for (let step = 0; step < 36; step += 1) await edit();
      await marker(`${wanted} columns, burst ${burst} (seed 196, event ${events})`);
      if (burst === 3) {
        // Resize while a line is being edited, then go back.
        await setWidth(width - 60);
        await page.waitForTimeout(600);
        await page.keyboard.press('Control+l');
        await shows(expected(), `${wanted}: narrower`);
        await setWidth(width);
        await page.waitForTimeout(600);
        await page.keyboard.press('Control+l');
        await shows(expected(), `${wanted}: width restored`);
      }
      if (burst === 6) {
        // Detach and attach again: the history is replayed.
        await page.reload({ waitUntil: 'domcontentloaded' });
        await ready();
        await page.waitForTimeout(800);
        await shows(expected(), `${wanted}: after reattach`);
        await marker(`${wanted}: cursor after reattach`);
      }
    }
    await page.keyboard.press('Control+c');
    await run('clear');
    await shows('$', `${wanted}: clean after Ctrl+C`);
    console.log(`PASS ${wanted} columns: editing, resize, reattach and Ctrl+C`);
  }
  assert.ok(events >= 1000, `only ${events} edits`);
  assert.deepEqual(collectors.pageErrors, []);
  console.log(`PASS ${events} edits left no trace on the screen`);
} finally {
  await browser?.close();
  await fx.terminateProcess(server);
  rmSync(scratch, { recursive: true, force: true });
}
