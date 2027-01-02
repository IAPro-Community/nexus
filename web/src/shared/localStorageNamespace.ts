export const MOBILE_TERMINAL_DRAFT_STORAGE_PREFIX = 'iapro:nexus:mobile-draft:v1:';
export const MOBILE_SAVED_COMMANDS_STORAGE_KEY = 'iapro:nexus:mobile-commands:v1';
export const DIFF_ASK_DRAFT_STORAGE_PREFIX = 'iapro:nexus:diff-ask:v1:';

/** Removes every key owned by one localStorage namespace. */
export function clearLocalStorageNamespace(prefix: string): void {
  if (typeof window === 'undefined') return;
  try {
    for (let index = window.localStorage.length - 1; index >= 0; index -= 1) {
      const key = window.localStorage.key(index);
      if (key?.startsWith(prefix)) window.localStorage.removeItem(key);
    }
  } catch {
    // Storage can be unavailable in private browsing or sandboxed frames.
  }
}
