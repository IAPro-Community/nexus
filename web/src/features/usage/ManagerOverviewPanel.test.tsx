// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { ManagerProviderResource } from '../../typeDefs/usage';
import type { ManagerWindowMetric } from '../../types';
import type { ManagerReport } from './managerReportModel';

vi.mock('../../nexus/api', () => ({
  nexus: {
    listManualSubscriptions: vi.fn().mockResolvedValue([]),
    listManagerAssignments: vi.fn().mockResolvedValue([]),
  },
}));

import { managerRows } from './managerAccountsModel';
import { ManagerOverviewForecastCard } from './ManagerOverviewForecastCard';
import { managerForecasts } from './managerOverviewModel';
import { ManagerOverviewPanel } from './ManagerOverviewPanel';
import { paceAccounts } from './managerPaceModel';
import { ManagerValuesPanel } from './ManagerValuesPanel';

let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;

beforeEach(() => {
  container = document.createElement('div');
  document.body.appendChild(container);
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
});

const percent = (value: number) => `${value}%`;
const limited = (index: number): ManagerProviderResource => ({
  id: `codex:${index}`,
  provider: 'codex',
  profile: `profile-${index}`,
  display_name: `Account ${index}`,
  authenticated: true,
  rate_limited: true,
});

const renderOverview = async (
  accounts: ManagerProviderResource[],
  onOpenAccounts: (filter?: string) => void = () => undefined,
) => {
  const now = Date.now();
  root = createRoot(container);
  await act(async () => {
    root.render(
      <ManagerOverviewPanel
        accounts={paceAccounts(managerRows(accounts, [], now), now)}
        now={now}
        assignmentsKnown
        onOpenAccounts={onOpenAccounts}
        onOpenAccount={() => undefined}
        onOpenUsage={() => undefined}
      />,
    );
  });
};

describe('Manager executive overview', () => {
  it('shows a forecast without implying certainty', async () => {
    const now = Date.now();
    const resetAt = new Date(now + 60 * 60_000).toISOString();
    const account: ManagerProviderResource = {
      ...limited(1),
      rate_limited: false,
      identity_verified: true,
      account_scope: {
        provider_id: 'codex',
        profile_id: 'profile-1',
        account_id: 'account-1',
        identity_version: '1',
      },
      quota_view: {
        status: 'LIVE',
        fetched_at: new Date(now).toISOString(),
        model_groups: [
          { key: 'primary', windows: [{ kind: '5h', remaining: 85, reset_time: resetAt }] },
        ],
      },
    };
    const metric = {
      scope_key: 'codex/account-1/1',
      provider: 'codex',
      profile: 'profile-1',
      group: 'primary',
      kind: '5h',
      expires_at: new Date(now + 5 * 60_000).toISOString(),
      reset_at: resetAt,
      forecast: { confidence: 'HIGH', projected_used_at_reset: 120, reset_at: resetAt },
      cycles: 0,
    } as unknown as ManagerWindowMetric;
    root = createRoot(container);
    await act(async () => {
      root.render(
        <ManagerOverviewForecastCard
          forecasts={managerForecasts(managerRows([account], [], now), [metric], now)}
          percent={percent}
        />,
      );
    });
    expect(container.textContent).toContain('Account 1');
    expect(container.textContent).toContain('120%');
    expect(container.textContent).toMatch(/confian/i);
    expect(container.textContent).not.toMatch(/certeza|guarantee/i);
  });

  it('keeps missing evidence distinct from zero', async () => {
    await renderOverview([]);
    expect(container.querySelector('[data-indicator="free"] strong')?.textContent).toBe('—');
    expect(container.textContent).toContain('Nenhum uso medido');
    expect(container.textContent).not.toMatch(/(^|\D)0% usado/);
  });

  it('counts the accounts beyond the visible four and opens the right list', async () => {
    const open = vi.fn();
    await renderOverview(
      Array.from({ length: 7 }, (_, index) => limited(index)),
      open,
    );
    const card = container.querySelector('[aria-labelledby="manager-attention-title"]')!;
    expect(container.querySelector('[data-indicator="attention"] strong')?.textContent).toBe('7');
    const more = [...card.querySelectorAll('button')].pop()!;
    expect(more.textContent).toContain('3');
    await act(async () => more.click());
    expect(open).toHaveBeenCalledExactlyOnceWith('risk');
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
    const report = {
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
    } as unknown as ManagerReport;

    root = createRoot(container);
    await act(async () => {
      root.render(
        <ManagerValuesPanel report={report} unavailable={false} resources={[]} now={now} />,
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
});
