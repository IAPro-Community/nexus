// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { CONNECT_ORIGIN } from '../shared/nexusConnect';
import { NexusUnreachable } from './NexusUnreachable';

declare global {
  var IS_REACT_ACT_ENVIRONMENT: boolean;
}
globalThis.IS_REACT_ACT_ENVIRONMENT = true;

vi.mock('react-i18next', () => ({
  useTranslation: () => ({
    t: (key: string, opts?: Record<string, unknown>) =>
      opts?.count !== undefined ? `${key}:${String(opts.count)}` : key,
  }),
}));

vi.mock('../design-system', () => ({
  ThemeProvider: ({ children }: { children: React.ReactNode }) => <>{children}</>,
}));

function setHostname(hostname: string) {
  Object.defineProperty(window, 'location', {
    configurable: true,
    value: { ...window.location, hostname },
  });
}

describe('NexusUnreachable', () => {
  let container: HTMLDivElement;

  beforeEach(() => {
    container = document.createElement('div');
    document.body.appendChild(container);
  });

  afterEach(() => {
    container.remove();
  });

  it('keeps loopback recovery focused on retrying locally without Connect CTA', () => {
    setHostname('127.0.0.1');
    const onRetry = vi.fn();
    const root = createRoot(container);
    act(() => {
      root.render(<NexusUnreachable onRetry={onRetry} />);
    });

    expect(container.querySelector(`a[href="${CONNECT_ORIGIN}"]`)).toBeNull();
    const retryBtn = container.querySelector('button');
    expect(retryBtn?.getAttribute('data-tone')).toBe('brand');

    act(() => {
      retryBtn?.dispatchEvent(new MouseEvent('click', { bubbles: true }));
    });
    expect(onRetry).toHaveBeenCalledTimes(1);
    act(() => root.unmount());
  });

  it('escalates stale quick tunnel URLs to Connect primary CTA after failed retries', () => {
    setHostname('dead-host.trycloudflare.com');
    const onRetry = vi.fn();
    const root = createRoot(container);
    act(() => {
      root.render(<NexusUnreachable onRetry={onRetry} />);
    });

    // Initially offers Connect as secondary action.
    const initialLink = container.querySelector(`a[href="${CONNECT_ORIGIN}"]`);
    expect(initialLink).not.toBeNull();
    expect(initialLink?.getAttribute('data-tone')).toBeNull();

    // After 2 retries, escalates Connect to primary CTA and shows rotation notice.
    const retryBtn = () => container.querySelector('button');
    act(() => {
      retryBtn()?.dispatchEvent(new MouseEvent('click', { bubbles: true }));
      retryBtn()?.dispatchEvent(new MouseEvent('click', { bubbles: true }));
    });

    expect(container.querySelector('[role="note"]')).not.toBeNull();
    const escalatedLink = container.querySelector(`a[href="${CONNECT_ORIGIN}"]`);
    expect(escalatedLink?.getAttribute('data-tone')).toBe('brand');
    expect(onRetry).toHaveBeenCalledTimes(2);
    act(() => root.unmount());
  });
});
