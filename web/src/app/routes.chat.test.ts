import { describe, expect, it } from 'vitest';
import { buildProjectRoute, parseRouteLocation, routeToWorkspaceSurface } from './routes';

describe('chat route', () => {
  it('maps the project chat route to the chat surface instead of falling back to overview', () => {
    const parsed = parseRouteLocation('/p/prj_1/chat');
    expect(parsed).toEqual({ kind: 'project', projectId: 'prj_1', surface: 'chat' });
    expect(routeToWorkspaceSurface(parsed)?.type).toBe('chat');
    expect(buildProjectRoute('prj_1', 'chat')).toBe('/p/prj_1/chat');
  });
});
