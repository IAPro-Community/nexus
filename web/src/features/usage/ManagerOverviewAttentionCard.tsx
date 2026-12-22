import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import type { ManagerOverviewAttentionItem } from './managerOverviewModel';
import styles from './ManagerOverviewPanel.module.scss';

export function ManagerOverviewAttentionCard({
  attention,
  reasonLabel,
  onOpenAccounts,
}: {
  attention: ManagerOverviewAttentionItem[];
  reasonLabel: (item: ManagerOverviewAttentionItem) => string;
  onOpenAccounts: () => void;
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
      {attention.length ? (
        <ul className={styles.actions}>
          {attention.slice(0, 6).map((item) => (
            <li key={item.account.id}>
              <span className={styles.actionMark} aria-hidden="true" />
              <div>
                <strong>{item.account.display_name || item.account.profile}</strong>
                <small>{item.account.provider}</small>
              </div>
              <span>{reasonLabel(item)}</span>
            </li>
          ))}
        </ul>
      ) : (
        <p className={styles.empty}>{t('manager.overviewNoAttention')}</p>
      )}
      <Button tone="ghost" onClick={onOpenAccounts}>
        {t('manager.overviewOpenAccounts')}
      </Button>
    </section>
  );
}
