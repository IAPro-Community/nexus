// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import type { ManagerAssignment } from '../../types';
import type { ManagerProviderResource } from '../../typeDefs/usage';

const mocks = vi.hoisted(() => ({
  assignments: vi.fn(),
  metrics: vi.fn(),
  save: vi.fn(),
}));

vi.mock('../../nexus/api', () => ({
  nexus: {
    listManagerAssignments: mocks.assignments,
    listManagerMetrics: mocks.metrics,
    saveManagerAssignment: mocks.save,
  },
}));

import { ManagerAccountsPanel } from './ManagerAccountsPanel';

const now = Date.parse('2026-12-20T18:00:00Z');

const account: ManagerProviderResource = {
  id: 'codex:work',
  provider: 'codex',
  profile: 'work',
  display_name: 'Codex work',
  authenticated: true,
  rate_limited: false,
  identity_verified: true,
  account_scope: {
    provider_id: 'codex',
    profile_id: 'work',
    account_id: 'acct-work',
    identity_version: '1',
  },
  quota_view: {
    status: 'LIVE',
    fetched_at: '2026-12-20T18:00:00Z',
    model_groups: [
      {
        key: 'primary',
        name: 'Primary',
        windows: [{ kind: '5h', remaining: 40, reset_time: '2026-12-20T20:00:00Z' }],
      },
    ],
  },
};

const base: ManagerAssignment = {
  scope_key: 'codex/acct-work/1',
  ownership: 'company',
  assigned_to: 'Dev',
  team: 'Team',
  plan_label: 'Pro',
  revision: 1,
  updated_at: '2026-12-20T17:00:00Z',
  assigned_at: '2026-12-01T00:00:00Z',
  target_percent: null,
  subscription: { monthly_cost_minor: 1200, currency: 'USD', renewal_date: '2027-01-10' },
};

function drawer() {
  return document.body.querySelector<HTMLElement>('[role="dialog"]');
}

function drawerInput(label: string): HTMLInputElement {
  const match = [...(drawer()?.querySelectorAll('label') ?? [])].find((item) =>
    item.textContent?.includes(label),
  );
  const input = match?.querySelector('input');
  if (!(input instanceof HTMLInputElement)) throw new Error(`missing input ${label}`);
  return input;
}

function type(input: HTMLInputElement, value: string) {
  const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set;
  setter?.call(input, value);
  input.dispatchEvent(new Event('input', { bubbles: true }));
}

async function renderPanel(
  container: HTMLElement,
  accounts: ManagerProviderResource[],
  props: { portal?: boolean; showCosts?: boolean } = {},
) {
  const root = createRoot(container);
  await act(async () => {
    root.render(<ManagerAccountsPanel accounts={accounts} now={now} {...props} />);
    await Promise.resolve();
    await Promise.resolve();
    await Promise.resolve();
  });
  return root;
}

