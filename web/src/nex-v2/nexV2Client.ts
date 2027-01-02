import { isDesktopApp as isDesktopShell } from '../platform/wailsHost';
import { isNexAnswer, isNexReplySource, isNexSequence, readNexReplyStream } from './nexReplyStream';
import type {
  AutoConfigureIntelligencePayload,
  NexV2ChatRecovery,
  NexV2ChatResponse,
  NexV2CostConfirmation,
  NexV2ChatSetupAssistance,
  NexV2ChatErrorCode,
  NexV2ActionReceipt,
  NexV2ChatTurn,
  NexV2PersonalMemoryEntry,
} from './nexV2Types';
import { authedFetch } from './nexTransport';
import { asSafeArray } from './nexPresenceClient';
export * from './nexPresenceClient';

function browserTimeZone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC';
  } catch {
    return 'UTC';
  }
}

// Legacy Cores ignore conversation_id. A named operation must fail on those
// Cores even if one replaced a compatible Core after we loaded the thread list.
export function nexConversationPath(conversationId: string) {
  return conversationId ? '/api/v1/nex/threads/conversation' : '/api/v1/nex/conversation';
}

function conversationURL(projectId: string, conversationId: string) {
  const q =
    projectId || conversationId
      ? '?' + new URLSearchParams({ project_id: projectId, conversation_id: conversationId })
      : '';
  return nexConversationPath(conversationId) + q;
}

// An empty transcript is authoritative. A failed read must leave any
// previously displayed conversation intact, especially after an edit conflict.
export async function loadNexV2Conversation(
  projectId = '',
  conversationId = '',
): Promise<NexV2ChatTurn[] | null> {
  try {
    const res = await authedFetch(conversationURL(projectId, conversationId));
    if (res.status !== 200) return null;
    const payload = (await res.json()) as {
      turns?: NexV2ChatTurn[] | null;
      persisted?: boolean;
    } | null;
    if (
      !payload ||
      (payload.persisted !== undefined && payload.persisted !== true) ||
      (payload.turns !== null && !Array.isArray(payload.turns))
    )
      return null;
    const turns = asSafeArray(payload.turns);
    if (turns.length % 2 !== 0) return null;
    const history: NexV2ChatTurn[] = [];
    let previousSequence = 0;
    for (const [index, turn] of turns.entries()) {
      if (
        turn?.role !== (index % 2 === 0 ? 'user' : 'assistant') ||
        !isNexAnswer(turn.content) ||
        !isNexSequence(turn.sequence) ||
        turn.sequence <= previousSequence ||
        (turn.source !== undefined && !isNexReplySource(turn.source)) ||
        (turn.evidence_ids != null &&
          (!Array.isArray(turn.evidence_ids) ||
            !turn.evidence_ids.every((id) => typeof id === 'string')))
      )
        return null;
      previousSequence = turn.sequence;
      // Historical text cannot restore a live proposal or recovery action.
      history.push({
        role: turn.role,
        sequence: turn.sequence,
        content: turn.content,
        source: turn.source,
        created_at: typeof turn.created_at === 'string' ? turn.created_at : undefined,
        evidence_ids: turn.evidence_ids ?? undefined,
      });
    }
    return history;
  } catch {
    return null;
  }
}

export async function clearNexV2Conversation(
  projectId = '',
  conversationId = '',
): Promise<boolean> {
  try {
    const res = await authedFetch(conversationURL(projectId, conversationId), {
      method: 'DELETE',
      retryAuth: false,
    });
    if (res.status !== 200) return false;
    const result = (await res.json()) as { status?: string } | null;
    return result?.status === 'deleted';
  } catch {
    return false;
  }
}

export async function loadNexV2Memories(): Promise<NexV2PersonalMemoryEntry[]> {
  try {
    const res = await authedFetch('/api/v1/nex/memory');
    if (!res.ok) return [];
    const payload = (await res.json()) as { entries?: NexV2PersonalMemoryEntry[] };
    return asSafeArray(payload.entries);
  } catch {
    return [];
  }
}

