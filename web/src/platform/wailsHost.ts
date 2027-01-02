export function isDesktopApp(): boolean {
  if (typeof window === 'undefined') return false;
  const protocol = window.location?.protocol ?? '';
  const hostname = window.location?.hostname ?? '';
  return (
    protocol === 'wails:' ||
    hostname === 'wails' ||
    hostname === 'wails.localhost' ||
    (typeof navigator !== 'undefined' &&
      (navigator.userAgent?.toLowerCase().includes('wails') ?? false))
  );
}
