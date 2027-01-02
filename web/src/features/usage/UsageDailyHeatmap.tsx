import type { CSSProperties } from 'react';
import { useTranslation } from 'react-i18next';
import type { ManagerUsageSeries } from '../../typeDefs/usage';
import { dailyPeaks, peakOf, seriesKey } from './managerUsageModel';
import styles from './UsageDailyHeatmap.module.scss';

interface Props {
  series: ManagerUsageSeries[];
  days: string[];
  label: (series: ManagerUsageSeries) => string;
}

/** Highest use per account and day, so accounts can be compared at a glance. */
export function UsageDailyHeatmap({ series, days, label }: Props) {
  const { t, i18n } = useTranslation();
  const percent = (value: number) =>
    new Intl.NumberFormat(i18n.language, { style: 'percent', maximumFractionDigits: 0 }).format(
      value / 100,
    );
  const day = (value: string) =>
    new Intl.DateTimeFormat(i18n.language, { day: 'numeric', month: 'short' }).format(
      new Date(`${value}T00:00:00`),
    );
  const rows = [...series].sort((a, b) => peakOf(b) - peakOf(a));
  return (
    <div
      className={styles.scroll}
      role="group"
      aria-label={t('manager.usage.heatmapTitle')}
      tabIndex={0}
    >
      <table className={styles.table}>
        <caption className="nx-sr-only">{t('manager.usage.heatmapTitle')}</caption>
        <thead>
          <tr>
            <th scope="col">{t('manager.usage.account')}</th>
            <th scope="col">{t('manager.usage.peak')}</th>
            {days.map((value, index) => (
              <th scope="col" key={value} title={day(value)}>
                <span
                  className={index % Math.ceil(days.length / 6) === 0 ? styles.day : 'nx-sr-only'}
                >
                  {day(value)}
                </span>
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {rows.map((item) => {
            const peaks = dailyPeaks(item);
            return (
              <tr key={seriesKey(item)}>
                <th scope="row">{label(item)}</th>
                <td className={styles.peak}>{percent(peakOf(item))}</td>
                {days.map((value) => {
                  const used = peaks.get(value);
                  const text = used === undefined ? t('manager.usage.notObserved') : percent(used);
                  return (
                    <td
                      key={value}
                      className={styles.cell}
                      data-observed={used === undefined ? 'false' : 'true'}
                      title={`${day(value)}: ${text}`}
                      style={{ '--cell-level': `${8 + (used ?? 0) * 0.92}%` } as CSSProperties}
                    >
                      <span className="nx-sr-only">{text}</span>
                    </td>
                  );
                })}
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}
