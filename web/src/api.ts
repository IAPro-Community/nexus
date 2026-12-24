import { landingRoute } from './shared/landingRoute';
import {
  Workspace,
  RuntimeSession,
  ProviderInfo,
  ProfileInfo,
  EventRecord,
  EffectiveCapabilities,
} from './types';
import { shouldAttachWebSocketQueryToken } from './lib/networkHost';
import { isDesktopApp, getPlatformBridge } from './platform';

let csrfToken = '';
let csrfRefreshInFlight: Promise<boolean> | null = null;
let sessionProbeInFlight: Promise<BrowserSession | null> | null = null;
let sessionRotationInFlight: Promise<BrowserSession> | null = null;
let desktopAuthToken = '';
// Ordinary Wails HTTP requests stay relative to the document origin. Only
// WebSocket upgrades need the real loopback Core listener.
let desktopWebSocketBaseUrl = '';

export type BrowserSession = {
  authenticated: boolean;
  csrf_token?: string;
  expires_at?: string;
  idle_timeout?: number;
  role?: 'controller' | 'viewer' | 'manager';
};

export type APIErrorPayload = {
  error?: string;
  code?: string;
  [key: string]: unknown;
};

export class NexusRequestError<TPayload extends APIErrorPayload = APIErrorPayload> extends Error {
  readonly status: number;
  readonly code: string | undefined;
  readonly payload: TPayload;

  constructor(status: number, payload: TPayload, message: string) {
    super(message);
    this.name = 'NexusRequestError';
    this.status = status;
    this.code = payload.code;
    this.payload = payload;
  }
}

export function setDesktopAuth(token: string, baseUrl = '') {
  desktopAuthToken = token;
  desktopWebSocketBaseUrl = baseUrl.replace(/\/+$/, '');
}

export function clearDesktopAuth() {
  desktopAuthToken = '';
  desktopWebSocketBaseUrl = '';
}

export function setCSRFToken(token: string) {
  csrfToken = token;
}

export function getCSRFToken(): string {
  return csrfToken;
}

export function getDesktopAuthToken(): string {
  return desktopAuthToken;
}

// Compatibility accessor for HTTP callers. Wails HTTP must remain relative.
export function getDesktopBaseUrl(): string {
  return '';
}

export function getDesktopWebSocketBaseUrl(): string {
  return desktopWebSocketBaseUrl;
}

export function getWebSocketEndpoint(path: string): string {
  const token = getDesktopAuthToken();
  const baseUrl = getDesktopWebSocketBaseUrl();
  let proto =
    typeof window !== 'undefined' && window.location.protocol === 'https:' ? 'wss:' : 'ws:';
  let host = typeof window !== 'undefined' ? window.location.host : 'localhost';

  if (baseUrl) {
    try {
      const parsed = new URL(baseUrl);
      proto = parsed.protocol === 'https:' ? 'wss:' : 'ws:';
      host = parsed.host;
    } catch {
      // ignore
    }
  }

  const cleanPath = path.startsWith('/') ? path : `/${path}`;
  const url = `${proto}//${host}${cleanPath}`;
  if (!token) return url;

  // Loopback only: private --remote and Quick Tunnel use HttpOnly cookie so the
  // session ID is not retained in proxy/access logs or LAN sniffers.
  if (!shouldAttachWebSocketQueryToken(host)) {
    return url;
  }

  const delimiter = url.includes('?') ? '&' : '?';
  return `${url}${delimiter}token=${encodeURIComponent(token)}`;
}

function consumeBrowserBootstrapToken(): string {
  if (typeof window === 'undefined' || !window.location.hash) return '';
  const params = new URLSearchParams(window.location.hash.slice(1));
  const token = params.get('nexus_bootstrap') || '';
  if (!token) return '';

  const route = landingRoute(params.get('route'));
  // Remove the token before navigation or subsequent requests can retain it.
  window.history.replaceState(
    null,
    typeof document === 'undefined' ? '' : document.title,
    route || `${window.location.pathname}${window.location.search}`,
  );
  // The router may already have read the previous address.
  if (route) window.dispatchEvent(new Event('popstate'));
  return token;
}

function notifySessionExpired() {
  clearDesktopAuth();
  if (typeof window !== 'undefined') {
    window.dispatchEvent(new CustomEvent('nexus:session-expired'));
  }
}

