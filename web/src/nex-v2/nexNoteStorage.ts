// This opt-in notebook stays in the current web profile. It never feeds the chat,
// @personal, an index, or the system notification service.
export interface LocalNote {
  id: string;
  text: string;
  origin: string;
  zone: string;
  reminder: number | null;
  done: boolean;
}

export const noteLimit = 100;
export const textLimit = 2000;
export const originLimit = 100;
export const notebookKey = (projectId: string) => 'nexus:nex:notes:v1:' + JSON.stringify(projectId);

export type Notebook = {
  raw: string | null;
  status: 'disabled' | 'enabled' | 'corrupt' | 'blocked';
  items: LocalNote[];
};

function validNote(value: unknown): value is LocalNote {
  if (!value || typeof value !== 'object') return false;
  const note = value as Partial<LocalNote>;
  if (
    typeof note.id !== 'string' ||
    !/^[0-9a-f-]{32,36}$/.test(note.id) ||
    typeof note.text !== 'string' ||
    !note.text.trim() ||
    note.text.length > textLimit ||
    typeof note.origin !== 'string' ||
    note.origin.length > originLimit ||
    typeof note.done !== 'boolean' ||
    typeof note.zone !== 'string' ||
    !note.zone ||
    note.zone.length > 80 ||
    (note.reminder !== null &&
      (typeof note.reminder !== 'number' ||
        !Number.isSafeInteger(note.reminder) ||
        note.reminder < 0 ||
        note.reminder > 253402300799999))
  )
    return false;
  try {
    new Intl.DateTimeFormat('en', { timeZone: note.zone });
    return true;
  } catch {
    return false;
  }
}

export function readNotes(key: string): Notebook {
  let raw: string | null = null;
  try {
    raw = localStorage.getItem(key);
    if (raw === null) return { status: 'disabled', raw, items: [] };
    if (raw.length <= 1500000) {
      const items: unknown = JSON.parse(raw);
      if (
        Array.isArray(items) &&
        items.length <= noteLimit &&
        items.every(validNote) &&
        new Set(items.map((item) => item.id)).size === items.length
      ) {
        return { status: 'enabled', raw, items };
      }
    }
  } catch {
    if (raw === null) return { status: 'blocked', raw, items: [] };
  }
  return { status: 'corrupt', raw, items: [] };
}

export async function writeNotes(key: string, before: Notebook, items: LocalNote[] | null) {
  const commit = (): 'changed' | 'failed' | 'ok' => {
    if (before.status === 'blocked' || (before.status === 'corrupt' && items !== null))
      return 'failed';
    if (localStorage.getItem(key) !== before.raw) return 'changed';
    if (items === null) localStorage.removeItem(key);
    else {
      if (
        items.length > noteLimit ||
        !items.every(validNote) ||
        new Set(items.map((item) => item.id)).size !== items.length
      )
        return 'failed';
      localStorage.setItem(key, JSON.stringify(items));
    }
    window.dispatchEvent(new Event('nex-notes-updated'));
    return 'ok';
  };
  try {
    // Serialize cooperating tabs where supported. WebViews without Web Locks
    // still compare the snapshot immediately before every synchronous write.
    return navigator.locks ? await navigator.locks.request(key, commit) : commit();
  } catch {
    return 'failed' as const;
  }
}

export function localReminderValue(timestamp: number | null) {
  if (timestamp === null) return '';
  const date = new Date(timestamp);
  return new Date(timestamp - date.getTimezoneOffset() * 60000).toISOString().slice(0, 16);
}

export function dueNote(note: LocalNote, now: number) {
  return !note.done && note.reminder !== null && note.reminder <= now;
}

export function noteExcerpt(note: LocalNote, query: string): string | null {
  const needle = query.trim().toLowerCase();
  const at = note.text.toLowerCase().indexOf(needle);
  if (at < 0 && !note.origin.toLowerCase().includes(needle)) return null;
  const start = Math.max(0, at - 25);
  const end = start + 110;
  return (start > 0 ? '…' : '') + note.text.slice(start, end) + (end < note.text.length ? '…' : '');
}
