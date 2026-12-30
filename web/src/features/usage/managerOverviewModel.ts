import type { ManagerWindowMetric } from '../../types';
import type { ManagerProviderResource } from '../../typeDefs/usage';
import {
  managerMetric,
  type ManagerAccountRow,
  type ManagerObservedWindow,
} from './managerAccountsModel';
import type { ManagerReportAccount } from './managerReportModel';

export interface ManagerOverviewForecastItem {
  account: ManagerProviderResource;
  window: ManagerObservedWindow;
  metric: ManagerWindowMetric;
  projected: number;
}

export interface ManagerOverviewRenewal {
  account: ManagerReportAccount;
  date: string;
  state: 'past' | 'upcoming';
}

/** Projections with evidence for the exact account, window and cycle shown. */
export function managerForecasts(
  rows: ManagerAccountRow[],
  metrics: ManagerWindowMetric[],
  now: number,
): ManagerOverviewForecastItem[] {
  return rows
    .flatMap(({ account, assignment, windows }) =>
      windows.flatMap((window) => {
        const metric = managerMetric(
          metrics,
          account,
          window.group,
          window.kind,
          window.reset,
          now,
          assignment?.assigned_at,
        );
        const projected = metric?.forecast?.projected_used_at_reset;
        return metric && projected != null && Number.isFinite(projected)
          ? [{ account, window, metric, projected }]
          : [];
      }),
    )
    .sort((a, b) => b.projected - a.projected);
}
