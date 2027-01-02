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
    ...overrides,
  }) as RuntimeSession;

describe('groupAccountsInUse', () => {
  it('counts active sessions per account, from projects and plain terminals alike', () => {
    expect(
      groupAccountsInUse([
        runtime({ runtime_id: '1' }),
        runtime({
          runtime_id: '2',
          state: 'WAITING',
          attention_kind: 'needs_user',
          attention_context: 'Continue?',
          prompt_kind: 'yn',
          project_id: 'p1',
        }),
        runtime({ runtime_id: '3', provider_id: 'agy', profile_id: 'main' }),
      ]),
    ).toEqual({
      'codex/work': { sessions: 2, needsUser: 1 },
      'agy/main': { sessions: 1, needsUser: 0 },
    });
  });

  it('ignores stopped sessions and records without an account', () => {
    expect(
      groupAccountsInUse([
        runtime({ state: 'STOPPED' }),
        runtime({ provider_id: '', provider: '' }),
      ]),
    ).toEqual({});
  });

  it('survives null from the API', () => {
    expect(groupAccountsInUse(null)).toEqual({});
  });
});
