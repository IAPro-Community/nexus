// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import i18n from '../../i18n';
import { nexus } from '../../nexus/api';
import { applyOptionalFeatureSnapshot } from '../../app/composerFlowFlag';
import type { AttentionGroup, CapacityStatus } from '../../types';
import { defaultHudPreferences, HUD_PREFERENCES_KEY, type HudResponse } from './hudModel';
import { HudAttentionSection } from './HudAttentionSection';
import { NexusHud } from './NexusHud';
import type { MascotAttention, MascotAttentionGroup } from './mascotModel';

const baseHudResponse = (overrides?: Partial<HudResponse>): HudResponse => ({
  enabled: true,
  rollout: 'experimental',
  state: {
    generated_at: '2026-12-26T20:00:00Z',
    project_id: 'proj-1',
    providers: [
      {
        provider: 'codex',
        profile: 'work',
        display_name: 'Codex',
        health: 'OK',
        availability: 'AVAILABLE',
        capacity_state: 'OK',
        freshness: 'LIVE',
        rate_limited: false,
        limiting_window: {
          kind: 'session',
          label: 'Session',
          remaining_percent: 65,
          reset_description: 'em 2h',
          status: 'OK',
        },
        windows: [],
      },
    ],
    agents: [],
    missions: [],
    alerts: [],
    runtime_attention: [],
    primary: { kind: 'CAPACITY' },
    system: {
      capacity: 'OK',
      resources: 'OK',
      agents: 'OK',
      missions: 'OK',
      cost: 'OK',
      cache_ttl_millis: 15_000,
    },
  },
  ...overrides,
});

const attentionWithQuestion = (): AttentionGroup => ({
  total_needs: 1,
  needs_you: [
    {
      level: 'REQUIRE_USER',
      mission_id: 'm-1',
      project_id: 'proj-1',
      project_name: 'Loja',
      state: 'AWAITING_USER',
      stage: 'review',
      reason_code: 'APPROVAL',
      summary: 'Aprovar alteração',
      question: 'Confirme antes de continuar',
      impact: 'medium',
      updated_at: '2026-12-26T20:00:00Z',
    } as unknown as AttentionGroup['needs_you'][number],
  ],
  completed: [],
  failed: [],
  all_items: [],
});

const capacityWithPace = () => ({
  resources: [
    {
      provider: 'codex',
      profile: 'work',
      pace: {
        status: 'RISING',
        exhausts_at: '2026-12-26T23:30:00Z',
      },
    },
  ],
});

let host: HTMLDivElement;
let root: Root;

const render = (node: React.ReactElement) =>
  act(async () => {
    root.render(node);
  });

const flushMicrotasks = () =>
  act(async () => {
    for (let i = 0; i < 6; i += 1) {
      await Promise.resolve();
    }
    await new Promise((resolve) => setTimeout(resolve, 0));
  });

beforeEach(async () => {
  vi.stubGlobal('IS_REACT_ACT_ENVIRONMENT', true);
  applyOptionalFeatureSnapshot({
    global: true,
    features: { COMPOSER: true, FLOW: true, MISSIONS: true },
  });
  localStorage.clear();
  localStorage.setItem(
    HUD_PREFERENCES_KEY,
    JSON.stringify({ ...defaultHudPreferences, enabled: true, showCapacity: true }),
  );
  await i18n.changeLanguage('pt-BR');
  host = document.body.appendChild(document.createElement('div'));
  root = createRoot(host);
});

