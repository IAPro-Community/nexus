import { useTranslation } from 'react-i18next';
import type { ManagerTrendSeries } from './managerReportModel';
import { windowDurationMinutes, windowKindLabelKey } from './usageModel';
import styles from './ManagerTrendChart.module.scss';

const CHART_WIDTH = 320;
const CHART_HEIGHT = 80;
const PAD_X = 10;
const PAD_Y = 10;

function xFor(index: number, total: number): number {
  if (total <= 1) return CHART_WIDTH / 2;
  return PAD_X + ((CHART_WIDTH - PAD_X * 2) * index) / (total - 1);
}

function yFor(value: number): number {
  const clamped = Math.min(100, Math.max(0, value));
  return CHART_HEIGHT - PAD_Y - ((CHART_HEIGHT - PAD_Y * 2) * clamped) / 100;
}

/**
 * Trend of retained complete cycles. Missing cycles stay explicit gaps: the
 * line breaks instead of interpolating a value that was never observed.
 */
export function ManagerTrendChart({
  series,
  group = series.group,
}: {
  series: ManagerTrendSeries;
  /** Family of limits to show; empty when it tells nothing apart. */
  group?: string;
}) {
  const { t, i18n } = useTranslation();
  const { cycles } = series;
  const kindKey = windowKindLabelKey(series.kind);
  const minutes = windowDurationMinutes(series.kind);
  const kind = kindKey
    ? t(kindKey)
    : minutes !== null
      ? t('usage.window.minutes', { count: minutes })
      : series.kind;
  const identity = [series.account, series.provider, group, kind].filter(Boolean).join(' · ');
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
  if (cycles.length === 0) {
    return <p className={styles.empty}>{t('manager.overviewTrendEmpty')}</p>;
  }
  const segments: string[] = [];
  let current: string[] = [];
  cycles.forEach((cycle, index) => {
    if (cycle.covered && cycle.peak !== null) {
      current.push(`${xFor(index, cycles.length)},${yFor(cycle.peak)}`);
    } else if (current.length) {
      segments.push(current.join(' '));
      current = [];
    }
  });
  if (current.length) segments.push(current.join(' '));
  return (
    <figure className={styles.root}>
      <figcaption>
        <strong>{identity}</strong>
      </figcaption>
      <svg
        className={styles.chart}
        viewBox={`0 0 ${CHART_WIDTH} ${CHART_HEIGHT}`}
        role="img"
        aria-label={`${t('manager.overviewTrendTitle')}: ${identity}`}
      >
        {segments.map((points) => (
          <polyline
            key={points}
            className={styles.line}
            points={points}
            fill="none"
            strokeWidth="1.5"
          />
        ))}
        {cycles.map((cycle, index) =>
          cycle.covered && cycle.peak !== null ? (
            <circle
              key={`${cycle.reset_at}-${index}`}
              className={styles.point}
              cx={xFor(index, cycles.length)}
              cy={yFor(cycle.peak)}
              r="2.5"
            />
          ) : (
            <line
              key={`${cycle.reset_at}-${index}`}
              className={styles.gap}
              x1={xFor(index, cycles.length)}
              x2={xFor(index, cycles.length)}
              y1={CHART_HEIGHT - PAD_Y - 4}
              y2={CHART_HEIGHT - PAD_Y}
            />
          ),
        )}
      </svg>
      <ol className={styles.points}>
        {cycles.map((cycle, index) => (
          <li key={`${cycle.reset_at}-${index}`} data-covered={cycle.covered ? 'true' : 'false'}>
            {cycle.covered && cycle.peak !== null
              ? t('manager.overviewTrendPoint', {
                  date: date(cycle.reset_at),
                  percent: percent(cycle.peak),
                })
              : `${date(cycle.reset_at)}: ${t('manager.overviewTrendGap')}`}
          </li>
        ))}
      </ol>
    </figure>
  );
}
