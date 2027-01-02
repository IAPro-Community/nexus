// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import './i18n';
import { NexChatTab } from './NexChatTab';
import * as client from './nexV2Client';
import type { NexV2ChatTurn } from './nexV2Types';

let root: Root;
let host: HTMLDivElement;
const saved: NexV2ChatTurn[] = [
  { role: 'user', content: 'original', sequence: 15 },
  { role: 'assistant', content: 'anterior', source: 'configured_model' },
];
const button = (name: string) => {
  const element = host.querySelector<HTMLButtonElement>(`[data-nex-${name}]`);
  if (!element) throw new Error(`missing ${name}`);
  return element;
};
const click = (name: string) => act(async () => button(name).click());
const input = () => host.querySelector<HTMLTextAreaElement>('[data-nex-chat-input]')!;
const type = (text: string) =>
  act(async () => {
    Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(
      input(),
      text,
    );
    input().dispatchEvent(new Event('input', { bubbles: true }));
  });

const render = (history?: NexV2ChatTurn[]) =>
  act(async () =>
    root.render(
      <NexChatTab
        projectId="p"
        conversationId="c"
        privacyMode={false}
        initialHistory={history}
        initialMemories={[]}
        initialReceipts={[]}
      />,
    ),
  );

beforeEach(() => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.restoreAllMocks();
});

it('requires confirmation and replaces the last saved exchange exactly once', async () => {
  const send = vi.spyOn(client, 'sendNexV2Chat').mockResolvedValue({
    answer: 'atualizada',
    user_sequence: 17,
    source: 'configured_model',
  });
  await render(saved);
  await click('regenerate');
  expect(document.activeElement).toBe(button('regenerate-cancel'));
  expect(host.textContent).toContain('pode gerar cobrança');
  await act(async () => {
    button('regenerate-cancel').dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }),
    );
  });
  expect(document.activeElement).toBe(button('regenerate'));
  expect(send).not.toHaveBeenCalled();
  await click('regenerate');
  await act(async () => {
    const confirm = button('regenerate-confirm');
    confirm.click();
    confirm.click();
  });
  expect(send).toHaveBeenCalledExactlyOnceWith(
    'original',
    [],
    'p',
    expect.objectContaining({
      conversationId: 'c',
      replaceSequence: 15,
      persist: true,
      requestId: expect.any(String),
    }),
  );
  expect(host.textContent).toContain('atualizada');
  expect(host.textContent).not.toContain('anterior');
  expect(host.querySelectorAll('[data-role="user"]')).toHaveLength(1);
});

it.each([
  { answer: '', errorCode: 'paid_fallback_denied' as const },
  { answer: 'parcial', incomplete: true, source: 'unavailable' },
  { answer: '', aborted: true },
])('retains the saved reply after a failed regeneration %j', async (reply) => {
  const send = vi.spyOn(client, 'sendNexV2Chat').mockResolvedValue(reply);
  await render(saved);
  await click('regenerate');
  await click('regenerate-confirm');
  expect(host.textContent).toContain('anterior');
  expect(host.textContent).not.toContain('parcial');
  expect(host.querySelector('[role="alert"]')).not.toBeNull();
  expect(input().value).toBe('');
  expect(send).toHaveBeenCalledOnce();
});

it('keeps temporary drafts and turns separate when the saved history arrives late', async () => {
  let finish!: (turns: NexV2ChatTurn[]) => void;
  vi.spyOn(client, 'loadNexV2Conversation').mockReturnValue(
    new Promise((resolve) => {
      finish = resolve;
    }),
  );
  const send = vi
    .spyOn(client, 'sendNexV2Chat')
    .mockResolvedValueOnce({ answer: 'temporária', source: 'configured_model' })
    .mockResolvedValueOnce({ answer: 'regenerada', source: 'configured_model' });
  await render();
  await type('rascunho salvo');
  await click('chat-persistence-toggle');
  expect(input().value).toBe('');
  await type('privada');
  await act(async () => finish(saved));
  expect(host.textContent).not.toContain('original');
  await click('chat-persistence-toggle');
  expect(input().value).toBe('rascunho salvo');
  expect(host.textContent).toContain('anterior');
  await click('chat-persistence-toggle');
  expect(input().value).toBe('privada');
  await click('chat-send');
  await click('regenerate');
  await click('regenerate-confirm');
  expect(send).toHaveBeenCalledTimes(2);
  for (const call of send.mock.calls) {
    expect(call[0]).toBe('privada');
    expect(call[1]).toEqual([]);
    expect(call[3]).toMatchObject({
      persist: false,
      requestId: undefined,
      replaceSequence: undefined,
    });
  }
  expect(host.textContent).toContain('regenerada');
  await click('chat-persistence-toggle');
  expect(host.textContent).toContain('anterior');
  expect(host.textContent).not.toContain('privada');
});

it('offers no regeneration for a partial answer or with an active draft', async () => {
  await render(saved);
  await type('novo rascunho');
  expect(host.querySelector('[data-nex-regenerate]')).toBeNull();
  expect(button('chat-edit-latest').disabled).toBe(true);
  await type('');
  vi.spyOn(client, 'sendNexV2Chat').mockResolvedValue({ answer: 'parcial', incomplete: true });
  await type('consulta');
  await click('chat-send');
  expect(host.querySelector('[data-nex-regenerate]')).toBeNull();
});

