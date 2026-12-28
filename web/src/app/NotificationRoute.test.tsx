// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { NotificationRoute } from './NotificationRoute';

const navigate = vi.fn();
vi.mock('react-router-dom', () => ({
  useNavigate: () => navigate,
}));

describe('NotificationRoute', () => {
  let host: HTMLDivElement;
  let root: Root;

  beforeEach(() => {
    navigate.mockReset();
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });

  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    delete (window as Window & { launchQueue?: unknown }).launchQueue;
  });

  it('navigates on same-origin PWA launchQueue targetURL and ignores cross-origin URLs', () => {
    let consumer: ((params: { targetURL?: string }) => void) | undefined;
    Object.defineProperty(window, 'launchQueue', {
      configurable: true,
      value: {
        setConsumer: (fn: (params: { targetURL?: string }) => void) => {
          consumer = fn;
        },
      },
    });

    act(() => root.render(<NotificationRoute />));
    expect(consumer).toBeDefined();

    act(() => {
      consumer?.({ targetURL: `${window.location.origin}/agents` });
    });
    expect(navigate).toHaveBeenCalledWith('/agents');

    navigate.mockReset();
    act(() => {
      consumer?.({ targetURL: 'https://evil.example.com/agents' });
    });
    expect(navigate).not.toHaveBeenCalled();
  });

  it('navigates on serviceWorker nexus:open-route messages', () => {
    const handlers: Array<(event: MessageEvent) => void> = [];
    Object.defineProperty(navigator, 'serviceWorker', {
      configurable: true,
      value: {
        addEventListener: (_type: string, fn: (event: MessageEvent) => void) => handlers.push(fn),
        removeEventListener: (_type: string, fn: (event: MessageEvent) => void) => {
          const idx = handlers.indexOf(fn);
          if (idx >= 0) handlers.splice(idx, 1);
        },
      },
    });

    act(() => root.render(<NotificationRoute />));
    act(() => {
      handlers.forEach((fn) =>
        fn(new MessageEvent('message', { data: { type: 'nexus:open-route', url: '/agents' } })),
      );
    });
    expect(navigate).toHaveBeenCalledWith('/agents');
  });
});
