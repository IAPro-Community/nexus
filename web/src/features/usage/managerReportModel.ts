export interface ManagerReportWindow {
  group: string;
  kind: string;
  mean_peak: number;
  max_peak: number;
  cycles: number;
  exhausted: number;
  samples: number;
  first: string;
  last: string;
}

export interface ManagerReportAccount {
  provider: string;
  name: string;
  person: string;
  team: string;
  plan: string;
  ownership: string;
  target_percent: number | null;
  assigned_at: string;
  windows: ManagerReportWindow[];
}

export interface ManagerReport {
  days: 7 | 30 | 90;
  generated_at: string;
  accounts: ManagerReportAccount[];
}

export const requiresCapacityReview = (w: ManagerReportWindow) =>
  w.cycles >= 5 && w.exhausted >= 2 && w.exhausted / w.cycles >= 0.2;

// Spreadsheet-safe encoding, including leading whitespace before formulas.
export function reportCSVCell(value: string | number | null | undefined): string {
  const raw = String(value ?? '');
  const safe = /^[\s\uFEFF]*[=+\-@]/.test(raw) || /^[\t\r\n]/.test(raw) ? "'" + raw : raw;
  return '"' + safe.replaceAll('"', '""') + '"';
}

export function managerReportCSV(rows: ManagerReportAccount[], headers: string[]): string {
  const output: (string | number | null)[][] = [headers];
  for (const a of rows) {
    const common = [a.person, a.team, a.provider, a.name, a.plan, a.ownership, a.target_percent];
    if (!a.windows.length) {
      output.push([...common, '', '', '', '', '', '', '', '', '']);
    }
    for (const w of a.windows) {
      output.push([
        ...common,
        w.group,
        w.kind,
        w.mean_peak,
        w.max_peak,
        w.cycles,
        w.exhausted,
        w.samples,
        w.first,
        w.last,
      ]);
    }
  }
  return '\uFEFF' + output.map((row) => row.map(reportCSVCell).join(',')).join('\r\n');
}
