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
    root.unmount();
  });
});
