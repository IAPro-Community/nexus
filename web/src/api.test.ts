import { describe, it, expect, vi, beforeEach } from 'vitest';
import {
  api,
  clearDesktopAuth,
  getDesktopBaseUrl,
  getDesktopWebSocketBaseUrl,
  initSession,
  logoutSession,
  pairWithAccessCode,
  request,
  rotateSession,
  setCSRFToken,
  setDesktopAuth,
} from './api';
import { setPlatformBridge, type PlatformBridge, WebBridge } from './platform';

describe('api request layer', () => {
  beforeEach(() => {
    vi.unstubAllGlobals();
    vi.stubGlobal('fetch', vi.fn());
    setPlatformBridge(new WebBridge());
    setCSRFToken('');
    clearDesktopAuth();
  });

  it('keeps Wails HTTP same-origin while using the Core listener for WebSocket', async () => {
    setDesktopAuth('desktop-token', 'http://127.0.0.1:43123/');
    expect(getDesktopBaseUrl()).toBe('');
    expect(getDesktopWebSocketBaseUrl()).toBe('http://127.0.0.1:43123');

    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve([]),
    });
    vi.stubGlobal('fetch', fetchMock);

    await api.getWorkspaces();

    expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/workspaces');
    expect(new Headers(fetchMock.mock.calls[0][1]?.headers).get('Authorization')).toBe(
      'Bearer desktop-token',
    );
  });

  it('exposes the shared request transport and CSRF setter for domain clients', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ status: 'ok' }),
    });
    vi.stubGlobal('fetch', fetchMock);
    setCSRFToken('shared-csrf');

    await request('/api/v1/shared-contract', { method: 'POST', body: '{}' });

    const [, init] = fetchMock.mock.calls[0];
    expect(init.headers.get('X-CSRF-Token')).toBe('shared-csrf');
  });

  it('passes only a normalized URL-relative path to fetch', async () => {
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, json: () => Promise.resolve({}) });
    vi.stubGlobal('fetch', fetchMock);

    await request('/api/v1/shared-contract?scope=workspace');

    expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/shared-contract?scope=workspace');
    expect(fetchMock.mock.calls[0][0]).not.toMatch(/^https?:\/\//i);
  });

  it('rejects external and traversal paths before fetch', async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal('fetch', fetchMock);

    await expect(request('https://attacker.invalid/api/v1/workspaces')).rejects.toThrow(
      'same-origin /api/v1 path',
    );
    await expect(request('//attacker.invalid/api/v1/workspaces')).rejects.toThrow(
      'same-origin /api/v1 path',
    );
    await expect(request('/api/v1/runtimes/../../tunnel/start')).rejects.toThrow(
      'escapes its API route',
    );
    await expect(request('/api/v1/runtimes/%2e%2e/tunnel/start')).rejects.toThrow(
      'escapes its API route',
    );
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it('accepts a no-content mutation without parsing an empty JSON body', async () => {
    const json = vi.fn();
    const fetchMock = vi.fn().mockResolvedValue({ ok: true, status: 204, json });
    vi.stubGlobal('fetch', fetchMock);

    await expect(
      request<void>('/api/v1/shared-contract', { method: 'POST' }),
    ).resolves.toBeUndefined();
    expect(json).not.toHaveBeenCalled();
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('throws on non-ok responses', async () => {
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValueOnce({
          ok: false,
          status: 401,
          statusText: 'Unauthorized',
          json: () => Promise.resolve({ error: 'authentication required' }),
        })
        .mockResolvedValueOnce({
          ok: true,
          json: () => Promise.resolve({ authenticated: false }),
        }),
    );

    await expect(api.getWorkspaces()).rejects.toThrow('authentication required');
  });

  it('recovers a stale 401 after a concurrent cookie rotation without logging out', async () => {
    const expired = vi.fn();
    vi.stubGlobal('window', { dispatchEvent: expired });
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({
        ok: false,
        status: 401,
        statusText: 'Unauthorized',
        json: () => Promise.resolve({ error: 'authentication required' }),
      })
      .mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve({ authenticated: true, csrf_token: 'rotated-csrf' }),
      })
      .mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve([{ path: '/demo' }]),
      });
    vi.stubGlobal('fetch', fetchMock);

    await expect(api.getWorkspaces()).resolves.toEqual([{ path: '/demo' }]);
    expect(fetchMock).toHaveBeenCalledTimes(3);
    expect(fetchMock.mock.calls[1][0]).toBe('/api/v1/session');
    expect(expired).not.toHaveBeenCalled();
  });

  it('stops after a failed session probe and never loops on persistent 401', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({
        ok: false,
        status: 401,
        statusText: 'Unauthorized',
        json: () => Promise.resolve({ error: 'authentication required' }),
      })
      .mockResolvedValueOnce({ ok: false, status: 401 });
    vi.stubGlobal('fetch', fetchMock);

    await expect(api.getWorkspaces()).rejects.toMatchObject({ status: 401 });
    expect(fetchMock).toHaveBeenCalledTimes(2);
  });

  it('does not expire a session when a retried resource still returns 401 but session is active', async () => {
    const expired = vi.fn();
    vi.stubGlobal('window', { dispatchEvent: expired });
    const unauthorizedResource = {
      ok: false,
      status: 401,
      statusText: 'Unauthorized',
      json: () => Promise.resolve({ error: 'authentication required' }),
    };
    const active = {
      ok: true,
      json: () => Promise.resolve({ authenticated: true, csrf_token: 'active-csrf' }),
    };
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce(unauthorizedResource)
      .mockResolvedValueOnce(active)
      .mockResolvedValueOnce(unauthorizedResource)
      .mockResolvedValueOnce(active);
    vi.stubGlobal('fetch', fetchMock);

    await expect(api.getWorkspaces()).rejects.toMatchObject({ status: 401 });

    expect(fetchMock).toHaveBeenCalledTimes(4);
    expect(expired).not.toHaveBeenCalled();
  });

  it('does not declare logout when session rotation receives a temporary 503', async () => {
    const expired = vi.fn();
    vi.stubGlobal('window', { dispatchEvent: expired });
    const fetchMock = vi.fn().mockResolvedValueOnce({ ok: false, status: 503 });
    vi.stubGlobal('fetch', fetchMock);

    await expect(rotateSession()).rejects.toThrow('HTTP 503');
    expect(expired).not.toHaveBeenCalled();
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('restores a valid session when another tab rotated the cookie first', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({ ok: false, status: 401 })
      .mockResolvedValueOnce({
        ok: true,
        json: () =>
          Promise.resolve({
            authenticated: true,
            csrf_token: 'other-tab-csrf',
            expires_at: '2026-10-09T18:00:00Z',
          }),
      });
    vi.stubGlobal('fetch', fetchMock);

    await expect(rotateSession()).resolves.toMatchObject({
      authenticated: true,
      csrf_token: 'other-tab-csrf',
    });
    expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/session/rotate');
    expect(new Headers(fetchMock.mock.calls[0][1]?.headers).get('Content-Type')).toBe(
      'application/json',
    );
    expect(fetchMock.mock.calls[1][0]).toBe('/api/v1/session');
  });

  it('preserves stable API error codes for the shared request layer', async () => {
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: false,
        status: 404,
        statusText: 'Not Found',
        json: () => Promise.resolve({ error: 'project not found', code: 'PROJECT_NOT_FOUND' }),
      }),
    );

    await expect(api.getWorkspaces()).rejects.toMatchObject({
      status: 404,
      code: 'PROJECT_NOT_FOUND',
    });
  });

  it('sends JSON bodies on state-changing calls', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ status: 'stopping' }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await api.stopRuntime('rt-1');

    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('/api/v1/runtimes/rt-1/stop');
    expect(init.method).toBe('POST');
    expect(init.headers.get('Content-Type')).toBe('application/json');
  });

  it('keeps the runtime detail capability contract typed and nullable', async () => {
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve({
          session: { runtime_id: 'rt-1', workspace: '/tmp', state: 'RUNNING' },
          capabilities: null,
        }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await expect(api.getRuntime('rt-1')).resolves.toMatchObject({
      session: { runtime_id: 'rt-1' },
      capabilities: null,
    });
  });

  it('includes CSRF token header after session bootstrap', async () => {
    vi.stubGlobal('window', { location: { hash: '', hostname: 'localhost', protocol: 'http:' } });
    const sessionFetch = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ authenticated: true, csrf_token: 'tok-123' }),
    });
    vi.stubGlobal('fetch', sessionFetch);
    await initSession();

    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ status: 'ok' }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await api.stopRuntime('rt-2');

    const [, init] = fetchMock.mock.calls[0];
    expect(init.headers.get('X-CSRF-Token')).toBe('tok-123');
  });

  it('refreshes a stale CSRF token and retries a mutation exactly once', async () => {
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({
        ok: false,
        status: 403,
        statusText: 'Forbidden',
        json: () => Promise.resolve({ error: 'invalid CSRF token' }),
      })
      .mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve({ authenticated: true, csrf_token: 'fresh-token' }),
      })
      .mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve({ status: 'stopping' }),
      });
    vi.stubGlobal('fetch', fetchMock);

    await api.stopRuntime('rt-stale');

    expect(fetchMock).toHaveBeenCalledTimes(3);
    expect(fetchMock.mock.calls[1][0]).toBe('/api/v1/session');
    const retryInit = fetchMock.mock.calls[2]?.[1] as RequestInit | undefined;
    expect(new Headers(retryInit?.headers).get('X-CSRF-Token')).toBe('fresh-token');
  });

  it('exchanges the browser fragment bootstrap token and removes it from history', async () => {
    const replaceState = vi.fn();
    vi.stubGlobal('window', {
      location: {
        hash: '#nexus_bootstrap=bootstrap-token',
        pathname: '/',
        search: '',
        protocol: 'http:',
        hostname: '127.0.0.1',
      },
      history: { replaceState },
    });
    const fetchMock = vi.fn().mockResolvedValueOnce({
      ok: true,
      json: () => Promise.resolve({ authenticated: true, csrf_token: 'csrf-from-browser' }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await expect(initSession()).resolves.toMatchObject({
      authenticated: true,
      csrf_token: 'csrf-from-browser',
    });
    expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/auth/bootstrap');
    expect(fetchMock.mock.calls[0][1].body).toBe(JSON.stringify({ token: 'bootstrap-token' }));
    expect(replaceState).toHaveBeenCalledWith(null, '', '/');
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it.each([
    [true, 'remoteconnect:ready'],
    [false, 'remoteconnect:blocked'],
  ])('tells Connect whether the framed browser kept the session (%s)', async (kept, note) => {
    const postMessage = vi.fn();
    const stored = new Map<string, string>();
    vi.stubGlobal('window', {
      location: {
        hash: '#nexus_bootstrap=framed-token&embed=1',
        pathname: '/',
        search: '',
        protocol: 'https:',
        hostname: 'fixture.trycloudflare.com',
      },
      history: { replaceState: vi.fn() },
      parent: { postMessage },
      sessionStorage: {
        getItem: (key: string) => stored.get(key) ?? null,
        setItem: (key: string, value: string) => void stored.set(key, value),
      },
    });
    const reply = (authenticated: boolean) => ({
      ok: true,
      json: () => Promise.resolve({ authenticated }),
    });
    const fetchMock = vi.fn().mockResolvedValueOnce(reply(true)).mockResolvedValueOnce(reply(kept));
    vi.stubGlobal('fetch', fetchMock);

    await expect(initSession()).resolves.toMatchObject({ authenticated: kept });
    expect(fetchMock.mock.calls[0][1].body).toBe(
      JSON.stringify({ token: 'framed-token', embedded: true }),
    );
    expect(postMessage).toHaveBeenCalledWith({ type: note }, 'https://connect.nexus.iapro.club');
  });

  it('asks the Connect frame to close on sign out instead of signing in again', async () => {
    const postMessage = vi.fn();
    vi.stubGlobal('window', {
      parent: { postMessage },
      sessionStorage: { getItem: () => '1' },
      localStorage: { length: 0, key: () => null, getItem: () => null, removeItem: vi.fn() },
      dispatchEvent: vi.fn(),
    });
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({ ok: true, status: 204, json: () => Promise.resolve({}) }),
    );

    await logoutSession();

    expect(postMessage.mock.calls.map(([message]) => message)).toEqual([
      { type: 'remoteconnect:leave' },
    ]);
  });

  it('never blocks Wails bootstrap when the embedded window has no hostname', async () => {
    const bridge: PlatformBridge = {
      kind: 'desktop',
      getCapabilities: () => ({
        native: true,
        filePicker: true,
        folderPicker: true,
        notifications: false,
        tray: false,
        nativeMenus: false,
        deepLinks: false,
        autoStart: false,
        windowManagement: true,
      }),
      getBootstrapInfo: async () => ({
        serverUrl: 'http://127.0.0.1:43123',
        sessionToken: 'desktop-session',
        csrfToken: 'desktop-csrf',
      }),
      selectDirectory: async () => null,
      selectFile: async () => null,
      showNotification: async () => undefined,
      openExternal: async () => undefined,
      getSystemTheme: async () => 'unknown',
    };
    setPlatformBridge(bridge);
    vi.stubGlobal('window', { go: {}, location: { protocol: 'wails:' } });
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ authenticated: true, csrf_token: 'desktop-csrf' }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await expect(initSession()).resolves.toMatchObject({ authenticated: true });
    expect(fetchMock).toHaveBeenCalledWith('/api/v1/session', {
      headers: { Accept: 'application/json', Authorization: 'Bearer desktop-session' },
    });
  });

  describe('desktop session the service no longer accepts', () => {
    const stubDesktop = (renewed: string | null) => {
      const dispatchEvent = vi.fn();
      const renewBootstrapInfo = vi.fn(async () =>
        renewed
          ? { serverUrl: 'http://127.0.0.1:13000', sessionToken: renewed, csrfToken: 'new-csrf' }
          : null,
      );
      setPlatformBridge({
        ...new WebBridge(),
        kind: 'desktop',
        getBootstrapInfo: async () => ({
          serverUrl: 'http://127.0.0.1:13000',
          sessionToken: 'old-session',
          csrfToken: 'old-csrf',
        }),
        renewBootstrapInfo,
      } as unknown as PlatformBridge);
      vi.stubGlobal('window', {
        go: {},
        location: { protocol: 'wails:' },
        localStorage: { length: 0, key: () => null, getItem: () => null, removeItem: vi.fn() },
        dispatchEvent,
      });
      const fetchMock = vi.fn(async (path: string, init?: RequestInit) => {
        const accepted =
          new Headers(init?.headers).get('Authorization') === 'Bearer renewed-session';
        if (path === '/api/v1/session') {
          return Response.json({ authenticated: accepted, csrf_token: accepted ? 'new-csrf' : '' });
        }
        return accepted
          ? Response.json([{ id: 'w1' }])
          : Response.json({ error: 'unauthorized' }, { status: 401 });
      });
      vi.stubGlobal('fetch', fetchMock);
      return { dispatchEvent, renewBootstrapInfo };
    };

    it('signs in again when the window opens', async () => {
      const { dispatchEvent } = stubDesktop('renewed-session');
      await expect(initSession()).resolves.toMatchObject({ authenticated: true });
      await expect(api.getWorkspaces()).resolves.toEqual([{ id: 'w1' }]);
      expect(dispatchEvent).not.toHaveBeenCalled();
    });

    it('signs in once for simultaneous requests and repeats them', async () => {
      const { dispatchEvent, renewBootstrapInfo } = stubDesktop('renewed-session');
      setDesktopAuth('old-session', 'http://127.0.0.1:13000');
      await expect(Promise.all([api.getWorkspaces(), api.getWorkspaces()])).resolves.toEqual([
        [{ id: 'w1' }],
        [{ id: 'w1' }],
      ]);
      expect(renewBootstrapInfo).toHaveBeenCalledTimes(1);
      expect(dispatchEvent).not.toHaveBeenCalled();
    });

    it('reports the expired session only when signing in again fails', async () => {
      const { dispatchEvent } = stubDesktop(null);
      await expect(initSession()).resolves.toEqual({ authenticated: false });
      expect(dispatchEvent).toHaveBeenCalled();
    });
  });

  it('allows HTTPS tunnel bootstrap before checking an existing browser cookie', async () => {
    const replaceState = vi.fn();
    vi.stubGlobal('window', {
      location: {
        hash: '#nexus_bootstrap=remote-invite',
        pathname: '/',
        search: '',
        protocol: 'https:',
        hostname: 'example.trycloudflare.com',
      },
      history: { replaceState },
    });
    const fetchMock = vi.fn().mockResolvedValueOnce({
      ok: true,
      json: () =>
        Promise.resolve({
          authenticated: true,
          csrf_token: 'remote-csrf',
          expires_at: '2026-10-09T00:00:00Z',
        }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await expect(initSession()).resolves.toMatchObject({
      authenticated: true,
      csrf_token: 'remote-csrf',
    });
    expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/auth/bootstrap');
    expect(replaceState).toHaveBeenCalledTimes(1);
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('accepts the ephemeral Manager session on plaintext LAN without sending bootstrap credentials', async () => {
    const replaceState = vi.fn();
    vi.stubGlobal('window', {
      location: {
        hash: '#nexus_bootstrap=secret',
        pathname: '/',
        search: '',
        protocol: 'http:',
        hostname: '192.168.0.33',
      },
      history: { replaceState },
    });
    const fetchMock = vi.fn().mockResolvedValueOnce({
      ok: true,
      json: () =>
        Promise.resolve({ authenticated: true, role: 'manager', csrf_token: 'manager-csrf' }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await expect(initSession()).resolves.toMatchObject({
      authenticated: true,
      role: 'manager',
      csrf_token: 'manager-csrf',
    });
    expect(replaceState).toHaveBeenCalledTimes(1);
    expect(fetchMock).toHaveBeenCalledTimes(1);
    expect(fetchMock.mock.calls[0][0]).toBe('/api/v1/session');
    expect(fetchMock.mock.calls[0][1]).toEqual({ headers: { Accept: 'application/json' } });
  });

  it.each([403, 429])(
    'preserves local drafts when the plaintext LAN session probe returns HTTP %s',
    async (status) => {
      const dispatchEvent = vi.fn();
      vi.stubGlobal('window', {
        localStorage: {
          length: 0,
          key: () => null,
          getItem: () => null,
          removeItem: vi.fn(),
          setItem: vi.fn(),
        },
        dispatchEvent,
        location: {
          hash: '',
          pathname: '/',
          search: '',
          protocol: 'http:',
          hostname: '192.168.0.33',
        },
        history: { replaceState: vi.fn() },
      });
      vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false, status }));

      await expect(initSession()).resolves.toEqual({ authenticated: false, unreachable: true });
      expect(dispatchEvent).not.toHaveBeenCalled();
    },
  );

  it('still refuses ordinary sessions over plaintext LAN', async () => {
    vi.stubGlobal('window', {
      location: {
        hash: '',
        pathname: '/manager',
        search: '',
        protocol: 'http:',
        hostname: '192.168.0.33',
      },
      history: { replaceState: vi.fn() },
    });
    const fetchMock = vi.fn().mockResolvedValueOnce({
      ok: true,
      json: () =>
        Promise.resolve({ authenticated: true, role: 'controller', csrf_token: 'private-csrf' }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await expect(initSession()).resolves.toMatchObject({ authenticated: false });
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('keeps desktop bootstrap API calls same-origin inside the Wails webview', async () => {
    const desktopBridge: PlatformBridge = {
      kind: 'desktop',
      getCapabilities: () => ({
        native: true,
        filePicker: true,
        folderPicker: true,
        notifications: false,
        tray: false,
        nativeMenus: false,
        deepLinks: false,
        autoStart: false,
        windowManagement: true,
      }),
      getBootstrapInfo: async () => ({
        serverUrl: 'http://127.0.0.1:43123',
        sessionToken: 'desktop-session',
        csrfToken: 'desktop-csrf',
      }),
      selectDirectory: async () => null,
      selectFile: async () => null,
      showNotification: async () => undefined,
      openExternal: async () => undefined,
      getSystemTheme: async () => 'unknown',
    };
    setPlatformBridge(desktopBridge);
    vi.stubGlobal('window', { go: {}, location: { protocol: 'wails:' } });
    const fetchMock = vi.fn().mockResolvedValue({
      ok: true,
      json: () => Promise.resolve({ authenticated: true, csrf_token: 'desktop-csrf' }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await expect(initSession()).resolves.toMatchObject({ authenticated: true });
    expect(fetchMock).toHaveBeenCalledWith('/api/v1/session', {
      headers: { Accept: 'application/json', Authorization: 'Bearer desktop-session' },
    });
  });
});

describe('an unreachable computer is not an expired session', () => {
  const unauthorized = {
    ok: false,
    status: 401,
    statusText: 'Unauthorized',
    json: () => Promise.resolve({ error: 'authentication required' }),
  };

  beforeEach(() => {
    vi.unstubAllGlobals();
    setPlatformBridge(new WebBridge());
    setCSRFToken('');
    clearDesktopAuth();
  });

  it('reports a failed request as unreachable', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new TypeError('Failed to fetch')));
    await expect(initSession()).resolves.toEqual({ authenticated: false, unreachable: true });
  });

  it('reports a tunnel or server error as unreachable', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false, status: 530 }));
    await expect(initSession()).resolves.toEqual({ authenticated: false, unreachable: true });
  });

  it('retains a pairing token after rate limiting so the next attempt can reuse it', async () => {
    const location = {
      hash: '#nexus_bootstrap=retry-token',
      pathname: '/',
      search: '',
      protocol: 'https:',
      hostname: 'nexus.example.invalid',
    };
    const replaceState = vi.fn(() => {
      location.hash = '';
    });
    vi.stubGlobal('window', {
      location,
      history: { replaceState },
    });
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({ ok: false, status: 429 })
      .mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve({ authenticated: true, csrf_token: 'paired-after-retry' }),
      });
    vi.stubGlobal('fetch', fetchMock);

    await expect(initSession()).resolves.toEqual({ authenticated: false, unreachable: true });
    await expect(initSession()).resolves.toMatchObject({
      authenticated: true,
      csrf_token: 'paired-after-retry',
    });
    expect(fetchMock).toHaveBeenCalledTimes(2);
    expect(JSON.parse(fetchMock.mock.calls[1][1]?.body as string)).toEqual({
      token: 'retry-token',
    });
  });

  it('retains a pairing token after a bootstrap 403 instead of treating an unauthenticated session as expiry', async () => {
    const location = {
      hash: '#nexus_bootstrap=retry-after-gateway-403',
      pathname: '/',
      search: '',
      protocol: 'https:',
      hostname: 'nexus.example.invalid',
    };
    vi.stubGlobal('window', {
      location,
      history: { replaceState: vi.fn() },
      dispatchEvent: vi.fn(),
    });
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({ ok: false, status: 403 })
      .mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve({ authenticated: false }),
      })
      .mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve({ authenticated: true, csrf_token: 'paired-after-403' }),
      });
    vi.stubGlobal('fetch', fetchMock);

    await expect(initSession()).resolves.toEqual({ authenticated: false, unreachable: true });
    await expect(initSession()).resolves.toMatchObject({
      authenticated: true,
      csrf_token: 'paired-after-403',
    });
    expect(fetchMock).toHaveBeenCalledTimes(3);
    expect(fetchMock.mock.calls[1][0]).toBe('/api/v1/session');
    expect(JSON.parse(fetchMock.mock.calls[2][1]?.body as string)).toEqual({
      token: 'retry-after-gateway-403',
    });
  });

  it('shows an invalid-origin pairing link as a configuration problem, not an offline computer', async () => {
    vi.stubGlobal('window', {
      location: {
        hash: '#nexus_bootstrap=origin-bound-invite',
        pathname: '/',
        search: '',
        protocol: 'https:',
        hostname: 'wrong-host.example.invalid',
      },
      history: { replaceState: vi.fn() },
    });
    const fetchMock = vi.fn().mockResolvedValue({
      ok: false,
      status: 403,
      clone: () => ({ json: () => Promise.resolve({ error: 'invalid origin' }) }),
    });
    vi.stubGlobal('fetch', fetchMock);

    await expect(initSession()).resolves.toEqual({
      authenticated: false,
      problem: 'invalid_origin',
    });
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it.each([403, 429])(
    'preserves private drafts when startup receives a temporary HTTP %s',
    async (status) => {
      const values = new Map([
        ['iapro:nexus:mobile-draft:v1:agent-a', 'private prompt'],
        ['iapro:nexus:diff-ask:v1:["p","agent","file.ts"]', 'private review comment'],
      ]);
      const storage = {
        get length() {
          return values.size;
        },
        key: (index: number) => [...values.keys()][index] ?? null,
        getItem: (key: string) => values.get(key) ?? null,
        removeItem: (key: string) => values.delete(key),
        setItem: (key: string, value: string) => values.set(key, value),
      };
      vi.stubGlobal('window', {
        localStorage: storage,
        dispatchEvent: vi.fn(),
        location: {
          hash: '',
          pathname: '/',
          search: '',
          protocol: 'https:',
          hostname: 'nexus.example.invalid',
        },
        history: { replaceState: vi.fn() },
      });
      vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false, status }));

      await expect(initSession()).resolves.toEqual({ authenticated: false, unreachable: true });

      expect(storage.getItem('iapro:nexus:mobile-draft:v1:agent-a')).toBe('private prompt');
      expect(storage.getItem('iapro:nexus:diff-ask:v1:["p","agent","file.ts"]')).toBe(
        'private review comment',
      );
    },
  );

  it('clears private drafts when startup confirms the session is no longer authenticated', async () => {
    const values = new Map([
      ['iapro:nexus:mobile-draft:v1:agent-a', 'private prompt'],
      ['iapro:nexus:diff-ask:v1:["p","agent","file.ts"]', 'private review comment'],
    ]);
    const storage = {
      get length() {
        return values.size;
      },
      key: (index: number) => [...values.keys()][index] ?? null,
      getItem: (key: string) => values.get(key) ?? null,
      removeItem: (key: string) => values.delete(key),
      setItem: (key: string, value: string) => values.set(key, value),
    };
    vi.stubGlobal('window', {
      localStorage: storage,
      dispatchEvent: vi.fn(),
      location: {
        hash: '',
        pathname: '/',
        search: '',
        protocol: 'https:',
        hostname: 'localhost',
      },
      history: { replaceState: vi.fn() },
    });
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValueOnce({
          ok: true,
          json: () => Promise.resolve({ authenticated: false }),
        })
        .mockResolvedValueOnce({
          ok: true,
          json: () => Promise.resolve({ authenticated: false }),
        }),
    );

    await expect(initSession()).resolves.toMatchObject({ authenticated: false });

    expect(storage.getItem('iapro:nexus:mobile-draft:v1:agent-a')).toBeNull();
    expect(storage.getItem('iapro:nexus:diff-ask:v1:["p","agent","file.ts"]')).toBeNull();
  });

  it.each([
    ['the connection drops', () => Promise.reject(new TypeError('Failed to fetch'))],
    ['the tunnel fails', () => Promise.resolve({ ok: false, status: 502 })],
  ])('keeps a pairing link for the next attempt when %s', async (_, failure) => {
    const location = {
      hash: '#nexus_bootstrap=one-time-invite',
      pathname: '/',
      search: '',
      protocol: 'https:',
      hostname: 'example.trycloudflare.com',
    };
    vi.stubGlobal('window', {
      location,
      history: { replaceState: () => (location.hash = '') },
    });
    const fetchMock = vi
      .fn()
      .mockImplementationOnce(failure)
      .mockResolvedValueOnce({
        ok: true,
        status: 200,
        json: () => Promise.resolve({ authenticated: true, csrf_token: 'paired' }),
      })
      .mockResolvedValue({ ok: false, status: 401 });
    vi.stubGlobal('fetch', fetchMock);

    await expect(initSession()).resolves.toMatchObject({ unreachable: true });
    expect(location.hash).toBe('');
    await expect(initSession()).resolves.toMatchObject({ authenticated: true });
    expect(fetchMock.mock.calls[1][0]).toBe('/api/v1/auth/bootstrap');
    expect(fetchMock.mock.calls[1][1].body).toBe(JSON.stringify({ token: 'one-time-invite' }));
    // Answered once, it is spent.
    await initSession();
    expect(fetchMock.mock.calls[2][0]).toBe('/api/v1/session');
  });

  it('keeps a pairing link after a gateway 403 until the session can be checked', async () => {
    const location = {
      hash: '#nexus_bootstrap=temporary-gateway-denial',
      pathname: '/',
      search: '',
      protocol: 'https:',
      hostname: 'example.trycloudflare.com',
    };
    vi.stubGlobal('window', {
      location,
      history: { replaceState: () => (location.hash = '') },
    });
    const fetchMock = vi
      .fn()
      .mockResolvedValueOnce({ ok: false, status: 403 })
      .mockResolvedValueOnce({ ok: false, status: 403 })
      .mockResolvedValueOnce({
        ok: true,
        status: 200,
        json: () => Promise.resolve({ authenticated: true, csrf_token: 'paired-after-403' }),
      });
    vi.stubGlobal('fetch', fetchMock);

    await expect(initSession()).resolves.toMatchObject({ unreachable: true });
    await expect(initSession()).resolves.toMatchObject({ authenticated: true });
    expect(fetchMock.mock.calls[0][1].body).toBe(
      JSON.stringify({ token: 'temporary-gateway-denial' }),
    );
    expect(fetchMock.mock.calls[2][1].body).toBe(
      JSON.stringify({ token: 'temporary-gateway-denial' }),
    );
  });

  it.each([
    ['the connection drops', () => Promise.reject(new TypeError('Failed to fetch'))],
    ['the tunnel fails', () => Promise.resolve({ ok: false, status: 502 })],
  ])('keeps the session when %s while confirming a 401', async (_, probe) => {
    const expired = vi.fn();
    vi.stubGlobal('window', { dispatchEvent: expired });
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValueOnce(unauthorized).mockImplementationOnce(probe),
    );

    await expect(api.getWorkspaces()).rejects.toThrow();
    expect(expired).not.toHaveBeenCalled();
  });

  it.each([403, 429])(
    'preserves private drafts when a 401 session probe receives HTTP %s',
    async (status) => {
      const expired = vi.fn();
      const values = new Map([
        ['iapro:nexus:mobile-draft:v1:agent-a', 'private prompt'],
        ['iapro:nexus:diff-ask:v1:["p","agent","file.ts"]', 'private review comment'],
      ]);
      const storage = {
        get length() {
          return values.size;
        },
        key: (index: number) => [...values.keys()][index] ?? null,
        getItem: (key: string) => values.get(key) ?? null,
        removeItem: (key: string) => values.delete(key),
        setItem: (key: string, value: string) => values.set(key, value),
      };
      vi.stubGlobal('window', {
        localStorage: storage,
        dispatchEvent: expired,
        location: {
          hash: '',
          pathname: '/',
          search: '',
          protocol: 'https:',
          hostname: 'nexus.example.invalid',
        },
      });
      vi.stubGlobal(
        'fetch',
        vi.fn().mockResolvedValueOnce(unauthorized).mockResolvedValueOnce({ ok: false, status }),
      );

      await expect(api.getWorkspaces()).rejects.toThrow();

      expect(expired).not.toHaveBeenCalled();
      expect(storage.getItem('iapro:nexus:mobile-draft:v1:agent-a')).toBe('private prompt');
      expect(storage.getItem('iapro:nexus:diff-ask:v1:["p","agent","file.ts"]')).toBe(
        'private review comment',
      );
    },
  );
});

