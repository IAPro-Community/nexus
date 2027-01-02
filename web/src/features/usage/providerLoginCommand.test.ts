import { describe, expect, it } from 'vitest';
import { providerCommandForAction, providerLoginCommand } from './providerLoginCommand';

describe('providerLoginCommand', () => {
  it('omits the redundant profile argument when the profile uses the provider name', () => {
    expect(providerLoginCommand('codex', 'codex')).toBe('nexus login codex');
  });

  it('keeps explicit profile names in the command', () => {
    expect(providerLoginCommand('codex', 'work')).toBe('nexus login codex work');
  });

  it('omits the redundant profile from the Workspace login action', () => {
    expect(providerCommandForAction('codex', 'codex', true)).toBe('nexus login codex');
  });

  it('keeps the profile in the Workspace provider action', () => {
    expect(providerCommandForAction('codex', 'work', false)).toBe('nexus codex:work');
  });
});
