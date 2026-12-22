// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { ManagerManualSubscription, ProviderAccount } from '../../types';

const mocks = vi.hoisted(() => ({
  listManualSubscriptions: vi.fn(),
  listManagerAssignments: vi.fn(),
  saveManualSubscription: vi.fn(),
  linkManualSubscription: vi.fn(),
}));

vi.mock('../../nexus/api', () => ({
  NexusAPIError: class NexusAPIError extends Error {
    status = 500;
  },
  nexus: {
    listManualSubscriptions: mocks.listManualSubscriptions,
    listManagerAssignments: mocks.listManagerAssignments,
    saveManualSubscription: mocks.saveManualSubscription,
    linkManualSubscription: mocks.linkManualSubscription,
  },
}));

import { ManagerManualSubscriptions } from './ManagerManualSubscriptions';

let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;

const manual = (id: string): ManagerManualSubscription => ({
  id,
  name: `Subscription ${id}`,
  provider: 'codex',
  assigned_to: '',
  team: '',
  plan_label: 'Pro',
  ownership: 'unknown',
  subscription: { monthly_cost_minor: 1200, currency: 'USD', renewal_date: '' },
  archived: false,
  linked_scope: '',
  revision: 1,
  updated_at: '',
});

beforeEach(() => {
  container = document.createElement('div');
  document.body.appendChild(container);
  mocks.listManualSubscriptions.mockResolvedValue([manual('one'), manual('two')]);
  mocks.listManagerAssignments.mockResolvedValue([]);
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
  vi.clearAllMocks();
});

describe('manual subscription linking', () => {
  it('keeps the account selector state separate for each subscription row', async () => {
    const account: ProviderAccount = {
      id: 'account-1',
      provider: 'codex',
      profile: 'team',
      display_name: 'Team account',
      authenticated: true,
      is_default: false,
      available: true,
      quota_remaining: 100,
      quota_total: 100,
      rate_limited: false,
      health: 'ok',
      last_checked: '',
      account_scope: { provider_id: 'codex', account_id: 'account-1', identity_version: '1' },
    };
    root = createRoot(container);
    await act(async () => {
      root.render(<ManagerManualSubscriptions accounts={[account]} onBack={() => undefined} />);
    });
    const selects = container.querySelectorAll('select[aria-label]');
    expect(selects).toHaveLength(2);
    await act(async () => {
      const event = new Event('change', { bubbles: true });
      Object.defineProperty(event, 'target', { value: selects[0] });
      (selects[0] as HTMLSelectElement).value = 'account-1';
      selects[0].dispatchEvent(event);
    });
    expect((selects[0] as HTMLSelectElement).value).toBe('account-1');
    expect((selects[1] as HTMLSelectElement).value).toBe('');
  });
});
