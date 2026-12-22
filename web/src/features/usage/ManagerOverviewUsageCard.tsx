import { useTranslation } from 'react-i18next';
import type { ManagerOverviewObservedItem } from './managerOverviewModel';
import styles from './ManagerOverviewPanel.module.scss';

export function ManagerOverviewUsageCard({
  observed,
  percent,
}: {
  observed: ManagerOverviewObservedItem[];
  percent: (value: number) => string;
}) {
  const { t } = useTranslation();
  return (
    <section className={styles.card} aria-labelledby="manager-observed-title">
      <header>
        <div>
          <h2 id="manager-observed-title">{t('manager.overviewObservedTitle')}</h2>
          <p>{t('manager.overviewObservedHint')}</p>
        </div>
        <span>{t('manager.overviewLiveLabel')}</span>
      </header>
      {observed.length ? (
        <ol className={styles.bars}>
          {observed.map(({ account, window, used }) => (
            <li key={`${account.id}:${window.key}`}>
              <div>
                <strong>{account.display_name || account.profile}</strong>
                <small>
                  {[account.provider, window.group, window.kind].filter(Boolean).join(' · ')}
                </small>
                <span>{percent(used)}</span>
              </div>
              <progress
                max={100}
                value={used}
                aria-label={`${account.provider} ${window.kind}: ${percent(used)}`}
              />
            </li>
          ))}
        </ol>
      ) : (
        <p className={styles.empty}>{t('manager.overviewNoObserved')}</p>
      )}
    </section>
  );
}
