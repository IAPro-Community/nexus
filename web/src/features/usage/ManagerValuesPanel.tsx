import { useTranslation } from 'react-i18next';
import { asArray } from '../../lib/safeArray';
import type { ManagerProviderResource } from '../../typeDefs/usage';
import { ManagerManualSubscriptions } from './ManagerManualSubscriptions';
import { ManagerOverviewCommitmentsCard } from './ManagerOverviewCommitmentsCard';
import {
  monthlyCostTotals,
  renewalState,
  type ManagerReport,
  type ManagerReportAccount,
} from './managerReportModel';
import styles from './ManagerOverviewPanel.module.scss';

/** Declared amounts and renewals; exists only while the person shows them. */
export function ManagerValuesPanel({
  report,
  unavailable,
  resources,
  now,
}: {
  report?: ManagerReport;
  unavailable: boolean;
  resources: ManagerProviderResource[];
  now: number;
}) {
  const { t } = useTranslation();
  const rows = [
    ...asArray<ManagerReportAccount>(report?.accounts),
    ...asArray<ManagerReportAccount>(report?.manual_accounts),
  ];
  const renewals = rows
    .flatMap((account) => {
      const date = account.subscription?.renewal_date;
      if (!date) return [];
      const state = renewalState(date, new Date(now));
      return state === 'past' || state === 'upcoming' ? [{ account, date, state }] : [];
    })
    .sort((a, b) => {
      if (a.state !== b.state) return a.state === 'past' ? -1 : 1;
      return a.state === 'past' ? b.date.localeCompare(a.date) : a.date.localeCompare(b.date);
    });
  return (
    <div className={styles.root}>
      <ManagerOverviewCommitmentsCard
        monthly={monthlyCostTotals(rows)}
        renewals={renewals.slice(0, 5)}
        totalRenewals={renewals.length}
        loading={!report && !unavailable}
        unavailable={!report && unavailable}
        loadingLabel={t('common.loading')}
        unavailableLabel={t('manager.overviewCommitmentsUnavailable')}
      />
      <ManagerManualSubscriptions accounts={resources} />
    </div>
  );
}
