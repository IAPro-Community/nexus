import { isLiveRuntimeState } from '../../nexus/agentTerminalModel';
import { asArray } from '../../lib/safeArray';
import { runtimeStatus, waitsForAnswer } from '../../shared/runtimeStatus';
import type {
  Agent,
  ChangeCollisionsReport,
  GitWorktree,
  Project,
  RuntimeSession,
} from '../../types';

/** What was read from the folder of a project. Nothing here is assumed. */
export type ProjectGit =
  | { kind: 'reading' | 'missing' | 'noGit' | 'unread' }
  | {
      kind: 'ready';
      branch: string;
      detached: boolean;
      changes: number;
      worktrees: GitWorktree[];
    };

/** Sessions of a project that wait for a person, or are known to be working. */
export function projectActivity(projectId: string, runtimes: RuntimeSession[]) {
  const live = runtimes.filter(
    (runtime) => runtime.project_id === projectId && isLiveRuntimeState(runtime.state),
  );
  return {
    waiting: live.filter(waitsForAnswer).length,
    working: live.filter((runtime) => runtimeStatus(runtime) === 'WORKING').length,
  };
}

export function searchProjects(
  projects: Project[],
  query: string,
  git: ReadonlyMap<string, ProjectGit>,
): Project[] {
  const needle = query.trim().toLowerCase();
  if (!needle) return projects;
  return projects.filter((project) => {
    const read = git.get(project.id);
    const branch = read?.kind === 'ready' ? read.branch : '';
    return [project.name || project.id, project.canonical_path, branch].some((value) =>
      (value || '').toLowerCase().includes(needle),
    );
  });
}

/**
 * Changed files of one worktree, or null when they could not be read. The scan
 * leaves out clean worktrees and lists the ones it failed to read; "*" means
 * that it stopped before the end.
 */
export function worktreeChanges(
  report: ChangeCollisionsReport | null,
  path: string,
): number | null {
  if (!report) return null;
  const found = asArray<ChangeCollisionsReport['worktrees'][number]>(report.worktrees).find(
    (worktree) => worktree.path === path,
  );
  if (found) return asArray(found.changed_files).length;
  const failed = (report.scan_errors ?? []).some(
    (error) => error.path === path || error.path === '*',
  );
  return failed ? null : 0;
}

/** Names of the agents with a live session inside this folder. */
export function agentsInFolder(path: string, agents: Agent[], runtimes: RuntimeSession[]) {
  const ids = new Set(
    runtimes
      .filter((runtime) => runtime.workspace === path && isLiveRuntimeState(runtime.state))
      .map((runtime) => runtime.agent_id),
  );
  return agents.filter((agent) => ids.has(agent.id)).map((agent) => agent.name || agent.id);
}
