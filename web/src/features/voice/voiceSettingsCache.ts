import { nexus } from '../../nexus/api';
import type { VoiceSettingsView } from './voiceModel';

let cached: VoiceSettingsView | null = null;
let pending: Promise<VoiceSettingsView> | null = null;

export const cachedVoiceSettings = () => cached;

/** One read shared by every microphone on the screen. */
export function loadVoiceSettings() {
  if (cached) return Promise.resolve(cached);
  if (pending) return pending;
  const request = nexus
    .getVoiceSettings()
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
