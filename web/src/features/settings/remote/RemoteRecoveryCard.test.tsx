// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import type { TunnelConnection } from './useTunnelConnection';
import { RemoteRecoveryCard } from './RemoteRecoveryCard';

declare global {
  var IS_REACT_ACT_ENVIRONMENT: boolean;
}
globalThis.IS_REACT_ACT_ENVIRONMENT = true;

const mocks = vi.hoisted(() => ({
  getSystemServiceStatus: vi.fn(),
  saveNamedTunnelConfig: vi.fn(),
  deleteNamedTunnelConfig: vi.fn(),
}));

vi.mock('../../../nexus/api', () => ({
  nexus: mocks,
}));

vi.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));

function makeConnection(overrides: Partial<TunnelConnection['status']> = {}): TunnelConnection {
  return {
    status: {
      active: false,
      cloudflared_installed: true,
      named_tunnel_configured: false,
      named_tunnel_source: '',
      ...overrides,
    },
    active: false,
    starting: false,
    stopping: false,
    failure: null,
    refresh: vi.fn().mockResolvedValue(undefined),
    start: vi.fn().mockResolvedValue(undefined),
    stop: vi.fn().mockResolvedValue(undefined),
    setAutoConnect: vi.fn(),
  };
}

describe('RemoteRecoveryCard', () => {
  let container: HTMLDivElement;

  beforeEach(() => {
    container = document.createElement('div');
    document.body.appendChild(container);
    mocks.getSystemServiceStatus.mockReset();
    mocks.saveNamedTunnelConfig.mockReset();
    mocks.deleteNamedTunnelConfig.mockReset();
    mocks.getSystemServiceStatus.mockResolvedValue({
      supported: true,
      platform: 'linux',
      manager: 'systemd-user',
      installed: false,
      enabled: false,
      running: false,
      linger_enabled: false,
      install_command: 'nexus service install --enable-remote',
      headless_vault_sealed: false,
      warnings: ['Linger disabled'],
    });
  });

  afterEach(() => {
    container.remove();
  });

  it('renders service status badges and saves a Named Tunnel config without exposing token', async () => {
    mocks.saveNamedTunnelConfig.mockResolvedValue({
      named_tunnel_configured: true,
      named_hostname: 'nexus.example.com',
      named_tunnel_source: 'saved',
    });
    const connection = makeConnection();
    const root = createRoot(container);

    await act(async () => {
      root.render(<RemoteRecoveryCard connection={connection} />);
    });

    expect(container.querySelector('[data-tour="remote-recovery-card"]')).not.toBeNull();
    expect(container.textContent).toContain('Linger disabled');
    expect(container.textContent).toContain('nexus service install --enable-remote');

    const hostInput = container.querySelector(
      'input[placeholder="nexus.example.com"]',
    ) as HTMLInputElement;
    const tokenInput = container.querySelector('input[type="password"]') as HTMLInputElement;
    const setValue = (el: HTMLInputElement, value: string) => {
      const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set;
      setter?.call(el, value);
      el.dispatchEvent(new Event('input', { bubbles: true }));
    };

    await act(async () => {
      setValue(hostInput, 'nexus.example.com');
      setValue(tokenInput, 'eyJhIjoiZXhhbXBsZS10b2tlbi12YWx1ZS0xMjM0NTY3ODkifQ');
    });

    const form = container.querySelector('form') as HTMLFormElement;
    await act(async () => {
      form.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    });

    expect(mocks.saveNamedTunnelConfig).toHaveBeenCalledWith({
      hostname: 'nexus.example.com',
      token: 'eyJhIjoiZXhhbXBsZS10b2tlbi12YWx1ZS0xMjM0NTY3ODkifQ',
    });
    expect(tokenInput.value).toBe('');
    expect(connection.refresh).toHaveBeenCalled();
    act(() => root.unmount());
  });
});
