import { shouldAttachWebSocketQueryToken } from '../lib/networkHost';

export type TerminalRole = 'CONTROL' | 'VIEW_ONLY';

/** Browser WebSocket.close accepts 1000 or application codes in the 3000–4999 range. */
export const TERMINAL_CLIENT_CLOSE_CODE = 4001;

/** Hard stop after this many failed reconnects so the UI is not stuck on "connecting". */
export const TERMINAL_MAX_RECONNECT_ATTEMPTS = 5;
/** A blocked WebSocket handshake must never leave CONNECTING indefinitely. */
export const TERMINAL_CONNECT_TIMEOUT_MS = 30000;
/** Ambiguous initial-prompt writes surface recovery without an automatic retry. */
export const TERMINAL_INITIAL_PROMPT_ACK_TIMEOUT_MS = 10000;

export function agentTerminalWebSocketURL(
  protocol: string,
  host: string,
  agentId: string,
  runtimeId?: string,
  token?: string,
): string {
  const wsProto = protocol === 'https:' || protocol === 'wss:' ? 'wss:' : 'ws:';
  const base = `${wsProto}//${host}/api/v1/agents/${encodeURIComponent(agentId)}/terminal`;
  const params = new URLSearchParams();
  // Opening takes no keyboard: it is asked for when the person types.
  params.set('mode', 'view');
  const trimmedRuntime = (runtimeId || '').trim();
  if (trimmedRuntime) params.set('runtime_id', trimmedRuntime);
  const trimmedToken = (token || '').trim();
  // Loopback only; tunnel and private --remote authenticate via HttpOnly cookie.
  if (trimmedToken && shouldAttachWebSocketQueryToken(host)) {
    params.set('token', trimmedToken);
  }
  const qs = params.toString();
  return qs ? `${base}?${qs}` : base;
}

export function normalizeTerminalRole(role: unknown): TerminalRole {
  return role === 'CONTROL' ? 'CONTROL' : 'VIEW_ONLY';
}

/** Terminal input is enabled only while an explicit writer lease is held. */
export function terminalInputEnabled(role: TerminalRole): boolean {
  return role === 'CONTROL';
}

/** Match a promotion completion to the preserved prompt it is allowed to clear. */
export function promotionMatchesRecovery(
  promotionId: string,
  recoverableId: string,
  activeId: string,
  activePrompt: string,
  recoverablePrompt: string,
): boolean {
  if (!recoverablePrompt) return true;
  const normalizedActivePrompt = activePrompt.trim();
  const normalizedRecoverablePrompt = recoverablePrompt.trim();
  if (recoverableId) return promotionId === recoverableId;
  if (promotionId && activeId) {
    return promotionId === activeId && normalizedActivePrompt === normalizedRecoverablePrompt;
  }
  if (promotionId) return false;
  return normalizedActivePrompt !== '' && normalizedActivePrompt === normalizedRecoverablePrompt;
}

export function shouldClearInitialPromptRecoveryOnAck(
  promptId: string,
  recoverablePromptId: string,
  followsConfirmedAdmissionCancellation: boolean,
): boolean {
  return (
    Boolean(promptId) && promptId === recoverablePromptId && !followsConfirmedAdmissionCancellation
  );
}

export function shouldRenewInitialPromptAckTimeout(
  promotionRole: string,
  promotionId: string,
  initialPromptId: string,
): boolean {
  return (
    promotionRole.toUpperCase() === 'STARTING' &&
    initialPromptId.trim() !== '' &&
    promotionId === initialPromptId.trim()
  );
}

/** A settled Mission outcome proves delivery of its matching initial prompt. */
export function isInitialPromptAcceptedOutcome(
  promotionRole: string,
  promotionId: string,
  initialPromptId: string,
): boolean {
  const role = promotionRole.toUpperCase();
  const promptId = initialPromptId.trim();
  return (
    (role === 'PROMOTED' || role === 'FALLBACK') &&
    promptId !== '' &&
    promotionId.trim() === promptId
  );
}

export function terminalReconnectDelay(attempt: number): number {
  const safeAttempt = Number.isFinite(attempt) ? Math.max(0, Math.floor(attempt)) : 0;
  return Math.min(3000, 250 * 2 ** safeAttempt);
}

export function normalizeInitialPrompt(prompt?: string): string {
  const value = (prompt || '').trim();
  return value ? `${value}\n` : '';
}

export type InitialPromptReceipt = 'pending' | 'acknowledged' | 'discarded';

export interface TerminalMissionRecovery {
  id: string;
  prompt: string;
  noticeKey: string;
}

function terminalMissionRecoveryKey(scope: string): string {
  return `iapro:nexus:terminal-mission-recovery:v1:${encodeURIComponent(scope)}`;
}

