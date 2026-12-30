// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../i18n';

const mocks = vi.hoisted(() => ({
  listManagerResources: vi.fn(),
  getManagerReport: vi.fn(),
  listManagerAssignments: vi.fn(),
  listManagerMetrics: vi.fn(),
  request: vi.fn(),
  initSession: vi.fn(),
  logoutSession: vi.fn(),
}));

vi.mock('../nexus/api', () => ({
  nexus: {
    listManagerResources: mocks.listManagerResources,
    getManagerReport: mocks.getManagerReport,
    listManagerAssignments: mocks.listManagerAssignments,
    listManagerMetrics: mocks.listManagerMetrics,
  },
}));

vi.mock('../api', () => ({
  request: mocks.request,
  initSession: mocks.initSession,
  logoutSession: mocks.logoutSession,
}));

import ManagerPanelApp from './ManagerPanelApp';

let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;

beforeEach(() => {
  window.history.replaceState(null, '', '/manager');
  window.localStorage.clear();
  container = document.createElement('div');
  document.body.appendChild(container);
  mocks.listManagerResources.mockResolvedValue({ accounts: [], can_control: false });
  mocks.getManagerReport.mockResolvedValue({ days: 30, generated_at: '', accounts: [] });
  mocks.listManagerAssignments.mockResolvedValue([]);
  mocks.listManagerMetrics.mockResolvedValue([]);
  mocks.request.mockResolvedValue({ access_mode: 'authenticated' });
  mocks.initSession.mockResolvedValue({ authenticated: true, role: 'manager', csrf_token: 'test' });
  mocks.logoutSession.mockResolvedValue(true);
});

afterEach(() => {
  act(() => root.unmount());
  container.remove();
  vi.clearAllMocks();
});

const render = async () => {
  root = createRoot(container);
  await act(async () => {
    root.render(<ManagerPanelApp />);
  });
};

const endSessionButton = () =>
  Array.from(container.querySelectorAll('button')).find((button) =>
    /encerrar sess|end session|cerrar sesi/i.test(button.textContent || ''),
  );

describe('Manager panel session control', () => {
  // A restricted manager device must be able to revoke itself. The control is
  // the only way out before the idle TTL, so its absence is a real gap.
  it('ends the session from the restricted panel', async () => {
    await render();
    const button = endSessionButton();
    expect(button).toBeTruthy();
    await act(async () => {
      button!.dispatchEvent(new MouseEvent('click', { bubbles: true }));
    });
    expect(mocks.logoutSession).toHaveBeenCalledTimes(1);
  });

  // An unconfirmed server response must never be presented as a completed
  // logout: the local session ended, but the user has to know the server did
  // not confirm it.
  it('reports an unconfirmed logout instead of claiming success', async () => {
    mocks.logoutSession.mockResolvedValue(false);
    await render();
    await act(async () => {
      endSessionButton()!.dispatchEvent(new MouseEvent('click', { bubbles: true }));
    });
    const alert = container.querySelector('[role="alert"]');
    expect(alert?.textContent).toBeTruthy();
  });

  it('shows the internal-network mode without offering a fake logout', async () => {
    mocks.request.mockResolvedValue({ access_mode: 'internal-network' });
    await render();
    expect(container.textContent).toContain('Rede interna');
    expect(endSessionButton()).toBeFalsy();
    expect(container.textContent).not.toContain('Visão externa do gestor');
    expect(container.querySelectorAll('[data-tour="manager-executive-overview"]')).toHaveLength(1);
    expect(mocks.initSession).toHaveBeenCalledTimes(1);
    expect(mocks.listManagerAssignments).toHaveBeenCalledTimes(1);
    expect(mocks.listManagerMetrics).toHaveBeenCalledTimes(1);
  });

  it('restores the selected view and account filter from the URL', async () => {
    window.history.replaceState(null, '', '/manager?view=accounts&filter=risk');
    await render();

    expect(container.querySelector('button[aria-current="page"]')?.textContent).toContain('Contas');
    expect(container.querySelector('[data-filter][aria-pressed="true"]')).toHaveProperty(
      'dataset.filter',
      'risk',
    );
  });

  it('keeps the last account panel mounted when a refresh fails', async () => {
    mocks.listManagerResources
      .mockResolvedValueOnce({
        accounts: [
          {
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
          },
        ],
      })
      .mockRejectedValueOnce(new Error('offline'));
    await render();
    await act(async () => {
      document.dispatchEvent(new Event('visibilitychange'));
    });
    expect(container.textContent).toContain('Falha ao atualizar');
    expect(container.textContent).toContain('Team account');
  });
});

