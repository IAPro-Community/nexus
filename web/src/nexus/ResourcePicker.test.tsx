// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, describe, expect, it, vi } from 'vitest';
import '../i18n';
import { nexus } from './api';
import { ResourcePicker } from './ResourcePicker';
import type { ProviderAccount } from '../types';

afterEach(() => {
  vi.restoreAllMocks();
  document.body.replaceChildren();
});

describe('resource picker quota evidence', () => {
  it('does not invent zero, mark an exhausted group available, or expose technical duration names', async () => {
    const account = {
      id: 'codex:fixture',
      provider: 'codex',
      profile: 'fixture',
      display_name: 'Fixture',
      authenticated: true,
      available: true,
      health: 'healthy',
      quota_view: {
        status: 'LIVE',
        fetched_at: new Date().toISOString(),
        model_groups: [
          {
            name: 'Primary',
            windows: [
              { kind: '5h', label: '5h', remaining: 0, status: 'LIVE' },
              { kind: 'weekly', label: 'Weekly', remaining: 80, status: 'LIVE' },
            ],
          },
          {
            name: 'Missing',
            windows: [{ kind: 'daily', label: 'Daily', remaining: null, status: 'LIVE' }],
          },
          {
            name: 'Custom',
            windows: [{ kind: 'window_90m', label: 'window_90m', remaining: 75, status: 'LIVE' }],
          },
        ],
      },
    } as unknown as ProviderAccount;
    vi.spyOn(nexus, 'listResources').mockResolvedValue({ accounts: [account], policy: 'BALANCED' });
    const host = document.createElement('div');
    document.body.append(host);
    const root = createRoot(host);
    try {
      await act(async () => {
        root.render(<ResourcePicker agentId="synthetic" />);
        await Promise.resolve();
      });
      const groups = host.querySelectorAll('.nx-resource-account__group');
      expect(groups).toHaveLength(3);
      expect(groups[0].textContent).toMatch(/Indisponível|Unavailable|No disponible/i);
      expect(groups[1].querySelector('[role="progressbar"]')).toBeNull();
      expect(groups[1].textContent).not.toContain('0%');
      expect(groups[2].textContent).not.toContain('window_90m');
      expect(groups[2].textContent).toMatch(/90\s*(min|minute|minuto)/i);
    } finally {
      await act(async () => {
        root.unmount();
      });
    }
  });

  it('does not confirm or draw an expired observation', async () => {
    const account = {
      id: 'codex:stale',
      provider: 'codex',
      profile: 'stale',
      display_name: 'Stale',
      authenticated: true,
      available: true,
      health: 'healthy',
      quota_view: {
        status: 'LIVE',
        fetched_at: new Date(Date.now() - 360_000).toISOString(),
        model_groups: [
          { name: 'Primary', windows: [{ kind: '5h', remaining: 80, status: 'LIVE' }] },
        ],
      },
    } as unknown as ProviderAccount;
    vi.spyOn(nexus, 'listResources').mockResolvedValue({ accounts: [account], policy: 'BALANCED' });
    const host = document.createElement('div');
    document.body.append(host);
    const root = createRoot(host);
    try {
      await act(async () => {
        root.render(<ResourcePicker agentId="synthetic" />);
        await Promise.resolve();
      });
      expect(host.querySelector('[role="progressbar"]')).toBeNull();
      expect(host.querySelector('.nx-resource-account')?.getAttribute('data-quota-state')).toBe(
        'stale',
      );
    } finally {
      await act(async () => {
        root.unmount();
      });
    }
  });
});
