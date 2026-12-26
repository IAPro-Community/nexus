import React, { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Progress } from '../../design-system';
import { useVisibilityInterval } from '../../lib/useVisibilityInterval';
import { nexus } from '../../nexus/api';
import type { ProviderAccount } from '../../types';
import { listAccountCapacity, type AccountCapacity } from './accountCapacityModel';
import { USAGE_POLL_MS } from './usageRefresh';
import styles from './AccountCapacityList.module.scss';

const MAX_ACCOUNTS = 5;

const AccountCapacityRow: React.FC<{ account: AccountCapacity }> = ({ account }) => {
  const { t, i18n } = useTranslation();
  const percent = account.remaining === null ? null : Math.round(account.remaining);
  const reset = Date.parse(account.resetTime || '');
  return (
    <li className={styles.row}>
      <span className={styles.head}>
        <strong>{account.name}</strong>
        {percent === null ? (
          <Badge>
            {account.state === 'signIn'
              ? t('usage.capacity.signIn')
              : t(`usage.windowState.${account.state}`)}
          </Badge>
        ) : (
          <span className={styles.percent}>{t('usage.capacity.free', { percent })}</span>
        )}
      </span>
      {percent === null ? null : (
        <Progress
          value={percent}
          label={[
            t(account.windowKey ?? 'usage.window.unknown'),
            Number.isNaN(reset)
              ? ''
              : t('usage.capacity.renews', {
                  when: new Intl.DateTimeFormat(i18n.language, {
                    weekday: 'short',
                    hour: '2-digit',
                    minute: '2-digit',
                  }).format(reset),
                }),
          ]
            .filter(Boolean)
            .join(', ')}
        />
      )}
    </li>
  );
};

/** How much room each account has left, from the readings Nexus already keeps. */
export const AccountCapacityList: React.FC = () => {
  const { t } = useTranslation();
  const [accounts, setAccounts] = useState<ProviderAccount[] | null>(null);
  const [failed, setFailed] = useState(false);

  const load = useCallback(async () => {
    try {
      setAccounts((await nexus.listResources()).accounts ?? []);
      setFailed(false);
    } catch {
      setFailed(true);
    }
  }, []);
  useEffect(() => {
    void load();
  }, [load]);
  useVisibilityInterval(() => void load(), USAGE_POLL_MS, { refreshOnVisible: true });

  if (failed) return <p className={styles.note}>{t('usage.capacity.failed')}</p>;
  if (!accounts) return <p className={styles.note}>{t('common.loading')}</p>;
  const list = listAccountCapacity(accounts);
  if (list.length === 0) return <p className={styles.note}>{t('usage.capacity.empty')}</p>;

  return (
    <>
      <ul className={styles.list}>
        {list.slice(0, MAX_ACCOUNTS).map((account) => (
          <AccountCapacityRow key={account.id} account={account} />
        ))}
      </ul>
      {list.length > MAX_ACCOUNTS ? (
        <p className={styles.note}>
          {t('usage.capacity.more', { count: list.length - MAX_ACCOUNTS })}
        </p>
      ) : null}
    </>
  );
};
