// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { nexus } from '../nexus/api';
import { useAppBadge } from './useAppBadge';

const setAppBadge = vi.fn(async (_count?: number) => undefined);
const settle = (ms = 0) => act(async () => void (await vi.advanceTimersByTimeAsync(ms)));

const roots: Root[] = [];
const Probe = () => {
  useAppBadge();
  return null;
};
async function openApp(): Promise<Root> {
  const root = createRoot(document.createElement('div'));
  roots.push(root);
  await act(async () => root.render(<Probe />));
  return root;
}

function device({ installed = true, permission = 'granted' } = {}) {
  vi.stubGlobal('Notification', { permission });
  vi.stubGlobal('matchMedia', () => ({ matches: installed }));
}

describe('number on the app icon', () => {
  beforeEach(() => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    vi.useFakeTimers();
    Object.defineProperty(navigator, 'setAppBadge', { value: setAppBadge, configurable: true });
  });
  afterEach(async () => {
    await act(async () => roots.splice(0).forEach((root) => root.unmount()));
    vi.useRealTimers();
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
    setAppBadge.mockClear();
    Reflect.deleteProperty(navigator, 'setAppBadge');
  });

  it('follows the computer while open and clears when the session ends', async () => {
    device();
    const waiting = vi.spyOn(nexus, 'pushWaiting').mockResolvedValue({ waiting: 2 });
    const app = await openApp();
    await settle();
    expect(setAppBadge).toHaveBeenLastCalledWith(2);
    waiting.mockResolvedValue({ waiting: 0 });
    await settle(5000);
    expect(setAppBadge).toHaveBeenLastCalledWith(0);
    waiting.mockResolvedValue({ waiting: 1 });
    await settle(5000);
    await act(async () => app.unmount());
    roots.length = 0;
    expect(setAppBadge).toHaveBeenLastCalledWith(0);
  });

  it('keeps the last number when the computer does not answer', async () => {
    device();
    vi.spyOn(nexus, 'pushWaiting').mockRejectedValue(new Error('offline'));
    await openApp();
    await settle(5000);
    expect(setAppBadge).not.toHaveBeenCalled();
  });

  it('shows no number on a device without notices', async () => {
    device({ permission: 'denied' });
    vi.spyOn(nexus, 'pushWaiting').mockResolvedValue({ waiting: 3 });
    await openApp();
    await settle();
    expect(setAppBadge).toHaveBeenLastCalledWith(0);
  });

  it('asks nothing in a browser tab or without the Badging API', async () => {
    const waiting = vi.spyOn(nexus, 'pushWaiting').mockResolvedValue({ waiting: 1 });
    device({ installed: false });
    await openApp();
    device();
    Reflect.deleteProperty(navigator, 'setAppBadge');
    await openApp();
    await settle(5000);
    expect(waiting).not.toHaveBeenCalled();
  });
});
