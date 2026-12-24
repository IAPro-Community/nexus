import { useEffect, useState } from 'react';
import { request, type BrowserSession } from '../../api';

/** Null until known: controls must not flash for a read-only phone. */
export function useSessionRole(): BrowserSession['role'] | null {
  const [role, setRole] = useState<BrowserSession['role'] | null>(null);
  useEffect(() => {
    let active = true;
    request<BrowserSession>('/api/v1/session')
      .then((session) => active && setRole(session.role ?? 'controller'))
      // The server enforces the role; an unknown one keeps the safe view.
      .catch(() => undefined);
    return () => {
      active = false;
    };
  }, []);
  return role;
}
