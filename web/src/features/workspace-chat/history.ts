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
        status: turn.outcome === 'pending' ? 'running' : turn.outcome === 'completed' ? 'complete' : 'error',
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

/** Polling and paginated history can overlap. Preserve sequence order without
 * replacing a terminal result with an older pending snapshot. */
export function mergeWorkspaceChatTurns(
  current: readonly WorkspaceChatTurn[],
  incoming: readonly WorkspaceChatTurn[],
): WorkspaceChatTurn[] {
  const byId = new Map(current.map((turn) => [turn.turn_id, turn]));
  for (const turn of incoming) {
    const previous = byId.get(turn.turn_id);
    if (previous && turn.outcome === 'pending') {
      if (previous.outcome !== 'pending' || previous.response.length > turn.response.length) continue;
    }
    byId.set(turn.turn_id, turn);
  }
  return [...byId.values()].sort((a, b) => a.sequence - b.sequence);
}