export async function saveNexV2Memory(
  key: string,
  value: string,
): Promise<NexV2PersonalMemoryEntry | null> {
  try {
    const res = await authedFetch('/api/v1/nex/memory', {
      method: 'POST',
      includeJson: true,
      body: JSON.stringify({ key, value, provenance: 'user_explicit' }),
    });
    if (!res.ok) return null;
    const payload = (await res.json()) as { entry?: NexV2PersonalMemoryEntry };
    return payload.entry ?? null;
  } catch {
    return null;
  }
}

export async function deleteNexV2Memory(id: string): Promise<boolean> {
  try {
    const res = await authedFetch(`/api/v1/nex/memory?id=${encodeURIComponent(id)}`, {
      method: 'DELETE',
    });
    return res.ok;
  } catch {
    return false;
  }
}

export function newNexRequestId(): string {
  if (globalThis.crypto?.randomUUID) return globalThis.crypto.randomUUID();
  if (!globalThis.crypto?.getRandomValues) return '';
  return Array.from(globalThis.crypto.getRandomValues(new Uint8Array(16)), (byte) =>
    byte.toString(16).padStart(2, '0'),
  ).join('');
}

function validNexRequestId(value: string) {
  const bytes = new TextEncoder().encode(value);
  return (
    bytes.length >= 8 &&
    bytes.length <= 128 &&
    value === value.trim() &&
    !bytes.some((byte) => byte < 32 || byte === 127)
  );
}

function nexHistoryRetention(
  res: Response,
  persist: boolean,
): Pick<NexV2ChatResponse, 'historyExchanges'> {
  const value = persist ? res.headers?.get('X-Nex-History-Exchanges') : null;
  if (!value || !/^[1-9][0-9]?$/.test(value) || Number(value) > 80) return {};
  return { historyExchanges: Number(value) };
}

// A recovery action can reconcile a saved request, but cannot infer from
// missing history that a second provider call is safe.
export async function reconcileNexReply(
  projectId: string,
  requestId: string,
  conversationId = '',
  signal?: AbortSignal,
): Promise<NexV2ChatResponse | null> {
  try {
    if (signal?.aborted || !validNexRequestId(requestId)) return null;
    const params = new URLSearchParams({
      project_id: projectId,
      request_id: requestId,
      conversation_id: conversationId,
    });
    const res = await authedFetch(nexConversationPath(conversationId) + '?' + params, {
      signal,
      retryAuth: false,
    });
    if (res.status !== 200) return null;
    const data = (await res.json()) as Record<string, unknown>;
    if (
      signal?.aborted ||
      data.status !== 'completed' ||
      !isNexAnswer(data.answer) ||
      !isNexSequence(data.user_sequence)
    )
      return null;
    return {
      answer: data.answer,
      source: 'stored',
      user_sequence: data.user_sequence,
      ...nexHistoryRetention(res, true),
    };
  } catch {
    return null;
  }
}

// Filtering individual turns can leave an interrupted question paired with
// an unrelated response. Only retain adjacent, completed temporary exchanges.
function temporaryChatHistory(history: NexV2ChatTurn[]) {
  const turns: NexV2ChatTurn[] = [];
  for (let i = history.length - 1; i > 0 && turns.length < 8; i--) {
    const user = history[i - 1];
    const assistant = history[i];
    if (user.role !== 'user' || assistant.role !== 'assistant') continue;
    if (
      user.sequence !== undefined ||
      assistant.sequence !== undefined ||
      user.incomplete ||
      assistant.incomplete ||
      !user.content.trim() ||
      !assistant.content.trim() ||
      assistant.recovery ||
      assistant.setup_assistance ||
      assistant.errorCode ||
      (assistant.source !== undefined &&
        assistant.source !== 'nexus_snapshot' &&
        assistant.source !== 'configured_model')
    )
      continue;
    turns.unshift(user, assistant);
  }
  return turns.map(({ role, content, evidence_ids }) => ({ role, content, evidence_ids }));
}

