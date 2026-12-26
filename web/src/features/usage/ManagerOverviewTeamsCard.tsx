import { useTranslation } from 'react-i18next';
import type { ManagerOverviewTeam } from './managerOverviewModel';
import styles from './ManagerOverviewPanel.module.scss';

export function ManagerOverviewTeamsCard({ teams }: { teams: ManagerOverviewTeam[] }) {
  const { t } = useTranslation();
  return (
    <section className={styles.card} aria-labelledby="manager-teams-title">
      <header>
        <div>
          <h2 id="manager-teams-title">{t('manager.overviewTeamsTitle')}</h2>
          <p>{t('manager.overviewTeamsHint')}</p>
        </div>
      </header>
      {teams.length ? (
        <ul className={styles.actions}>
          {teams.map((team) => (
            <li key={team.team || '__unassigned__'}>
              <div>
                <strong>{team.team || t('usage.managerReportUnassignedGroup')}</strong>
                <small>
                  {t('manager.overviewTeamAccounts', { count: team.accounts })}
                  {team.attention > 0
                    ? ` · ${t('manager.overviewTeamAttention', { count: team.attention })}`
                    : ''}
                </small>
              </div>
            </li>
          ))}
        </ul>
      ) : (
        <p className={styles.empty}>{t('manager.overviewTeamNoAccounts')}</p>
      )}
    </section>
  );
}
