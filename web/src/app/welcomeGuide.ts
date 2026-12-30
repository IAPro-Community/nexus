import { featureAnnouncements, markAnnouncementsRead } from '../features/work/featureAnnouncements';
import { COMPACT_VIEWPORT_QUERY } from '../shared/useCompactViewport';

const SEEN_KEY = 'iapro:welcome:v1:seen';

/**
 * First-run discovery: the guide opens by itself once per installation. Never
 * on a phone: it covers what a notification came to show, and every new tunnel
 * address starts with empty storage, so it would come back each time.
 */
export function opensWelcomeByItself(): boolean {
  try {
    if (window.matchMedia?.(COMPACT_VIEWPORT_QUERY).matches) return false;
    return window.localStorage?.getItem(SEEN_KEY) !== '1';
  } catch {
    return false;
  }
}

export function rememberWelcomeSeen(): void {
  try {
    // To someone who has just arrived everything is new, so nothing is "news".
    if (window.localStorage?.getItem(SEEN_KEY) !== '1') markAnnouncementsRead(featureAnnouncements);
    window.localStorage?.setItem(SEEN_KEY, '1');
  } catch {
    // Storage unavailable (private mode): the guide opens every session until
    // it can persist; not worth blocking on.
  }
}
