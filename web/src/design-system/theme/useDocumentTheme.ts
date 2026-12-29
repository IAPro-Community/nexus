import { useEffect, useLayoutEffect, useState } from 'react';
import {
  defaultThemePreferences,
  MANAGED_THEME_COLOR_VARS,
  normalizeThemePreferences,
  resolveScheme,
  resolveThemeStyleVariables,
  resolveVisualFinish,
  THEME_PRESETS,
  themeStorageKey,
  type ThemePreferences,
} from './theme';

export function readStoredThemePreferences(): ThemePreferences | null {
  if (typeof window === 'undefined') return null;
  try {
    const saved = JSON.parse(window.localStorage.getItem(themeStorageKey) || 'null');
    if (saved !== null && (typeof saved !== 'object' || Array.isArray(saved))) return null;
    const raw = saved ?? {};
    if (raw.preset !== undefined && !Object.hasOwn(THEME_PRESETS, raw.preset)) return null;
    if (typeof raw.fontScale !== 'number') {
      const legacy = parseFloat(window.localStorage.getItem('iapro:nexus:font-scale') || '');
      if (Number.isFinite(legacy) && legacy >= 0.7 && legacy <= 2.0) {
        raw.fontScale = legacy;
      }
    }
    return Object.keys(raw).length ? normalizeThemePreferences(raw) : null;
  } catch {
    return null;
  }
}

export function loadThemePreferences(): ThemePreferences {
  return readStoredThemePreferences() ?? defaultThemePreferences;
}

// Desktop and standalone HUD share the token mapping. Applying a palette
// must never write a preference back to another window.
export function useDocumentTheme(preferences: ThemePreferences) {
  const [systemDark, setSystemDark] = useState(
    () =>
      typeof window !== 'undefined' && window.matchMedia?.('(prefers-color-scheme: dark)').matches,
  );

  useEffect(() => {
    const media = window.matchMedia?.('(prefers-color-scheme: dark)');
    if (!media) return;
    const update = () => setSystemDark(media.matches);
    media.addEventListener?.('change', update);
    return () => media.removeEventListener?.('change', update);
  }, []);

  const resolvedScheme = resolveScheme(preferences.scheme, systemDark);

  useLayoutEffect(() => {
    const root = document.documentElement;
    root.dataset.theme = resolvedScheme;
    root.dataset.accent = preferences.accent;
    root.dataset.density = preferences.density;
    root.dataset.fontFamily = preferences.fontFamily;
    root.dataset.iconStyle = preferences.iconStyle;
    // Finish is independent from the palette. Never flatten high-contrast mode.
    root.dataset.finish = resolveVisualFinish(preferences, resolvedScheme);
    root.dataset.reducedMotion = preferences.reducedMotion ? 'true' : 'false';
    const scale = preferences.fontScale || 1.0;
    root.dataset.fontScale = String(scale);
    root.style.setProperty('--nx-font-scale', String(scale));
    root.style.colorScheme = resolvedScheme === 'light' ? 'light' : 'dark';

    // Limpa todas as variáveis CSS gerenciadas para evitar vazamento entre presets e customizações
    for (const v of MANAGED_THEME_COLOR_VARS) {
      root.style.removeProperty(v);
    }

    if (preferences.preset && THEME_PRESETS[preferences.preset]) {
      root.dataset.preset = preferences.preset;
      const dynamicVars = resolveThemeStyleVariables(preferences, resolvedScheme);
      for (const [varName, varVal] of Object.entries(dynamicVars)) {
        root.style.setProperty(varName, varVal);
      }
    } else {
      delete root.dataset.preset;
    }
  }, [preferences, resolvedScheme]);

  return resolvedScheme;
}