export async function initSession(): Promise<BrowserSession> {
  try {
    // Always strip bearer fragments from the address bar before any early return.
    const bootstrapToken = consumeBrowserBootstrapToken();
    // Browsers cannot retain Secure auth cookies over plaintext LAN URLs.
    // Non-browser callers have no location and must not fail before the session probe.
    const browserLocation = typeof window === 'undefined' ? undefined : window.location;
    const hostname = (browserLocation?.hostname || '').toLowerCase();
    const plaintextRemoteBrowser =
      !isDesktopApp() &&
      browserLocation?.protocol === 'http:' &&
      ![
        'localhost',
        '127.0.0.1',
        '[::1]',
        'nexus.localhost',
        'nexus.dev',
        'wails.localhost',
      ].includes(hostname);
    if (plaintextRemoteBrowser) {
      // LAN Manager mode deliberately has no cookie or login. Probe only the
      // same-origin session endpoint, and accept its ephemeral manager role;
      // ordinary HTTP sessions remain blocked because their cookies are not
      // secure on a network interface.
      const response = await fetch('/api/v1/session', {
        headers: { Accept: 'application/json' },
      });
      if (response.ok) {
        const data = (await response.json()) as BrowserSession;
        if (data.authenticated && data.role === 'manager') {
          if (data.csrf_token) csrfToken = data.csrf_token;
          return data;
        }
      }
      return { authenticated: false };
    }
    if (bootstrapToken && !isDesktopApp()) {
      const bootstrapResponse = await fetch('/api/v1/auth/bootstrap', {
        method: 'POST',
        headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
        body: JSON.stringify({ token: bootstrapToken }),
      });
      if (bootstrapResponse.ok) {
        const bootstrapData = (await bootstrapResponse.json()) as BrowserSession;
        if (bootstrapData.csrf_token) {
          csrfToken = bootstrapData.csrf_token;
        }
        if (bootstrapData.authenticated) {
          return bootstrapData;
        }
      }
    }
    if (isDesktopApp()) {
      try {
        const bridge = getPlatformBridge();
        if (bridge.getBootstrapInfo) {
          const bootstrap = await bridge.getBootstrapInfo();
          if (bootstrap && bootstrap.sessionToken) {
            // Wails serves the Core handler under the same origin as the webview.
            // Keep API calls relative; using the loopback URL here turns every
            // request into a cross-origin fetch from wails://wails and fails
            // without CORS headers before auth can even be evaluated.
            setDesktopAuth(bootstrap.sessionToken, bootstrap.serverUrl);
            if (bootstrap.csrfToken) {
              csrfToken = bootstrap.csrfToken;
            }
            const targetUrl = '/api/v1/session';
            try {
              const res = await fetch(targetUrl, {
                headers: {
                  Accept: 'application/json',
                  Authorization: `Bearer ${bootstrap.sessionToken}`,
                },
              });
              if (res.ok) {
                const data = await res.json();
                if (data.csrf_token) csrfToken = data.csrf_token;
                return {
                  authenticated: true,
                  csrf_token: csrfToken || bootstrap.csrfToken,
                  expires_at: data.expires_at,
                  idle_timeout: data.idle_timeout,
                };
              }
            } catch (verifyErr) {
              console.warn(
                'Desktop session verify probe error, using pre-authenticated bootstrap token:',
                verifyErr,
              );
            }
            return {
              authenticated: true,
              csrf_token: bootstrap.csrfToken,
            };
          }
        }
      } catch (bridgeErr) {
        console.warn('Desktop session bootstrap initialization failed:', bridgeErr);
      }
    }

    const headers: Record<string, string> = { Accept: 'application/json' };
    if (desktopAuthToken) {
      headers['Authorization'] = `Bearer ${desktopAuthToken}`;
    }
    const targetUrl = '/api/v1/session';
    const res = await fetch(targetUrl, { headers });
    if (res.ok) {
      const data = (await res.json()) as BrowserSession;
      if (data.csrf_token) {
        csrfToken = data.csrf_token;
      }
      if (data.authenticated) {
        if (!desktopAuthToken && isDesktopApp()) {
          try {
            const b = await getPlatformBridge().getBootstrapInfo?.();
            if (b && b.sessionToken) {
              setDesktopAuth(b.sessionToken, b.serverUrl);
            }
          } catch {
            /* ignore */
          }
        }
        return data;
      }
    }

    // Chromium --app= often reuses the window and drops #nexus_bootstrap=.
    // On loopback, reclaim a session without requiring the fragment again.
    if (!isDesktopApp()) {
      const reauth = await tryLoopbackReauth();
      if (reauth?.authenticated) {
        return reauth;
      }
    }
    return { authenticated: false };
  } catch {
    return { authenticated: false };
  }
}

/** Trusted localhost recovery when the bootstrap fragment was lost. */
export async function tryLoopbackReauth(): Promise<BrowserSession | null> {
  try {
    const res = await fetch('/api/v1/auth/loopback-reauth', {
      method: 'POST',
      headers: { Accept: 'application/json' },
    });
    if (!res.ok) return null;
    const data = (await res.json()) as BrowserSession;
    if (data.csrf_token) csrfToken = data.csrf_token;
    return data.authenticated ? data : null;
  } catch {
    return null;
  }
}

