import type { AgentSummary, FinishedAgent } from '../../nexus/api';
import { asArray } from '../../lib/safeArray';
import type { RuntimeSession } from '../../types';

const SEEN_KEY = 'iapro:nexus:finished-seen:v1';

/**
 * The list hides agents typed into a Nexus terminal, but they notify and count
 * on the app icon. While one waits it must also be here, or the icon says "1"
 * and the list says that nobody waits.
 */
export function withWaitingAgents(
  runtimes: RuntimeSession[],
  summary: AgentSummary | null,
): RuntimeSession[] {
  const listed = new Set(runtimes.map((runtime) => runtime.runtime_id));
  const missing = asArray<RuntimeSession>(summary?.waiting).filter(
    (runtime) => !listed.has(runtime.runtime_id),
  );
  return missing.length ? [...runtimes, ...missing] : runtimes;
}

export function unseenFinished(summary: AgentSummary | null, seen: string[]): FinishedAgent[] {
  return asArray<FinishedAgent>(summary?.finished).filter((item) => !seen.includes(item.key));
}

/** Which ends this phone already showed: opened or dismissed here. */
export function readSeenFinished(): string[] {
  try {
    const stored: unknown = JSON.parse(window.localStorage.getItem(SEEN_KEY) || '[]');
    return Array.isArray(stored) ? stored.filter((key) => typeof key === 'string') : [];
  } catch {
    return [];
  }
}

export function writeSeenFinished(keys: string[]): void {
  try {
    window.localStorage.setItem(SEEN_KEY, JSON.stringify(keys));
  } catch {
    // Private mode: it is remembered until the page closes.
  }
}
