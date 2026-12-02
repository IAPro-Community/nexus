import { describe, expect, it } from 'vitest';
import type { RuntimeSession } from '../../types';
import { groupAccountsInUse } from './accountsInUseModel';

const runtime = (overrides: Partial<RuntimeSession>): RuntimeSession =>
  ({
    runtime_id: 'r',
    workspace: '/w',
    pid: 1,
    host_pid: 1,
    state: 'RUNNING',
    control_level: 'TERMINAL',
    provider_id: 'codex',
    profile_id: 'work',
    labels: { 'nexus.scope': 'provider' },
    ...overrides,
  }) as RuntimeSession;

describe('groupAccountsInUse', () => {
  it('counts active provider-scoped runtimes per account and flags the ones waiting for the user', () => {
    const accounts = groupAccountsInUse([
      runtime({ runtime_id: '1' }),
      runtime({ runtime_id: '2', state: 'WAITING' }),
      runtime({ runtime_id: '3', provider_id: 'agy', profile_id: 'main' }),
    ]);
    expect(accounts).toEqual([
      { key: 'codex/work', provider: 'codex', profile: 'work', sessions: 2, needsUser: 1 },
      { key: 'agy/main', provider: 'agy', profile: 'main', sessions: 1, needsUser: 0 },
    ]);
  });

  it('ignores project work, stopped sessions and records without an account', () => {
    expect(
      groupAccountsInUse([
        runtime({ labels: { 'nexus.scope': 'project' } }),
        runtime({ project_id: 'p1' }),
        runtime({ agent_id: 'a1' }),
        runtime({ state: 'STOPPED' }),
        runtime({ labels: undefined }),
        runtime({ provider_id: '', provider: '' }),
      ]),
    ).toEqual([]);
  });

  it('survives null from the API', () => {
    expect(groupAccountsInUse(null)).toEqual([]);
    expect(groupAccountsInUse(undefined)).toEqual([]);
  });
});
