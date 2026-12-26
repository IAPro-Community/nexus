// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../i18n';
import { nexus } from '../nexus/api';
import { usePushNotifications, usePushSubscriptionChangeListener } from './usePushNotifications';

vi.mock('../nexus/api', () => ({
  nexus: {
    pushState: vi.fn(),
    subscribePush: vi.fn(),
    unsubscribePush: vi.fn(),
    sendPushTest: vi.fn(),
  },
}));

// "AQID" is the base64url of these bytes.
const KEY = 'AQID';
const subscription = (key: number[]) => ({
  endpoint: 'https://push.example/device',
  options: { applicationServerKey: new Uint8Array(key).buffer },
  toJSON: () => ({ keys: { p256dh: 'p', auth: 'a' } }),
  unsubscribe: vi.fn(async () => true),
});

describe('push state of this device', () => {
  let host: HTMLDivElement;
  let root: Root;
  let current: ReturnType<typeof usePushNotifications>;
  const getSubscription = vi.fn();
  const subscribe = vi.fn();
  const Probe = () => {
    current = usePushNotifications();
    return null;
  };
  const GlobalProbe = () => {
    usePushSubscriptionChangeListener();
    return null;
  };
  const render = () => act(async () => root.render(<Probe />));

  beforeEach(() => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    vi.clearAllMocks();
    localStorage.clear();
    vi.stubGlobal('PushManager', class {});
    vi.stubGlobal('Notification', { permission: 'granted' });
    Object.defineProperty(navigator, 'serviceWorker', {
      configurable: true,
      value: { ready: Promise.resolve({ pushManager: { getSubscription, subscribe } }) },
    });
    vi.mocked(nexus.pushState).mockResolvedValue({
      enabled: true,
      public_key: KEY,
      subscriptions: 0,
    } as never);
    vi.mocked(nexus.subscribePush).mockResolvedValue({ subscribed: true, subscriptions: 1 });
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.unstubAllGlobals();
  });

  it('is on only after the computer accepted this subscription', async () => {
    getSubscription.mockResolvedValue(subscription([1, 2, 3]));
    await render();
    expect(nexus.subscribePush).toHaveBeenCalledWith(
      expect.objectContaining({ endpoint: 'https://push.example/device' }),
    );
    expect(current.subscribed).toBe(true);
    expect(subscribe).not.toHaveBeenCalled();
  });

  it('is not on when the computer cannot confirm it', async () => {
    getSubscription.mockResolvedValue(subscription([1, 2, 3]));
    vi.mocked(nexus.subscribePush).mockRejectedValue(new Error('too many push subscriptions'));
    await render();
    expect(current.subscribed).toBe(false);
  });

  it('subscribes again when the computer changed its key', async () => {
    const stale = subscription([9, 9, 9]);
    getSubscription.mockResolvedValue(stale);
    subscribe.mockResolvedValue(subscription([1, 2, 3]));
    await render();
    expect(stale.unsubscribe).toHaveBeenCalledOnce();
    expect(subscribe).toHaveBeenCalledOnce();
    expect(current.subscribed).toBe(true);
  });

  it('registers nothing for a device that never subscribed', async () => {
    getSubscription.mockResolvedValue(null);
    await render();
    expect(nexus.subscribePush).not.toHaveBeenCalled();
    expect(subscribe).not.toHaveBeenCalled();
    expect(current.subscribed).toBe(false);
  });

  it('re-registers with the computer when the service worker reports pushsubscriptionchange', async () => {
    const swEvents = new EventTarget();
    Object.defineProperty(navigator, 'serviceWorker', {
      configurable: true,
      value: {
        ready: Promise.resolve({ pushManager: { getSubscription, subscribe } }),
        addEventListener: swEvents.addEventListener.bind(swEvents),
        removeEventListener: swEvents.removeEventListener.bind(swEvents),
      },
    });
    getSubscription.mockResolvedValue(subscription([1, 2, 3]));
    await act(async () => root.render(<GlobalProbe />));
    await act(async () => new Promise((resolve) => setTimeout(resolve, 0)));
    expect(nexus.subscribePush).toHaveBeenCalledTimes(1);

    await act(async () => {
      swEvents.dispatchEvent(
        new MessageEvent('message', { data: { type: 'nexus:push-subscription-changed' } }),
      );
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(nexus.subscribePush).toHaveBeenCalledTimes(2);
  });

  it('recreates a missing subscription after pushsubscriptionchange when permission is granted', async () => {
    const swEvents = new EventTarget();
    const renewed = subscription([1, 2, 3]);
    getSubscription.mockResolvedValue(null);
    subscribe.mockImplementation(async () => {
      getSubscription.mockResolvedValue(renewed);
      return renewed;
    });
    Object.defineProperty(navigator, 'serviceWorker', {
      configurable: true,
      value: {
        ready: Promise.resolve({ pushManager: { getSubscription, subscribe } }),
        addEventListener: swEvents.addEventListener.bind(swEvents),
        removeEventListener: swEvents.removeEventListener.bind(swEvents),
      },
    });
    localStorage.setItem('iapro:nexus:push-auto-restore:v1', 'true');
    await act(async () => root.render(<GlobalProbe />));

    await act(async () => {
      swEvents.dispatchEvent(
        new MessageEvent('message', { data: { type: 'nexus:push-subscription-changed' } }),
      );
      await new Promise((resolve) => setTimeout(resolve, 0));
    });

    expect(subscribe).toHaveBeenCalledWith({
      userVisibleOnly: true,
      applicationServerKey: new Uint8Array([1, 2, 3]),
    });
    expect(nexus.subscribePush).toHaveBeenCalledWith(
      expect.objectContaining({ endpoint: 'https://push.example/device' }),
    );
  });

  it('does not create a subscription at startup without a saved opt-in', async () => {
    const swEvents = new EventTarget();
    getSubscription.mockResolvedValue(null);
    Object.defineProperty(navigator, 'serviceWorker', {
      configurable: true,
      value: {
        ready: Promise.resolve({ pushManager: { getSubscription, subscribe } }),
        addEventListener: swEvents.addEventListener.bind(swEvents),
        removeEventListener: swEvents.removeEventListener.bind(swEvents),
      },
    });
    await act(async () => root.render(<GlobalProbe />));
    await act(async () => new Promise((resolve) => setTimeout(resolve, 0)));
    expect(subscribe).not.toHaveBeenCalled();
    expect(nexus.subscribePush).not.toHaveBeenCalled();
  });

  it('answers from the notice only together with the question', async () => {
    vi.stubGlobal('Notification', { permission: 'granted', maxActions: 2 });
    getSubscription.mockResolvedValue(subscription([1, 2, 3]));
    await render();
    const sent = () => {
      const last = vi.mocked(nexus.subscribePush).mock.lastCall?.[0];
      return [last?.include_question, last?.answer_from_notice];
    };
    expect(current.canAnswer).toBe(true);
    expect(sent()).toEqual([false, false]);
    await act(async () => current.setAnswer(true));
    expect(sent()).toEqual([true, true]);
    expect([current.showQuestion, current.answer]).toEqual([true, true]);
    await act(async () => current.setShowQuestion(false));
    expect(sent()).toEqual([false, false]);
    expect(current.answer).toBe(false);
  });

  it.each([
    ['a browser without notice buttons', undefined, {}],
    ['a viewer', 2, { role: 'viewer' }],
    ['a phone notified through Connect', 2, { connect_subscribed: true }],
  ])('does not offer answers to %s', async (_name, maxActions, info) => {
    vi.stubGlobal('Notification', { permission: 'granted', maxActions });
    vi.mocked(nexus.pushState).mockResolvedValue({
      enabled: true,
      public_key: KEY,
      subscriptions: 0,
      ...info,
    } as never);
    getSubscription.mockResolvedValue(subscription([1, 2, 3]));
    await render();
    expect(current.canAnswer).toBe(false);
  });
});