/** Keep a blocked or cancelled prompt across reloads in this tab only. */
export function readTerminalMissionRecovery(scope: string): TerminalMissionRecovery | null {
  if (!scope || typeof window === 'undefined') return null;
  try {
    const raw = window.sessionStorage.getItem(terminalMissionRecoveryKey(scope));
    if (!raw) return null;
    const value: unknown = JSON.parse(raw);
    if (!value || typeof value !== 'object') return null;
    const recovery = value as Partial<TerminalMissionRecovery>;
    if (
      typeof recovery.id !== 'string' ||
      typeof recovery.prompt !== 'string' ||
      !recovery.prompt ||
      typeof recovery.noticeKey !== 'string'
    ) {
      return null;
    }
    return {
      id: recovery.id,
      prompt: recovery.prompt,
      noticeKey: recovery.noticeKey,
    };
  } catch {
    return null;
  }
}

export function writeTerminalMissionRecovery(
  scope: string,
  recovery: TerminalMissionRecovery,
): void {
  if (!scope || !recovery.prompt || typeof window === 'undefined') return;
  try {
    window.sessionStorage.setItem(terminalMissionRecoveryKey(scope), JSON.stringify(recovery));
  } catch {
    // Session storage can be unavailable in private or embedded browser contexts.
  }
}

export function clearTerminalMissionRecovery(scope: string, expectedId?: string): void {
  if (!scope || typeof window === 'undefined') return;
  try {
    const key = terminalMissionRecoveryKey(scope);
    if (expectedId) {
      const current = readTerminalMissionRecovery(scope);
      if (current && current.id !== expectedId) return;
    }
    window.sessionStorage.removeItem(key);
  } catch {
    // Session storage can be unavailable in private or embedded browser contexts.
  }
}

function initialPromptReceiptKey(agentId: string, promptId: string): string {
  return `iapro:nexus:terminal-initial-prompt:v1:${encodeURIComponent(agentId)}:${encodeURIComponent(promptId)}`;
}

/** Receipts store IDs only, never prompt text, and survive reloads and sibling tabs. */
export function readInitialPromptReceipt(
  agentId: string,
  promptId: string,
): InitialPromptReceipt | null {
  if (!agentId || !promptId || typeof window === 'undefined') return null;
  try {
    const value = window.localStorage.getItem(initialPromptReceiptKey(agentId, promptId));
    return value === 'pending' || value === 'acknowledged' || value === 'discarded' ? value : null;
  } catch {
    return null;
  }
}

export function writeInitialPromptReceipt(
  agentId: string,
  promptId: string,
  receipt: InitialPromptReceipt,
): void {
  if (!agentId || !promptId || typeof window === 'undefined') return;
  try {
    window.localStorage.setItem(initialPromptReceiptKey(agentId, promptId), receipt);
  } catch {
    // Storage can be unavailable in private or embedded browser contexts.
  }
}

/** Fatal attach failures should stop the reconnect loop and surface a clear message. */
export function isFatalTerminalAttachError(message: string): boolean {
  const lower = (message || '').toLowerCase();
  return (
    lower.includes('no active runtime') ||
    lower.includes('runtime not found') ||
    lower.includes('runtime host is not running') ||
    lower.includes('no longer responding') ||
    lower.includes('is not live') ||
    lower.includes('authentication required') ||
    lower.includes('invalid origin')
  );
}

export function nextBoundRuntimeId(current: string, incoming?: string, preferred?: string): string {
  const pref = (preferred || '').trim();
  const cur = (current || '').trim();
  const next = (incoming || '').trim();
  // Preferred only wins when the host already selected it as the live incoming runtime.
  if (pref && pref === next) return pref;
  if (!next) return cur;
  if (!cur) return next;
  // Sticky: keep the bound generation. Polls may briefly list a sibling/stale runtime.
  return cur;
}

export function shouldAttemptAgentTerminalAttach(
  runtimeAvailable: boolean,
  explicitlyStarted: boolean,
): boolean {
  return runtimeAvailable || explicitlyStarted;
}

export function closeTerminalClientSide(socket: Pick<WebSocket, 'close'>, reason: string): void {
  socket.close(TERMINAL_CLIENT_CLOSE_CODE, reason);
}

export function isLiveRuntimeState(state?: string): boolean {
  switch ((state || '').toUpperCase()) {
    case 'RUNNING':
    case 'STARTING':
    case 'HANDOFF':
    case 'WAITING':
    case 'APPROVAL':
      return true;
    default:
      return false;
  }
}

/** Transport loss never relaunches a runtime; recovery is an explicit action. */
export function shouldAutoRecoverAgentTerminal(openedOnce: boolean, lastError?: string): boolean {
  void openedOnce;
  void lastError;
  return false;
}

export type TerminalAttachFailure =
  | { kind: 'runtime_incompatible' }
  | { kind: 'fatal_with_detail'; detail: string }
  | { kind: 'with_detail'; detail: string }
  | { kind: 'generic' };

