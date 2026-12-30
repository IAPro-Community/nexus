import { mkdirSync, rmSync } from 'node:fs';
import { launchFixtureBrowser, startFixtureServer, terminateProcess } from './e2e-fixture.mjs';

const out = process.argv[2];
mkdirSync(out, { recursive: true });
const { server, bootstrapUrl, isolatedDataDir, isolatedProjectPath } = await startFixtureServer();
let browser;
try {
  const session = await launchFixtureBrowser(bootstrapUrl, {
    blockServiceWorkers: true,
    showWelcome: true,
    clearStorage: false,
  });
  browser = session.browser;
  const { page } = session;
  await page.emulateMedia({ reducedMotion: 'reduce' });
  await page.setViewportSize({ width: 1280, height: 800 });
  await page.goto(bootstrapUrl, { waitUntil: 'domcontentloaded' });
  await page.getByRole('dialog').waitFor();
  await page.waitForTimeout(3000);
  await page.screenshot({ path: `${out}/guide-first-1280.png` });
  await page.keyboard.press('Escape');
  await page.waitForTimeout(800);
  await page.screenshot({ path: `${out}/hub-1280.png` });
  await page.locator('#nexus-hub-project-path').fill(isolatedProjectPath || `${isolatedDataDir}/project`);
  await page.keyboard.press('Enter');
  await page.locator('.nx-project-rail').waitFor();
  await page.waitForTimeout(2500);
  await page.screenshot({ path: `${out}/workspace-1280.png` });
} finally {
  await browser?.close().catch(() => {});
  await terminateProcess(server);
  rmSync(isolatedDataDir, { recursive: true, force: true });
}
