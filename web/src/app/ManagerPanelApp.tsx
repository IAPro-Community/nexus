import React, { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { LoaderCircle, Lock, LogOut, ShieldCheck } from 'lucide-react';
import { Button } from '../design-system';
import { logoutSession } from '../api';
import { ManagerAccountsPanel } from '../features/usage/ManagerAccountsPanel';
import { nexus } from '../nexus/api';
import type { ProviderAccount } from '../types';
import styles from './ManagerPanelApp.module.scss';

/**
 * Standalone manager panel.
 *
 * A remote "manager" session is confined by the backend to the manager
 * allowlist. Rendering the full workspace shell for that device would expose
 * navigation it can never use (and invite confused 403s), so this route builds
 * a deliberate, minimal surface: the account inventory and declared
 * allocations, nothing else.
 *
 * The panel is presentation only. Every read and write still passes through
 * enforceControl() on the server, so hiding a control is never the security
 * boundary.
 */
const ManagerPanelApp: React.FC = () => {
  const { t } = useTranslation();
  const [accounts, setAccounts] = useState<ProviderAccount[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [forbidden, setForbidden] = useState(false);
  const [now, setNow] = useState(() => Date.now());
  const [ending, setEnding] = useState(false);
  const [endError, setEndError] = useState('');

  useEffect(() => {
    const previousTitle = document.title;
    const title = t('manager.panelTitle');
    document.title = title;
    return () => {
      if (document.title === title) document.title = previousTitle;
    };
  }, [t]);

  const inFlight = useRef(false);
  const load = useCallback(async (initial = true) => {
    if (inFlight.current) return;
    inFlight.current = true;
    if (initial) setLoading(true);
    try {
      const result = await nexus.listResources();
      setAccounts(result.accounts || []);
      setNow(Date.now());
      setError('');
      setForbidden(false);
    } catch (err) {
      const message = err instanceof Error ? err.message : String(err);
      setAccounts([]);
      if (/401|403|forbidden|manager session/i.test(message)) setForbidden(true);
      else setError(message);
    } finally {
      inFlight.current = false;
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
    const refresh = () => {
      if (!document.hidden) void load(false);
    };
    const timer = window.setInterval(refresh, 60_000);
    document.addEventListener('visibilitychange', refresh);
    return () => {
      window.clearInterval(timer);
      document.removeEventListener('visibilitychange', refresh);
    };
  }, [load]);

  // Relative ages stay honest while the panel is open. This is a display tick
  // only: it never re-queries a provider and never marks a quota as restored
  // because time passed.
  useEffect(() => {
    const timer = window.setInterval(() => setNow(Date.now()), 30_000);
    return () => window.clearInterval(timer);
  }, []);

  // A restricted device may revoke its own session. The server result decides
  // the message: an unconfirmed request is reported as unconfirmed, never as a
  // completed logout. The local session already ended either way.
  const endSession = useCallback(async () => {
    if (ending) return;
    setEnding(true);
    setEndError('');
    const confirmed = await logoutSession();
    if (!confirmed) setEndError(t('manager.endSessionError'));
    setEnding(false);
  }, [ending, t]);

  return (
    <div className={styles.panel}>
      <header className={styles.header}>
        <div className={styles.brand}>
          <img src="/nexus-icon.svg" alt="" width={28} height={28} />
          <div>
            <strong>{t('manager.panelTitle')}</strong>
            <small>{t('manager.panelSubtitle')}</small>
          </div>
        </div>
        <div className={styles.actions}>
          <div className={styles.badges}>
            <span className={styles.badge} title={t('manager.scopeHint')}>
              <ShieldCheck size={14} aria-hidden="true" />
              {t('manager.scopeBadge')}
            </span>
            <span className={styles.badge}>
              <Lock size={14} aria-hidden="true" />
              {t('manager.noWorkspace')}
            </span>
          </div>
          <Button
            tone="ghost"
            size="sm"
            onClick={() => void endSession()}
            disabled={ending}
            title={t('manager.endSessionHint')}
          >
            {ending ? (
              <LoaderCircle size={14} aria-hidden="true" />
            ) : (
              <LogOut size={14} aria-hidden="true" />
            )}
            {t('manager.endSession')}
          </Button>
        </div>
      </header>

      <main className={styles.body}>
        {endError ? (
          <p className={styles.endError} role="alert">
            {endError}
          </p>
        ) : null}
        {loading ? (
          <p className={styles.status} role="status">
            <LoaderCircle size={16} aria-hidden="true" /> {t('common.loading')}
          </p>
        ) : forbidden ? (
          <div className={styles.status} role="alert">
            <strong>{t('manager.forbiddenTitle')}</strong>
            <span>{t('manager.forbiddenHint')}</span>
            <Button onClick={() => void load()}>{t('common.retry')}</Button>
          </div>
        ) : error ? (
          <div className={styles.status} role="alert">
            <span>{error}</span>
            <Button onClick={() => void load()}>{t('common.retry')}</Button>
          </div>
        ) : (
          <ManagerAccountsPanel
            accounts={accounts}
            now={now}
            onRefreshAccounts={() => void load(false)}
          />
        )}
      </main>

      <footer className={styles.footer}>
        <small>{t('manager.footerNote')}</small>
      </footer>
    </div>
  );
};

export default ManagerPanelApp;
