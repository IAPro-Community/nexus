import { useMemo, useState, type PointerEvent } from 'react';
import { useTranslation } from 'react-i18next';
import type { ManagerUsageSeries } from '../../typeDefs/usage';
import { buildTimeline } from './managerUsageModel';
import styles from './UsageTimelineChart.module.scss';

const WIDTH = 640;
const HEIGHT = 160;
const PAD = 6;
/** Beyond this the ideal pace and the resets would hide the readings. */
const MAX_ANNOTATED_CYCLES = 14;

interface Props {
  series: ManagerUsageSeries;
  title: string;
  since: number;
  until: number;
  days: number;
}

/** Observed use of one window, with its even pace, resets and gaps. */
export function UsageTimelineChart({ series, title, since, until, days }: Props) {
  const { t, i18n } = useTranslation();
  const [selected, setSelected] = useState<number | null>(null);
  const [tableOpen, setTableOpen] = useState(false);
  const { points, segments, cycles } = useMemo(() => buildTimeline(series, days), [series, days]);
  const x = (time: number) => PAD + ((WIDTH - PAD * 2) * (time - since)) / (until - since);
  const y = (used: number) => HEIGHT - PAD - ((HEIGHT - PAD * 2) * used) / 100;
  const percent = (value: number) =>
    new Intl.NumberFormat(i18n.language, { style: 'percent', maximumFractionDigits: 0 }).format(
      value / 100,
    );
  const date = (time: number) =>
    new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' }).format(time);
  const day = (time: number) =>
    new Intl.DateTimeFormat(i18n.language, { day: 'numeric', month: 'short' }).format(time);

  if (points.length === 0) return null;
  const last = points[points.length - 1];
  const active = selected === null ? undefined : points[Math.min(selected, points.length - 1)];
  const annotated = cycles.length <= MAX_ANNOTATED_CYCLES;
  const readout = active ?? last;

  const onPointerMove = (event: PointerEvent<HTMLDivElement>) => {
    const box = event.currentTarget.getBoundingClientRect();
    if (box.width === 0) return;
    const scaled = ((event.clientX - box.left) / box.width) * WIDTH;
    const time = since + ((scaled - PAD) / (WIDTH - PAD * 2)) * (until - since);
    let nearest = 0;
    points.forEach((point, index) => {
      if (Math.abs(point.time - time) < Math.abs(points[nearest].time - time)) nearest = index;
    });
    setSelected(nearest);
  };

  return (
    <figure className={styles.root}>
      <figcaption className={styles.caption}>
        <strong>{title}</strong>
        <output className={styles.readout}>
          <b>{t('manager.usage.used', { percent: percent(readout.used) })}</b> {date(readout.time)}
        </output>
      </figcaption>
      <div className={styles.frame}>
        <div className={styles.scale} aria-hidden="true">
          <span>{percent(100)}</span>
          <span>{percent(50)}</span>
          <span>{percent(0)}</span>
        </div>
        <div
          className={styles.plot}
          onPointerMove={onPointerMove}
          onPointerDown={onPointerMove}
          onPointerLeave={() => setSelected(null)}
        >
          <svg viewBox={`0 0 ${WIDTH} ${HEIGHT}`} aria-hidden="true">
            {[0, 50, 100].map((value) => (
              <line
                key={value}
                className={styles.grid}
                x1={PAD}
                x2={WIDTH - PAD}
                y1={y(value)}
                y2={y(value)}
              />
            ))}
            {annotated
              ? cycles.map(({ start, reset }) => (
                  <g key={reset}>
                    {start === null ? null : (
                      <line
                        className={styles.pace}
                        x1={x(start)}
                        x2={x(reset)}
                        y1={y(0)}
                        y2={y(100)}
                      />
                    )}
                    {reset > since && reset < until ? (
                      <line
                        className={styles.reset}
                        x1={x(reset)}
                        x2={x(reset)}
                        y1={PAD}
                        y2={HEIGHT - PAD}
                      />
                    ) : null}
                  </g>
                ))
              : null}
            {segments.map((segment) =>
              segment.length === 1 ? (
                <circle
                  key={segment[0].time}
                  className={styles.point}
                  cx={x(segment[0].time)}
                  cy={y(segment[0].used)}
                  r={3}
                />
              ) : (
                <polyline
                  key={segment[0].time}
                  className={styles.line}
                  points={segment.map((point) => `${x(point.time)},${y(point.used)}`).join(' ')}
                />
              ),
            )}
            {active ? (
              <line
                className={styles.crosshair}
                x1={x(active.time)}
                x2={x(active.time)}
                y1={PAD}
                y2={HEIGHT - PAD}
              />
            ) : null}
            <circle className={styles.marker} cx={x(readout.time)} cy={y(readout.used)} r={4.5} />
          </svg>
          <input
            className={styles.scrubber}
            type="range"
            min={0}
            max={points.length - 1}
            value={selected ?? points.length - 1}
            onChange={(event) => setSelected(Number(event.target.value))}
            onBlur={() => setSelected(null)}
            aria-label={t('manager.usage.scrub', { series: title })}
            aria-valuetext={`${date(readout.time)}: ${percent(readout.used)}`}
          />
        </div>
        <div className={styles.dates} aria-hidden="true">
          <span>{day(since)}</span>
          <span>{day(until)}</span>
        </div>
      </div>
      <details onToggle={(event) => setTableOpen(event.currentTarget.open)}>
        <summary>{t('manager.usage.showTable')}</summary>
        {tableOpen ? (
          <div className={styles.tableScroll} role="group" aria-label={title} tabIndex={0}>
            <table>
              <caption className="nx-sr-only">{title}</caption>
              <thead>
                <tr>
                  <th scope="col">{t('manager.usage.when')}</th>
                  <th scope="col">{t('manager.usage.usedColumn')}</th>
                  <th scope="col">{t('manager.usage.resetColumn')}</th>
                </tr>
              </thead>
              <tbody>
                {[...points].reverse().map((point) => (
                  <tr key={point.time}>
                    <th scope="row">{date(point.time)}</th>
                    <td>{percent(point.used)}</td>
                    <td>{date(point.reset)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : null}
      </details>
    </figure>
  );
}