/** Classifies an attach failure so the UI translates the hint at render time. */
export function terminalAttachFailure(detail?: string, code?: string): TerminalAttachFailure {
  if (code === 'RUNTIME_ATTACH_INCOMPATIBLE') {
    return { kind: 'runtime_incompatible' };
  }
  const trimmed = (detail || '').trim();
  if (trimmed && isFatalTerminalAttachError(trimmed)) {
    return { kind: 'fatal_with_detail', detail: trimmed };
  }
  if (trimmed) return { kind: 'with_detail', detail: trimmed };
  return { kind: 'generic' };
}

export function shouldShowTerminalRecoverOverlay(input: {
  connection: 'CONNECTING' | 'CONNECTED' | 'DISCONNECTED' | 'ERROR';
  recovering: boolean;
  connectingForMs?: number;
}): boolean {
  void input.connectingForMs;
  if (input.recovering) return true;
  if (input.connection === 'ERROR' || input.connection === 'DISCONNECTED') return true;
  // CONNECTING alone is not a recover failure — use a light status, not the fullscreen overlay.
  return false;
}

/** Parse Gate-4 runtime_changed payload for the new generation id. */
export function parseRuntimeChangedId(data: unknown): string {
  if (data == null) return '';
  let record: unknown = data;
  if (typeof data === 'string') {
    const trimmed = data.trim();
    if (!trimmed) return '';
    try {
      record = JSON.parse(trimmed) as unknown;
    } catch {
      return '';
    }
  }
  if (!record || typeof record !== 'object') return '';
  const payload = record as { new_runtime_id?: unknown; newRuntimeId?: unknown };
  const fromSnake = typeof payload.new_runtime_id === 'string' ? payload.new_runtime_id.trim() : '';
  if (fromSnake) return fromSnake;
  return typeof payload.newRuntimeId === 'string' ? payload.newRuntimeId.trim() : '';
}

/** Recover refused because the runtime is healthy — reconnect, do not stop+start. */
export function isRecoverAlreadyAlive(message: string): boolean {
  return (message || '').toLowerCase().includes('already alive');
}

/** Start/Recover needs an explicit provider allocation first. */
export function isRequiredResourceSelection(message: string): boolean {
  return (message || '').toLowerCase().includes('required_resource_selection');
}

/** Whether a recover failure should fall through to StartAgent. */
export function shouldFallbackRecoverToStart(message: string): boolean {
  const lower = (message || '').toLowerCase();
  if (isRecoverAlreadyAlive(lower)) return false;
  if (isRequiredResourceSelection(lower)) return false;
  return (
    lower.includes('no recoverable runtime') ||
    lower.includes('use startagent') ||
    lower.includes('agent is stopped') ||
    lower.includes('host did not accept') ||
    lower.includes('no longer responding') ||
    lower.includes('runtime not found') ||
    lower.includes('not live')
  );
}

/** Extract runtime_id from Recover/Start API shapes used by the terminal overlay. */
export function runtimeIdFromRecoverResult(result: unknown): string {
  if (!result || typeof result !== 'object') return '';
  const record = result as { runtime_id?: unknown; runtime?: { runtime_id?: unknown } };
  const direct = typeof record.runtime_id === 'string' ? record.runtime_id.trim() : '';
  if (direct) return direct;
  const nested =
    record.runtime && typeof record.runtime.runtime_id === 'string'
      ? record.runtime.runtime_id.trim()
      : '';
  return nested;
}

const HANDLED_PROMOTION_PREFIX = 'nexus:terminal:handled-promotion:';
const MAX_HANDLED_PROMOTIONS = 24;

export function hasHandledAgentPromotion(
  agentId: string,
  outcomeKey: string,
  memory: Set<string>,
): boolean {
  if (!outcomeKey) return false;
  if (memory.has(outcomeKey)) return true;
  if (!agentId) return false;
  try {
    const raw = window.sessionStorage.getItem(HANDLED_PROMOTION_PREFIX + agentId);
    if (!raw) return false;
    const parsed = JSON.parse(raw) as unknown;
    if (!Array.isArray(parsed)) return false;
    for (const item of parsed) {
      if (typeof item === 'string' && item) memory.add(item);
    }
    return memory.has(outcomeKey);
  } catch {
    return false;
  }
}

export function markHandledAgentPromotion(
  agentId: string,
  outcomeKey: string,
  memory: Set<string>,
): void {
  if (!outcomeKey) return;
  memory.add(outcomeKey);
  const bounded = Array.from(memory).slice(-MAX_HANDLED_PROMOTIONS);
  memory.clear();
  for (const item of bounded) memory.add(item);
  if (!agentId) return;
  try {
    window.sessionStorage.setItem(HANDLED_PROMOTION_PREFIX + agentId, JSON.stringify(bounded));
  } catch {
    // Session storage can be unavailable in sandboxed frames.
  }
}
