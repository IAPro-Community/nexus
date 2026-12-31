import type { WorkspaceSurface } from '../workspace/model';

export type ProjectSurfaceKind =
  | 'projects'
  | 'overview'
  | 'work'
  | 'missions'
  | 'terminals'
  | 'agents'
  | 'outputs'
  | 'maestro'
  | 'sessions'
  | 'chat'
  | 'settings'
  | 'resources'
  | 'legacy-runtimes'
  | 'legacy-providers'
  | 'legacy-events';

const labels: Record<ProjectSurfaceKind, string> = {
  projects: 'Workspace Desktops',
  overview: 'Overview',
  work: 'Composer',
  missions: 'Flow',
  terminals: 'Terminals',
  agents: 'Agents',
  outputs: 'Outputs',
  maestro: 'Maestro',
  sessions: 'Sessions',
  chat: 'Chat',
  settings: 'Settings',
  resources: 'Resources',
  'legacy-runtimes': 'Runtime Control',
  'legacy-providers': 'Providers',
  'legacy-events': 'Events',
};

export function projectSurface(projectId: string, kind: ProjectSurfaceKind): WorkspaceSurface {
  const key =
    kind === 'projects'
      ? 'desktopsTitle'
      : kind === 'legacy-runtimes'
        ? 'runtimes'
        : kind === 'legacy-providers'
          ? 'providers'
          : kind === 'legacy-events'
            ? 'events'
            : kind;
  const titleKey = kind === 'projects' ? 'projectManager.desktopsTitle' : `nav.${key}`;
  const logicalKey = `project:${projectId}:${kind}`;
  return {
    id: logicalKey,
    viewId: `view:${logicalKey}`,
    logicalKey,
    type: kind,
    title: labels[kind],
    titleKey,
    closable: kind !== 'overview' && kind !== 'terminals',
    data: { projectId },
  };
}

export function isPtySurface(surface: WorkspaceSurface): boolean {
  return surface.type === 'terminal' || surface.type === 'project-shell';
}

export function isProductSurface(surface: WorkspaceSurface): boolean {
  return !isPtySurface(surface);
}

export function agentTerminalSurface(
  agentId: string,
  agentName: string,
  initialPrompt = '',
  runtimeId = '',
  projectId = '',
): WorkspaceSurface {
  const data: Record<string, string> = { agentId };
  if (initialPrompt) {
    data.initialPrompt = initialPrompt;
    data.initialPromptId = createInitialPromptId();
  }
  if (runtimeId) data.runtimeId = runtimeId;
  if (projectId) data.projectId = projectId;
  const logicalKey = `agent:${agentId}:terminal`;
  return {
    id: logicalKey,
    viewId: `view:${logicalKey}`,
    logicalKey,
    type: 'terminal',
    title: agentName,
    subtitle: 'Persistent Agent terminal',
    data,
    closable: true,
  };
}

let initialPromptSequence = 0;

function createInitialPromptId(): string {
  const randomId = globalThis.crypto?.randomUUID?.();
  if (randomId) return randomId;
  initialPromptSequence += 1;
  return `initial-prompt-${Date.now().toString(36)}-${initialPromptSequence.toString(36)}`;
}

export function withoutInitialPrompt(data: Record<string, string>): Record<string, string> {
  const next = { ...data };
  delete next.initialPrompt;
  delete next.initialPromptId;
  return next;
}

export function agentConfigSurface(agentId: string, agentName: string): WorkspaceSurface {
  const logicalKey = `agent:${agentId}:config`;
  return {
    id: logicalKey,
    viewId: `view:${logicalKey}`,
    logicalKey,
    type: 'agent-config',
    title: `${agentName} · Configure`,
    titleKey: 'workspace.configureAgent',
    titleParams: { name: agentName },
    data: { agentId },
    closable: true,
  };
}

export interface ProjectShellSurfaceOptions {
  slotId?: string;
  cwd?: string;
  startupCommand?: string;
}

export function projectShellSurface(
  projectId: string,
  runtimeId: string,
  title = 'Project Shell',
  options?: ProjectShellSurfaceOptions,
): WorkspaceSurface {
  const slotId = options?.slotId?.trim() || globalThis.crypto?.randomUUID?.() || runtimeId;
  const logicalKey = `shell-slot:${slotId}`;
  const data: Record<string, string> = { projectId, runtimeId, slotId };
  if (options?.cwd?.trim()) data.cwd = options.cwd.trim();
  if (options?.startupCommand?.trim()) data.startupCommand = options.startupCommand.trim();
  return {
    id: logicalKey,
    viewId: `view:${logicalKey}`,
    logicalKey,
    type: 'project-shell',
    title,
    subtitle: 'Project shell',
    data,
    closable: true,
  };
}

export function flowRunSurface(runId: string, title = 'Flow Run'): WorkspaceSurface {
  const logicalKey = `flow-run:${runId}`;
  return {
    id: logicalKey,
    viewId: `view:${logicalKey}`,
    logicalKey,
    type: 'flow-run',
    title,
    subtitle: 'Durable Flow execution',
    data: { runId },
    closable: true,
  };
}

/** Browser lives in the same window manager as terminals, with its own session identity. */
export function browserSurface(projectId: string): WorkspaceSurface {
  const browserId = crypto.randomUUID();
  const logicalKey = `browser:${projectId}:${browserId}`;
  return {
    id: logicalKey,
    viewId: `view:${logicalKey}`,
    logicalKey,
    type: 'browser',
    title: 'Browser',
    data: { projectId, initialUrl: 'http://localhost:3000' },
    closable: true,
  };
}

/** One review per project, beside its terminals. Opening it again focuses it. */
export function reviewSurface(projectId: string, title: string): WorkspaceSurface {
  const logicalKey = `review:${projectId}:changes`;
  return {
    id: logicalKey,
    viewId: `view:${logicalKey}`,
    logicalKey,
    type: 'review',
    title,
    data: { projectId },
    closable: true,
  };
}

/** Presentation-only predicate; a browser or a review is never a PTY runtime. */
export function isWorkspaceWindowSurface(surface: WorkspaceSurface): boolean {
  return isPtySurface(surface) || surface.type === 'browser' || surface.type === 'review';
}
