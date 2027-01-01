import type { VoiceSettingsView } from './voiceModel';
import { voiceTransport } from './voiceTransport';

let cached: VoiceSettingsView | null = null;
let pending: Promise<VoiceSettingsView> | null = null;

export const cachedVoiceSettings = () => cached;

/** With the model installed the computer transcribes, and it reads WAV. */
export const transcribesHere = (settings: VoiceSettingsView | null | undefined) =>
  settings?.local?.state === 'ready';

/** One read shared by every microphone on the screen. */
export function loadVoiceSettings() {
  if (cached) return Promise.resolve(cached);
  if (pending) return pending;
  const request = voiceTransport()
    .settings()
    .then((settings) => {
      if (pending === request) cached = settings;
      return settings;
    })
    .finally(() => {
      if (pending === request) pending = null;
    });
  pending = request;
  return request;
}

export const invalidateVoiceSettingsCache = () => {
  cached = null;
  pending = null;
};

/**
 * For a recording about to be sent. Where this computer could transcribe and did
 * not yet, the settings are read again: the model may have arrived since, from
 * this screen or from another.
 */
export async function voiceSettingsForAudio() {
  const settings = await loadVoiceSettings();
  if (!settings.local?.available || settings.local.state === 'ready') return settings;
  invalidateVoiceSettingsCache();
  return loadVoiceSettings();
}
