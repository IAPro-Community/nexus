import { createHash } from 'node:crypto';
import { readFile, readdir, stat, writeFile } from 'node:fs/promises';
import { resolve } from 'node:path';

export function serviceWorkerBuildId(assets) {
  const fingerprint = [...assets]
    .toSorted((left, right) => left.name.localeCompare(right.name))
    .map(({ name, content }) => `${name}:${createHash('sha256').update(content).digest('hex')}`)
    .join('\n');
  return createHash('sha256').update(fingerprint).digest('hex').slice(0, 16);
}

const PRECACHE_MARK = '/* __NEXUS_PRECACHE__ */';
// What the installed app needs besides its scripts and styles.
const SHELL_FILES = [
  'index.html',
  'manifest.webmanifest',
  'nexus-icon.png',
  'nexus-icon-192.png',
  'nexus-icon-512.png',
  'nexus-icon-maskable-512.png',
];

/** Writes `distDir/sw.js` from the template, bound to what the build emitted. */
export async function stampServiceWorker(distDir, templatePath) {
  const template = await readFile(templatePath, 'utf8');
  if (!template.includes('__NEXUS_BUILD_ID__') || !template.includes(PRECACHE_MARK)) {
    throw new Error('Service worker is missing the build ID or precache placeholder');
  }
  const emitted = (await readdir(distDir, { recursive: true }))
    .filter((entry) => typeof entry === 'string')
    .map((entry) => entry.replaceAll('\\', '/'));
  const emittedFiles = (
    await Promise.all(
      emitted.map(async (name) => ({ name, isFile: (await stat(resolve(distDir, name))).isFile() })),
    )
  )
    .filter((entry) => entry.isFile)
    .map((entry) => entry.name);
  const precacheNames = emittedFiles
    .filter((name) => name !== 'sw.js')
    .filter((name) => /\.(js|css)$/.test(name) || SHELL_FILES.includes(name))
    .sort();
  const assets = await Promise.all(
    emittedFiles
      .filter((name) => name !== 'sw.js')
      .sort()
      .map(async (name) => ({ name, content: await readFile(resolve(distDir, name)) })),
  );
  // The worker itself is part of the release: a new one gets a new cache.
  const buildId = serviceWorkerBuildId([...assets, { name: 'sw.js', content: template }]);
  const urls = precacheNames.map((name) => (name === 'index.html' ? '/' : `/${name}`));
  await writeFile(
    resolve(distDir, 'sw.js'),
    template
      .replaceAll('__NEXUS_BUILD_ID__', buildId)
      .replace(PRECACHE_MARK, () => urls.map((url) => JSON.stringify(url)).join(',\n  ')),
  );
  return buildId;
}
