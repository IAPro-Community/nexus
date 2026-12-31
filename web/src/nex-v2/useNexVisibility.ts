import { useEffect, useState, type RefObject } from 'react';

/** True only while the element can really be seen. */
export function useNexVisibility(ref: RefObject<HTMLElement | null>): boolean {
  const [shown, setShown] = useState(
    () => typeof document !== 'undefined' && document.visibilityState === 'visible',
  );
  // Closed until the browser confirms that the element is in the viewport.
  const [inViewport, setInViewport] = useState(false);

  useEffect(() => {
    const target = ref.current;
    if (!target || typeof IntersectionObserver === 'undefined') return;
    const observer = new IntersectionObserver((entries) => {
      const entry = entries.find((candidate) => candidate.target === target);
      if (entry) setInViewport(entry.isIntersecting && entry.intersectionRatio > 0);
    });
    observer.observe(target);
    return () => observer.disconnect();
  }, [ref]);

  useEffect(() => {
    const onChange = () => setShown(document.visibilityState === 'visible');
    document.addEventListener('visibilitychange', onChange);
    return () => document.removeEventListener('visibilitychange', onChange);
  }, []);

  return shown && inViewport;
}
