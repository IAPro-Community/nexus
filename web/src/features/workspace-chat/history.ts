import type { NexusConversationEvent } from '../conversation';
import type { WorkspaceChatTurn } from './api';

export function workspaceChatEvents(
  turns: readonly WorkspaceChatTurn[],
): NexusConversationEvent[] {
  return turns.flatMap((turn) => {
    const base = { sessionId: turn.session_id };
    const events: NexusConversationEvent[] = [
      {
        ...base,
        id: `${turn.turn_id}:user`,
        sequence: turn.sequence * 3,
        kind: 'user',
        content: turn.prompt,
        createdAt: new Date(turn.created_at).toISOString(),
      },
    ];
    if (turn.response) {
      events.push({
        ...base,
        id: `${turn.turn_id}:assistant`,
        sequence: turn.sequence * 3 + 1,
        kind: 'assistant',
        content: turn.response,
        createdAt: new Date(turn.finished_at || turn.created_at).toISOString(),
        status: turn.outcome === 'completed' ? 'complete' : 'error',
      });
    }
    events.push({
      ...base,
      id: `${turn.turn_id}:status`,
      sequence: turn.sequence * 3 + 2,
      kind: turn.outcome === 'completed' ? 'status' : 'warning',
      content: [turn.provider, turn.account_id, turn.outcome, turn.stop_reason]
        .filter(Boolean)
        .join(' · '),
      createdAt: new Date(turn.finished_at || turn.created_at).toISOString(),
    });
    return events;
  });
}
