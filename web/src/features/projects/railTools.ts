import {
  Bot,
  Gauge,
  History,
  Home,
  Images,
  LayoutGrid,
  MessageSquare,
  PenLine,
  Settings,
  Sparkles,
  TerminalSquare,
  Workflow,
  type LucideIcon,
} from 'lucide-react';

export type RailSurface =
  | 'overview'
  | 'agents'
  | 'terminals'
  | 'chat'
  | 'work'
  | 'missions'
  | 'outputs'
  | 'sessions'
  | 'maestro'
  | 'resources'
  | 'projects'
  | 'settings';

export type RailTool = { id: RailSurface; labelKey: string; icon: LucideIcon };

export type RailToolGroupId = 'work' | 'history' | 'system';

export type RailToolGroup = {
  id: RailToolGroupId;
  titleKey: string;
  items: readonly RailTool[];
};

/** The one ordered list of places in Nexus: daily work, its records, the system. */
export const RAIL_TOOL_GROUPS: readonly RailToolGroup[] = [
  {
    id: 'work',
    titleKey: 'rail.group.work',
    items: [
      { id: 'overview', labelKey: 'nav.overview', icon: Home },
      { id: 'agents', labelKey: 'nav.agents', icon: Bot },
      { id: 'terminals', labelKey: 'nav.terminals', icon: TerminalSquare },
      { id: 'chat', labelKey: 'nav.chat', icon: MessageSquare },
      { id: 'work', labelKey: 'nav.work', icon: PenLine },
      { id: 'missions', labelKey: 'nav.missions', icon: Workflow },
    ],
  },
  {
    id: 'history',
    titleKey: 'rail.group.history',
    items: [
      { id: 'outputs', labelKey: 'nav.outputs', icon: Images },
      { id: 'sessions', labelKey: 'nav.sessions', icon: History },
      { id: 'maestro', labelKey: 'nav.maestro', icon: Sparkles },
    ],
  },
  {
    id: 'system',
    titleKey: 'rail.group.system',
    items: [
      { id: 'resources', labelKey: 'nav.resources', icon: Gauge },
      { id: 'projects', labelKey: 'rail.projects', icon: LayoutGrid },
      { id: 'settings', labelKey: 'nav.settings', icon: Settings },
    ],
  },
];

/** Drops the places hidden by feature flags, and any group they leave empty. */
export function visibleRailGroups(isVisible: (id: RailSurface) => boolean): RailToolGroup[] {
  return RAIL_TOOL_GROUPS.map((group) => ({
    ...group,
    items: group.items.filter((item) => isVisible(item.id)),
  })).filter((group) => group.items.length > 0);
}

/** The menu entry of a surface, or undefined for one that has no entry. */
export function railToolFor(surface: string | undefined): RailTool | undefined {
  return RAIL_TOOL_GROUPS.flatMap((group) => group.items).find((item) => item.id === surface);
}
