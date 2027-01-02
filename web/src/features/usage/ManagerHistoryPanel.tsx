import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { nexus } from '../../nexus/api';
import type {
  ManagerAssignmentHistory,
  ManagerAuditProvenance,
  ManagerManualSubscriptionHistory,
} from '../../types';
import type { ManagerProviderResource } from '../../typeDefs/usage';
import { managerScope } from './managerAccountsModel';
import { formatMonthlyCost, formatRenewalDate } from './managerReportModel';
import styles from './ManagerReportsPanel.module.scss';

type Props = {
  accounts: ManagerProviderResource[];
  onBack?: () => void;
  showCosts?: boolean;
};

export function ManagerHistoryPanel({ accounts, onBack, showCosts = true }: Props) {
  const { t, i18n } = useTranslation();
  const [history, setHistory] = useState<ManagerAssignmentHistory[]>();
  const [manualHistory, setManualHistory] = useState<ManagerManualSubscriptionHistory[]>();
  const [error, setError] = useState(false);
  useEffect(() => {
    let active = true;
    void Promise.all([nexus.listManagerHistory(), nexus.listManualSubscriptionHistory()]).then(
      ([rows, manual]) => {
        if (active) {
          setHistory(rows);
          setManualHistory(manual);
        }
      },
      () => {
        if (active) setError(true);
      },
    );
    return () => {
      active = false;
    };
  }, []);
  const provenance = (entry: ManagerAuditProvenance) => (
    <>
      {entry.audit_actor ? (
        <small>
          {t('usage.managerHistoryActor')}: {entry.audit_actor}
        </small>
      ) : null}
      {entry.audit_sequence && entry.audit_entry_hash ? (
        <small>
          {t('usage.managerHistoryProvenance')}: {entry.audit_action} · #{entry.audit_sequence} ·{' '}
          <code title={entry.audit_entry_hash}>{entry.audit_entry_hash.slice(0, 12)}</code>
        </small>
      ) : (
        <small>{t('usage.managerHistoryProvenanceUnavailable')}</small>
      )}
    </>
  );
  return (
    <section className={styles.root} aria-label={t('usage.managerHistory')}>
      <header className={styles.header}>
        <h2>{t('usage.managerHistory')}</h2>
        {onBack ? <Button onClick={onBack}>{t('usage.managerInventory')}</Button> : null}
      </header>
      <p className={styles.note}>{t('usage.managerHistoryNote')}</p>
      {error ? <p role="alert">{t('usage.managerHistoryError')}</p> : null}
      {!history && !error ? <p role="status">{t('usage.managerHistoryLoading')}</p> : null}
      {history?.length === 0 && manualHistory?.length === 0 ? (
        <p>{t('usage.managerHistoryEmpty')}</p>
      ) : null}
      {history?.map((entry) => {
        const account = accounts.find((candidate) => managerScope(candidate) === entry.scope_key);
        const date = Date.parse(entry.updated_at);
        return (
          <article className={styles.account} key={entry.scope_key + '/' + entry.revision}>
            <strong>
              {account?.display_name || account?.profile || t('usage.managerHistoryUnknownAccount')}
            </strong>
            <time dateTime={entry.updated_at}>
              {Number.isFinite(date)
                ? new Intl.DateTimeFormat(i18n.language, {
                    dateStyle: 'short',
                    timeStyle: 'short',
                  }).format(date)
                : '—'}
            </time>
            <span>
              {t('usage.managerPerson')}: {entry.assigned_to || '—'}
            </span>
            <span>
              {t('usage.managerTeam')}: {entry.team || '—'}
            </span>
            <span>
              {t('usage.managerPlan')}: {entry.plan_label || '—'}
            </span>
            {showCosts ? (
              <>
                <span>
                  {t('usage.managerMonthlyCost')}:{' '}
                  {formatMonthlyCost(entry.subscription, i18n.language) || '—'}
                </span>
                <span>
                  {t('usage.managerRenewal')}:{' '}
                  {entry.subscription?.renewal_date
                    ? formatRenewalDate(entry.subscription.renewal_date, i18n.language)
                    : '—'}
                </span>
              </>
            ) : null}
            {provenance(entry)}
          </article>
        );
      })}
      {manualHistory?.map((entry) => {
        const date = Date.parse(entry.updated_at);
        return (
          <article className={styles.account} key={'manual/' + entry.id + '/' + entry.revision}>
            <strong>{entry.name}</strong>
            <time dateTime={entry.updated_at}>
              {Number.isFinite(date)
                ? new Intl.DateTimeFormat(i18n.language, {
                    dateStyle: 'short',
                    timeStyle: 'short',
                  }).format(date)
                : '—'}
            </time>
            <span>
              {t('usage.managerPerson')}: {entry.assigned_to || '—'}
            </span>
            <span>
              {t('usage.managerTeam')}: {entry.team || '—'}
            </span>
            <span>
              {t('usage.managerPlan')}: {entry.plan_label || '—'}
            </span>
            {showCosts ? (
              <>
                <span>
                  {t('usage.managerMonthlyCost')}:{' '}
                  {formatMonthlyCost(entry.subscription, i18n.language) || '—'}
                </span>
                <span>
                  {t('usage.managerRenewal')}:{' '}
                  {entry.subscription.renewal_date
                    ? formatRenewalDate(entry.subscription.renewal_date, i18n.language)
                    : '—'}
                </span>
              </>
            ) : null}
            <span>
              {entry.linked_scope
                ? t('usage.managerManualLinked')
                : entry.archived
                  ? t('usage.managerManualArchived')
                  : t('usage.managerManualActive')}
            </span>
            {provenance(entry)}
          </article>
        );
      })}
    </section>
  );
}
