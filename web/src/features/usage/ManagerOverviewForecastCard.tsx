import { useTranslation } from 'react-i18next';
import type { ManagerOverviewForecastItem } from './managerOverviewModel';
import { windowDurationMinutes, windowKindLabelKey } from './usageModel';
import styles from './ManagerOverviewPanel.module.scss';

export function ManagerOverviewForecastCard({
  forecasts,
  percent,
  loading,
  unavailable,
  loadingLabel,
  unavailableLabel,
}: {
  forecasts: ManagerOverviewForecastItem[];
  percent: (value: number) => string;
  loading?: boolean;
  unavailable?: boolean;
  loadingLabel?: string;
  unavailableLabel?: string;
}) {
  const { t } = useTranslation();
  const windowLabel = (label: string, kind: string) => {
    const localizedKey = windowKindLabelKey(kind);
    const minutes = windowDurationMinutes(kind);
    const localizedKind = localizedKey
      ? t(localizedKey)
      : minutes !== null
        ? t('usage.window.minutes', { count: minutes })
        : kind;
    const group = label.endsWith(kind) ? label.slice(0, -kind.length).replace(/ · $/, '') : '';
    return [group, localizedKind].filter(Boolean).join(' · ');
  };
  return (
    <section className={styles.card} aria-labelledby="manager-forecast-title">
      <header>
        <div>
          <h2 id="manager-forecast-title">{t('manager.overviewForecastTitle')}</h2>
          <p>{t('manager.overviewForecastHint')}</p>
        </div>
        <span>{t('manager.overviewForecastBadge')}</span>
      </header>
      {loading ? (
        <p className={styles.empty}>{loadingLabel}</p>
      ) : unavailable && !forecasts.length ? (
        <p className={styles.empty}>{unavailableLabel}</p>
      ) : forecasts.length ? (
        <ol className={styles.bars}>
          {forecasts.slice(0, 6).map(({ account, window, metric, projected }) => (
            <li key={`${account.id}:${window.key}`}>
              <div>
                <strong>{account.display_name || account.profile}</strong>
                <small>
                  {[
                    account.provider,
                    windowLabel(window.label, window.kind),
                    t(`manager.confidence.${metric.forecast?.confidence?.toLowerCase() ?? 'low'}`),
                  ]
                    .filter(Boolean)
                    .join(' · ')}
                </small>
                <span>{percent(projected)}</span>
              </div>
              <progress
                max={100}
                value={Math.min(100, projected)}
                data-risk={projected >= 100 ? 'true' : undefined}
                aria-label={`${account.provider} ${window.kind}: ${percent(projected)}`}
              />
            </li>
          ))}
        </ol>
      ) : (
        <p className={styles.empty}>{t('manager.overviewNoForecast')}</p>
      )}
    </section>
  );
}
