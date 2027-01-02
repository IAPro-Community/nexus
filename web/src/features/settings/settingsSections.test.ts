// @vitest-environment jsdom
import { afterEach, describe, expect, it, vi } from 'vitest';
import {
  onSettingsSectionRequest,
  pendingSettingsSection,
  requestSettingsSection,
  resolveSettingsSection,
  settingsSectionFromKind,
} from './settingsSections';

let stop = () => {};
afterEach(() => stop());

describe('settings sections', () => {
  it('keeps links written with the former tab names working', () => {
    expect(resolveSettingsSection('updates')).toBe('general');
    expect(resolveSettingsSection('accessibility')).toBe('appearance');
    expect(resolveSettingsSection('capacity')).toBe('limits');
    expect(settingsSectionFromKind('settings-hud')).toBe('notifications');
    expect(resolveSettingsSection('remote')).toBe('remote');
  });

  it('rejects names that are not sections', () => {
    for (const value of [undefined, null, '', 'toString', '__proto__', 'billing'])
      expect(resolveSettingsSection(value)).toBeNull();
    expect(settingsSectionFromKind('settings')).toBeNull();
    expect(settingsSectionFromKind('projects')).toBeNull();
    expect(settingsSectionFromKind('settings-extensions')).toBe('extensions');
  });

  it('delivers a request made before the screen exists, once', () => {
    requestSettingsSection('extensions');
    expect(pendingSettingsSection()).toBe('extensions');
    const listener = vi.fn();
    stop = onSettingsSectionRequest(listener);
    expect(listener).toHaveBeenCalledExactlyOnceWith('extensions');
    expect(pendingSettingsSection()).toBeNull();
  });

  it('reaches a screen that is already open, including the same section again', () => {
    const listener = vi.fn();
    stop = onSettingsSectionRequest(listener);
    requestSettingsSection('remote');
    requestSettingsSection('remote');
    requestSettingsSection('billing');
    expect(listener.mock.calls).toEqual([['remote'], ['remote']]);
  });
});
