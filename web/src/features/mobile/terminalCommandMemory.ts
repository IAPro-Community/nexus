import { MOBILE_SAVED_COMMANDS_STORAGE_KEY } from '../../shared/localStorageNamespace';

const MAX_LENGTH = 200;
const MAX_RECENT = 8;
const MAX_SAVED = 30;

// Recent commands live only while the app is open: what was typed at a prompt
// can be a secret. The device keeps only what the person chose to save.
let recent: string[] = [];

const usable = (text: string) => {
  const line = text.trim();
  return line && line.length <= MAX_LENGTH && !/[\r\n]/.test(line) ? line : '';
};

export function rememberCommand(text: string): void {
  const line = usable(text);
  if (line) recent = [line, ...recent.filter((item) => item !== line)].slice(0, MAX_RECENT);
}

export const recentCommands = (): string[] => recent;

// A session that ends for any reason takes the recent ones with it. Saved
// commands stay until the person signs out: a session lasts only a day.
if (typeof window !== 'undefined') {
  window.addEventListener('nexus:session-expired', () => {
    recent = [];
  });
}

export function savedCommands(): string[] {
  try {
    const value = JSON.parse(localStorage.getItem(MOBILE_SAVED_COMMANDS_STORAGE_KEY) || '[]');
    return Array.isArray(value) ? value.filter((item) => typeof item === 'string') : [];
  } catch {
    return [];
  }
}

/** Saves the command, or removes it when already saved. Returns the new list. */
export function toggleSavedCommand(text: string): string[] {
  const line = usable(text);
  const current = savedCommands();
  if (!line) return current;
  const next = current.includes(line)
    ? current.filter((item) => item !== line)
    : [line, ...current].slice(0, MAX_SAVED);
  try {
    localStorage.setItem(MOBILE_SAVED_COMMANDS_STORAGE_KEY, JSON.stringify(next));
  } catch {
    return current;
  }
  return next;
}
