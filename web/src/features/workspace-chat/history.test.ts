import { describe, expect, it } from 'vitest';
import { mergeWorkspaceChatTurns, workspaceChatEvents } from './history';
import type { WorkspaceChatTurn } from './api';

const turn: WorkspaceChatTurn = {
  sequence: 1,
  session_id: 'chat',
  turn_id: 'turn',
  provider: 'opencode',
  account_id: 'account',
  runtime_id: 'runtime',
  native_session_id: 'native',
  prompt: 'Review',
  response: 'Result',
  outcome: 'completed',
  stop_reason: 'end_turn',
  created_at: 100,
  finished_at: 200,
};

describe('workspace chat history projection', () => {
  it('preserves native outcome and account provenance', () => {
    const events = workspaceChatEvents([turn]);
    expect(events.map((event) => event.kind)).toEqual(['user', 'assistant', 'status']);
    expect(events[2].content).toContain('account');
    expect(events[1].status).toBe('complete');
  });

  it('does not invent a model reply or completion for an unresolved turn', () => {
    const events = workspaceChatEvents([
      { ...turn, response: '', outcome: 'unverified', stop_reason: '' },
    ]);
    expect(events.map((event) => event.kind)).toEqual(['user', 'warning']);
    expect(events[1].content).toContain('unverified');
  });
});

describe('workspace chat history merge', () => {
  it('deduplicates paginated history and preserves native order', () => {
    const second: WorkspaceChatTurn = { ...turn, turn_id: 'turn-2', sequence: 2 };
    expect(mergeWorkspaceChatTurns([second], [turn, second])).toEqual([turn, second]);
  });

  it('does not replace terminal evidence with stale pending history', () => {
    const pending: WorkspaceChatTurn = {
      ...turn, outcome: 'pending', response: '', stop_reason: '', finished_at: 0,
    };
    expect(mergeWorkspaceChatTurns([turn], [pending])).toEqual([turn]);
    expect(mergeWorkspaceChatTurns([pending], [turn])).toEqual([turn]);
  });
});

describe('workspace chat provisional progress', () => {
  it('shows persisted pending text as running and ignores older snapshots', () => {
    const pending: WorkspaceChatTurn = {
      ...turn, outcome: 'pending', response: 'first line\n', stop_reason: '', finished_at: 0,
    };
    const old = { ...pending, response: '' };
    expect(workspaceChatEvents([pending])[1].status).toBe('running');
    expect(mergeWorkspaceChatTurns([pending], [old])).toEqual([pending]);
    const terminal: WorkspaceChatTurn = { ...turn, outcome: 'unverified', response: '', stop_reason: '' };
    expect(mergeWorkspaceChatTurns([pending], [terminal])).toEqual([terminal]);
  });
});
