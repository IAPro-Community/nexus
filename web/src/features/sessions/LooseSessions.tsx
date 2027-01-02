import React from 'react';
import { Terminal } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, Button } from '../../design-system';
import { translateStatus } from '../../i18n';
import { agentStatusTone } from '../../shared/agentStatusTone';
import { agentLabel, foregroundAgent } from '../../shared/runtimeAgent';
import { folderName, isReported, runtimeStatus, waitsForAnswer } from '../../shared/runtimeStatus';
import { offerNexusAccount } from '../../shared/useNexusAccount';
import type { RuntimeSession } from '../../types';
import { runtimeAccount } from './sessionMove';
import { SessionMoveMenu } from './SessionMoveMenu';
import styles from './LooseSessions.module.scss';

export const looseName = (runtime: RuntimeSession) =>
  runtime.title || folderName(runtime.workspace) || runtime.runtime_id;

/** What runs without an agent of Nexus, such as `nx` or `claude` typed in a terminal. */
export const LooseSessions: React.FC<{
  runtimes: RuntimeSession[];
  onTerminal: (runtime: RuntimeSession) => void;
  onMove: (runtime: RuntimeSession, move: 'switch' | 'continue' | 'stop') => void;
  /** Services with an account in Nexus. */
  accountProviders: ReadonlySet<string>;
}> = ({ runtimes, onTerminal, onMove, accountProviders }) => {
  const { t } = useTranslation();
  if (runtimes.length === 0) return null;
  return (
    <section className={styles.section} aria-labelledby="sessions-loose">
      <h2 id="sessions-loose">{t('sessions.looseTitle')}</h2>
      <ul className={styles.list}>
        {runtimes.map((runtime) => {
          const name = looseName(runtime);
          const { provider, profile } = runtimeAccount(runtime);
          const typed = foregroundAgent(runtime);
          const login = typed?.login === 'nexus' ? 'nexusLogin' : 'computerLogin';
          const account = typed
            ? `${agentLabel(typed.provider_id)} · ${t(`typedAgent.${login}`)}`
            : `${provider} · ${profile}`;
          const status = runtimeStatus(runtime);
          return (
            <li key={runtime.runtime_id} className={styles.row}>
              <div className={styles.identity}>
                <strong>{name}</strong>
                <span>
                  {account} · {folderName(runtime.workspace)}
                </span>
              </div>
              <div className={styles.actions}>
                {waitsForAnswer(runtime) ? (
                  <Badge tone="warning">{t('agents.needsYou')}</Badge>
                ) : typed && isReported(runtime) ? (
                  <Badge tone={agentStatusTone(status)}>{translateStatus(status)}</Badge>
                ) : null}
                <Button
                  size="sm"
                  aria-label={t('sessions.terminalNamed', { name })}
                  onClick={() => onTerminal(runtime)}
                >
                  <Terminal size={13} aria-hidden="true" /> {t('sessions.open')}
                </Button>
                {/* A typed agent belongs to its terminal: it is closed there. */}
                {typed ? (
                  typed.login === 'computer' && accountProviders.has(typed.provider_id) ? (
                    <Button
                      size="sm"
                      aria-label={t('typedAgent.useNamed', { name })}
                      onClick={() =>
                        offerNexusAccount({
                          runtimeId: runtime.runtime_id,
                          provider: typed.provider_id,
                        })
                      }
                    >
                      {t('typedAgent.use')}
                    </Button>
                  ) : null
                ) : (
                  <SessionMoveMenu
                    name={name}
                    onSwitch={() => onMove(runtime, 'switch')}
                    onContinue={() => onMove(runtime, 'continue')}
                    onStop={() => onMove(runtime, 'stop')}
                  />
                )}
              </div>
            </li>
          );
        })}
      </ul>
    </section>
  );
};
