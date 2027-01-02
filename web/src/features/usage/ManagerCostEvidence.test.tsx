import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';
import '../../i18n';
import { ManagerCostEvidence } from './ManagerCostEvidence';
import type { ManagerCostEvidence as CostEvidence } from './managerReportModel';

const evidence: CostEvidence = {
  currency: 'USD',
  observation_count: 3,
  provider_reported_microusd: 1_250_000,
  api_equivalent_microusd: 500_000,
  inferred_microusd: 0,
  unclassified_microusd: 0,
  reported_observations: 1,
  equivalent_observations: 1,
  inferred_observations: 0,
  unknown_observations: 1,
  sources: ['price_book', 'provider_usage_api'],
};

describe('ManagerCostEvidence', () => {
  it('shows the three evidence classes separately and names their sources', () => {
    // Intl inserts narrow no-break spaces; normalize for stable assertions.
    const html = renderToStaticMarkup(
      React.createElement(ManagerCostEvidence, { evidence }),
    ).replace(/\s/g, ' ');
    // Provider-reported and API-equivalent are displayed as distinct values,
    // never summed into one "total cost".
    expect(html).toContain('US$ 1,25');
    expect(html).toContain('US$ 0,50');
    expect(html).toContain('price_book, provider_usage_api');
    // Unknown observations stay a count, not a zeroed amount.
    expect(html).toContain('1');
    expect(html).not.toContain('US$ 1,75');
  });

  it('renders when the API sends null sources instead of an array', () => {
    // Go marshals a nil slice as null; a .length on that value would crash the
    // report surface with a blank page.
    const nullSources = { ...evidence, sources: null } as unknown as CostEvidence;
    const html = renderToStaticMarkup(
      React.createElement(ManagerCostEvidence, { evidence: nullSources }),
    );
    expect(html).toContain('Evidência de custo da janela');
    expect(html).toContain('Sem amostras');
  });

  it('does not display an unobserved category as a measured zero', () => {
    const noObservations = { ...evidence, observation_count: 0 };
    const html = renderToStaticMarkup(
      React.createElement(ManagerCostEvidence, { evidence: noObservations }),
    ).replace(/\s/g, ' ');
    expect(html).toContain('Sem dados de custo medido pelo provedor');
    expect(html).not.toContain('US$ 0,00');
  });
});
