import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';
// The HUD copy is localized now, so the test must boot the catalog like the
// app does (pt-BR default) before rendering.
import '../../i18n';
import { NexAssistantPanel, normalizeNexConversationTurns } from './NexAssistantPanel';

describe('Nex assistant presentation and privacy', () => {
  it('drops malformed persisted turns before they can reach string operations', () => {
    expect(
      normalizeNexConversationTurns([
        { role: 'user', content: 'Olá' },
        { role: 'assistant', content: undefined },
        { role: 'system', content: 'não é um turno visível' },
        null,
      ]),
    ).toEqual([{ role: 'user', content: 'Olá' }]);
  });

  it('retains the assistant in the HUD without revealing the conversation in privacy mode', () => {
    const html = renderToStaticMarkup(<NexAssistantPanel projectId="p1" privacyMode />);
    expect(html).toContain('Assistente Nex');
    expect(html).toContain('oculto pelo modo de privacidade');
    expect(html).not.toContain('Pergunte ao Nex');
  });

  it('keeps the manual assistant collapsed when the HUD is not private', () => {
    const html = renderToStaticMarkup(<NexAssistantPanel />);
    expect(html).toContain('Assistente Nex');
    expect(html).not.toContain('Permitir enviar fatos estáticos');
  });
});
