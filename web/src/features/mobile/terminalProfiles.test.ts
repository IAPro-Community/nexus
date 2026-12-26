import { describe, expect, it } from 'vitest';
import {
  SUPPORTED_HARNESS_PROFILES,
  findHarnessProfile,
  resolveHarnessProfile,
} from './terminalProfiles';

describe('mobile terminal harness profiles', () => {
  it('registers all 8 supported harnesses explicitly', () => {
    const ids = SUPPORTED_HARNESS_PROFILES.map((profile) => profile.id);
    expect(ids).toEqual([
      'codex',
      'claude',
      'agy',
      'gemini',
      'opencode',
      'cursor',
      'zcode',
      'shell',
    ]);
  });

  it('resolves case-insensitively and falls back safely to shell', () => {
    expect(resolveHarnessProfile('Codex').id).toBe('codex');
    expect(resolveHarnessProfile('codex:kivergmail').id).toBe('codex');
    expect(resolveHarnessProfile('claude-code').id).toBe('claude');
    expect(resolveHarnessProfile('antigravity').id).toBe('agy');
    expect(resolveHarnessProfile('zsh').id).toBe('shell');
    expect(resolveHarnessProfile('OpenCode').id).toBe('opencode');
    expect(resolveHarnessProfile(undefined).id).toBe('shell');
    expect(resolveHarnessProfile('unknown').id).toBe('shell');
    expect(findHarnessProfile('constructor')).toBeNull();
  });

  it('includes key real-world shortcuts for codex, claude, and agy', () => {
    const codex = resolveHarnessProfile('codex');
    expect(codex.shortcuts.some((s) => s.label === 'Alt + <')).toBe(true);
    expect(codex.shortcuts.some((s) => s.label === '⇧ ←' && s.key === 'shiftLeft')).toBe(true);
    expect(codex.shortcuts.some((s) => s.label === '⇧ →' && s.key === 'shiftRight')).toBe(true);
    expect(codex.commands.some((c) => c.text === '/goal ' && !c.canSendDirect)).toBe(true);

    const claude = resolveHarnessProfile('claude');
    expect(claude.shortcuts.some((s) => s.label === 'Esc Esc')).toBe(true);
    expect(claude.commands.some((c) => c.text === '/clear' && !c.canSendDirect)).toBe(true);

    const agy = resolveHarnessProfile('agy');
    expect(agy.commands.some((c) => c.text === '/goal ' && !c.canSendDirect)).toBe(true);
  });

  it('never marks mutating shell commands as direct-sendable', () => {
    const shell = resolveHarnessProfile('shell');
    for (const cmd of shell.commands) {
      if (
        ['git pull', 'go test ./...', 'npm test', 'npm run build', 'make quality'].includes(
          cmd.text,
        )
      ) {
        expect(cmd.canSendDirect).toBe(false);
      }
    }
  });
});
