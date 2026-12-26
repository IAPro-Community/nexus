// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import {
  OPTIONAL_FEATURE_KEYS,
  applyOptionalFeatureSnapshot,
  getOptionalFeatures,
} from '../../app/composerFlowFlag';
import { nexus } from '../../nexus/api';
import { FeatureSwitches } from './FeatureSwitches';

const snapshot = (off: string[] = [], sources: Record<string, string> = {}) => ({
  global: true,
  features: Object.fromEntries(OPTIONAL_FEATURE_KEYS.map((key) => [key, !off.includes(key)])),
  sources,
});
let host: HTMLElement;
let root: Root;
const show = () => act(async () => root.render(<FeatureSwitches />));
const switches = () => [...host.querySelectorAll<HTMLButtonElement>('[role="switch"]')];
const switchOf = (name: string) => {
  const found = switches().find(
    (item) => item.closest('label')?.querySelector('strong')?.textContent === name,
  );
  if (!found) throw new Error(`no switch: ${name}`);
  return found;
};
const toggle = (name: string) => act(async () => switchOf(name).click());
const byRole = (role: string) => host.querySelector(`[role="${role}"]`);

describe('FeatureSwitches', () => {
  beforeEach(() => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    applyOptionalFeatureSnapshot(snapshot([], { VISUAL_DIFF: 'environment' }));
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.restoreAllMocks();
    applyOptionalFeatureSnapshot(null);
  });

  it('turns a feature off at once', async () => {
    const save = vi.spyOn(nexus, 'setFeature').mockResolvedValue(snapshot(['VOICE_ACTIONS']));
    await show();
    expect(switches()).toHaveLength(OPTIONAL_FEATURE_KEYS.length);
    await toggle('Voice Actions');
    expect(save).toHaveBeenCalledWith('VOICE_ACTIONS', false);
    expect(getOptionalFeatures().VOICE_ACTIONS_ENABLED).toBe(false);
    expect(byRole('status')).toBeNull();
  });

  it('keeps the open workspace as it is until the page reloads', async () => {
    const save = vi.spyOn(nexus, 'setFeature').mockResolvedValue(snapshot(['FLOW']));
    await show();
    await toggle('Flow');
    expect(getOptionalFeatures().COMPOSER_FLOW_ENABLED).toBe(true);
    expect(switchOf('Flow').getAttribute('aria-checked')).toBe('false');
    expect(byRole('status')?.textContent).toContain('novas operações são bloqueadas na hora');
    save.mockResolvedValue(snapshot(['FLOW', 'VOICE_ACTIONS']));
    await toggle('Voice Actions');
    expect(getOptionalFeatures().COMPOSER_FLOW_ENABLED).toBe(true);
    expect(getOptionalFeatures().VOICE_ACTIONS_ENABLED).toBe(false);
    save.mockResolvedValue(snapshot(['VOICE_ACTIONS']));
    await toggle('Flow');
    expect(byRole('status')).toBeNull();
  });

  it('locks what the environment decided', async () => {
    await show();
    const locked = switchOf('Visual Diff');
    expect(locked.disabled).toBe(true);
    expect(locked.closest('label')?.textContent).toContain('variável de ambiente');
  });

  it('says when saving failed and keeps the value', async () => {
    vi.spyOn(nexus, 'setFeature').mockRejectedValue(new Error('offline'));
    await show();
    await toggle('Smart Layouts');
    expect(byRole('alert')?.textContent).toContain('offline');
    expect(getOptionalFeatures().SMART_LAYOUTS_ENABLED).toBe(true);
  });
});
