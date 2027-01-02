import { describe, expect, it } from 'vitest';
import { landingRoute } from './landingRoute';

describe('screen opened by a notification', () => {
  it('accepts the agent list and one terminal', () => {
    expect(landingRoute('/agents')).toBe('/agents');
    expect(landingRoute('/p/loja/terminals/01ABC')).toBe('/p/loja/terminals/01ABC');
  });
  it.each([
    '//evil.example',
    'https://evil.example',
    '/p/../terminals/x',
    '/settings',
    '/p/a/terminals/b?x=1',
    null,
    7,
  ])('ignores %s', (route) => expect(landingRoute(route)).toBe(''));
});
