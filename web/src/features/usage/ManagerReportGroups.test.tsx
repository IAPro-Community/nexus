import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';
import '../../i18n';
import { ManagerReportGroups } from './ManagerReportGroups';

describe('ManagerReportGroups', () => {
  it('separates declared currencies and labels provider-level evidence', () => {
    const html = renderToStaticMarkup(
      React.createElement(ManagerReportGroups, {
        groups: [
          {
            dimension: 'team',
            value: 'Platform',
            accounts: 2,
            monthly_costs: [
              { currency: 'USD', monthly_cost_minor: 1200 },
              { currency: 'BRL', monthly_cost_minor: 5000 },
            ],
            unknown_costs: 1,
            measured_cost_status: 'not_reported',
            windows: [
              {
                provider: 'codex',
                group: 'primary',
                kind: '5h',
                mean_peak: 29,
                max_peak: 29,
                cycles: 5,
                exhausted: 0,
                samples: 20,
                first: '',
                last: '',
                coverage: {
                  cycles: [],
                  covered_cycles: 5,
                  mean_peak: 29,
                  idle_signal: true,
                },
              },
            ],
          },
        ],
      }),
    );
    expect(html).toContain('Platform');
    expect(html).toContain('US$\u00a012,00');
    expect(html).toContain('R$\u00a050,00');
    // Annual projection is exactly 12 monthly amounts per currency, never a
    // cross-currency sum or a doubled monthly total.
    expect(html).toContain('US$\u00a0144,00');
    expect(html).toContain('R$\u00a0600,00');
    expect(html).not.toContain('US$\u00a024,00');
    expect(html).not.toContain('R$\u00a0100,00');
    expect(html).toContain('Sem dados de custo medido pelo provedor');
    expect(html).toContain('codex · Limite 5 horas');
    expect(html).toContain('Pelo menos uma conta teve uso abaixo de 30% em 5 ciclos completos');
    expect(html).toContain('Sinal baseado em amostras observadas');
  });

  it('shows measured zero as a real provider observation in group totals', () => {
    const html = renderToStaticMarkup(
      React.createElement(ManagerReportGroups, {
        groups: [
          {
            dimension: 'team',
            value: 'Platform',
            accounts: 1,
            monthly_costs: [],
            unknown_costs: 0,
            measured_cost_status: 'reported',
            cost_evidence: {
              currency: 'USD',
              observation_count: 1,
              provider_reported_microusd: 0,
              api_equivalent_microusd: 0,
              inferred_microusd: 0,
              unclassified_microusd: 0,
              reported_observations: 1,
              equivalent_observations: 0,
              inferred_observations: 0,
              unknown_observations: 0,
              sources: ['provider'],
            },
            windows: [],
          },
        ],
      }),
    );
    expect(html).toContain('Custo medido no período');
    expect(html).toMatch(/US\$\s0,00/);
    expect(html).toContain('1 observação informada');
  });
});
