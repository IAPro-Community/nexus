// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { describe, expect, it, vi } from 'vitest';
import { SessionLog } from './SessionLog';

declare global {
  var IS_REACT_ACT_ENVIRONMENT: boolean;
}
globalThis.IS_REACT_ACT_ENVIRONMENT = true;

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string, params?: Record<string, unknown>) => {
      if (key === 'sessions.log.changedTo') return `changed to ${String(params?.profile || '')}`;
      return key;
    },
    i18n: { language: 'en' },
  }),
}));

vi.mock('../../nexus/api', () => ({
  nexus: {
    getTelemetryStats: vi.fn().mockResolvedValue({
      period_days: 7,
      total_sessions: 2,
      total_fallbacks: 1,
      total_rate_limits: 1,
    }),
    getTelemetryHistory: vi.fn().mockResolvedValue([
      {
        timestamp: '2026-12-28T15:00:00Z',
        type: 'FALLBACK_TRIGGERED',
        provider_id: 'codex',
        profile_id: 'p1',
        account_name: 'Carlos',
        fallback_profile: 'p2',
        fallback_account_name: 'Maria',
        workspace: '/projetos/nexus',
      },
    ]),
  },
}));

describe('SessionLog', () => {
  it('shows Manager-assigned account names on account switch events', async () => {
    const container = document.createElement('div');
    document.body.append(container);
    const root = createRoot(container);
    act(() => root.render(React.createElement(SessionLog)));

    const toggle = container.querySelector('button');
    expect(toggle).toBeTruthy();
    await act(async () => {
      toggle?.click();
      await Promise.resolve();
      await Promise.resolve();
      await Promise.resolve();
    });

    expect(container.textContent).toContain('p1 (Carlos)');
    expect(container.textContent).toContain('changed to p2 (Maria)');

    act(() => root.unmount());
    container.remove();
  });
});
