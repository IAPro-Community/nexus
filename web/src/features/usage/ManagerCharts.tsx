import { useState, type CSSProperties, type ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { Segmented } from '../../design-system';
import {
  PACE_AHEAD,
  usageBands,
  usageShare,
  weekCalendar,
  type PaceAccount,
  type PaceWindow,
} from './managerPaceModel';
import { useWindowKindLabel } from './useWindowKindLabel';
import styles from './ManagerCharts.module.scss';

const vars = (values: Record<`--${string}`, string>) => values as CSSProperties;

export function useManagerFormat() {
  const { i18n } = useTranslation();
  const date = (options: Intl.DateTimeFormatOptions) => (value: number) =>
    new Intl.DateTimeFormat(i18n.language, options).format(value);
  const relative = new Intl.RelativeTimeFormat(i18n.language, { numeric: 'auto' });
  const time = date({ hour: '2-digit', minute: '2-digit' });
  const moment = date({ day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' });
  return {
    percent: (value: number) =>
      new Intl.NumberFormat(i18n.language, { style: 'percent', maximumFractionDigits: 0 }).format(
        value / 100,
      ),
    number: (value: number) =>
      new Intl.NumberFormat(i18n.language, { maximumFractionDigits: 1 }).format(value),
    day: date({ weekday: 'short', day: '2-digit', month: '2-digit' }),
    time,
    moment,
    /** "today, 19:00" while the day has a name; the plain date after that. */
    when: (value: number, now: number) => {
      const midnight = (at: number) => new Date(at).setHours(0, 0, 0, 0);
      const days = Math.round((midnight(value) - midnight(now)) / 86_400_000);
      return days === 0 || days === 1
        ? `${relative.format(days, 'day')}, ${time(value)}`
        : moment(value);
    },
    /** "in 3 hours", rounded down so that it never promises extra time. */
    within: (value: number, now: number) => {
      const minutes = Math.max(0, Math.floor((value - now) / 60_000));
      if (minutes < 60) return relative.format(minutes, 'minute');
      if (minutes < 24 * 60) return relative.format(Math.floor(minutes / 60), 'hour');
      return new Intl.RelativeTimeFormat(i18n.language).format(
        Math.floor(minutes / (24 * 60)),
        'day',
      );
    },
  };
}

/** Product name of a provider; an unknown one keeps its own identifier. */
export function useProviderName(): (provider: string) => string {
  const { t } = useTranslation();
  return (provider) => t(`manager.usage.provider.${provider}`, { defaultValue: provider });
}

export function ManagerCard({
  id,
  title,
  hint,
  action,
  wide,
  children,
}: {
  id: string;
  title: string;
  hint?: string;
  action?: ReactNode;
  wide?: boolean;
  children: ReactNode;
}) {
  return (
    <section className={styles.card} data-wide={wide ? 'true' : undefined} aria-labelledby={id}>
      <header>
        <div>
          <h2 id={id}>{title}</h2>
          {hint ? <p>{hint}</p> : null}
        </div>
        {action}
      </header>
      <div className={styles.cardBody}>{children}</div>
    </section>
  );
}

/** Used quota as the bar and elapsed time as the mark. */
export function PaceTrack({
  used,
  elapsed,
  attention,
}: {
  used: number;
  elapsed: number | null;
  attention?: boolean;
}) {
  return (
    <span
      className={styles.track}
      data-tone={attention ? 'attention' : undefined}
      style={vars({ '--used': `${used}%`, '--elapsed': `${Math.min(99.5, elapsed ?? 0)}%` })}
    >
      <span className={styles.fill} />
      {elapsed === null ? null : <span className={styles.mark} />}
    </span>
  );
}

export function PaceBar({ window, attention }: { window: PaceWindow; attention?: boolean }) {
  const { t } = useTranslation();
  const { percent } = useManagerFormat();
  const label =
    window.elapsed === null
      ? t('manager.portal.barUsed', { used: percent(window.used) })
      : t('manager.portal.barLabel', {
          used: percent(window.used),
          elapsed: percent(window.elapsed),
        });
  return (
    <span role="img" aria-label={label}>
      <PaceTrack used={window.used} elapsed={window.elapsed} attention={attention} />
    </span>
  );
}

export function UsageShareCard({
  accounts,
  providers,
}: {
  accounts: PaceAccount[];
  providers: string[];
}) {
  const { t } = useTranslation();
  const { percent } = useManagerFormat();
  const providerName = useProviderName();
  const [chosen, setChosen] = useState('');
  const provider = providers.includes(chosen) ? chosen : (providers[0] ?? '');
  const items = usageShare(accounts, provider);
  const top = items.slice(0, 3);
  const level = (index: number) =>
    vars({ '--level': `${100 - (index * 65) / Math.max(1, items.length - 1)}%` });
  return (
    <ManagerCard
      id="manager-share-title"
      title={t('manager.portal.shareTitle')}
      hint={
        items.length > 3
          ? t('manager.portal.shareHint', {
              names: top.map((item) => item.name).join(', '),
              percent: percent(top.reduce((sum, item) => sum + item.share, 0)),
            })
          : undefined
      }
      action={
        providers.length > 1 ? (
          <Segmented
            ariaLabel={t('manager.usage.filterProvider')}
            value={provider}
            onChange={setChosen}
            options={providers.map((value) => ({ value, label: providerName(value) }))}
          />
        ) : undefined
      }
    >
      {items.length ? (
        <>
          <div className={styles.share} aria-hidden="true">
            {items.map((item, index) => (
              <span key={item.id} style={{ ...level(index), flexGrow: item.share }} />
            ))}
          </div>
          <ul className={styles.legend}>
            {items.map((item, index) => (
              <li key={item.id}>
                <span aria-hidden="true" style={level(index)} />
                {item.name} <strong>{percent(item.share)}</strong>
              </li>
            ))}
          </ul>
        </>
      ) : (
        <p className={styles.empty}>{t('manager.portal.shareEmpty')}</p>
      )}
    </ManagerCard>
  );
}

export function UsageBandsCard({ accounts }: { accounts: PaceAccount[] }) {
  const { t } = useTranslation();
  const bands = usageBands(accounts);
  const largest = Math.max(1, ...bands.map((band) => band.count));
  return (
    <ManagerCard
      id="manager-bands-title"
      title={t('manager.portal.bandsTitle')}
      hint={t('manager.portal.bandsHint')}
    >
      <ul className={styles.bands}>
        {bands.map((band) => (
          <li key={band.from}>
            <span>
              {t('manager.portal.band', { from: band.from ? band.from + 1 : 0, to: band.to })}
            </span>
            <span className={styles.bandTrack} aria-hidden="true">
              <span style={vars({ '--size': `${(band.count / largest) * 100}%` })} />
            </span>
            <strong>{band.count}</strong>
          </li>
        ))}
      </ul>
    </ManagerCard>
  );
}

export function ResetCalendarCard({ accounts, now }: { accounts: PaceAccount[]; now: number }) {
  const { t } = useTranslation();
  const { day, time, percent } = useManagerFormat();
  return (
    <ManagerCard
      id="manager-calendar-title"
      title={t('manager.portal.calendarTitle')}
      hint={t('manager.portal.calendarHint')}
      wide
    >
      <ol className={styles.calendar}>
        {weekCalendar(accounts, now).map(({ start, resets }) => (
          <li key={start} data-empty={resets.length ? undefined : 'true'}>
            <time dateTime={new Date(start).toISOString()}>{day(start)}</time>
            {resets.length ? (
              <ul>
                {resets.map((item) => (
                  <li key={item.id}>
                    <strong>{item.name}</strong> {time(item.at)}
                    <small>
                      {t('manager.portal.calendarFree', { percent: percent(item.free) })}
                    </small>
                  </li>
                ))}
              </ul>
            ) : (
              <span>{t('manager.portal.calendarNone')}</span>
            )}
          </li>
        ))}
      </ol>
    </ManagerCard>
  );
}

interface Point {
  id: string;
  names: string[];
  used: number;
  elapsed: number;
  ahead: boolean;
}

/** Points that would sit on top of each other share one label. */
function scatterPoints(accounts: PaceAccount[], kind: string): Point[] {
  const points: Point[] = [];
  for (const account of accounts) {
    const window = account.windows.find((item) => item.kind === kind && item.elapsed !== null);
    if (!window || window.elapsed === null || account.status === 'unknown') continue;
    const { used, elapsed } = window;
    const near = points.find(
      (point) => Math.abs(point.used - used) < 5 && Math.abs(point.elapsed - elapsed) < 4,
    );
    if (near) near.names.push(account.name);
    else {
      const ahead = used - elapsed >= PACE_AHEAD;
      points.push({ id: account.id, names: [account.name], used, elapsed, ahead });
    }
  }
  return points;
}

export function PaceScatterCard({
  accounts,
  onOpenAccount,
}: {
  accounts: PaceAccount[];
  onOpenAccount: (accountId: string) => void;
}) {
  const { t } = useTranslation();
  const { percent } = useManagerFormat();
  const kindLabel = useWindowKindLabel();
  const [chosen, setChosen] = useState('');
  const kinds = [
    ...new Set([
      ...accounts.flatMap((item) => (item.main ? [item.main.kind] : [])),
      ...accounts.flatMap((item) => item.windows.map((window) => window.kind)),
    ]),
  ];
  const kind = kinds.includes(chosen) ? chosen : (kinds[0] ?? '');
  const points = scatterPoints(accounts, kind);
  return (
    <ManagerCard
      id="manager-scatter-title"
      title={t('manager.portal.scatterTitle')}
      hint={t('manager.portal.scatterHint')}
      wide
      action={
        kinds.length > 1 ? (
          <Segmented
            ariaLabel={t('manager.usage.filterWindow')}
            value={kind}
            onChange={setChosen}
            options={kinds.map((value) => ({ value, label: kindLabel(value) }))}
          />
        ) : undefined
      }
    >
      {points.length ? (
        <div className={styles.scatter}>
          <div className={styles.axisY} aria-hidden="true">
            <span>{t('manager.portal.barUsed', { used: percent(100) })}</span>
            <span>{percent(50)}</span>
            <span>{percent(0)}</span>
          </div>
          <div className={styles.plot}>
            <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
              <path d="M0 50H100" />
              <path d="M0 100L100 0" data-line="pace" />
            </svg>
            {points.map((point) => (
              <button
                key={point.id}
                type="button"
                data-tone={point.ahead ? 'attention' : undefined}
                data-side={point.elapsed > 80 ? 'left' : undefined}
                style={vars({ '--x': `${point.elapsed}%`, '--y': `${point.used}%` })}
                onClick={() => onOpenAccount(point.id)}
                aria-label={`${point.names.join(', ')}: ${t('manager.portal.barLabel', {
                  used: percent(point.used),
                  elapsed: percent(point.elapsed),
                })}`}
              >
                <span aria-hidden="true" />
                {point.names.join(', ')}
              </button>
            ))}
          </div>
          <div className={styles.axisX} aria-hidden="true">
            <span>{t('manager.portal.cycleStart')}</span>
            <span>{t('manager.usage.legendReset')}</span>
          </div>
        </div>
      ) : (
        <p className={styles.empty}>{t('manager.portal.scatterEmpty')}</p>
      )}
    </ManagerCard>
  );
}
