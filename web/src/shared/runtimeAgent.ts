import type { ForegroundAgent, RuntimeSession } from '../types';

const LABELS: Readonly<Record<string, string>> = { claude: 'Claude', codex: 'Codex' };

/** The agent a person typed into this terminal, while it runs. */
export function foregroundAgent(runtime?: RuntimeSession | null): ForegroundAgent | undefined {
  return runtime?.foreground_agent?.provider_id ? runtime.foreground_agent : undefined;
}

/** Who works in this session: the typed agent, or what the session was started with. */
export function agentProvider(runtime: RuntimeSession): string {
  return foregroundAgent(runtime)?.provider_id || runtime.provider_id || runtime.provider || '';
}

/** A terminal with no agent in it: nothing to announce or to list among agents. */
export function isPlainShell(runtime: RuntimeSession): boolean {
  return agentProvider(runtime).toLowerCase() === 'shell';
}

/** "Claude · Terminal 2": who speaks and where. Empty without a typed agent. */
export function typedAgentTitle(runtime: RuntimeSession): string {
  const agent = foregroundAgent(runtime);
  return agent ? [agentLabel(agent.provider_id), runtime.title].filter(Boolean).join(' · ') : '';
}

export function agentLabel(provider: string): string {
  return LABELS[provider.toLowerCase()] ?? provider;
}
