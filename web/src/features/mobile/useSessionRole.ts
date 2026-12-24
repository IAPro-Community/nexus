import { useEffect, useState } from 'react';
import { request, type BrowserSession } from '../../api';

let known: Promise<BrowserSession['role']> | null = null;

/** Null until known: controls must not flash for a read-only phone. */
export function useSessionRole(): BrowserSession['role'] | null {
  const [role, setRole] = useState<BrowserSession['role'] | null>(null);
  useEffect(() => {
    let active = true;
    known ??= request<BrowserSession>('/api/v1/session').then(
      (session) => session.role ?? 'controller',
      (error: unknown) => {
        known = null;
        throw error;
      },
    );
    known
      .then((next) => active && setRole(next))
      // The server enforces the role; an unknown one keeps the safe view.
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, []);
  return role;
}
