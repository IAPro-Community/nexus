import { useCallback, useState } from 'react';

const PREFIX = 'iapro:nexus:mobile-draft:v1:';

function read(key: string): string {
  try {
    return window.localStorage.getItem(PREFIX + key) ?? '';
  } catch {
    return '';
  }
}

/** Unsent text, kept per agent while the person switches between terminals. */
export function useTerminalDraft(
  key: string,
  initial = '',
): [string, (next: string | ((current: string) => string)) => void] {
  const [draft, setDraft] = useState(() => read(key) || initial);
  const update = useCallback(
    (next: string | ((current: string) => string)) =>
      setDraft((current) => {
        const value = typeof next === 'function' ? next(current) : next;
        try {
          if (value) window.localStorage.setItem(PREFIX + key, value);
          else window.localStorage.removeItem(PREFIX + key);
        } catch {
          // Private mode: the draft lasts while the screen is open.
        }
        return value;
      }),
    [key],
  );
  return [draft, update];
}
