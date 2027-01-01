import React from 'react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import type { RunningTerminal } from '../WorkspaceRenderer';
import styles from './TerminalsHost.module.scss';

/**
 * A terminal started on the phone, from the command line or by an automation
 * has no window here, though it keeps running. This is the way to it.
 */
export const RunningTerminals: React.FC<{ terminals: RunningTerminal[] }> = ({ terminals }) => {
  const { t } = useTranslation();
  return (
    <section className={styles.running} data-tour="terminals-running">
      <h2>{t('terminalsView.runningHere', { count: terminals.length })}</h2>
      <ul>
        {terminals.map((terminal) => (
          <li key={terminal.id}>
            <span>{terminal.title}</span>
            <Button
              size="sm"
              aria-label={t('terminalsView.openRunning', { name: terminal.title })}
              onClick={terminal.open}
            >
              {t('terminalsView.open')}
            </Button>
          </li>
        ))}
      </ul>
    </section>
  );
};
