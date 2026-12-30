import { useTranslation } from 'react-i18next';
import type { ManagerOverviewForecastItem } from './managerOverviewModel';
import { useWindowKindLabel } from './useWindowKindLabel';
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
  const kindLabel = useWindowKindLabel();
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
          {forecasts.slice(0, 6).map(({ account, window, group, metric, projected }) => (
            <li key={`${account.id}:${window.key}`}>
              <div>
                <strong>{account.display_name || account.profile}</strong>
                <small>
                  {[
                    account.provider,
                    group,
                    kindLabel(window.kind),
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
                aria-label={`${account.provider} ${kindLabel(window.kind)}: ${percent(projected)}`}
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
