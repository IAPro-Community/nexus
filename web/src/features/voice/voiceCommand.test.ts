import { describe, expect, it } from 'vitest';
import { interpretNexusVoiceCommand } from './voiceCommand';

describe('Nexus deterministic voice commands', () => {
  it('maps Portuguese navigation without an LLM', () => {
    expect(interpretNexusVoiceCommand('Abrir agentes')).toEqual({
      kind: 'command',
      commandId: 'agents',
    });
    expect(interpretNexusVoiceCommand('Configurações de voz')).toEqual({ kind: 'voice-settings' });
  });

  it('maps command palette and leaves arbitrary speech unknown', () => {
    expect(interpretNexusVoiceCommand('mostrar comandos')).toEqual({ kind: 'palette' });
    expect(interpretNexusVoiceCommand('apague todo o projeto')).toEqual({ kind: 'unknown' });
  });
});

it('only obeys the whole order, never a word inside another sentence', () => {
  for (const said of [
    'Apague os agentes',
    'não abrir agentes',
    'os agentes terminaram?',
    'delete all sessions',
    'quero configurar a voz dos agentes depois',
  ]) {
    expect(interpretNexusVoiceCommand(said), said).toEqual({ kind: 'unknown' });
  }
  expect(interpretNexusVoiceCommand('Abrir agentes, por favor.')).toEqual({
    kind: 'command',
    commandId: 'agents',
  });
  // One command opens the projects; the palette lists it once.
  expect(interpretNexusVoiceCommand('abrir projetos')).toEqual({
    kind: 'command',
    commandId: 'projects',
  });
  expect(interpretNexusVoiceCommand('open settings please')).toEqual({
    kind: 'command',
    commandId: 'settings',
  });
});
