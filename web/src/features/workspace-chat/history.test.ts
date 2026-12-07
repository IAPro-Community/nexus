import { describe, expect, it } from 'vitest';
import { workspaceChatEvents } from './history';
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
