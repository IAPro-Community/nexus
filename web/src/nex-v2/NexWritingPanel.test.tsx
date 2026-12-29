// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import i18n from './i18n';
import { NexChatTab } from './NexChatTab';
import NexWritingPanel from './NexWritingPanel';
import { authedFetch } from './nexTransport';
import { sendNexV2Chat } from './nexV2Client';

vi.mock('./nexTransport', () => ({ authedFetch: vi.fn() }));
const fetch = vi.mocked(authedFetch);
const text = 'Rascunho sigiloso para teste.';
const primary = {
  provider: 'demo',
  profile: 'example',
  model: 'fixture',
  fallback: false,
  source: 'unknown',
  samples: 0,
};
const fallback = {
  ...primary,
  fallback: true,
  source: 'provider_history',
  samples: 4,
  estimated_microusd: 2000,
};
const token = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ';
const binding = 'a'.repeat(64);
const target = { writing_destination: 'review.example.test', writing_binding: binding };
const response = (payload: unknown, status = 200) =>
  new Response(JSON.stringify(payload), { status });
const quote = (estimate: unknown = primary) => response({ ...target, cost_estimate: estimate });
const challenge = (estimate: unknown = fallback) =>
  response(
    {
      error: 'spend_confirmation_required',
      cost_estimate: estimate,
      cost_confirmation: { token, expires_at: new Date(Date.now() + 120000).toISOString() },
    },
    402,
  );
let root: Root;
let host: HTMLDivElement;
const button = (name: string) => host.querySelector<HTMLButtonElement>(`[data-nex-${name}]`)!;
const click = (name = 'writing-submit') => act(async () => button(name).click());
const original = () => host.querySelector<HTMLTextAreaElement>('[data-nex-writing-input]')!;
const body = (index: number) => JSON.parse(String(fetch.mock.calls[index][1]?.body));
const render = (value = text) =>
  act(async () => {
    root.render(<NexWritingPanel initialText={value} projectId="p" onClose={vi.fn()} />);
  });
const chat = (projectId = 'p', privacyMode = false) =>
  act(async () => {
    root.render(
      <NexChatTab
        projectId={projectId}
        privacyMode={privacyMode}
        initialHistory={[]}
        initialMemories={[]}
        initialReceipts={[]}
      />,
    );
  });
beforeEach(() => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  await i18n.changeLanguage('pt-BR');
  fetch.mockReset();
});

it.each([
  ['pt-BR', 'Escrita e tradução', 'desconhecido'],
  ['en', 'Writing and translation', 'unknown'],
  ['es', 'Redacción y traducción', 'desconoce'],
])('requires review before sending any draft text in %s', async (language, title, unknown) => {
  await i18n.changeLanguage(language);
  fetch
    .mockResolvedValueOnce(quote())
    .mockResolvedValueOnce(quote())
    .mockResolvedValueOnce(response({ source: 'configured_model', answer: '<a>revisado</a>' }));
  await render();
  expect(host.textContent).toContain(title);
  expect(fetch).not.toHaveBeenCalled();
  await click();
  expect(body(0)).toEqual({ project_id: 'p', cost_preview: true });
  expect(host.textContent).toContain('demo · example · fixture');
  expect(host.textContent).toContain(target.writing_destination);
  expect(host.textContent).not.toContain(binding);
  expect(host.textContent).toContain(unknown);
  expect(host.textContent).toContain(text);
  expect(fetch).toHaveBeenCalledOnce();
  await act(async () => {
    const confirm = button('writing-submit');
    confirm.click();
    confirm.click();
  });
  expect(fetch.mock.calls.map(([url]) => url)).toEqual([
    '/api/v1/nex/writing',
    '/api/v1/nex/writing',
    '/api/v1/nex/writing',
  ]);
  expect(
    fetch.mock.calls.every(
      ([, options]) => options?.redirect === 'error' && options.retryAuth === false,
    ),
  ).toBe(true);
  expect(body(1)).toEqual({ ...body(0), writing_binding: binding });
  expect(body(2)).toMatchObject({
    language,
    project_id: 'p',
    persist: false,
    history: [],
    include_project_context: false,
    writing_provider: 'demo',
    writing_binding: binding,
    writing_profile: 'example',
    writing_model: 'fixture',
  });
  expect(body(2).message).toMatch(/^\[NEX-WRITING\]\n/);
  expect(body(2).message.endsWith(text)).toBe(true);
  expect(host.textContent).toContain(text);
  expect(host.textContent).toContain('<a>revisado</a>');
  expect(host.querySelector('a')).toBeNull();
});

it('presents only the selected draft and restores the full chat unchanged on cancel', async () => {
  await chat();
  const input = () => host.querySelector<HTMLTextAreaElement>('[data-nex-chat-input]')!;
  await act(async () => {
    Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(
      input(),
      text,
    );
    input().dispatchEvent(new Event('input', { bubbles: true }));
    input().setSelectionRange(0, 8);
  });
  await click('writing-open');
  expect(original().value).toBe('Rascunho');
  await click('writing-back');
  expect(input().value).toBe(text);
  expect(document.activeElement).toBe(button('writing-open'));
  expect(fetch).not.toHaveBeenCalled();
});

it.each([true, false])(
  'aborts a pending quote and drops the editor on privacy or scope switch (%s)',
  async (privacy) => {
    fetch.mockImplementationOnce(() => new Promise(() => {}));
    await chat();
    await click('writing-open');
    await act(async () => {
      Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(
        original(),
        text,
      );
      original().dispatchEvent(new Event('input', { bubbles: true }));
    });
    await click();
    const signal = fetch.mock.calls[0][1]?.signal;
    await chat(privacy ? 'p' : 'other', privacy);
    expect(signal?.aborted).toBe(true);
    expect(original()).toBeNull();
    await chat();
    expect(original()).toBeNull();
    expect(fetch).toHaveBeenCalledOnce();
  },
);

