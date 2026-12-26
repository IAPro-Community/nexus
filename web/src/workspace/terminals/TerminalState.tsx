import React from 'react';
import { useTranslation } from 'react-i18next';
import type { SurfaceAttentionKind } from '../surfaceAttention';
import styles from './TerminalState.module.scss';

/** Says what a terminal is doing. Shows nothing when there is no evidence. */
export const TerminalState: React.FC<{ state: SurfaceAttentionKind; unread?: boolean }> = ({
  state,
  unread = false,
}) => {
  const { t } = useTranslation();
  if (!state && !unread) return null;
  return (
    <span className={styles.state} data-terminal-state={state || undefined}>
      {unread ? (
        <span className={styles.unread} role="img" aria-label={t('terminalsView.unread')} />
      ) : null}
      {state ? t(`terminalsView.state.${state}`) : null}
    </span>
  );
};
