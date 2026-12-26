import { beforeEach, describe, expect, it, vi } from 'vitest';
import { existsSync, readFileSync } from 'node:fs';
import { runInNewContext } from 'node:vm';

const source = readFileSync(new URL('../../public/sw.js', import.meta.url), 'utf8');

type Handler = (event: Record<string, unknown>) => void;
const handlers = new Map<string, Handler>();
const showNotification = vi.fn(async (_title: string, _options: Record<string, unknown>) => {});
const getNotifications = vi.fn(async (): Promise<unknown[]> => []);
const matchAll = vi.fn(async (): Promise<unknown[]> => []);
const openWindow = vi.fn(async () => null);
const setAppBadge = vi.fn(async (_count: number) => {});

async function fire(type: string, event: Record<string, unknown>) {
  let work: unknown;
  handlers.get(type)?.({ ...event, waitUntil: (promise: unknown) => (work = promise) });
  await work;
}

const push = (payload: unknown) => fire('push', { data: { json: () => payload } });
const click = (url: string) =>
  fire('notificationclick', { notification: { close: () => undefined, data: { url } } });

describe('notifications in the service worker', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    runInNewContext(source, {
      self: {
        location: new URL('https://nexus.example/'),
        addEventListener: (type: string, handler: Handler) => handlers.set(type, handler),
        registration: { showNotification, getNotifications },
        clients: { matchAll, openWindow },
        navigator: { setAppBadge },
      },
      URL,
      Promise,
    });
  });

  it('uses icons that exist and never leaves this address', async () => {
    await push({ title: 'Revisor', body: 'Loja', url: '//evil.example/x', tag: 'a', group: 'r1' });
    const options = showNotification.mock.calls[0][1];
    for (const icon of [options.icon, options.badge]) {
      expect(existsSync(new URL(`../../public${String(icon)}`, import.meta.url))).toBe(true);
    }
    expect(options.data).toEqual({ url: '/', group: 'r1' });
  });

  it('puts the number of waiting requests on the icon', async () => {
    await push({ url: '/agents', tag: 'a', waiting: 2 });
    await push({ url: '/agents', tag: 'b', waiting: 0 });
    expect(setAppBadge.mock.calls).toEqual([[2], [0]]);
    // A test notice says nothing about who waits.
    for (const waiting of [undefined, -1, '3', 1.5]) await push({ tag: 'c', waiting });
    expect(setAppBadge).toHaveBeenCalledTimes(2);
  });

  it('still notifies when the icon cannot show a number', async () => {
    setAppBadge.mockRejectedValueOnce(new Error('unsupported'));
    await push({ title: 'Revisor', tag: 'a', waiting: 1 });
    expect(showNotification).toHaveBeenCalledTimes(1);
  });

  it('retires the previous request of the same agent only', async () => {
    const shown = ['r1', 'r1', 'r2'].map((group, index) => ({
      tag: ['old', 'new', 'other'][index],
      data: { group },
      close: vi.fn(),
    }));
    getNotifications.mockResolvedValueOnce(shown);
    await push({ url: '/agents', tag: 'new', group: 'r1' });
    expect(shown.map((item) => item.close.mock.calls.length)).toEqual([1, 0, 0]);
  });

  it('takes the open window to the agent instead of opening another', async () => {
    const client = {
      url: 'https://nexus.example/agents',
      focus: vi.fn(async () => null),
      postMessage: vi.fn(),
    };
    matchAll.mockResolvedValueOnce([client]);
    await click('/p/loja/terminals/r1');
    expect(client.postMessage).toHaveBeenCalledWith({
      type: 'nexus:open-route',
      url: '/p/loja/terminals/r1',
    });
    expect(client.focus).toHaveBeenCalled();
    expect(openWindow).not.toHaveBeenCalled();
    await click('/p/loja/terminals/r1');
    expect(openWindow).toHaveBeenCalledWith('https://nexus.example/p/loja/terminals/r1');
  });
});
