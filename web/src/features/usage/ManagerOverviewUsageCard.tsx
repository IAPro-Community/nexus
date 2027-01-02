import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { ManagerCard, PaceBar, useManagerFormat } from './ManagerCharts';
import { byPace, type PaceAccount } from './managerPaceModel';
import styles from './ManagerOverviewPanel.module.scss';

/** Every account, fastest first, with use and elapsed time on one bar. */
export function ManagerOverviewUsageCard({
  accounts,
  onOpenAccount,
  onOpenUsage,
}: {
  accounts: PaceAccount[];
  onOpenAccount: (accountId: string) => void;
  onOpenUsage: () => void;
}) {
  const { t } = useTranslation();
  const { percent, moment } = useManagerFormat();
  const detail = ({ status, reason, main }: PaceAccount) => {
    if (status !== 'ok') return t(`manager.portal.status.${reason ?? 'ok'}`);
    return main?.reset
      ? t('manager.portal.slackUntil', { date: moment(main.reset) })
      : t('manager.portal.status.ok');
  };
  return (
    <ManagerCard
      id="manager-observed-title"
      title={t('manager.portal.paceTitle')}
      hint={t('manager.portal.paceHint')}
      action={
        <Button tone="ghost" size="sm" onClick={onOpenUsage}>
          {t('manager.portal.openUsage')}
        </Button>
      }
    >
      {accounts.length ? (
        <ul className={styles.pace}>
          {byPace(accounts).map((account) => (
            <li key={account.id}>
              <button type="button" onClick={() => onOpenAccount(account.id)}>
                <strong>{account.name}</strong>
                {account.status !== 'unknown' && account.main ? (
                  <PaceBar window={account.main} attention={account.status === 'attention'} />
                ) : (
                  <span />
                )}
                <b>
                  {account.status !== 'unknown' && account.main ? percent(account.main.used) : '—'}
                </b>
                <small>{detail(account)}</small>
              </button>
            </li>
          ))}
        </ul>
      ) : (
        <p className={styles.empty}>{t('manager.overviewNoObserved')}</p>
      )}
    </ManagerCard>
  );
}