const HOUR = 3_600_000;
const account = (name: string, used: number, elapsed: number, state = 'ready') => ({
  id: name,
  provider: 'claude',
  profile: name,
  display_name: name,
  authenticated: true,
  rate_limited: false,
  identity_verified: true,
  account_scope: {
    provider_id: 'claude',
    profile_id: name,
    account_id: name,
    identity_version: '1',
  },
  insight: {
    state,
    next_action: 'use',
    windows: [
      {
        kind: 'weekly',
        state: 'measured',
        remaining: 100 - used,
        pace: used - elapsed,
        reset_at: new Date(Date.now() + 30 * HOUR).toISOString(),
        forecast: { status: 'lasts' },
      },
    ],
  },
});
const nav = () =>
  Array.from(container.querySelectorAll('nav button')).map((item) => item.textContent ?? '');
const click = async (target: Element | null | undefined) => {
  expect(target).toBeTruthy();
  await act(async () => {
    (target as HTMLElement).click();
  });
};
const button = (text: string) =>
  Array.from(document.querySelectorAll('button')).find((item) => item.textContent?.includes(text));

describe('Manager panel areas', () => {
  beforeEach(() => {
    mocks.listManagerResources.mockResolvedValue({
      accounts: [account('calm', 17, 79), account('fast', 60, 47), account('old', 5, 50, 'stale')],
    });
  });

  it('shows the same accounts in the indicator and in the list it opens', async () => {
    await render();
    const value = (id: string) =>
      container.querySelector(`[data-indicator="${id}"] strong`)?.textContent;
    expect([value('ok'), value('attention'), value('unknown')]).toEqual(['1', '1', '1']);
    const attention = container.querySelector('[aria-labelledby="manager-attention-title"]');
    expect(attention?.textContent).toContain('fast');
    expect(attention?.textContent).not.toContain('calm');
    const use = container.querySelector('[aria-labelledby="manager-observed-title"]');
    expect(use?.textContent).toContain('old—Sem dados agora');

    await click(container.querySelector('[data-indicator="attention"]'));
    expect(window.location.search).toBe('?view=accounts&filter=risk');
    const rows = Array.from(container.querySelectorAll('tbody tr')).map((row) => row.textContent);
    expect(rows).toHaveLength(1);
    expect(rows[0]).toContain('fast');
    expect(rows[0]).toContain('Gastando rápido');
  });

  it('keeps the values area closed until the person shows the costs', async () => {
    window.history.replaceState(null, '', '/manager?view=values');
    await render();
    expect(nav().join()).not.toContain('Valores');
    expect(container.querySelector('h1')?.textContent).toBe('Visão geral');

    await click(button('Aparência'));
    const toggle = Array.from(document.querySelectorAll('[role="dialog"] input, [role="switch"]'))
      .filter((item) => item.closest('label, div')?.textContent?.includes('Mostrar valores'))
      .pop();
    await click(toggle);
    expect(nav().join()).toContain('Valores');
    expect(window.localStorage.getItem('iapro:nexus:manager-show-costs')).toBe('1');
  });

  it('offers the twenty themes and applies the chosen one', async () => {
    await render();
    await click(button('Aparência'));
    expect(document.querySelectorAll('[data-theme-option]')).toHaveLength(20);
    await click(document.querySelector('[data-theme-option="dracula"]'));
    expect(document.documentElement.dataset.preset).toBe('dracula');
    expect(JSON.stringify({ ...window.localStorage })).toContain('dracula');
  });

  it('does not call accounts unassigned while the assignments are unknown', async () => {
    mocks.listManagerAssignments.mockRejectedValue(new Error('offline'));
    await render();
    expect(container.querySelector('[data-indicator="unassigned"] strong')?.textContent).toBe('—');
    expect(container.querySelector('#manager-unassigned-title')).toBeNull();
  });
});
