#!/usr/bin/env node
// CPU cost of the Nex page while nothing is asked of it. Prints one JSON line
// per scene so two builds can be compared on the same machine.
// NEXUS_E2E_BINARY picks the build; NEX_MEASURE_SECONDS the window per scene.
import { launchFixtureBrowser, startFixtureServer, terminateProcess } from './e2e-fixture.mjs';

const seconds = Number(process.env.NEX_MEASURE_SECONDS || 20);
const scenes = (process.env.NEX_MEASURE_MOODS || 'idle,working').split(',');
const { server, bootstrapUrl } = await startFixtureServer();
let browser;
try {
  const session = await launchFixtureBrowser(bootstrapUrl);
  browser = session.browser;
  const { context, page } = session;
  await page.setViewportSize({ width: 420, height: 420 });
  await page.goto(`${new URL(bootstrapUrl).origin}/nex-v2.html?lab=1`);
  await page.waitForFunction(() => window.__nexV2Metrics?.rigReady === true);
  const cdp = await context.newCDPSession(page);
  await cdp.send('Performance.enable');
  const read = async () => {
    const { metrics } = await cdp.send('Performance.getMetrics');
    return Object.fromEntries(metrics.map((item) => [item.name, item.value]));
  };
  for (const scene of scenes) {
    await page.click(`[data-lab-mood="${scene}"]`);
    await page.waitForTimeout(1500);
    const before = await read();
    await page.waitForTimeout(seconds * 1000);
    const after = await read();
    const clock = await page.evaluate(() => window.__nexV2Metrics.clock);
    console.log(
      JSON.stringify({
        scene,
        seconds,
        cpuPercent: Number(
          (((after.TaskDuration - before.TaskDuration) / seconds) * 100).toFixed(2),
        ),
        scriptPercent: Number(
          (((after.ScriptDuration - before.ScriptDuration) / seconds) * 100).toFixed(2),
        ),
        heapMB: Number((after.JSHeapUsedSize / 1048576).toFixed(1)),
        targetFps: clock.targetFps,
        p95FrameMs: clock.p95FrameMs,
      }),
    );
  }
} finally {
  await browser?.close();
  await terminateProcess(server);
}