it.each(['', 'não apagar'])(
  'applies setup without replaying or replacing a draft "%s"',
  async (draft) => {
    vi.spyOn(client, 'autoConfigureNexIntelligence').mockResolvedValue({ ok: true });
    const send = vi.spyOn(client, 'sendNexV2Chat');
    await render([
      { role: 'user', content: 'pergunta de antes' },
      {
        role: 'assistant',
        content: 'indisponível',
        source: 'unavailable',
        setup_assistance: {
          reason: 'unconfigured',
          can_auto_configure: true,
          recommended_provider: 'fixture',
        },
      },
    ]);
    if (draft) await type(draft);
    await click('setup-auto');
    expect(send).not.toHaveBeenCalled();
    expect(input().value).toBe(draft || 'pergunta de antes');
    expect(host.textContent).toContain('Configuração aplicada');
  },
);

it('preserves displayed history when a conflict refresh fails and retries only the read', async () => {
  const send = vi
    .spyOn(client, 'sendNexV2Chat')
    .mockResolvedValue({ answer: '', errorCode: 'request_conflict' });
  const load = vi
    .spyOn(client, 'loadNexV2Conversation')
    .mockResolvedValueOnce(null)
    .mockResolvedValueOnce(saved);
  await render(saved);
  await click('regenerate');
  await click('regenerate-confirm');
  expect(host.textContent).toContain('anterior');
  expect(host.querySelector('[data-nex-history-error]')).not.toBeNull();
  await click('history-retry');
  expect(host.querySelector('[data-nex-history-error]')).toBeNull();
  expect(load).toHaveBeenCalledTimes(2);
  expect(send).toHaveBeenCalledOnce();
});

it('drops evicted pairs from the HUD as soon as the Core confirms retention', async () => {
  vi.spyOn(client, 'sendNexV2Chat').mockResolvedValue({
    answer: 'recente',
    source: 'configured_model',
    user_sequence: 17,
    historyExchanges: 1,
  });
  await render(saved);
  await type('atual');
  await click('chat-send');
  expect(host.textContent).not.toContain('original');
  expect(host.textContent).not.toContain('anterior');
  expect(host.textContent).toContain('recente');
});

it('does not claim that the recovery command was copied if the clipboard API is absent', async () => {
  await render([
    { role: 'user', content: 'consulta' },
    {
      role: 'assistant',
      content: 'offline',
      recovery: { kind: 'core_offline', command: 'nexus web', canStartCore: false },
    },
  ]);
  await click('recovery-copy');
  expect(host.querySelector('[data-nex-chat-recovery] [role="status"]')?.textContent).toContain(
    'Não foi possível copiar',
  );
});

it('blocks the refused text via keyboard, submit and retry while allowing other local requests', async () => {
  vi.useFakeTimers();
  try {
    const send = vi
      .spyOn(client, 'sendNexV2Chat')
      .mockResolvedValueOnce({ answer: '', errorCode: 'rate_limited', retryAfter: 3 })
      .mockResolvedValue({ answer: 'snapshot', source: 'nexus_snapshot', user_sequence: 19 });
    await render(saved);
    await type('original');
    await click('chat-send');
    expect(input().value).toBe('original');
    expect(button('chat-send').disabled).toBe(true);
    expect(button('chat-request-retry').disabled).toBe(true);
    await click('chat-send');
    await click('chat-request-retry');
    await type('  original  ');
    await act(async () => {
      input().dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }));
      input().form?.dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    });
    expect(send).toHaveBeenCalledOnce();
    await type('status');
    expect(button('chat-send').disabled).toBe(false);
    await click('chat-send');
    expect(send).toHaveBeenCalledTimes(2);
    await type('original');
    expect(button('chat-send').disabled).toBe(true);
    await act(async () => {
      vi.advanceTimersByTime(3000);
    });
    expect(button('chat-send').disabled).toBe(false);
    await click('chat-send');
    expect(send).toHaveBeenCalledTimes(3);
  } finally {
    vi.useRealTimers();
  }
});

it('prevents regenerating the same question during Retry-After and releases on scope change', async () => {
  const send = vi
    .spyOn(client, 'sendNexV2Chat')
    .mockResolvedValueOnce({ answer: '', errorCode: 'rate_limited', retryAfter: 60 })
    .mockResolvedValue({ answer: 'new', source: 'configured_model', user_sequence: 20 });
  await render(saved);
  await click('regenerate');
  await click('regenerate-confirm');
  expect(host.textContent).toContain('anterior');
  expect(host.querySelector('[data-nex-regenerate]')).toBeNull();
  expect(send).toHaveBeenCalledOnce();
  await act(async () =>
    root.render(
      <NexChatTab
        projectId="p"
        conversationId="other"
        privacyMode={false}
        initialHistory={saved}
        initialMemories={[]}
        initialReceipts={[]}
      />,
    ),
  );
  await click('regenerate');
  await click('regenerate-confirm');
  expect(send).toHaveBeenCalledTimes(2);
});
