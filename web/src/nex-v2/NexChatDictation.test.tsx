// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { invalidateVoiceSettingsCache } from '../features/voice/voiceSettingsCache';
import './i18n';
import { NexChatTab } from './NexChatTab';
import { authedFetch } from './nexTransport';

const voice = vi.hoisted(() => ({ start: vi.fn(), stop: vi.fn(), cancel: vi.fn() }));
vi.unmock('./NexDictation');
vi.mock('./nexTransport', () => ({ authedFetch: vi.fn() }));
vi.mock('../features/voice/voiceCapture', async (original) => ({
  ...(await original<typeof import('../features/voice/voiceCapture')>()),
  startVoiceCapture: voice.start,
  supportsVoiceCapture: () => true,
}));

const fetch = vi.mocked(authedFetch);
const json = (body: unknown, status = 200) =>
  new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  });

let voiceOn: boolean;
let transcription: () => Response;
let root: Root;
let host: HTMLDivElement;

const input = () => host.querySelector<HTMLTextAreaElement>('[data-nex-chat-input]')!;
const button = (label: string) =>
  host.querySelector<HTMLButtonElement>(`form button[aria-label="${label}"]`);
const press = (label: string) => act(async () => button(label)!.click());
const calls = (path: string) => fetch.mock.calls.filter(([url]) => url === path);

/** The dictation code is loaded when the chat opens. */
const settle = () => act(() => vi.dynamicImportSettled());
const render = async (privacy = false) => {
  await act(async () => {
    root.render(
      <NexChatTab
        privacyMode={privacy}
        projectId="project"
        conversationId="thread"
        conversationLabel="thread"
        initialHistory={[]}
        initialMemories={[]}
        initialReceipts={[]}
        onSelectThread={vi.fn()}
        onOpenSettings={vi.fn()}
        onOpenWorkspaceChat={vi.fn()}
        onReplyResolved={vi.fn()}
      />,
    );
  });
  await settle();
  await settle();
};
const fill = (text: string) =>
  act(async () => {
    Object.getOwnPropertyDescriptor(HTMLTextAreaElement.prototype, 'value')?.set?.call(
      input(),
      text,
    );
    input().dispatchEvent(new Event('input', { bubbles: true }));
  });

beforeEach(() => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  invalidateVoiceSettingsCache();
  voiceOn = true;
  transcription = () => json({ text: ' olá mundo ' });
  fetch.mockImplementation(async (url) => {
    if (url === '/api/v1/system/features')
      return json({ global: true, features: { VOICE_ACTIONS: voiceOn } });
    if (url === '/api/v1/voice/settings')
      return json({
        enabled: true,
        max_capture_seconds: 60,
        language: 'pt-BR',
        providers: [{ enabled: true, configured: true }],
      });
    if (url === '/api/v1/voice/transcribe') return transcription();
    return json({}, 404);
  });
  voice.start.mockResolvedValue({ stop: voice.stop, cancel: voice.cancel });
  voice.stop.mockResolvedValue({
    blob: new Blob(['audio']),
    durationMs: 800,
    mimeType: 'audio/webm',
  });
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});
afterEach(async () => {
  await act(async () => root.unmount());
  host.remove();
  vi.resetAllMocks();
  vi.unstubAllGlobals();
});

describe('Nex chat dictation', () => {
  it('writes what was said into the message and leaves sending to the person', async () => {
    await render();
    await fill('rascunho');
    await press('Ditar neste campo');
    await press('Parar e transcrever');

    expect(input().value).toBe('rascunho olá mundo');
    const [, sent] = calls('/api/v1/voice/transcribe')[0];
    expect(sent?.method).toBe('POST');
    expect(sent?.body).toBeInstanceOf(FormData);
    expect(fetch.mock.calls.filter(([, options]) => options?.method === 'POST')).toHaveLength(1);
  });

  it('says why a recording was not transcribed and keeps the draft', async () => {
    transcription = () => json({ attempts: [{ status: 'RATE_LIMITED' }] }, 503);
    await render();
    await fill('rascunho');
    await press('Ditar neste campo');
    await press('Parar e transcrever');

    expect(input().value).toBe('rascunho');
    expect(host.querySelector('[data-nex-dictation-status]')?.textContent).toBe(
      'O provedor de voz atingiu o limite de uso. Tente mais tarde.',
    );
    expect(button('Tentar de novo com o mesmo áudio')).not.toBeNull();
  });

  it('offers no microphone while voice actions are off', async () => {
    voiceOn = false;
    await render();
    expect(input()).not.toBeNull();
    expect(button('Ditar neste campo')).toBeNull();
  });

  it('offers no microphone while the chat is private', async () => {
    await render(true);
    expect(host.querySelector('[aria-label="Ditar neste campo"]')).toBeNull();
    expect(calls('/api/v1/voice/settings')).toHaveLength(0);
  });
});
