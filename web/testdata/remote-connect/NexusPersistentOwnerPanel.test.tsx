// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { renderToStaticMarkup } from 'react-dom/server';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { clearDesktopAuth, setCSRFToken, setDesktopAuth } from '../../api';
import { RemoteAccessTab } from './RemoteAccessTab';
import { NexusPersistentOwnerPanel } from './NexusPersistentOwnerPanel';

vi.mock('react-i18next', () => ({
  useTranslation: () => ({ t: (key: string) => key }),
}));

describe('Nexus remote owner SDK package consumer', () => {
  afterEach(() => {
    vi.unstubAllGlobals();
    clearDesktopAuth();
    setCSRFToken('');
  });

  it('reuses Settings without displaying the legacy invitation explanation', () => {
    const html = renderToStaticMarkup(
      <RemoteAccessTab persistentOwnerPanel={<NexusPersistentOwnerPanel />} />,
    );
    expect(html).toContain('settings.remote.persistent.title');
    expect(html).not.toContain('settings.remote.intro');
    expect(html).not.toContain('settings.remote.facts');
  });

  it('uses the existing Nexus authenticated transport and explicit offer action', async () => {
    vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
    setDesktopAuth('fixture-session');
    setCSRFToken('fixture-csrf');
    const expiresAt = Math.floor(Date.now() / 1000) + 120;
    const fetchMock = vi.fn(async (path: string, _init: RequestInit) => {
      if (path.endsWith('/state')) {
        return Response.json({ pairable: true, devices: [], pending: [] });
      }
      if (path.endsWith('/offer')) {
        return Response.json({
          id: 'a'.repeat(43),
          expires_at: expiresAt,
          launcher_url: 'https://connect.nexus.iapro.club/#rc1=fixture',
        });
      }
      throw new Error('unexpected request');
    });
    vi.stubGlobal('fetch', fetchMock);
    const host = document.createElement('div');
    document.body.append(host);
    const root = createRoot(host);
    try {
      await act(async () => root.render(<NexusPersistentOwnerPanel />));
      expect(fetchMock).toHaveBeenCalledTimes(1);
      const button = [...host.querySelectorAll('button')].find(
        (b) => b.textContent === 'settings.remote.connect',
      );
      expect(button).toBeDefined();
      await act(async () => button?.click());
      const offer = fetchMock.mock.calls.find(([path]) => path.endsWith('/offer'));
      expect(offer).toBeDefined();
      const init = offer?.[1];
      expect(new Headers(init?.headers).get('Authorization')).toBe('Bearer fixture-session');
      expect(new Headers(init?.headers).get('X-CSRF-Token')).toBe('fixture-csrf');
      expect(init?.body).toBe('{"scope":"viewer"}');
      expect(host.querySelector('svg[role="img"]')).not.toBeNull();
      expect(host.innerHTML).not.toContain('#rc1=fixture');
    } finally {
      await act(async () => root.unmount());
      host.remove();
    }
  });
});
