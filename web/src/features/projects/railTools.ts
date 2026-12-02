// Groups the rail tools by what the user is doing, instead of one flat list.
export type RailToolGroupId = 'project' | 'run' | 'accounts' | 'system';

type RailToolGroupDefinition = {
  id: RailToolGroupId;
  titleKey: string;
  toolIds: readonly string[];
};

export const RAIL_TOOL_GROUPS: readonly RailToolGroupDefinition[] = [
  {
    id: 'project',
    titleKey: 'rail.group.project',
    toolIds: ['overview', 'work', 'missions', 'agents', 'outputs'],
  },
  { id: 'run', titleKey: 'rail.group.run', toolIds: ['terminals', 'sessions', 'maestro'] },
  { id: 'accounts', titleKey: 'rail.group.accounts', toolIds: ['resources'] },
  { id: 'system', titleKey: 'rail.group.system', toolIds: ['projects', 'settings'] },
];

export type RailToolGroup<T extends { id: string }> = {
  id: RailToolGroupId;
  titleKey: string;
  items: T[];
};

/**
 * Splits tools into the ordered groups above. Tools hidden by feature flags are
 * simply absent, empty groups are dropped, and a tool this list does not know
 * yet lands in the system group so it never disappears from the rail.
 */
export function groupRailTools<T extends { id: string }>(tools: readonly T[]): RailToolGroup<T>[] {
  const known = new Set(RAIL_TOOL_GROUPS.flatMap((group) => group.toolIds));
  const groups: RailToolGroup<T>[] = RAIL_TOOL_GROUPS.map((group) => ({
    id: group.id,
    titleKey: group.titleKey,
    items: group.toolIds
      .map((id) => tools.find((tool) => tool.id === id))
      .filter((tool): tool is T => tool !== undefined),
  }));
  const unknown = tools.filter((tool) => !known.has(tool.id));
  const system = groups.find((group) => group.id === 'system');
  if (system) system.items.push(...unknown);
  return groups.filter((group) => group.items.length > 0);
}
