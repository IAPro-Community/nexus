import {
  defaultThemePreferences,
  normalizeThemePreferences,
  type ThemePreferences,
} from '../design-system/theme/theme';
import { isDesktopApp } from './wailsHost';

export { isDesktopApp as isNativeThemeHost };

const app = 'github.com/IAPro-Community/nexus/internal/desktop.App';
let writes = Promise.resolve();

export function saveNativeTheme(preferences: ThemePreferences): Promise<void> {
  if (!isDesktopApp()) return Promise.resolve();

  // Capture only the preference fields before queuing. A slow earlier write
  // must never overwrite a newer selection or block later writes on failure.
  const snapshot = normalizeThemePreferences(preferences);
  writes = writes
    .then(async () => {
      const { Call } = await import('@wailsio/runtime');
      await Call.ByName(`${app}.SaveThemePreferences`, snapshot);
    })
    .catch(() => undefined);
  return writes;
}

// Only the Desktop may initialize a confirmed empty profile. A failed read
// must leave the last native choice untouched, even during startup.
export function loadInitialNativeTheme() {
  return loadNativeTheme(defaultThemePreferences);
}

export async function loadNativeTheme(
  whenMissing?: ThemePreferences,
): Promise<ThemePreferences | null> {
  if (!isDesktopApp()) return null;
  try {
    await writes;
    const { Call } = await import('@wailsio/runtime');
    const raw: unknown = await Call.ByName(`${app}.LoadThemePreferences`);
    if (raw === null && whenMissing) return whenMissing;
    if (!raw || typeof raw !== 'object' || !('preset' in raw)) return null;
    const normalized = normalizeThemePreferences(raw as Partial<ThemePreferences>);
    return normalized.preset === raw.preset ? normalized : null;
  } catch {
    // Older native hosts may lack this binding. Retain the local theme.
    return null;
  }
}