describe('pairWithAccessCode', () => {
  beforeEach(() => {
    vi.unstubAllGlobals();
    vi.stubGlobal('fetch', vi.fn());
    setPlatformBridge(new WebBridge());
    setCSRFToken('');
    clearDesktopAuth();
  });

  it('exchanges a valid code, stores the CSRF token and returns the session', async () => {
    const fetchMock = vi.fn().mockResolvedValueOnce({
      ok: true,
      json: () =>
        Promise.resolve({ authenticated: true, csrf_token: 'pair-csrf', expires_at: 'tomorrow' }),
    });
    vi.stubGlobal('fetch', fetchMock);

    const session = await pairWithAccessCode(' ab12cd34 ');
    expect(session).toMatchObject({
      status: 'paired',
      session: { authenticated: true, csrf_token: 'pair-csrf' },
    });
    expect(fetchMock).toHaveBeenCalledWith('/api/v1/auth/pair', {
      method: 'POST',
      headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
      body: JSON.stringify({ code: 'ab12cd34' }),
    });
  });

  it('returns null for invalid, expired or revoked codes without tripping session expiry', async () => {
    const expiredListener = vi.fn();
    vi.stubGlobal('window', { dispatchEvent: expiredListener });
    const fetchMock = vi.fn().mockResolvedValue({ ok: false, status: 401 });
    vi.stubGlobal('fetch', fetchMock);

    await expect(pairWithAccessCode('ZZZZ9999')).resolves.toEqual({ status: 'invalid' });
    expect(expiredListener).not.toHaveBeenCalled();
    await expect(pairWithAccessCode('   ')).resolves.toEqual({ status: 'invalid' });
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('reports a network or server failure separately from an invalid code', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('offline')));
    await expect(pairWithAccessCode('AB12CD34')).resolves.toEqual({ status: 'unavailable' });
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false, status: 503 }));
    await expect(pairWithAccessCode('AB12CD34')).resolves.toEqual({ status: 'unavailable' });
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false, status: 401 }));
    await expect(pairWithAccessCode('AB12CD34')).resolves.toEqual({ status: 'invalid' });
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false, status: 403 }));
    await expect(pairWithAccessCode('AB12CD34')).resolves.toEqual({ status: 'unavailable' });
    vi.stubGlobal(
      'fetch',
      vi.fn().mockResolvedValue({
        ok: false,
        status: 403,
        json: vi.fn().mockResolvedValue({ error: 'invalid origin' }),
      }),
    );
    await expect(pairWithAccessCode('AB12CD34')).resolves.toEqual({ status: 'misconfigured' });
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: false, status: 426 }));
    await expect(pairWithAccessCode('AB12CD34')).resolves.toEqual({ status: 'misconfigured' });
  });
});

