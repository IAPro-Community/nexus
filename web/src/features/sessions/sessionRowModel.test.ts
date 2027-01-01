import { describe, expect, it } from 'vitest';
import type { AgentDetail, RuntimeGeneration, RuntimeSession } from '../../types';
import {
  filterSessions,
  formatDuration,
  sessionDuration,
  sessionFailed,
  sessionOriginKey,
  sessionRows,
} from './sessionRowModel';

const generation = (over: Partial<RuntimeGeneration>): RuntimeGeneration => ({
  id: 'g1',
  agent_id: 'a1',
  revision_id: 'r1',
  runtime_id: 'rt1',
  provider: 'codex',
  profile: 'work',
  provider_session: 'conv-1',
  continuity: 'NEW_SESSION',
  started_at: '2026-01-01T10:00:00Z',
  stopped_at: '2026-01-01T10:30:00Z',
  state: 'STOPPED',
  ...over,
});
const detail = (
  generations: RuntimeGeneration[] | null,
  config: Record<string, unknown> | string = { provider: 'codex', profile: 'work' },
  id = 'a1',
) =>
  ({
    agent: { id, name: `Agent ${id}`, current_revision_id: 'r1' },
    generations,
    revisions: [
      { id: 'r0', config: '{"continuity_policy":"new_session"}' },
      { id: 'r1', config: typeof config === 'string' ? config : JSON.stringify(config) },
    ],
  }) as unknown as AgentDetail;
const runtime = (over: Partial<RuntimeSession>) =>
  ({ runtime_id: 'rt1', state: 'RUNNING', ...over }) as RuntimeSession;
const action = (...args: Parameters<typeof detail>) => sessionRows([detail(...args)], [])[0].action;

describe('session rows', () => {
  it('trusts the registry, not the stored state, to call a session active', () => {
    const crashed = generation({ state: 'RUNNING', stopped_at: undefined });
    expect(sessionRows([detail([crashed])], [])[0]).toMatchObject({ live: false });
    expect(sessionRows([detail([crashed])], [runtime({ state: 'STALE' })])[0].live).toBe(false);
    for (const state of ['RUNNING', 'DETACHED', 'WAITING'] as const)
      expect(sessionRows([detail([crashed])], [runtime({ state })])[0]).toMatchObject({
        live: true,
        action: 'open',
      });
    expect(sessionDuration(sessionRows([detail([crashed])], [])[0])).toBeNull();
  });

  it('does not call a session the person stopped a failure', () => {
    const failed = (over: Partial<RuntimeGeneration>) =>
      sessionFailed(sessionRows([detail([generation(over)])], [runtime({ state: 'FAILED' })])[0]);
    expect(failed({})).toBe(false);
    expect(failed({ stopped_at: undefined })).toBe(true);
  });

  it('offers to resume only what the server would try to resume', () => {
    expect(action([generation({})])).toBe('continue');
    expect(action([generation({ provider_session: '' })])).toBe('new');
    expect(action([generation({ profile: 'other' })])).toBe('new');
    expect(
      action([generation({})], {
        provider: 'codex',
        profile: 'work',
        continuity_policy: 'new_session',
      }),
    ).toBe('new');
    expect(action([generation({})], 'not json')).toBe('new');
    expect(action([generation({})], 'null')).toBe('new');
  });

  it('gives an action only to the last session, and none while another runs', () => {
    const old = generation({ id: 'old', runtime_id: 'rt0', started_at: '2025-12-01T00:00:00Z' });
    const last = generation({ id: 'last' });
    const ended = sessionRows([detail([old, last])], []);
    expect(ended.map((row) => [row.id, row.action])).toEqual([
      ['last', 'continue'],
      ['old', null],
    ]);
    const live = sessionRows([detail([old, last])], [runtime({})]);
    expect(live.map((row) => row.action)).toEqual(['open', null]);
  });

  it('counts a reattached runtime once', () => {
    const rows = sessionRows(
      [detail([generation({}), generation({ id: 'g2', started_at: '2026-01-02T00:00:00Z' })])],
      [runtime({})],
    );
    expect(rows.filter((row) => row.live).map((row) => row.id)).toEqual(['g2']);
  });

  it('puts whoever waits first, then the active ones, then the newest', () => {
    const rows = sessionRows(
      [
        detail([generation({ id: 'ended' })], {}, 'a1'),
        detail([generation({ id: 'active', runtime_id: 'rt2' })], {}, 'a2'),
        detail([generation({ id: 'waiting', runtime_id: 'rt3' })], {}, 'a3'),
      ],
      [
        runtime({ runtime_id: 'rt2' }),
        runtime({
          runtime_id: 'rt3',
          state: 'APPROVAL',
          attention_kind: 'needs_user',
          attention_context: 'Continue?',
          prompt_kind: 'yn',
        }),
      ],
    );
    expect(rows.map((row) => row.id)).toEqual(['waiting', 'active', 'ended']);
  });

  it('accepts null lists and filters by state and text', () => {
    expect(sessionRows([detail(null)], [])).toEqual([]);
    const rows = sessionRows([detail([generation({})])], []);
    expect(filterSessions(rows, 'live', '')).toHaveLength(0);
    expect(filterSessions(rows, 'ended', ' CONV-1 ')).toHaveLength(1);
    expect(filterSessions(rows, 'all', 'claude')).toHaveLength(0);
  });

  it('states resumes the provider did not confirm as such', () => {
    const origin = (continuity: string) =>
      sessionOriginKey(sessionRows([detail([generation({ continuity })])], [])[0]);
    expect(origin('NATIVE_RESUME_VERIFIED')).toBe('sessions.origin.resumed');
    expect(origin('NATIVE_RESUME_UNVERIFIED')).toBe('sessions.origin.resumedUnverified');
    expect(origin('NEW_SESSION')).toBeNull();
  });

  it('formats short and long durations', () => {
    expect(formatDuration(12_000, 'en')).toBe('12 sec');
    expect(formatDuration(30 * 60_000, 'en')).toBe('30 min');
    expect(formatDuration(90 * 60_000, 'en')).toBe('1.5 hr');
  });
});
