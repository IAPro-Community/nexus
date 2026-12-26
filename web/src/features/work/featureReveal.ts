import {
  announcementTargetForSurface,
  featureAnnouncements,
  type FeatureAnnouncement,
} from './featureAnnouncements';
import type { FeatureTourSurface } from './featureTourDefinitions';

/**
 * Ephemeral hand-off between the Nexus global "What's New" menu and a tour
 * mounted in a workspace tab. No route mutation and no persistent tracking.
 *
 * Only explicit user selection creates a request. An unmatched item expires
 * instead of unexpectedly opening a tour in an unrelated future session.
 */
export const FEATURE_REVEAL_REQUEST_EVENT = 'nexus:feature-reveal-request';

interface PendingReveal {
  itemId: string;
  projectId: string;
  createdAt: number;
}

let pending: PendingReveal | null = null;
const MAX_REVEAL_AGE_MS = 30_000;

export function requestFeatureReveal(
  itemId: string,
  projectId: string,
  now: number = Date.now(),
): boolean {
  if (!projectId || !featureAnnouncements.some((item) => item.id === itemId)) {
    return false;
  }
  pending = { itemId, projectId, createdAt: now };
  if (typeof window !== 'undefined') {
    // Radix must first close its menu and React must activate the chosen
    // workspace; otherwise popover focus may be stolen by the menu trigger.
    window.requestAnimationFrame(() => {
      if (
        pending?.itemId === itemId &&
        pending.projectId === projectId &&
        pending.createdAt === now
      ) {
        window.dispatchEvent(
          new CustomEvent(FEATURE_REVEAL_REQUEST_EVENT, {
            detail: { itemId, projectId },
          }),
        );
      }
    });
  }
  return true;
}

export function consumeFeatureReveal(
  projectId: string,
  surface: FeatureTourSurface,
  isPresent: (target: string) => boolean,
  now: number = Date.now(),
): FeatureAnnouncement | null {
  if (!pending) return null;
  if (now - pending.createdAt > MAX_REVEAL_AGE_MS || now < pending.createdAt) {
    pending = null;
    return null;
  }
  if (pending.projectId !== projectId) return null;
  const item = featureAnnouncements.find((entry) => entry.id === pending?.itemId);
  if (!item) {
    pending = null;
    return null;
  }
  if (!item.surfaces.includes(surface) || !isPresent(announcementTargetForSurface(item, surface)))
    return null;
  pending = null;
  return item;
}

/**
 * Announcement waiting for this surface, without consuming it. A surface that
 * mounts after the request event uses it to open the area holding the target.
 */
export function peekFeatureReveal(
  projectId: string,
  surface: FeatureTourSurface,
  now: number = Date.now(),
): FeatureAnnouncement | null {
  if (!pending || pending.projectId !== projectId) return null;
  if (now < pending.createdAt || now - pending.createdAt > MAX_REVEAL_AGE_MS) {
    pending = null;
    return null;
  }
  const item = featureAnnouncements.find((entry) => entry.id === pending?.itemId);
  return item?.surfaces.includes(surface) ? item : null;
}

export function hasPendingFeatureReveal(
  projectId: string,
  surface: FeatureTourSurface,
  now: number = Date.now(),
): boolean {
  return peekFeatureReveal(projectId, surface, now) !== null;
}

export function cancelFeatureReveal(): void {
  pending = null;
}