const writingEndpoint = '/api/v1/nex/writing';
const writingBinding = /^[a-f0-9]{64}$/i;

function parseCostEstimate(raw: unknown) {
  if (!raw || typeof raw !== 'object') return;
  const {
    provider,
    profile = '',
    model,
    samples,
    source,
    fallback,
    estimated_microusd: microUSD,
  } = raw as Record<string, unknown>;
  if (
    typeof provider !== 'string' ||
    !provider.trim() ||
    provider.length > 128 ||
    typeof profile !== 'string' ||
    profile.length > 256 ||
    typeof fallback !== 'boolean' ||
    (fallback && !profile.trim()) ||
    (model !== undefined && (typeof model !== 'string' || model.length > 256))
  )
    return;
  const identity = { provider, profile, model, fallback };
  if (source === 'unknown' && microUSD === undefined && samples === 0)
    return { ...identity, samples, microUSD: undefined };
  if (
    source === 'provider_history' &&
    typeof microUSD === 'number' &&
    Number.isSafeInteger(microUSD) &&
    microUSD > 0 &&
    typeof samples === 'number' &&
    Number.isSafeInteger(samples) &&
    samples > 0 &&
    profile.trim() &&
    model?.trim()
  )
    return { ...identity, microUSD, samples };
}

// Never present consent from a generic budget refusal or an incomplete quote.
function parseCostConfirmation(body: {
  cost_estimate?: unknown;
  cost_confirmation?: unknown;
}): NexV2CostConfirmation | undefined {
  const estimate = parseCostEstimate(body.cost_estimate);
  const approval = body.cost_confirmation as Record<string, unknown> | undefined;
  if (!estimate?.fallback || !approval) return;
  const { token, expires_at } = approval;
  const expiresAt = typeof expires_at === 'string' ? Date.parse(expires_at) : NaN;
  if (
    typeof token !== 'string' ||
    !/^[A-Za-z0-9_-]{26,128}$/.test(token) ||
    !Number.isFinite(expiresAt) ||
    expiresAt <= Date.now()
  )
    return;
  const { provider, profile, model, samples, microUSD } = estimate;
  return { provider, profile, model, samples, microUSD, expiresAt, token };
}

// The preview has no text parameter. An older Core must never receive the
// draft via a general chat endpoint, even if it ignores unknown JSON fields.
export async function previewNexWriting(
  projectId: string,
  signal: AbortSignal,
  priorBinding?: string,
) {
  try {
    const response = await authedFetch(writingEndpoint, {
      method: 'POST',
      includeJson: true,
      retryAuth: false,
      signal,
      redirect: 'error',
      body: JSON.stringify({
        project_id: projectId,
        cost_preview: true,
        writing_binding: priorBinding,
      }),
    });
    if (response.status === 409) return 'changed' as const;
    if (response.status === 503) {
      const failure = (await response.json()) as { error?: unknown } | null;
      if (failure?.error === 'writing_isolation_unavailable')
        return 'isolationUnavailable' as const;
    }
    if (response.status !== 200) return;
    const payload = (await response.json()) as {
      error?: unknown;
      cost_estimate?: unknown;
      writing_destination?: unknown;
      writing_binding?: unknown;
    } | null;
    if (payload?.error) return;
    const estimate = parseCostEstimate(payload?.cost_estimate);
    const destination = payload?.writing_destination;
    const binding = payload?.writing_binding;
    if (
      !estimate ||
      typeof destination !== 'string' ||
      !destination.trim() ||
      typeof binding !== 'string' ||
      !writingBinding.test(binding)
    )
      return;
    return { ...estimate, destination, binding };
  } catch {
    return;
  }
}

