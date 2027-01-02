// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { NexusRequestError } from '../../api';
import '../../i18n';
import type { ProviderAccount } from '../../types';

const mocks = vi.hoisted(() => ({
  setPolicy: vi.fn(),
  toastSuccess: vi.fn(),
  toastWarning: vi.fn(),
  toastError: vi.fn(),
}));

vi.mock('../../nexus/api', () => ({
  nexus: { setProfileMonitoringPolicy: mocks.setPolicy },
}));

vi.mock('sonner', () => ({
  toast: {
    success: mocks.toastSuccess,
    warning: mocks.toastWarning,
    error: mocks.toastError,
  },
}));

import { AccountLimitRow } from './AccountLimitRow';
import { buildAccountRows } from './accountRowModel';

const account = (overrides: Partial<ProviderAccount> = {}): ProviderAccount =>
  ({
    id: 'codex/work',
    provider: 'codex',
    profile: 'work',
    display_name: 'Codex work',
    authenticated: true,
    is_default: false,
    available: false,
    quota_remaining: 0,
    quota_total: 0,
    rate_limited: false,
    health: 'healthy',
    last_checked: '2026-12-20T18:00:00Z',
    monitoring_only: false,
    monitoring_revision: 4,
    quota_view: { status: 'LIVE', fetched_at: '2026-12-20T18:00:00Z', model_groups: [] },
    ...overrides,
  }) as ProviderAccount;

const mount = async (
  currentAccount: ProviderAccount,
  canControl: boolean,
  onRefreshNeeded: () => Promise<void>,
) => {
  const container = document.createElement('div');
  document.body.append(container);
  const root = createRoot(container);
  await act(async () => {
    root.render(
      <AccountLimitRow
        row={buildAccountRows([currentAccount], undefined, Date.now())[0]}
        now={Date.now()}
        canControl={canControl}
        onRefreshNeeded={onRefreshNeeded}
        onRequestLogin={() => undefined}
        onAddProfile={() => undefined}
      />,
    );
  });
  return {
    container,
    unmount: async () => {
      await act(async () => root.unmount());
      container.remove();
    },
  };
};

const click = async (element: Element) => {
  await act(async () => {
    element.dispatchEvent(new MouseEvent('pointerdown', { bubbles: true, button: 0 }));
    element.dispatchEvent(new MouseEvent('pointerup', { bubbles: true, button: 0 }));
    element.dispatchEvent(new MouseEvent('click', { bubbles: true, button: 0 }));
  });
};

const findText = (selector: string, text: string) =>
  [...document.body.querySelectorAll(selector)].find((element) =>
    element.textContent?.includes(text),
  );

const settlePolicyAction = async () =>
  act(async () => {
    await Promise.resolve();
    await Promise.resolve();
  });

describe('AccountLimitRow monitoring policy', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    mocks.setPolicy.mockResolvedValue(undefined);
  });

  afterEach(() => {
    document.body.replaceChildren();
  });

  it('shows a reserved profile and removes its terminal launch action', async () => {
    const view = await mount(account({ monitoring_only: true }), true, async () => undefined);
    expect(view.container.innerHTML).toContain('data-tone="warning"');
    expect(view.container.innerHTML).toContain('Somente monitoramento');
    expect(view.container.innerHTML).not.toContain('Abrir terminal');
    await view.unmount();
  });

  it('keeps the policy control discoverable only for controller sessions', async () => {
    const controller = await mount(account(), true, async () => undefined);
    expect(
      controller.container.querySelector('[data-tour="usage-monitoring-policy"]'),
    ).not.toBeNull();
    await controller.unmount();

    const viewer = await mount(account(), false, async () => undefined);
    expect(viewer.container.querySelector('[data-tour="usage-monitoring-policy"]')).toBeNull();
    await viewer.unmount();
  });

  it('reserves quota using the account revision and reports the saved policy', async () => {
    const refresh = vi.fn(async () => undefined);
    const view = await mount(account({ monitoring_revision: 12 }), true, refresh);
    await click(view.container.querySelector('[data-tour="usage-monitoring-policy"]')!);
    const reserve = findText('[role="menuitem"]', 'Reservar para monitoramento');
    expect(reserve).toBeDefined();
    await click(reserve!);
    await settlePolicyAction();

    expect(mocks.setPolicy).toHaveBeenCalledWith('codex', 'work', true, 12);
    expect(refresh).toHaveBeenCalledOnce();
    expect(mocks.toastSuccess).toHaveBeenCalledWith('Perfil reservado para monitoramento.');
    expect(mocks.toastError).not.toHaveBeenCalled();
    await view.unmount();
  });

  it('requires confirmation before reactivation and sends the latest displayed revision', async () => {
    const view = await mount(
      account({ monitoring_only: true, monitoring_revision: 9 }),
      true,
      async () => undefined,
    );
    await click(view.container.querySelector('[data-tour="usage-monitoring-policy"]')!);
    await click(findText('[role="menuitem"]', 'Permitir execução')!);

    expect(document.body.textContent).toContain('Nenhuma sessão ativa será interrompida.');
    expect(mocks.setPolicy).not.toHaveBeenCalled();
    const confirm = findText('[role="alertdialog"] button', 'Permitir execução');
    expect(confirm).toBeDefined();
    await click(confirm!);
    await settlePolicyAction();

    expect(mocks.setPolicy).toHaveBeenCalledWith('codex', 'work', false, 9);
    expect(mocks.toastSuccess).toHaveBeenCalledWith('Execução permitida neste perfil.');
    await view.unmount();
  });

  it('maps revision conflicts to localized text and never exposes the raw backend message', async () => {
    mocks.setPolicy.mockRejectedValueOnce(
      new NexusRequestError(409, {}, 'raw backend session detail'),
    );
    const refresh = vi.fn(async () => undefined);
    const view = await mount(account(), true, refresh);
    await click(view.container.querySelector('[data-tour="usage-monitoring-policy"]')!);
    await click(findText('[role="menuitem"]', 'Reservar para monitoramento')!);
    await settlePolicyAction();

    const error = mocks.toastError.mock.calls[0]?.[0] as string;
    expect(error).toContain('O perfil foi alterado ou está ocupado');
    expect(error).not.toContain('raw backend session detail');
    expect(refresh).toHaveBeenCalledOnce();
    expect(mocks.toastSuccess).not.toHaveBeenCalled();
    await view.unmount();
  });

  it('reports a successful policy update even when refreshing the inventory fails', async () => {
    const view = await mount(account(), true, async () => Promise.reject(new Error('offline')));
    await click(view.container.querySelector('[data-tour="usage-monitoring-policy"]')!);
    await click(findText('[role="menuitem"]', 'Reservar para monitoramento')!);
    await settlePolicyAction();

    expect(mocks.toastSuccess).toHaveBeenCalledWith('Perfil reservado para monitoramento.');
    expect(mocks.toastWarning).toHaveBeenCalledWith(
      'A política foi salva, mas não foi possível atualizar a lista. Atualize para ver o estado atual.',
    );
    expect(mocks.toastError).not.toHaveBeenCalled();
    await view.unmount();
  });
});
