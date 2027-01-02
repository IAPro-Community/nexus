import React, { useMemo, useState } from 'react';
import { Gauge, Search } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, EmptyState, SearchInput, Segmented } from '../../design-system';
import { AccountLimitRow, type AccountRowHandlers } from './AccountLimitRow';
import {
  ACCOUNT_FILTERS,
  buildAccountRows,
  countAccountRows,
  filterAccountRows,
  type AccountFilter,
} from './accountRowModel';
import { accountKey } from './accountsInUseModel';
import { BestAccountHeadline } from './BestAccountHeadline';
import { UsageBalancingPanel } from './UsageBalancingPanel';
import type { useAccountsData } from './useAccountsData';
import { useAccountsInUse } from './useAccountsInUse';
import styles from './AccountsArea.module.scss';

/** With a handful of accounts, reading the list is faster than filtering it. */
const FILTER_FROM = 6;

export const AccountsArea: React.FC<
  AccountRowHandlers & {
    data: ReturnType<typeof useAccountsData>;
    onExplain: () => void;
    onAddAccount: () => void;
  }
> = ({ data, onExplain, onAddAccount, ...handlers }) => {
  const { t } = useTranslation();
  const inUse = useAccountsInUse();
  const [query, setQuery] = useState('');
  const [filter, setFilter] = useState<AccountFilter>('all');
  const { accounts, now, recommend, monitorByAccount } = data;
  const rows = useMemo(
    () => buildAccountRows(accounts, recommend?.recommended?.account, now, recommend?.entry_order),
    [accounts, recommend, now],
  );
  const counts = countAccountRows(rows);
  const visible = rows.length < FILTER_FROM ? rows : filterAccountRows(rows, filter, query);

  if (rows.length === 0) {
    return (
      <EmptyState
        icon={<Gauge size={28} aria-hidden="true" />}
        title={t('resources.empty')}
        hint={t('resources.emptyHint')}
        action={
          <Button tone="brand" onClick={onAddAccount}>
            {t('usage.addAccount')}
          </Button>
        }
      />
    );
  }

  return (
    <>
      <BestAccountHeadline
        best={rows.find((row) => row.recommended)}
        loading={data.recommendLoading}
        error={data.recommendError}
        now={now}
        onExplain={onExplain}
      />
      {rows.length < FILTER_FROM ? null : (
        <div className={styles.toolbar}>
          <div className={styles.filters}>
            <Segmented
              ariaLabel={t('usage.filterLabel')}
              value={filter}
              onChange={(value) => setFilter(value as AccountFilter)}
              options={ACCOUNT_FILTERS.filter(
                (id) => id === 'all' || id === filter || counts[id] > 0,
              ).map((id) => ({ value: id, label: `${t(`usage.filter.${id}`)} ${counts[id]}` }))}
            />
          </div>
          <div className={styles.search}>
            <SearchInput
              value={query}
              onChange={setQuery}
              placeholder={t('usage.searchPlaceholder')}
            />
          </div>
        </div>
      )}
      {visible.length === 0 ? (
        <EmptyState
          icon={<Search size={28} aria-hidden="true" />}
          title={t('usage.emptyFilter')}
          action={
            <Button
              onClick={() => {
                setFilter('all');
                setQuery('');
              }}
            >
              {t('usage.clearFilters')}
            </Button>
          }
        />
      ) : (
        <ul className={styles.list} data-tour="usage-observed-windows">
          {visible.map((row) => {
            const key = accountKey(row.account.provider, row.account.profile);
            return (
              <li key={row.account.id || key}>
                <AccountLimitRow
                  {...handlers}
                  row={row}
                  now={now}
                  canControl={data.canControl}
                  inUse={inUse?.[key]}
                  monitorState={monitorByAccount[key]}
                />
              </li>
            );
          })}
        </ul>
      )}
      <UsageBalancingPanel />
    </>
  );
};
