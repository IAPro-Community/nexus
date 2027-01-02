import { describe, expect, it, vi } from 'vitest';
import {
  TERMINAL_CLIENT_CLOSE_CODE,
  TERMINAL_CONNECT_TIMEOUT_MS,
  TERMINAL_INITIAL_PROMPT_ACK_TIMEOUT_MS,
  TERMINAL_MAX_RECONNECT_ATTEMPTS,
  agentTerminalWebSocketURL,
  closeTerminalClientSide,
  clearTerminalMissionRecovery,
  hasHandledAgentPromotion,
  isFatalTerminalAttachError,
  isInitialPromptAcceptedOutcome,
  isLiveRuntimeState,
  markHandledAgentPromotion,
  nextBoundRuntimeId,
  isRecoverAlreadyAlive,
  isRequiredResourceSelection,
  normalizeInitialPrompt,
  readInitialPromptReceipt,
  readTerminalMissionRecovery,
  normalizeTerminalRole,
  runtimeIdFromRecoverResult,
  shouldAttemptAgentTerminalAttach,
  shouldAutoRecoverAgentTerminal,
  shouldFallbackRecoverToStart,
  shouldShowTerminalRecoverOverlay,
  terminalInputEnabled,
  parseRuntimeChangedId,
  promotionMatchesRecovery,
  shouldClearInitialPromptRecoveryOnAck,
  shouldRenewInitialPromptAckTimeout,
  terminalAttachFailure,
  terminalReconnectDelay,
  writeInitialPromptReceipt,
  writeTerminalMissionRecovery,
} from './agentTerminalModel';

