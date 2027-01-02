import { useTranslation } from 'react-i18next';
import type { ManagerCycleHeatmap as ManagerCycle } from './managerReportModel';
import styles from './ManagerCycleHeatmap.module.scss';

export function ManagerCycleHeatmap({ cycles }: { cycles: ManagerCycle[] }) {
  const { t, i18n } = useTranslation();
  const date = (value: string) => {
    const parsed = Date.parse(value);
    return Number.isFinite(parsed)
      ? new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' }).format(
          parsed,
        )
      : '—';
  };
  const percent = (value: number) =>
    new Intl.NumberFormat(i18n.language, { style: 'percent', maximumFractionDigits: 1 }).format(
      value / 100,
    );
  const level = (value: number | null) =>
    value === null ? 'missing' : value < 30 ? 'low' : value < 70 ? 'medium' : 'high';

  if (cycles.length === 0) {
    return <p>{t('usage.managerReportIdleInsufficient')}</p>;
  }

  return (
    <div className={styles.root}>
      <table className={styles.table}>
        <caption>{t('usage.managerReportHeatmap')}</caption>
        <thead>
          <tr>
            <th scope="col">{t('usage.managerReportReset')}</th>
            {[1, 2, 3, 4].map((number) => (
              <th scope="col" key={number}>
                {t('usage.managerReportSegment', { number })}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {cycles.map((cycle) => (
            <tr key={cycle.reset_at}>
              <th scope="row">{date(cycle.reset_at)}</th>
              {cycle.quarters.map((sample, index) => (
                <td
                  className={styles.cell}
                  data-level={level(sample)}
                  aria-label={
                    sample === null
                      ? t('usage.managerReportSegmentMissing', { number: index + 1 })
                      : t('usage.managerReportSegmentValue', {
                          number: index + 1,
                          value: percent(sample),
                        })
                  }
                  key={index + 1}
                >
                  {sample === null ? '—' : percent(sample)}
                </td>
              ))}
            </tr>
          ))}
        </tbody>
      </table>
      <p className={styles.legend}>{t('usage.managerReportHeatmapLegend')}</p>
    </div>
  );
}
