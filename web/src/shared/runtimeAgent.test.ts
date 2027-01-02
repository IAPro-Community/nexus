import { describe, expect, it } from 'vitest';
import type { RuntimeSession } from '../types';
import {
  agentLabel,
  agentProvider,
  foregroundAgent,
  isPlainShell,
  typedAgentTitle,
} from './runtimeAgent';

const shell = { runtime_id: 'sh', provider_id: 'shell', state: 'RUNNING' } as RuntimeSession;
const typed = {
  ...shell,
  foreground_agent: {
    provider_id: 'claude',
    started_at: '2027-01-01T00:00:00Z',
    login: 'computer',
  },
} as RuntimeSession;

describe('agent typed into a terminal', () => {
  it('counts as an agent only while it runs', () => {
    expect(isPlainShell(shell)).toBe(true);
    expect(foregroundAgent(shell)).toBeUndefined();
    expect(isPlainShell(typed)).toBe(false);
    expect(typedAgentTitle(shell)).toBe('');
    expect(typedAgentTitle({ ...typed, title: 'Terminal 2' })).toBe('Claude · Terminal 2');
    expect(agentProvider(typed)).toBe('claude');
    expect(agentProvider({ ...shell, provider_id: undefined, provider: 'codex' })).toBe('codex');
  });

  it('names the service as people write it', () => {
    expect([agentLabel('claude'), agentLabel('codex'), agentLabel('agy')]).toEqual([
      'Claude',
      'Codex',
      'agy',
    ]);
  });
});
