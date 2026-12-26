import { useCallback, useEffect, useRef, useState } from 'react';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { GitWorktree, Project } from '../../types';
import type { ProjectGit } from './projectRowModel';

/** Each read starts a few Git processes, so only some run at the same time. */
const PARALLEL_READS = 3;

export async function readProjectGit(project: Project): Promise<ProjectGit> {
  try {
    const result = await nexus.getProjectBranches(project.id);
    return {
      kind: 'ready',
      branch: result.current_branch || '',
      detached: Boolean(result.head_detached),
      changes: result.modified_count,
      worktrees: asArray<GitWorktree>(result.worktrees),
    };
  } catch {
    // The server only says that Git did not answer. Look at the folder for why.
    try {
      const folder = await nexus.inspectFS(project.canonical_path);
      if (!folder.exists) return { kind: 'missing' };
      return { kind: folder.is_git ? 'unread' : 'noGit' };
    } catch {
      return { kind: 'unread' };
    }
  }
}

/** Branch, changes and worktrees of every project; rows fill in as they arrive. */
export function useProjectsGit(projects: Project[]) {
  const [git, setGit] = useState<ReadonlyMap<string, ProjectGit>>(new Map());
  const generation = useRef(0);
  const latest = useRef(projects);
  latest.current = projects;
  const folders = projects.map((project) => `${project.id}\n${project.canonical_path}`).join('\n');

  const refresh = useCallback(async () => {
    const run = ++generation.current;
    const queue = [...latest.current];
    const worker = async () => {
      for (let next = queue.shift(); next; next = queue.shift()) {
        const { id } = next;
        const read = await readProjectGit(next);
        if (run !== generation.current) return;
        setGit((current) => new Map(current).set(id, read));
      }
    };
    await Promise.all(Array.from({ length: PARALLEL_READS }, worker));
  }, []);

  useEffect(() => {
    void refresh();
    return () => {
      generation.current += 1;
    };
  }, [folders, refresh]);

  return { git, refresh };
}
