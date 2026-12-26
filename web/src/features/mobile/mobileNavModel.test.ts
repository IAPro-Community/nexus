import { describe, expect, it } from 'vitest';
import { parseRouteLocation } from '../../app/routes';
import { mobileTabForRoute } from './mobileNavModel';

describe('bottom bar', () => {
  it.each([
    ['/', 'agents'],
    ['/agents', 'agents'],
    ['/settings', 'more'],
    ['/p/x/overview', 'project'],
    ['/p/x/terminals', 'terminal'],
    ['/p/x/terminals/rt-1', 'terminal'],
    ['/p/x/agents/a1', 'terminal'],
    ['/p/x/agents/a1/config', 'project'],
    ['/p/x/resources', 'more'],
  ])('%s belongs to %s', (path, tab) => {
    expect(mobileTabForRoute(parseRouteLocation(path))).toBe(tab);
  });
});