/**
 * Exchanges a human-typed remote access code (shown next to the tunnel QR
 * link in Settings) for a session cookie. Raw fetch on purpose: a wrong code
 * returns 401 and must not trip the session-expired machinery. Returns null
 * for invalid, expired, replayed or revoked codes.
 */
export async function pairWithAccessCode(code: string): Promise<BrowserSession | null> {
  const trimmed = code.trim();
  if (!trimmed) return null;
  try {
    const res = await fetch('/api/v1/auth/pair', {
      method: 'POST',
      headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
      body: JSON.stringify({ code: trimmed }),
    });
    if (!res.ok) return null;
    const data = (await res.json()) as BrowserSession;
    if (!data.authenticated) return null;
    if (data.csrf_token) csrfToken = data.csrf_token;
    return data;
  } catch {
    return null;
  }
}

// Revalidation is read-only and single-flight: if a cookie was rotated by
// another tab/request while our old request was in flight, a single 401 must
// not force the entire app into the unauthenticated state.
async function probeCurrentSession(): Promise<BrowserSession | null> {
  if (!sessionProbeInFlight) {
    const headers: Record<string, string> = { Accept: 'application/json' };
    if (desktopAuthToken) headers.Authorization = `Bearer ${desktopAuthToken}`;
    sessionProbeInFlight = fetch('/api/v1/session', { headers })
      .then(async (res) => {
        if (!res.ok) return null;
        const current = (await res.json()) as BrowserSession;
        if (!current.authenticated) return null;
        if (current.csrf_token) csrfToken = current.csrf_token;
        return current;
      })
      .catch(() => null)
      .finally(() => {
        sessionProbeInFlight = null;
      });
  }
  return sessionProbeInFlight;
}

export async function rotateSession(): Promise<BrowserSession> {
  if (sessionRotationInFlight) return sessionRotationInFlight;
  const pending = (async (): Promise<BrowserSession> => {
    const headers: Record<string, string> = { 'Content-Type': 'application/json' };
    if (csrfToken) headers['X-CSRF-Token'] = csrfToken;
    if (desktopAuthToken) headers.Authorization = `Bearer ${desktopAuthToken}`;
    const res = await fetch('/api/v1/session/rotate', { method: 'POST', headers });
    if (!res.ok) {
      if (res.status === 401 || res.status === 403) {
        const current = await probeCurrentSession();
        if (current) return current;
      }
      if (res.status === 401) {
        notifySessionExpired();
        return { authenticated: false };
      }
      // 403 may mean a stale CSRF token; 5xx may mean the tunnel/backend
      // is temporarily unavailable. Neither proves the session is revoked.
      throw new Error(`Session rotation failed: HTTP ${res.status}`);
    }
    const current = (await res.json()) as BrowserSession;
    if (current.csrf_token) csrfToken = current.csrf_token;
    return current;
  })();
  sessionRotationInFlight = pending;
  try {
    return await pending;
  } finally {
    if (sessionRotationInFlight === pending) sessionRotationInFlight = null;
  }
}

/**
 * End this browser session on the server. A restricted Manager device must be
 * able to revoke itself instead of waiting for the idle TTL. It goes through
 * the shared request layer so a first call without a CSRF token refreshes the
 * token and retries, exactly like every other mutation.
 *
 * The result says whether the server confirmed revocation. The local session
 * always ends: a network error does not prove the cookie is still valid, but
 * the caller must not present an unconfirmed request as a completed logout.
 */
export async function logoutSession(): Promise<boolean> {
  let confirmed = false;
  try {
    await request<void>('/api/v1/session/logout', { method: 'POST' });
    confirmed = true;
  } catch {
    confirmed = false;
  }
  csrfToken = '';
  notifySessionExpired();
  return confirmed;
}

async function refreshCSRFToken(): Promise<boolean> {
  if (!csrfRefreshInFlight) {
    const headers: Record<string, string> = { Accept: 'application/json' };
    if (desktopAuthToken) headers.Authorization = `Bearer ${desktopAuthToken}`;
    const targetUrl = '/api/v1/session';
    csrfRefreshInFlight = fetch(targetUrl, { headers })
      .then(async (res) => {
        if (!res.ok) return false;
        const data = (await res.json()) as BrowserSession;
        if (!data.authenticated || !data.csrf_token) return false;
        csrfToken = data.csrf_token;
        return true;
      })
      .catch(() => false)
      .finally(() => {
        csrfRefreshInFlight = null;
      });
  }
  return csrfRefreshInFlight;
}

