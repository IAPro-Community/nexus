// @vitest-environment jsdom
import { afterEach, expect, it, vi } from 'vitest';
import {
  dueNote,
  localReminderValue,
  notebookKey,
  noteExcerpt,
  noteLimit,
  readNotes,
  writeNotes,
  type LocalNote,
} from './nexNoteStorage';

const key = notebookKey('scope');
const note: LocalNote = {
  id: '4'.repeat(32),
  text: 'Meeting minutes',
  origin: 'Notes',
  zone: 'UTC',
  reminder: Date.UTC(2026, 10, 10, 23, 54),
  done: false,
};

afterEach(() => {
  vi.restoreAllMocks();
  localStorage.clear();
});

it('uses one explicit scope and refuses stale writes or deletions', async () => {
  const before = readNotes(key);
  expect(before.status).toBe('disabled');
  expect(localStorage.length).toBe(0);
  expect(await writeNotes(key, before, [])).toBe('ok');
  const original = readNotes(key);
  expect(await writeNotes(key, original, [note])).toBe('ok');
  expect(await writeNotes(key, original, [])).toBe('changed');
  expect(await writeNotes(key, original, null)).toBe('changed');
  expect(readNotes(key).items).toEqual([note]);
  expect(readNotes(notebookKey('')).status).toBe('disabled');
  expect(readNotes(notebookKey('scope:')).status).toBe('disabled');
  expect(await writeNotes(key, readNotes(key), null)).toBe('ok');
  expect(localStorage.length).toBe(0);
});

it.each([
  '{',
  'null',
  'false',
  '[null]',
  JSON.stringify([note, note]),
  JSON.stringify([{ ...note, text: 'x'.repeat(2001) }]),
  JSON.stringify([{ ...note, zone: 'unrecognized' }]),
  JSON.stringify([{ ...note, reminder: 1111111111111111 }]),
  JSON.stringify([{ ...note, done: 'false' }]),
])('preserves invalid entries and refuses to silently overwrite them %#', async (raw) => {
  localStorage.setItem(key, raw);
  const before = readNotes(key);
  expect(before.status).toBe('corrupt');
  expect(before.items).toEqual([]);
  expect(await writeNotes(key, before, [])).toBe('failed');
  expect(localStorage.getItem(key)).toBe(raw);
  expect(await writeNotes(key, before, null)).toBe('ok');
});

it('fails closed when storage is unavailable or full', async () => {
  const before = readNotes(key);
  expect(await writeNotes(key, before, Array(noteLimit + 1).fill(note))).toBe('failed');
  vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
    throw new Error('full');
  });
  expect(await writeNotes(key, before, [note])).toBe('failed');
  expect(localStorage.length).toBe(0);
  vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
    throw new Error('denied');
  });
  expect(readNotes(key).status).toBe('blocked');
  expect(await writeNotes(key, before, null)).toBe('failed');
});

it('round trips datetime-local in the host zone and never fires a completed item', () => {
  const input = '2027-02-04T14:23';
  expect(localReminderValue(Date.parse(input))).toBe(input);
  expect(localReminderValue(null)).toBe('');
  expect(dueNote(note, note.reminder! - 1)).toBe(false);
  expect(dueNote(note, note.reminder!)).toBe(true);
  expect(dueNote({ ...note, done: true }, note.reminder!)).toBe(false);
  expect(dueNote({ ...note, reminder: null }, note.reminder!)).toBe(false);
});

it('returns a bounded excerpt near the match or finds a source', () => {
  const long = { ...note, text: 'a'.repeat(400) + ' FOUND ' + 'x'.repeat(400) };
  expect(noteExcerpt(long, 'found')).toMatch(/^…a+ FOUND x+…$/);
  expect(noteExcerpt(long, 'notes')?.length).toBeLessThan(115);
  expect(noteExcerpt(long, 'unrelated')).toBeNull();
});
