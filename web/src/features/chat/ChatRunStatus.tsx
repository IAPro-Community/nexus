import React from 'react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert } from '../../design-system';
import { formatOpenedAgo } from '../../shared/relativeTime';
import type { ProviderChoice } from './ChatThread';
import type { useChatRun } from './useChatRun';
import { useLiveOutput } from './useLiveOutput';
import { isMaestroRefusal, isStopUnconfirmed } from './chatTurns';
import { useSessionRole } from '../../shared/useSessionRole';
import styles from './ChatThread.module.scss';

/** The turn in progress, or what to do about the one that gave no answer. */
export const ChatRunStatus: React.FC<{
  chat: ReturnType<typeof useChatRun>;
  providers: ProviderChoice[];
  onRetry: () => void;
  /** Set while the files of the message are on their way. */
  onCancelUpload?: () => void;
}> = ({ chat, providers, onRetry, onCancelUpload }) => {
  const { t, i18n } = useTranslation();
  const readOnly = useSessionRole() === 'viewer';
  const { run } = chat;
  const terminal = useLiveOutput(run?.runtime_id ?? '');
  // A turn without a terminal brings its output with the run.
  const output = terminal || run?.progress || '';

  if (run) {
    const baseName = providers.find(({ value }) => value === run.provider)?.label ?? run.provider;
    const name = baseName
      ? [run.profile ? `${baseName} · ${run.profile}` : baseName, run.model || '']
          .filter(Boolean)
          .join(' · ')
      : '';
    return (
      <section className={styles.notice} aria-label={t('workspaceChat.progress')}>
        <div className={styles.line}>
          <span className={styles.working}>
            <span role="status">
              {chat.offline
                ? t('workspaceChat.offline')
                : name
                  ? t('workspaceChat.answering', { provider: name })
                  : t('workspaceChat.choosing')}
            </span>
            <small>
              {t('workspaceChat.startedAgo', {
                ago: formatOpenedAgo(run.created_at, i18n.language, ''),
              })}
            </small>
          </span>
          {readOnly ? null : (
            <Button size="sm" disabled={chat.cancelling} onClick={() => void chat.cancel()}>
              {t(chat.cancelling ? 'workspaceChat.cancelling' : 'workspaceChat.cancelRun')}
            </Button>
          )}
        </div>
        {output ? (
          <details>
            <summary>{t('workspaceChat.livePreview')}</summary>
            <pre tabIndex={0} aria-label={t('workspaceChat.livePreview')}>
              {output}
            </pre>
          </details>
        ) : null}
        {chat.error ? (
          <p className={styles.error} role="alert">
            {isStopUnconfirmed(chat.error) ? t('workspaceChat.noteStopUnconfirmed') : chat.error}
          </p>
        ) : null}
      </section>
    );
  }
  if (chat.busy && onCancelUpload) {
    return (
      <section className={styles.notice} aria-label={t('workspaceChat.progress')}>
        <div className={styles.line}>
          <span role="status">{t('workspaceChat.sendingFiles')}</span>
          <Button size="sm" onClick={onCancelUpload}>
            {t('workspaceChat.cancelUpload')}
          </Button>
        </div>
      </section>
    );
  }
  if (chat.busy || (!chat.error && !chat.retryText)) return null;
  return (
    <InlineAlert
      tone={chat.error ? 'danger' : 'warning'}
      title={t(
        chat.unsent
          ? 'workspaceChat.notSent'
          : chat.error === 'timeout'
            ? 'workspaceChat.runTimeout'
            : 'workspaceChat.noAnswer',
      )}
    >
      {chat.error === 'timeout'
        ? null
        : (isMaestroRefusal(chat.error) ? t('workspaceChat.noteMaestro') : chat.error) ||
          t(chat.unsent ? 'workspaceChat.notSentHint' : 'workspaceChat.noAnswerHint')}{' '}
      {chat.retryText ? (
        <Button size="sm" onClick={onRetry}>
          {t('workspaceChat.retry')}
        </Button>
      ) : null}
    </InlineAlert>
  );
};
