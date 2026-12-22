// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { ManagerProviderResource } from '../../typeDefs/usage';

const mocks = vi.hoisted(() => ({
  getManagerReport: vi.fn(),
  listManagerAssignments: vi.fn(),
  listManagerMetrics: vi.fn(),
}));

vi.mock('../../nexus/api', () => ({
  nexus: {
    getManagerReport: mocks.getManagerReport,
    listManagerAssignments: mocks.listManagerAssignments,
    listManagerMetrics: mocks.listManagerMetrics,
  },
}));

import { ManagerOverviewPanel } from './ManagerOverviewPanel';

let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;

beforeEach(() => {
  container = document.createElement('div');
  document.body.appendChild(container);
  mocks.getManagerReport.mockResolvedValue({ days: 30, generated_at: '', accounts: [] });
  mocks.listManagerAssignments.mockResolvedValue([]);
  mocks.listManagerMetrics.mockResolvedValue([]);
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
  vi.clearAllMocks();
});

describe('Manager executive overview', () => {
  it('shows observed utilization and a forecast without implying certainty', async () => {
    const now = Date.now();
    const resetAt = new Date(now + 60 * 60_000).toISOString();
    const account: ManagerProviderResource = {
      id: 'codex:team',
      provider: 'codex',
      profile: 'team',
      display_name: 'Team account',
      authenticated: true,
      rate_limited: false,
      identity_verified: true,
      account_scope: {
        provider_id: 'codex',
        profile_id: 'team',
        account_id: 'account-1',
        identity_version: '1',
      },
      quota_view: {
        status: 'LIVE',
        fetched_at: new Date(now).toISOString(),
        model_groups: [
          {
            key: 'primary',
            windows: [{ kind: '5h', remaining: 85, reset_time: resetAt }],
          },
        ],
      },
    };
    mocks.listManagerMetrics.mockResolvedValue([
      {
        scope_key: 'codex/account-1/1',
        provider: 'codex',
        profile: 'team',
        group: 'primary',
        kind: '5h',
        expires_at: new Date(now + 5 * 60_000).toISOString(),
        reset_at: resetAt,
        forecast: {
          confidence: 'HIGH',
          projected_used_at_reset: 120,
          reset_at: resetAt,
        },
        cycles: 0,
      },
    ]);

    root = createRoot(container);
    await act(async () => {
      root.render(
        <ManagerOverviewPanel accounts={[account]} now={now} onOpenAccounts={() => undefined} />,
      );
    });

    expect(container.textContent).toContain('Team account');
    expect(container.textContent).toContain('120%');
    expect(container.textContent).toMatch(/confian|confidence/i);
    expect(container.textContent).not.toMatch(/certeza|guarantee/i);
  });

  it('keeps missing quota and forecast evidence distinct from zero', async () => {
    root = createRoot(container);
    await act(async () => {
      root.render(
        <ManagerOverviewPanel accounts={[]} now={Date.now()} onOpenAccounts={() => undefined} />,
      );
    });

    expect(container.textContent).toContain('Ainda não há amostras suficientes');
    expect(container.textContent).not.toContain('0%');
  });

  it('shows ownership in severity order and reports accounts beyond the visible six', async () => {
    mocks.listManagerAssignments.mockResolvedValue([
      {
        scope_key: 'codex/account-0/1',
        ownership: 'company',
        assigned_to: 'Ana',
        team: 'Platform',
        plan_label: '',
        revision: 1,
        updated_at: '',
      },
    ]);
    const accounts = Array.from({ length: 7 }, (_, index): ManagerProviderResource => ({
      id: `codex:profile-${index}`,
      provider: 'codex',
      profile: `profile-${index}`,
      display_name: `Account ${index}`,
      authenticated: true,
      rate_limited: true,
      identity_verified: true,
      account_scope: {
        provider_id: 'codex',
        profile_id: `profile-${index}`,
        account_id: `account-${index}`,
        identity_version: '1',
      },
    }));
    root = createRoot(container);
    await act(async () => {
      root.render(
        <ManagerOverviewPanel
          accounts={accounts}
          now={Date.now()}
          onOpenAccounts={() => undefined}
        />,
      );
    });

    expect(container.textContent).toContain('Ana · Platform · codex');
    expect(container.textContent).toContain('Contas além das seis exibidas: 1.');
    expect(
      container.querySelectorAll('section[aria-labelledby="manager-attention-title"] ul li'),
    ).toHaveLength(7);
  });

  it('localizes provider-reported custom windows and shows their reset time', async () => {
    const reset = Date.now() + 60 * 60_000;
    const account: ManagerProviderResource = {
      id: 'codex:custom',
      provider: 'codex',
      profile: 'custom',
      display_name: 'Custom account',
      authenticated: true,
      rate_limited: false,
      identity_verified: true,
      account_scope: {
        provider_id: 'codex',
        profile_id: 'custom',
        account_id: 'custom-account',
        identity_version: '1',
      },
      quota_view: {
        status: 'LIVE',
        fetched_at: new Date().toISOString(),
        model_groups: [
          {
            key: 'custom-pool',
            name: 'Custom pool',
            windows: [
              { kind: 'window_300m', remaining: 75, reset_time: new Date(reset).toISOString() },
            ],
          },
        ],
      },
    };
    root = createRoot(container);
    await act(async () => {
      root.render(
        <ManagerOverviewPanel
          accounts={[account]}
          now={Date.now()}
          onOpenAccounts={() => undefined}
        />,
      );
    });

    expect(container.textContent).toContain('Limite de 300 minutos');
    expect(container.textContent).toContain('Redefine em');
  });

  it('shows past renewal dates first and reports renewals beyond the visible five', async () => {
    const today = new Date();
    const now = new Date(today.getFullYear(), today.getMonth(), today.getDate(), 12).getTime();
    const dateAt = (offset: number) => {
      const date = new Date(today.getFullYear(), today.getMonth(), today.getDate() + offset);
      return [
        date.getFullYear(),
        String(date.getMonth() + 1).padStart(2, '0'),
        String(date.getDate()).padStart(2, '0'),
      ].join('-');
    };
    const offsets = [-10, -1, 1, 5, 8, 12, 15];
    mocks.getManagerReport.mockResolvedValue({
      days: 30,
      generated_at: new Date(now).toISOString(),
      accounts: offsets.map((offset, index) => ({
        provider: 'codex',
        name: `Account ${index}`,
        person: '',
        team: '',
        plan: '',
        ownership: 'unknown',
        target_percent: null,
        assigned_at: '',
        windows: [],
        subscription: {
          renewal_date: dateAt(offset),
          monthly_cost_minor: 1000,
          currency: 'BRL',
        },
      })),
    });

    root = createRoot(container);
    await act(async () => {
      root.render(
        <ManagerOverviewPanel accounts={[]} now={now} onOpenAccounts={() => undefined} />,
      );
    });

    const renewals = container.querySelectorAll(
      'section[aria-labelledby="manager-cost-title"] ul li',
    );
    expect(renewals).toHaveLength(5);
    expect(renewals[0].textContent).toContain('Account 1');
    expect(renewals[0].textContent).toContain('Data passou');
    expect(renewals[1].textContent).toContain('Account 0');
    expect(renewals[2].textContent).toContain('Account 2');
    expect(container.textContent).toContain('Renovações adicionais: 2.');
    expect(container.textContent).toContain('não confirma atraso ou falta de pagamento');
  });

  const renderOverview = async (
    accounts: ManagerProviderResource[],
    onOpenAccounts: (...args: unknown[]) => void = () => undefined,
  ) => {
    root = createRoot(container);
    await act(async () => {
      root.render(
        <ManagerOverviewPanel
          accounts={accounts}
          now={Date.now()}
          onOpenAccounts={onOpenAccounts}
        />,
      );
    });
    return container.querySelector('section[aria-labelledby="manager-attention-title"]')!;
  };
  const limited: ManagerProviderResource = {
    id: 'codex:limited',
    provider: 'codex',
    profile: 'limited',
    display_name: 'Limited account',
    authenticated: true,
    rate_limited: true,
  };

  it('opens accounts without passing the click event as a filter', async () => {
    const onOpenAccounts = vi.fn();
    const card = await renderOverview([], onOpenAccounts);
    const buttons = card.querySelectorAll('button');
    await act(async () => buttons[buttons.length - 1].click());
    expect(onOpenAccounts).toHaveBeenCalledExactlyOnceWith();
  });

  it('keeps limited accounts visible when only the report fails', async () => {
    mocks.getManagerReport.mockRejectedValue(new Error('500'));
    const card = await renderOverview([limited]);
    expect(card.textContent).toContain('Limited account');
    expect(card.textContent).not.toContain('Avaliação incompleta');
  });

  it('lists known attention items beside the notice when metrics fail', async () => {
    mocks.listManagerMetrics.mockRejectedValue(new Error('500'));
    const card = await renderOverview([limited]);
    expect(card.textContent).toContain('Limited account');
    expect(card.textContent).toContain('Avaliação incompleta');
  });

  it('identifies the account, provider and window of every trend chart', async () => {
    const row = (name: string, provider: string, kind: string) => ({
      provider,
      name,
      person: '',
      team: '',
      plan: '',
      ownership: 'unknown',
      target_percent: null,
      assigned_at: '',
      windows: [
        {
          group: '',
          kind,
          coverage: { cycles: [{ reset_at: '2026-12-01T00:00:00Z', peak: 50, covered: true }] },
        },
      ],
    });
    mocks.getManagerReport.mockResolvedValue({
      days: 30,
      generated_at: '',
      accounts: [
        row('Work', 'codex', '5h'),
        row('Work', 'codex', 'weekly'),
        row('Home', 'claude', '5h'),
        row('C', 'claude', '5h'),
        row('D', 'claude', '5h'),
      ],
    });
    await renderOverview([]);
    const card = container.querySelector('section[aria-labelledby="manager-trend-title"]')!;
    const labels = [...card.querySelectorAll('svg')].map((svg) => svg.getAttribute('aria-label'));
    expect(labels).toHaveLength(4);
    expect(new Set(labels).size).toBe(4);
    expect(labels[0]).toContain('Work · codex · ');
    expect(card.querySelector('figcaption')?.textContent).toContain('Work · codex · ');
    expect(card.querySelector('ol')?.textContent).toMatch(
      /^Ciclo encerrado em \d{2}\/\d{2}\/\d{2,4},? .+: pico 50%$/,
    );
    expect(card.textContent).toContain('Séries além dos gráficos exibidos: 1.');
  });
});
