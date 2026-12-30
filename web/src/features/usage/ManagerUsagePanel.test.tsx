// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { ManagerUsageReport } from '../../typeDefs/usage';

const mocks = vi.hoisted(() => ({
  getManagerUsage: vi.fn(),
  getCapacityPreferences: vi.fn(),
  putCapacityPreferences: vi.fn(),
}));
vi.mock('../../nexus/api', () => ({ nexus: mocks }));

import { managerTrendSeries, type ManagerReportAccount } from './managerReportModel';
import { ManagerUsagePanel } from './ManagerUsagePanel';

const now = Date.now();
const iso = (hours: number) => new Date(now + hours * 3_600_000).toISOString();
const report = (extra: Partial<ManagerUsageReport> = {}): ManagerUsageReport => ({
  generated_at: iso(0),
  since: iso(-30 * 24),
  days: 30,
  history_since: iso(-48),
  series: [
    {
      provider: 'claude',
      profile: 'ia1',
      scope_key: 's',
      group: '',
      kind: 'weekly',
      window_minutes: 10080,
      points: [
        { at: iso(-3), used: 40, reset_at: iso(50) },
        { at: iso(-2), used: 62, reset_at: iso(50) },
      ],
    },
  ],
  fleet: [
    {
      provider: 'claude',
      group: '',
      kind: 'weekly',
      accounts: 1,
      observed_days: 2,
      required_days: 7,
      peak_accounts: 0.62,
      peak_at: iso(-2),
    },
  ],
  tokens_enabled: true,
  tokens: [
    {
      day: new Date(now).toISOString().slice(0, 10),
      provider: 'claude',
      model: 'model-a',
      messages: 2,
      input_tokens: 100,
      output_tokens: 20,
      cache_read_tokens: 5000,
      cache_write_tokens: 0,
    },
  ],
  projects_hidden: false,
  collection: { enabled: false, can_change: true },
  ...extra,
});

let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;

beforeEach(() => {
  window.history.replaceState(null, '', '/manager?view=usage');
  container = document.body.appendChild(document.createElement('div'));
  root = createRoot(container);
  mocks.getManagerUsage.mockResolvedValue(report());
});
afterEach(() => {
  act(() => root.unmount());
  container.remove();
  vi.clearAllMocks();
});

const render = (trends: ReturnType<typeof managerTrendSeries> = []) =>
  act(async () => {
    root.render(
      <ManagerUsagePanel
        accounts={[]}
        active
        search={window.location.search}
        pace={[]}
        forecasts={[]}
        forecastState="ready"
        trends={trends}
        onOpenAccount={() => undefined}
      />,
    );
  });

describe('ManagerUsagePanel', () => {
  it('shows the recorded use with a keyboard control and a table', async () => {
    await render();
    expect(container.querySelector('output')?.textContent).toContain('62%');
    const scrubber = container.querySelector<HTMLInputElement>('figure input[type="range"]');
    expect(scrubber?.getAttribute('aria-valuetext')).toContain('62%');
    await act(async () => {
      const details = container.querySelector('details')!;
      details.open = true;
      details.dispatchEvent(new Event('toggle'));
    });
    expect(container.querySelectorAll('details tbody tr')).toHaveLength(2);
    expect(container.textContent).toContain('2 de 7 dias');
  });

  it('keeps the period in the address', async () => {
    await render();
    const option = [...container.querySelectorAll('button')].find(
      (button) => button.textContent === '7 dias',
    );
    await act(async () => option!.click());
    expect(new URLSearchParams(window.location.search).get('days')).toBe('7');
    expect(mocks.getManagerUsage).toHaveBeenLastCalledWith(7);
  });

  it('explains an empty history and turns the recording on', async () => {
    mocks.getManagerUsage.mockResolvedValue(
      report({ history_since: undefined, series: null, fleet: null, tokens: null }),
    );
    mocks.getCapacityPreferences.mockResolvedValue({ enabled: false, background_enabled: false });
    mocks.putCapacityPreferences.mockResolvedValue({});
    await render();
    expect(container.textContent).toContain('Ainda não há histórico de cotas');
    await act(async () =>
      container.querySelector<HTMLButtonElement>('button[role="switch"]')!.click(),
    );
    expect(mocks.putCapacityPreferences).toHaveBeenCalledWith({
      enabled: true,
      background_enabled: true,
    });
  });

  it('offers no collection control and no projects to a restricted Manager', async () => {
    mocks.getManagerUsage.mockResolvedValue(
      report({ projects_hidden: true, collection: { enabled: false, can_change: false } }),
    );
    await render();
    expect(container.querySelector('button[role="switch"]')).toBeNull();
    expect(container.textContent).not.toContain('Projeto');
  });

  it('keeps the last charts when a refresh fails', async () => {
    await render();
    mocks.getManagerUsage.mockRejectedValue(new Error('offline'));
    const refresh = [...container.querySelectorAll('button')].find((button) =>
      /Atualizar/.test(button.textContent ?? ''),
    );
    await act(async () => refresh!.click());
    expect(container.querySelector('[role="alert"]')?.textContent).toContain('offline');
    expect(container.querySelector('figure')).toBeTruthy();
  });

  it('identifies the account, provider and window of every trend chart', async () => {
    const row = (name: string, provider: string, kind: string) =>
      ({
        provider,
        name,
        windows: [
          {
            group: '',
            kind,
            coverage: { cycles: [{ reset_at: '2026-12-01T00:00:00Z', peak: 50, covered: true }] },
          },
        ],
      }) as unknown as ManagerReportAccount;
    const rows = [
      row('Work', 'codex', '5h'),
      row('Work', 'codex', 'weekly'),
      row('Home', 'claude', '5h'),
      row('C', 'claude', '5h'),
      row('D', 'claude', '5h'),
    ];
    await render(managerTrendSeries(rows, { maxSeries: Number.POSITIVE_INFINITY }));
    const card = container.querySelector('section[aria-labelledby="manager-trend-title"]')!;
    const labels = [...card.querySelectorAll('svg')].map((svg) => svg.getAttribute('aria-label'));
    expect(new Set(labels).size).toBe(4);
    expect(labels[0]).toContain('Work · codex · ');
    expect(card.querySelector('ol')?.textContent).toMatch(/pico 50%$/);
    expect(card.textContent).toContain('Séries além dos gráficos exibidos: 1.');
  });
});
