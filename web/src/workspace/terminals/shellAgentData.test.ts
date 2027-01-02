import { describe, expect, it } from 'vitest';
import type { RuntimeSession } from '../../types';
import type { WorkspaceSurface } from '../model';
import { shellAgentData } from './shellAgentData';

const surface = (data: Record<string, string> = {}) =>
  ({
    id: 's',
    type: 'project-shell',
    title: 'Terminal 2',
    data: { runtimeId: 'r', ...data },
  }) as unknown as WorkspaceSurface;
const runtime = (over: Partial<RuntimeSession> = {}) =>
  ({
    runtime_id: 'r',
    provider_id: 'shell',
    state: 'RUNNING',
    foreground_agent: { provider_id: 'claude', started_at: 'x', login: 'computer' },
    ...over,
  }) as RuntimeSession;

describe('shellAgentData', () => {
  it('shows the agent without inventing a state', () => {
    const data = shellAgentData(surface(), runtime(), false);
    expect(data).toEqual({ runtimeId: 'r', typedAgent: 'claude', typedLogin: 'computer' });
    expect(shellAgentData(surface(data!), runtime(), false)).toBeNull();
  });

  it('offers an account only when Nexus has one and the agent uses the computer login', () => {
    const accounts = new Set(['claude']);
    expect(shellAgentData(surface(), runtime(), false, accounts)?.typedOffer).toBe('true');
    expect(shellAgentData(surface(), runtime(), false, new Set(['codex']))?.typedOffer).toBe(
      undefined,
    );
    const nexus = runtime({
      foreground_agent: { provider_id: 'claude', started_at: 'x', login: 'nexus' },
    });
    expect(shellAgentData(surface(), nexus, false, accounts)?.typedOffer).toBeUndefined();
  });

  it('marks a question as unread until the terminal is looked at', () => {
    const asking = runtime({
      state: 'WAITING',
      attention_kind: 'needs_user',
      attention_reason: 'APPROVAL',
      prompt_kind: 'native_status',
      attention_context: 'Posso apagar?',
      attention_source: 'SIGNALLED',
      attention_fingerprint: 'f',
      needs_you: true,
    });
    const data = shellAgentData(surface(), asking, false)!;
    expect(data).toMatchObject({ attentionKind: 'needs_user', unreadAttention: 'true' });
    expect(shellAgentData(surface(data), asking, false)).toBeNull();
    expect(shellAgentData(surface(data), asking, true)?.unreadAttention).toBeUndefined();
  });

  it('becomes a plain terminal again when the agent or the session ends', () => {
    const shown = shellAgentData(surface(), runtime(), false)!;
    const plain = { runtimeId: 'r' };
    expect(shellAgentData(surface(shown), runtime({ foreground_agent: undefined }), false)).toEqual(
      plain,
    );
    expect(shellAgentData(surface(shown), undefined, false)).toEqual(plain);
    expect(shellAgentData(surface(), runtime({ foreground_agent: undefined }), false)).toBeNull();
  });
});
