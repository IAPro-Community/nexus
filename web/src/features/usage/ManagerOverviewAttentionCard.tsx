import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { ManagerCard, useManagerFormat } from './ManagerCharts';
import { byPace, paceExhaustsAt, type PaceAccount } from './managerPaceModel';
import styles from './ManagerOverviewPanel.module.scss';

const VISIBLE = 4;

/** Accounts that need a decision first, then the ones without a reading. */
export function ManagerOverviewAttentionCard({
  accounts,
  now,
  onOpenAccount,
  onOpenAccounts,
}: {
  accounts: PaceAccount[];
  now: number;
  onOpenAccount: (accountId: string) => void;
  onOpenAccounts: (filter: 'risk' | 'unknown') => void;
}) {
  const { t } = useTranslation();
  const { percent, moment } = useManagerFormat();
  const pending = [
    ...byPace(accounts.filter((item) => item.status === 'attention')),
    ...accounts.filter((item) => item.status === 'unknown'),
  ];
  const explain = ({ reason, main, row }: PaceAccount): string => {
    if (reason === 'fast' && main && main.elapsed !== null) {
      const ends = paceExhaustsAt(main, now);
      return [
        t('manager.portal.explain.fast', {
          used: percent(main.used),
          elapsed: percent(main.elapsed),
        }),
        ends && main.reset
          ? t('manager.portal.explain.ends', { date: moment(ends), reset: moment(main.reset) })
          : '',
      ]
        .filter(Boolean)
        .join(' ');
    }
    if (reason === 'target') {
      return t('manager.portal.explain.target', {
        percent: percent(row.assignment?.target_percent ?? 0),
      });
    }
    return t(`manager.portal.explain.${reason ?? 'fast'}`);
  };
  return (
    <ManagerCard id="manager-attention-title" title={t('manager.portal.attentionTitle')}>
      {pending.length ? (
        <ul className={styles.attention}>
          {pending.slice(0, VISIBLE).map((account) => (
            <li key={account.id} data-status={account.status}>
              <strong>
                {account.name}: {t(`manager.portal.status.${account.reason ?? 'ok'}`)}
              </strong>
              <p>{explain(account)}</p>
              <Button
                size="sm"
                onClick={() => onOpenAccount(account.id)}
                aria-label={`${t('manager.portal.open')}: ${account.name}`}
              >
                {t('manager.portal.open')}
              </Button>
            </li>
          ))}
          {pending.length > VISIBLE ? (
            <li>
              <Button
                tone="ghost"
                size="sm"
                onClick={() =>
                  onOpenAccounts(pending[VISIBLE].status === 'attention' ? 'risk' : 'unknown')
                }
              >
                {t('manager.readiness.more', { count: pending.length - VISIBLE })}
              </Button>
            </li>
          ) : null}
        </ul>
      ) : (
        <p className={styles.empty}>{t('manager.portal.attentionEmpty')}</p>
      )}
    </ManagerCard>
  );
}