it.each([
  response({}, 404),
  response({}, 402),
  quote(null),
  response({ cost_estimate: primary }),
  response({ ...target, writing_destination: '', cost_estimate: primary }),
  response({ ...target, writing_binding: undefined, cost_estimate: primary }),
  response({ ...target, writing_binding: 'x'.repeat(64), cost_estimate: primary }),
  quote({ ...primary, provider: '' }),
  quote({ ...primary, fallback: 'false' }),
  quote({ ...primary, estimated_microusd: 1 }),
  quote({ ...fallback, samples: 0 }),
])('never offers to send on incompatible, refused or malformed previews %#', async (preview) => {
  fetch.mockResolvedValueOnce(preview);
  await render();
  await click();
  expect(host.querySelector('[role="alert"]')?.textContent).toContain('não foi enviado');
  expect(original().value).toBe(text);
  expect(fetch).toHaveBeenCalledOnce();
  expect(body(0)).toEqual({ project_id: 'p', cost_preview: true });
});

it('identifies unsupported CLI isolation before sending text', async () => {
  fetch.mockResolvedValueOnce(response({ error: 'writing_isolation_unavailable' }, 503));
  await render();
  await click();
  expect(host.querySelector('[role="alert"]')?.textContent).toContain('CLI');
  expect(host.textContent).toContain('HTTP');
  expect(original().value).toBe(text);
  expect(body(0)).toEqual({ project_id: 'p', cost_preview: true });
  expect(fetch).toHaveBeenCalledOnce();
});

it('requires a separate, one-shot approval for the alternate profile', async () => {
  fetch
    .mockResolvedValueOnce(quote(fallback))
    .mockResolvedValueOnce(quote(fallback))
    .mockResolvedValueOnce(challenge())
    .mockResolvedValueOnce(response({ source: 'configured_model', answer: 'Revisado.' }));
  await render();
  await click();
  expect(host.textContent).toContain('0,002');
  await click();
  expect(fetch).toHaveBeenCalledTimes(3);
  expect(document.activeElement).toBe(button('cost-cancel'));
  expect(host.textContent).not.toContain(token);
  await click('cost-confirm');
  expect(body(1).writing_binding).toBe(binding);
  expect(body(2).writing_binding).toBe(binding);
  expect(body(3)).toEqual({ ...body(2), cost_confirmation_token: token });
  expect(host.textContent).toContain('Revisado.');
});

it.each([
  response({ error: 'writing_route_changed' }, 409),
  challenge({ ...fallback, provider: 'different' }),
  challenge({ ...fallback, estimated_microusd: 2100 }),
  response({ source: 'nexus_snapshot', answer: 'local action' }),
])('requires a new review after target changes or an invalid response %#', async (reply) => {
  fetch
    .mockResolvedValueOnce(quote(fallback))
    .mockResolvedValueOnce(quote(fallback))
    .mockResolvedValueOnce(reply);
  await render();
  await click();
  await click();
  expect(original().value).toBe(text);
  expect(button('cost-confirm')).toBeNull();
  expect(host.querySelector('[role="alert"]')).not.toBeNull();
  expect(fetch).toHaveBeenCalledTimes(3);
});

it.each([
  response({ error: 'writing_route_changed' }, 409),
  response({ ...target, writing_destination: 'other.example.test', cost_estimate: primary }),
  response({ ...target, writing_binding: 'b'.repeat(64), cost_estimate: primary }),
  quote({ ...primary, model: 'other' }),
  quote({ ...primary, source: 'provider_history', estimated_microusd: 100, samples: 2 }),
])('withholds the text when the second preview changes or expires %#', async (fresh) => {
  fetch.mockResolvedValueOnce(quote()).mockResolvedValueOnce(fresh);
  await render();
  await click();
  await click();
  expect(fetch).toHaveBeenCalledTimes(2);
  expect(body(1)).toEqual({ project_id: 'p', cost_preview: true, writing_binding: binding });
  expect(original().value).toBe(text);
  expect(host.querySelector('[role="alert"]')?.textContent).toContain('expirou');
});

it('blocks oversized UTF-8 with no truncation or text sent', async () => {
  const large = '漢'.repeat(3000);
  await render(large);
  expect(button('writing-submit').disabled).toBe(true);
  expect(original().value).toBe(large);
  expect(fetch).not.toHaveBeenCalled();
});

it('refuses persistence and strips temporary history from writing requests', async () => {
  const message = '[NEX-WRITING]\n' + text;
  const writing = { provider: 'example', profile: '', binding };
  expect(
    (await sendNexV2Chat(message, [], 'p', { writing: { ...writing, binding: '' } })).errorCode,
  ).toBe('invalid_request');
  expect((await sendNexV2Chat(message, [], 'p', { persist: true, writing })).errorCode).toBe(
    'invalid_request',
  );
  expect((await sendNexV2Chat(text, [], 'p', { writing })).errorCode).toBe('invalid_request');
  expect(fetch).not.toHaveBeenCalled();
  fetch.mockResolvedValueOnce(response({}, 404));
  await sendNexV2Chat(
    message,
    [
      { role: 'user', content: 'private' },
      { role: 'assistant', content: 'reply' },
    ],
    'p',
    { writing, conversationId: 'other' },
  );
  expect(body(0).history).toEqual([]);
  expect(body(0).conversation_id).toBeUndefined();
  expect(body(0).writing_model).toBe('');
  expect(fetch).toHaveBeenCalledOnce();
  expect(fetch.mock.calls[0][0]).toBe('/api/v1/nex/writing');
});
