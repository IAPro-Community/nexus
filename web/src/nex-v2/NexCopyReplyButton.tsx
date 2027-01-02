import { useNexClipboard } from './useNexClipboard';
import { useTranslation } from 'react-i18next';
import { Check, Copy } from 'lucide-react';
import { Button } from '../design-system';
import styles from './NexChatTab.module.scss';
import './nexPanelMessages';

export function NexCopyReplyButton({ text }: { text: string }) {
  const { t } = useTranslation();
  const { copy, result } = useNexClipboard(text);

  return (
    <div className={styles.copyReply}>
      <Button
        size="sm"
        className={`${styles.smallBtn} ${styles.copyReplyButton}`}
        data-nex-chat-copy
        onClick={() => void copy()}
      >
        {result === 'copied' ? (
          <Check size={12} aria-hidden="true" />
        ) : (
          <Copy size={12} aria-hidden="true" />
        )}
        {t('nexV2.chatCopy')}
      </Button>
      <span role="status" aria-live="polite" className={styles.sourceLabel}>
        {result === 'failed'
          ? t('nexV2.chatCopyFailed')
          : result === 'copied'
            ? t('nexV2.chatCopied')
            : ''}
      </span>
    </div>
  );
}
