import { useCallback, useEffect, useRef, useState } from 'react';
import { MOBILE_TERMINAL_DRAFT_STORAGE_PREFIX } from '../../shared/localStorageNamespace';

const PREFIX = MOBILE_TERMINAL_DRAFT_STORAGE_PREFIX;
const PENDING_MISSION_PREFIX = `${PREFIX}mission-pending:`;
const HANDLED_MISSION_PREFIX = `${PREFIX}mission-handled:`;
const MAX_HANDLED_MISSIONS = 24;
const pendingMissionMemory = new Map<string, number>();
const handledMissionMemory = new Map<string, string[]>();
export const TERMINAL_DRAFT_TTL_MS = 24 * 60 * 60 * 1000;

function handledMissionKey(key: string): string {
  return HANDLED_MISSION_PREFIX + key;
}

function readHandledMissions(key: string): string[] {
  const inMemory = handledMissionMemory.get(key);
  try {
    const raw = window.localStorage.getItem(handledMissionKey(key));
    if (!raw) return inMemory ? [...inMemory] : [];
    const parsed = JSON.parse(raw) as unknown;
    if (!Array.isArray(parsed)) return inMemory ? [...inMemory] : [];
    const stored = parsed.filter((item): item is string => typeof item === 'string' && item !== '');
    const merged = Array.from(new Set([...stored, ...(inMemory ?? [])])).slice(
      -MAX_HANDLED_MISSIONS,
    );
    handledMissionMemory.set(key, merged);
    return merged;
  } catch {
    return inMemory ? [...inMemory] : [];
  }
}

export function hasHandledTerminalPromotion(key: string, outcomeId: string): boolean {
  if (!key || !outcomeId) return false;
  return readHandledMissions(key).includes(outcomeId);
}

export function markHandledTerminalPromotion(key: string, outcomeId: string): void {
  if (!key || !outcomeId) return;
  const next = Array.from(new Set([...readHandledMissions(key), outcomeId])).slice(
    -MAX_HANDLED_MISSIONS,
  );
  handledMissionMemory.set(key, next);
  try {
    window.localStorage.setItem(handledMissionKey(key), JSON.stringify(next));
  } catch {
    // Storage can be unavailable in private browsing or sandboxed frames.
  }
}

/** Migrate handled promotion IDs when the durable agent ID arrives after reload. */
export function rekeyHandledTerminalPromotions(previousKey: string, nextKey: string): void {
  if (!previousKey || !nextKey || previousKey === nextKey) return;
  const previous = readHandledMissions(previousKey);
  if (previous.length === 0) return;
  const merged = Array.from(new Set([...readHandledMissions(nextKey), ...previous])).slice(
    -MAX_HANDLED_MISSIONS,
  );
  handledMissionMemory.set(nextKey, merged);
  handledMissionMemory.delete(previousKey);
  try {
    window.localStorage.setItem(handledMissionKey(nextKey), JSON.stringify(merged));
    window.localStorage.removeItem(handledMissionKey(previousKey));
  } catch {
    // The migrated in-memory set remains authoritative for this page.
  }
}

type StoredDraft = {
  format: 'nexus-terminal-draft-v1';
  text: string;
  savedAt: number;
};

type PendingMission = { savedAt: number };

function pendingMissionKey(key: string): string {
  return PENDING_MISSION_PREFIX + key;
}

export function isTerminalMissionPending(key: string, now = Date.now()): boolean {
  const memorySavedAt = pendingMissionMemory.get(key);
  if (memorySavedAt !== undefined) {
    if (memorySavedAt <= now && now - memorySavedAt <= TERMINAL_DRAFT_TTL_MS) return true;
    pendingMissionMemory.delete(key);
  }
  try {
    const storageKey = pendingMissionKey(key);
    const raw = window.localStorage.getItem(storageKey);
    if (!raw) return false;
    const value = JSON.parse(raw) as Partial<PendingMission>;
    if (
      typeof value.savedAt !== 'number' ||
      !Number.isFinite(value.savedAt) ||
      value.savedAt > now ||
      now - value.savedAt > TERMINAL_DRAFT_TTL_MS
    ) {
      window.localStorage.removeItem(storageKey);
      return false;
    }
    pendingMissionMemory.set(key, value.savedAt);
    return true;
  } catch {
    return false;
  }
}

