// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../i18n';

const mocks = vi.hoisted(() => ({
  listResources: vi.fn(),
  logoutSession: vi.fn(),
}));

vi.mock('../nexus/api', () => ({
  nexus: { listResources: mocks.listResources },
}));

vi.mock('../api', () => ({
  logoutSession: mocks.logoutSession,
}));

import ManagerPanelApp from './ManagerPanelApp';

let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;

beforeEach(() => {
  container = document.createElement('div');
  document.body.appendChild(container);
  mocks.listResources.mockResolvedValue({ accounts: [], can_control: false });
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
});
