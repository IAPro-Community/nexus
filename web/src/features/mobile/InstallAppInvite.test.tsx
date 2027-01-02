// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { InstallAppInvite } from './InstallAppInvite';
import { resetPwaInstallStoreForTest } from './usePwaInstall';

vi.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));

describe('InstallAppInvite', () => {
  let host: HTMLDivElement;
  let root: Root;
  const originalMatchMedia = window.matchMedia;
  const originalUA = window.navigator.userAgent;
  const originalPlatform = window.navigator.platform;
  const originalStandalone = (window.navigator as { standalone?: boolean }).standalone;

  const setStandalone = (matches: boolean, iosStandalone = false) => {
    window.matchMedia = vi.fn().mockImplementation((query: string) => ({
      matches: query === '(display-mode: standalone)' ? matches : false,
      media: query,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    }));
    Object.defineProperty(window.navigator, 'standalone', {
      configurable: true,
      value: iosStandalone,
    });
  };

  const setUserAgent = (ua: string, platform = 'Linux') => {
    Object.defineProperty(window.navigator, 'userAgent', { configurable: true, value: ua });
    Object.defineProperty(window.navigator, 'platform', { configurable: true, value: platform });
  };

  beforeEach(() => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    resetPwaInstallStoreForTest();
    localStorage.clear();
    setStandalone(false, false);
    setUserAgent('Mozilla/5.0 (Linux; Android 14) Chrome/130.0.0.0 Mobile Safari/537.36');
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });

  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    resetPwaInstallStoreForTest();
    window.matchMedia = originalMatchMedia;
    Object.defineProperty(window.navigator, 'userAgent', { configurable: true, value: originalUA });
    Object.defineProperty(window.navigator, 'platform', {
      configurable: true,
      value: originalPlatform,
    });
    Object.defineProperty(window.navigator, 'standalone', {
      configurable: true,
      value: originalStandalone,
    });
  });

  it('stays hidden when already running in standalone mode', () => {
    setStandalone(true, false);
    act(() => root.render(<InstallAppInvite />));
    expect(host.querySelector('aside')).toBeNull();

    resetPwaInstallStoreForTest();
    setStandalone(false, true);
    act(() => root.render(<InstallAppInvite key="ios" />));
    expect(host.querySelector('aside')).toBeNull();
  });

  it('shows install button on beforeinstallprompt, preserves across remount, and hides after acceptance or appinstalled', async () => {
    act(() => root.render(<InstallAppInvite />));
    expect(host.querySelector('aside')).toBeNull();

    const prompt = vi.fn().mockResolvedValue(undefined);
    const event = Object.assign(new Event('beforeinstallprompt', { cancelable: true }), {
      prompt,
      userChoice: Promise.resolve({ outcome: 'accepted' as const }),
    });
    act(() => {
      window.dispatchEvent(event);
    });
    expect(event.defaultPrevented).toBe(true);

    // Remounting (e.g. waiting flipping 0 <-> >0) must preserve the deferred prompt.
    act(() => root.render(<InstallAppInvite key="remounted" />));
    const invite = host.querySelector('aside');
    expect(invite?.getAttribute('data-install-mode')).toBe('prompt');

    const button = Array.from(host.querySelectorAll('button')).find((el) =>
      el.textContent?.includes('mobile.install.action'),
    );
    expect(button).toBeDefined();
    await act(async () => {
      button?.click();
      await Promise.resolve();
    });
    expect(prompt).toHaveBeenCalledOnce();
    expect(host.querySelector('aside')).toBeNull();

    resetPwaInstallStoreForTest();
    act(() => root.render(<InstallAppInvite key="second" />));
    const event2 = Object.assign(new Event('beforeinstallprompt', { cancelable: true }), {
      prompt: vi.fn().mockResolvedValue(undefined),
      userChoice: Promise.resolve({ outcome: 'dismissed' as const }),
    });
    act(() => {
      window.dispatchEvent(event2);
    });
    expect(host.querySelector('aside')).not.toBeNull();
    act(() => {
      window.dispatchEvent(new Event('appinstalled'));
    });
    expect(host.querySelector('aside')).toBeNull();
  });

  it('shows iOS Safari instructions outside standalone mode and persists dismissal', () => {
    setUserAgent(
      'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1',
      'iPhone',
    );
    act(() => root.render(<InstallAppInvite />));
    const invite = host.querySelector('aside');
    expect(invite?.getAttribute('data-install-mode')).toBe('ios');
    expect(invite?.textContent).toContain('mobile.install.iosHint');

    const dismiss = host.querySelector<HTMLButtonElement>(
      'button[aria-label="mobile.install.dismiss"]',
    );
    expect(dismiss).not.toBeNull();
    act(() => dismiss?.click());
    expect(host.querySelector('aside')).toBeNull();
    expect(localStorage.getItem('iapro:nexus:pwa-install-invite:v1')).toBe('true');
  });
});
