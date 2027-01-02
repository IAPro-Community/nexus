import { describe, expect, it } from 'vitest';
import type { Agent, ChangeCollisionsReport, Project, RuntimeSession } from '../../types';
import {
  agentsInFolder,
  projectActivity,
  searchProjects,
  worktreeChanges,
  type ProjectGit,
} from './projectRowModel';

const runtime = (over: Partial<RuntimeSession>) =>
  ({ project_id: 'a', state: 'RUNNING', ...over }) as RuntimeSession;

describe('project rows', () => {
  it('counts only live sessions of the project', () => {
    const runtimes = [
      runtime({
        runtime_id: '1',
        attention_kind: 'needs_user',
        attention_context: 'Continue?',
        prompt_kind: 'yn',
      }),
      runtime({ runtime_id: '2', attention_kind: 'working', attention_source: 'SIGNALLED' }),
      // Words read on the screen do not make anyone "working".
      runtime({ runtime_id: '6', attention_kind: 'working', attention_source: 'INFERRED' }),
      runtime({
        runtime_id: '3',
        attention_kind: 'needs_user',
        attention_context: 'Continue?',
        prompt_kind: 'yn',
        state: 'STOPPED',
      }),
      runtime({
        runtime_id: '4',
        attention_kind: 'needs_user',
        attention_context: 'Continue?',
        prompt_kind: 'yn',
        project_id: 'b',
      }),
      // Running alone does not prove that anyone is working.
      runtime({ runtime_id: '5' }),
    ];
    expect(projectActivity('a', runtimes)).toEqual({ waiting: 1, working: 1 });
  });

  it('finds a project by name, folder or the branch that was read', () => {
    const projects = [
      { id: 'a', name: 'Portal', canonical_path: '/w/portal' },
      { id: 'b', name: 'Docs', canonical_path: '/w/site' },
    ] as Project[];
    const git = new Map<string, ProjectGit>([
      ['b', { kind: 'ready', branch: 'release/2', detached: false, changes: 0, worktrees: [] }],
    ]);
    const ids = (query: string) => searchProjects(projects, query, git).map((item) => item.id);
    expect(ids('PORTAL')).toEqual(['a']);
    expect(ids('site')).toEqual(['b']);
    expect(ids('release')).toEqual(['b']);
    expect(ids('  ')).toEqual(['a', 'b']);
  });

  it('never presents an unread worktree as clean', () => {
    const report = {
      worktrees: [{ path: '/a', changed_files: ['x', 'y'] }],
      scan_errors: [{ path: '/b', reason: 'timeout' }],
    } as ChangeCollisionsReport;
    expect(worktreeChanges(report, '/a')).toBe(2);
    expect(worktreeChanges(report, '/b')).toBeNull();
    expect(worktreeChanges(report, '/c')).toBe(0);
    expect(worktreeChanges(null, '/a')).toBeNull();
    const partial = { ...report, scan_errors: [{ path: '*', reason: 'more than 16' }] };
    expect(worktreeChanges(partial, '/c')).toBeNull();
  });

  it('names the agents working inside a folder', () => {
    const agents = [
      { id: '1', name: 'Backend' },
      { id: '2', name: 'Docs' },
    ] as Agent[];
    const runtimes = [
      runtime({ agent_id: '1', workspace: '/wt/a' }),
      runtime({ agent_id: '2', workspace: '/wt/a', state: 'STOPPED' }),
    ];
    expect(agentsInFolder('/wt/a', agents, runtimes)).toEqual(['Backend']);
  });
});
