// @vitest-environment jsdom
import { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import { applyOptionalFeatureSnapshot } from '../../app/composerFlowFlag';
import { requestSettingsSection } from './settingsSections';

vi.mock('../../nexus/api', () => ({
  nexus: { getSystemUpdates: () => Promise.resolve({ nexus_update_available: true }) },
}));
vi.mock('./GeneralSettings', () => ({ GeneralSettings: () => <p>conteúdo geral</p> }));
vi.mock('./AppearanceSettings', () => ({ AppearanceSettings: () => <p>conteúdo aparência</p> }));
vi.mock('./NotificationSettings', () => ({ NotificationSettings: () => <p>conteúdo avisos</p> }));
vi.mock('./RemoteAccessTab', () => ({ RemoteAccessTab: () => <p>conteúdo remoto</p> }));
vi.mock('./IntelligenceSettings', () => ({
  IntelligenceSettings: () => <input aria-label="rascunho" />,
}));
vi.mock('./DiagnosticsSettings', () => ({
  DiagnosticsSettings: () => <p>conteúdo diagnóstico</p>,
}));
vi.mock('./extensions/ExtensionSettings', () => ({ ExtensionSettings: () => null }));
vi.mock('../hud/HudSettings', () => ({ HudSettings: () => <p>conteúdo hud</p> }));
vi.mock('../voice/VoiceSettings', () => ({ VoiceSettings: () => <p>conteúdo voz</p> }));
vi.mock('../work/FeatureTour', () => ({ FeatureTour: () => null }));

import { SettingsSurface } from './SettingsSurface';

let container: HTMLDivElement;
let root: ReturnType<typeof createRoot>;
const mount = () => act(async () => root.render(<SettingsSurface onTour={() => {}} />));
const tab = (id: string) => container.querySelector<HTMLButtonElement>(`#settings-tab-${id}`)!;
const selected = () => container.querySelector('[role="tab"][aria-selected="true"]')?.id;

beforeEach(() => {
  container = document.body.appendChild(document.createElement('div'));
  root = createRoot(container);
});
afterEach(() => {
  act(() => root.unmount());
  container.remove();
  applyOptionalFeatureSnapshot(null);
});

describe('SettingsSurface', () => {
  it('opens on appearance and says in words that an update waits in General', async () => {
    await mount();
    expect(selected()).toBe('settings-tab-appearance');
    expect(tab('general').textContent).toContain('Atualização disponível');
  });

  it('opens on the section a shortcut asked for', async () => {
    requestSettingsSection('remote');
    await mount();
    expect(selected()).toBe('settings-tab-remote');
    expect(container.textContent).toContain('conteúdo remoto');
  });

  it('follows a shortcut while it is already open', async () => {
    await mount();
    await act(async () => requestSettingsSection('hud'));
    expect(selected()).toBe('settings-tab-hud');
    await act(async () => tab('appearance').click());
    await act(async () => requestSettingsSection('hud'));
    expect(selected()).toBe('settings-tab-hud');
  });

  it('moves between sections with the arrow keys and keeps one tab stop', async () => {
    await mount();
    tab('appearance').focus();
    const press = (key: string) =>
      act(async () => {
        document.activeElement!.dispatchEvent(new KeyboardEvent('keydown', { key, bubbles: true }));
      });
    await press('ArrowDown');
    expect(document.activeElement?.id).toBe('settings-tab-notifications');
    await press('End');
    expect(selected()).toBe('settings-tab-diagnostics');
    await press('ArrowDown');
    expect(selected()).toBe('settings-tab-general');
    expect(container.querySelectorAll('[role="tab"][tabindex="0"]')).toHaveLength(1);
  });

  it('keeps an unfinished Intelligence draft while another section is read', async () => {
    requestSettingsSection('intelligence');
    await mount();
    container.querySelector<HTMLInputElement>('[aria-label="rascunho"]')!.value = 'http://local';
    await act(async () => tab('appearance').click());
    await act(async () => tab('intelligence').click());
    expect(container.querySelector<HTMLInputElement>('[aria-label="rascunho"]')!.value).toBe(
      'http://local',
    );
  });

  it('offers Voice only when the server turned it on', async () => {
    requestSettingsSection('voice');
    await mount();
    expect(tab('voice')).toBeNull();
    expect(selected()).toBe('settings-tab-appearance');
    await act(async () =>
      applyOptionalFeatureSnapshot({ global: true, features: { VOICE_ACTIONS: true } }),
    );
    expect(selected()).toBe('settings-tab-voice');
    expect(container.textContent).toContain('conteúdo voz');
  });
});
