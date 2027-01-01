import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { asArray } from '../../lib/safeArray';
import {
  sharedRequest,
  sharedSpend,
  sharedState,
  type SharedAgent,
  type SharedCost,
  type SharedView,
} from './sharedViewModel';
import styles from './SharedViewPage.module.scss';

const REFRESH_MS = 10_000;

type Status = 'loading' | 'ready' | 'gone' | 'unreachable';

/**
 * What a share link opens: who is working on one project and what it cost.
 * It needs no account and can change nothing.
 */
export function SharedViewPage() {
  const { t, i18n } = useTranslation();
  const [view, setView] = useState<SharedView | null>(null);
  const [status, setStatus] = useState<Status>('loading');

  useEffect(() => {
    let active = true;
    const load = async () => {
      const request = sharedRequest(window.location.hash);
      if (!request) {
        setStatus('gone');
        return;
      }
      try {
        const response = await fetch(request, { cache: 'no-store', credentials: 'omit' });
        if (!active) return;
        if (response.status === 403 || response.status === 404) {
          // Revoked or expired: what was shown is no longer ours to keep on screen.
          setView(null);
          setStatus('gone');
          return;
        }
        if (!response.ok) throw new Error(String(response.status));
        const next = (await response.json()) as SharedView;
        if (!active) return;
        setView(next);
        setStatus('ready');
      } catch {
        if (active) setStatus('unreachable');
      }
    };
    void load();
    const timer = window.setInterval(() => void load(), REFRESH_MS);
    return () => {
      active = false;
      window.clearInterval(timer);
    };
  }, []);

  const agents = asArray<SharedAgent>(view?.agents);
  const spend = sharedSpend(asArray<SharedCost>(view?.observations));
  const money = new Intl.NumberFormat(i18n.language, { style: 'currency', currency: 'USD' });

  return (
    <main className={styles.page}>
      <header className={styles.header}>
        <p className={styles.eyebrow}>{t('sharedView.title')}</p>
        <h1 className={styles.project}>{view?.project_name ?? 'Nexus'}</h1>
        <p className={styles.note}>{t('sharedView.readOnly')}</p>
      </header>
      {status === 'loading' && <p role="status">{t('sharedView.loading')}</p>}
      {status === 'gone' && (
        <p role="alert" className={styles.alert}>
          {t('sharedView.gone')}
        </p>
      )}
      {status === 'unreachable' && (
        <p role="alert" className={styles.alert}>
          {t('sharedView.unreachable')}
        </p>
      )}
      {view && (
        <>
          <section className={styles.section} aria-labelledby="shared-agents">
            <h2 id="shared-agents">{t('sharedView.agents')}</h2>
            {agents.length === 0 ? (
              <p className={styles.note}>{t('sharedView.noAgents')}</p>
            ) : (
              <ul className={styles.list}>
                {agents.map((agent) => (
                  <li key={agent.id} className={styles.agent}>
                    <span className={styles.name}>{agent.name}</span>
                    <span className={styles.note}>
                      {t(`sharedView.roles.${agent.role}`, { defaultValue: agent.role })}
                    </span>
                    <span className={styles.state} data-state={sharedState(agent.state)}>
                      {t(`sharedView.states.${sharedState(agent.state)}`)}
                    </span>
                  </li>
                ))}
              </ul>
            )}
          </section>
          <section className={styles.section} aria-labelledby="shared-cost">
            <h2 id="shared-cost">{t('sharedView.costs')}</h2>
            <p className={styles.total}>
              {spend.known > 0 ? money.format(spend.usd) : t('sharedView.noKnownCost')}
            </p>
            {spend.unpriced > 0 && (
              <p className={styles.note}>{t('sharedView.unpriced', { count: spend.unpriced })}</p>
            )}
            {view.truncated && <p className={styles.note}>{t('sharedView.partialCost')}</p>}
          </section>
        </>
      )}
    </main>
  );
}
