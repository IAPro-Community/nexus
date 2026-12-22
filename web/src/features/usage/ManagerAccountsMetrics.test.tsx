// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { ManagerWindowMetric, ProviderAccount } from '../../types';

const mocks = vi.hoisted(() => ({
  listManagerAssignments: vi.fn(),
  listManagerMetrics: vi.fn(),
  saveManagerAssignment: vi.fn(),
}));

vi.mock('../../nexus/api', () => ({
  nexus: {
    listManagerAssignments: mocks.listManagerAssignments,
    listManagerMetrics: mocks.listManagerMetrics,
    saveManagerAssignment: mocks.saveManagerAssignment,
  },
}));

import { ManagerAccountsPanel } from './ManagerAccountsPanel';

let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;

beforeEach(() => {
  container = document.createElement('div');
  document.body.appendChild(container);
  mocks.listManagerAssignments.mockResolvedValue([]);
  mocks.listManagerMetrics.mockResolvedValue([]);
  mocks.saveManagerAssignment.mockResolvedValue({});
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
  vi.clearAllMocks();
});

describe('Manager account metric recovery', () => {
  it('keeps a still-valid forecast visible when a later metrics refresh fails', async () => {
    const now = Date.parse('2026-12-21T17:00:00Z');
    const resetAt = new Date(now + 60 * 60_000).toISOString();
    const metric: ManagerWindowMetric = {
      scope_key: 'codex/account-1/1',
      provider: 'codex',
      profile: 'team',
      group: 'primary',
      kind: '5h',
      expires_at: new Date(now + 5 * 60_000).toISOString(),
      reset_at: resetAt,
      forecast: {
        status: 'RISING',
        confidence: 'HIGH',
        samples: 3,
        used_per_hour: 8,
        projected_used_at_reset: 120,
        reset_at: resetAt,
      },
      cycles: 2,
    };
    const account: ProviderAccount = {
      id: 'codex:team',
      provider: 'codex',
      profile: 'team',
      display_name: 'Team account',
      authenticated: true,
      is_default: false,
      available: true,
      quota_remaining: 80,
      quota_total: 100,
      rate_limited: false,
      health: 'ok',
      last_checked: new Date(now).toISOString(),
      account_scope: { provider_id: 'codex', account_id: 'account-1', identity_version: '1' },
      quota_view: {
        status: 'LIVE',
        fetched_at: new Date(now).toISOString(),
        model_groups: [
          { key: 'primary', windows: [{ kind: '5h', remaining: 80, reset_time: resetAt }] },
        ],
      },
    };
    mocks.listManagerMetrics
      .mockResolvedValueOnce([metric])
      .mockRejectedValueOnce(new Error('metrics unavailable'));

    root = createRoot(container);
    await act(async () => {
      root.render(
        <ManagerAccountsPanel accounts={[account]} now={now} onRegister={() => undefined} />,
      );
      await Promise.resolve();
    });
    expect(container.querySelector('tbody tr')?.getAttribute('data-tone')).toBe('risk');

    await act(async () => {
      document.dispatchEvent(new Event('visibilitychange'));
      await Promise.resolve();
    });

    expect(container.querySelector('tbody tr')?.getAttribute('data-tone')).toBe('risk');
    expect(container.textContent).toContain('previsões anteriores podem estar desatualizadas');
  });
});
