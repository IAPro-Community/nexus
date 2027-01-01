import { transcribesHere, voiceSettingsForAudio } from '../voice/voiceSettingsCache';
import { WAV_RATE, toWav } from '../voice/wav';
import { CHAT_FILE_LIMITS, chatFileKind } from './chatFiles';

/** Past this, the WAV of a recording no longer fits in what the server takes. */
const LONGEST_SECONDS = CHAT_FILE_LIMITS.audio / (WAV_RATE * 2);

/** What the file says about its length, without decoding it. */
const secondsOf = (file: Blob) =>
  new Promise<number>((resolve) => {
    const audio = document.createElement('audio');
    const url = URL.createObjectURL(file);
    const answer = (seconds: number) => {
      window.clearTimeout(timer);
      URL.revokeObjectURL(url);
      resolve(seconds);
    };
    const timer = window.setTimeout(() => answer(Number.NaN), 3000);
    audio.preload = 'metadata';
    audio.onloadedmetadata = () => answer(audio.duration);
    audio.onerror = () => answer(Number.NaN);
    audio.src = url;
  });

/**
 * The WAV sent beside an attached recording when this computer is the one that
 * will transcribe it. The attachment itself stays as the person chose it.
 */
export async function transcriptionWav(
  file: File,
  duration: (file: Blob) => Promise<number> = secondsOf,
): Promise<Blob | undefined> {
  if (chatFileKind(file) !== 'audio' || file.type === 'audio/wav') return undefined;
  try {
    if (!transcribesHere(await voiceSettingsForAudio())) return undefined;
    // Decoding hours of audio would take the page down; recordings made by a
    // browser often do not say how long they are, and those are tried.
    const seconds = await duration(file);
    if (Number.isFinite(seconds) && seconds > LONGEST_SECONDS) return undefined;
    const wav = await toWav(file);
    return wav.size > CHAT_FILE_LIMITS.audio ? undefined : wav;
  } catch {
    return undefined; // the server says it could not transcribe
  }
}
