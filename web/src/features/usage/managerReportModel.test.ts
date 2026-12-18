import { describe, expect, it } from 'vitest';
import { managerReportCSV, reportCSVCell, requiresCapacityReview } from './managerReportModel';

describe('manager reports', () => {
  it('neutralizes spreadsheet formulas and escapes quotes', () => {
    expect(reportCSVCell(' =HYPERLINK("x")')).toBe('"\' =HYPERLINK(""x"")"');
    expect(reportCSVCell('a,b')).toBe('"a,b"');
    expect(reportCSVCell(null)).toBe('""');
  });
  it('retains no-history accounts without inventing zero usage', () => {
    const csv = managerReportCSV(
      [
        {
          provider: 'codex',
          name: 'A',
          person: 'Dev',
          team: '',
          plan: 'Pro',
          ownership: 'company',
          assigned_at: '',
          target_percent: null,
          windows: [],
        },
      ],
      ['person'],
    );
    expect(csv).toContain('"Dev","","codex","A","Pro","company","","","","","","","","","",""');
  });
  it('requires multiple observed exhausted cycles and sample history', () => {
    const w = {
      group: '',
      kind: '5h',
      mean_peak: 90,
      max_peak: 100,
      cycles: 5,
      exhausted: 2,
      samples: 10,
      first: '',
      last: '',
    };
    expect(requiresCapacityReview(w)).toBe(true);
    expect(requiresCapacityReview({ ...w, cycles: 2 })).toBe(false);
  });
});
