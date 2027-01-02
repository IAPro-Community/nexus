import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';
import { fileURLToPath } from 'node:url';

const scriptDirectory = path.dirname(fileURLToPath(import.meta.url));
const webDirectory = path.resolve(scriptDirectory, '..');
const checkerPath = path.join(scriptDirectory, 'check-css-allowlist.js');
const fixtureId = `check-css-allowlist-${process.pid}-${randomUUID().slice(0, 8)}`;
const partialPath = path.join(webDirectory, 'src', 'nex-v2', `_${fixtureId}.scss`);
const modulePath = path.join(webDirectory, 'src', 'nex-v2', `${fixtureId}.module.scss`);
const fixturePath = path.join(webDirectory, 'src', 'styles', `__${fixtureId}.scss`);

test('Sass partials are scoped to CSS Modules, never exempted for global styles', () => {
  const check = () =>
    spawnSync(process.execPath, [checkerPath], { cwd: webDirectory, encoding: 'utf8' });
  try {
    fs.writeFileSync(partialPath, '$fixture: 1px;\n', { flag: 'wx' });
    fs.writeFileSync(modulePath, `@use './${fixtureId}';\n`, { flag: 'wx' });
    const scoped = check();
    assert.equal(scoped.status, 0, scoped.stderr || scoped.stdout);

    fs.writeFileSync(fixturePath, `@use '../nex-v2/${fixtureId}';\n`, { flag: 'wx' });
    const withGlobalImporter = check();
    assert.equal(withGlobalImporter.status, 1, withGlobalImporter.stdout);
    assert.ok(withGlobalImporter.stderr.includes(`src/nex-v2/_${fixtureId}.scss`));
  } finally {
    for (const file of [fixturePath, modulePath, partialPath]) fs.rmSync(file, { force: true });
  }
});
