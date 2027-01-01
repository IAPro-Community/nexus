import type { TFunction } from 'i18next';
import type { WorkspaceChatTurn } from '../../nexus/api';
import type { NexusConversationEvent } from '../conversation';
import { attachmentsOf } from './chatFiles';
import type { ChatAttachment } from '../../nexus/chatAttachments';

// A team is proposed only when the words ask for one: a verb of asking next to
// the team, or another agent named. Mentioning a team is not asking for it.
const TEAM_ASKED = [
  /\b(quero|queria|preciso de|use|usa|monte|monta|crie|cria|forme|chame|quiero|necesito|crea|arma|want|need|create|assemble|build)\s+(uma|um|un|una|a|an)?\s*(equipe|time de agentes|equipo|team)\b/,
  /\b(outro|outros|otro|otros|another|other)\s+(agente|agentes|agent|agents)\b/,
  /\be a outro\b|\by a otro\b|\band another\b/,
  /\b(orquestre|orquestra|orchestrate)\b.*\b(agentes|agents)\b/,
];

export function isTeamRequest(text: string): boolean {
  const normalized = text
    .toLowerCase()
    .normalize('NFD')
    .replace(/[\u0300-\u036f]/g, '');
  const work = /(analis|analy|revis|review|test|prueb|implement|pesquis|investig|explor)/;
  return work.test(normalized) && TEAM_ASKED.some((pattern) => pattern.test(normalized));
}

const TITLE_LENGTH = 60;

/** The first line of the first message names the conversation; it can be renamed. */
export function titleFrom(text: string): string {
  const line = [...(text.trim().split('\n')[0] ?? '').trim()];
  return line.length > TITLE_LENGTH
    ? `${line
        .slice(0, TITLE_LENGTH - 1)
        .join('')
        .trimEnd()}…`
    : line.join('');
}

function parsePayload(json: string | undefined): Record<string, unknown> {
  try {
    const parsed: unknown = JSON.parse(json || '{}');
    return parsed && typeof parsed === 'object' && !Array.isArray(parsed)
      ? (parsed as Record<string, unknown>)
      : {};
  } catch {
    return {};
  }
}

/** The server could not prove that the agent stopped. */
export const isStopUnconfirmed = (message: string) =>
  /did not confirm that it stopped/.test(message);

/** The Maestro step failed, so the message never reached an agent. */
export const isMaestroRefusal = (message: string) =>
  /^(maestro route: )?Maestro did not prepare this message/.test(message);

/** Server notes arrive in English with their kind; the screen says them in its language. */
function noteText(turn: WorkspaceChatTurn, t: TFunction): string {
  if (turn.kind === 'cancelled') {
    if (/budget/.test(turn.content)) return t('workspaceChat.noteTimeout');
    if (/interrupted/.test(turn.content)) return t('workspaceChat.noteInterrupted');
    return t('workspaceChat.noteCancelled');
  }
  if (turn.kind === 'error' && isStopUnconfirmed(turn.content)) {
    return t('workspaceChat.noteStopUnconfirmed');
  }
  if (turn.kind === 'error' && isMaestroRefusal(turn.content))
    return t('workspaceChat.noteMaestro');
  if (turn.kind === 'error') return t('workspaceChat.noteError', { detail: turn.content });
  return turn.content;
}

/** Files of each message, by turn id. */
export function filesByTurn(turns: readonly WorkspaceChatTurn[]): Map<string, ChatAttachment[]> {
  return new Map(
    turns
      .map((turn) => [turn.id, attachmentsOf(parsePayload(turn.payload_json))] as const)
      .filter(([, files]) => files.length > 0),
  );
}

export function turnsToEvents(
  turns: readonly WorkspaceChatTurn[],
  t: TFunction,
  providerName: (id: string) => string,
): NexusConversationEvent[] {
  return turns.map((turn) => {
    const { provider, model, duration_ms } = parsePayload(turn.payload_json);
    const kind = turn.role === 'USER' ? 'user' : turn.role === 'ASSISTANT' ? 'assistant' : 'system';
    return {
      id: turn.id,
      sessionId: turn.session_id,
      sequence: turn.sequence,
      kind,
      content: kind === 'system' ? noteText(turn, t) : turn.content,
      // Who answered is recorded by the server. The agent id means nothing to a reader.
      payload: {
        ...(typeof provider === 'string' && provider ? { provider: providerName(provider) } : {}),
        model,
        duration_ms,
      },
      createdAt: turn.created_at,
      status: 'complete' as const,
    };
  });
}
