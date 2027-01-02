import { test } from 'node:test';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { existsSync, readFileSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

// Keep the source/production-art verification independent of the temporary
// output directory and of the caller's current working directory.
const repoRoot = resolve(dirname(fileURLToPath(import.meta.url)), '../..');
const source = (relative) => resolve(repoRoot, relative);
const hash = (bytes) => createHash('sha256').update(bytes).digest('hex');
const manifest = JSON.parse(readFileSync(source('docs/design/NEX_VISUAL_MANIFEST.json'), 'utf8'));

test('the approved poses are byte-for-byte the ones in the visual contract', () => {
  const { atlas } = manifest.animation;
  for (const [file, sha] of [
    [atlas.file, atlas.sha256],
    [atlas.map, atlas.map_sha256],
  ]) {
    assert.ok(existsSync(source(file)), `missing approved art: ${file}`);
    assert.equal(hash(readFileSync(source(file))), sha, file);
  }
});

test('production builder only verifies copied art, never rewrites NEX source assets', () => {
  const builder = readFileSync(source('web/scripts/build.mjs'), 'utf8');
  // The public -> dist copy filters contract-only reference art; the copy call
  // itself (and the ordering guarantee) stays the same.
  const copyAt = builder.indexOf('await cp(publicDir, distDir, {');
  const verifyAt = builder.indexOf('const NEX_ART = {');
  assert.ok(copyAt >= 0, 'build must copy approved public assets to dist');
  assert.ok(verifyAt > copyAt, 'hash validation must happen after copy into dist');
  assert.ok(builder.includes(manifest.animation.atlas.sha256));
  assert.ok(builder.includes(manifest.animation.atlas.map_sha256));
  assert.ok(builder.includes('sha !== approvedSha'));
  assert.doesNotMatch(builder, /export-nex-art\.mjs/);
  assert.doesNotMatch(builder, /writeFile\s*\(\s*resolve\(\s*publicDir/);
});

test('runtime build omits unused horizontal logo copies but keeps the compatibility logo', () => {
  const builder = readFileSync(source('web/scripts/build.mjs'), 'utf8');
  assert.match(builder, /'nexus-logo\.png'/);
  assert.match(builder, /'nexus-logo-dark\.png'/);
  assert.match(builder, /resolve\(distDir, 'logo\.png'\)/);
});

test('the previous art stays in the repository and out of the app', () => {
  const builder = readFileSync(source('web/scripts/build.mjs'), 'utf8');
  for (const folder of ['nex/hybrid-v1', 'nex/hud-32bit']) {
    assert.ok(existsSync(source(`web/public/${folder}`)), folder);
    assert.ok(builder.includes(`'${folder}'`), `${folder} must not ship`);
  }
});
