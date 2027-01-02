import React, { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import {
  defaultThemePreferences,
  themeStorageKey,
  type ThemeAccent,
  type ThemeDensity,
  type ThemeVisualFinish,
  type ThemeFontFamily,
  type ThemeIconStyle,
  type ThemePreferences,
  type ThemePresetKey,
  type ThemeScheme,
  THEME_PRESETS,
} from './theme';
import { readStoredThemePreferences, useDocumentTheme } from './useDocumentTheme';

interface ThemeContextValue extends ThemePreferences {
  resolvedScheme: 'dark' | 'light' | 'high-contrast';
  setScheme: (scheme: ThemeScheme) => void;
  setAccent: (accent: ThemeAccent) => void;
  setDensity: (density: ThemeDensity) => void;
  setVisualFinish: (finish: ThemeVisualFinish) => void;
  setReducedMotion: (value: boolean) => void;
  setPreset: (preset: ThemePresetKey) => void;
  setFontScale: (scale: number) => void;
  setFontFamily: (fontFamily: ThemeFontFamily) => void;
  setIconStyle: (iconStyle: ThemeIconStyle) => void;
}

const ThemeContext = createContext<ThemeContextValue | null>(null);

interface ThemeProviderProps {
  children: React.ReactNode;
  onPreferencesChange?: (preferences: ThemePreferences) => void;
  loadFallback?: () => Promise<ThemePreferences | null>;
}

export const ThemeProvider: React.FC<ThemeProviderProps> = ({
  children,
  onPreferencesChange,
  loadFallback,
}) => {
  const [selection, setSelection] = useState(readStoredThemePreferences);
  const preferences = selection ?? defaultThemePreferences;
  const resolvedScheme = useDocumentTheme(preferences);
  const setPreferences = useCallback((update: (current: ThemePreferences) => ThemePreferences) => {
    setSelection((current) => update(current ?? defaultThemePreferences));
  }, []);

  useEffect(() => {
    if (selection || !loadFallback) return;
    // A missing or unreadable WebView store must not reset the shared theme.
    let active = true;
    void loadFallback().then((restored) => {
      if (active && restored) setSelection((current) => current ?? restored);
    });
    return () => {
      active = false;
    };
  }, [selection, loadFallback]);

  useEffect(() => {
    if (!selection) return;
    try {
      window.localStorage.setItem(themeStorageKey, JSON.stringify(selection));
    } catch {
      // A restricted WebView may not provide persistent browser storage.
    }
    onPreferencesChange?.(selection);
  }, [selection, onPreferencesChange]);

  const value = useMemo<ThemeContextValue>(
    () => ({
      ...preferences,
      resolvedScheme,
      setScheme: (scheme) =>
        setPreferences((current) => ({
          ...current,
          scheme,
          isCustomized: true,
        })),
      setAccent: (accent) =>
        setPreferences((current) => ({
          ...current,
          accent,
          isCustomized: true,
        })),
      setDensity: (density) => setPreferences((current) => ({ ...current, density })),
      setVisualFinish: (visualFinish) =>
        setPreferences((current) => ({ ...current, visualFinish })),
      setReducedMotion: (reducedMotion) =>
        setPreferences((current) => ({ ...current, reducedMotion })),
      setPreset: (preset) =>
        setPreferences((current) => {
          const def = THEME_PRESETS[preset];
          return {
            ...current,
            preset,
            scheme: def ? def.scheme : current.scheme,
            isCustomized: false, // Ao trocar de preset, restaura fidelidade total ao preset
          };
        }),
      setFontFamily: (fontFamily) => setPreferences((current) => ({ ...current, fontFamily })),
      setIconStyle: (iconStyle) => setPreferences((current) => ({ ...current, iconStyle })),
      setFontScale: (scale) => {
        const clamped = Math.min(Math.max(scale, 0.7), 2.0);
        setPreferences((current) => ({ ...current, fontScale: clamped }));
        try {
          window.localStorage.setItem('iapro:nexus:font-scale', String(clamped));
        } catch {
          // The legacy key is optional, including in restricted WebViews.
        }
      },
    }),
    [preferences, resolvedScheme, setPreferences],
  );

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
};

export function useTheme(): ThemeContextValue {
  const value = useContext(ThemeContext);
  if (!value) throw new Error('useTheme must be used inside ThemeProvider');
  return value;
}
