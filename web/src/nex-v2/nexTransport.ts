import { isDesktopApp as isDesktopShell } from '../platform/wailsHost';
const DESKTOP_PKG = 'github.com/IAPro-Community/nexus/internal/desktop';

let desktopToken = '';
let cachedCsrfToken = '';
let sessionInitDone = false;
let sessionInitPromise: Promise<void> | null = null;

async function invokeDesktop<T>(fullMethod: string, ...args: unknown[]): Promise<T> {
  const { Call } = await import('@wailsio/runtime');
  return (await Call.ByName(fullMethod, ...args)) as T;
}

export async function callController<T>(method: string, ...args: unknown[]): Promise<T> {
  return invokeDesktop<T>(`${DESKTOP_PKG}.NexV2Controller.${method}`, ...args);
}

function readBootstrapFragmentToken(): string {
  if (typeof window === 'undefined' || !window.location?.hash) return '';
  const hash = window.location.hash.replace(/^#/, '');
  const params = new URLSearchParams(hash);
  return params.get('nexus_bootstrap')?.trim() ?? '';
}

function clearBootstrapFragment(): void {
  if (typeof window === 'undefined' || !window.location?.hash) return;
  if (!window.location.hash.includes('nexus_bootstrap=')) return;
  try {
    window.history?.replaceState?.(
      null,
      '',
      `${window.location.pathname}${window.location.search}`,
    );
  } catch {
    // Ignore read-only location errors.
  }
}

async function performSessionAuth(): Promise<void> {
  if (isDesktopShell()) {
    try {
      const info = await invokeDesktop<{
        sessionToken?: string;
        csrfToken?: string;
      } | null>(`${DESKTOP_PKG}.App.GetBootstrapInfo`);
      if (info?.sessionToken) desktopToken = info.sessionToken;
      if (info?.csrfToken) cachedCsrfToken = info.csrfToken;
    } catch {
      // Keep unauthenticated probe path; HUD poll will surface status cleanly.
    }
  } else {
    const fragmentToken = readBootstrapFragmentToken();
    if (fragmentToken) {
      try {
        const bootRes = await fetch('/api/v1/auth/bootstrap', {
          method: 'POST',
          headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
          credentials: 'same-origin',
          body: JSON.stringify({ token: fragmentToken }),
        });
        if (bootRes.ok) {
          const bootPayload = (await bootRes.json()) as {
            authenticated?: boolean;
            csrf_token?: string;
          };
          if (bootPayload.csrf_token) {
            cachedCsrfToken = bootPayload.csrf_token;
          }
          clearBootstrapFragment();
          if (bootPayload.authenticated) {
            return;
          }
        }
      } catch {
        // Fall through to normal session probe.
      }
    }
  }

  try {
    const headers: Record<string, string> = { Accept: 'application/json' };
    if (desktopToken) {
      headers.Authorization = `Bearer ${desktopToken}`;
    }
    const res = await fetch('/api/v1/session', { headers, credentials: 'same-origin' });
    if (res.ok) {
      const payload = (await res.json()) as {
        authenticated?: boolean;
        csrf_token?: string;
      };
      if (payload.csrf_token) {
        cachedCsrfToken = payload.csrf_token;
      }
      if (payload.authenticated) {
        return;
      }
    }
    if (isDesktopShell()) {
      try {
        const refreshed = await invokeDesktop<{
          sessionToken?: string;
          csrfToken?: string;
        } | null>(`${DESKTOP_PKG}.App.RefreshBootstrapFromCore`);
        if (refreshed?.sessionToken) desktopToken = refreshed.sessionToken;
        if (refreshed?.csrfToken) cachedCsrfToken = refreshed.csrfToken;
      } catch {
        // Offline handled by callers.
      }
    } else {
      const reauthRes = await fetch('/api/v1/auth/loopback-reauth', {
        method: 'POST',
        headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
        credentials: 'same-origin',
      });
      if (reauthRes.ok) {
        const reauthPayload = (await reauthRes.json()) as { csrf_token?: string };
        if (reauthPayload.csrf_token) {
          cachedCsrfToken = reauthPayload.csrf_token;
        }
      }
    }
  } catch {
    // Offline handled by callers.
  }
}

async function ensureSessionAuth(forceRefresh = false): Promise<void> {
  if (forceRefresh) {
    sessionInitDone = false;
    sessionInitPromise = null;
  }
  if (sessionInitDone) return;
  if (!sessionInitPromise) {
    sessionInitPromise = performSessionAuth().finally(() => {
      sessionInitDone = true;
      sessionInitPromise = null;
    });
  }
  await sessionInitPromise;
}

function buildHeaders(
  includeJson = false,
  extraHeaders?: Record<string, string>,
): Record<string, string> {
  const headers: Record<string, string> = { Accept: 'application/json', ...extraHeaders };
  if (includeJson) headers['Content-Type'] = 'application/json';
  if (desktopToken) headers.Authorization = `Bearer ${desktopToken}`;
  if (cachedCsrfToken) headers['X-CSRF-Token'] = cachedCsrfToken;
  return headers;
}

export async function authedFetch(
  input: string,
  options: {
    method?: string;
    includeJson?: boolean;
    body?: string | FormData;
    signal?: AbortSignal;
    extraHeaders?: Record<string, string>;
    keepalive?: boolean;
    retryAuth?: boolean;
    redirect?: RequestRedirect;
  } = {},
): Promise<Response> {
  await ensureSessionAuth();
  if (options.retryAuth === false && options.signal?.aborted)
    throw new DOMException('Aborted', 'AbortError');
  let res = await fetch(input, {
    method: options.method ?? 'GET',
    headers: buildHeaders(options.includeJson ?? false, options.extraHeaders),
    credentials: 'same-origin',
    signal: options.signal,
    body: options.body,
    keepalive: options.keepalive,
    redirect: options.redirect,
  });
  if (options.retryAuth !== false && (res.status === 401 || res.status === 403)) {
    await ensureSessionAuth(true);
    res = await fetch(input, {
      method: options.method ?? 'GET',
      headers: buildHeaders(options.includeJson ?? false, options.extraHeaders),
      credentials: 'same-origin',
      signal: options.signal,
      body: options.body,
      keepalive: options.keepalive,
      redirect: options.redirect,
    });
  }
  return res;
}

export async function ensureNexCoreConnection(): Promise<{
  ok: boolean;
  error?: string;
}> {
  if (isDesktopShell()) {
    try {
      const info = await invokeDesktop<{
        sessionToken?: string;
        csrfToken?: string;
      } | null>(`${DESKTOP_PKG}.App.EnsureLocalCoreRunning`);
      if (info?.sessionToken) desktopToken = info.sessionToken;
      if (info?.csrfToken) cachedCsrfToken = info.csrfToken;
    } catch (err) {
      return {
        ok: false,
        error: err instanceof Error ? err.message : undefined,
      };
    }
  }
  await ensureSessionAuth(true);
  try {
    const res = await fetch('/api/v1/session', {
      headers: buildHeaders(false),
      credentials: 'same-origin',
    });
    if (!res.ok) {
      return { ok: false, error: `HTTP ${res.status}` };
    }
    const payload = (await res.json()) as {
      authenticated?: boolean;
      csrf_token?: string;
    };
    if (payload.csrf_token) {
      cachedCsrfToken = payload.csrf_token;
    }
    return payload.authenticated ? { ok: true } : { ok: false, error: 'authentication required' };
  } catch (err) {
    return {
      ok: false,
      error: err instanceof Error ? err.message : undefined,
    };
  }
}
