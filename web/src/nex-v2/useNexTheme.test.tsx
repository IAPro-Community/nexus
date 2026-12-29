// @vitest-environment jsdom
import { act, useEffect } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import {
  defaultThemePreferences,
  THEME_PRESETS,
  themeStorageKey,
  type ThemePreferences,
} from '../design-system/theme/theme';
import * as bridge from '../platform/nativeTheme';
import { useNexTheme } from './useNexTheme';

let root: Root;
const html = document.documentElement;
const light: ThemePreferences = {
  ...defaultThemePreferences,
  preset: 'nexus-light',
  scheme: 'light',
};
const contrast: ThemePreferences = {
  ...defaultThemePreferences,
  preset: 'high-contrast-dark',
  scheme: 'high-contrast',
  reducedMotion: true,
  fontScale: 1.25,
};

function TestHud() {
  const { refreshTheme, reducedMotion } = useNexTheme();
  useEffect(() => {
    void refreshTheme();
  }, [refreshTheme]);
  return <output>{String(reducedMotion)}</output>;
}

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  localStorage.clear();
  root = createRoot(document.body.appendChild(document.createElement('div')));
});
afterEach(async () => {
  await act(async () => root.unmount());
  document.body.replaceChildren();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

it('reads preferences without overwriting them and follows changes or removal from another tab', async () => {
  localStorage.setItem(themeStorageKey, JSON.stringify(light));
  const save = vi.spyOn(Storage.prototype, 'setItem');
  const loadNative = vi.spyOn(bridge, 'loadNativeTheme');
  await act(async () => root.render(<TestHud />));
  expect(html.dataset.preset).toBe(light.preset);
  expect(save).not.toHaveBeenCalled();
  localStorage.setItem(themeStorageKey, JSON.stringify(contrast));
  await act(async () => {
    window.dispatchEvent(new StorageEvent('storage', { key: themeStorageKey }));
  });
  expect(html.dataset.preset).toBe(contrast.preset);
  expect(html.style.getPropertyValue('--nx-surface')).toBe(
    THEME_PRESETS[contrast.preset].vars['--nx-surface'],
  );
  expect(html.dataset.finish).toBe('standard');
  expect(html.dataset.fontScale).toBe('1.25');
  expect(document.querySelector('output')?.textContent).toBe('true');
  localStorage.clear();
  await act(async () => {
    window.dispatchEvent(new StorageEvent('storage', { key: null }));
  });
  expect(html.dataset.preset).toBe(defaultThemePreferences.preset);
  expect(html.dataset.fontScale).toBe('1');
  expect(loadNative).not.toHaveBeenCalled();
  expect(save).toHaveBeenCalledTimes(1);
});

it('ignores a late native read after the window has already fetched a newer theme', async () => {
  vi.spyOn(bridge, 'isNativeThemeHost').mockReturnValue(true);
  let resolveFirst!: (prefs: ThemePreferences) => void;
  const first = new Promise<ThemePreferences>((resolve) => {
    resolveFirst = resolve;
  });
  vi.spyOn(bridge, 'loadNativeTheme').mockReturnValueOnce(first).mockResolvedValue(contrast);
  await act(async () => root.render(<TestHud />));
  await act(async () => {
    window.dispatchEvent(new Event('focus'));
  });
  expect(html.dataset.preset).toBe(contrast.preset);
  await act(async () => resolveFirst(light));
  expect(html.dataset.preset).toBe(contrast.preset);
  expect(localStorage.getItem(themeStorageKey)).toBeNull();
});

it('keeps rendering when the embedded browser denies storage', async () => {
  vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
    throw new Error('denied');
  });
  await act(async () => root.render(<TestHud />));
  expect(html.dataset.preset).toBe(defaultThemePreferences.preset);
});