export async function sendNexV2Chat(
  message: string,
  history: NexV2ChatTurn[],
  projectId?: string,
  options: {
    persist?: boolean;
    replaceSequence?: number;
    costConfirmationToken?: string;
    writing?: { provider: string; profile: string; model?: string; binding: string };
    conversationId?: string;
    onProgress?: (answer: string) => void;
    requestId?: string;
    language?: string;
    signal?: AbortSignal;
  } = {},
): Promise<NexV2ChatResponse & { offline?: boolean; aborted?: boolean }> {
  const persist = options.persist ?? false;
  const cancelled = { answer: '', aborted: true, source: 'unavailable' };
  if (options.signal?.aborted) return cancelled;
  if (
    options.writing &&
    (persist ||
      !options.writing.provider.trim() ||
      !writingBinding.test(options.writing.binding) ||
      !message.startsWith('[NEX-WRITING]\n'))
  ) {
    return { answer: '', source: 'unavailable', errorCode: 'invalid_request' };
  }
  const requestId = persist ? (options.requestId ?? newNexRequestId()) : '';
  if (persist && !validNexRequestId(requestId)) {
    return { answer: '', source: 'unavailable', errorCode: 'invalid_request' };
  }
  const resolveUncertain = async (answer = '') => {
    const saved =
      persist && !options.signal?.aborted
        ? await reconcileNexReply(
            projectId ?? '',
            requestId,
            options.conversationId,
            options.signal,
          )
        : null;
    if (saved) return saved;
    if (options.signal?.aborted && !answer) return cancelled;
    return { answer, incomplete: true, source: 'unavailable' };
  };
  try {
    const endpoint = options.writing
      ? writingEndpoint
      : persist && options.conversationId
        ? '/api/v1/nex/threads/assistant'
        : '/api/v1/nex/assistant';
    const res = await authedFetch(endpoint, {
      method: 'POST',
      retryAuth: false,
      redirect: options.writing ? 'error' : undefined,
      includeJson: true,
      extraHeaders: options.onProgress
        ? { Accept: 'application/x-ndjson, application/json' }
        : undefined,
      signal: options.signal,
      body: JSON.stringify({
        project_id: projectId ?? '',
        message,
        language: options.language,
        time_zone: browserTimeZone(),
        // A saved conversation is read by the server from its own store.
        history: persist || options.writing ? [] : temporaryChatHistory(history),
        writing_provider: options.writing?.provider,
        writing_binding: options.writing?.binding,
        writing_profile: options.writing?.profile,
        writing_model: options.writing ? (options.writing.model ?? '') : undefined,
        include_project_context: false,
        persist,
        request_id: persist ? requestId : undefined,
        conversation_id: persist ? options.conversationId : undefined,
        replace_user_sequence: persist ? options.replaceSequence : undefined,
        cost_confirmation_token: options.costConfirmationToken,
      }),
    });
    if (
      res.ok &&
      res.headers?.get('Content-Type')?.toLowerCase().includes('application/x-ndjson')
    ) {
      if (!res.body) return resolveUncertain();
      const reply = await readNexReplyStream(
        res.body,
        options.onProgress ?? (() => undefined),
        options.signal,
      );
      if (reply.errorCode) return reply;
      if (
        res.status !== 200 ||
        reply.incomplete ||
        (persist && !isNexSequence(reply.user_sequence))
      ) {
        return resolveUncertain(reply.answer);
      }
      return { ...reply, ...nexHistoryRetention(res, persist) };
    }
    const body = ((await res.json().catch(() => null)) ?? {}) as {
      answer?: string;
      provider?: string;
      error?: string;
      detail?: string;
      source?: string;
      evidence_ids?: string[];
      user_sequence?: number;
      proposal?: NexV2ChatResponse['proposal'];
      setup_assistance?: NexV2ChatSetupAssistance;
      cost_confirmation?: unknown;
      cost_estimate?: unknown;
    };
    if (options.signal?.aborted) return cancelled;
    if (!res.ok) {
      const detail = typeof body.detail === 'string' ? body.detail : '';
      const error = typeof body.error === 'string' ? body.error : '';
      if (res.status === 503 && (detail || body.setup_assistance)) {
        return {
          answer: detail,
          source: 'unavailable',
          setup_assistance: body.setup_assistance,
        };
      }
      if (res.status >= 400 && res.status < 500 && res.status !== 401 && res.status !== 403) {
        return {
          answer: '',
          source: 'unavailable',
          retryAfter: res.status === 429 ? Number(res.headers?.get('Retry-After')) : undefined,
          errorCode: classifyNexChatError(res.status, error || detail),
          costConfirmation:
            res.status === 402 &&
            error === 'spend_confirmation_required' &&
            !options.costConfirmationToken
              ? parseCostConfirmation(body)
              : undefined,
        };
      }
      const kind: NexV2ChatRecovery['kind'] =
        res.status === 401 || res.status === 403 ? 'auth_required' : 'core_error';
      return {
        answer: detail || error,
        source: 'unavailable',
        offline: true,
        recovery: {
          kind,
          status: res.status,
          detail: detail || error,
          command: kind === 'auth_required' ? 'nexus web open' : 'nexus web',
          canStartCore: isDesktopShell(),
        },
      };
    }
    if (
      res.status !== 200 ||
      !isNexAnswer(body.answer) ||
      !isNexReplySource(body.source) ||
      body.error
    ) {
      return resolveUncertain();
    }
    if (persist && !isNexSequence(body.user_sequence)) return resolveUncertain(body.answer);
    return {
      answer: body.answer,
      ...nexHistoryRetention(res, persist),
      evidence_ids:
        body.source === 'nexus_snapshot' &&
        Array.isArray(body.evidence_ids) &&
        body.evidence_ids.every((id) => typeof id === 'string')
          ? body.evidence_ids
          : undefined,
      user_sequence: persist ? body.user_sequence : undefined,
      source: body.source,
      provider: typeof body.provider === 'string' ? body.provider : undefined,
      // Only a Core navigation proposal may expose a confirmation action.
      proposal:
        body.source === 'nexus_snapshot' &&
        body.proposal?.requires_confirmation === true &&
        typeof body.proposal.target === 'string' &&
        typeof body.proposal.title === 'string' &&
        typeof body.proposal.description === 'string'
          ? body.proposal
          : undefined,
    };
  } catch (err) {
    if (options.signal?.aborted || (err instanceof DOMException && err.name === 'AbortError')) {
      return cancelled;
    }
    // A network failure can happen after the Core committed the turn.
    if (persist) {
      const saved = await reconcileNexReply(
        projectId ?? '',
        requestId,
        options.conversationId,
        options.signal,
      );
      if (saved) return saved;
      if (options.signal?.aborted) return cancelled;
    }
    return {
      answer: '',
      offline: true,
      source: 'unavailable',
      recovery: {
        kind: 'core_offline',
        command: 'nexus web',
        canStartCore: isDesktopShell(),
      },
    };
  }
}

