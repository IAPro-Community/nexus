import { describe, expect, it } from 'vitest';
import { groupRailTools } from './railTools';

const tool = (id: string) => ({ id });

describe('groupRailTools', () => {
  it('orders tools into project, run, accounts and system groups', () => {
    const groups = groupRailTools(
      [
        'settings',
        'resources',
        'terminals',
        'overview',
        'work',
        'missions',
        'agents',
        'outputs',
        'sessions',
        'maestro',
        'projects',
      ].map(tool),
    );
    expect(groups.map((group) => group.id)).toEqual(['project', 'run', 'system']);
    expect(groups[0].items.map((item) => item.id)).toEqual([
      'overview',
      'work',
      'missions',
      'agents',
      'outputs',
    ]);
    expect(groups[1].items.map((item) => item.id)).toEqual([
      'terminals',
      'resources',
      'sessions',
      'maestro',
    ]);
    expect(groups[2].items.map((item) => item.id)).toEqual(['projects', 'settings']);
  });

  it('drops groups emptied by feature flags without losing the others', () => {
    const groups = groupRailTools(['overview', 'terminals', 'resources', 'settings'].map(tool));
    expect(groups.map((group) => group.id)).toEqual(['project', 'run', 'system']);
    expect(groupRailTools(['settings'].map(tool)).map((group) => group.id)).toEqual(['system']);
    expect(groupRailTools([])).toEqual([]);
  });

  it('keeps an unknown tool visible in the system group', () => {
    const groups = groupRailTools(['overview', 'future-tool'].map(tool));
    const system = groups.find((group) => group.id === 'system');
    expect(system?.items.map((item) => item.id)).toEqual(['future-tool']);
  });
});
