import { createRequire } from 'node:module';
import { mkdir, realpath, stat, writeFile } from 'node:fs/promises';
import path from 'node:path';
import { pathToFileURL } from 'node:url';

const requireFromWeb = createRequire(new URL('../../../web/package.json', import.meta.url));
const { chromium } = requireFromWeb('playwright');
const { default: AxeBuilder } = await import(
  pathToFileURL(requireFromWeb.resolve('@axe-core/playwright'))
);
const [reposArg, outputArg, ...selected] = process.argv.slice(2);
if (!reposArg || !outputArg) {
  throw new Error('Uso: node revisar-superficies.mjs <clones> <evidências> [grupos...]');
}

const repos = await realpath(reposArg);
const output = path.resolve(outputArg);
await mkdir(output, { recursive: true });
const sizes = [[320, 568], [390, 844], [768, 1024], [1024, 768], [1280, 800], [1440, 900]];
const groups = {
  sites: {
    surfaces: [
      ['demo', 'demo-repository', '/', 'h1'],
      ['site', 'orquestrador-site', '/', 'h1'],
    ],
  },
  radar: {
    server: true,
    surfaces: [
      ['feed', 'radar', '/', '#stat-total'],
      ['agency', 'radar', '/agency.html', 'main'],
      ['studio', 'radar', '/studio.html', 'main'],
    ],
  },
  office: {
    surfaces: [
      ['office', 'AIOffice/apps/office/dist', '/', 'body'],
      ['mobile', 'AIOffice/apps/office/dist', '/mobile/', 'main.pair form'],
    ],
  },
  extension: {
    extension: true,
    surfaces: [['ext', 'AIOffice/apps/chrome-extension', '/sidepanel.html', '#connection-pill:not([data-state=starting])']],
  },
  chat: {
    extension: true,
    surfaces: [
      ['panel', 'chat-maestro/dist', '/panel.html', '#root button.nav-button'],
      ['manager', 'chat-maestro/dist', '/manager.html', '#root button.nav-button'],
    ],
  },
};

async function serveStatic(route, root, pathname) {
  if (pathname.startsWith('/api/')) return route.fulfill({ json: {} });
  if (pathname === '/favicon.ico') return route.fulfill({ status: 204 });
  const candidate = path.resolve(root, '.' + decodeURIComponent(pathname), ...(pathname.endsWith('/') ? ['index.html'] : []));
  try {
    const file = await realpath(candidate);
    if (!file.startsWith(root + path.sep) || !(await stat(file)).isFile()) {
      return route.fulfill({ status: 404 });
    }
    return route.fulfill({ path: file });
  } catch (error) {
    if (error.code === 'ENOENT') return route.fulfill({ status: 404 });
    throw error;
  }
}

async function startRadar() {
  const moduleUrl = (name) => pathToFileURL(path.join(repos, 'radar', 'src', name)).href;
  const { RadarDatabase } = await import(moduleUrl('db.mjs'));
  const { createApp } = await import(moduleUrl('server.mjs'));
  return createApp({
    db: new RadarDatabase(':memory:'),
    config: {
      host: '127.0.0.1',
      port: 0,
      apiKey: '',
      databasePath: ':memory:',
      scanIntervalMinutes: 0,
      trendIntelligence: { scheduled: false },
      researchDigests: { scheduled: false },
      ai: { provider: 'none' },
    },
  });
}

