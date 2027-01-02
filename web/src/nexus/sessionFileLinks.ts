import type { Terminal } from 'xterm';
import { api } from '../api';
import { asArray } from '../lib/safeArray';
import type { GitDiffFile } from '../types';
import { nexus } from './api';
import { createChangedFileLinkProvider, type ChangedFiles } from './changedFileLinks';

export const OPEN_CITED_FILE = 'nexus:open-review-file';

export interface CitedFile {
  projectId: string;
  workspace: string;
  file: string;
}

export interface SessionRef {
  runtimeId: string;
  projectId?: string;
}

const FRESH_MS = 5_000;

/** Clicking a changed file in this session's output asks for its review. */
export function registerSessionFileLinks(term: Terminal, session: () => SessionRef) {
  let projectId = '';
  let read: Promise<ChangedFiles | null> | undefined;
  let at = 0;

  const changes = async (): Promise<ChangedFiles | null> => {
    const ref = session();
    if (!ref.runtimeId) return null;
    const { session: running } = await api.getRuntime(ref.runtimeId);
    projectId = ref.projectId || running.project_id || '';
    if (!projectId || !running.workspace) return null;
    const diff = await nexus.getProjectGitDiff(projectId, running.workspace, 'all');
    return {
      workspace: running.workspace,
      files: asArray<GitDiffFile>(diff.files).map((file) => file.path),
    };
  };

  return term.registerLinkProvider(
    createChangedFileLinkProvider(
      term,
      () => {
        // Moving the pointer asks often; one answer serves for a few seconds.
        if (!read || Date.now() - at > FRESH_MS) {
          at = Date.now();
          read = changes();
        }
        return read;
      },
      (workspace, file) =>
        window.dispatchEvent(
          new CustomEvent<CitedFile>(OPEN_CITED_FILE, { detail: { projectId, workspace, file } }),
        ),
    ),
  );
}
