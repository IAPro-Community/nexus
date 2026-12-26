/** Running as an installed app instead of a browser tab. */
export function isStandaloneMode(): boolean {
  if (typeof window === 'undefined') return false;
  if (window.matchMedia?.('(display-mode: standalone)')?.matches) return true;
  return (window.navigator as { standalone?: boolean }).standalone === true;
}
