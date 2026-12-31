import React, { useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { BellRing, PanelTopOpen, Play, Plus, Send, Settings, X } from 'lucide-react';
import './nexCompanionMessages';
import styles from './NexQuickCard.module.scss';

export interface NexQuickCardProps {
  attentionCount: number;
  workingCount: number;
  offline: boolean;
  privacyMode: boolean;
  /** A session that waits for the person or just ended a turn. */
  canResume: boolean;
  onAsk: (question: string) => void;
  onOpenAttention: () => void;
  /** Answers false when the Desktop window is not there. */
  onResume: () => Promise<boolean>;
  onNewAgent: () => Promise<boolean>;
  onOpenPanel: () => void;
  onOpenSettings: () => void;
  onClose: () => void;
}

export const NexQuickCard: React.FC<NexQuickCardProps> = ({
  attentionCount,
  workingCount,
  offline,
  privacyMode,
  canResume,
  onAsk,
  onOpenAttention,
  onResume,
  onNewAgent,
  onOpenPanel,
  onOpenSettings,
  onClose,
}) => {
  const { t } = useTranslation('nexCompanion');
  const [question, setQuestion] = useState('');
  const [desktopClosed, setDesktopClosed] = useState(false);
  const field = useRef<HTMLInputElement>(null);
  const firstAction = useRef<HTMLButtonElement>(null);
  const canAsk = !offline && !privacyMode;
  useEffect(() => {
    (field.current ?? firstAction.current)?.focus();
  }, []);

  const inDesktop = (action: () => Promise<boolean>) => {
    setDesktopClosed(false);
    void action().then((opened) => (opened ? onClose() : setDesktopClosed(true)));
  };
  let summary = t('calm');
  if (offline) summary = t('offline');
  else if (attentionCount > 0) summary = t('needs', { count: attentionCount });
  else if (workingCount > 0) summary = t('working', { count: workingCount });

  return (
    <section className={styles.card} aria-label={t('card')} data-nex-card>
      <header className={styles.header}>
        <p className={styles.summary} role="status">
          {desktopClosed ? t('desktopClosed') : summary}
        </p>
        <button
          type="button"
          className={styles.close}
          aria-label={t('settings')}
          title={t('settings')}
          data-nex-card-settings
          onClick={onOpenSettings}
        >
          <Settings size={14} aria-hidden="true" />
        </button>
        <button type="button" className={styles.close} aria-label={t('close')} onClick={onClose}>
          <X size={14} aria-hidden="true" />
        </button>
      </header>
      {canAsk && (
        <form
          className={styles.ask}
          onSubmit={(event) => {
            event.preventDefault();
            if (question.trim()) onAsk(question.trim());
          }}
        >
          <input
            ref={field}
            type="text"
            className={styles.field}
            value={question}
            maxLength={2000}
            autoComplete="off"
            aria-label={t('ask')}
            placeholder={t('askPlaceholder')}
            data-nex-card-input
            onChange={(event) => setQuestion(event.target.value)}
          />
          <button
            type="submit"
            className={styles.send}
            aria-label={t('send')}
            disabled={!question.trim()}
          >
            <Send size={14} aria-hidden="true" />
          </button>
        </form>
      )}
      <div className={styles.grid}>
        <button
          ref={firstAction}
          type="button"
          className={styles.action}
          data-nex-card-action="attention"
          onClick={onOpenAttention}
        >
          <BellRing size={14} aria-hidden="true" />
          <span>{t('whatNeedsMe')}</span>
        </button>
        <button
          type="button"
          className={styles.action}
          data-nex-card-action="resume"
          disabled={offline || !canResume}
          onClick={() => inDesktop(onResume)}
        >
          <Play size={14} aria-hidden="true" />
          <span>{t('resume')}</span>
        </button>
        <button
          type="button"
          className={styles.action}
          data-nex-card-action="new-agent"
          disabled={offline}
          onClick={() => inDesktop(onNewAgent)}
        >
          <Plus size={14} aria-hidden="true" />
          <span>{t('newAgent')}</span>
        </button>
        <button
          type="button"
          className={styles.action}
          data-nex-card-action="panel"
          onClick={onOpenPanel}
        >
          <PanelTopOpen size={14} aria-hidden="true" />
          <span>{t('openPanel')}</span>
        </button>
      </div>
    </section>
  );
};
