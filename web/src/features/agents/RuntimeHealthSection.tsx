import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { nexus } from '../../nexus/api';
import type { RuntimeHealth } from '../../types';
import styles from './DirectorAgentPanel.module.scss';

const SIGNALS = ['lease', 'pty', 'heartbeat', 'pid', 'provider_capability'] as const;

/**
 * What can be verified about the running session, signal by signal. A signal
 * nobody can observe stays unknown; nothing here claims a recovery.
 */
export function RuntimeHealthSection({
  runtimeId,
  revision,
}: {
  runtimeId: string;
  /** Changes when the panel is refreshed. */
  revision?: number;
}) {
  const { t } = useTranslation();
  const [health, setHealth] = useState<RuntimeHealth | null>(null);
  const [failed, setFailed] = useState(false);

  useEffect(() => {
    let current = true;
    nexus
      .getRuntimeHealth(runtimeId)
      .then((next) => {
        if (!current) return;
        setHealth(next);
        setFailed(false);
      })
      .catch(() => {
        if (!current) return;
        setHealth(null);
        setFailed(true);
      });
    return () => {
      current = false;
    };
  }, [runtimeId, revision]);

  return (
    <>
      <h3 className={styles.heading} data-tour="runtime-health">
        {t('director.health.title')}
      </h3>
      {failed && <p className={styles.notice}>{t('director.health.unavailable')}</p>}
      {health && (
        <ul className={styles.actions}>
          {SIGNALS.map((name) => {
            const signal = health[name];
            const status = signal?.status ?? 'UNKNOWN';
            return (
              <li key={name} className={styles.action}>
                <strong>{t(`director.health.signals.${name}`)}</strong>
                <span>{t(`director.health.status.${status}`)}</span>
                <small className={styles.detail}>
                  {t(`director.health.explain.${name}.${status}`)}
                </small>
              </li>
            );
          })}
        </ul>
      )}
    </>
  );
}
