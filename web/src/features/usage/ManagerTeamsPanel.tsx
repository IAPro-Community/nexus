import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button, Segmented } from '../../design-system';
import type { ManagerProviderResource } from '../../typeDefs/usage';
import { useProviderName } from './ManagerCharts';
import { ManagerHistoryPanel } from './ManagerHistoryPanel';
import { ManagerOverviewTeamsCard } from './ManagerOverviewTeamsCard';
import { ManagerReportsPanel } from './ManagerReportsPanel';
import { groupAccounts, type PaceAccount } from './managerPaceModel';
import styles from './ManagerOverviewPanel.module.scss';

type Section = 'teams' | 'reports' | 'history';

export function ManagerTeamsPanel({
  accounts,
  resources,
  assignmentsKnown,
  showCosts,
  onAssign,
}: {
  accounts: PaceAccount[];
  resources: ManagerProviderResource[];
  assignmentsKnown: boolean;
  showCosts: boolean;
  onAssign: () => void;
}) {
  const { t } = useTranslation();
  const providerName = useProviderName();
  const [section, setSection] = useState<Section>('teams');
  const teams = groupAccounts(accounts, (item) => item.row.assignment?.team ?? '');
  const named = teams.some((team) => team.key);
  return (
    <div className={styles.root}>
      <div className={styles.sections}>
        <Segmented
          ariaLabel={t('manager.portal.teamsNav')}
          value={section}
          onChange={(value) => setSection(value as Section)}
          options={[
            { value: 'teams', label: t('manager.portal.teamsNav') },
            { value: 'reports', label: t('usage.managerReports') },
            { value: 'history', label: t('usage.managerHistory') },
          ]}
        />
      </div>
      {section === 'reports' ? <ManagerReportsPanel showCosts={showCosts} /> : null}
      {section === 'history' ? (
        <ManagerHistoryPanel accounts={resources} showCosts={showCosts} />
      ) : null}
      {section === 'teams' ? (
        <>
          {!assignmentsKnown ? (
            <p className={styles.notice} role="status">
              {t('manager.portal.assignmentsUnknown')}
            </p>
          ) : !named && accounts.length ? (
            <div className={styles.prompt}>
              <p>{t('manager.portal.teamsEmpty')}</p>
              <Button size="sm" onClick={onAssign}>
                {t('manager.portal.assign')}
              </Button>
            </div>
          ) : null}
          <div className={styles.grid}>
            {assignmentsKnown ? (
              <ManagerOverviewTeamsCard
                id="manager-teams-title"
                title={t('manager.portal.byTeam')}
                groups={teams}
                emptyLabel={t('manager.portal.noTeam')}
              />
            ) : null}
            <ManagerOverviewTeamsCard
              id="manager-providers-title"
              title={t('manager.portal.byProvider')}
              groups={groupAccounts(accounts, (item) => providerName(item.provider))}
              emptyLabel={t('manager.usage.unknown')}
            />
          </div>
        </>
      ) : null}
    </div>
  );
}
