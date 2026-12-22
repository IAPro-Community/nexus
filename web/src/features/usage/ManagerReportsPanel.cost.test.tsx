// @vitest-environment jsdom
// Prove the report panel carries API cost evidence into the summary block and
// keeps provider-reported, API-equivalent and inferred amounts apart.
import React, { act } from 'react';
import { createRoot } from 'react-dom/client';
import { afterEach, describe, expect, it, vi } from 'vitest';
import '../../i18n';

const mocks = vi.hoisted(() => ({
  report: vi.fn(),
  manual: vi.fn(),
}));

vi.mock('../../nexus/api', () => ({
  nexus: {
    getManagerReport: mocks.report,
    listManagerAssignments: mocks.manual,
  },
}));

import { ManagerReportsPanel } from './ManagerReportsPanel';

afterEach(() => {
  document.body.innerHTML = '';
});

describe('manager report cost evidence', () => {
  it('renders the three cost classes without summing them', async () => {
    mocks.report.mockResolvedValue({
      days: 30,
      generated_at: '2026-12-21T00:00:00Z',
      accounts: [
        {
          provider: 'codex',
          name: 'A',
          connected: false,
          person: 'Dev',
          team: 'Plataforma',
          plan: 'Plus',
          ownership: 'company',
          target_percent: null,
          assigned_at: '2026-12-01T00:00:00Z',
          windows: [],
          cost_evidence: {
            currency: 'USD',
            observation_count: 2,
            provider_reported_microusd: 1250000,
            api_equivalent_microusd: 500000,
            inferred_microusd: 0,
            unclassified_microusd: 0,
            reported_observations: 1,
            equivalent_observations: 1,
            inferred_observations: 0,
            unknown_observations: 0,
            sources: ['price_book'],
          },
        },
      ],
      manual_accounts: [],
      pre_attribution_cost: {
        currency: 'USD',
        observation_count: 1,
        provider_reported_microusd: 900000,
        api_equivalent_microusd: 0,
        inferred_microusd: 0,
        unclassified_microusd: 0,
        reported_observations: 1,
        equivalent_observations: 0,
        inferred_observations: 0,
        unknown_observations: 0,
        sources: ['provider_usage_api'],
      },
      unattributed_cost: undefined,
    });

    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    await act(async () => {
      root.render(React.createElement(ManagerReportsPanel, { onBack: () => {} }));
    });
    await act(async () => {
      await Promise.resolve();
    });

    // The panel must carry API cost evidence into the summary block and keep
    // the classes apart: 1,25 reported + 0,50 estimated never reads as 1,75.
    const block = container.querySelector('[data-tour="usage-manager-cost"]');
    expect(block).not.toBeNull();
    const text = (block?.textContent ?? '').replace(/\s/g, ' ');
    expect(text).toContain('US$ 1,25');
    expect(text).toContain('US$ 0,50');
    expect(text).not.toContain('US$ 1,75');
    expect(container.textContent).toContain('Desconectada');
    expect(container.textContent).toContain('Relatório gerado em');
    expect(container.textContent).toContain('Nenhuma amostra atual de cota disponível.');
    expect(container.textContent).toContain('Custos anteriores à atribuição atual');
    expect(container.textContent).toContain('Mensalidades e custos por titularidade');
    expect(container.textContent).toContain('Empresa');
    expect(container.textContent).toContain('Pessoal');
    expect(container.textContent).toContain('Não definida');
    root.unmount();
  });

  it('keeps the last report visible with a stale notice when refresh fails', async () => {
    mocks.report
      .mockResolvedValueOnce({
        days: 30,
        generated_at: '2026-12-21T00:00:00Z',
        accounts: [
          {
            provider: 'codex',
            name: 'Retained account',
            person: '',
            team: '',
            plan: '',
            ownership: 'unknown',
            target_percent: null,
            assigned_at: '',
            windows: [],
            measured_cost_status: 'not_reported',
          },
        ],
        manual_accounts: [],
      })
      .mockRejectedValueOnce(new Error('offline'));
    mocks.manual.mockResolvedValue([]);
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    await act(async () => {
      root.render(React.createElement(ManagerReportsPanel, { onBack: () => {} }));
      await Promise.resolve();
    });
    await act(async () => {
      await Promise.resolve();
    });

    const refresh = Array.from(container.querySelectorAll('button')).find((button) =>
      /atualizar|refresh/i.test(button.textContent || ''),
    );
    expect(refresh).toBeTruthy();
    await act(async () => {
      refresh!.dispatchEvent(new MouseEvent('click', { bubbles: true }));
      await Promise.resolve();
    });
    await act(async () => {
      await Promise.resolve();
    });

    expect(container.textContent).toContain('Retained account');
    expect(container.textContent).toContain(
      'Falha ao atualizar; o último relatório disponível continua exibido.',
    );
    root.unmount();
  });

  it('keeps table, filtered totals and CSV consistent for the active filter', async () => {
    mocks.report.mockResolvedValue({
      days: 30,
      generated_at: '2026-12-21T00:00:00Z',
      accounts: [
        {
          provider: 'codex',
          name: 'USD account',
          person: 'Ana',
          team: 'Plataforma',
          plan: 'Plus',
          ownership: 'company',
          target_percent: null,
          assigned_at: '2026-12-01T00:00:00Z',
          subscription: { monthly_cost_minor: 1200, currency: 'USD', renewal_date: '' },
          windows: [],
          measured_cost_status: 'not_reported',
        },
        {
          provider: 'claude',
          name: 'BRL account',
          person: 'Bia',
          team: 'Outra',
          plan: 'Pro',
          ownership: 'personal',
          target_percent: null,
          assigned_at: '2026-12-01T00:00:00Z',
          subscription: { monthly_cost_minor: 5000, currency: 'BRL', renewal_date: '' },
          windows: [],
          measured_cost_status: 'not_reported',
        },
      ],
      manual_accounts: [],
      pre_attribution_cost: {
        currency: 'USD',
        observation_count: 1,
        provider_reported_microusd: 900000,
        api_equivalent_microusd: 0,
        inferred_microusd: 0,
        unclassified_microusd: 0,
        reported_observations: 1,
        equivalent_observations: 0,
        inferred_observations: 0,
        unknown_observations: 0,
        sources: ['provider_usage_api'],
      },
    });
    const created: Blob[] = [];
    const OriginalURL = window.URL;
    vi.stubGlobal('URL', {
      ...OriginalURL,
      createObjectURL: vi.fn((blob: Blob) => {
        created.push(blob);
        return 'blob:report-csv';
      }),
      revokeObjectURL: vi.fn(),
    });
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => undefined);
    const container = document.createElement('div');
    document.body.appendChild(container);
    const root = createRoot(container);
    await act(async () => {
      root.render(React.createElement(ManagerReportsPanel, { onBack: () => {} }));
      await Promise.resolve();
    });
    await act(async () => {
      await Promise.resolve();
    });

    const reportText = (container.textContent ?? '').replace(/\s/g, ' ');
    expect(reportText).toContain('US$ 12,00');
    expect(reportText).toContain('US$ 144,00');
    expect(reportText).toContain('R$ 50,00');
    expect(reportText).toContain('R$ 600,00');
    expect(reportText).not.toContain('US$ 24,00');
    expect(reportText).not.toContain('R$ 100,00');
    const exportCSV = async () => {
      const button = Array.from(container.querySelectorAll('button')).find((item) =>
        /Exportar CSV/i.test(item.textContent || ''),
      );
      await act(async () => button!.click());
      return created[created.length - 1].text();
    };
    // Without a filter the file covers everyone, so the global row belongs in it.
    expect(await exportCSV()).toContain('Custos anteriores à atribuição atual');
    const search = container.querySelector('input[aria-label="Buscar conta, pessoa ou equipe"]');
    expect(search).not.toBeNull();
    await act(async () => {
      const setter = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')?.set;
      setter?.call(search, 'Ana');
      search!.dispatchEvent(new Event('input', { bubbles: true }));
      await Promise.resolve();
    });
    expect(container.textContent).toContain('USD account');
    expect(container.textContent).not.toContain('BRL account');
    expect(container.textContent).toContain('Os totais refletem o filtro atual: Ana.');
    const csv = await exportCSV();
    const lines = csv.replace(/^\uFEFF/, '').split('\r\n');
    expect(lines).toHaveLength(2);
    expect(lines[1]).toContain('"Ana"');
    expect(lines[1]).toContain('"USD account"');
    expect(lines[1]).toContain('"30"');
    expect(lines[1]).toContain('"Ana"');
    expect(lines[1]).not.toContain('Bia');
    expect(lines[1]).not.toContain('BRL account');
    vi.restoreAllMocks();
    vi.unstubAllGlobals();
    root.unmount();
  });
});
