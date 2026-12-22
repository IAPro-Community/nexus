import { useTranslation } from 'react-i18next';
import type { ManagerOverviewObservedItem } from './managerOverviewModel';
import { relativeAge, windowDurationMinutes, windowKindLabelKey } from './usageModel';
import styles from './ManagerOverviewPanel.module.scss';

export function ManagerOverviewUsageCard({
  observed,
  percent,
  now,
  passive,
}: {
  observed: ManagerOverviewObservedItem[];
  percent: (value: number) => string;
  now: number;
  passive?: boolean;
}) {
  const { t, i18n } = useTranslation();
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
    <section className={styles.card} aria-labelledby="manager-observed-title">
      <header>
        <div>
          <h2 id="manager-observed-title">{t('manager.overviewObservedTitle')}</h2>
          <p>{t('manager.overviewObservedHint')}</p>
        </div>
        <span>{t('manager.overviewLiveLabel')}</span>
      </header>
      {passive ? <p className={styles.empty}>{t('manager.passiveCollectionHint')}</p> : null}
      {observed.length ? (
        <ol className={styles.bars}>
          {observed.map(({ account, window, used }) => {
            const age = relativeAge(
              Number.isFinite(window.observedAt)
                ? new Date(window.observedAt).toISOString()
                : account.quota_view?.fetched_at,
              now,
            );
            return (
              <li key={`${account.id}:${window.key}`}>
                <div>
                  <strong>{account.display_name || account.profile}</strong>
                  <small>
                    {[account.provider, windowLabel(window.label, window.kind)]
                      .filter(Boolean)
                      .join(' · ')}
                  </small>
                  <span>{t('manager.overviewUsedPercent', { percent: percent(used) })}</span>
                </div>
                <progress
                  max={100}
                  value={used}
                  aria-label={t('manager.overviewProgressLabel', {
                    provider: account.provider,
                    window: windowLabel(window.label, window.kind),
                    percent: percent(used),
                  })}
                />
                <small>
                  {window.reset
                    ? t('manager.overviewResetsAt', {
                        date: new Intl.DateTimeFormat(i18n.language, {
                          dateStyle: 'short',
                          timeStyle: 'short',
                        }).format(new Date(window.reset)),
                      })
                    : ''}
                  {age ? ` · ${t(`manager.sampleAge.${age.unit}`, { count: age.count })}` : ''}
                </small>
              </li>
            );
          })}
        </ol>
      ) : (
        <p className={styles.empty}>{t('manager.overviewNoObserved')}</p>
      )}
    </section>
  );
}
