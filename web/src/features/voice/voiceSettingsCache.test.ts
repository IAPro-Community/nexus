import { beforeEach, describe, expect, it, vi } from 'vitest';

const api = vi.hoisted(() => ({ getVoiceSettings: vi.fn() }));
vi.mock('../../nexus/api', () => ({ nexus: api }));

import {
  invalidateVoiceSettingsCache,
  loadVoiceSettings,
  voiceSettingsForAudio,
} from './voiceSettingsCache';

const settings = (state?: string) => ({
  enabled: true,
  ...(state ? { local: { available: true, state } } : {}),
});

beforeEach(() => {
  vi.clearAllMocks();
  invalidateVoiceSettingsCache();
});

describe('voiceSettingsForAudio', () => {
  it('notices a model that arrived after the screen first read the settings', async () => {
    api.getVoiceSettings.mockResolvedValueOnce(settings('downloading'));
    await loadVoiceSettings();
    api.getVoiceSettings.mockResolvedValueOnce(settings('ready'));
    expect((await voiceSettingsForAudio()).local?.state).toBe('ready');
  });

  it('asks nothing again when there is nothing that could have changed', async () => {
    api.getVoiceSettings.mockResolvedValue(settings());
    await loadVoiceSettings();
    await voiceSettingsForAudio();
    expect(api.getVoiceSettings).toHaveBeenCalledTimes(1);
  });
});
