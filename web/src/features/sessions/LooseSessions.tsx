import React from 'react';
import { Terminal } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { folderName } from '../../shared/runtimeStatus';
import type { RuntimeSession } from '../../types';
import { runtimeAccount } from './sessionMove';
import { SessionMoveMenu } from './SessionMoveMenu';
import styles from './LooseSessions.module.scss';

export const looseName = (runtime: RuntimeSession) =>
  runtime.title || folderName(runtime.workspace) || runtime.runtime_id;

/** What runs on this computer without an agent, such as `nx` in a terminal. */
export const LooseSessions: React.FC<{
  runtimes: RuntimeSession[];
  onTerminal: (runtime: RuntimeSession) => void;
  onMove: (runtime: RuntimeSession, move: 'switch' | 'continue' | 'stop') => void;
}> = ({ runtimes, onTerminal, onMove }) => {
  const { t } = useTranslation();
  if (runtimes.length === 0) return null;
  return (
    <section className={styles.section} aria-labelledby="sessions-loose">
      <h2 id="sessions-loose">{t('sessions.looseTitle')}</h2>
      <ul className={styles.list}>
        {runtimes.map((runtime) => {
          const name = looseName(runtime);
          const { provider, profile } = runtimeAccount(runtime);
          return (
            <li key={runtime.runtime_id} className={styles.row}>
              <div className={styles.identity}>
                <strong>{name}</strong>
                <span>
                  {provider} · {profile} · {folderName(runtime.workspace)}
                </span>
              </div>
              <div className={styles.actions}>
                <Button
                  size="sm"
                  aria-label={t('sessions.terminalNamed', { name })}
                  onClick={() => onTerminal(runtime)}
                >
                  <Terminal size={13} aria-hidden="true" /> {t('sessions.open')}
                </Button>
                <SessionMoveMenu
                  name={name}
                  onSwitch={() => onMove(runtime, 'switch')}
                  onContinue={() => onMove(runtime, 'continue')}
                  onStop={() => onMove(runtime, 'stop')}
                />
              </div>
            </li>
          );
        })}
      </ul>
    </section>
  );
};
