// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { beforeEach, afterEach, it, expect, vi } from 'vitest';
import i18n from './i18n';
import { NexChatTab } from './NexChatTab';
import { authedFetch } from './nexTransport';
import type { NexV2ChatTurn } from './nexV2Types';

// The microphone asks for its own settings; NexChatDictation.test.tsx covers it.
vi.mock('./NexDictation', () => ({ default: () => null }));
vi.mock('./nexTransport', () => ({ authedFetch: vi.fn() }));
const fetch = vi.mocked(authedFetch);
const settings = vi.fn();
const workspace = vi.fn();
const resolved = vi.fn();
const history: NexV2ChatTurn[] = [
  { role: 'user', content: 'Quanto gastei?', sequence: 1 },
  {
    role: 'assistant',
    content: 'Projeto Atlas · US$ 20,00',
    sequence: 2,
    source: 'nexus_snapshot',
    provider: 'internal-profile',
  },
];
let root: Root;
let host: HTMLDivElement;
const control = (key: string) => host.querySelector<HTMLButtonElement>(`[data-nex-${key}]`)!;
const input = () => host.querySelector<HTMLTextAreaElement>('[data-nex-chat-input]')!;
const click = (key: string) => act(async () => control(key).click());
const render = (privacy: boolean, id = 'project-secret') =>
  act(async () => {
    root.render(
      <NexChatTab
        privacyMode={privacy}
        projectId={id}
        conversationId="private-thread"
        conversationLabel="confidential-label"
        initialHistory={id === 'project-secret' ? history : []}
        initialMemories={[]}
        initialReceipts={[]}
        onSelectThread={vi.fn()}
        onOpenSettings={settings}
        onOpenWorkspaceChat={workspace}
        onReplyResolved={resolved}
      />,
    );
  });
async function fill(text: string) {
  await act(async () => {
    Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(
      input(),
      text,
    );
    input().dispatchEvent(new Event('input', { bubbles: true }));
  });
}
beforeEach(() => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  await i18n.changeLanguage('pt-BR');
  vi.resetAllMocks();
});

it.each([
  ['pt-BR', 'O chat está oculto'],
  ['en', 'Chat is hidden'],
  ['es', 'El chat está oculto'],
])('keeps all chat data and actions out of the private DOM in %s', async (language, notice) => {
  await i18n.changeLanguage(language);
  await render(false);
  await fill('private draft');
  await click('memory-toggle');
  await render(true);
  expect(host.querySelector('[role="status"]')?.textContent).toContain(notice);
  expect(host.querySelectorAll('button')).toHaveLength(1);
  expect(
    host.querySelector(
      'input, textarea, [role="log"], [data-nex-writing-open], [data-nex-chat-copy]',
    ),
  ).toBeNull();
  for (const fragment of [
    'private draft',
    'Quanto gastei',
    'Atlas',
    '20,00',
    'internal-profile',
    'private-thread',
    'project-secret',
    'confidential-label',
  ])
    expect(host.innerHTML).not.toContain(fragment);
  await act(async () => host.querySelector('button')!.click());
  expect(settings).toHaveBeenCalledOnce();
  expect(workspace).not.toHaveBeenCalled();
  await render(false);
  expect(input().value).toBe('private draft');
  expect(host.textContent).toContain('Atlas');
  expect(fetch).not.toHaveBeenCalled();
});

it('does not fetch a private thread, personal memory or receipts on private mount', async () => {
  await act(async () => root.render(<NexChatTab privacyMode projectId="private-project" />));
  expect(control('chat-private')).not.toBeNull();
  expect(fetch).not.toHaveBeenCalled();
});

it('keeps saved and temporary drafts separate, dropping both when the project changes in privacy', async () => {
  await render(false);
  await fill('saved draft');
  await click('chat-persistence-toggle');
  await fill('temporary draft');
  await render(true);
  expect(input()).toBeNull();
  await render(false);
  expect(input().value).toBe('temporary draft');
  await click('chat-persistence-toggle');
  expect(input().value).toBe('saved draft');
  await render(true);
  await render(true, 'other');
  await render(false, 'other');
  expect(input().value).toBe('');
  expect(host.textContent).not.toContain('Atlas');
  await click('chat-persistence-toggle');
  expect(input().value).toBe('');
  expect(fetch).not.toHaveBeenCalled();
});

it.each([true, false])(
  'interrupts pending saved=%s requests without replaying or accepting late answers',
  async (saved) => {
    let finish!: (value: Response) => void;
    fetch.mockImplementationOnce(
      () =>
        new Promise((resolve) => {
          finish = resolve;
        }),
    );
    await render(false);
    if (!saved) await click('chat-persistence-toggle');
    await fill('waiting for provider');
    await click('chat-send');
    const signal = fetch.mock.calls[0][1]?.signal;
    expect(signal?.aborted).toBe(false);
    await render(true);
    expect(signal?.aborted).toBe(true);
    expect(input()).toBeNull();
    await render(false);
    await act(async () =>
      finish(
        new Response(
          JSON.stringify({ answer: 'late answer', source: 'configured_model', user_sequence: 3 }),
        ),
      ),
    );
    expect(input().value).toBe('waiting for provider');
    expect(control('chat-edit-error')?.dataset.nexChatEditError).toBe('interrupted');
    expect(host.textContent).not.toContain('late answer');
    expect(host.textContent?.includes('Atlas')).toBe(saved);
    expect(resolved).not.toHaveBeenCalled();
    expect(fetch).toHaveBeenCalledOnce();
  },
);
