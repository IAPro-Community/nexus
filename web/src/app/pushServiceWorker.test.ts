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
const getSubscription = vi.fn(async () => ({ endpoint: 'https://push.example/phone' }));
const fetchMock = vi.fn();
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
    fetchMock.mockReset();
    runInNewContext(source, {
      self: {
        location: new URL('https://nexus.example/'),
        addEventListener: (type: string, handler: Handler) => handlers.set(type, handler),
        registration: {
          showNotification,
          getNotifications,
          pushManager: { getSubscription },
        },
        clients: { matchAll, openWindow },
        navigator: { setAppBadge },
      },
      URL,
      Promise,
      AbortSignal,
      fetch: fetchMock,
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

  const answer = {
    runtime_id: 'r1',
    guard: { attention_fingerprint: 'f', attention_revision: 4, attention_generation: '3:7' },
    yes: 'Sim',
    no: 'Não',
    changed: 'Mudou',
    unsent: 'Não confirmada',
  };
  const tap = (action: string) => {
    const notification = {
      tag: 'a',
      title: 'Revisor',
      close: vi.fn(),
      data: { url: '/p/loja/terminals/r1', group: 'r1', answer },
    };
    return { notification, done: fire('notificationclick', { action, notification }) };
  };
  const reply = (status: number, body: unknown = {}) => ({ status, json: async () => body });

  it('offers yes and no only for a question the computer can match', async () => {
    await push({ tag: 'a', answer });
    await push({ tag: 'b' });
    await push({ tag: 'c', answer: { ...answer, guard: undefined } });
    const actions = showNotification.mock.calls.map(([, options]) => options.actions);
    expect(actions).toEqual([
      [
        { action: 'yes', title: 'Sim' },
        { action: 'no', title: 'Não' },
      ],
      undefined,
      undefined,
    ]);
  });

  it('sends one answer and closes the notice only once it was taken', async () => {
    let accept: (value: unknown) => void = () => undefined;
    fetchMock
      .mockResolvedValueOnce(reply(200, { csrf_token: 'csrf' }))
      .mockReturnValueOnce(new Promise((resolve) => (accept = resolve)));
    const first = tap('no');
    const again = tap('no');
    await again.done;
    await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(2));
    expect(first.notification.close).not.toHaveBeenCalled();
    accept(reply(202, { waiting: 1 }));
    await first.done;
    const [path, options] = fetchMock.mock.calls[1];
    expect(path).toBe('/api/v1/push/answer');
    expect(options.headers['X-CSRF-Token']).toBe('csrf');
    expect(JSON.parse(options.body)).toEqual({
      endpoint: 'https://push.example/phone',
      runtime_id: 'r1',
      guard: answer.guard,
      answer: 'no',
    });
    expect(first.notification.close).toHaveBeenCalledOnce();
    expect(setAppBadge).toHaveBeenCalledWith(1);
    expect(showNotification).not.toHaveBeenCalled();
    expect(openWindow).not.toHaveBeenCalled();
  });

  it.each([
    ['changed', () => Promise.resolve(reply(409)), 'Mudou'],
    ['refused', () => Promise.resolve(reply(403)), 'Não confirmada'],
    ['offline', () => Promise.reject(new Error('offline')), 'Não confirmada'],
  ])('says so when the answer was not taken: %s', async (_name, outcome, text) => {
    fetchMock.mockResolvedValueOnce(reply(200, { csrf_token: 'csrf' }));
    fetchMock.mockImplementationOnce(outcome);
    const { notification, done } = tap('yes');
    await done;
    expect(notification.close).not.toHaveBeenCalled();
    const [title, options] = showNotification.mock.calls[0];
    expect(title).toBe('Revisor');
    expect(options).toMatchObject({ body: text, tag: 'a' });
    // The next tap opens the terminal instead of answering again.
    expect(options.actions).toBeUndefined();
    expect(options.data).toEqual({ url: '/p/loja/terminals/r1', group: 'r1' });
  });
});
