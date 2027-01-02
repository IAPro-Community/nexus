import { describe, expect, it } from 'vitest';
import { RAIL_TOOL_GROUPS, railToolFor, visibleRailGroups } from './railTools';

const ids = (groups: ReturnType<typeof visibleRailGroups>) =>
  groups.map((group) => group.items.map((item) => item.id));

describe('rail navigation', () => {
  it('lists every place once, in the order of daily use', () => {
    const groups = visibleRailGroups(() => true);
    expect(ids(groups)).toEqual([
      ['overview', 'agents', 'terminals', 'chat', 'sessions'],
      ['resources', 'projects', 'settings'],
      ['work', 'missions', 'outputs', 'maestro'],
    ]);
    expect(groups.map((group) => Boolean(group.collapsible))).toEqual([false, false, true]);
    const all = RAIL_TOOL_GROUPS.flatMap((group) => group.items.map((item) => item.id));
    expect(new Set(all).size).toBe(all.length);
  });

  it('drops hidden places and the groups they leave empty', () => {
    expect(ids(visibleRailGroups((id) => id === 'overview' || id === 'settings'))).toEqual([
      ['overview'],
      ['settings'],
    ]);
    expect(visibleRailGroups(() => false)).toEqual([]);
  });

  it('finds the entry of a surface and admits the ones without an entry', () => {
    expect(railToolFor('resources')?.labelKey).toBe('nav.resources');
    expect(railToolFor('legacy-events')).toBeUndefined();
    expect(railToolFor(undefined)).toBeUndefined();
  });
});