async function inspect(context, origin, group, surface, size) {
  const [name, project, pathname, ready] = surface;
  const [width, height] = size;
  const file = `${name}-${width}.png`;
  const result = { name, width, height, file, errors: [], violations: [] };
  const root = await realpath(path.join(repos, project));
  const page = await context.newPage();
  page.on('pageerror', (err) => result.errors.push(err.message));
  try {
    await page.route('**/*', (route) => {
      const url = new URL(route.request().url());
      if (!url.href.startsWith(origin + '/')) return route.abort();
      if (group.extension || group.server) return route.continue();
      return serveStatic(route, root, url.pathname);
    });
    await page.setViewportSize({ width, height });
    const response = await page.goto(origin + pathname, { timeout: 20_000 });
    if (response && !response.ok()) throw new Error(`HTTP ${response.status()} em ${pathname}`);
    await page.locator(ready).first().waitFor({ timeout: 20_000 });
    if (name === 'office') await page.locator('#boot').waitFor({ state: 'hidden', timeout: 20_000 });
    await page.evaluate(() => document.fonts.ready);
    if (name === 'site' && width <= 860) {
      await page.locator('[data-musica]:visible button').waitFor();
      const overlaps = await page.evaluate(() => {
        const title = document.querySelector('main h1').getBoundingClientRect();
        const player = document.querySelector('[data-musica]').getBoundingClientRect();
        return title.left < player.right && title.right > player.left &&
          title.top < player.bottom && title.bottom > player.top;
      });
      if (overlaps) result.errors.push('O controle de áudio sobrepõe o título');
    }
    result.scrollWidth = await page.evaluate(() => document.documentElement.scrollWidth);
    if (result.scrollWidth > width + 1) result.errors.push('Overflow horizontal no documento');
    await page.screenshot({ path: path.join(output, file), animations: 'disabled' });
    const audit = await new AxeBuilder({ page }).setLegacyMode(true).analyze();
    result.violations = audit.violations.map(({ id, impact, nodes }) => ({
      id, impact, targets: nodes.map(({ target }) => target),
    }));
  } catch (error) {
    result.errors.push(error.message);
  } finally {
    await page.close();
  }
  return result;
}

async function captureGroup(name) {
  const group = groups[name];
  if (!group) throw new Error(`Grupo desconhecido: ${name}`);
  const results = [];
  const app = group.server ? await startRadar() : null;
  let browser;
  let context;
  try {
    let origin = app ? `http://127.0.0.1:${(await app.listen()).port}` : 'http://127.0.0.1:17686';
    const args = ['--disable-background-networking', '--use-angle=swiftshader', '--enable-unsafe-swiftshader'];
    if (group.extension) {
      const root = await realpath(path.join(repos, group.surfaces[0][1]));
      context = await chromium.launchPersistentContext('', {
        channel: 'chromium',
        executablePath: process.env.EXTENSION_CHROMIUM || chromium.executablePath(),
        headless: true,
        reducedMotion: 'reduce',
        args: [...args, `--disable-extensions-except=${root}`, `--load-extension=${root}`,
          '--proxy-server=http://127.0.0.1:1', '--proxy-bypass-list=<-loopback>'],
      });
      const worker = context.serviceWorkers()[0] || await context.waitForEvent('serviceworker', { timeout: 10_000 });
      origin = new URL(worker.url()).href.split('/').slice(0, 3).join('/');
    } else {
      browser = await chromium.launch({
        executablePath: process.env.PLAYWRIGHT_EXECUTABLE_PATH || '/usr/bin/google-chrome',
        headless: true,
        args,
      });
      context = await browser.newContext({ reducedMotion: 'reduce', serviceWorkers: 'block' });
    }
    for (const surface of group.surfaces) {
      for (const size of sizes) {
        const result = await inspect(context, origin, group, surface, size);
        results.push(result);
        console.log(result.name, result.width, result.errors.length, result.violations.length);
      }
    }
  } finally {
    try {
      await (browser ? browser.close() : context?.close());
    } finally {
      await app?.close();
      await writeFile(path.join(output, `${name}.json`), JSON.stringify(results, null, 2) + '\n');
    }
  }
  return results.length === group.surfaces.length * sizes.length &&
    results.every(({ errors, violations }) => errors.length === 0 && violations.length === 0);
}

for (const name of selected.length ? selected : Object.keys(groups)) {
  if (!(await captureGroup(name))) process.exitCode = 1;
}
