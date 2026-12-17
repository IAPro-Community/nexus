import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it, vi } from 'vitest';
import '../../i18n';

vi.mock('../../nexus/api', () => ({
  nexus: {
    listManagerAssignments: async () => [],
    listManagerMetrics: async () => [],
    saveManagerAssignment: async () => ({}),
  },
}));

import { ManagerAccountsPanel } from './ManagerAccountsPanel';
import type { ProviderAccount } from '../../types';

const account = (overrides: Partial<ProviderAccount>): ProviderAccount =>
  ({
    id: 'a1',
    provider: 'codex',
    profile: 'pessoal',
    display_name: 'codex (pessoal)',
    authenticated: true,
    quota_view: { fetched_at: '2026-12-17T14:00:00Z', plan: 'Plus' },
    ...overrides,
  }) as ProviderAccount;

const render = (accounts: ProviderAccount[]) =>
  renderToStaticMarkup(
    React.createElement(ManagerAccountsPanel, {
      accounts,
      now: Date.parse('2026-12-17T14:10:00Z'),
      onRegister: () => undefined,
    }),
  );

describe('ManagerAccountsPanel empty state', () => {
  // The panel used to render the table header and then place the message below
  // the table, which read as a blank screen. The message now lives in the body.
  it('renders the empty-state copy inside the table body', () => {
    const html = render([]);
    expect(html).toContain('Nenhuma conta encontrada.');
    const bodyAfterMessage = html.indexOf('Nenhuma conta encontrada.');
    const tableClose = html.indexOf('</table>');
    expect(bodyAfterMessage).toBeGreaterThan(-1);
    expect(bodyAfterMessage).toBeLessThan(tableClose);
  });

  it('does not duplicate the empty message below the table', () => {
    const html = render([]);
    const occurrences = html.split('Nenhuma conta encontrada.').length - 1;
    expect(occurrences).toBe(1);
  });

  it('still renders the summary counters with no accounts', () => {
    const html = render([]);
    expect(html).toContain('Contas cadastradas');
    expect(html).toContain('Sem alocação');
  });

  it('renders a row when accounts exist', () => {
    const html = render([account({})]);
    expect(html).toContain('codex (pessoal)');
    expect(html).not.toContain('Nenhuma conta encontrada.');
  });
});
