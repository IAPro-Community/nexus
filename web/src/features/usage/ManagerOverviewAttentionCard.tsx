import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import type { ManagerOverviewAttentionItem } from './managerOverviewModel';
import styles from './ManagerOverviewPanel.module.scss';

export function ManagerOverviewAttentionCard({
  attention,
  reasonLabel,
  onOpenAccounts,
  onOpenAccount,
  unavailable,
}: {
  attention: ManagerOverviewAttentionItem[];
  reasonLabel: (item: ManagerOverviewAttentionItem) => string;
  onOpenAccounts: () => void;
  onOpenAccount?: (accountId: string) => void;
  unavailable?: boolean;
}) {
  const { t } = useTranslation();
  return (
    <section className={styles.card} aria-labelledby="manager-attention-title">
      <header>
        <div>
          <h2 id="manager-attention-title">{t('manager.overviewAttentionTitle')}</h2>
          <p>{t('manager.overviewAttentionHint')}</p>
        </div>
      </header>
      {unavailable ? (
        <p className={styles.empty} role="status">
          {t('manager.overviewAttentionUnavailable')}
        </p>
      ) : null}
      {attention.length ? (
        <ul className={styles.actions}>
          {attention.slice(0, 6).map((item) => (
            <li key={item.account.id}>
              <span className={styles.actionMark} data-reason={item.reason} aria-hidden="true" />
              <div>
                <strong>{item.account.display_name || item.account.profile}</strong>
                <small>
                  {[item.person || t('usage.managerUnassigned'), item.team, item.account.provider]
                    .filter(Boolean)
                    .join(' · ')}
                </small>
              </div>
              <span>{reasonLabel(item)}</span>
              {onOpenAccount ? (
                <Button
                  tone="ghost"
                  size="sm"
                  onClick={() => onOpenAccount(item.account.id)}
                  aria-label={`${t('manager.overviewOpenAccount')}: ${item.account.display_name || item.account.profile}`}
                >
                  {t('manager.overviewOpenAccount')}
                </Button>
              ) : null}
            </li>
          ))}
          {attention.length > 6 ? (
            <li className={styles.moreActions}>
              {t('manager.overviewAttentionMore', { remaining: attention.length - 6 })}
            </li>
          ) : null}
        </ul>
      ) : unavailable ? null : (
        <p className={styles.empty}>{t('manager.overviewNoAttention')}</p>
      )}
      <Button tone="ghost" onClick={() => onOpenAccounts()}>
        {t('manager.overviewOpenAccounts')}
      </Button>
    </section>
  );
}
