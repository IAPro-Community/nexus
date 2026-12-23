// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { TunnelStatus } from '../../types';

const mocks = vi.hoisted(() => ({
  getSystemInfo: vi.fn(),
  getTunnelStatus: vi.fn(),
  startTunnel: vi.fn(),
  stopTunnel: vi.fn(),
  setTunnelPreferences: vi.fn(),
  listRemoteDevices: vi.fn(),
  pushState: vi.fn(),
  remoteOwnerRequest: vi.fn(),
}));
vi.mock('../../nexus/api', () => ({ nexus: mocks }));

import { RemoteAccessTab } from './RemoteAccessTab';

const status = (extra: Partial<TunnelStatus> = {}): TunnelStatus => ({
  active: false,
  cloudflared_installed: true,
  auto_connect: false,
  ...extra,
});
let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;

beforeEach(() => {
  vi.useFakeTimers();
  container = document.body.appendChild(document.createElement('div'));
  root = createRoot(container);
  mocks.getSystemInfo.mockResolvedValue({ remote_connect_sdk: true });
  mocks.listRemoteDevices.mockResolvedValue({ devices: [] });
  mocks.pushState.mockRejectedValue(new Error('unavailable'));
  mocks.remoteOwnerRequest.mockRejectedValue(new Error('unavailable'));
});
afterEach(() => {
  act(() => root.unmount());
  container.remove();
  vi.useRealTimers();
  vi.clearAllMocks();
});
const render = async (initial: TunnelStatus) => {
  mocks.getTunnelStatus.mockResolvedValue(initial);
  await act(async () => root.render(<RemoteAccessTab />));
};
const toggle = () => container.querySelector<HTMLButtonElement>('[role="switch"]')!;

describe('RemoteAccessTab automatic connection', () => {
  it('saves the preference and shows the connection when it comes up', async () => {
    await render(status());
    expect(toggle().getAttribute('aria-checked')).toBe('false');
    mocks.setTunnelPreferences.mockResolvedValue({ auto_connect: true });
    await act(async () => toggle().click());
    expect(mocks.setTunnelPreferences).toHaveBeenCalledWith({ auto_connect: true });
    expect(toggle().getAttribute('aria-checked')).toBe('true');

    mocks.getTunnelStatus.mockResolvedValue(status({ active: true, auto_connect: true }));
    await act(async () => vi.advanceTimersByTimeAsync(5000));
    expect(container.textContent).toContain('Conexão ativa');
    const calls = mocks.getTunnelStatus.mock.calls.length;
    await act(async () => vi.advanceTimersByTimeAsync(20000));
    expect(mocks.getTunnelStatus).toHaveBeenCalledTimes(calls);
  });

  it('keeps the saved value when the server refuses the change', async () => {
    await render(status());
    mocks.setTunnelPreferences.mockRejectedValue(new Error('only on this computer'));
    await act(async () => toggle().click());
    expect(toggle().getAttribute('aria-checked')).toBe('false');
    expect(container.textContent).toContain('only on this computer');
  });

  it('stopping the connection does not turn the preference off', async () => {
    await render(status({ active: true, auto_connect: true }));
    mocks.stopTunnel.mockResolvedValue({ active: false });
    const stop = [...container.querySelectorAll('button')].find((button) =>
      button.textContent?.includes('Desativar conexão'),
    )!;
    await act(async () => stop.click());
    expect(mocks.stopTunnel).toHaveBeenCalledTimes(1);
    expect(toggle().getAttribute('aria-checked')).toBe('true');
  });

  it('keeps waiting for a slow address, can be canceled and reports a failure', async () => {
    await render(status());
    const button = (text: string) =>
      [...container.querySelectorAll('button')].find((item) => item.textContent?.includes(text));
    mocks.startTunnel.mockResolvedValue(status({ starting: true }));
    mocks.getTunnelStatus.mockResolvedValue(status({ starting: true }));
    await act(async () => button('Ativar conexão')!.click());
    expect(container.textContent).toContain('Preparando o endereço');
    expect(button('Cancelar conexão')!.disabled).toBe(false);
    await act(async () => vi.advanceTimersByTimeAsync(60000));
    expect(container.textContent).toContain('Preparando o endereço');

    mocks.getTunnelStatus.mockResolvedValue(status({ error: 'address unavailable' }));
    await act(async () => vi.advanceTimersByTimeAsync(5000));
    expect(container.textContent).toContain('address unavailable');
    expect(button('Ativar conexão')).toBeDefined();
  });
});
