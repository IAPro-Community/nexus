/** The screen a notification asked for; anything else is ignored. */
export function landingRoute(route: unknown): string {
  return typeof route === 'string' &&
    !route.includes('..') &&
    /^\/(?:agents|p\/[\w.~%-]{1,200}\/terminals\/[\w-]{1,100})$/.test(route)
    ? route
    : '';
}
