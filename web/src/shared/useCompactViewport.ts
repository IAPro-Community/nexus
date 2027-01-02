import { useEffect, useState } from 'react';

/**
 * The one definition of "phone" for the shell: the CSS breakpoint of the
 * workspace (820 px), plus a phone held sideways, which is wider but too short
 * for the desktop workspace.
 */
export const COMPACT_VIEWPORT_QUERY =
  '(max-width: 820px), (pointer: coarse) and (max-height: 500px)';

function matches(): boolean {
  return (
    typeof window !== 'undefined' &&
    typeof window.matchMedia === 'function' &&
    window.matchMedia(COMPACT_VIEWPORT_QUERY).matches
  );
}

export function useCompactViewport(): boolean {
  const [compact, setCompact] = useState(matches);
  useEffect(() => {
    if (typeof window.matchMedia !== 'function') return;
    const media = window.matchMedia(COMPACT_VIEWPORT_QUERY);
    const update = () => setCompact(media.matches);
    update();
    media.addEventListener?.('change', update);
    return () => media.removeEventListener?.('change', update);
  }, []);
  return compact;
}
