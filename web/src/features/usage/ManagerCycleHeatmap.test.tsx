import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { describe, expect, it } from 'vitest';
import '../../i18n';
import { ManagerCycleHeatmap } from './ManagerCycleHeatmap';

describe('ManagerCycleHeatmap', () => {
  it('keeps measured zero distinct from a missing quarter in a semantic table', () => {
    const html = renderToStaticMarkup(
      React.createElement(ManagerCycleHeatmap, {
        cycles: [
          {
            reset_at: '2026-12-19T12:00:00Z',
            quarters: [0, null, 29, 75],
            peak: 75,
            covered: false,
          },
        ],
      }),
    );
    expect(html).toContain('<table');
    expect(html).toContain('Mapa de calor do uso por ciclo');
    expect(html).toContain('0%');
    expect(html).toContain('—');
    expect(html).toContain('Trecho 2: sem amostra');
    expect(html).toContain('sem amostra, não uso zero');
  });
});
