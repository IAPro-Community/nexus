const PROJECTS_CHANGED = 'nexus:projects-changed';

/** Several projects were added at once: show them now, not at the next slow read. */
export const announceProjectsChanged = () => window.dispatchEvent(new Event(PROJECTS_CHANGED));

export function onProjectsChanged(listener: () => void): () => void {
  window.addEventListener(PROJECTS_CHANGED, listener);
  return () => window.removeEventListener(PROJECTS_CHANGED, listener);
}
