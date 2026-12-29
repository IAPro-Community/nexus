// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import i18n from './i18n';
import './nexMeetingMessages';
import NexMeetingPanel from './NexMeetingPanel';
import { NexLocalNotes } from './NexLocalNotes';
import { notebookKey } from './nexNoteStorage';

let host: HTMLDivElement;
let root: Root;
const save = vi.fn();
const cancel = vi.fn();
const fetch = vi.fn();
const control = (key: string) =>
  host.querySelector<HTMLInputElement>('[data-meeting-' + key + ']')!;
const click = (key: string) => act(async () => control(key).click());
const input = (text: string) =>
  act(async () => {
    const field = control('notes');
    Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')!.set!.call(field, text);
    field.dispatchEvent(new Event('input', { bubbles: true }));
  });
const render = (remaining = 4) =>
  act(async () => {
    root.render(
      <NexMeetingPanel remaining={remaining} busy={false} onSave={save} onCancel={cancel} />,
    );
  });
beforeEach(async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  await i18n.changeLanguage('pt-BR');
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
  vi.stubGlobal('fetch', fetch);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  expect(fetch).not.toHaveBeenCalled();
  vi.clearAllMocks();
  vi.unstubAllGlobals();
  localStorage.clear();
});
it('blocks over-capacity batches and invalidates consent when returning to review', async () => {
  await render(0);
  await input('Aprovar orçamento | Ana | 2031-04-30 13:30');
  await click('prepare');
  expect(control('review').disabled).toBe(true);
  await click('select');
  expect(control('review').disabled).toBe(true);
  expect(host.querySelector('[role=alert]')).toBeTruthy();
  await render();
  await click('review');
  expect(control('confirm').disabled).toBe(true);
  await click('consent');
  await click('back');
  await click('review');
  expect(control('consent').checked).toBe(false);
  expect(save).not.toHaveBeenCalled();
  await click('consent');
  await click('confirm');
  expect(save).toHaveBeenCalledExactlyOnceWith([
    expect.objectContaining({
      text: 'Aprovar orçamento\nResponsável · Ana',
      reminder: Date.parse('2031-04-30T13:30'),
      done: false,
    }),
  ]);
  expect(control('confirm').disabled).toBe(true);
});
it('rejects malformed input without losing the original and discards without saving', async () => {
  await render();
  await input('Decisão | Ana | amanhã');
  await click('prepare');
  expect(host.querySelector('[role=alert]')).toBeTruthy();
  expect(control('notes').value).toContain('amanhã');
  await input('Validar prazo');
  await click('prepare');
  await click('select');
  await click('review');
  await click('consent');
  await click('cancel');
  expect(cancel).toHaveBeenCalledOnce();
  expect(save).not.toHaveBeenCalled();
  expect(localStorage.length).toBe(0);
});
it('only exposes the entry point in an enabled notebook with privacy off', async () => {
  const renderNotebook = (projectId: string, privacy = false) =>
    act(async () => {
      root.render(<NexLocalNotes projectId={projectId} privacy={privacy} />);
    });
  localStorage.setItem(notebookKey('a'), '[]');
  await renderNotebook('a');
  expect(control('open')).toBeTruthy();
  await renderNotebook('a', true);
  expect(control('open')).toBeNull();
  await renderNotebook('b');
  expect(control('open')).toBeNull();
});
it.each([
  ['en', 'Separate decisions'],
  ['es', 'Separar decisiones'],
  ['pt-BR', 'Separar decisões'],
])('uses %s for meeting review', async (language, label) => {
  await i18n.changeLanguage(language);
  await render();
  expect(control('prepare').textContent).toBe(label);
});