describe('ManagerAccountsPanel two-session synchronization', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
    mocks.assignments.mockResolvedValue([base]);
    mocks.metrics.mockResolvedValue([]);
  });

  afterEach(() => {
    document.body.replaceChildren();
  });

  it('refreshes the first session and keeps its draft while the second session saves', async () => {
    const container = document.createElement('div');
    document.body.append(container);
    const root = await renderPanel(container, [account]);

    const editButton = [...container.querySelectorAll('button')].find((button) =>
      button.textContent?.includes('Editar alocação'),
    );
    expect(editButton).toBeDefined();
    await act(async () => {
      editButton?.click();
      await Promise.resolve();
    });
    expect(drawer()).not.toBeNull();

    await act(async () => {
      type(drawerInput('Responsável'), 'Ana');
      type(drawerInput('Equipe'), 'Platform');
    });
    expect(drawerInput('Responsável').value).toBe('Ana');

    // The second session saved person and team on the server.
    const savedByOther: ManagerAssignment = {
      ...base,
      assigned_to: 'Bia',
      team: 'Core',
      revision: 2,
      updated_at: '2026-12-20T18:05:00Z',
    };
    mocks.assignments.mockResolvedValue([savedByOther]);
    await act(async () => {
      document.dispatchEvent(new Event('visibilitychange'));
      await Promise.resolve();
      await Promise.resolve();
    });

    // The first session adopts the server rows without losing the draft and
    // is told about the concurrent revision.
    expect(container.textContent).toContain('Bia');
    expect(container.textContent).toContain('Core');
    expect(drawerInput('Responsável').value).toBe('Ana');
    expect(drawerInput('Equipe').value).toBe('Platform');
    const notice = drawer()?.querySelector('[role="alert"]');
    expect(notice?.textContent).toContain('Outra sessão atualizou esta alocação');
    expect(notice?.textContent).toContain('Bia');

    // Keeping the draft rebases the revision; the typed fields survive.
    const keepDraft = [...(drawer()?.querySelectorAll('button') ?? [])].find((button) =>
      button.textContent?.includes('Manter meu rascunho'),
    );
    expect(keepDraft).toBeDefined();
    await act(async () => {
      keepDraft?.click();
      await Promise.resolve();
    });
    expect(drawer()?.querySelector('[role="alert"]')).toBeNull();

    mocks.save.mockResolvedValue({
      ...savedByOther,
      assigned_to: 'Ana',
      team: 'Platform',
      revision: 3,
    });
    const saveButton = [...(drawer()?.querySelectorAll('button') ?? [])].find((button) =>
      button.textContent?.includes('Salvar alocação'),
    );
    expect(saveButton).toBeDefined();
    await act(async () => {
      saveButton?.click();
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(mocks.save).toHaveBeenCalledWith(
      'codex',
      'work',
      expect.objectContaining({
        scope_key: base.scope_key,
        assigned_to: 'Ana',
        team: 'Platform',
        revision: 2,
      }),
    );

    await act(async () => root.unmount());
    container.remove();
  });

  it('keeps the first allocation of an account free of a false removal notice', async () => {
    mocks.assignments.mockResolvedValue([]);
    const container = document.createElement('div');
    document.body.append(container);
    const root = await renderPanel(container, [account]);
    const buttonIn = (scope: ParentNode | null, label: string) =>
      [...(scope?.querySelectorAll('button') ?? [])].find((button) =>
        button.textContent?.includes(label),
      );
    await act(async () => {
      buttonIn(container, 'Editar alocação')?.click();
      await Promise.resolve();
    });
    await act(async () => type(drawerInput('Responsável'), 'Ana'));

    // The server still has no allocation because this one was never saved.
    await act(async () => {
      document.dispatchEvent(new Event('visibilitychange'));
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(mocks.assignments).toHaveBeenCalledTimes(2);
    expect(container.textContent).not.toContain('Esta alocação não existe mais');
    expect(drawerInput('Responsável').value).toBe('Ana');

    mocks.save.mockResolvedValue({ ...base, assigned_to: 'Ana' });
    await act(async () => {
      buttonIn(drawer(), 'Salvar alocação')?.click();
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(mocks.save).toHaveBeenCalledWith(
      'codex',
      'work',
      expect.objectContaining({ scope_key: base.scope_key, assigned_to: 'Ana', revision: 0 }),
    );
    expect(container.textContent).toContain('Alocação salva');

    await act(async () => root.unmount());
    container.remove();
  });

  it('bills one declared subscription for two profiles of one verified account', async () => {
    const container = document.createElement('div');
    document.body.append(container);
    const root = await renderPanel(container, [
      account,
      {
        ...account,
        id: 'codex:work-alias',
        profile: 'work-alias',
        display_name: 'Codex work alias',
      },
    ]);
    expect(container.querySelectorAll('tbody tr')).toHaveLength(1);
    expect(container.textContent?.split('Valor mensal da assinatura').length - 1).toBe(1);
    await act(async () => root.unmount());
    container.remove();
  });

  it('indicates a metric failure and its recovery', async () => {
    mocks.metrics.mockRejectedValueOnce(new Error('metrics offline'));
    const container = document.createElement('div');
    document.body.append(container);
    const root = await renderPanel(container, [account]);
    expect(container.textContent).toContain(
      'Não foi possível atualizar as métricas; previsões anteriores podem estar desatualizadas.',
    );

    mocks.metrics.mockResolvedValue([]);
    await act(async () => {
      document.dispatchEvent(new Event('visibilitychange'));
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(container.textContent).not.toContain(
      'Não foi possível atualizar as métricas; previsões anteriores podem estar desatualizadas.',
    );
    expect(container.textContent).toContain(
      'Métricas históricas e previsões voltaram a responder.',
    );
    expect(mocks.metrics).toHaveBeenCalledTimes(2);

    await act(async () => root.unmount());
    container.remove();
  });

  it('syncs without a draft and recovers a failed allocation refresh', async () => {
    mocks.assignments.mockRejectedValueOnce(new Error('server down'));
    const container = document.createElement('div');
    document.body.append(container);
    const root = await renderPanel(container, [account]);
    // The initial load failed: the panel says so and stays usable.
    expect(container.textContent).toContain(
      'Não foi possível acessar o serviço Manager. Verifique a conexão e tente novamente.',
    );

    mocks.assignments.mockResolvedValue([base]);
    await act(async () => {
      document.dispatchEvent(new Event('visibilitychange'));
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(container.textContent).toContain('Dev');
    expect(container.querySelectorAll('tbody tr')).toHaveLength(1);

    await act(async () => root.unmount());
    container.remove();
  });

  const openHidden = async () => {
    const container = document.body.appendChild(document.createElement('div'));
    const root = await renderPanel(container, [account], { portal: true, showCosts: false });
    await act(async () => container.querySelector<HTMLElement>('tbody tr')!.click());
    return root;
  };
  const submit = () =>
    act(async () => {
      drawer()!
        .querySelector('form')!
        .dispatchEvent(new Event('submit', { bubbles: true, cancelable: true }));
    });

  it('hides the declared amounts and saves them untouched', async () => {
    // A currency outside the list would block the visible form.
    const stored = { monthly_cost_minor: 1234, currency: 'JPY', renewal_date: '2027-01-10' };
    mocks.assignments.mockResolvedValue([{ ...base, subscription: stored }]);
    mocks.save.mockImplementation((_provider, _profile, value) => Promise.resolve(value));
    const root = await openHidden();
    expect(document.body.textContent).not.toMatch(/Custo mensal|Mensalidade|JPY|12[,.]34/i);
    expect(drawer()!.querySelector('input[type="date"]')).toBeNull();
    await act(async () => type(drawerInput('Equipe'), 'Suporte'));
    await submit();
    expect(mocks.save.mock.calls[0][2]).toMatchObject({ team: 'Suporte', subscription: stored });
    act(() => root.unmount());
  });

  it('keeps a newer amount when a hidden conflict is resolved with the draft', async () => {
    const newer = { monthly_cost_minor: 9900, currency: 'BRL', renewal_date: '' };
    mocks.save.mockRejectedValueOnce({ status: 409 });
    const root = await openHidden();
    await act(async () => type(drawerInput('Equipe'), 'Suporte'));
    mocks.assignments.mockResolvedValue([{ ...base, revision: 2, subscription: newer }]);
    await submit();
    mocks.save.mockImplementation((_provider, _profile, value) => Promise.resolve(value));
    await act(async () =>
      drawer()!.querySelector<HTMLButtonElement>('[role="alert"] button')!.click(),
    );
    await submit();
    expect(mocks.save.mock.calls[1][2]).toMatchObject({
      team: 'Suporte',
      revision: 2,
      subscription: newer,
    });
    act(() => root.unmount());
  });
});
