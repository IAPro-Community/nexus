import { beforeEach, describe, expect, it, vi } from 'vitest';

const voice = vi.hoisted(() => ({ voiceSettingsForAudio: vi.fn(), toWav: vi.fn() }));
vi.mock('../voice/voiceSettingsCache', () => ({
  voiceSettingsForAudio: voice.voiceSettingsForAudio,
  transcribesHere: (settings: { local?: { state: string } }) => settings.local?.state === 'ready',
}));
vi.mock('../voice/wav', () => ({ WAV_RATE: 16_000, toWav: voice.toWav }));

import { transcriptionWav } from './transcriptionAudio';

const short = async () => 12;
const file = (name: string, type: string) => new File(['audio'], name, { type });

beforeEach(() => {
  vi.clearAllMocks();
  voice.voiceSettingsForAudio.mockResolvedValue({ local: { state: 'ready' } });
  voice.toWav.mockResolvedValue(new Blob(['wav'], { type: 'audio/wav' }));
});

describe('transcriptionWav', () => {
  it('makes a WAV of attached audio when this computer transcribes', async () => {
    expect(await transcriptionWav(file('a.mp3', 'audio/mpeg'), short)).toBeDefined();
  });

  it('recognizes a recording the browser calls video', async () => {
    expect(await transcriptionWav(file('nota.webm', 'video/webm'), short)).toBeDefined();
  });

  it('leaves alone what is not audio, and everything when a service transcribes', async () => {
    expect(await transcriptionWav(file('a.txt', 'text/plain'), short)).toBeUndefined();
    voice.voiceSettingsForAudio.mockResolvedValue({});
    expect(await transcriptionWav(file('a.mp3', 'audio/mpeg'), short)).toBeUndefined();
    expect(voice.toWav).not.toHaveBeenCalled();
  });

  it('does not decode hours of audio that could never fit', async () => {
    expect(await transcriptionWav(file('a.ogg', 'audio/ogg'), async () => 7200)).toBeUndefined();
    expect(voice.toWav).not.toHaveBeenCalled();
  });

  it('tries when the file does not say how long it is', async () => {
    expect(
      await transcriptionWav(file('a.webm', 'audio/webm'), async () => Infinity),
    ).toBeDefined();
  });
});
