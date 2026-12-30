import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import {
  ManagerCard,
  ResetCalendarCard,
  UsageBandsCard,
  UsageShareCard,
  useManagerFormat,
  useProviderName,
} from './ManagerCharts';
import { ManagerOverviewAttentionCard } from './ManagerOverviewAttentionCard';
import { ManagerPaceLegend } from './ManagerPaceLegend';
import { ManagerOverviewUsageCard } from './ManagerOverviewUsageCard';
import {
  freeCapacity,
  groupAccounts,
  mainProvider,
  resetsWithin,
  type AccountsFilter,
  type PaceAccount,
} from './managerPaceModel';
import styles from './ManagerOverviewPanel.module.scss';

export type ManagerAccountsFilter = AccountsFilter;

interface Props {
  accounts: PaceAccount[];
  now: number;
  /** False until the assignments were read; "nobody" must never be guessed. */
  assignmentsKnown: boolean;
  partial?: boolean;
  onOpenAccounts: (filter?: ManagerAccountsFilter) => void;
  onOpenAccount: (accountId: string) => void;
  onOpenUsage: () => void;
}

/** Executive entry point of the Manager page. */
export function ManagerOverviewPanel({
  accounts,
  now,
  assignmentsKnown,
  partial,
  onOpenAccounts,
  onOpenAccount,
  onOpenUsage,
}: Props) {
  const { t } = useTranslation();
  const { number } = useManagerFormat();
  const providerName = useProviderName();
  const count = (status: PaceAccount['status']) =>
    accounts.filter((item) => item.status === status).length;
  const attention = count('attention');
  const unknown = count('unknown');
  const unassigned = accounts.filter((item) => !item.row.assignment?.assigned_to).length;
  const provider = mainProvider(accounts);
  const capacity = freeCapacity(accounts.filter((item) => item.provider === provider));
  const providers = [...groupAccounts(accounts, (item) => item.provider)]
    .sort((a, b) => b.accounts - a.accounts)
    .map((group) => group.key);

  const indicators: Array<{
    id: string;
    value: string;
    label: string;
    tone?: 'attention';
    onOpen: () => void;
  }> = [
    {
      id: 'ok',
      value: String(count('ok')),
      label: t('manager.portal.kpi.ok'),
      onOpen: () => onOpenAccounts('ok'),
    },
    {
      id: 'attention',
      value: String(attention),
      label: t('manager.portal.kpi.attention'),
      tone: attention ? 'attention' : undefined,
      onOpen: () => onOpenAccounts('risk'),
    },
    ...(unknown
      ? [
          {
            id: 'unknown',
            value: String(unknown),
            label: t('manager.portal.kpi.unknown'),
            onOpen: () => onOpenAccounts('unknown'),
          },
        ]
      : []),
    {
      id: 'free',
      value: capacity.total
        ? t('manager.portal.kpi.of', { value: number(capacity.free), total: capacity.total })
        : '—',
      label: t('manager.portal.kpi.free', { provider: providerName(provider) }),
      onOpen: onOpenUsage,
    },
    {
      id: 'resets',
      value: String(resetsWithin(accounts, now, 2)),
      label: t('manager.portal.kpi.resets'),
      onOpen: () => onOpenAccounts('all'),
    },
    {
      id: 'unassigned',
      value: assignmentsKnown ? String(unassigned) : '—',
      label: t('manager.portal.kpi.unassigned'),
      onOpen: () => onOpenAccounts('unassigned'),
    },
  ];

  return (
    <div className={styles.root} data-tour="manager-executive-overview">
      {partial ? (
        <p className={styles.notice} role="status">
          {t('manager.overviewPartialData')}
        </p>
      ) : null}
      <div className={styles.indicators} role="group" aria-label={t('manager.overviewSummary')}>
        {indicators.map((item) => (
          <button
            key={item.id}
            type="button"
            data-indicator={item.id}
            data-tone={item.tone}
            onClick={item.onOpen}
          >
            <strong>{item.value}</strong>
            <span>{item.label}</span>
          </button>
        ))}
      </div>
      <ManagerPaceLegend />
      <div className={styles.main}>
        <ManagerOverviewUsageCard
          accounts={accounts}
          onOpenAccount={onOpenAccount}
          onOpenUsage={onOpenUsage}
        />
        <div className={styles.side}>
          <ManagerOverviewAttentionCard
            accounts={accounts}
            now={now}
            onOpenAccount={onOpenAccount}
            onOpenAccounts={onOpenAccounts}
          />
          {assignmentsKnown && unassigned ? (
            <ManagerCard id="manager-unassigned-title" title={t('manager.portal.unassignedTitle')}>
              <div className={styles.unassigned}>
                <p>{t('manager.portal.unassignedText', { count: unassigned })}</p>
                <Button size="sm" onClick={() => onOpenAccounts('unassigned')}>
                  {t('manager.portal.assign')}
                </Button>
              </div>
            </ManagerCard>
          ) : null}
        </div>
      </div>
      <div className={styles.grid}>
        <UsageShareCard accounts={accounts} providers={providers} />
        <UsageBandsCard accounts={accounts} />
        <ResetCalendarCard accounts={accounts} now={now} />
      </div>
      <p className={styles.footnote}>{t('manager.portal.evidenceNote')}</p>
    </div>
  );
}
