#!/usr/bin/env node
// Renders the NEX-ID-v2 sprites from the 3D model. Needs `npm install` here and
// the Playwright browser of web/. Usage: node render.mjs [output folder]
import { createRequire } from 'node:module';
import { mkdirSync, writeFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { build } from 'esbuild';

const here = import.meta.dirname;
const repo = resolve(here, '../../../..');
const out = resolve(process.argv[2] ?? resolve(repo, 'web/public/nex/v2'));
const { chromium } = createRequire(resolve(repo, 'web/package.json'))('playwright');
const bundle = await build({
  entryPoints: [resolve(here, 'src/sprites.ts')], bundle: true, write: false, format: 'iife', logLevel: 'error',
});
const browser = await chromium.launch({
  args: ['--use-gl=angle', '--use-angle=swiftshader', '--enable-unsafe-swiftshader'],
});
try {
  const page = await browser.newPage();
  page.on('pageerror', (error) => console.error(error.message));
  await page.setContent('<canvas></canvas>');
  await page.addScriptTag({ content: bundle.outputFiles[0].text });
  const bytes = (url) => Buffer.from(url.split(',')[1], 'base64');
  const { json, webp } = await page.evaluate(() => window.nexSprites());
  const hero = await page.evaluate(() => window.nexHero('happy'));
  mkdirSync(out, { recursive: true });
  writeFileSync(resolve(out, 'nex-atlas.json'), json + '\n');
  writeFileSync(resolve(out, 'nex-atlas.webp'), bytes(webp));
  writeFileSync(resolve(here, 'nex-hero.png'), bytes(hero));
  const { width, height, frames } = JSON.parse(json);
  console.log(`${frames.length} frames, ${width}x${height}, ${(bytes(webp).length / 1024).toFixed(0)} KB`);
} finally {
  await browser.close();
}
