// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import i18n from './i18n';
import { NexLocalNotes } from './NexLocalNotes';
import { notebookKey, readNotes } from './nexNoteStorage';

let root: Root;
let host: HTMLDivElement;
const key = notebookKey('alpha');
const privateText = 'private note, do not share';
const clipboard = Object.getOwnPropertyDescriptor(navigator, 'clipboard');
const writeText = vi.fn();
const fetch = vi.fn();
const control = (name: string) => host.querySelector<HTMLInputElement>('[data-note-' + name + ']')!;
const click = (name: string) => act(async () => control(name).click());
const render = (projectId = 'alpha', privacy = false) =>
  act(async () => {
    root.render(<NexLocalNotes projectId={projectId} privacy={privacy} />);
  });
const change = (name: string, value: string) =>
  act(async () => {
    const el = control(name);
    const setter = Object.getOwnPropertyDescriptor(Object.getPrototypeOf(el), 'value')!.set!;
    setter.call(el, value);
    el.dispatchEvent(new Event('input', { bubbles: true }));
  });
async function addNote(reminder?: string) {
  await render();
  host.querySelector('details')!.open = true;
  await click('enable');
  await click('new');
  await change('text', privateText);
  await change('origin', 'Meeting');
  if (reminder) await change('reminder', reminder);
  await click('save');
}
beforeEach(async () => {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  await i18n.changeLanguage('pt-BR');
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
  vi.stubGlobal('fetch', fetch);
  Object.defineProperty(navigator, 'clipboard', { configurable: true, value: { writeText } });
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  if (clipboard) Object.defineProperty(navigator, 'clipboard', clipboard);
  else Reflect.deleteProperty(navigator, 'clipboard');
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
  vi.useRealTimers();
  localStorage.clear();
  expect(fetch).not.toHaveBeenCalled();
  vi.clearAllMocks();
});
it('requires opt-in and never reads notes in privacy mode', async () => {
  const get = vi.spyOn(Storage.prototype, 'getItem');
  await render('alpha', true);
  expect(host.childElementCount).toBe(0);
  expect(get).not.toHaveBeenCalled();
  await render();
  expect(control('enable')).toBeTruthy();
  expect(control('new')).toBeNull();
  expect(localStorage.length).toBe(0);
});

it('persists only within the active project and clears draft state across scope or privacy changes', async () => {
  await addNote();
  expect(readNotes(key).items[0]).toMatchObject({
    text: privateText,
    origin: 'Meeting',
    done: false,
  });
  expect(localStorage.length).toBe(1);
  await click('open');
  await change('text', 'unsaved');
  await render('beta');
  expect(host.innerHTML).not.toContain(privateText);
  expect(control('text')).toBeNull();
  expect(control('enable')).toBeTruthy();
  await render();
  expect(control('item').textContent).toContain(privateText);
  await render('alpha', true);
  expect(host.innerHTML).toBe('');
  expect(readNotes(key).items).toHaveLength(1);
});
it('opens search from the keyboard and copies only the full selected note', async () => {
  await addNote();
  host.querySelector('details')!.open = false;
  window.dispatchEvent(new KeyboardEvent('keydown', { ctrlKey: true, shiftKey: true, key: 'F' }));
  expect(host.querySelector('details')!.open).toBe(true);
  expect(document.activeElement).toBe(control('search'));
  await change('search', 'miss');
  expect(control('item')).toBeNull();
  await change('search', 'MEET');
  expect(control('item')).toBeTruthy();
  expect(writeText).not.toHaveBeenCalled();
  await click('copy');
  expect(writeText).toHaveBeenCalledExactlyOnceWith(privateText);
  await click('open');
  await change('text', 'edited');
  await click('save');
  expect(readNotes(key).items.map((x) => x.text)).toEqual(['edited']);
});

it('signals due notes, snoozes and excludes completed tasks', async () => {
  vi.useFakeTimers();
  vi.setSystemTime(new Date('2027-02-04T14:22:59'));
  await addNote('2027-02-04T14:23');
  const due = () => control('item').getAttribute('data-nex-note-due');
  expect(due()).toBe('false');
  await act(async () => vi.advanceTimersByTime(1000));
  expect(due()).toBe('true');
  await click('snooze');
  expect(due()).toBe('false');
  expect(readNotes(key).items[0].reminder).toBe(Date.now() + 3600000);
  await click('check');
  await act(async () => vi.advanceTimersByTime(3600000));
  expect(due()).toBe('false');
  await click('check');
  expect(due()).toBe('true');
});

it('requires separate confirmation to delete or revoke', async () => {
  await addNote();
  await click('delete');
  expect(document.activeElement).toBe(control('cancel'));
  await click('cancel');
  expect(readNotes(key).items).toHaveLength(1);
  await click('delete');
  await click('confirm');
  expect(readNotes(key).items).toEqual([]);
  await click('revoke');
  expect(readNotes(key).status).toBe('enabled');
  await click('confirm');
  expect(localStorage.getItem(key)).toBeNull();
  expect(control('enable')).toBeTruthy();
});

it('preserves an edited draft on write failure and blocks stale writes after another tab changes it', async () => {
  await addNote();
  await click('open');
  await change('text', 'draft text');
  vi.spyOn(Storage.prototype, 'setItem').mockImplementationOnce(() => {
    throw new Error('full');
  });
  await click('save');
  expect(host.querySelector('[role=alert]')).toBeTruthy();
  expect(control('text').value).toBe('draft text');
  expect(readNotes(key).items[0].text).toBe(privateText);
  localStorage.setItem(key, '[]');
  await click('save');
  expect(control('save').disabled).toBe(true);
  expect(control('text').value).toBe('draft text');
  expect(control('cancel').disabled).toBe(false);
  localStorage.removeItem(key);
  await act(async () => {
    window.dispatchEvent(new StorageEvent('storage', { key }));
  });
  expect(control('text')).toBeNull();
  expect(control('enable')).toBeTruthy();
});

it.each([
  ['pt-BR', 'sem projeto', 'projeto atual'],
  ['en', 'outside any project', 'current project'],
  ['es', 'sin proyecto', 'proyecto actual'],
])(
  'labels the personal and project scopes before and after consent in %s',
  async (language, personal, project) => {
    await i18n.changeLanguage(language);
    await render('');
    expect(control('scope').textContent).toContain(personal);
    await click('enable');
    expect(control('scope').textContent).toContain(personal);
    expect(readNotes(notebookKey('')).status).toBe('enabled');
    await render('alpha');
    expect(control('scope').textContent).toContain(project);
    expect(control('enable')).toBeTruthy();
    await click('enable');
    expect(control('scope').textContent).toContain(project);
    await click('revoke');
    await click('confirm');
    expect(readNotes(notebookKey('')).status).toBe('enabled');
  },
);
