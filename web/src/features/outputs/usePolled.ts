import { useCallback, useEffect, useRef, useState } from 'react';
import { useVisibilityInterval } from '../../lib/useVisibilityInterval';

const POLL_MS = 8000;

/** Reads now and while the window is visible; an answer to an old question is dropped. */
export function usePolled<T>(read: () => Promise<T>) {
  const [state, setState] = useState<{ read: () => Promise<T>; data: T } | null>(null);
  const [error, setError] = useState('');
  const latest = useRef(read);
  latest.current = read;

  const refresh = useCallback(async () => {
    const asked = latest.current;
    try {
      const data = await asked();
      if (asked !== latest.current) return;
      setState({ read: asked, data });
      setError('');
    } catch (cause) {
      if (asked === latest.current)
        setError(cause instanceof Error ? cause.message : String(cause));
    }
  }, []);

  useEffect(() => {
    setError('');
    void refresh();
  }, [read, refresh]);
  useVisibilityInterval(() => void refresh(), POLL_MS, { refreshOnVisible: true });

  const data = state?.read === read ? state.data : null;
  return { data, error, loading: data === null && !error, refresh };
}
