import { useEffect, useState } from 'react';
import { request, type BrowserSession } from '../api';

let known: Promise<BrowserSession['role']> | null = null;
const RETRY_MAX_MS = 15000;

/** Null until known: controls must not flash for a read-only phone. */
export function useSessionRole(): BrowserSession['role'] | null {
  const [role, setRole] = useState<BrowserSession['role'] | null>(null);
  useEffect(() => {
    let active = true;
    let timer = 0;
    let attempt = 0;
    const read = () => {
      known ??= request<BrowserSession>('/api/v1/session').then(
        (session) => session.role ?? 'controller',
        (error: unknown) => {
          known = null;
          throw error;
        },
      );
      known
        .then((next) => active && setRole(next))
        // The server enforces the role; an unknown one keeps the safe view,
        // and the screen asks again instead of staying without its controls.
        .catch(() => {
          if (!active) return;
          timer = window.setTimeout(read, Math.min(1000 * 2 ** attempt, RETRY_MAX_MS));
          attempt += 1;
        });
    };
    read();
    return () => {
      active = false;
      window.clearTimeout(timer);
    };
  }, []);
  return role;
}
