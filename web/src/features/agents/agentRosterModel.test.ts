import { describe, expect, it } from 'vitest';
import type { Agent, RuntimeSession } from '../../types';
import { byUrgency, countRoster, rosterRow, searchRoster } from './agentRosterModel';

const agent = (id: string, status = 'STOPPED') =>
  ({ id, name: `Agente ${id}`, role: 'developer', status }) as Agent;
const session = (agentId: string, extra: Partial<RuntimeSession> = {}) =>
  ({
    runtime_id: `rt-${agentId}`,
    agent_id: agentId,
    state: 'RUNNING',
    workspace: '/w/app',
    started_at: '2026-01-02T00:00:00Z',
    ...extra,
  }) as RuntimeSession;

describe('rosterRow', () => {
  it('does not call a started process working without evidence', () => {
    expect(rosterRow(agent('a', 'WORKING'), [session('a')])).toMatchObject({
      status: 'ACTIVE',
      bucket: 'active',
      action: 'stop',
    });
    expect(rosterRow(agent('a', 'WORKING'), [])).toMatchObject({
      status: 'ACTIVE',
      action: 'stop',
    });
    expect(
      rosterRow(agent('a', 'WORKING'), [
        session('a', { attention_kind: 'working', attention_source: 'SIGNALLED' }),
      ]).bucket,
    ).toBe('working');
  });

  it('does not infer status from the text of the current task', () => {
    const row = rosterRow(agent('a', 'WORKING'), [
      session('a', {
        attention_kind: 'working',
        attention_source: 'AUTHORITATIVE',
        last_task_summary: 'FAILED: still checking',
      }),
    ]);
    expect(row).toMatchObject({ bucket: 'working', status: 'WORKING' });
  });

  it('shows the pending question, and stops asking once it was answered', () => {
    const asking = session('a', {
      attention_kind: 'needs_user',
      prompt_kind: 'yn',
      attention_context: 'Posso aplicar?',
      attention_revision: 2,
      last_task_summary: 'Migração',
    });
    expect(rosterRow(agent('a', 'WORKING'), [asking])).toMatchObject({
      bucket: 'needsYou',
      task: 'Posso aplicar?',
      answered: false,
    });
    expect(
      rosterRow(agent('a', 'WORKING'), [{ ...asking, attention_submitted_revision: 2 }]),
    ).toMatchObject({ bucket: 'active', task: 'Migração', answered: true });
  });

  it('says a question read on the screen only seems to wait', () => {
    const question = {
      attention_kind: 'needs_user' as const,
      prompt_kind: 'yn' as const,
      attention_context: 'Posso aplicar?',
    };
    expect(
      rosterRow(agent('a'), [session('a', { ...question, attention_source: 'INFERRED' })]),
    ).toMatchObject({ bucket: 'needsYou', guessed: true });
    expect(
      rosterRow(agent('a'), [session('a', { ...question, attention_source: 'SIGNALLED' })]),
    ).toMatchObject({ bucket: 'needsYou', guessed: false });
  });

  it('keeps the account and folder of the last session of a stopped agent', () => {
    const old = session('a', { runtime_id: 'old', state: 'STOPPED' });
    const last = session('a', {
      runtime_id: 'last',
      state: 'STOPPED',
      started_at: '2026-01-03T00:00:00Z',
      last_task_summary: 'Feito ontem',
    });
    const row = rosterRow(agent('a'), [old, last, session('b')]);
    expect(row.runtime?.runtime_id).toBe('last');
    expect(row).toMatchObject({ bucket: 'stopped', action: 'start', task: '' });
  });

  it('offers recovery only for a recoverable agent and surfaces its limits', () => {
    expect(rosterRow(agent('a', 'RECOVERABLE'), [])).toMatchObject({
      bucket: 'problem',
      action: 'recover',
    });
    expect(rosterRow(agent('a', 'RATE_LIMITED'), [session('a')])).toMatchObject({
      bucket: 'problem',
      status: 'RATE_LIMITED',
      action: 'stop',
    });
  });

  it('counts a detached session as running', () => {
    expect(rosterRow(agent('a'), [session('a', { state: 'DETACHED' })])).toMatchObject({
      status: 'DETACHED',
      bucket: 'active',
      action: 'stop',
    });
  });
});

describe('roster list', () => {
  const rows = [
    rosterRow(agent('stopped'), []),
    rosterRow(agent('failed', 'FAILED'), []),
    rosterRow(agent('busy'), [session('busy', { attention_kind: 'working' })]),
    rosterRow(agent('asks'), [
      session('asks', {
        attention_kind: 'needs_user',
        prompt_kind: 'yn',
        attention_context: 'Qual banco?',
      }),
    ]),
  ];

  it('puts whoever waits for a person first', () => {
    expect(byUrgency(rows).map((row) => row.agent.id)).toEqual([
      'asks',
      'busy',
      'failed',
      'stopped',
    ]);
  });

  it('counts every agent exactly once', () => {
    const { all, ...buckets } = countRoster(rows);
    expect(all).toBe(4);
    expect(Object.values(buckets).reduce((sum, count) => sum + count, 0)).toBe(all);
  });

  it('searches by name, role and current task', () => {
    expect(searchRoster(rows, 'BANCO').map((row) => row.agent.id)).toEqual(['asks']);
    expect(searchRoster(rows, 'developer')).toHaveLength(4);
    expect(searchRoster(rows, '  ')).toBe(rows);
  });
});
