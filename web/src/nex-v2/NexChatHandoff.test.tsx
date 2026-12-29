// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, expect, it, vi } from 'vitest';
import './i18n';
import { NexChatTab } from './NexChatTab';
import * as nexV2Client from './nexV2Client';

afterEach(() => {
  vi.restoreAllMocks();
});

it('keeps the draft and announces when Workspace Chat cannot open', async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const host = document.body.appendChild(document.createElement('div'));
  const root = createRoot(host);
  const onOpenWorkspaceChat = vi.fn().mockResolvedValue(false);

  await act(async () => {
    root.render(
      <NexChatTab
        projectId="project-1"
        privacyMode={false}
        initialHistory={[]}
        initialMemories={[]}
        initialReceipts={[]}
        onOpenWorkspaceChat={onOpenWorkspaceChat}
      />,
    );
  });

  const input = host.querySelector<HTMLTextAreaElement>('[data-nex-chat-input]');
  const openButton = host.querySelector<HTMLButtonElement>('[data-nex-chat-open-workspace]');
  expect(input).not.toBeNull();
  expect(openButton).not.toBeNull();

  const draft = 'investigar falha do CI';
  await act(async () => {
    const setValue = Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set;
    setValue?.call(input, draft);
    input?.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(async () => {
    openButton?.click();
    await Promise.resolve();
  });

  expect(onOpenWorkspaceChat).toHaveBeenCalledExactlyOnceWith(draft, 'project-1');
  expect(host.querySelector('[data-nex-chat-handoff-error]')?.textContent).toContain(
    'Seu rascunho continua aqui',
  );
  expect(input?.value).toBe(draft);

  await act(async () => root.unmount());
  host.remove();
});

it('offers a keyboard accessible jump to the latest reply after scrolling up', async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const host = document.body.appendChild(document.createElement('div'));
  const root = createRoot(host);

  await act(async () => {
    root.render(
      <NexChatTab
        projectId="project-1"
        privacyMode={false}
        initialHistory={[{ role: 'assistant', content: 'Resposta longa' }]}
        initialMemories={[]}
        initialReceipts={[]}
      />,
    );
  });

  const messages = host.querySelector<HTMLDivElement>('[data-nex-chat-messages]');
  expect(messages).not.toBeNull();
  Object.defineProperty(messages, 'scrollHeight', { configurable: true, value: 600 });
  Object.defineProperty(messages, 'clientHeight', { configurable: true, value: 200 });

  await act(async () => {
    if (messages) messages.scrollTop = 0;
    messages?.dispatchEvent(new Event('scroll'));
  });

  const jumpButton = host.querySelector<HTMLButtonElement>('[data-nex-chat-go-latest]');
  expect(jumpButton?.getAttribute('aria-label')).toBe('Ir para a resposta mais recente');
  expect(jumpButton?.tagName).toBe('BUTTON');

  await act(async () => jumpButton?.click());

  expect(messages?.scrollTop).toBe(600);
  expect(host.querySelector('[data-nex-chat-go-latest]')).toBeNull();

  await act(async () => root.unmount());
  host.remove();
});

