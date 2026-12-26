import type { ReactNode } from 'react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { asArray } from '../../lib/safeArray';
import type { AccountWindowInsight, ManagerProviderResource } from '../../typeDefs/usage';
import { accountReadiness } from './managerUsageModel';
import styles from './ManagerReadinessCard.module.scss';

const VISIBLE = 4;

interface Props {
  accounts: ManagerProviderResource[];
  now: number;
  onOpenAccount?: (accountId: string) => void;
}

/** Which account to use now, which are ending, and which need an action. */
export function ManagerReadinessCard({ accounts, now, onOpenAccount }: Props) {
  const { t, i18n } = useTranslation();
  const readiness = accountReadiness(accounts, now);
  const when = (time: number) =>
    new Intl.DateTimeFormat(i18n.language, {
      weekday: 'short',
      hour: '2-digit',
      minute: '2-digit',
    }).format(time);
  const lowest = (account: ManagerProviderResource) => {
    const values = asArray<AccountWindowInsight>(account.insight?.windows)
      .map((window) => window.remaining)
      .filter((value): value is number => value !== undefined);
    return values.length
      ? t('manager.readiness.left', {
          percent: new Intl.NumberFormat(i18n.language, {
            style: 'percent',
            maximumFractionDigits: 0,
          }).format(Math.min(...values) / 100),
        })
      : t(`manager.state.${account.insight?.state ?? 'no_data'}`);
  };
  const ending = (account: ManagerProviderResource) => {
    const state = account.insight?.state;
    return state === 'attention' ? lowest(account) : t(`manager.state.${state ?? 'no_data'}`);
  };
  const row = (account: ManagerProviderResource, detail: ReactNode) => (
    <li key={account.id}>
      {onOpenAccount ? (
        <Button tone="ghost" size="sm" onClick={() => onOpenAccount(account.id)}>
          {account.display_name || account.profile}
        </Button>
      ) : (
        <strong>{account.display_name || account.profile}</strong>
      )}
      <small>{account.provider}</small>
      <span>{detail}</span>
    </li>
  );
  const groups: Array<{ id: string; count: number; rows: ReactNode[] }> = [
    {
      id: 'ready',
      count: readiness.ready.length,
      rows: readiness.ready.slice(0, VISIBLE).map((account) => row(account, lowest(account))),
    },
    {
      id: 'ending',
      count: readiness.running.length,
      rows: readiness.running.slice(0, VISIBLE).map((account) => row(account, ending(account))),
    },
    {
      id: 'resets',
      count: readiness.resets.length,
      rows: readiness.resets
        .slice(0, VISIBLE)
        .map(({ account, at }) =>
          row(account, <time dateTime={new Date(at).toISOString()}>{when(at)}</time>),
        ),
    },
    {
      id: 'failing',
      count: readiness.failing.length,
      rows: readiness.failing
        .slice(0, VISIBLE)
        .map((account) =>
          row(account, t(`manager.action.${account.insight?.next_action ?? 'refresh'}`)),
        ),
    },
  ];
  return (
    <section className={styles.root} aria-label={t('manager.readiness.title')}>
      {groups.map((group) => (
        <article key={group.id} data-group={group.id}>
          <h2>
            <b>{group.count}</b> {t(`manager.readiness.${group.id}`)}
          </h2>
          {group.rows.length ? (
            <ul>{group.rows}</ul>
          ) : (
            <p>{t(`manager.readiness.${group.id}Empty`)}</p>
          )}
          {group.count > VISIBLE ? (
            <p>{t('manager.readiness.more', { count: group.count - VISIBLE })}</p>
          ) : null}
        </article>
      ))}
    </section>
  );
}
