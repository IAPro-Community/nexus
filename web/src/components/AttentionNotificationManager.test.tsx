// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../i18n';
import type { RuntimeSession } from '../types';
import { AttentionNotificationManager } from './AttentionNotificationManager';

const makeRuntime = (
  id: string,
  reason: 'APPROVAL' | 'QUESTION',
  context: string,
  updatedAt: string,
): RuntimeSession =>
  ({
    runtime_id: id,
    project_id: 'prj_1',
    project_name: 'Alpha',
    agent_id: `agt_${id}`,
    title: `Agent ${id}`,
    provider_id: 'claude',
    state: 'WAITING',
    attention_kind: 'needs_user',
    attention_reason: reason,
    attention_context: context,
    attention_revision: 1,
    prompt_kind: 'yn',
    updated_at: updatedAt,
  }) as RuntimeSession;

let root: Root;
const onFocusRuntime = vi.fn();

const render = async (runtimes: RuntimeSession[]) => {
  const host = document.createElement('div');
  document.body.append(host);
  root = createRoot(host);
  await act(async () => {
    root.render(
      <AttentionNotificationManager runtimes={runtimes} onFocusRuntime={onFocusRuntime} />,
    );
  });
};

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  Object.defineProperty(window, 'matchMedia', {
    writable: true,
    value: (query: string) => ({
      matches: false,
      media: query,
      addEventListener: () => undefined,
      removeEventListener: () => undefined,
    }),
  });
});

afterEach(async () => {
  await act(async () => root.unmount());
  document.body.replaceChildren();
  vi.clearAllMocks();
  vi.unstubAllGlobals();
});

describe('AttentionNotificationManager compact deck', () => {
  it('shows only one expanded card at a time even when three agents wait', async () => {
    await render([
      makeRuntime('r1', 'QUESTION', 'First question?', '2026-12-28T10:00:00Z'),
      makeRuntime('r2', 'APPROVAL', 'Approve migration?', '2026-12-28T10:01:00Z'),
      makeRuntime('r3', 'QUESTION', 'Third question?', '2026-12-28T10:02:00Z'),
    ]);

    expect(document.querySelectorAll('.nx-uui-notification')).toHaveLength(1);
    // APPROVAL is prioritized first.
    expect(document.body.textContent).toContain('Approve migration?');
    expect(document.body.textContent).toContain('1 / 3');

    const next = document.querySelector<HTMLButtonElement>(
      'button[aria-label="Próxima pergunta"]',
    )!;
    await act(async () => next.click());
    expect(document.body.textContent).toContain('First question?');
    expect(document.body.textContent).toContain('2 / 3');

    const collapse = document.querySelector<HTMLButtonElement>(
      'button[aria-label="Recolher perguntas"]',
    )!;
    await act(async () => collapse.click());
    expect(document.querySelectorAll('.nx-uui-notification')).toHaveLength(0);
    expect(document.body.textContent).toContain('3 perguntas aguardando');

    const expand = document.querySelector<HTMLButtonElement>('[data-collapsed="true"] button')!;
    await act(async () => expand.click());
    expect(document.querySelectorAll('.nx-uui-notification')).toHaveLength(1);

    const dismiss = document.querySelector<HTMLButtonElement>(
      'button[aria-label="Dispensar notificação"]',
    )!;
    await act(async () => dismiss.click());
    expect(document.querySelectorAll('.nx-uui-notification')).toHaveLength(1);
    expect(document.body.textContent).toContain('1 / 2');
  });

  it('does not send to the terminal someone who can answer on the card', async () => {
    await render([
      {
        ...makeRuntime('r1', 'APPROVAL', 'Allow the action?', '2026-12-28T10:00:00Z'),
        attention_source: 'AUTHORITATIVE',
        attention_fingerprint: 'fp1',
        attention_interaction_id: 'int1',
        attention_generation: '7',
        prompt_kind: 'choice',
        attention_options: [{ option_id: 'allow_once', name: 'Allow once' }],
      } as RuntimeSession,
    ]);
    expect(document.querySelector('[data-tour="attention-structured-choice"]')).not.toBeNull();
    expect(document.body.textContent).toContain('Escolha uma resposta ou abra o terminal');
    expect(document.body.textContent).not.toContain('para responder com segurança');
  });
});
