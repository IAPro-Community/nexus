// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { ProviderAccount } from '../../types';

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
    const account: ProviderAccount = {
      id: 'codex:team',
      provider: 'codex',
      profile: 'team',
      display_name: 'Team account',
      authenticated: true,
      is_default: false,
      available: true,
      quota_remaining: 85,
      quota_total: 100,
      rate_limited: false,
      health: 'ok',
      last_checked: new Date(now).toISOString(),
      account_scope: { provider_id: 'codex', account_id: 'account-1', identity_version: '1' },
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
});
