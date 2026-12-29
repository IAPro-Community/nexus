import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { defaultThemePreferences, type ThemePreferences } from '../design-system/theme/theme';
import {
  isNativeThemeHost,
  loadInitialNativeTheme,
  loadNativeTheme,
  saveNativeTheme,
} from './nativeTheme';

const invoke = vi.hoisted(() => vi.fn<(...args: unknown[]) => Promise<unknown>>());
vi.mock('@wailsio/runtime', () => ({ Call: { ByName: invoke } }));

const app = 'github.com/IAPro-Community/nexus/internal/desktop.App';
const light: ThemePreferences = {
  ...defaultThemePreferences,
  preset: 'nexus-light',
  scheme: 'light',
  fontScale: 1.25,
  reducedMotion: true,
};

describe('native theme preferences', () => {
  beforeEach(() => {
    vi.stubGlobal('window', { location: { protocol: 'wails:', hostname: 'wails.localhost' } });
    vi.stubGlobal('navigator', { userAgent: 'Test' });
    invoke.mockReset();
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it('never calls Wails or writes browser storage outside the native host', async () => {
    const storage = { getItem: vi.fn(), setItem: vi.fn() };
    vi.stubGlobal('window', {
      location: { protocol: 'https:', hostname: 'localhost' },
      localStorage: storage,
    });
    expect(isNativeThemeHost()).toBe(false);
    await saveNativeTheme(light);
    expect(await loadNativeTheme()).toBeNull();
    expect(storage.setItem).not.toHaveBeenCalled();
    expect(storage.getItem).not.toHaveBeenCalled();
    vi.stubGlobal('window', undefined);
    expect(isNativeThemeHost()).toBe(false);
    await saveNativeTheme(light);
    expect(await loadNativeTheme()).toBeNull();
    expect(invoke).not.toHaveBeenCalled();
  });

  it('keeps only theme preferences when exchanging data with App', async () => {
    expect(isNativeThemeHost()).toBe(true);
    const extended = { ...light, internal: 'unrelated' };
    invoke.mockResolvedValueOnce(undefined).mockResolvedValueOnce(extended);
    await saveNativeTheme(extended);
    expect(await loadNativeTheme()).toEqual(light);
    expect(invoke.mock.calls).toEqual([
      [`${app}.SaveThemePreferences`, light],
      [`${app}.LoadThemePreferences`],
    ]);
  });

  it('normalizes valid native presets using the workspace theme rules', async () => {
    invoke.mockResolvedValueOnce({ ...light, fontScale: 500, scheme: 'dark' });
    expect(await loadNativeTheme()).toEqual({ ...light, fontScale: 1 });
  });

  it('only initializes defaults when the desktop confirms an empty profile', async () => {
    invoke
      .mockResolvedValueOnce(null)
      .mockRejectedValueOnce(new Error('read unavailable'))
      .mockResolvedValueOnce(light);
    expect(await loadInitialNativeTheme()).toEqual(defaultThemePreferences);
    expect(await loadInitialNativeTheme()).toBeNull();
    expect(await loadInitialNativeTheme()).toEqual(light);
  });

  it('returns null for missing, malformed or unavailable native preferences', async () => {
    for (const value of [
      null,
      undefined,
      'dark',
      {},
      [],
      { preset: 'invalid' },
      { preset: '__proto__' },
    ]) {
      invoke.mockResolvedValueOnce(value);
      expect(await loadNativeTheme()).toBeNull();
    }
    invoke.mockRejectedValueOnce(new Error('binding unavailable'));
    expect(await loadNativeTheme()).toBeNull();
  });

  it('finishes writes in order and recovers after a failed write', async () => {
    const pending = Promise.withResolvers<void>();
    const started = Promise.withResolvers<void>();
    invoke
      .mockImplementationOnce(() => {
        started.resolve();
        return pending.promise;
      })
      .mockResolvedValueOnce(undefined)
      .mockResolvedValueOnce(light);
    const first = saveNativeTheme(defaultThemePreferences);
    const next = { ...light };
    const last = saveNativeTheme(next);
    next.fontScale = 2;
    const loaded = loadNativeTheme();
    await started.promise;
    expect(invoke).toHaveBeenCalledTimes(1);
    pending.reject(new Error('write failed'));
    await Promise.all([first, last]);
    expect(await loaded).toEqual(light);
    expect(invoke.mock.calls).toEqual([
      [`${app}.SaveThemePreferences`, defaultThemePreferences],
      [`${app}.SaveThemePreferences`, light],
      [`${app}.LoadThemePreferences`],
    ]);
  });
});
