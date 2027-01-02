// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import type { WorkspaceChatResolvedResource } from '../../nexus/api';
import { ChatControlsBar } from './ChatControlsBar';
import { turnsToEvents } from './chatTurns';

let host: HTMLDivElement;
let root: Root;

beforeEach(async () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  vi.stubGlobal('matchMedia', (query: string) => ({
    matches: false,
    media: query,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  }));
  await i18n.changeLanguage('pt-BR');
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});

afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.unstubAllGlobals();
});

const show = async (maestro: string | undefined, viaMaestro: boolean) => {
  const onMaestro = vi.fn();
  const resolved: WorkspaceChatResolvedResource = {
    provider: 'codex',
    profile: 'work',
    source: 'scheduler',
    eligible: true,
    execution_mode: 'SAFE',
    maestro,
  };
  await act(async () =>
    root.render(
      <ChatControlsBar
        providers={[]}
        accounts={[]}
        provider=""
        profile=""
        model=""
        mode="SAFE"
        resolved={resolved}
        onProvider={() => undefined}
        onAccount={() => undefined}
        onModel={() => undefined}
        onModelDone={() => undefined}
        onMode={() => undefined}
        viaMaestro={viaMaestro}
        onMaestro={onMaestro}
      />,
    ),
  );
  const field = host.querySelector<HTMLSelectElement>('[aria-label="Preparo da mensagem"]');
  return { field, onMaestro, note: host.querySelector('[data-chat-maestro]') };
};

describe('Maestro step of a conversation', () => {
  it('is not offered while the server keeps the experiment off', async () => {
    expect((await show(undefined, false)).field).toBeNull();
  });

  it('starts off and can be turned on', async () => {
    const { field, note, onMaestro } = await show('ready', false);
    expect(field?.value).toBe('direct');
    expect(note).toBeNull();
    await act(async () => {
      field!.value = 'maestro';
      field!.dispatchEvent(new Event('change', { bubbles: true }));
    });
    expect(onMaestro).toHaveBeenCalledWith(true);
  });

  it.each(['unavailable', undefined])(
    'says why nothing is sent and can be turned off when Maestro is %s',
    async (state) => {
      const { field, note } = await show(state, true);
      expect(field?.value).toBe('maestro');
      expect(note?.getAttribute('data-chat-maestro')).toBe('missing');
      expect(note?.textContent).toContain('Nenhuma mensagem será enviada');
    },
  );

  it('tells in the thread that no agent received the message', () => {
    const [event] = turnsToEvents(
      [
        {
          id: 't1',
          session_id: 's1',
          sequence: 2,
          role: 'SYSTEM',
          kind: 'error',
          content:
            'maestro route: Maestro did not prepare this message: the Maestro route is invalid',
          created_at: '2026-12-31T12:00:00Z',
        },
      ],
      i18n.t,
      (id) => id,
    );
    expect(event.content).toContain('não foi enviada a nenhum agente');
  });
});
