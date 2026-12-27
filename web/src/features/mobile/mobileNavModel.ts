import type { ParsedRoute } from '../../app/routes';

export type MobileTab = 'agents' | 'chat' | 'terminal' | 'project' | 'more';

const MORE_SURFACES = new Set(['resources', 'sessions', 'outputs', 'settings', 'projects']);

/** Which item of the bottom bar the current address belongs to. */
export function mobileTabForRoute(route: ParsedRoute): MobileTab {
  if (route.kind === 'global') return route.surface === 'agents' ? 'agents' : 'more';
  if (route.kind !== 'project') return 'agents';
  if (route.surface === 'chat') return 'chat';
  if (route.surface === 'terminals') return 'terminal';
  if (route.surface === 'agents' && route.subId && route.action !== 'config') return 'terminal';
  return MORE_SURFACES.has(route.surface) ? 'more' : 'project';
}
