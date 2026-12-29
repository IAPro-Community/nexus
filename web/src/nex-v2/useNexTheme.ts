import { useCallback, useEffect, useRef, useState } from 'react';
import { themeStorageKey } from '../design-system/theme/theme';
import { loadThemePreferences, useDocumentTheme } from '../design-system/theme/useDocumentTheme';
import { isNativeThemeHost, loadNativeTheme } from '../platform/nativeTheme';

// Browser tabs share storage. Native WebViews keep separate profiles, so the
// HUD reads a projection of the Desktop preferences on its existing poll.
export function useNexTheme() {
  const [preferences, setPreferences] = useState(loadThemePreferences);
  const pendingRead = useRef<symbol | null>(null);
  useDocumentTheme(preferences);

  const refreshTheme = useCallback(async () => {
    if (!isNativeThemeHost()) return;
    const request = Symbol();
    pendingRead.current = request;
    const next = await loadNativeTheme();
    if (!next || request !== pendingRead.current) return;
    setPreferences((previous) =>
      JSON.stringify(previous) === JSON.stringify(next) ? previous : next,
    );
  }, []);

  useEffect(() => {
    const onStorage = (event: StorageEvent) => {
      if (event.key !== null && event.key !== themeStorageKey) return;
      pendingRead.current = null;
      setPreferences(loadThemePreferences());
    };
    window.addEventListener('storage', onStorage);
    window.addEventListener('focus', refreshTheme);
    return () => {
      pendingRead.current = null;
      window.removeEventListener('storage', onStorage);
      window.removeEventListener('focus', refreshTheme);
    };
  }, [refreshTheme]);

  return { refreshTheme, reducedMotion: preferences.reducedMotion };
}
