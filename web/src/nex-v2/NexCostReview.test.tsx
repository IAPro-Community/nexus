// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import './i18n';
import { NexChatTab } from './NexChatTab';
import { sendNexV2Chat } from './nexV2Client';
import { authedFetch } from './nexTransport';

vi.mock('./nexTransport', () => ({ authedFetch: vi.fn() }));
const token = 'ABCDEFGHIJKLMNOPQRSTUVWXYZ';
const estimate = {
  provider: 'codex',
  profile: 'backup',
  model: 'demo',
  fallback: true,
  source: 'provider_history',
  estimated_microusd: 1500,
  samples: 3,
};
const challenge = (cost: unknown = estimate, expires = Date.now() + 120000) =>
  new Response(
    JSON.stringify({
      error: 'spend_confirmation_required',
      cost_estimate: cost,
      cost_confirmation: { token, expires_at: new Date(expires).toISOString() },
    }),
    { status: 402 },
  );
const fetch = vi.mocked(authedFetch);
let root: Root;
let host: HTMLDivElement;
const button = (key: string) => host.querySelector<HTMLButtonElement>(`[data-nex-${key}]`)!;
const click = (key: string) => act(async () => button(key).click());
const input = () => host.querySelector<HTMLTextAreaElement>('[data-nex-chat-input]')!;
const render = (id = 'c', privacyMode = false) =>
  act(async () => {
    root.render(
      <NexChatTab
        projectId="p"
        conversationId={id}
        privacyMode={privacyMode}
        initialHistory={[]}
        initialMemories={[]}
        initialReceipts={[]}
      />,
    );
  });
const submit = async () => {
  await act(async () => {
    Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(
      input(),
      'Explique esta ideia',
    );
    input().dispatchEvent(new Event('input', { bubbles: true }));
  });
  await click('chat-send');
};
beforeEach(() => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  fetch.mockReset();
  vi.useRealTimers();
});

it('requires an explicit cost confirmation and sends only one request with the same id and token', async () => {
  fetch.mockResolvedValueOnce(challenge()).mockResolvedValueOnce(
    new Response(JSON.stringify({ source: 'configured_model', answer: 'ok', user_sequence: 1 }), {
      status: 200,
    }),
  );
  await render();
  await submit();
  expect(document.activeElement).toBe(button('cost-cancel'));
  expect(host.textContent).toContain('backup');
  expect(host.textContent).toContain('0,0015');
  expect(host.textContent).not.toContain(token);
  expect(fetch).toHaveBeenCalledOnce();
  await act(async () => {
    const confirm = button('cost-confirm');
    confirm.click();
    confirm.click();
  });
  expect(fetch).toHaveBeenCalledTimes(2);
  const bodies = fetch.mock.calls.map(([, init]) => JSON.parse(String(init?.body)));
  expect(bodies[0].request_id).toBeTruthy();
  expect(bodies[0].cost_confirmation_token).toBeUndefined();
  expect(bodies[1]).toEqual({ ...bodies[0], cost_confirmation_token: token });
  expect(host.querySelectorAll('[data-role="user"]')).toHaveLength(1);
});

it('explains unknown pricing without treating it as free, and cancels back to the temporary draft', async () => {
  fetch.mockResolvedValueOnce(
    challenge({ ...estimate, source: 'unknown', estimated_microusd: undefined, samples: 0 }),
  );
  await render();
  await click('chat-persistence-toggle');
  await submit();
  expect(host.textContent).toContain('desconhecido');
  await act(async () => {
    button('cost-cancel').dispatchEvent(
      new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }),
    );
  });
  expect(document.activeElement).toBe(input());
  expect(input().value).toBe('Explique esta ideia');
  expect(fetch).toHaveBeenCalledOnce();
  expect(JSON.parse(String(fetch.mock.calls[0][1]?.body)).persist).toBe(false);
});

it('expires the confirmation and removes it entirely after a conversation switch', async () => {
  vi.useFakeTimers();
  fetch.mockResolvedValueOnce(challenge(estimate, Date.now() + 1500));
  await render();
  await submit();
  await act(async () => vi.advanceTimersByTimeAsync(1600));
  expect(button('cost-confirm').disabled).toBe(true);
  await click('cost-confirm');
  await render('other');
  expect(button('cost-confirm')).toBeNull();
  expect(input().value).toBe('');
  expect(fetch).toHaveBeenCalledOnce();
});

it('does not disclose fallback profile or amount in privacy mode', async () => {
  fetch.mockResolvedValueOnce(challenge());
  await render();
  await submit();
  expect(button('cost-confirm')).not.toBeNull();
  await render('c', true);
  expect(button('cost-confirm')).toBeNull();
  expect(host.textContent).not.toContain('backup');
  expect(input()).toBeNull();
  await render();
  expect(button('cost-confirm')).toBeNull();
  expect(input().value).toBe('Explique esta ideia');
  expect(fetch).toHaveBeenCalledOnce();
});

it.each([
  null,
  { ...estimate, profile: '' },
  { ...estimate, fallback: false },
  { ...estimate, estimated_microusd: -2 },
  { ...estimate, source: 'unknown' },
])('does not offer confirmation for malformed quotes %j', async (cost) => {
  fetch.mockResolvedValueOnce(challenge(cost));
  const result = await sendNexV2Chat('hi', []);
  expect(result.errorCode).toBe('spend_confirmation_required');
  expect(result.costConfirmation).toBeUndefined();
  expect(fetch).toHaveBeenCalledOnce();
});
