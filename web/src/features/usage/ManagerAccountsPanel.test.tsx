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

  it('keeps reports, history and manual subscription tour targets on their real actions', () => {
    const html = render([]);
    expect(html).toContain('data-tour="usage-manager-reports"');
    expect(html).toContain('data-tour="usage-manager-history"');
    expect(html).toContain('data-tour="usage-manager-manual"');
  });
});

describe('Manager quota inventory', () => {
  it('shows remaining percentages and translated durations for the observed windows', () => {
    const html = render([
      account({
        quota_view: {
          status: 'LIVE',
          fetched_at: '2026-12-17T14:09:59Z',
          model_groups: [
            {
              name: 'Codex',
              windows: [
                { kind: 'window_90m', label: 'window_90m', remaining: 75 },
                { kind: '5h', label: 'Limite 5 Horas', remaining: 0 },
              ],
            },
          ],
        },
      }),
    ]);
    expect(html).toContain('Limite de 90 minutos');
    expect(html).not.toContain('window_90m');
    expect(html).toContain('>75%</span>');
    expect(html).toContain('>0%</span>');
    expect(html).toContain('width:75%');
    expect(html).toContain('width:0%');
  });

  it('shows explicit unlimited capacity without a fabricated percentage or unknown state', () => {
    const html = render([
      account({
        quota_view: {
          status: 'LIVE',
          fetched_at: '2026-12-17T14:09:59Z',
          model_groups: [{ name: 'Codex', windows: [{ kind: 'unlimited', remaining: 100 }] }],
        },
      }),
    ]);
    expect(html).toContain('Sem limite');
    expect(html).not.toContain('100%</span>');
    expect(html).not.toContain('width:100%');
    expect(html).not.toContain('Indisponível ou desatualizada');
    expect(html).toContain('<strong>0</strong><small>Sem cota atual</small>');
    expect(html).toContain('<strong>0</strong><small>Em risco / meta atingida</small>');
  });

  it('retains an explicit rate limit on an unlimited plan without inventing a percentage', () => {
    const html = render([
      account({
        rate_limited: true,
        quota_view: {
          status: 'RATE_LIMITED',
          fetched_at: '2026-12-17T14:09:59Z',
          model_groups: [
            {
              name: 'Codex',
              windows: [{ kind: 'unlimited', remaining: 0, status: 'RATE_LIMITED' }],
            },
          ],
        },
      }),
    ]);
    expect(html).toContain('Sem limite');
    expect(html).toContain('Limitado, sem percentual');
    expect(html).toContain('<strong>1</strong><small>Em risco / meta atingida</small>');
    expect(html).not.toContain('width:0%');
  });

  it('shows a rate limit without a measured window as limited and unknown', () => {
    const html = render([
      account({
        quota_view: {
          status: 'RATE_LIMITED',
          fetched_at: '2026-12-17T14:09:59Z',
          model_groups: [
            { name: 'Codex', windows: [{ kind: 'unknown', remaining: 0, status: 'RATE_LIMITED' }] },
          ],
        },
      }),
    ]);
    expect(html).toContain('Limitado, sem percentual');
    expect(html).toContain('<strong>1</strong><small>Sem cota atual</small>');
    expect(html).toContain('<strong>1</strong><small>Em risco / meta atingida</small>');
    expect(html).not.toContain('width:0%');
  });

  it('shows an explicit limit even when the provider reports no windows', () => {
    const html = render([
      account({
        quota_view: {
          status: 'RATE_LIMITED',
          fetched_at: '2026-12-17T14:09:59Z',
          model_groups: [],
        },
      }),
    ]);
    expect(html).toContain('Limitado, sem percentual');
    expect(html).toContain('<strong>1</strong><small>Sem cota atual</small>');
    expect(html).toContain('<strong>1</strong><small>Em risco / meta atingida</small>');
    expect(html).not.toContain('width:0%');
  });
});
