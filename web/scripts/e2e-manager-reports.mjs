#!/usr/bin/env node
// Real authenticated Manager API smoke plus synthetic report presentation.
// Never uses real account credentials or modifies the operator's running host.
import assert from 'node:assert/strict';
import { mkdtemp, readFile } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import path from 'node:path';
import { launchFixtureBrowser, startFixtureServer, terminateProcess } from './e2e-fixture.mjs';

const { server, bootstrapUrl } = await startFixtureServer();
let browser;
try {
  const origin = new URL(bootstrapUrl).origin;
  assert.equal((await fetch(origin + '/api/v1/manager/report')).status, 401);
  const fixture = await launchFixtureBrowser(bootstrapUrl, { blockServiceWorkers: true });
  browser = fixture.browser;
  const { context, page } = fixture;
  const token = new URLSearchParams(new URL(bootstrapUrl).hash.slice(1)).get('nexus_bootstrap');
  const exchange = await context.request.post(origin + '/api/v1/auth/bootstrap', {
    data: { token },
    headers: { Origin: origin },
  });
  assert.equal(exchange.status(), 200);
  const real = await context.request.get(origin + '/api/v1/manager/report?days=7');
  assert.equal(real.status(), 200);
  const report = await real.json();
  assert.equal(report.days, 7);
  assert.ok(Array.isArray(report.accounts));
  assert.equal((await context.request.get(origin + '/api/v1/manager/report?days=8')).status(), 400);
  await page.setViewportSize({ width: 1440, height: 900 });
  await page.goto(origin + '/manager');
  await page.getByRole('button', { name: /Relatórios|Reports|Informes/ }).click();
  await page
    .getByRole('heading', { name: /Relatório de utilização|Usage report|Informe de uso/ })
    .waitFor();
  await page
    .getByText(/Nenhum dado de relatório|No report data|No hay datos del informe/)
    .waitFor();
  const output = await mkdtemp(path.join(tmpdir(), 'nexus-manager-report-'));
  await page.screenshot({ path: path.join(output, 'empty-real.png'), fullPage: true });
  await page.route('**/api/v1/manager/report?days=*', async (route) => {
    const days = Number(new URL(route.request().url()).searchParams.get('days'));
    await route.fulfill({
      json: {
        days,
        generated_at: '2026-12-17T20:00:00Z',
        accounts: [
          {
            provider: 'claude',
            name: 'Synthetic account',
            person: 'Synthetic developer',
            team: 'QA fixture',
            plan: 'Max',
            ownership: 'company',
            target_percent: 80,
            subscription: {
              monthly_cost_minor: 11000,
              currency: 'BRL',
              renewal_date: '2027-01-17',
            },
            assigned_at: '2026-12-01T00:00:00Z',
            windows: [
              {
                group: 'primary',
                kind: '5h',
                mean_peak: 88,
                max_peak: 100,
                cycles: 10,
                exhausted: 3,
                samples: 90,
                first: '2026-12-10T12:00:00Z',
                last: '2026-12-16T16:00:00Z',
              },
            ],
          },
        ],
      },
    });
  });
  await page
    .getByRole('combobox', { name: /Período do relatório|Reporting period|Período del informe/ })
    .selectOption('7');
  await page.getByText('Synthetic developer', { exact: true }).waitFor();
  await page
    .getByText(/Revisar capacidade|Review capacity|Revisar capacidad/, { exact: true })
    .waitFor();
  const download = page.waitForEvent('download');
  await page.getByRole('button', { name: /Exportar CSV|Export CSV/ }).click();
  const file = await download;
  const csv = await readFile(await file.path(), 'utf8');
  assert.ok(csv.includes('Synthetic developer'));
  assert.ok(csv.includes('"88","100","10","3","90"'));
  const financialDownload = page.waitForEvent('download');
  await page
    .getByRole('button', {
      name: /Exportar assinaturas CSV|Export subscriptions CSV|Exportar suscripciones CSV/,
    })
    .click();
  const financialCSV = await readFile(await (await financialDownload).path(), 'utf8');
  assert.ok(financialCSV.includes('"110.00","BRL","2027-01-17"'));
  assert.equal(financialCSV.split('\r\n').length, 2);
  await page.screenshot({
    path: path.join(output, 'report-desktop-synthetic.png'),
    fullPage: true,
  });
  await page.setViewportSize({ width: 390, height: 844 });
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= window.innerWidth));
  await page.screenshot({ path: path.join(output, 'report-mobile-synthetic.png'), fullPage: true });
  assert.deepEqual(fixture.collectors.pageErrors, []);
  console.log(
    'PASS Manager: real authenticated API, empty state, synthetic report, period, recommendation, usage and subscription CSV, mobile and no page errors.',
  );
  console.log('Evidence directory: ' + output);
} finally {
  await browser?.close();
  await terminateProcess(server);
}
