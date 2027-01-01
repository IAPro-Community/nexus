import i18n from 'i18next';
import { landingRoute } from './shared/landingRoute';
import { inConnectFrame, rememberConnectFrame, tellConnect } from './shared/connectFrame';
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
import {
  clearLocalStorageNamespace,
  DIFF_ASK_DRAFT_STORAGE_PREFIX,
  MOBILE_SAVED_COMMANDS_STORAGE_KEY,
  MOBILE_TERMINAL_DRAFT_STORAGE_PREFIX,
} from './shared/localStorageNamespace';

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
  /** Set by the client when nothing answered: the session may well be valid. */
  unreachable?: boolean;
  /** The computer answered and rejected the pairing link for this address. */
  problem?: 'invalid_origin';
};

export type AccessCodePairResult =
  | { status: 'paired'; session: BrowserSession }
  | { status: 'invalid' }
  | { status: 'misconfigured' }
  | { status: 'unavailable' };

const unreachableSession = (): BrowserSession => ({ authenticated: false, unreachable: true });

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
  rememberConnectFrame(params);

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

// Framed by Connect, it opens a new session for one that ran out and closes the
// frame for one the person ended; reopening that one would undo the sign out.
function notifySessionExpired(framed: 'reconnect' | 'leave' = 'reconnect') {
  tellConnect({ type: `remoteconnect:${framed}` });
  clearDesktopAuth();
  clearLocalStorageNamespace(MOBILE_TERMINAL_DRAFT_STORAGE_PREFIX);
  clearLocalStorageNamespace(DIFF_ASK_DRAFT_STORAGE_PREFIX);
  if (typeof window !== 'undefined' && typeof window.dispatchEvent === 'function') {
    window.dispatchEvent(new CustomEvent('nexus:session-expired'));
  }
}

// A pairing link whose exchange got no answer. The address bar no longer has it,
// so the next attempt of this page needs it; it is never written anywhere.
let unansweredBootstrapToken = '';

