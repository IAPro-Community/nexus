import { describe, expect, it } from 'vitest';
import {
  managerReportCSV,
  reportCSVCell,
  requiresCapacityReview,
  parseMonthlyCost,
  monthlyCostTotals,
  managerSubscriptionCSV,
} from './managerReportModel';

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

it('keeps declared subscription amounts separate by currency and unknown distinct from zero', () => {
  expect(parseMonthlyCost('110,25')).toBe(11025);
  expect(parseMonthlyCost('0')).toBe(0);
  expect(parseMonthlyCost('')).toBeNull();
  expect(parseMonthlyCost('12.345')).toBeUndefined();
  const base = {
    provider: 'codex',
    name: 'A',
    person: 'Dev',
    team: '',
    plan: 'Pro',
    ownership: 'company',
    assigned_at: '',
    target_percent: null,
    windows: [],
  };
  const rows = [
    { ...base, subscription: { monthly_cost_minor: 1000, currency: 'USD', renewal_date: '' } },
    {
      ...base,
      subscription: { monthly_cost_minor: 5000, currency: 'BRL', renewal_date: '2027-01-17' },
    },
    { ...base, subscription: { monthly_cost_minor: 0, currency: 'BRL', renewal_date: '' } },
    { ...base },
  ];
  expect(monthlyCostTotals(rows)).toEqual({
    totals: [
      ['BRL', 5000],
      ['USD', 1000],
    ],
    unknown: 1,
  });
  const csv = managerSubscriptionCSV(rows, ['person']);
  expect(csv.split('\r\n')).toHaveLength(5);
  expect(csv).toContain('"50.00","BRL","2027-01-17"');
});
