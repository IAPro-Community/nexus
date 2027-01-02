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
  createTunnelInvite: vi.fn(),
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

const button = (text: string) =>
  [...document.querySelectorAll('button')].find((item) => item.textContent?.trim() === text);
const click = (text: string) => act(async () => button(text)!.click());

describe('RemoteAccessTab connection', () => {
  it('saves the automatic preference and follows the connection until it is on', async () => {
    await render(status());
    expect(toggle().getAttribute('aria-checked')).toBe('false');
    mocks.setTunnelPreferences.mockResolvedValue({ auto_connect: true });
    await act(async () => toggle().click());
    expect(mocks.setTunnelPreferences).toHaveBeenCalledWith({ auto_connect: true });
    expect(toggle().getAttribute('aria-checked')).toBe('true');

    mocks.getTunnelStatus.mockResolvedValue(status({ active: true, auto_connect: true }));
    await act(async () => vi.advanceTimersByTimeAsync(5000));
    expect(container.querySelector('[data-state="on"]')).not.toBeNull();
  });

  it('lets the owner allow the computer to sleep', async () => {
    await render(status({ keep_awake: true }));
    const awake = () => container.querySelectorAll<HTMLElement>('[role="switch"]')[1]!;
    expect(awake().getAttribute('aria-checked')).toBe('true');
    mocks.setTunnelPreferences.mockResolvedValue({ auto_connect: false, keep_awake: false });
    await act(async () => awake().click());
    expect(mocks.setTunnelPreferences).toHaveBeenCalledWith({ keep_awake: false });
    expect(awake().getAttribute('aria-checked')).toBe('false');
  });

  it('notices a connection that dropped later', async () => {
    await render(status({ active: true }));
    mocks.getTunnelStatus.mockResolvedValue(status());
    await act(async () => vi.advanceTimersByTimeAsync(15000));
    expect(container.querySelector('[data-state="off"]')).not.toBeNull();
    expect(button('Ativar conexão')).toBeDefined();
  });

  it('keeps the saved value when the server refuses the change', async () => {
    await render(status());
    mocks.setTunnelPreferences.mockRejectedValue(new Error('only on this computer'));
    await act(async () => toggle().click());
    expect(toggle().getAttribute('aria-checked')).toBe('false');
    expect(container.textContent).toContain('only on this computer');
  });

  it('confirms before turning off and keeps the automatic preference', async () => {
    await render(status({ active: true, auto_connect: true }));
    mocks.stopTunnel.mockResolvedValue({ active: false });
    await click('Desativar conexão');
    expect(mocks.stopTunnel).not.toHaveBeenCalled();
    const dialog = document.querySelector('[role="alertdialog"]')!;
    await act(async () =>
      [...dialog.querySelectorAll('button')]
        .find((item) => item.textContent === 'Desativar conexão')!
        .click(),
    );
    expect(mocks.stopTunnel).toHaveBeenCalledTimes(1);
    expect(toggle().getAttribute('aria-checked')).toBe('true');
  });

  it('shows how long the address has been prepared, then a clear failure', async () => {
    await render(status());
    const starting = status({ starting: true, starting_since: Math.floor(Date.now() / 1000) });
    mocks.startTunnel.mockResolvedValue(starting);
    mocks.getTunnelStatus.mockResolvedValue(starting);
    await click('Ativar conexão');
    expect(button('Cancelar')!.disabled).toBe(false);
    await act(async () => vi.advanceTimersByTimeAsync(125000));
    expect(container.textContent).toContain('Preparando há 2 min');

    mocks.getTunnelStatus.mockResolvedValue(status({ error: 'address unavailable' }));
    await act(async () => vi.advanceTimersByTimeAsync(5000));
    expect(container.textContent).toContain('A conexão não foi ativada');
    expect(container.querySelector('details')!.textContent).toContain('address unavailable');
    expect(button('Ativar conexão')).toBeDefined();
  });

  it('ignores a start that answers after it was canceled', async () => {
    await render(status());
    let answer: (value: TunnelStatus) => void = () => undefined;
    mocks.startTunnel.mockReturnValue(new Promise((resolve) => (answer = resolve)));
    mocks.stopTunnel.mockResolvedValue({ active: false });
    await click('Ativar conexão');
    await click('Cancelar');
    await act(async () => answer(status({ active: true })));
    expect(container.querySelector('[data-state="off"]')).not.toBeNull();
  });

  it('offers no owner controls on a paired phone', async () => {
    mocks.remoteOwnerRequest.mockRejectedValue(
      Object.assign(new Error('forbidden'), { status: 403 }),
    );
    await render(status({ active: true }));
    expect(container.textContent).toContain('abra esta tela no computador');
    expect(button('Desativar conexão')).toBeUndefined();
    expect(container.querySelector('[data-tour="remote-devices-card"]')).toBeNull();
    expect(container.querySelector('[data-tour="remote-push-card"]')).not.toBeNull();
  });

  it('shows neither screen before knowing which one applies', async () => {
    mocks.getSystemInfo.mockReturnValue(new Promise(() => undefined));
    await render(status());
    expect(button('Ativar conexão')).toBeUndefined();
    expect(button('Ativar Acesso Remoto')).toBeUndefined();
  });

  it('shows the real validity of a direct invitation', async () => {
    mocks.getSystemInfo.mockResolvedValue({ remote_connect_sdk: false });
    mocks.createTunnelInvite.mockResolvedValue({
      url: 'https://a.example.test',
      bootstrap_url: 'https://a.example.test/#x',
      access_code: '',
      role: 'viewer',
      expires_in_seconds: 900,
    });
    await render(status({ active: true, url: 'https://a.example.test' }));
    await click('QR Code para Mobile');
    expect(container.textContent).toContain('Expira em 15 min');
    expect(container.textContent).not.toContain('{{');
  });
});
