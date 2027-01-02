import type { CSSProperties } from 'react';
import { useTranslation } from 'react-i18next';
import { ManagerCard, useManagerFormat } from './ManagerCharts';
import type { PaceGroup } from './managerPaceModel';
import styles from './ManagerCharts.module.scss';

/** Accounts, mean use and attention of each team or provider. */
export function ManagerOverviewTeamsCard({
  id,
  title,
  groups,
  emptyLabel,
}: {
  id: string;
  title: string;
  groups: PaceGroup[];
  emptyLabel: string;
}) {
  const { t } = useTranslation();
  const { percent } = useManagerFormat();
  const largest = Math.max(1, ...groups.map((group) => group.accounts));
  return (
    <ManagerCard id={id} title={title} hint={t('manager.portal.groupsHint')}>
      <ul className={styles.groups}>
        {groups.map((group) => (
          <li key={group.key || '__none__'} data-empty={group.key ? undefined : 'true'}>
            <strong>{group.key || emptyLabel}</strong>
            <span>
              {[
                t('manager.overviewTeamAccounts', { count: group.accounts }),
                group.used === null
                  ? t('manager.portal.noReading')
                  : t('manager.overviewUsedPercent', { percent: percent(group.used) }),
                group.attention
                  ? t('manager.overviewTeamAttention', { count: group.attention })
                  : '',
              ]
                .filter(Boolean)
                .join(' · ')}
            </span>
            <span className={styles.bandTrack} aria-hidden="true">
              <span style={{ '--size': `${(group.accounts / largest) * 100}%` } as CSSProperties} />
            </span>
          </li>
        ))}
      </ul>
    </ManagerCard>
  );
}
