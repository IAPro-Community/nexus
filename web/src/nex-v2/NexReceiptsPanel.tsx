import React from 'react';
import { useTranslation } from 'react-i18next';
import type { NexV2ActionReceipt } from './nexV2Types';
import { nexMaestroObservedStatus } from './nexMaestroClient';
import './nexMaestroMessages';
import styles from './NexReceiptsPanel.module.scss';
import './nexPanelMessages';

export interface NexReceiptsPanelProps {
  receipts: NexV2ActionReceipt[];
  privacyMode: boolean;
  runningAction: boolean;
  onRunReadHud: () => void;
  onOpenMaestro?: () => void;
  maestroTrigger?: React.Ref<HTMLButtonElement>;
}

function resolveReceiptStatusLabel(status: string, t: (k: string) => string): string {
  switch (status.toUpperCase()) {
    case 'APPROVED':
      return t('nexV2.receiptStatusApproved');
    case 'EXECUTED':
      return t('nexV2.receiptStatusExecuted');
    case 'DENIED':
      return t('nexV2.receiptStatusDenied');
    case 'UNAVAILABLE':
      return t('nexV2.receiptStatusUnavailable');
    case 'PROPOSED':
      return t('nexV2.receiptStatusPending');
    default:
      return status;
  }
}

export const NexReceiptsPanel: React.FC<NexReceiptsPanelProps> = ({
  receipts,
  privacyMode,
  runningAction,
  onRunReadHud,
  onOpenMaestro,
  maestroTrigger,
}) => {
  const { t } = useTranslation();
  const { t: maestro } = useTranslation('nexMaestro');
  const ordered = [...receipts].reverse();

  return (
    <section
      className={styles.receiptsBox}
      aria-label={t('nexV2.receiptsToggleLabel')}
      data-nex-receipts-panel
    >
      <div className={styles.headerRow}>
        <button
          type="button"
          className={styles.actionBtn}
          disabled={runningAction}
          data-nex-action-read-hud
          onClick={onRunReadHud}
        >
          {t('nexV2.actionReadHud')}
        </button>
        {!privacyMode && onOpenMaestro && (
          <button
            ref={maestroTrigger}
            type="button"
            className={styles.actionBtn}
            data-tour="nex-maestro"
            data-nex-maestro-open
            disabled={runningAction}
            onClick={onOpenMaestro}
          >
            {maestro('title')}
          </button>
        )}
      </div>

      {ordered.length === 0 ? (
        <p className={styles.emptyText}>{t('nexV2.receiptsEmpty')}</p>
      ) : (
        <ul className={styles.receiptList} data-nex-receipts-list>
          {ordered.map((receipt) => {
            const fromMaestro = receipt.owner === 'maestro';
            const observed = fromMaestro && nexMaestroObservedStatus(receipt);
            const status = observed
              ? maestro(observed)
              : fromMaestro && receipt.status === 'FAILED'
                ? maestro('actionFailed')
                : resolveReceiptStatusLabel(receipt.status, t);
            const summary = fromMaestro ? receipt.params?.submission_id : receipt.summary;
            return (
              <li
                key={receipt.receipt_id}
                className={styles.receiptItem}
                data-nex-receipt={receipt.receipt_id}
                data-receipt-status={receipt.status}
              >
                <div className={styles.receiptHeader}>
                  <strong>
                    {fromMaestro
                      ? maestro(
                          receipt.action_id === 'cancel_maestro_submission'
                            ? 'cancelTitle'
                            : 'readTitle',
                        )
                      : receipt.action_id}
                  </strong>
                  <span className={styles.statusBadge} data-status={receipt.status}>
                    {t('nexV2.receiptStatusLabel', { status })}
                  </span>
                </div>
                {summary && (
                  <p className={styles.receiptSummary}>
                    {privacyMode ? t('nexV2.privacyMasked') : summary}
                  </p>
                )}
              </li>
            );
          })}
        </ul>
      )}
    </section>
  );
};