function classifyNexChatError(status: number, detail: string): NexV2ChatErrorCode {
  const normalized = detail.trim().toLowerCase();
  if (status === 402 && normalized === 'paid_fallback_denied') return 'paid_fallback_denied';
  if (status === 402 && normalized === 'spend_cap_exceeded') return 'spend_cap_exceeded';
  if (status === 402 && normalized === 'spend_confirmation_required')
    return 'spend_confirmation_required';
  if (status === 413 || normalized.includes('limits exceeded')) return 'request_limits';
  if (normalized.includes('conversation history')) return 'invalid_history';
  if (normalized.includes('project not found')) return 'project_missing';
  if (status === 409 || normalized.includes('request id conflict')) return 'request_conflict';
  if (status === 429) return 'rate_limited';
  if (status === 400 && normalized.includes('invalid nex request')) return 'invalid_request';
  return 'request_rejected';
}

export async function autoConfigureNexIntelligence(
  payload: AutoConfigureIntelligencePayload,
): Promise<{ ok: boolean; error?: string }> {
  try {
    const res = await authedFetch('/api/v1/nex/intelligence/auto-configure', {
      method: 'POST',
      includeJson: true,
      body: JSON.stringify(payload),
    });
    if (res.ok) {
      return { ok: true };
    }
    const body = (await res.json().catch(() => ({}))) as { detail?: string; error?: string };
    return { ok: false, error: body.detail || body.error || `HTTP ${res.status}` };
  } catch (err) {
    return { ok: false, error: err instanceof Error ? err.message : 'network error' };
  }
}

