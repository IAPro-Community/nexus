import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { ManagerUsageReport, ManagerUsageSeries } from '../../typeDefs/usage';
import { accountKey, seriesKey } from './managerUsageModel';
import { managerReadOnce } from './managerReadRequests';
import { UsageTimelineChart } from './UsageTimelineChart';
import { limitGroup } from './managerPaceModel';
import { useWindowKindLabel } from './useWindowKindLabel';

const DAYS = 30;

/** Recorded history of one account, shown next to its allocation. */
export function AccountUsageHistory({ provider, profile }: { provider: string; profile: string }) {
  const { t } = useTranslation();
  const windowLabel = useWindowKindLabel();
  const [report, setReport] = useState<ManagerUsageReport>();
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    let active = true;
    managerReadOnce(`manager.usage:${DAYS}`, () => nexus.getManagerUsage(DAYS)).then(
      (next) => active && setReport(next),
      () => active && setFailed(true),
    );
    return () => {
      active = false;
    };
  }, []);

  if (failed) return <span role="status">{t('manager.usage.loadError')}</span>;
  if (!report) return <span role="status">{t('common.loading')}</span>;
  const series = asArray<ManagerUsageSeries>(report.series).filter(
    (item) => accountKey(item) === accountKey({ provider, profile }),
  );
  if (series.length === 0) return <span>{t('manager.usage.noSeries')}</span>;
  return (
    <>
      {series.map((item) => (
        <UsageTimelineChart
          key={seriesKey(item)}
          series={item}
          title={[limitGroup(item.group, series), windowLabel(item.kind)]
            .filter(Boolean)
            .join(' · ')}
          since={Date.parse(report.since)}
          until={Date.parse(report.generated_at)}
          days={report.days}
        />
      ))}
    </>
  );
}
