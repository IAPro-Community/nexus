import { DIFF_ASK_DRAFT_STORAGE_PREFIX } from '../../shared/localStorageNamespace';

// Unsent adjustment requests of this phone. They may quote code, so they stay in
// this browser only, expire, and can be erased from the screen that shows them.
const PREFIX = DIFF_ASK_DRAFT_STORAGE_PREFIX;
export const DRAFT_TTL_MS = 24 * 60 * 60 * 1000;

export interface DiffAskDraft {
  comment: string;
  /** Kept with the text so that repeating it cannot deliver it twice. */
  requestId: string;
  savedAt: number;
}

export const diffAskDraftKey = (scope: string, agentId: string, file = ''): string =>
  PREFIX + JSON.stringify([scope, agentId, file]);

// randomUUID needs a secure context, which a LAN address over HTTP is not.
export const newRequestId = (): string =>
  Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) =>
    byte.toString(16).padStart(2, '0'),
  ).join('');

function ownKeys(): string[] {
  return Object.keys(window.localStorage).filter((key) => key.startsWith(PREFIX));
}

/** Every draft still valid; expired or malformed ones are removed. */
export function loadDiffAskDrafts(now = Date.now()): Record<string, DiffAskDraft> {
  const drafts: Record<string, DiffAskDraft> = {};
  try {
    for (const key of ownKeys()) {
      let draft: Partial<DiffAskDraft> = {};
      try {
        draft = JSON.parse(window.localStorage.getItem(key) ?? '') as Partial<DiffAskDraft>;
      } catch {
        // Falls through to removal.
      }
      const { comment, requestId, savedAt } = draft;
      if (
        typeof comment === 'string' &&
        comment.trim() !== '' &&
        typeof requestId === 'string' &&
        /^[0-9a-f]{32}$/.test(requestId) &&
        typeof savedAt === 'number' &&
        Number.isFinite(savedAt) &&
        savedAt <= now &&
        now - savedAt < DRAFT_TTL_MS
      ) {
        drafts[key] = { comment, requestId, savedAt };
      } else {
        window.localStorage.removeItem(key);
      }
    }
  } catch {
    // Storage disabled: drafts last while the screen is open.
  }
  return drafts;
}

/** Removes expired or malformed review drafts before the workspace is opened. */
export function sweepExpiredDiffAskDrafts(now = Date.now()): void {
  // The loader performs schema and TTL validation while dropping invalid keys.
  void loadDiffAskDrafts(now);
}

export function saveDiffAskDraft(key: string, draft: DiffAskDraft | undefined): void {
  try {
    if (draft) window.localStorage.setItem(key, JSON.stringify(draft));
    else window.localStorage.removeItem(key);
  } catch {
    // Storage full or disabled: the text is still on screen.
  }
}

/** Clears a completed request only while it still owns the persisted draft. */
export function clearDiffAskDraftIfMatches(key: string, requestId: string): boolean {
  try {
    const saved = JSON.parse(
      window.localStorage.getItem(key) ?? 'null',
    ) as Partial<DiffAskDraft> | null;
    if (saved?.requestId !== requestId) return false;
    window.localStorage.removeItem(key);
    return true;
  } catch {
    return false;
  }
}
