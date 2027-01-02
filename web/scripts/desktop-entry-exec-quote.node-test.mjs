import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { test } from 'node:test';

const helper = fileURLToPath(new URL('../../scripts/desktop-entry-exec-quote.sh', import.meta.url));

function quotePath(path) {
  return spawnSync('bash', [helper, path], { encoding: 'utf8' });
}

test('desktop Exec path quoting handles spaces and punctuation through both escape layers', () => {
  const tick = String.fromCharCode(96);
  const path = '/opt/O\'Brien/a b/$cash/back\\slash/a"quote/' + tick + 'tick' + tick + '/20%/nexus';
  const result = quotePath(path);
  const slash = (count) => '\\'.repeat(count);
  const expected =
    '"/opt/O\'Brien/a b/' +
    slash(2) +
    '$cash/back' +
    slash(4) +
    'slash/a' +
    slash(3) +
    '"quote/' +
    slash(2) +
    tick +
    'tick' +
    slash(2) +
    tick +
    '/20%%/nexus"\n';

  assert.equal(result.status, 0, result.stderr);
  assert.equal(result.stdout, expected);
});

test('desktop Exec path quoting rejects values that cannot represent one executable path', () => {
  for (const path of ['relative/nexus', '/opt/nexus=dev', '/opt/nexus\nnext', '/opt/nexus\rnext']) {
    const result = quotePath(path);
    assert.equal(result.status, 2, 'expected rejection for ' + JSON.stringify(path));
    assert.equal(result.stdout, '');
  }
});

test('desktop-file-validate accepts the generated Exec quoting when installed', (context) => {
  const availability = spawnSync('desktop-file-validate', ['--help'], { encoding: 'utf8' });
  if (availability.error?.code === 'ENOENT') {
    context.skip('desktop-file-validate is not installed');
    return;
  }

  const quoted = quotePath('/tmp/nexus path/$runtime/back\\slash/%literal');
  assert.equal(quoted.status, 0, quoted.stderr);
  const directory = mkdtempSync(join(tmpdir(), 'nexus-desktop-entry-'));
  const entry = join(directory, 'nexus.desktop');
  try {
    writeFileSync(
      entry,
      [
        '[Desktop Entry]',
        'Type=Application',
        'Name=Nexus',
        'Exec=' + quoted.stdout.trimEnd(),
        'Icon=utilities-terminal',
        'Terminal=false',
        '',
      ].join('\n'),
    );
    const result = spawnSync('desktop-file-validate', [entry], { encoding: 'utf8' });
    assert.equal(result.status, 0, result.stdout + result.stderr);
  } finally {
    rmSync(directory, { recursive: true, force: true });
  }
});
