import { expect, onboard, t, test } from './app';

test('Verifica a criação de agente em janelas desktop', async ({ desktop }, testInfo) => {
  const { app, page } = desktop;
  await expect(page.getByRole('heading', { name: t('navAgents') })).toBeVisible();
  await page.screenshot({ path: testInfo.outputPath('agentes-vazio.png') });

  await onboard(page);
  await expect(page.locator('.list li').filter({ hasText: 'Agente E2E' })).toContainText(
    t('agentStatusActive'),
  );

  const window = await app.browserWindow(page);
  try {
    for (const width of [1024, 1200, 1440]) {
      await window.evaluate((browserWindow, size) => browserWindow.setContentSize(size, 760), width);
      await expect.poll(() => page.evaluate(() => innerWidth)).toBe(width);
      await expect
        .poll(() => page.evaluate(() => document.documentElement.scrollWidth <= innerWidth))
        .toBe(true);
      await page.locator('.list li').filter({ hasText: 'Agente E2E' }).scrollIntoViewIfNeeded();
      await page.screenshot({ path: testInfo.outputPath(`agente-ativo-${width}.png`) });
    }
  } finally {
    await window.dispose();
  }
});