export async function request<T>(
  path: string,
  options: RequestInit = {},
  retried = false,
): Promise<T> {
  const headers = new Headers(options.headers || {});
  headers.set('Accept', 'application/json');

  if (desktopAuthToken) {
    headers.set('Authorization', `Bearer ${desktopAuthToken}`);
  }

  const mutating = Boolean(options.method && options.method !== 'GET' && options.method !== 'HEAD');
  if (mutating) {
    const isFormData = typeof FormData !== 'undefined' && options.body instanceof FormData;
    if (!isFormData) {
      headers.set('Content-Type', 'application/json');
    }
    if (csrfToken) {
      headers.set('X-CSRF-Token', csrfToken);
    }
  }

  const res = await fetch(path, { ...options, headers });
  if (res.status === 403 && mutating && !retried && (await refreshCSRFToken())) {
    return request<T>(path, options, true);
  }
  if (!res.ok) {
    if (res.status === 401) {
      if (!retried) {
        // The old cookie may have become stale during concurrent rotation.
        if (sessionRotationInFlight) {
          await sessionRotationInFlight.catch(() => undefined);
        }
        if (await probeCurrentSession()) {
          return request<T>(path, options, true);
        }
      }
      notifySessionExpired();
    }
    const errBody = (await res.json().catch(() => ({ error: res.statusText }))) as APIErrorPayload;
    throw new NexusRequestError(res.status, errBody, errBody.error || `HTTP ${res.status}`);
  }
  if (res.status === 204 || res.status === 205) return undefined as T;
  return res.json();
}

export const api = {
  getWorkspaces: () => request<Workspace[]>('/api/v1/workspaces'),
  addWorkspace: (path: string, name?: string) =>
    request<Workspace>('/api/v1/workspaces', {
      method: 'POST',
      body: JSON.stringify({ path, name }),
    }),
  removeWorkspace: (pathOrId: string) =>
    request<{ status: string }>(`/api/v1/workspaces?path=${encodeURIComponent(pathOrId)}`, {
      method: 'DELETE',
    }),
  getRuntimes: () => request<RuntimeSession[]>('/api/v1/runtimes'),
  getRuntime: (id: string) =>
    request<{ session: RuntimeSession; capabilities: EffectiveCapabilities | null }>(
      `/api/v1/runtimes/${id}`,
    ),
  startRuntime: (
    provider: string,
    profile: string,
    workspace: string,
    args: string[] = [],
    title?: string,
  ) =>
    request<RuntimeSession>('/api/v1/runtimes', {
      method: 'POST',
      body: JSON.stringify({ provider, profile, workspace, args, title }),
    }),
  updateRuntimeTitle: (id: string, title: string) =>
    request<{ status: string; title: string }>(`/api/v1/runtimes/${id}/title`, {
      method: 'POST',
      body: JSON.stringify({ title }),
    }),
  respondAttention: (
    id: string,
    response: { input: string } | { option_id: string },
    guard: import('./components/attentionResponseGuard').AttentionResponseGuard,
  ) =>
    request<{ status: 'submitted'; runtime_id: string }>(
      `/api/v1/runtimes/${id}/respond-attention`,
      {
        method: 'POST',
        body: JSON.stringify({ ...response, ...guard }),
      },
    ),
  respondRuntime: (id: string, input: string) =>
    request<{ status: string; sent: string }>(`/api/v1/runtimes/${id}/respond`, {
      method: 'POST',
      body: JSON.stringify({ input }),
    }),
  stopRuntime: (id: string) =>
    request<import('./types').RuntimeControlResponse>(`/api/v1/runtimes/${id}/stop`, {
      method: 'POST',
    }),
  accountHandoff: (id: string, target: string) =>
    request<RuntimeSession>(`/api/v1/runtimes/${id}/handoff`, {
      method: 'POST',
      body: JSON.stringify({ target }),
    }),
  contextContinue: (id: string, provider: string, profile: string) =>
    request<RuntimeSession>(`/api/v1/runtimes/${id}/continue`, {
      method: 'POST',
      body: JSON.stringify({ provider, profile }),
    }),
  getProviders: () => request<ProviderInfo[]>('/api/v1/providers'),
  getProfiles: () => request<ProfileInfo[]>('/api/v1/profiles'),
  getEvents: (runtimeId?: string) =>
    request<EventRecord[]>(`/api/v1/events${runtimeId ? `?runtime_id=${runtimeId}` : ''}`),
  deleteRuntime: (id: string) =>
    request<{ status: string }>(`/api/v1/runtimes/${id}`, { method: 'DELETE' }),
  cleanRuntimes: () =>
    request<{ cleaned: number; purged: number }>('/api/v1/runtimes', { method: 'DELETE' }),
};
