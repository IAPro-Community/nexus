import { authedFetch } from './nexTransport';
import { nexConversationPath } from './nexV2Client';

export interface NexHistoryScope {
  projectId: string;
  conversationId: string;
}

interface SummaryItem {
  user_sequence: number;
  assistant_sequence: number;
  question: string;
  answer: string;
  source: 'configured_model' | 'nexus_snapshot';
  evidence_ids?: string[] | null;
  created_at: string;
}

export interface NexHistoryPreview {
  project_id: string;
  conversation_id: string;
  complete: boolean;
  external_sent: false;
  summary: SummaryItem[];
  context: { role: 'user' | 'assistant'; content: string }[];
  recovery: {
    enabled: boolean;
    points: { sequence: number; created_at: string; exchanges: number }[];
  };
}

function historyURL(scope: NexHistoryScope, operation: 'preview' | 'recovery' | 'import') {
  const params = new URLSearchParams({ project_id: scope.projectId, [operation]: 'true' });
  if (operation !== 'import') params.set('conversation_id', scope.conversationId);
  return nexConversationPath(operation === 'import' ? '' : scope.conversationId) + '?' + params;
}

export async function previewNexHistory(scope: NexHistoryScope, signal: AbortSignal) {
  const response = await authedFetch(historyURL(scope, 'preview'), { signal });
  if (!response.ok) throw new Error('history unavailable');
  const data = (await response.json()) as NexHistoryPreview;
  const limit = Number(response.headers.get('X-Nex-History-Exchanges') || 80);
  if (
    data?.project_id !== scope.projectId ||
    data.conversation_id !== scope.conversationId ||
    data.external_sent !== false ||
    typeof data.complete !== 'boolean' ||
    !Array.isArray(data.summary) ||
    !Array.isArray(data.context) ||
    !Array.isArray(data.recovery?.points) ||
    typeof data.recovery.enabled !== 'boolean' ||
    !Number.isInteger(limit) ||
    limit < 1 ||
    limit > 80 ||
    data.summary.length > limit ||
    data.context.length !== Math.min(8, data.summary.length * 2) ||
    data.recovery.points.length > 3 ||
    data.summary.some(
      (item) =>
        !Number.isSafeInteger(item?.user_sequence) ||
        !Number.isSafeInteger(item.assistant_sequence) ||
        !Number.isFinite(Date.parse(item.created_at)) ||
        typeof item.question !== 'string' ||
        typeof item.answer !== 'string' ||
        (item.evidence_ids != null &&
          (!Array.isArray(item.evidence_ids) ||
            item.evidence_ids.some((id) => typeof id !== 'string'))),
    ) ||
    data.recovery.points.some(
      (item) =>
        !Number.isSafeInteger(item?.sequence) ||
        !Number.isSafeInteger(item.exchanges) ||
        !Number.isFinite(Date.parse(item.created_at)),
    )
  )
    throw new Error('invalid history scope');
  const references = data.summary.slice(-data.context.length / 2);
  const context = data.context.map((turn, index) => {
    const item = references[Math.floor(index / 2)];
    if (
      !item ||
      turn?.role !== (index % 2 ? 'assistant' : 'user') ||
      typeof turn.content !== 'string'
    )
      throw new Error('invalid history context');
    return {
      ...turn,
      sequence: turn.role === 'user' ? item.user_sequence : item.assistant_sequence,
    };
  });
  return { ...data, limit, context };
}

export async function readNexBackup(file: File, projectId: string, limit: number) {
  if (file.size > 10 * 1024 * 1024) throw new Error('oversized backup');
  const data: unknown = JSON.parse(await file.text());
  if (
    !data ||
    typeof data !== 'object' ||
    !('project_id' in data) ||
    data.project_id !== projectId ||
    !('version' in data) ||
    data.version !== 1 ||
    !('persisted' in data) ||
    data.persisted !== true ||
    !('checksum_sha256' in data) ||
    typeof data.checksum_sha256 !== 'string' ||
    !/^[a-f0-9]{64}$/.test(data.checksum_sha256) ||
    !('turns' in data) ||
    !Array.isArray(data.turns) ||
    !data.turns.length ||
    data.turns.length % 2 ||
    data.turns.length > limit * 2
  )
    throw new Error('invalid backup');
  return { data, exchanges: data.turns.length / 2 };
}

type HistoryAction =
  | { operation: 'enable' | 'disable' }
  | { operation: 'restore'; title: string; sequence: number }
  | { operation: 'import'; title: string; backup: unknown };

export async function changeNexHistory(scope: NexHistoryScope, action: HistoryAction) {
  const importing = action.operation === 'import';
  const body = importing ? { title: action.title, backup: action.backup } : action;
  const response = await authedFetch(historyURL(scope, importing ? 'import' : 'recovery'), {
    method: 'POST',
    includeJson: true,
    retryAuth: false,
    body: JSON.stringify({ ...body, confirmed: true }),
  });
  if (!response.ok) throw new Error('recovery failed');
  const result = (await response.json()) as { conversation_id?: string; enabled?: boolean };
  if (importing || action.operation === 'restore') {
    if (!result?.conversation_id || result.conversation_id === scope.conversationId)
      throw new Error('missing restored conversation');
    return result.conversation_id;
  }
  if (result?.enabled !== (action.operation === 'enable')) throw new Error('unchanged policy');
  return null;
}
