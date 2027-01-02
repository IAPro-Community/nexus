// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { LocalTranscription } from './voiceModel';

const api = vi.hoisted(() => ({
  getVoiceSettings: vi.fn(),
  installLocalVoice: vi.fn(),
  removeLocalVoice: vi.fn(),
}));
vi.mock('../../nexus/api', () => ({ nexus: api }));

import { LocalTranscriptionCard } from './LocalTranscriptionCard';

const local = (over: Partial<LocalTranscription> = {}): LocalTranscription => ({
  available: true,
  state: 'absent',
  model_bytes: 487_601_967,
  downloaded_bytes: 0,
  ...over,
});
let node: HTMLDivElement;
let root: Root;
const show = (value?: LocalTranscription) =>
  act(async () => root.render(<LocalTranscriptionCard initial={value} />));
const button = (name: string) =>
  [...document.querySelectorAll('button')].find((item) => item.textContent?.trim() === name);

beforeEach(() => {
  vi.clearAllMocks();
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  node = document.body.appendChild(document.createElement('div'));
  root = createRoot(node);
});
afterEach(() => {
  act(() => root.unmount());
  document.body.innerHTML = '';
  vi.unstubAllGlobals();
});

describe('LocalTranscriptionCard', () => {
  it('shows nothing when the installation has no transcription program', async () => {
    await show(local({ available: false }));
    expect(node.textContent).toBe('');
  });

  it('downloads only after the person confirms the size', async () => {
    api.installLocalVoice.mockResolvedValue(local({ state: 'downloading' }));
    await show(local());
    await act(async () => button('Baixar modelo')!.click());
    expect(api.installLocalVoice).not.toHaveBeenCalled();
    expect(document.body.textContent).toContain('488 MB');
    const confirm = [...document.querySelectorAll('button')]
      .filter((item) => item.textContent?.trim() === 'Baixar modelo')
      .at(-1)!;
    await act(async () => confirm.click());
    expect(api.installLocalVoice).toHaveBeenCalledTimes(1);
    expect(node.querySelector('progress')).not.toBeNull();
  });

  it('says why a download failed and offers it again', async () => {
    await show(local({ state: 'failed', error: 'download returned HTTP 503' }));
    expect(node.textContent).toContain('HTTP 503');
    expect(button('Baixar modelo')).toBeDefined();
  });

  it('says that audio stays here once the model is installed', async () => {
    await show(local({ state: 'ready' }));
    expect(node.textContent).toContain('não é enviado a nenhum serviço');
    expect(button('Remover modelo')).toBeDefined();
  });

  it('offers to download again or remove a damaged model', async () => {
    await show(local({ state: 'damaged' }));
    expect(node.textContent).toContain('incompleto');
    expect(button('Baixar modelo')).toBeDefined();
    expect(button('Remover modelo')).toBeDefined();
  });

  it('lets the model be removed where the program is gone', async () => {
    await show(local({ available: false, state: 'ready' }));
    expect(button('Remover modelo')).toBeDefined();
    expect(button('Baixar modelo')).toBeUndefined();
    expect(node.textContent).toContain('não está nesta instalação');
  });
});
