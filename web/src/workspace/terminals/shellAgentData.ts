import { foregroundAgent } from '../../shared/runtimeAgent';
import type { RuntimeSession } from '../../types';
import type { WorkspaceSurface } from '../model';
import { shouldMarkUnread, surfaceTitleFromAgent } from '../surfaceAttention';

const KEYS = [
  'typedAgent',
  'typedLogin',
  'typedOffer',
  'hasAttention',
  'unreadAttention',
  'attentionKind',
  'attentionFingerprint',
] as const;

/**
 * What a plain terminal shows about the agent typed into it. Returns the new
 * data, or null when nothing changed. The terminal keeps its own title.
 */
export function shellAgentData(
  surface: WorkspaceSurface,
  runtime: RuntimeSession | undefined,
  focused: boolean,
  providersWithAccount: ReadonlySet<string> = new Set(),
): Record<string, string> | null {
  const agent = foregroundAgent(runtime);
  const current = surface.data ?? {};
  const next: Record<string, string> = { ...current };
  for (const key of KEYS) delete next[key];
  if (agent) {
    const shown = surfaceTitleFromAgent('', runtime);
    const unread =
      !focused &&
      shown.hasAttention &&
      (current.unreadAttention === 'true' ||
        shouldMarkUnread({
          previousFingerprint: current.attentionFingerprint,
          nextFingerprint: shown.fingerprint,
          hasAttention: shown.hasAttention,
          surfaceFocused: focused,
          attentionKind: shown.attentionKind,
        }));
    next.typedAgent = agent.provider_id;
    next.typedLogin = agent.login;
    if (agent.login === 'computer' && providersWithAccount.has(agent.provider_id)) {
      next.typedOffer = 'true';
    }
    if (shown.hasAttention) next.hasAttention = 'true';
    if (unread) next.unreadAttention = 'true';
    if (shown.attentionKind) next.attentionKind = shown.attentionKind;
    if (shown.fingerprint) next.attentionFingerprint = shown.fingerprint;
  }
  return KEYS.some((key) => (current[key] ?? '') !== (next[key] ?? '')) ? next : null;
}
