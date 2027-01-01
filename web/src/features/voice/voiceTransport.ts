import { nexus } from '../../nexus/api';
import type { VoiceSettingsView, VoiceTranscribeResult } from './voiceModel';

/** How the recorder reaches the computer. The Nex window signs its own requests. */
export interface VoiceTransport {
  settings: () => Promise<VoiceSettingsView>;
  transcribe: (form: FormData, signal: AbortSignal) => Promise<VoiceTranscribeResult>;
}

let current: VoiceTransport = {
  settings: () => nexus.getVoiceSettings(),
  transcribe: (form, signal) => nexus.transcribeVoice(form, signal),
};

export const voiceTransport = () => current;

export const setVoiceTransport = (next: VoiceTransport) => {
  current = next;
};