export async function initSession(): Promise<BrowserSession> {
  try {
    // Always strip bearer fragments from the address bar before any early return.
    const bootstrapToken = consumeBrowserBootstrapToken() || unansweredBootstrapToken;
    unansweredBootstrapToken = '';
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
      // A gateway, manager policy or rate limit cannot prove the session ended.
      if (!response.ok) return unreachableSession();
      if (response.ok) {
        const data = (await response.json()) as BrowserSession;
        if (data.authenticated && data.role === 'manager') {
          if (data.csrf_token) csrfToken = data.csrf_token;
          return data;
        }
      }
      notifySessionExpired();
      return { authenticated: false };
    }
    if (bootstrapToken && !isDesktopApp()) {
      unansweredBootstrapToken = bootstrapToken;
      const bootstrapResponse = await fetch('/api/v1/auth/bootstrap', {
        method: 'POST',
        headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
        body: JSON.stringify({
          token: bootstrapToken,
          ...(inConnectFrame() ? { embedded: true } : {}),
        }),
      });
      if (bootstrapResponse.status >= 500 || bootstrapResponse.status === 429)
        return unreachableSession();
      // An intermediary can answer 403 before the Nexus session endpoint is
      // reached. Probe the cookie once, but do not treat a normal unauthenticated
      // 200 as proof that the one-time link is invalid.
      if (bootstrapResponse.status === 403) {
        try {
          const denial = (await bootstrapResponse.clone().json()) as APIErrorPayload;
          if (denial.error?.trim().toLowerCase() === 'invalid origin') {
            return { authenticated: false, problem: 'invalid_origin' };
          }
        } catch {
          // Gateways may return non-JSON 403 pages; keep the retry behavior below.
        }
        const sessionResponse = await fetch('/api/v1/session', {
          headers: { Accept: 'application/json' },
        });
        if (!sessionResponse.ok) return unreachableSession();
        const sessionData = (await sessionResponse.json()) as BrowserSession;
        if (sessionData.authenticated) {
          if (sessionData.csrf_token) csrfToken = sessionData.csrf_token;
          return sessionData;
        }
        return unreachableSession();
      }
      if (
        !bootstrapResponse.ok &&
        (bootstrapResponse.status === 400 || bootstrapResponse.status === 401)
      ) {
        unansweredBootstrapToken = '';
      }
      if (bootstrapResponse.ok) {
        const bootstrapData = (await bootstrapResponse.json()) as BrowserSession;
        unansweredBootstrapToken = '';
        if (bootstrapData.csrf_token) {
          csrfToken = bootstrapData.csrf_token;
        }
        if (bootstrapData.authenticated) {
          if (inConnectFrame() && !(await frameKeptSession())) {
            return { authenticated: false };
          }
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
                const data = (await res.json()) as BrowserSession;
                if (!data.authenticated) {
                  const renewed = await renewDesktopSession();
                  if (renewed) return renewed;
                  notifySessionExpired();
                  return { authenticated: false };
                }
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
    // Only the API's explicit 200 { authenticated: false } response proves
    // that the saved session ended. A gateway or manager-network 403/429 can
    // be temporary and must not erase private drafts during startup.
    if (!res.ok) return unreachableSession();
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
    unansweredBootstrapToken = '';
    notifySessionExpired();
    return { authenticated: false };
  } catch {
    // A refusal arrives as a response; only a failed exchange lands here.
    return unreachableSession();
  }
}

// A browser that refuses the framed cookie answers every later call as signed
// out. Find out now, so Connect can open the full page instead.
async function frameKeptSession(): Promise<boolean> {
  const res = await fetch('/api/v1/session', { headers: { Accept: 'application/json' } });
  const kept = res.ok && ((await res.json()) as BrowserSession).authenticated;
  tellConnect({ type: kept ? 'remoteconnect:ready' : 'remoteconnect:blocked' });
  return kept;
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
 * returns 401 and must not trip the session-expired machinery. Distinguishes
 * a rejected code from a failed service/network so the UI can give useful
 * recovery instructions.
 */
export async function pairWithAccessCode(code: string): Promise<AccessCodePairResult> {
  const trimmed = code.trim();
  if (!trimmed) return { status: 'invalid' };
  try {
    const res = await fetch('/api/v1/auth/pair', {
      method: 'POST',
      headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
      body: JSON.stringify({ code: trimmed }),
    });
    if (!res.ok) {
      if (res.status === 400 || res.status === 401) return { status: 'invalid' };
      if (res.status === 403) {
        try {
          const denial = (await res.json()) as APIErrorPayload;
          if (denial.error?.trim().toLowerCase() === 'invalid origin')
            return { status: 'misconfigured' };
        } catch {
          // Gateways can return non-JSON 403 pages unrelated to Nexus origin policy.
        }
        return { status: 'unavailable' };
      }
      if (res.status === 426) return { status: 'misconfigured' };
      return { status: 'unavailable' };
    }
    const data = (await res.json()) as BrowserSession;
    if (!data.authenticated) return { status: 'invalid' };
    if (data.csrf_token) csrfToken = data.csrf_token;
    return { status: 'paired', session: data };
  } catch {
    return { status: 'unavailable' };
  }
}

// Revalidation is read-only and single-flight: if a cookie was rotated by
// another tab/request while our old request was in flight, a single 401 must
// not force the entire app into the unauthenticated state. It rejects when the
// server cannot be asked, which proves nothing about the session.
async function probeCurrentSession(): Promise<BrowserSession | null> {
  if (!sessionProbeInFlight) {
    sessionProbeInFlight = readCurrentSession()
      .then((current) => current ?? renewDesktopSession())
      .finally(() => {
        sessionProbeInFlight = null;
      });
  }
  return sessionProbeInFlight;
}

async function readCurrentSession(): Promise<BrowserSession | null> {
  const headers: Record<string, string> = { Accept: 'application/json' };
  if (desktopAuthToken) headers.Authorization = `Bearer ${desktopAuthToken}`;
  const res = await fetch('/api/v1/session', { headers });
  if (!res.ok) throw new Error(`Session probe failed: HTTP ${res.status}`);
  const current = (await res.json()) as BrowserSession;
  if (!current.authenticated) return null;
  if (current.csrf_token) csrfToken = current.csrf_token;
  return current;
}

// The desktop window lives longer than its session: the service restarts, or
// the session goes idle overnight. The app can sign in again by itself, so the
// person is only asked when that fails too.
async function renewDesktopSession(): Promise<BrowserSession | null> {
  if (!isDesktopApp()) return null;
  const info = await getPlatformBridge().renewBootstrapInfo?.();
  if (!info?.sessionToken) return null;
  setDesktopAuth(info.sessionToken, info.serverUrl);
  if (info.csrfToken) csrfToken = info.csrfToken;
  return readCurrentSession();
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
  clearLocalStorageNamespace(MOBILE_SAVED_COMMANDS_STORAGE_KEY);
  notifySessionExpired('leave');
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
  const requestPath = assertAPIPath(path);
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

  const res = await fetch(requestPath, { ...options, headers });
  if (res.status === 403 && mutating && !retried && (await refreshCSRFToken())) {
    return request<T>(path, options, true);
  }
  if (!res.ok) {
    if (res.status === 401) {
      // The old cookie may have become stale during concurrent rotation.
      if (sessionRotationInFlight) {
        await sessionRotationInFlight.catch(() => undefined);
      }
      let current: BrowserSession | null | undefined;
      try {
        current = await probeCurrentSession();
      } catch {
        // A gateway, tunnel or network failure does not prove that auth ended.
        current = undefined;
      }
      if (current && !retried) {
        return request<T>(path, options, true);
      }
      if (current === null) {
        // Only the API's explicit authenticated:false response clears drafts.
        notifySessionExpired();
      }
    }
    const errBody = (await res.json().catch(() => ({ error: res.statusText }))) as APIErrorPayload;
    throw new NexusRequestError(res.status, errBody, errBody.error || `HTTP ${res.status}`);
  }
  if (res.status === 204 || res.status === 205) return undefined as T;
  return res.json();
}

function assertAPIPath(path: string): string {
  if (typeof path !== 'string' || (!path.startsWith('/api/v1/') && path !== '/api/v1')) {
    throw new TypeError('Nexus API requests must use a same-origin /api/v1 path');
  }
  const hasControlCharacter = Array.from(path).some((character) => {
    const codePoint = character.codePointAt(0) ?? 0;
    return codePoint <= 0x1f || (codePoint >= 0x7f && codePoint <= 0x9f);
  });
  if (hasControlCharacter || path.includes('\\') || path.includes('#')) {
    throw new TypeError('Nexus API request path contains invalid characters');
  }
  const pathname = path.split(/[?#]/, 1)[0];
  const resolved = new URL(path, 'http://nexus.local');
  if (resolved.origin !== 'http://nexus.local' || resolved.pathname !== pathname) {
    throw new TypeError('Nexus API request path escapes its API route');
  }
  // Pass only a URL-relative path to fetch so a caller-controlled value can
  // never select a different origin, even if a future caller skips validation.
  return `${resolved.pathname}${resolved.search}`;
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
    ).catch((error: unknown) => {
      if (error instanceof NexusRequestError && error.code === 'ATTENTION_INPUT_DRAFT') {
        const message = i18n.t('delivery.unsentInTerminal');
        throw new NexusRequestError(error.status, { ...error.payload, error: message }, message);
      }
      throw error;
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
