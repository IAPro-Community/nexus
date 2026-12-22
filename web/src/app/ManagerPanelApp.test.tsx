// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../i18n';

const mocks = vi.hoisted(() => ({
  listResources: vi.fn(),
  getManagerReport: vi.fn(),
  listManagerAssignments: vi.fn(),
  listManagerMetrics: vi.fn(),
  request: vi.fn(),
  initSession: vi.fn(),
  logoutSession: vi.fn(),
}));

vi.mock('../nexus/api', () => ({
  nexus: {
    listResources: mocks.listResources,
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
  container = document.createElement('div');
  document.body.appendChild(container);
  mocks.listResources.mockResolvedValue({ accounts: [], can_control: false });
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
    expect(mocks.initSession).toHaveBeenCalledTimes(1);
  });

  it('keeps the last account panel mounted when a refresh fails', async () => {
    mocks.listResources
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
