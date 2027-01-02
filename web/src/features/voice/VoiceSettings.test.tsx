// @vitest-environment jsdom
import { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';

const api = vi.hoisted(() => ({
  getVoiceSettings: vi.fn(),
  updateVoiceSettings: vi.fn(),
  installLocalVoice: vi.fn(),
  removeLocalVoice: vi.fn(),
}));
vi.mock('../../nexus/api', () => ({ nexus: api }));

import { VoiceSettings } from './VoiceSettings';

const settings = (state: 'absent' | 'ready') => ({
  version: 1,
  enabled: true,
  language: 'pt',
  terminal_enabled: true,
  nexus_control_enabled: true,
  automatic_fallback: true,
  max_capture_seconds: 60,
  providers: [],
  local: { available: true, state, model_bytes: 487_601_967, downloaded_bytes: 0 },
});
let node: HTMLDivElement;
let root: Root;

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

describe('VoiceSettings', () => {
  it('says the online services are not used while this computer transcribes', async () => {
    api.getVoiceSettings.mockResolvedValue(settings('ready'));
    await act(async () => root.render(<VoiceSettings />));
    expect(node.textContent).toContain('ficam sem uso');
  });

  it('says nothing of the kind before the model is installed', async () => {
    api.getVoiceSettings.mockResolvedValue(settings('absent'));
    await act(async () => root.render(<VoiceSettings />));
    expect(node.textContent).not.toContain('ficam sem uso');
  });

  it('updates that note as soon as the model is removed', async () => {
    api.getVoiceSettings.mockResolvedValue(settings('ready'));
    api.removeLocalVoice.mockResolvedValue(settings('absent').local);
    await act(async () => root.render(<VoiceSettings />));
    const press = (name: string) =>
      act(async () => {
        [...document.querySelectorAll('button')]
          .filter((item) => item.textContent?.trim() === name)
          .at(-1)
          ?.click();
      });
    await press('Remover modelo');
    await press('Remover modelo');
    expect(api.removeLocalVoice).toHaveBeenCalledTimes(1);
    expect(node.textContent).not.toContain('ficam sem uso');
  });
});