export async function loadNexV2Receipts(): Promise<NexV2ActionReceipt[]> {
  try {
    const res = await authedFetch('/api/v1/nex/actions');
    if (!res.ok) return [];
    const payload = (await res.json()) as { receipts?: NexV2ActionReceipt[] };
    return asSafeArray(payload.receipts);
  } catch {
    return [];
  }
}

// Runs one allowlisted action through propose -> explicit confirm. The server
// executes through the canonical owner and returns the audited receipt.
export async function runNexV2Action(
  actionId: string,
  params: Record<string, string> = {},
  approved = true,
): Promise<NexV2ActionReceipt | null> {
  try {
    const proposeRes = await authedFetch('/api/v1/nex/actions/propose', {
      method: 'POST',
      includeJson: true,
      body: JSON.stringify({ action_id: actionId, params }),
    });
    if (!proposeRes.ok) return null;
    const proposed = (await proposeRes.json()) as { receipt?: NexV2ActionReceipt };
    if (!proposed.receipt) return null;
    const confirmRes = await authedFetch('/api/v1/nex/actions/confirm', {
      method: 'POST',
      includeJson: true,
      body: JSON.stringify({ receipt_id: proposed.receipt.receipt_id, approved }),
    });
    if (!confirmRes.ok) return proposed.receipt;
    const done = (await confirmRes.json()) as { receipt?: NexV2ActionReceipt };
    return done.receipt ?? proposed.receipt;
  } catch {
    return null;
  }
}

export interface NexThread {
  conversation_id: string;
  title: string;
  archived: boolean;
}

export async function nexProjectChoices() {
  const res = await authedFetch('/api/v1/projects');
  if (!res.ok) throw new Error('Projects unavailable');
  const projects = (await res.json()) as { id: string; name: string }[];
  return asSafeArray(projects).map(({ id, name }) => ({ id, name }));
}

export async function nexThreads(projectId: string, search: string) {
  const params = new URLSearchParams({ project_id: projectId, list: 'true', q: search });
  const res = await authedFetch('/api/v1/nex/conversation?' + params);
  if (!res.ok) throw new Error('Conversation list unavailable');
  const data = (await res.json()) as { conversations?: NexThread[] | null };
  if (data?.conversations !== null && !Array.isArray(data?.conversations))
    throw new Error('Conversation list unavailable');
  return asSafeArray(data.conversations);
}

export async function changeNexThread(
  projectId: string,
  id: string,
  operation: 'create' | 'rename' | 'archive' | 'restore' | 'delete' | 'export',
  title: string,
) {
  const conversationId = operation === 'create' ? '' : id;
  const params = new URLSearchParams({ project_id: projectId, conversation_id: conversationId });
  if (operation === 'export') params.set('export', 'true');
  const res = await authedFetch(
    nexConversationPath(conversationId) + '?' + params,
    operation === 'export'
      ? {}
      : {
          method: 'POST',
          retryAuth: false,
          includeJson: true,
          body: JSON.stringify({ operation, title }),
        },
  );
  if (res.status !== 200) throw new Error('Conversation operation failed');
  if (operation === 'export') {
    if (
      !res.headers.get('Content-Disposition')?.startsWith('attachment;') ||
      !res.headers.get('Content-Type')?.startsWith('application/json')
    )
      throw new Error('Invalid conversation export');
    const url = URL.createObjectURL(await res.blob());
    const link = document.createElement('a');
    link.download = 'nex-conversation.json';
    link.href = url;
    link.click();
    window.setTimeout(() => URL.revokeObjectURL(url), 30000);
    return id;
  }
  const result = (await res.json()) as { conversation_id: string };
  if (
    typeof result?.conversation_id !== 'string' ||
    !result.conversation_id ||
    (operation !== 'create' && result.conversation_id !== id)
  )
    throw new Error('Invalid conversation response');
  return result.conversation_id;
}
