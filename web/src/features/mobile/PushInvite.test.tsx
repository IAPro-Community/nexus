// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import { usePushNotifications } from '../../shared/usePushNotifications';
import { PushInvite } from './PushInvite';

vi.mock('../../shared/usePushNotifications', () => ({ usePushNotifications: vi.fn() }));

const enable = vi.fn();
const state = (over: object = {}, info: object | null = {}) =>
  vi.mocked(usePushNotifications).mockReturnValue({
    info: info && { enabled: true, public_key: 'k', subscriptions: 0, ...info },
    supported: true,
    subscribed: false,
    busy: false,
    message: '',
    enable,
    ...over,
  } as unknown as ReturnType<typeof usePushNotifications>);

describe('PushInvite', () => {
  let host: HTMLDivElement;
  let root: Root;
  beforeEach(() => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    localStorage.clear();
    enable.mockClear();
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
  });
  const render = () => act(() => root.render(<PushInvite />));

  it('asks for the permission only after a tap', () => {
    state();
    render();
    expect(enable).not.toHaveBeenCalled();
    act(() => host.querySelector('button')?.click());
    expect(enable).toHaveBeenCalledOnce();
  });

  it('sends phones that came through Connect to the fixed address', () => {
    state({ supported: false }, { connect_device: true });
    render();
    expect(host.querySelector('a')?.href).toBe('https://connect.nexus.iapro.club/#notifications');
  });

  it('stays out of the way when on, unsupported or dismissed', () => {
    for (const setup of [
      () => state({ subscribed: true }),
      () => state({}, { connect_device: true, connect_subscribed: true }),
      () => state({ supported: false }),
      () => state({}, null),
    ]) {
      setup();
      render();
      expect(host.innerHTML).toBe('');
    }
    state();
    render();
    act(() => [...host.querySelectorAll('button')].at(-1)?.click());
    expect(host.innerHTML).toBe('');
    expect(localStorage.getItem('iapro:nexus:push-invite:v1')).toBe('true');
  });
});
