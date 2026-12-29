// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, expect, it, vi } from 'vitest';
import i18n from './i18n';
import { NexHistoryPanel } from './NexHistoryPanel';
import { previewNexHistory, type NexHistoryPreview } from './nexHistoryClient';
import { authedFetch } from './nexTransport';

vi.mock('./nexTransport', () => ({ authedFetch: vi.fn() }));
const fetchHistory = vi.mocked(authedFetch);
const scope = { projectId: 'project a', conversationId: 'thread-a' };
const item = {
  user_sequence: 5,
  assistant_sequence: 8,
  created_at: '2026-01-01T01:02:03Z',
  question: 'status',
  answer: 'Done',
  source: 'nexus_snapshot',
  evidence_ids: ['event-1'],
} as const;
const preview: NexHistoryPreview = {
  project_id: scope.projectId,
  conversation_id: scope.conversationId,
  complete: true,
  external_sent: false,
  summary: [{ ...item, evidence_ids: [...item.evidence_ids] }],
  context: [
    { role: 'user', content: item.question },
    { role: 'assistant', content: item.answer },
  ],
  recovery: { enabled: false, points: [] },
};
const backup = {
  version: 1,
  persisted: true,
  project_id: scope.projectId,
  checksum_sha256: 'a'.repeat(64),
  turns: preview.context,
};
const host = document.createElement('div');
let root: ReturnType<typeof createRoot>;
const onRestore = vi.fn();
async function render(data: NexHistoryPreview) {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  document.body.appendChild(host);
  root = createRoot(host);
  fetchHistory.mockResolvedValueOnce(
    Response.json(data, { headers: { 'X-Nex-History-Exchanges': '1' } }),
  );
  await act(async () =>
    root.render(
      <NexHistoryPanel
        {...scope}
        label="test"
        archived={false}
        onClose={vi.fn()}
        onRestore={onRestore}
      />,
    ),
  );
}
afterEach(async () => {
  if (host.isConnected) {
    await act(async () => root.unmount());
    host.remove();
  }
  vi.resetAllMocks();
});
it('loads a scoped local preview and requires confirmation before importing anything', async () => {
  await render(preview);
  expect(fetchHistory.mock.calls[0]?.[0]).toBe(
    '/api/v1/nex/threads/conversation?project_id=project+a&preview=true&conversation_id=thread-a',
  );
  expect(host.textContent).toContain('#5 · status');
  expect(host.textContent).toContain('#8 · Done');
  expect(host.textContent).toContain('Referências · event-1');
  expect(document.activeElement?.textContent).toBe('Voltar às conversas');
  const input = host.querySelector<HTMLInputElement>('[data-nex-history-import]')!;
  const pick = async (content: unknown) => {
    const text = JSON.stringify(content);
    Object.defineProperty(input, 'files', {
      configurable: true,
      value: [{ size: text.length, text: async () => text }],
    });
    await act(async () => {
      input.dispatchEvent(new Event('change', { bubbles: true }));
    });
  };
  for (const invalid of [
    { ...backup, project_id: 'other' },
    { ...backup, persisted: false },
    { ...backup, turns: [...backup.turns, ...backup.turns] },
  ]) {
    await pick(invalid);
    expect(host.querySelector('[role="alert"]')?.textContent).toContain('limite de 1 par.');
    expect(host.querySelector('[data-nex-history-confirm]')).toBeNull();
  }
  await pick(backup);
  expect(host.textContent).toContain('1 par no arquivo');
  expect(fetchHistory).toHaveBeenCalledTimes(1);
  fetchHistory.mockResolvedValueOnce(Response.json({ conversation_id: 'thread-b' }));
  await act(async () =>
    host.querySelector<HTMLButtonElement>('[data-nex-history-confirm]')?.click(),
  );
  expect(fetchHistory).toHaveBeenLastCalledWith(
    '/api/v1/nex/conversation?project_id=project+a&import=true',
    {
      method: 'POST',
      retryAuth: false,
      includeJson: true,
      body: JSON.stringify({ title: 'Conversa recuperada', backup, confirmed: true }),
    },
  );
  expect(onRestore).toHaveBeenCalledExactlyOnceWith('thread-b', 'Conversa recuperada');
});
it('asks again before deleting recovery points and never replays a failed write', async () => {
  await render({
    ...preview,
    recovery: {
      enabled: true,
      points: [{ sequence: 8, created_at: item.created_at, exchanges: 1 }],
    },
  });
  const toggle = host.querySelector<HTMLButtonElement>('[data-nex-history-toggle]')!;
  await act(async () => toggle.click());
  expect(toggle.textContent).toBe('Confirmar exclusão dos pontos');
  expect(fetchHistory).toHaveBeenCalledTimes(1);
  fetchHistory.mockResolvedValueOnce(new Response(null, { status: 401 }));
  await act(async () => toggle.click());
  expect(fetchHistory).toHaveBeenCalledTimes(2);
  expect(fetchHistory.mock.calls[1]?.[0]).toBe(
    '/api/v1/nex/threads/conversation?project_id=project+a&recovery=true&conversation_id=thread-a',
  );
  expect(fetchHistory.mock.calls[1]?.[1]).toMatchObject({
    method: 'POST',
    retryAuth: false,
    body: JSON.stringify({ operation: 'disable', confirmed: true }),
  });
  expect(host.querySelector('[role="alert"]')).not.toBeNull();
  expect(onRestore).not.toHaveBeenCalled();
});
it.each([
  { project_id: 'other' },
  { conversation_id: 'other' },
  { context: null },
  { external_sent: true },
  { summary: [{ ...item, created_at: 'bad' }] },
])('rejects a malformed or foreign preview %j', async (change) => {
  fetchHistory.mockResolvedValueOnce(Response.json({ ...preview, ...change }));
  await expect(previewNexHistory(scope, new AbortController().signal)).rejects.toThrow();
});
it.each([
  ['pt-BR', 'par', 'pares'],
  ['en', 'pair', 'pairs'],
  ['es', 'par', 'pares'],
])('registers every translation and plural form in %s', (locale, single, plural) => {
  const keys = (lang: string) => Object.keys(i18n.getResourceBundle(lang, 'nexHistory')).sort();
  expect(keys(locale)).toEqual(keys('pt-BR'));
  const t = i18n.getFixedT(locale, 'nexHistory');
  expect(t('pair', { count: 1, total: '1' })).toBe('1 ' + single);
  expect(t('pair', { count: 2, total: '2' })).toBe('2 ' + plural);
});
