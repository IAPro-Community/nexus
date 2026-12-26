import React, { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { LoaderCircle, Lock, LogOut, ShieldCheck, Wifi } from 'lucide-react';
import { Button, ThemeProvider } from '../design-system';
import { initSession, logoutSession, request } from '../api';
import { ManagerAccountsPanel } from '../features/usage/ManagerAccountsPanel';
import { ManagerOverviewPanel } from '../features/usage/ManagerOverviewPanel';
import { ManagerUsagePanel } from '../features/usage/ManagerUsagePanel';
import { nexus } from '../nexus/api';
import type { ManagerProviderResource } from '../typeDefs/usage';
import styles from './ManagerPanelApp.module.scss';

type ManagerView = 'overview' | 'usage' | 'accounts';

const readView = (search: string): ManagerView => {
  const view = new URLSearchParams(search).get('view');
  return view === 'accounts' || view === 'usage' ? view : 'overview';
};

/**
 * Standalone manager panel.
 *
 * A remote "manager" session is confined by the backend to the manager
 * allowlist. Rendering the full workspace shell for that device would expose
 * navigation it can never use (and invite confused 403s), so this route builds
 * a deliberate, minimal surface: an executive overview, account inventory,
 * declared allocations, and reports, with no workspace operations.
 *
 * The panel is presentation only. Every read and write still passes through
 * enforceControl() on the server, so hiding a control is never the security
 * boundary.
 */
const ManagerPanel: React.FC = () => {
  const { t } = useTranslation();
  const [accounts, setAccounts] = useState<ManagerProviderResource[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [forbidden, setForbidden] = useState(false);
  const [now, setNow] = useState(() => Date.now());
  const [ending, setEnding] = useState(false);
  const [endError, setEndError] = useState('');
  const [internalNetwork, setInternalNetwork] = useState(false);
  const [view, setView] = useState<ManagerView>(() => readView(window.location.search));
  const [search, setSearch] = useState(() => window.location.search);
  const [accountsFilter, setAccountsFilter] = useState<'all' | 'risk' | 'unassigned' | 'unknown'>(
    () => {
      const filter = new URLSearchParams(window.location.search).get('filter');
      return filter === 'risk' || filter === 'unassigned' || filter === 'unknown' ? filter : 'all';
    },
  );
  const [focusedAccount, setFocusedAccount] = useState(
    () => new URLSearchParams(window.location.search).get('account') ?? '',
  );

  const navigateView = useCallback(
    (
      next: ManagerView,
      filter: 'all' | 'risk' | 'unassigned' | 'unknown' = 'all',
      account = '',
    ) => {
      const url = new URL(window.location.href);
      url.searchParams.set('view', next);
      if (next === 'accounts' && filter !== 'all') url.searchParams.set('filter', filter);
      else url.searchParams.delete('filter');
      if (next === 'accounts' && account) url.searchParams.set('account', account);
      else url.searchParams.delete('account');
      window.history.pushState(null, '', url);
      setSearch(url.search);
      setView(next);
      setAccountsFilter(next === 'accounts' ? filter : 'all');
      setFocusedAccount(next === 'accounts' ? account : '');
    },
    [],
  );

  useEffect(() => {
    const restoreRoute = () => {
      const params = new URLSearchParams(window.location.search);
      const next = readView(window.location.search);
      const filter = params.get('filter');
      setSearch(window.location.search);
      setView(next);
      setAccountsFilter(
        next === 'accounts' &&
          (filter === 'risk' || filter === 'unassigned' || filter === 'unknown')
          ? filter
          : 'all',
      );
      setFocusedAccount(next === 'accounts' ? (params.get('account') ?? '') : '');
    };
    window.addEventListener('popstate', restoreRoute);
    return () => window.removeEventListener('popstate', restoreRoute);
  }, []);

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
      await initSession();
      const access = await request<{ access_mode: string }>('/api/v1/manager/access');
      setInternalNetwork(access.access_mode === 'internal-network');
      const result = await nexus.listManagerResources();
      setAccounts(result.accounts || []);
      setNow(Date.now());
      setError('');
      setForbidden(false);
    } catch (err) {
      const message = err instanceof Error ? err.message : String(err);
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
            <span
              className={styles.badge}
              title={t(internalNetwork ? 'manager.internalNetworkHint' : 'manager.scopeHint')}
            >
              {internalNetwork ? (
                <Wifi size={14} aria-hidden="true" />
              ) : (
                <ShieldCheck size={14} aria-hidden="true" />
              )}
              {t(internalNetwork ? 'manager.internalNetworkBadge' : 'manager.scopeBadge')}
            </span>
            <span className={styles.badge}>
              <Lock size={14} aria-hidden="true" />
              {t('manager.noWorkspace')}
            </span>
          </div>
          {!internalNetwork ? (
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
          ) : null}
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
        ) : error && accounts.length === 0 ? (
          <div className={styles.status} role="alert">
            <span>{error}</span>
            <Button onClick={() => void load()}>{t('common.retry')}</Button>
          </div>
        ) : (
          <>
            {error ? (
              <p className={styles.refreshWarning} role="status">
                {t('manager.staleDataHint')}: {error}
              </p>
            ) : null}
            <nav className={styles.navigation} aria-label={t('manager.navigationLabel')}>
              <Button
                tone={view === 'overview' ? 'brand' : 'ghost'}
                aria-current={view === 'overview' ? 'page' : undefined}
                onClick={() => navigateView('overview')}
              >
                {t('manager.overviewNav')}
              </Button>
              <Button
                tone={view === 'usage' ? 'brand' : 'ghost'}
                aria-current={view === 'usage' ? 'page' : undefined}
                onClick={() => navigateView('usage')}
              >
                {t('manager.usageNav')}
              </Button>
              <Button
                tone={view === 'accounts' ? 'brand' : 'ghost'}
                aria-current={view === 'accounts' ? 'page' : undefined}
                onClick={() => navigateView('accounts')}
              >
                {t('manager.accountsNav')}
              </Button>
            </nav>
            <div className={styles.content} data-feature-tour-scope="manager-portal">
              <section className={styles.view} hidden={view !== 'overview'}>
                <ManagerOverviewPanel
                  accounts={accounts}
                  now={now}
                  active={view === 'overview'}
                  passive={internalNetwork}
                  onOpenAccounts={(filter, query) =>
                    navigateView('accounts', filter ?? 'all', query ?? '')
                  }
                  onOpenAccount={(accountId) => navigateView('accounts', 'all', accountId)}
                  onRefreshAccounts={() => void load(false)}
                />
              </section>
              <section className={styles.view} hidden={view !== 'usage'}>
                {view === 'usage' ? (
                  <ManagerUsagePanel accounts={accounts} active search={search} />
                ) : null}
              </section>
              <section className={styles.view} hidden={view !== 'accounts'}>
                <ManagerAccountsPanel
                  accounts={accounts}
                  now={now}
                  active={view === 'accounts'}
                  initialFilter={accountsFilter}
                  initialFocusedAccountId={focusedAccount}
                  onFilterChange={(filter) => {
                    setAccountsFilter(filter);
                    setFocusedAccount('');
                    const url = new URL(window.location.href);
                    url.searchParams.set('view', 'accounts');
                    url.searchParams.delete('account');
                    if (filter === 'all') url.searchParams.delete('filter');
                    else url.searchParams.set('filter', filter);
                    window.history.replaceState(null, '', url);
                  }}
                  onRefreshAccounts={() => void load(false)}
                />
              </section>
            </div>
          </>
        )}
      </main>

      <footer className={styles.footer}>
        <small>{t('manager.footerNote')}</small>
      </footer>
    </div>
  );
};

// The external page follows the theme chosen in the workspace, like every
// other Nexus window.
const ManagerPanelApp: React.FC = () => (
  <ThemeProvider>
    <ManagerPanel />
  </ThemeProvider>
);

export default ManagerPanelApp;