it('keeps a rejected message editable and offers a retry without adding a raw error turn', async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const host = document.body.appendChild(document.createElement('div'));
  const root = createRoot(host);
  const sendChat = vi.spyOn(nexV2Client, 'sendNexV2Chat').mockResolvedValue({
    answer: '',
    source: 'unavailable',
    errorCode: 'invalid_request',
  });

  await act(async () => {
    root.render(
      <NexChatTab
        projectId="project-1"
        privacyMode={false}
        initialHistory={[]}
        initialMemories={[]}
        initialReceipts={[]}
      />,
    );
  });

  const input = host.querySelector<HTMLTextAreaElement>('[data-nex-chat-input]');
  const sendButton = host.querySelector<HTMLButtonElement>('[data-nex-chat-send]');
  const draft = 'resumir o estado do CI';
  await act(async () => {
    const setValue = Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set;
    setValue?.call(input, draft);
    input?.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(async () => {
    sendButton?.click();
    await Promise.resolve();
  });

  expect(sendChat).toHaveBeenCalledExactlyOnceWith(
    draft,
    [],
    'project-1',
    expect.objectContaining({ persist: true }),
  );
  expect(input?.value).toBe(draft);
  expect(host.querySelector('[data-nex-chat-request-error]')?.textContent).toContain(
    'Seu texto voltou ao campo para edição',
  );
  expect(host.querySelector('[data-nex-chat-request-retry]')?.textContent).toContain(
    'Tentar novamente',
  );
  expect(host.querySelector('[data-nex-chat-messages]')?.textContent).not.toContain(
    'invalid Nex request',
  );

  await act(async () => root.unmount());
  host.remove();
});

it('replaces only the latest persisted question when editing and resending', async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const host = document.body.appendChild(document.createElement('div'));
  const root = createRoot(host);
  const sendChat = vi.spyOn(nexV2Client, 'sendNexV2Chat').mockResolvedValue({
    answer: 'resposta nova',
    source: 'nexus_snapshot',
    user_sequence: 12,
  });

  await act(async () => {
    root.render(
      <NexChatTab
        projectId="project-1"
        privacyMode={false}
        initialHistory={[
          { sequence: 9, role: 'user', content: 'pergunta antiga' },
          { sequence: 10, role: 'assistant', content: 'resposta antiga' },
        ]}
        initialMemories={[]}
        initialReceipts={[]}
      />,
    );
  });

  const editButton = host.querySelector<HTMLButtonElement>('[data-nex-chat-edit-latest]');
  const input = host.querySelector<HTMLTextAreaElement>('[data-nex-chat-input]');
  expect(editButton).not.toBeNull();
  await act(async () => editButton?.click());
  expect(input?.value).toBe('pergunta antiga');

  const revisedDraft = 'pergunta revisada';
  await act(async () => {
    const setValue = Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set;
    setValue?.call(input, revisedDraft);
    input?.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(async () => {
    host.querySelector<HTMLButtonElement>('[data-nex-chat-send]')?.click();
    await Promise.resolve();
  });

  expect(sendChat).toHaveBeenCalledExactlyOnceWith(
    revisedDraft,
    [],
    'project-1',
    expect.objectContaining({ persist: true, replaceSequence: 9 }),
  );
  expect(host.querySelector('[data-nex-chat-messages]')?.textContent).not.toContain(
    'resposta antiga',
  );
  expect(host.querySelector('[data-nex-chat-messages]')?.textContent).toContain('resposta nova');
  expect(host.querySelector('[data-nex-chat-edit-latest]')).not.toBeNull();

  await act(async () => root.unmount());
  host.remove();
});

it('refreshes and preserves the draft when another window advanced the conversation', async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const host = document.body.appendChild(document.createElement('div'));
  const root = createRoot(host);
  const refreshedHistory = [
    { sequence: 9, role: 'user' as const, content: 'pergunta antiga' },
    { sequence: 10, role: 'assistant' as const, content: 'resposta antiga' },
    { sequence: 11, role: 'user' as const, content: 'nova pergunta em outra janela' },
    { sequence: 12, role: 'assistant' as const, content: 'nova resposta em outra janela' },
  ];
  vi.spyOn(nexV2Client, 'loadNexV2Conversation').mockResolvedValue(refreshedHistory);
  const sendChat = vi
    .spyOn(nexV2Client, 'sendNexV2Chat')
    .mockResolvedValue({ answer: '', errorCode: 'request_conflict' });

  await act(async () => {
    root.render(
      <NexChatTab
        projectId="project-1"
        privacyMode={false}
        initialHistory={[
          { sequence: 9, role: 'user', content: 'pergunta antiga' },
          { sequence: 10, role: 'assistant', content: 'resposta antiga' },
        ]}
        initialMemories={[]}
        initialReceipts={[]}
      />,
    );
  });

  await act(async () =>
    host.querySelector<HTMLButtonElement>('[data-nex-chat-edit-latest]')?.click(),
  );
  const input = host.querySelector<HTMLTextAreaElement>('[data-nex-chat-input]');
  const revisedDraft = 'rascunho preservado';
  await act(async () => {
    const setValue = Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set;
    setValue?.call(input, revisedDraft);
    input?.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(async () => host.querySelector<HTMLButtonElement>('[data-nex-chat-send]')?.click());

  expect(input?.value).toBe(revisedDraft);
  expect(sendChat).toHaveBeenCalledTimes(1);
  expect(host.querySelector('[data-nex-chat-edit-error="conflict"]')?.textContent).toContain(
    'A conversa avançou em outra janela',
  );
  expect(host.querySelector('[data-nex-chat-messages]')?.textContent).toContain(
    'nova resposta em outra janela',
  );

  await act(async () => root.unmount());
  host.remove();
});

it('keeps temporary turns separate and never clears saved history in temporary mode', async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const host = document.body.appendChild(document.createElement('div'));
  const root = createRoot(host);
  const sendChat = vi.spyOn(nexV2Client, 'sendNexV2Chat').mockResolvedValue({
    answer: 'resposta temporária',
    source: 'nexus_snapshot',
  });
  const clearConversation = vi.spyOn(nexV2Client, 'clearNexV2Conversation').mockResolvedValue(true);

  await act(async () => {
    root.render(
      <NexChatTab
        projectId="project-1"
        privacyMode={false}
        initialHistory={[
          { sequence: 1, role: 'user', content: 'pergunta salva' },
          { sequence: 2, role: 'assistant', content: 'resposta salva' },
        ]}
        initialMemories={[]}
        initialReceipts={[]}
      />,
    );
  });

  const modeToggle = host.querySelector<HTMLButtonElement>('[data-nex-chat-persistence-toggle]');
  expect(modeToggle?.getAttribute('aria-pressed')).toBe('true');
  await act(async () => modeToggle?.click());
  expect(host.querySelector('[data-nex-chat-mode]')?.getAttribute('data-nex-chat-mode')).toBe(
    'temporary',
  );

  const input = host.querySelector<HTMLTextAreaElement>('[data-nex-chat-input]');
  const draft = 'mensagem temporária';
  await act(async () => {
    const setValue = Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set;
    setValue?.call(input, draft);
    input?.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(async () => {
    host.querySelector<HTMLButtonElement>('[data-nex-chat-send]')?.click();
    await Promise.resolve();
  });

  expect(sendChat).toHaveBeenCalledExactlyOnceWith(
    draft,
    [],
    'project-1',
    expect.objectContaining({ persist: false }),
  );
  expect(host.querySelector('[data-nex-chat-messages]')?.textContent).toContain(draft);
  expect(host.querySelector('[data-nex-chat-messages]')?.textContent).toContain(
    'resposta temporária',
  );

  await act(async () => modeToggle?.click());
  expect(host.querySelector('[data-nex-chat-mode]')?.getAttribute('data-nex-chat-mode')).toBe(
    'saved',
  );
  expect(host.querySelector('[data-nex-chat-messages]')?.textContent).toContain('resposta salva');
  expect(host.querySelector('[data-nex-chat-messages]')?.textContent).not.toContain(draft);

  await act(async () => modeToggle?.click());
  expect(host.querySelector('[data-nex-chat-messages]')?.textContent).toContain(draft);
  await act(async () => host.querySelector<HTMLButtonElement>('[data-nex-chat-clear]')?.click());
  expect(clearConversation).not.toHaveBeenCalled();
  expect(host.querySelector('[data-nex-chat-messages]')?.textContent).not.toContain(draft);

  await act(async () => modeToggle?.click());
  expect(host.querySelector('[data-nex-chat-messages]')?.textContent).toContain('resposta salva');
  expect(clearConversation).not.toHaveBeenCalled();

  await act(async () => {
    root.render(
      <NexChatTab
        projectId="project-2"
        privacyMode={false}
        initialHistory={[{ sequence: 21, role: 'user', content: 'histórico do outro projeto' }]}
        initialMemories={[]}
        initialReceipts={[]}
      />,
    );
  });
  expect(host.querySelector('[data-nex-chat-mode]')?.getAttribute('data-nex-chat-mode')).toBe(
    'saved',
  );
  expect(host.querySelector('[data-nex-chat-messages]')?.textContent).toContain(
    'histórico do outro projeto',
  );
  expect(host.querySelector('[data-nex-chat-messages]')?.textContent).not.toContain(draft);

  await act(async () => root.unmount());
  host.remove();
});

it('isolates temporary history and ignores a late reply when changing conversations in one project', async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const host = document.body.appendChild(document.createElement('div'));
  const root = createRoot(host);
  let finishReply: (
    value: Awaited<ReturnType<typeof nexV2Client.sendNexV2Chat>>,
  ) => void = () => {};
  const sendChat = vi.spyOn(nexV2Client, 'sendNexV2Chat').mockReturnValue(
    new Promise((resolve) => {
      finishReply = resolve;
    }),
  );
  const emptyHistory: never[] = [];
  const renderConversation = (conversationId: string) => (
    <NexChatTab
      projectId="project-1"
      conversationId={conversationId}
      privacyMode={false}
      initialHistory={emptyHistory}
      initialMemories={[]}
      initialReceipts={[]}
    />
  );
  await act(async () => root.render(renderConversation('one')));
  await act(async () =>
    host.querySelector<HTMLButtonElement>('[data-nex-chat-persistence-toggle]')?.click(),
  );
  const input = host.querySelector<HTMLTextAreaElement>('[data-nex-chat-input]');
  await act(async () => {
    Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(
      input,
      'pergunta privada',
    );
    input?.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(async () => host.querySelector<HTMLButtonElement>('[data-nex-chat-send]')?.click());
  expect(sendChat).toHaveBeenCalledOnce();
  await act(async () => root.render(renderConversation('two')));
  expect(host.querySelector('[data-nex-chat-mode]')?.getAttribute('data-nex-chat-mode')).toBe(
    'saved',
  );
  expect(host.textContent).not.toContain('pergunta privada');
  await act(async () => sendChat.mock.calls[0]?.[3]?.onProgress?.('trecho atrasado'));
  expect(host.textContent).not.toContain('trecho atrasado');
  await act(async () => {
    finishReply({ answer: 'resposta atrasada', source: 'nexus_snapshot' });
    await Promise.resolve();
  });
  expect(host.textContent).not.toContain('resposta atrasada');
  await act(async () => root.unmount());
  host.remove();
});

it('does not show a late history load from a different conversation in the same project', async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const host = document.body.appendChild(document.createElement('div'));
  const root = createRoot(host);
  let finishFirst: (
    turns: Awaited<ReturnType<typeof nexV2Client.loadNexV2Conversation>>,
  ) => void = () => {};
  vi.spyOn(nexV2Client, 'loadNexV2Conversation').mockImplementation((_project, conversation) =>
    conversation === 'one'
      ? new Promise((resolve) => {
          finishFirst = resolve;
        })
      : Promise.resolve([{ role: 'assistant', content: 'conversa dois' }]),
  );
  const memories: never[] = [];
  const receipts: never[] = [];
  const renderConversation = (conversationId: string) => (
    <NexChatTab
      projectId="project-1"
      conversationId={conversationId}
      privacyMode={false}
      initialMemories={memories}
      initialReceipts={receipts}
    />
  );
  await act(async () => root.render(renderConversation('one')));
  await act(async () => root.render(renderConversation('two')));
  expect(host.textContent).toContain('conversa dois');
  await act(async () => finishFirst([{ role: 'assistant', content: 'conversa um' }]));
  expect(host.textContent).toContain('conversa dois');
  expect(host.textContent).not.toContain('conversa um');
  await act(async () => root.unmount());
  host.remove();
});

it('keeps the question editable when paid fallback is blocked', async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const host = document.body.appendChild(document.createElement('div'));
  const root = createRoot(host);
  vi.spyOn(nexV2Client, 'sendNexV2Chat').mockResolvedValue({
    answer: '',
    source: 'unavailable',
    errorCode: 'paid_fallback_denied',
  });
  await act(async () =>
    root.render(
      <NexChatTab
        projectId="project-1"
        privacyMode={false}
        initialHistory={[]}
        initialMemories={[]}
        initialReceipts={[]}
      />,
    ),
  );
  const input = host.querySelector<HTMLTextAreaElement>('[data-nex-chat-input]');
  await act(async () => {
    Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(
      input,
      'minha pergunta',
    );
    input?.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(async () => host.querySelector<HTMLButtonElement>('[data-nex-chat-send]')?.click());
  expect(input?.value).toBe('minha pergunta');
  expect(host.querySelector('[data-nex-chat-request-error]')?.textContent).toContain(
    'Perfil alternativo bloqueado',
  );
  expect(host.querySelector('[data-nex-chat-messages]')?.textContent).not.toContain(
    'minha pergunta',
  );
  await act(async () => root.unmount());
  host.remove();
});

it('keeps the original exchange and an edited draft when the budget blocks resending', async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  const host = document.body.appendChild(document.createElement('div'));
  const root = createRoot(host);
  vi.spyOn(nexV2Client, 'sendNexV2Chat').mockResolvedValue({
    answer: '',
    source: 'unavailable',
    errorCode: 'spend_cap_exceeded',
  });
  await act(async () =>
    root.render(
      <NexChatTab
        projectId="project-1"
        privacyMode={false}
        initialHistory={[
          { sequence: 1, role: 'user', content: 'pergunta antiga' },
          { sequence: 2, role: 'assistant', content: 'resposta antiga' },
        ]}
        initialMemories={[]}
        initialReceipts={[]}
      />,
    ),
  );
  await act(async () =>
    host.querySelector<HTMLButtonElement>('[data-nex-chat-edit-latest]')?.click(),
  );
  const input = host.querySelector<HTMLTextAreaElement>('[data-nex-chat-input]');
  await act(async () => {
    Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(
      input,
      'pergunta revisada',
    );
    input?.dispatchEvent(new Event('input', { bubbles: true }));
  });
  await act(async () => host.querySelector<HTMLButtonElement>('[data-nex-chat-send]')?.click());
  expect(input?.value).toBe('pergunta revisada');
  expect(host.querySelector('[data-nex-chat-messages]')?.textContent).toContain('resposta antiga');
  expect(host.querySelector('[data-nex-chat-request-error]')?.textContent).toContain(
    'orçamento configurado',
  );
  await act(async () => root.unmount());
  host.remove();
});