describe('Agent terminal model', () => {
  it('builds agent-scoped websocket URLs', () =>
    expect(agentTerminalWebSocketURL('https:', 'nexus.local', 'agt_1')).toBe(
      'wss://nexus.local/api/v1/agents/agt_1/terminal?mode=view',
    ));
  it('appends runtime_id when focusing a specific radar runtime', () =>
    expect(agentTerminalWebSocketURL('http:', 'localhost:3000', 'agt_1', 'rt_9')).toBe(
      'ws://localhost:3000/api/v1/agents/agt_1/terminal?mode=view&runtime_id=rt_9',
    ));
  it('appends auth token and runtime_id for desktop sessions', () =>
    expect(agentTerminalWebSocketURL('http:', 'localhost:3000', 'agt_1', 'rt_9', 'sess_abc')).toBe(
      'ws://localhost:3000/api/v1/agents/agt_1/terminal?mode=view&runtime_id=rt_9&token=sess_abc',
    ));
  it('omits auth token on Cloudflare Quick Tunnel hosts (cookie-only)', () =>
    expect(
      agentTerminalWebSocketURL('https:', 'abc.trycloudflare.com', 'agt_1', 'rt_9', 'sess_abc'),
    ).toBe('wss://abc.trycloudflare.com/api/v1/agents/agt_1/terminal?mode=view&runtime_id=rt_9'));
  it('omits auth token on private --remote hosts (cookie-only)', () =>
    expect(
      agentTerminalWebSocketURL('http:', '192.168.1.10:13000', 'agt_1', 'rt_9', 'sess_abc'),
    ).toBe('ws://192.168.1.10:13000/api/v1/agents/agt_1/terminal?mode=view&runtime_id=rt_9'));
  it('supports agent-scoped reattachment after a runtime generation changes', () =>
    expect(agentTerminalWebSocketURL('http:', 'localhost:3000', 'agt_1')).toBe(
      'ws://localhost:3000/api/v1/agents/agt_1/terminal?mode=view',
    ));
  it('uses ws on http and encodes AgentID', () =>
    expect(agentTerminalWebSocketURL('http:', 'localhost:8080', 'a b')).toBe(
      'ws://localhost:8080/api/v1/agents/a%20b/terminal?mode=view',
    ));
  it('only grants control for explicit CONTROL lease', () => {
    expect(normalizeTerminalRole('CONTROL')).toBe('CONTROL');
    expect(normalizeTerminalRole('owner')).toBe('VIEW_ONLY');
    expect(terminalInputEnabled(normalizeTerminalRole('CONTROL'))).toBe(true);
    expect(terminalInputEnabled(normalizeTerminalRole('VIEW_ONLY'))).toBe(false);
    expect(terminalInputEnabled(normalizeTerminalRole(undefined))).toBe(false);
  });
  it('does not clear an older recovery prompt when an uncorrelated Mission finishes', () => {
    expect(promotionMatchesRecovery('', '', '', 'new request', 'old request')).toBe(false);
    expect(promotionMatchesRecovery('', '', '', 'old request', 'old request')).toBe(true);
    expect(promotionMatchesRecovery('', '', '', 'same request  ', 'same request')).toBe(true);
    expect(promotionMatchesRecovery('', '', '', 'different request', 'same request')).toBe(false);
    expect(promotionMatchesRecovery('mission-2', 'mission-1', 'mission-2', 'new', 'old')).toBe(
      false,
    );
    expect(
      promotionMatchesRecovery('mission-1', 'mission-1', 'mission-1', 'old request', 'old request'),
    ).toBe(true);
    expect(promotionMatchesRecovery('mission-2', 'mission-1', '', 'new', 'old')).toBe(false);
  });
  it('preserves a canceled initial prompt when its delivery receipt arrives afterward', () => {
    expect(shouldClearInitialPromptRecoveryOnAck('prompt-1', 'prompt-1', true)).toBe(false);
    expect(shouldClearInitialPromptRecoveryOnAck('prompt-1', 'prompt-1', false)).toBe(true);
    expect(shouldClearInitialPromptRecoveryOnAck('prompt-2', 'prompt-1', true)).toBe(false);
  });
  it('renews the initial prompt ACK deadline only for its active Mission admission', () => {
    expect(shouldRenewInitialPromptAckTimeout('STARTING', 'prompt-1', ' prompt-1 ')).toBe(true);
    expect(shouldRenewInitialPromptAckTimeout('STARTING', 'other-prompt', 'prompt-1')).toBe(false);
    expect(shouldRenewInitialPromptAckTimeout('PROMOTED', 'prompt-1', 'prompt-1')).toBe(false);
    expect(shouldRenewInitialPromptAckTimeout('STARTING', 'prompt-1', '')).toBe(false);
  });
  it('accepts only a settled outcome for the matching initial prompt', () => {
    expect(isInitialPromptAcceptedOutcome('PROMOTED', 'prompt-1', ' prompt-1 ')).toBe(true);
    expect(isInitialPromptAcceptedOutcome('FALLBACK', 'prompt-1', 'prompt-1')).toBe(true);
    expect(isInitialPromptAcceptedOutcome('STARTING', 'prompt-1', 'prompt-1')).toBe(false);
    expect(isInitialPromptAcceptedOutcome('BLOCKED', 'prompt-1', 'prompt-1')).toBe(false);
    expect(isInitialPromptAcceptedOutcome('PROMOTED', 'other', 'prompt-1')).toBe(false);
    expect(isInitialPromptAcceptedOutcome('PROMOTED', 'prompt-1', '')).toBe(false);
  });
  it('persists initial prompt receipts by agent and prompt ID without storing the prompt', () => {
    const values = new Map<string, string>();
    vi.stubGlobal('window', {
      localStorage: {
        getItem: (key: string) => values.get(key) ?? null,
        setItem: (key: string, value: string) => values.set(key, value),
      },
    });
    try {
      writeInitialPromptReceipt('agent one', 'prompt-1', 'pending');
      expect(readInitialPromptReceipt('agent one', 'prompt-1')).toBe('pending');
      expect(readInitialPromptReceipt('agent two', 'prompt-1')).toBeNull();
      writeInitialPromptReceipt('agent one', 'prompt-1', 'acknowledged');
      expect(readInitialPromptReceipt('agent one', 'prompt-1')).toBe('acknowledged');
      writeInitialPromptReceipt('agent one', 'prompt-1', 'discarded');
      expect(readInitialPromptReceipt('agent one', 'prompt-1')).toBe('discarded');
      expect([...values.values()]).toEqual(['discarded']);
    } finally {
      vi.unstubAllGlobals();
    }
  });

  it('keeps blocked Mission prompts across a tab reload and clears them on resolution', () => {
    const values = new Map<string, string>();
    vi.stubGlobal('window', {
      sessionStorage: {
        getItem: (key: string) => values.get(key) ?? null,
        setItem: (key: string, value: string) => values.set(key, value),
        removeItem: (key: string) => values.delete(key),
      },
    });
    try {
      writeTerminalMissionRecovery('agent:a1', {
        id: 'mission-1',
        prompt: 'Run the migration checks',
        noticeKey: 'terminal.promotion.admissionBlocked',
      });
      expect(readTerminalMissionRecovery('agent:a1')).toEqual({
        id: 'mission-1',
        prompt: 'Run the migration checks',
        noticeKey: 'terminal.promotion.admissionBlocked',
      });
      expect(readTerminalMissionRecovery('agent:a2')).toBeNull();
      clearTerminalMissionRecovery('agent:a1', 'mission-other');
      expect(readTerminalMissionRecovery('agent:a1')?.id).toBe('mission-1');
      clearTerminalMissionRecovery('agent:a1', 'mission-1');
      expect(readTerminalMissionRecovery('agent:a1')).toBeNull();
    } finally {
      vi.unstubAllGlobals();
    }
  });
  it('backs off reconnect attempts with a bounded delay', () => {
    expect(terminalReconnectDelay(0)).toBe(250);
    expect(terminalReconnectDelay(1)).toBe(500);
    expect(terminalReconnectDelay(8)).toBe(3000);
    expect(TERMINAL_MAX_RECONNECT_ATTEMPTS).toBeGreaterThan(0);
    expect(TERMINAL_CONNECT_TIMEOUT_MS).toBeGreaterThan(0);
    // Bounded for UX, but tolerant of Windows attach latency: the timeout
    // must stay under the E2E lease budget (35s) so a blocked handshake
    // fails on the client before the capture gives up.
    expect(TERMINAL_CONNECT_TIMEOUT_MS).toBeLessThanOrEqual(30000);
    expect(TERMINAL_INITIAL_PROMPT_ACK_TIMEOUT_MS).toBe(10000);
  });
  it('normalizes a direct-session kickoff prompt exactly once-ready for terminal input', () => {
    expect(normalizeInitialPrompt('  fix the failing tests  ')).toBe('fix the failing tests\n');
    expect(normalizeInitialPrompt('   ')).toBe('');
  });
  it('keeps the bound runtime when the poll briefly omits or swaps the agent runtime', () => {
    expect(nextBoundRuntimeId('rt_live', undefined)).toBe('rt_live');
    expect(nextBoundRuntimeId('rt_live', '')).toBe('rt_live');
    expect(nextBoundRuntimeId('rt_live', 'rt_stale')).toBe('rt_live');
    expect(nextBoundRuntimeId('', 'rt_1')).toBe('rt_1');
    expect(nextBoundRuntimeId('rt_live', 'rt_stale', 'rt_preferred')).toBe('rt_live');
    expect(nextBoundRuntimeId('', 'rt_live', 'rt_dead')).toBe('rt_live');
    expect(nextBoundRuntimeId('rt_old', 'rt_preferred', 'rt_preferred')).toBe('rt_preferred');
  });
  it('attaches only for a listed live runtime or after an explicit start action', () => {
    expect(shouldAttemptAgentTerminalAttach(true, false)).toBe(true);
    expect(shouldAttemptAgentTerminalAttach(false, true)).toBe(true);
    expect(shouldAttemptAgentTerminalAttach(false, false)).toBe(false);
  });
  it('uses a WebSocket close code accepted by browser clients', () => {
    expect(TERMINAL_CLIENT_CLOSE_CODE).toBeGreaterThanOrEqual(3000);
    expect(TERMINAL_CLIENT_CLOSE_CODE).toBeLessThanOrEqual(4999);
    const close = vi.fn();
    closeTerminalClientSide({ close }, 'runtime attach incompatible');
    expect(close).toHaveBeenCalledWith(TERMINAL_CLIENT_CLOSE_CODE, 'runtime attach incompatible');
  });
  it('treats only live runtime states as attachable', () => {
    expect(isLiveRuntimeState('RUNNING')).toBe(true);
    expect(isLiveRuntimeState('STARTING')).toBe(true);
    expect(isLiveRuntimeState('STOPPED')).toBe(false);
    expect(isLiveRuntimeState('FAILED')).toBe(false);
  });

  it('parses runtime_changed payloads for the new generation id', () => {
    expect(parseRuntimeChangedId('{"new_runtime_id":"rt_new"}')).toBe('rt_new');
    expect(parseRuntimeChangedId({ new_runtime_id: 'rt_obj' })).toBe('rt_obj');
    expect(parseRuntimeChangedId('not-json')).toBe('');
    expect(parseRuntimeChangedId(null)).toBe('');
  });

  it('never auto-recovers or creates a second runtime on transport loss', () => {
    expect(shouldAutoRecoverAgentTerminal(false, '')).toBe(false);
    expect(shouldAutoRecoverAgentTerminal(false, 'agent has no active runtime: not live')).toBe(
      false,
    );
    expect(shouldAutoRecoverAgentTerminal(true, 'Runtime host is not running (eof)')).toBe(false);
    expect(shouldAutoRecoverAgentTerminal(false, 'authentication required')).toBe(false);
  });
  it('detects fatal attach errors that must stop reconnect loops', () => {
    expect(isFatalTerminalAttachError('agent has no active runtime: not found')).toBe(true);
    expect(isFatalTerminalAttachError('Runtime host is not running (dial timeout)')).toBe(true);
    expect(isFatalTerminalAttachError('temporary blip')).toBe(false);
    expect(terminalAttachFailure('runtime not found: rt_x')).toEqual({
      kind: 'fatal_with_detail',
      detail: 'runtime not found: rt_x',
    });
    expect(terminalAttachFailure('temporary blip')).toEqual({
      kind: 'with_detail',
      detail: 'temporary blip',
    });
    expect(terminalAttachFailure('  ')).toEqual({ kind: 'generic' });
  });
  it('classifies a runtime created by another Nexus binary as requiring recreation', () => {
    expect(
      terminalAttachFailure(
        'runtime binary fingerprint does not match the current Nexus binary',
        'RUNTIME_ATTACH_INCOMPATIBLE',
      ),
    ).toEqual({ kind: 'runtime_incompatible' });
  });
  it('shows recover overlay only for real failures or explicit recovering', () => {
    expect(shouldShowTerminalRecoverOverlay({ connection: 'CONNECTED', recovering: false })).toBe(
      false,
    );
    expect(
      shouldShowTerminalRecoverOverlay({
        connection: 'CONNECTING',
        recovering: false,
        connectingForMs: 0,
      }),
    ).toBe(false);
    expect(
      shouldShowTerminalRecoverOverlay({
        connection: 'CONNECTING',
        recovering: false,
        connectingForMs: 800,
      }),
    ).toBe(false);
    expect(shouldShowTerminalRecoverOverlay({ connection: 'CONNECTING', recovering: true })).toBe(
      true,
    );
    expect(shouldShowTerminalRecoverOverlay({ connection: 'ERROR', recovering: false })).toBe(true);
    expect(
      shouldShowTerminalRecoverOverlay({ connection: 'DISCONNECTED', recovering: false }),
    ).toBe(true);
  });
  it('falls back recover→start for recoverable host failures', () => {
    expect(shouldFallbackRecoverToStart('agent is STOPPED (use StartAgent to restart)')).toBe(true);
    expect(shouldFallbackRecoverToStart('REQUIRED_RESOURCE_SELECTION')).toBe(false);
  });

  it('treats already-alive recover as soft success, not stop+start', () => {
    expect(isRecoverAlreadyAlive('agent runtime is already alive (no recovery needed)')).toBe(true);
    expect(
      shouldFallbackRecoverToStart('agent runtime is already alive (no recovery needed)'),
    ).toBe(false);
  });

  it('detects required resource selection and extracts runtime ids', () => {
    expect(isRequiredResourceSelection('REQUIRED_RESOURCE_SELECTION: agent x')).toBe(true);
    expect(shouldFallbackRecoverToStart('REQUIRED_RESOURCE_SELECTION: agent x')).toBe(false);
    expect(runtimeIdFromRecoverResult({ runtime_id: 'rt_1' })).toBe('rt_1');
    expect(runtimeIdFromRecoverResult({ runtime: { runtime_id: 'rt_2' } })).toBe('rt_2');
    expect(runtimeIdFromRecoverResult({})).toBe('');
  });

  it('ignores duplicate terminal Mission admission outcomes while accepting new admissions', () => {
    const values = new Map<string, string>();
    vi.stubGlobal('window', {
      sessionStorage: {
        getItem: (key: string) => values.get(key) ?? null,
        setItem: (key: string, value: string) => values.set(key, value),
      },
    });
    try {
      const memory = new Set<string>();
      expect(hasHandledAgentPromotion('agent-dedup', 'mission-gen-1', memory)).toBe(false);
      markHandledAgentPromotion('agent-dedup', 'mission-gen-1', memory);
      expect(hasHandledAgentPromotion('agent-dedup', 'mission-gen-1', memory)).toBe(true);
      // Persisted across a fresh component instance.
      expect(hasHandledAgentPromotion('agent-dedup', 'mission-gen-1', new Set())).toBe(true);
      expect(hasHandledAgentPromotion('agent-dedup', 'mission-gen-2', new Set())).toBe(false);
    } finally {
      vi.unstubAllGlobals();
    }
  });
});
