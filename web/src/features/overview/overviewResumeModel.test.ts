import { describe, expect, it } from 'vitest';
import {
  buildOverviewResume,
  countOverviewDecisions,
  ongoingWork,
  pendingDecisions,
} from './overviewResumeModel';
import type { Agent, MissionRun, Project, RuntimeSession } from '../../types';

const runtime = (overrides: Partial<RuntimeSession>): RuntimeSession => ({
  runtime_id: 'runtime',
  workspace: '/workspace',
  pid: 1,
  host_pid: 1,
  state: 'RUNNING',
  control_level: 'structured',
  control_endpoint: 'local',
  started_at: '2026-09-07T10:00:00Z',
  ...overrides,
});

const agent = (overrides: Partial<Agent>): Agent => ({
  id: 'agent',
  project_id: 'project',
  name: 'Agent',
  role: 'Developer',
  status: 'WORKING',
  continuity_status: 'LIVE_SAME_RUNTIME',
  created_at: '',
  updated_at: '',
  ...overrides,
});

describe('buildOverviewResume', () => {
  it('prioritizes user attention, then active, recoverable and recent work', () => {
    const result = buildOverviewResume(
      'project',
      [
        runtime({ runtime_id: 'recent', state: 'DETACHED', started_at: '2026-09-07T14:00:00Z' }),
        runtime({ runtime_id: 'active', state: 'RUNNING', started_at: '2026-09-07T13:00:00Z' }),
        runtime({
          runtime_id: 'needs',
          state: 'WAITING',
          attention_kind: 'needs_user',
          attention_context: 'Continue?',
          prompt_kind: 'yn',
          started_at: '2026-09-07T12:00:00Z',
        }),
        runtime({ runtime_id: 'failed', state: 'FAILED', started_at: '2026-09-07T11:00:00Z' }),
      ],
      [],
      '/workspace',
    );
    expect(result.map((item) => [item.runtime.runtime_id, item.lane])).toEqual([
      ['recent', 'recent'],
      ['active', 'active'],
      ['needs', 'needsYou'],
      ['failed', 'recoverable'],
    ]);
  });

  it('filters runtimes from another project and joins the owning agent', () => {
    const result = buildOverviewResume(
      'project',
      [
        runtime({ runtime_id: 'owned', agent_id: 'agent', project_id: 'project' }),
        runtime({ runtime_id: 'other', project_id: 'other' }),
      ],
      [agent({ id: 'agent' })],
      '/workspace',
    );
    expect(result).toHaveLength(1);
    expect(result[0].agent?.name).toBe('Agent');
  });

  it('resumes only verified legacy work and rejects ambiguous project prefixes', () => {
    const result = buildOverviewResume(
      'project',
      [
        runtime({ runtime_id: 'local' }),
        runtime({ runtime_id: 'sibling', workspace: '/workspace-old' }),
        runtime({ runtime_id: 'different-id', project_id: 'other' }),
        runtime({ runtime_id: 'same-name', agent_id: 'foreign', title: 'Agent' }),
        runtime({ runtime_id: 'known', agent_id: 'agent', workspace: '/worktree' }),
      ],
      [agent({}), agent({ id: 'foreign', project_id: 'other' })],
      '/workspace',
    );
    expect(result.map((item) => item.runtime.runtime_id)).toEqual(['local', 'known']);
    expect(result[0].agent).toBeUndefined();
    expect(result[1].agent?.id).toBe('agent');
  });
});

describe('what waits for the user', () => {
  const project = { id: 'project', canonical_path: '/workspace' } as Project;

  it('counts open questions and Flow stops of this project only', () => {
    const waiting = {
      attention_kind: 'needs_user',
      attention_context: 'Continue?',
      prompt_kind: 'yn',
      project_id: 'project',
    } as const;
    const runtimes = [
      runtime({ runtime_id: 'open', ...waiting, attention_revision: 3 }),
      runtime({
        runtime_id: 'answered',
        ...waiting,
        attention_revision: 3,
        attention_submitted_revision: 3,
      }),
      runtime({ runtime_id: 'dead', ...waiting, state: 'STOPPED' }),
      runtime({ runtime_id: 'elsewhere', ...waiting, project_id: 'other' }),
    ];
    const run = (id: string, projectId: string, resolved: boolean) =>
      ({ id, project_id: projectId, needs_human: { resolved } }) as MissionRun;
    const runs = [run('a', 'project', false), run('b', 'project', true), run('c', 'other', false)];
    expect(countOverviewDecisions(project, runtimes, [], runs)).toBe(2);

    const items = buildOverviewResume('project', runtimes, [], '/workspace');
    expect(pendingDecisions(items).map((item) => item.runtime.runtime_id)).toEqual(['open']);
    expect(ongoingWork(items).map((item) => item.runtime.runtime_id)).toEqual(['answered']);
  });
});
