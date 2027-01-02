// @vitest-environment jsdom
import { act, useLayoutEffect } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, expect, it, vi } from 'vitest';
import { ThemeProvider, useTheme } from './ThemeProvider';
import { defaultThemePreferences, themeStorageKey, type ThemePreferences } from './theme';

const light: ThemePreferences = {
  ...defaultThemePreferences,
  preset: 'nexus-light',
  scheme: 'light',
};
const native: ThemePreferences = {
  ...defaultThemePreferences,
  preset: 'high-contrast-dark',
  scheme: 'high-contrast',
  reducedMotion: true,
  fontScale: 1.25,
};
const html = document.documentElement;
let root: Root;
let current: ReturnType<typeof useTheme>;

function ThemeConsumer() {
  const theme = useTheme();
  useLayoutEffect(() => {
    current = theme;
  }, [theme]);
  return null;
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

async function renderTheme() {
  const fallback = Promise.withResolvers<ThemePreferences | null>();
  const load = vi.fn(() => fallback.promise);
  const save = vi.fn<(preferences: ThemePreferences) => void>();
  await act(async () => {
    root.render(
      <ThemeProvider onPreferencesChange={save} loadFallback={load}>
        <ThemeConsumer />
      </ThemeProvider>,
    );
  });
  return { load, save, resolve: fallback.resolve };
}

it.each(['corrupt', 'denied', 'missing', 'unknown preset'])(
  'recovers the native theme when browser storage is %s',
  async (state) => {
    if (state === 'corrupt') {
      localStorage.setItem(themeStorageKey, '{');
    } else if (state === 'unknown preset') {
      localStorage.setItem(themeStorageKey, JSON.stringify({ preset: 'invalid' }));
    } else if (state === 'denied') {
      vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
        throw new Error('denied');
      });
    }
    const { load, save, resolve } = await renderTheme();
    expect(load).toHaveBeenCalledTimes(1);
    expect(save).not.toHaveBeenCalled();
    await act(async () => resolve(native));
    expect(current.preset).toBe(native.preset);
    expect(current.reducedMotion).toBe(true);
    expect(html.dataset.fontScale).toBe('1.25');
    expect(html.dataset.theme).toBe('high-contrast');
    expect(save).not.toHaveBeenCalledWith(defaultThemePreferences);
    if (state !== 'denied') {
      expect(JSON.parse(localStorage.getItem(themeStorageKey) ?? 'null')).toEqual(native);
    }
  },
);

it('does not publish defaults when the native theme is unavailable', async () => {
  localStorage.setItem(themeStorageKey, '{');
  const { load, save, resolve } = await renderTheme();
  expect(load).toHaveBeenCalledTimes(1);
  await act(async () => resolve(null));
  expect(current.preset).toBe(defaultThemePreferences.preset);
  expect(save).not.toHaveBeenCalled();
});

it('keeps an explicit choice when an earlier native read completes late', async () => {
  localStorage.setItem(themeStorageKey, '{');
  const { load, save, resolve } = await renderTheme();
  expect(load).toHaveBeenCalledTimes(1);
  await act(async () => current.setPreset(light.preset));
  await act(async () => resolve(native));
  expect(current.preset).toBe(light.preset);
  expect(html.dataset.theme).toBe('light');
  expect(save.mock.calls).toEqual([[light]]);
});

it('publishes a valid local theme without consulting the native fallback', async () => {
  localStorage.setItem(themeStorageKey, JSON.stringify(light));
  const { load, save } = await renderTheme();
  expect(current.preset).toBe(light.preset);
  expect(load).not.toHaveBeenCalled();
  expect(save.mock.calls).toEqual([[light]]);
});

it('updates font scale when both legacy and current browser writes are denied', async () => {
  localStorage.setItem(themeStorageKey, JSON.stringify(light));
  vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
    throw new Error('denied');
  });
  const { save } = await renderTheme();
  await act(async () => current.setFontScale(1.5));
  expect(current.fontScale).toBe(1.5);
  expect(html.style.getPropertyValue('--nx-font-scale')).toBe('1.5');
  expect(save).toHaveBeenLastCalledWith({ ...light, fontScale: 1.5 });
});