describe('explicit session logout', () => {
  beforeEach(() => {
    vi.unstubAllGlobals();
  });

  it('clears saved terminal prompts without clearing unrelated browser settings', async () => {
    const values = new Map([
      ['iapro:nexus:mobile-draft:v1:agent-a', 'private prompt'],
      ['iapro:nexus:diff-ask:v1:["p","agent","file.ts"]', 'private review comment'],
      ['iapro:nexus:language:v1', 'pt-BR'],
    ]);
    const storage = {
      get length() {
        return values.size;
      },
      key: (index: number) => [...values.keys()][index] ?? null,
      getItem: (key: string) => values.get(key) ?? null,
      removeItem: (key: string) => values.delete(key),
    };
    vi.stubGlobal('window', { localStorage: storage, dispatchEvent: vi.fn() });
    vi.stubGlobal(
      'CustomEvent',
      class {
        constructor(readonly type: string) {}
      },
    );
    setCSRFToken('csrf');
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue({ ok: true, status: 204 }));

    await expect(logoutSession()).resolves.toBe(true);

    expect(storage.getItem('iapro:nexus:mobile-draft:v1:agent-a')).toBeNull();
    expect(storage.getItem('iapro:nexus:diff-ask:v1:["p","agent","file.ts"]')).toBeNull();
    expect(storage.getItem('iapro:nexus:language:v1')).toBe('pt-BR');
  });

  it('clears private drafts when an API request confirms the session has expired', async () => {
    const values = new Map([
      ['iapro:nexus:mobile-draft:v1:agent-a', 'private prompt'],
      ['iapro:nexus:diff-ask:v1:["p","agent","file.ts"]', 'private review comment'],
      ['iapro:nexus:language:v1', 'pt-BR'],
    ]);
    const storage = {
      get length() {
        return values.size;
      },
      key: (index: number) => [...values.keys()][index] ?? null,
      getItem: (key: string) => values.get(key) ?? null,
      removeItem: (key: string) => values.delete(key),
      setItem: (key: string, value: string) => values.set(key, value),
    };
    vi.stubGlobal('window', { localStorage: storage, dispatchEvent: vi.fn() });
    vi.stubGlobal(
      'fetch',
      vi
        .fn()
        .mockResolvedValueOnce({
          ok: false,
          status: 401,
          statusText: 'Unauthorized',
          json: () => Promise.resolve({ error: 'authentication required' }),
        })
        .mockResolvedValueOnce({
          ok: true,
          json: () => Promise.resolve({ authenticated: false }),
        }),
    );

    await expect(api.getWorkspaces()).rejects.toMatchObject({ status: 401 });

    expect(storage.getItem('iapro:nexus:mobile-draft:v1:agent-a')).toBeNull();
    expect(storage.getItem('iapro:nexus:diff-ask:v1:["p","agent","file.ts"]')).toBeNull();
    expect(storage.getItem('iapro:nexus:language:v1')).toBe('pt-BR');
  });
});
