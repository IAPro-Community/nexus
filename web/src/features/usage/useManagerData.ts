import { useCallback, useEffect, useState } from 'react';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { ManagerAssignment, ManagerWindowMetric } from '../../types';
import type { ManagerReport } from './managerReportModel';
import { managerReadOnce } from './managerReadRequests';

type LoadState = 'loading' | 'ready' | 'error';

export interface ManagerData {
  assignments: ManagerAssignment[];
  metrics: ManagerWindowMetric[];
  report?: ManagerReport;
  assignmentsState: LoadState;
  metricsState: LoadState;
  reportState: LoadState;
  reload: () => Promise<void>;
}

/** Everything the Manager areas share. A failed read keeps the last good one. */
export function useManagerData(active: boolean, view: string): ManagerData {
  const [assignments, setAssignments] = useState<ManagerAssignment[]>([]);
  const [metrics, setMetrics] = useState<ManagerWindowMetric[]>([]);
  const [report, setReport] = useState<ManagerReport>();
  const [assignmentsState, setAssignmentsState] = useState<LoadState>('loading');
  const [metricsState, setMetricsState] = useState<LoadState>('loading');
  const [reportState, setReportState] = useState<LoadState>('loading');

  const reload = useCallback(async () => {
    const [nextReport, nextAssignments, nextMetrics] = await Promise.allSettled([
      managerReadOnce('manager.report:30', () => nexus.getManagerReport(30)),
      managerReadOnce('manager.assignments', () => nexus.listManagerAssignments()),
      managerReadOnce('manager.metrics', () => nexus.listManagerMetrics()),
    ]);
    if (nextReport.status === 'fulfilled') setReport(nextReport.value);
    setReportState(nextReport.status === 'fulfilled' ? 'ready' : 'error');
    if (nextAssignments.status === 'fulfilled') setAssignments(asArray(nextAssignments.value));
    setAssignmentsState(nextAssignments.status === 'fulfilled' ? 'ready' : 'error');
    if (nextMetrics.status === 'fulfilled') setMetrics(asArray(nextMetrics.value));
    setMetricsState(nextMetrics.status === 'fulfilled' ? 'ready' : 'error');
  }, []);

  useEffect(() => {
    if (!active) return;
    void reload();
    const timer = window.setInterval(() => {
      if (!document.hidden) void reload();
    }, 60_000);
    return () => window.clearInterval(timer);
    // A new view reads again, so an edit made elsewhere shows at once.
  }, [active, reload, view]);

  return { assignments, metrics, report, assignmentsState, metricsState, reportState, reload };
}
