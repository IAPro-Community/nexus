/** Session key for the unsaved Flow step-draft of one plan. Survives surface
 *  unmounts (product-surface isolation) within the tab session; the server plan
 *  remains the source of truth for anything persisted. Keyed per plan so
 *  switching drafts cannot cross-contaminate step edits. */
export const flowDraftSessionKey = (projectId: string, planId: string): string =>
  `nexus:flow:draft-edits:${projectId}:${planId}`;

export interface StoredFlowDraft {
  planId: string;
  revision: number;
  draft: unknown;
}

/** Reads the unsaved step-draft, tolerating unavailable/broken storage. */
export function loadStoredFlowDraft(key: string): StoredFlowDraft | null {
  try {
    const raw = window.sessionStorage.getItem(key);
    if (!raw) return null;
    const parsed = JSON.parse(raw) as StoredFlowDraft;
    if (!parsed || typeof parsed.planId !== 'string' || typeof parsed.revision !== 'number')
      return null;
    if (!parsed.draft || typeof parsed.draft !== 'object') return null;
    return parsed;
  } catch {
    return null;
  }
}

/** Persists (or clears with null) the unsaved step-draft; best effort. */
export function persistStoredFlowDraft(key: string, value: StoredFlowDraft | null): void {
  try {
    if (!value) window.sessionStorage.removeItem(key);
    else window.sessionStorage.setItem(key, JSON.stringify(value));
  } catch {
    /* best effort persistence */
  }
}

/** Deterministic child ids for splitting a step into two local branches. */
export function splitStepIds(stepId: string, stamp: string): [string, string] {
  return [`${stepId}-a-${stamp}`, `${stepId}-b-${stamp}`];
}
