import { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { RefreshCw } from 'lucide-react';
import styles from './NexChatTab.module.scss';
import './nexPanelMessages';

export function NexRegenerateReply({ onConfirm }: { onConfirm: () => void }) {
  const { t } = useTranslation();
  const [confirming, setConfirming] = useState(false);
  const trigger = useRef<HTMLButtonElement>(null);
  const cancel = useRef<HTMLButtonElement>(null);

  useEffect(() => {
    if (confirming) cancel.current?.focus();
  }, [confirming]);

  const dismiss = () => {
    setConfirming(false);
    trigger.current?.focus();
  };

  return (
    <>
      <button
        type="button"
        ref={trigger}
        className={`${styles.smallBtn} ${styles.copyReplyButton}`}
        aria-expanded={confirming}
        data-nex-regenerate
        onClick={() => setConfirming(!confirming)}
      >
        <RefreshCw size={12} aria-hidden="true" />
        {t('nexV2.chatRegenerate')}
      </button>
      {confirming && (
        <div
          role="group"
          aria-label={t('nexV2.chatRegenerateHint')}
          className={styles.editingNotice}
          onKeyDown={(event) => {
            if (event.key !== 'Escape') return;
            event.stopPropagation();
            dismiss();
          }}
        >
          <span>{t('nexV2.chatRegenerateHint')}</span>
          <button
            type="button"
            ref={cancel}
            className={`${styles.smallBtn} ${styles.copyReplyButton}`}
            data-nex-regenerate-cancel
            onClick={dismiss}
          >
            {t('nexV2.chatCancel')}
          </button>
          <button
            type="button"
            className={`${styles.primarySmallBtn} ${styles.copyReplyButton}`}
            data-nex-regenerate-confirm
            onClick={onConfirm}
          >
            {t('nexV2.chatRegenerateConfirm')}
          </button>
        </div>
      )}
    </>
  );
}
