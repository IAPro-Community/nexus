// @vitest-environment jsdom
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';
import i18n from '../../i18n';
import type { ManagerProviderResource } from '../../typeDefs/usage';

const mocks = vi.hoisted(() => ({
  assignments: vi.fn(async () => []),
  metrics: vi.fn(async () => []),
  report: vi.fn(),
  save: vi.fn(),
  manualSubscriptions: vi.fn(async () => []),
  assignmentHistory: vi.fn(async () => []),
  manualHistory: vi.fn(async () => []),
}));

vi.mock('../../nexus/api', () => ({
  nexus: {
    listManagerAssignments: mocks.assignments,
    listManagerMetrics: mocks.metrics,
    getManagerReport: mocks.report,
    saveManagerAssignment: mocks.save,
    listManualSubscriptions: mocks.manualSubscriptions,
    listManagerHistory: mocks.assignmentHistory,
    listManualSubscriptionHistory: mocks.manualHistory,
  },
}));

import { ManagerAccountsPanel } from './ManagerAccountsPanel';

const verifiedAccount: ManagerProviderResource = {
  id: 'codex/work',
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
  quota_view: { status: 'LIVE', fetched_at: '2026-12-20T18:00:00Z', model_groups: [] },
};

describe('Manager report coverage reveal', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    Object.assign(globalThis, { IS_REACT_ACT_ENVIRONMENT: true });
    mocks.assignments.mockResolvedValue([]);
    mocks.metrics.mockResolvedValue([]);
    mocks.manualSubscriptions.mockResolvedValue([]);
    mocks.assignmentHistory.mockResolvedValue([]);
    mocks.manualHistory.mockResolvedValue([]);
    mocks.report.mockResolvedValue({
      days: 30,
      generated_at: '2026-12-20T18:00:00Z',
      accounts: [
        {
          provider: 'codex',
          name: 'work',
          person: 'Developer',
          team: 'Platform',
          plan: 'Pro',
          ownership: 'company',
          target_percent: null,
          assigned_at: '2026-12-01T00:00:00Z',
          windows: [
            {
              group: 'Codex',
              kind: '5h',
              mean_peak: 28,
              max_peak: 29,
              cycles: 5,
              exhausted: 0,
              samples: 5,
              first: '2026-12-16T12:00:00Z',
              last: '2026-12-20T17:00:00Z',
              coverage: {
                covered_cycles: 5,
                mean_peak: 28,
                idle_signal: true,
                cycles: [
                  {
                    reset_at: '2026-12-20T18:00:00Z',
                    quarters: [0, 15, 24, 28],
                    peak: 28,
                    covered: true,
                  },
                ],
              },
            },
          ],
        },
      ],
      manual_accounts: [],
    });
  });

  afterEach(() => {
    document.body.replaceChildren();
  });

  it('opens Reports before the coverage heatmap reveal target is observed', async () => {
    const container = document.createElement('div');
    document.body.append(container);
    const root = createRoot(container);
    const onHandled = vi.fn();
    await act(async () => {
      root.render(
        <ManagerAccountsPanel
          accounts={[]}
          now={Date.parse('2026-12-20T18:00:00Z')}
          pendingFeatureRevealId="usage-manager-report-coverage"
          onFeatureRevealHandled={onHandled}
        />,
      );
      await Promise.resolve();
      await Promise.resolve();
      await Promise.resolve();
    });

    expect(onHandled).toHaveBeenCalledOnce();
    expect(mocks.report).toHaveBeenCalledWith(30);
    expect(container.querySelector('[data-tour="usage-manager-heatmap"]')).not.toBeNull();
    expect(
      container.querySelector('[data-feature-tour-scope="usage-manager-report"]'),
    ).not.toBeNull();

    await act(async () => root.unmount());
    container.remove();
  });

  it.each([
    ['manager-manual-subscriptions', 'Manual subscriptions'],
    ['manager-allocation-history', 'History'],
  ])('opens the requested Manager subpanel for reveal %s', async (id, expectedHeading) => {
    await i18n.changeLanguage('en');
    const container = document.createElement('div');
    document.body.append(container);
    const root = createRoot(container);
    const onHandled = vi.fn();
    await act(async () => {
      root.render(
        <ManagerAccountsPanel
          accounts={[]}
          now={Date.parse('2026-12-20T18:00:00Z')}
          pendingFeatureRevealId={id}
          onFeatureRevealHandled={onHandled}
        />,
      );
      await Promise.resolve();
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(onHandled).toHaveBeenCalledOnce();
    expect(container.querySelector('h2')?.textContent).toBe(expectedHeading);
    await act(async () => root.unmount());
    container.remove();
    await i18n.changeLanguage('pt-BR');
  });

  it('localizes Manager request failures and hides backend error details in all locales', async () => {
    const samples: Array<[string, string]> = [
      ['pt-BR', 'Sua sessão não pode gerenciar alocações de contas.'],
      ['en', 'Your session cannot manage account allocations.'],
      ['es', 'Tu sesión no puede administrar las asignaciones de cuentas.'],
    ];
    for (const [language, expected] of samples) {
      await i18n.changeLanguage(language);
      mocks.assignments.mockRejectedValue({
        status: 403,
        message: 'backend provider secret in English',
      });
      const container = document.createElement('div');
      document.body.append(container);
      const root = createRoot(container);
      await act(async () => {
        root.render(<ManagerAccountsPanel accounts={[]} now={Date.now()} />);
        await Promise.resolve();
        await Promise.resolve();
        await Promise.resolve();
      });
      expect(container.querySelector('[role="alert"]')?.textContent).toBe(expected);
      expect(container.textContent).not.toContain('backend provider secret');
      await act(async () => root.unmount());
      container.remove();
      mocks.assignments.mockResolvedValue([]);
    }
    await i18n.changeLanguage('pt-BR');
  });

  it('uses the accessible Radix drawer, closes on Escape and restores focus to Edit', async () => {
    const container = document.createElement('div');
    document.body.append(container);
    const root = createRoot(container);
    await act(async () => {
      root.render(
        <ManagerAccountsPanel
          accounts={[verifiedAccount]}
          now={Date.parse('2026-12-20T18:00:00Z')}
        />,
      );
      await Promise.resolve();
      await Promise.resolve();
    });

    const editButton = [...container.querySelectorAll('button')].find((button) =>
      button.textContent?.includes('Editar alocação'),
    );
    expect(editButton).toBeDefined();
    editButton?.focus();
    expect(document.activeElement).toBe(editButton);
    await act(async () => editButton?.click());

    const dialog = document.body.querySelector<HTMLElement>('[role="dialog"]');
    expect(dialog).not.toBeNull();
    expect(dialog?.getAttribute('role')).toBe('dialog');
    expect(dialog?.getAttribute('aria-modal')).toBe('true');
    const titleId = dialog?.getAttribute('aria-labelledby');
    expect(titleId).toBeTruthy();
    expect(document.getElementById(titleId!)?.textContent).toBe('Codex work');
    const descriptionId = dialog?.getAttribute('aria-describedby');
    expect(descriptionId).toBeTruthy();
    expect(document.getElementById(descriptionId!)?.textContent).toContain('codex');
    expect(dialog?.contains(document.activeElement)).toBe(true);
    expect(
      [...(dialog?.querySelectorAll('label') ?? [])].every((label) =>
        label.querySelector('input, select, textarea'),
      ),
    ).toBe(true);

    await act(async () => {
      dialog?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }));
      await Promise.resolve();
      await Promise.resolve();
    });
    expect(document.body.querySelector('[role="dialog"]')).toBeNull();
    // Radix restores focus from a timer after the drawer unmounts.
    await vi.waitFor(() => expect(document.activeElement).toBe(editButton));

    await act(async () => root.unmount());
    container.remove();
  });

  const renderPanel = async (props: Partial<React.ComponentProps<typeof ManagerAccountsPanel>>) => {
    const container = document.createElement('div');
    document.body.append(container);
    const root = createRoot(container);
    await act(async () => {
      root.render(
        <ManagerAccountsPanel
          accounts={[verifiedAccount]}
          now={Date.parse('2026-12-20T18:00:00Z')}
          {...props}
        />,
      );
      await Promise.resolve();
      await Promise.resolve();
    });
    return { container, unmount: () => act(async () => root.unmount()) };
  };

  it('offers the announced Manager page entry only where the host provides it', async () => {
    const selector = 'a[data-tour="manager-executive-overview"]';
    const workspace = await renderPanel({ executivePortalHref: '/manager' });
    expect(workspace.container.querySelector(selector)?.getAttribute('href')).toBe('/manager');
    await workspace.unmount();
    const standalone = await renderPanel({});
    expect(standalone.container.querySelector(selector)).toBeNull();
    await standalone.unmount();
  });

  it('explains a link to an account that is no longer listed and keeps the table', async () => {
    const onFilterChange = vi.fn();
    const { container, unmount } = await renderPanel({
      initialFocusedAccountId: 'codex:old',
      onFilterChange,
    });
    expect(container.querySelector('tbody')?.textContent).toContain('Codex work');
    const notice = [...container.querySelectorAll('[role="status"]')].find((item) =>
      item.textContent?.includes('A conta do link não está mais na lista.'),
    );
    expect(notice).toBeDefined();
    await act(async () => notice?.querySelector('button')?.click());
    expect(onFilterChange).toHaveBeenCalledWith('all');
    expect(container.textContent).not.toContain('A conta do link não está mais na lista.');
    await unmount();
  });

  it('resolves a link to a merged alias to the row that represents it', async () => {
    const alias: ManagerProviderResource = {
      ...verifiedAccount,
      id: 'codex/alias',
      profile: 'alias',
      authenticated: false,
      account_scope: { ...verifiedAccount.account_scope, profile_id: 'alias' },
    };
    const other: ManagerProviderResource = {
      ...verifiedAccount,
      id: 'codex/other',
      profile: 'other',
      display_name: 'Other account',
      account_scope: { ...verifiedAccount.account_scope, account_id: 'acct-other' },
    };
    const { container, unmount } = await renderPanel({
      accounts: [verifiedAccount, alias, other],
      initialFocusedAccountId: 'codex/alias',
    });
    const table = container.querySelector('tbody')?.textContent;
    expect(table).toContain('Codex work');
    expect(table).not.toContain('Other account');
    await unmount();
  });
});
