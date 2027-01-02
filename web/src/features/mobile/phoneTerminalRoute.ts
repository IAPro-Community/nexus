import type { ParsedRoute } from '../../app/routes';
import { currentRuntimeForAgent } from '../../app/runtimeAgentMapping';
import { isLiveRuntimeState } from '../../nexus/agentTerminalModel';
import type { RuntimeSession } from '../../types';

export type PhoneTerminalTarget =
  | { kind: 'runtime'; runtimeId: string }
  | { kind: 'empty' }
  /** Not a terminal, or an agent that must be started first. */
  | null;

/** Small route-local identity fallback for a terminal missing from live lists. */
export interface PhoneTerminalFallback {
  runtimeId: string;
  projectId: string;
  projectName: string;
  title: string;
  providerId?: string;
  state?: string;
  needsYou?: boolean;
}

const isLive = (runtime: RuntimeSession) =>
  isLiveRuntimeState(runtime.state) || runtime.state === 'DETACHED';

/** Which terminal the address shows on a phone. */
export function phoneTerminalTarget(
  route: ParsedRoute,
  runtimes: RuntimeSession[],
  preferred: string[],
  /** A browser is the open panel: it has no other place on a narrow screen. */
  browserOpen = false,
): PhoneTerminalTarget {
  if (route.kind !== 'project') return null;
  if (route.surface === 'agents' && route.subId && route.action !== 'config') {
    const runtime = currentRuntimeForAgent(runtimes, route.subId);
    return runtime ? { kind: 'runtime', runtimeId: runtime.runtime_id } : null;
  }
  if (route.surface !== 'terminals') return null;
  if (route.subId) {
    const runtime = runtimes.find((entry) => entry.runtime_id === route.subId);
    // An old link, such as a notification, follows the agent to its current run.
    const current =
      runtime && !isLive(runtime) ? currentRuntimeForAgent(runtimes, runtime.agent_id) : undefined;
    return { kind: 'runtime', runtimeId: current?.runtime_id ?? route.subId };
  }
  if (browserOpen) return null;
  const live = new Set(runtimes.filter(isLive).map((runtime) => runtime.runtime_id));
  const runtimeId = preferred.find((id) => live.has(id)) ?? [...live][0];
  return runtimeId ? { kind: 'runtime', runtimeId } : { kind: 'empty' };
}

const LAST_TERMINAL_KEY = 'iapro:nexus:mobile-terminal:v1';

export function rememberPhoneTerminal(runtimeId: string): void {
  try {
    window.localStorage.setItem(LAST_TERMINAL_KEY, runtimeId);
  } catch {
    // Private mode: the Terminal tab opens the first one in the list.
  }
}

export function lastPhoneTerminal(): string {
  try {
    return window.localStorage.getItem(LAST_TERMINAL_KEY) ?? '';
  } catch {
    return '';
  }
}