export function markTerminalMissionPending(key: string): boolean {
  const savedAt = Date.now();
  pendingMissionMemory.set(key, savedAt);
  return persistTerminalMissionPending(key, savedAt);
}

function persistTerminalMissionPending(key: string, savedAt: number): boolean {
  try {
    window.localStorage.setItem(
      pendingMissionKey(key),
      JSON.stringify({ savedAt } satisfies PendingMission),
    );
    return true;
  } catch {
    return false;
  }
}

export function clearTerminalMissionPending(key: string): void {
  pendingMissionMemory.delete(key);
  try {
    window.localStorage.removeItem(pendingMissionKey(key));
  } catch {
    // Storage can be unavailable in private browsing or sandboxed frames.
  }
}

/** The runtime ID can be known before the durable agent ID arrives after reload. */
export function rekeyTerminalMissionPending(
  previousKey: string,
  nextKey: string,
  pendingInMemory = false,
): boolean {
  const previousPending =
    pendingInMemory || (previousKey !== nextKey && isTerminalMissionPending(previousKey));
  if (previousKey !== nextKey && previousPending) {
    const savedAt = pendingMissionMemory.get(previousKey) ?? Date.now();
    pendingMissionMemory.set(nextKey, savedAt);
    pendingMissionMemory.delete(previousKey);
    if (persistTerminalMissionPending(nextKey, savedAt)) {
      try {
        window.localStorage.removeItem(pendingMissionKey(previousKey));
      } catch {
        // The migrated memory marker remains authoritative for this page.
      }
    }
    return true;
  }
  return previousPending || isTerminalMissionPending(nextKey);
}

export function restoreBlockedPrompt(current: string, prompt: string): string {
  const comparable = (value: string) => value.replace(/\t/g, ' ').replace(/ +/g, ' ');
  if (!prompt || comparable(current).includes(comparable(prompt))) return current;
  return current ? `${current}\n${prompt}` : prompt;
}

function read(key: string): string {
  try {
    const storageKey = PREFIX + key;
    const stored = window.localStorage.getItem(storageKey);
    if (!stored) return '';

    // Older releases stored plain text. Keep it, then migrate it on this read.
    if (!stored.startsWith('{"format":"nexus-terminal-draft-v1",')) {
      write(key, stored);
      return stored;
    }

    const parsed = JSON.parse(stored) as Partial<StoredDraft>;
    const now = Date.now();
    if (
      parsed.format !== 'nexus-terminal-draft-v1' ||
      typeof parsed.text !== 'string' ||
      typeof parsed.savedAt !== 'number' ||
      parsed.savedAt > now ||
      now - parsed.savedAt > TERMINAL_DRAFT_TTL_MS
    ) {
      window.localStorage.removeItem(storageKey);
      return '';
    }
    return parsed.text;
  } catch {
    return '';
  }
}

function write(key: string, value: string): boolean {
  try {
    if (value)
      window.localStorage.setItem(
        PREFIX + key,
        JSON.stringify({
          format: 'nexus-terminal-draft-v1',
          text: value,
          savedAt: Date.now(),
        } satisfies StoredDraft),
      );
    else window.localStorage.removeItem(PREFIX + key);
    return true;
  } catch {
    // Private mode: the draft lasts while the screen is open.
    return false;
  }
}

