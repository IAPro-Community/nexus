// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import type { AccountPreferences } from '../../nexus/api';

const mocks = vi.hoisted(() => ({
  getRuntimes: vi.fn(),
  getPreferences: vi.fn(),
  setPreferences: vi.fn(),
  toastSuccess: vi.fn(),
  toastError: vi.fn(),
}));

vi.mock('../../nexus/api', () => ({
  nexus: {
    getAllRuntimes: mocks.getRuntimes,
    getAccountPreferences: mocks.getPreferences,
    setAccountPreferences: mocks.setPreferences,
  },
}));

vi.mock('sonner', () => ({
  toast: { success: mocks.toastSuccess, error: mocks.toastError },
}));

import { UsageBalancingPanel } from './UsageBalancingPanel';

const preferences: AccountPreferences = {
  automatic_fallback: true,
  binding_min_remaining: 15,
  switch_at_used_percent: 90,
  preventive_switching: false,
};

describe('UsageBalancingPanel preventive consent', () => {
  let container: HTMLDivElement;
  let root: ReturnType<typeof createRoot>;

  beforeEach(async () => {
    vi.clearAllMocks();
    await i18n.changeLanguage('en');
    mocks.getRuntimes.mockResolvedValue([]);
    mocks.getPreferences.mockResolvedValue(preferences);
    mocks.setPreferences.mockImplementation(async (patch: Partial<AccountPreferences>) => ({
      ...preferences,
      ...patch,
    }));
    container = document.createElement('div');
    document.body.append(container);
    root = createRoot(container);
  });

  afterEach(async () => {
    await act(async () => root.unmount());
    container.remove();
  });

  it('keeps preventive switching separately disabled until the user opts in', async () => {
    await act(async () => {
      root.render(<UsageBalancingPanel />);
      await Promise.resolve();
      await Promise.resolve();
    });

    const switches = container.querySelectorAll<HTMLButtonElement>('[role="switch"]');
    expect(switches).toHaveLength(2);
    expect(switches[0].getAttribute('aria-checked')).toBe('true');
    expect(switches[1].getAttribute('aria-checked')).toBe('false');
    expect(container.textContent).toContain('90% confirmed usage');

    await act(async () => {
      switches[1].dispatchEvent(new MouseEvent('click', { bubbles: true }));
      await Promise.resolve();
      await Promise.resolve();
    });

    expect(mocks.setPreferences).toHaveBeenCalledWith({ preventive_switching: true });
    expect(mocks.toastSuccess).toHaveBeenCalled();
  });
});
