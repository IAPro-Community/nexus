import { useEffect, useRef } from 'react';

const positions = new Map<string, number>();

/** Going back to a long list lands where the person left it. */
export function useKeptScroll<T extends HTMLElement>(key: string, ready: boolean) {
  const ref = useRef<T>(null);
  const restored = useRef(false);
  useEffect(() => {
    const element = ref.current;
    if (!element || !ready || restored.current) return;
    restored.current = true;
    element.scrollTop = positions.get(key) ?? 0;
  }, [key, ready]);
  useEffect(() => {
    const element = ref.current;
    if (!element) return;
    const remember = () => {
      if (restored.current) positions.set(key, element.scrollTop);
    };
    element.addEventListener('scroll', remember, { passive: true });
    return () => element.removeEventListener('scroll', remember);
  }, [key]);
  return ref;
}
