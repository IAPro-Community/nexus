// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import {
  OPTIONAL_FEATURE_KEYS,
  applyOptionalFeatureSnapshot,
  getOptionalFeatures,
} from '../../app/composerFlowFlag';
import { NexusAPIError, nexus } from '../../nexus/api';
import { FeatureSwitches } from './FeatureSwitches';

const snapshot = (off: string[] = [], sources: Record<string, string> = {}) => ({
  global: true,
  features: Object.fromEntries(OPTIONAL_FEATURE_KEYS.map((key) => [key, !off.includes(key)])),
  sources,
});
let host: HTMLElement;
let root: Root;
const show = () => act(async () => root.render(<FeatureSwitches />));
const switches = () => [...host.querySelectorAll<HTMLButtonElement>('[role="switch"]')];
const switchOf = (name: string) => {
  const found = switches().find(
    (item) => item.closest('label')?.querySelector('strong')?.textContent === name,
  );
  if (!found) throw new Error(`no switch: ${name}`);
  return found;
};
const toggle = (name: string) => act(async () => switchOf(name).click());
const byRole = (role: string) => host.querySelector(`[role="${role}"]`);

describe('FeatureSwitches', () => {
  beforeEach(() => {
    (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
    applyOptionalFeatureSnapshot(snapshot([], { VISUAL_DIFF: 'environment' }));
    host = document.body.appendChild(document.createElement('div'));
    root = createRoot(host);
  });
  afterEach(() => {
    act(() => root.unmount());
    host.remove();
    vi.restoreAllMocks();
    applyOptionalFeatureSnapshot(null);
  });

  it('turns a feature off at once', async () => {
    const save = vi.spyOn(nexus, 'setFeature').mockResolvedValue(snapshot(['VOICE_ACTIONS']));
    await show();
    // No screen uses the parallel challenge, so it has no switch.
    expect(switches()).toHaveLength(OPTIONAL_FEATURE_KEYS.length - 1);
    expect(host.textContent).not.toContain('Parallel Challenge');
    await toggle('Voice Actions');
    expect(save).toHaveBeenCalledWith('VOICE_ACTIONS', false);
    expect(getOptionalFeatures().VOICE_ACTIONS_ENABLED).toBe(false);
    expect(byRole('status')).toBeNull();
  });

  it('keeps the open workspace as it is until the page reloads', async () => {
    const save = vi.spyOn(nexus, 'setFeature').mockResolvedValue(snapshot(['FLOW']));
    await show();
    await toggle('Flow');
    expect(getOptionalFeatures().COMPOSER_FLOW_ENABLED).toBe(true);
    expect(switchOf('Flow').getAttribute('aria-checked')).toBe('false');
    expect(byRole('status')?.textContent).toContain('novas operações são bloqueadas na hora');
    await act(async () => root.render(null));
    await show();
    expect(switchOf('Flow').getAttribute('aria-checked')).toBe('false');
    expect(byRole('status')?.textContent).toContain('novas operações são bloqueadas na hora');
    save.mockResolvedValue(snapshot(['FLOW', 'VOICE_ACTIONS']));
    await toggle('Voice Actions');
    expect(getOptionalFeatures().COMPOSER_FLOW_ENABLED).toBe(true);
    expect(getOptionalFeatures().VOICE_ACTIONS_ENABLED).toBe(false);
    save.mockResolvedValue(snapshot(['VOICE_ACTIONS']));
    await toggle('Flow');
    expect(byRole('status')).toBeNull();
  });

  it('locks what the environment decided', async () => {
    await show();
    const locked = switchOf('Visual Diff');
    expect(locked.disabled).toBe(true);
    expect(locked.closest('label')?.textContent).toContain('variável de ambiente');
  });

  it('confirms durable Mission work before turning Missions back on', async () => {
    applyOptionalFeatureSnapshot(snapshot(['MISSIONS']));
    const save = vi
      .spyOn(nexus, 'setFeature')
      .mockRejectedValueOnce(
        new NexusAPIError(409, { code: 'PENDING_MISSION_WORK' }, 'Mission work needs confirmation'),
      )
      .mockResolvedValue(snapshot());
    await show();
    await toggle('Missions');
    expect(save).toHaveBeenCalledWith('MISSIONS', true);
    const dialog = document.querySelector('[role="alertdialog"]');
    expect(dialog?.textContent).toContain('consumir a cota do provedor');
    const confirm = [...dialog!.querySelectorAll('button')].find((button) =>
      button.textContent?.includes('Ligar e retomar trabalhos confirmados'),
    );
    expect(confirm).toBeDefined();
    await act(async () => confirm?.click());
    expect(save).toHaveBeenCalledWith('MISSIONS', true, { confirmPendingWork: true });
  });

  it('explains why held Mission work needs confirmation without assuming startup caused it', async () => {
    applyOptionalFeatureSnapshot({
      ...snapshot(['MISSIONS']),
      missions_held_for_confirmation: true,
    });
    await show();
    expect(byRole('status')?.textContent).toContain(
      'Trabalhos existentes de Missions aguardam sua confirmação',
    );
    expect(byRole('status')?.textContent).not.toContain('inicialização');
  });

  it('refreshes the authoritative snapshot after a feature save fails', async () => {
    applyOptionalFeatureSnapshot(snapshot(['MISSIONS']));
    const save = vi
      .spyOn(nexus, 'setFeature')
      .mockRejectedValueOnce(
        new NexusAPIError(409, { code: 'PENDING_MISSION_WORK' }, 'Mission work needs confirmation'),
      )
      .mockResolvedValueOnce(snapshot())
      .mockRejectedValueOnce(
        new NexusAPIError(
          503,
          { code: 'MISSION_PAUSE_INCOMPLETE' },
          'Missions is off but not all runs paused',
        ),
      );
    const reload = vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(JSON.stringify(snapshot(['MISSIONS'])), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    await show();
    await toggle('Missions');
    const dialog = document.querySelector('[role="alertdialog"]');
    const confirm = [...dialog!.querySelectorAll('button')].find((button) =>
      button.textContent?.includes('Ligar e retomar trabalhos confirmados'),
    );
    await act(async () => confirm?.click());
    expect(getOptionalFeatures().PENDING.MISSIONS).toBe(true);
    await toggle('Missions');
    expect(reload).toHaveBeenCalledWith('/api/v1/system/features', expect.any(Object));
    expect(save).toHaveBeenCalledTimes(3);
    expect(getOptionalFeatures().FLAGS.MISSIONS).toBe(false);
    expect(getOptionalFeatures().PENDING.MISSIONS).toBeUndefined();
    expect(byRole('alert')?.textContent).toContain('o Nexus não confirmou a pausa de todas');
  });

  it('keeps the open workspace stable after a partial Mission pause', async () => {
    applyOptionalFeatureSnapshot(snapshot());
    vi.spyOn(nexus, 'setFeature').mockRejectedValueOnce(
      new NexusAPIError(
        503,
        { code: 'MISSION_PAUSE_INCOMPLETE' },
        'Missions is off but not all runs paused',
      ),
    );
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(JSON.stringify(snapshot(['MISSIONS'])), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    await show();
    await toggle('Missions');
    expect(getOptionalFeatures().FLAGS.MISSIONS).toBe(true);
    expect(getOptionalFeatures().PENDING.MISSIONS).toBe(false);
    expect(getOptionalFeatures().COMPOSER_FLOW_ENABLED).toBe(true);
    expect(switchOf('Missions').getAttribute('aria-checked')).toBe('false');
    expect(byRole('status')?.textContent).toContain('Recarregue para atualizar o menu e as abas');
    expect(byRole('alert')?.textContent).toContain('o Nexus não confirmou a pausa de todas');
  });

  it('shows the server value when turning Missions off was not saved', async () => {
    applyOptionalFeatureSnapshot(snapshot());
    vi.spyOn(nexus, 'setFeature').mockRejectedValueOnce(
      new NexusAPIError(
        500,
        { code: 'FEATURE_WRITE_FAILED' },
        'feature setting could not be saved',
      ),
    );
    vi.spyOn(globalThis, 'fetch').mockResolvedValue(
      new Response(JSON.stringify(snapshot()), {
        status: 200,
        headers: { 'Content-Type': 'application/json' },
      }),
    );
    await show();
    await toggle('Missions');
    expect(switchOf('Missions').getAttribute('aria-checked')).toBe('true');
    expect(getOptionalFeatures().FLAGS.MISSIONS).toBe(true);
    expect(getOptionalFeatures().PENDING.MISSIONS).toBeUndefined();
    expect(byRole('status')).toBeNull();
    expect(byRole('alert')?.textContent).toContain('A escolha não foi salva');
  });

  it('reconciles the server value after both the Mission save and refresh fail', async () => {
    applyOptionalFeatureSnapshot(snapshot());
    vi.spyOn(nexus, 'setFeature')
      .mockRejectedValueOnce(new Error('save response lost'))
      .mockResolvedValueOnce(snapshot(['MISSIONS', 'VOICE_ACTIONS']));
    vi.spyOn(globalThis, 'fetch').mockRejectedValueOnce(new Error('refresh unavailable'));

    await show();
    await toggle('Missions');
    expect(switchOf('Missions').getAttribute('aria-checked')).toBe('true');
    expect(getOptionalFeatures().PENDING.MISSIONS).toBeUndefined();

    await toggle('Voice Actions');
    expect(getOptionalFeatures().FLAGS.MISSIONS).toBe(true);
    expect(getOptionalFeatures().PENDING.MISSIONS).toBe(false);
    expect(switchOf('Missions').getAttribute('aria-checked')).toBe('false');
    expect(byRole('status')?.textContent).toContain('Recarregue para atualizar o menu e as abas');
  });

  it('reconciles a pending Mission change when another workspace feature is saved', async () => {
    applyOptionalFeatureSnapshot(snapshot());
    vi.spyOn(nexus, 'setFeature')
      .mockRejectedValueOnce(
        new NexusAPIError(
          503,
          { code: 'MISSION_PAUSE_INCOMPLETE' },
          'Missions is off but not all runs paused',
        ),
      )
      .mockResolvedValueOnce(snapshot(['MISSIONS', 'FLOW']));
    vi.spyOn(globalThis, 'fetch').mockRejectedValueOnce(new Error('refresh unavailable'));

    await show();
    await toggle('Missions');
    expect(getOptionalFeatures().PENDING.MISSIONS).toBeUndefined();

    await toggle('Flow');
    expect(getOptionalFeatures().FLAGS.MISSIONS).toBe(true);
    expect(getOptionalFeatures().PENDING.MISSIONS).toBe(false);
    expect(switchOf('Missions').getAttribute('aria-checked')).toBe('false');
    expect(byRole('status')?.textContent).toContain('Recarregue para atualizar o menu e as abas');
  });

  it('enables Missions without confirmation when no schedules are pending', async () => {
    applyOptionalFeatureSnapshot(snapshot(['MISSIONS']));
    const save = vi.spyOn(nexus, 'setFeature').mockResolvedValue(snapshot());
    await show();
    await toggle('Missions');
    expect(save).toHaveBeenCalledWith('MISSIONS', true);
    expect(document.querySelector('[role="alertdialog"]')).toBeNull();
  });

  it('says when saving failed and keeps the value', async () => {
    vi.spyOn(nexus, 'setFeature').mockRejectedValue(new Error('offline'));
    await show();
    await toggle('Smart Layouts');
    expect(byRole('alert')?.textContent).toContain('A escolha não foi salva');
    expect(getOptionalFeatures().SMART_LAYOUTS_ENABLED).toBe(true);
  });

  it('keeps switches unavailable and offers retry when the feature snapshot is missing', async () => {
    applyOptionalFeatureSnapshot(null);
    await show();
    expect(switches()).toHaveLength(0);
    expect(byRole('alert')?.textContent).toContain('quais recursos estão ligados');
    expect(
      [...host.querySelectorAll('button')].some((button) =>
        button.textContent?.includes('Tentar novamente'),
      ),
    ).toBe(true);
  });

  it('offers an explicit safe reset when saved feature choices are unreadable', async () => {
    applyOptionalFeatureSnapshot({ ...snapshot([...OPTIONAL_FEATURE_KEYS]), settings_error: true });
    const reset = vi
      .spyOn(nexus, 'resetFeatures')
      .mockResolvedValue(snapshot([...OPTIONAL_FEATURE_KEYS]));
    await show();
    expect(switches()).toHaveLength(0);
    expect(byRole('alert')?.textContent).toContain('As escolhas salvas não podem ser lidas');
    const trigger = [...host.querySelectorAll('button')].find((button) =>
      button.textContent?.includes('Redefinir escolhas para desligado'),
    );
    await act(async () => trigger?.click());
    const dialog = document.querySelector('[role="alertdialog"]');
    const confirm = [...dialog!.querySelectorAll('button')].find((button) =>
      button.textContent?.includes('Redefinir escolhas para desligado'),
    );
    await act(async () => confirm?.click());
    expect(reset).toHaveBeenCalledOnce();
    expect(getOptionalFeatures().SETTINGS_ERROR).toBe(false);
    expect(switches()).toHaveLength(OPTIONAL_FEATURE_KEYS.length - 1);
  });
});