afterEach(async () => {
  await act(async () => {
    root.unmount();
  });
  host.remove();
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe('HUD resilience (no silent disappearance)', () => {
  it('keeps read-only attention polling available while Composer and Flow UI stay disabled', async () => {
    applyOptionalFeatureSnapshot({
      global: true,
      features: { COMPOSER: false, FLOW: false, MISSIONS: false },
    });
    const response = baseHudResponse();
    response.state!.missions = [
      {
        run_id: 'mission-off-1',
        project_id: 'proj-1',
        state: 'EXECUTING',
        current_stage: 'Testing',
        current_task_title: 'Flow-only task details',
        completed_packages: 1,
        total_packages: 2,
        needs_user: false,
        updated_at: '2026-12-26T20:00:00Z',
      },
    ];
    const getHud = vi.spyOn(nexus, 'getHUDState').mockResolvedValue(response as never);
    const getAttention = vi.spyOn(nexus, 'getAttention').mockResolvedValue({
      needs_you: [],
      completed: [],
      failed: [],
      all_items: [],
      total_needs: 0,
    });
    const getCapacity = vi
      .spyOn(nexus, 'getCapacityStatus')
      .mockResolvedValue(capacityWithPace() as never);

    await render(<NexusHud projectId="proj-1" />);
    await flushMicrotasks();

    expect(getHud).toHaveBeenCalledWith('proj-1');
    expect(getAttention).toHaveBeenCalled();
    expect(getCapacity).toHaveBeenCalled();
    expect(host.textContent).not.toContain('Flow-only task details');
  });

  it('keeps attention items visible with a stale badge when getAttention fails after a valid read', async () => {
    const getHud = vi.spyOn(nexus, 'getHUDState').mockResolvedValue(baseHudResponse() as never);
    const getAttention = vi.spyOn(nexus, 'getAttention').mockResolvedValue(attentionWithQuestion());
    vi.spyOn(nexus, 'getCapacityStatus').mockResolvedValue({ resources: [] } as never);

    await render(<NexusHud projectId="proj-1" />);
    await flushMicrotasks();

    // Expand popover to inspect attention list.
    const capsule = host.querySelector<HTMLButtonElement>('button[aria-expanded]');
    expect(capsule).not.toBeNull();
    await act(async () => {
      capsule!.click();
    });
    expect(host.querySelector('[data-mascot-attention-list]')).not.toBeNull();

    const callsBefore = getAttention.mock.calls.length;
    getAttention.mockRejectedValue(new Error('attention down'));

    // Trigger refresh where getAttention fails.
    await act(async () => {
      window.dispatchEvent(new Event('focus'));
    });
    await flushMicrotasks();

    expect(getHud.mock.calls.length).toBeGreaterThan(callsBefore);
    expect(getAttention.mock.calls.length).toBeGreaterThan(callsBefore);
    const list = host.querySelector('[data-mascot-attention-list]');
    expect(list).not.toBeNull();
    expect(list?.querySelector('[data-hud-stale="attention"]')).not.toBeNull();
  });

  it('keeps pace warning visible with a stale badge when getCapacityStatus fails after a valid read', async () => {
    vi.spyOn(nexus, 'getHUDState').mockResolvedValue(baseHudResponse() as never);
    vi.spyOn(nexus, 'getAttention').mockResolvedValue({
      needs_you: [],
      completed: [],
      failed: [],
      all_items: [],
      total_needs: 0,
    });
    const getCapacity = vi
      .spyOn(nexus, 'getCapacityStatus')
      .mockResolvedValue(capacityWithPace() as never);

    await render(<NexusHud projectId="proj-1" />);
    await flushMicrotasks();

    const capsule = host.querySelector<HTMLButtonElement>('button[aria-expanded]');
    expect(capsule).not.toBeNull();
    await act(async () => {
      capsule!.click();
    });
    expect(host.textContent).toContain('Tendência de esgotamento estimada');

    const callsBefore = getCapacity.mock.calls.length;
    getCapacity.mockRejectedValue(new Error('capacity down'));

    await act(async () => {
      window.dispatchEvent(new Event('focus'));
    });
    await flushMicrotasks();

    expect(getCapacity.mock.calls.length).toBeGreaterThan(callsBefore);
    expect(host.textContent).toContain('Tendência de esgotamento estimada');
    expect(host.querySelector('[data-hud-stale="pace"]')).not.toBeNull();
  });

  it('ignores an older capacity failure after a newer capacity read succeeds', async () => {
    vi.spyOn(nexus, 'getHUDState').mockResolvedValue(baseHudResponse() as never);
    vi.spyOn(nexus, 'getAttention').mockResolvedValue({
      needs_you: [],
      completed: [],
      failed: [],
      all_items: [],
      total_needs: 0,
    });
    let rejectFirst: (reason?: unknown) => void = () => undefined;
    const firstCapacity = new Promise<CapacityStatus>((_resolve, reject) => {
      rejectFirst = reject;
    });
    const getCapacity = vi
      .spyOn(nexus, 'getCapacityStatus')
      .mockImplementationOnce(() => firstCapacity)
      .mockResolvedValueOnce(capacityWithPace() as never);

    await render(<NexusHud projectId="proj-1" />);
    await flushMicrotasks();
    expect(getCapacity).toHaveBeenCalledTimes(2);

    const capsule = host.querySelector<HTMLButtonElement>('button[aria-expanded]');
    expect(capsule).not.toBeNull();
    await act(async () => {
      capsule!.click();
    });
    expect(host.textContent).toContain('Tendência de esgotamento estimada');

    await act(async () => {
      rejectFirst(new Error('older capacity request failed'));
      await Promise.resolve();
    });
    await flushMicrotasks();

    expect(host.textContent).toContain('Tendência de esgotamento estimada');
    expect(host.querySelector('[data-hud-stale="pace"]')).toBeNull();
  });

  it('shows the explicit reason instead of disappearing when web HUD is enabled but disabled on server or offline', async () => {
    vi.spyOn(nexus, 'getHUDState').mockResolvedValue({
      enabled: false,
      rollout: 'experimental',
    } as never);
    vi.spyOn(nexus, 'getAttention').mockResolvedValue({
      needs_you: [],
      completed: [],
      failed: [],
      all_items: [],
      total_needs: 0,
    });
    vi.spyOn(nexus, 'getCapacityStatus').mockResolvedValue({ resources: [] } as never);

    await render(<NexusHud projectId="proj-1" />);
    await flushMicrotasks();

    const hud = host.querySelector('aside[aria-label="Nexus HUD"]');
    expect(hud).not.toBeNull();
    expect(hud?.getAttribute('data-web-status')).toBe('disabled');
    expect(hud?.textContent).toContain(i18n.t('common.hudDisabled'));

    // When the user disables HUD in preferences, it stays hidden.
    await act(async () => {
      localStorage.setItem(
        HUD_PREFERENCES_KEY,
        JSON.stringify({ ...defaultHudPreferences, enabled: false }),
      );
      window.dispatchEvent(new CustomEvent('nexus:hud-preferences'));
    });
    expect(host.querySelector('aside[aria-label="Nexus HUD"]')).toBeNull();
  });

  it('renders localized text (not a bare number) for overflowed attention groups', async () => {
    const groups: MascotAttentionGroup[] = Array.from({ length: 11 }, (_, idx) => {
      const count = idx >= 8 ? 2 : 1;
      const groupedItems: MascotAttention[] = Array.from({ length: count }, (_, itemIndex) => ({
        id: `m-${idx}-${itemIndex}`,
        target: 'agents',
        severity: 'warning',
        titleKey: 'hud.mascot.agentTitle',
        detailKey: 'hud.mascot.agentDetail',
        needsUser: true,
        recordId: `rt-${idx}-${itemIndex}`,
      }));
      return {
        key: `k-${idx}`,
        target: 'agents',
        severity: 'warning',
        titleKey: 'hud.mascot.agentTitle',
        detailKey: 'hud.mascot.agentDetail',
        count,
        items: groupedItems,
      };
    });
    const items = groups.flatMap((group) => group.items);

    await render(
      <HudAttentionSection
        groups={groups}
        items={items}
        alertActionPending={false}
        onOpen={vi.fn()}
        onSnooze={vi.fn()}
        onSnoozeAll={vi.fn()}
      />,
    );

    const overflow = host.querySelector('[data-hud-attention-overflow]');
    expect(overflow).not.toBeNull();
    expect(overflow?.textContent?.trim()).not.toBe('3');
    expect(overflow?.textContent).toContain('6');
    expect(overflow?.textContent).toMatch(/outros|more|más/i);
  });
});