/** Expired drafts should not remain on disk just because an agent was not reopened. */
export function sweepExpiredTerminalDrafts(now = Date.now()): void {
  for (const [key, savedAt] of pendingMissionMemory) {
    if (savedAt > now || now - savedAt > TERMINAL_DRAFT_TTL_MS) pendingMissionMemory.delete(key);
  }
  try {
    for (let index = window.localStorage.length - 1; index >= 0; index -= 1) {
      const key = window.localStorage.key(index);
      if (!key?.startsWith(PREFIX)) continue;
      const raw = window.localStorage.getItem(key);
      if (raw === null) continue;
      if (key.startsWith(PENDING_MISSION_PREFIX)) {
        try {
          const pending = JSON.parse(raw) as Partial<PendingMission>;
          if (
            typeof pending.savedAt !== 'number' ||
            !Number.isFinite(pending.savedAt) ||
            pending.savedAt > now ||
            now - pending.savedAt > TERMINAL_DRAFT_TTL_MS
          )
            window.localStorage.removeItem(key);
        } catch {
          window.localStorage.removeItem(key);
        }
        continue;
      }
      if (key.startsWith(HANDLED_MISSION_PREFIX)) {
        try {
          const parsed = JSON.parse(raw) as unknown;
          const valid =
            Array.isArray(parsed) &&
            parsed.some((item): item is string => typeof item === 'string' && item !== '');
          if (!valid) window.localStorage.removeItem(key);
        } catch {
          window.localStorage.removeItem(key);
        }
        continue;
      }
      if (!raw.startsWith('{"format":"nexus-terminal-draft-v1",')) {
        // Legacy drafts had no timestamp. Start their bounded lifetime when
        // first seen after upgrade, preserving them for one day at most.
        window.localStorage.setItem(
          key,
          JSON.stringify({ format: 'nexus-terminal-draft-v1', text: raw, savedAt: now }),
        );
        continue;
      }
      try {
        const parsed = JSON.parse(raw) as Partial<StoredDraft>;
        if (
          parsed.format !== 'nexus-terminal-draft-v1' ||
          typeof parsed.text !== 'string' ||
          typeof parsed.savedAt !== 'number' ||
          parsed.savedAt > now ||
          now - parsed.savedAt > TERMINAL_DRAFT_TTL_MS
        )
          window.localStorage.removeItem(key);
      } catch {
        window.localStorage.removeItem(key);
      }
    }
  } catch {
    // The screen can still keep its current draft in memory.
  }
}

/** Neither text may hide the other. */
function join(older: string, newer: string): string {
  if (!older || !newer || older === newer) return older || newer;
  return `${older}\n${newer}`;
}

/** What is left to send; the person may have kept typing during the wait. */
export function withoutDelivered(current: string, delivered: string): string {
  if (!delivered) return current;
  if (current.startsWith(delivered)) {
    const remainder = current.slice(delivered.length);
    if (!remainder || /^\s/.test(remainder) || /\s$/.test(delivered)) return remainder;
    return current;
  }

  // Terminal delivery normalizes tabs and line endings for the PTY. A draft
  // migration can also prepend an older saved draft while this send is in
  // flight, so the delivered snapshot may no longer be at offset zero.
  const normalize = (text: string) => text.replace(/\r\n?/g, '\n').replace(/\t/g, ' ');
  const normalizedCurrent = normalize(current);
  const normalizedDelivered = normalize(delivered);
  const start = normalizedCurrent.lastIndexOf(normalizedDelivered);
  if (start < 0 || !normalizedDelivered) return current;

  const end = start + normalizedDelivered.length;
  const hasWholeLineBoundaries =
    (start === 0 || normalizedCurrent[start - 1] === '\n') &&
    (end === normalizedCurrent.length || normalizedCurrent[end] === '\n');
  if (!hasWholeLineBoundaries) return current;

  let before = normalizedCurrent.slice(0, start);
  const after = normalizedCurrent.slice(end);
  if (before.endsWith('\n')) before = before.slice(0, -1);
  return before + after;
}

/**
 * Unsent text, kept per agent while the person switches between terminals.
 * `initial` is stored once and then reported, so its source can let go of it:
 * offered again after being sent, it would be sent twice.
 */
export function useTerminalDraft(
  key: string,
  initial = '',
  onInitialStored?: () => void,
): [string, (next: string | ((current: string) => string)) => void] {
  const [draft, setDraft] = useState(() => {
    sweepExpiredTerminalDrafts();
    return join(read(key), initial);
  });
  const latest = useRef({ draft, initial, onInitialStored });
  latest.current = { draft, initial, onInitialStored };
  const storedKey = useRef(key);

  useEffect(() => {
    const { draft: text, initial: request, onInitialStored: report } = latest.current;
    if (!request) return;
    if (write(storedKey.current, text)) report?.();
  }, []);

  // After a reload the agent of this terminal is known later than the terminal.
  useEffect(() => {
    const previous = storedKey.current;
    if (previous === key) return;
    storedKey.current = key;
    const value = join(read(key), latest.current.draft);
    if (write(key, value)) write(previous, '');
    setDraft(value);
  }, [key]);

  const update = useCallback(
    (next: string | ((current: string) => string)) =>
      setDraft((current) => {
        const value = typeof next === 'function' ? next(current) : next;
        // An async delivery callback can outlive a render that migrated the
        // draft from runtime ID to Agent ID. Always persist to the active key,
        // even when the callback came from the previous render.
        write(storedKey.current, value);
        return value;
      }),
    [],
  );
  return [draft, update];
}
