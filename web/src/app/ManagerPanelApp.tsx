import React, { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import {
  BarChart3,
  Gauge,
  House,
  LoaderCircle,
  LogOut,
  Palette,
  RefreshCw,
  ShieldCheck,
  Users,
  WalletCards,
  Wifi,
  type LucideIcon,
} from 'lucide-react';
import { Button, ThemeProvider } from '../design-system';
import { initSession, logoutSession, request } from '../api';
import { ManagerAccountsPanel } from '../features/usage/ManagerAccountsPanel';
import { ManagerAppearanceDrawer } from '../features/usage/ManagerAppearanceDrawer';
import { managerRows } from '../features/usage/managerAccountsModel';
import {
  ManagerOverviewPanel,
  type ManagerAccountsFilter,
} from '../features/usage/ManagerOverviewPanel';
import { managerForecasts } from '../features/usage/managerOverviewModel';
import { paceAccounts } from '../features/usage/managerPaceModel';
import { useManagerCosts } from '../features/usage/managerPreferences';
import {
  managerTrendSeries,
  type ManagerReportAccount,
} from '../features/usage/managerReportModel';
import { ManagerTeamsPanel } from '../features/usage/ManagerTeamsPanel';
import { ManagerValuesPanel } from '../features/usage/ManagerValuesPanel';
import { useManagerData } from '../features/usage/useManagerData';
import { asArray } from '../lib/safeArray';
import { ManagerUsagePanel } from '../features/usage/ManagerUsagePanel';
import { nexus } from '../nexus/api';
import type { ManagerProviderResource } from '../typeDefs/usage';
import styles from './ManagerPanelApp.module.scss';

type ManagerView = 'overview' | 'usage' | 'accounts' | 'teams' | 'values';

const areas: Array<{ id: ManagerView; icon: LucideIcon; labelKey: string }> = [
  { id: 'overview', icon: House, labelKey: 'manager.overviewNav' },
  { id: 'usage', icon: BarChart3, labelKey: 'manager.usageNav' },
  { id: 'accounts', icon: Gauge, labelKey: 'manager.accountsNav' },
  { id: 'teams', icon: Users, labelKey: 'manager.portal.teamsNav' },
  { id: 'values', icon: WalletCards, labelKey: 'manager.portal.valuesNav' },
];

const readView = (search: string): ManagerView => {
  const view = new URLSearchParams(search).get('view');
  return areas.find((area) => area.id === view)?.id ?? 'overview';
};

const readFilter = (value: string | null): ManagerAccountsFilter =>
  value === 'ok' || value === 'risk' || value === 'unassigned' || value === 'unknown'
    ? value
    : 'all';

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
  const { t, i18n } = useTranslation();
  const [accounts, setAccounts] = useState<ManagerProviderResource[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [forbidden, setForbidden] = useState(false);
  const [now, setNow] = useState(() => Date.now());
  const [ending, setEnding] = useState(false);
  const [endError, setEndError] = useState('');
  const [internalNetwork, setInternalNetwork] = useState(false);
  const [requestedView, setView] = useState<ManagerView>(() => readView(window.location.search));
  const [showCosts, setShowCosts] = useManagerCosts();
  const [appearance, setAppearance] = useState(false);
  const [refresh, setRefresh] = useState(0);
  // The values area does not exist while the amounts are hidden.
  const view = requestedView === 'values' && !showCosts ? 'overview' : requestedView;
  const [search, setSearch] = useState(() => window.location.search);
  const [accountsFilter, setAccountsFilter] = useState<ManagerAccountsFilter>(() => {
    const filter = new URLSearchParams(window.location.search).get('filter');
    return readFilter(filter);
  });
  const [focusedAccount, setFocusedAccount] = useState(
    () => new URLSearchParams(window.location.search).get('account') ?? '',
  );

  const navigateView = useCallback(
    (next: ManagerView, filter: ManagerAccountsFilter = 'all', account = '') => {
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
      setAccountsFilter(next === 'accounts' ? readFilter(filter) : 'all');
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

  const data = useManagerData(!loading && !forbidden, view);
  const rows = useMemo(
    () => managerRows(accounts, data.assignments, now),
    [accounts, data.assignments, now],
  );
  const pace = useMemo(() => paceAccounts(rows, now), [now, rows]);
  const forecasts = useMemo(
    () => managerForecasts(rows, data.metrics, now),
    [data.metrics, now, rows],
  );
  const trends = useMemo(
    () =>
      managerTrendSeries(
        [
          ...asArray<ManagerReportAccount>(data.report?.accounts),
          ...asArray<ManagerReportAccount>(data.report?.manual_accounts),
        ],
        { maxSeries: Number.POSITIVE_INFINITY },
      ),
    [data.report],
  );
  const assignmentsKnown = data.assignmentsState === 'ready' || data.assignments.length > 0;
  const unassigned = pace.filter((item) => !item.row.assignment?.assigned_to).length;
  const lastRead = Math.max(
    ...accounts.map((account) => Date.parse(account.quota_view?.fetched_at ?? '') || 0),
    0,
  );
  const openAccount = (accountId: string) => navigateView('accounts', 'all', accountId);
  const current = areas.find((area) => area.id === view) ?? areas[0];
  const ready = !loading && !forbidden && !(error && accounts.length === 0);

  return (
    <div className={styles.panel}>
      <aside className={styles.rail}>
        <div className={styles.brand}>
          <img src="/nexus-icon.svg" alt="" width={32} height={32} />
          <div>
            <strong>Nexus</strong>
            <small>Manager</small>
          </div>
        </div>
        {ready ? (
          <nav className={styles.navigation} aria-label={t('manager.navigationLabel')}>
            {areas
              .filter((area) => area.id !== 'values' || showCosts)
              .map(({ id, icon: Icon, labelKey }) => (
                <button
                  key={id}
                  type="button"
                  aria-current={view === id ? 'page' : undefined}
                  onClick={() => navigateView(id)}
                >
                  <Icon size={17} aria-hidden="true" />
                  <span>{t(labelKey)}</span>
                  {id === 'accounts' && assignmentsKnown && unassigned ? (
                    <b title={t('manager.portal.unassignedText', { count: unassigned })}>
                      {unassigned}
                    </b>
                  ) : null}
                </button>
              ))}
          </nav>
        ) : null}
        <div className={styles.access}>
          <span title={t(internalNetwork ? 'manager.internalNetworkHint' : 'manager.scopeHint')}>
            {internalNetwork ? (
              <Wifi size={14} aria-hidden="true" />
            ) : (
              <ShieldCheck size={14} aria-hidden="true" />
            )}
            {t(internalNetwork ? 'manager.internalNetworkBadge' : 'manager.scopeBadge')}
          </span>
          {!internalNetwork ? (
            <button
              type="button"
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
            </button>
          ) : null}
        </div>
      </aside>

      <div className={styles.page}>
        <header className={styles.header}>
          <h1>{ready ? t(current.labelKey) : t('manager.panelTitle')}</h1>
          <div className={styles.actions}>
            {lastRead ? (
              <span className={styles.readAt}>
                {t('manager.portal.readAt', {
                  time: new Intl.DateTimeFormat(i18n.language, {
                    hour: '2-digit',
                    minute: '2-digit',
                  }).format(lastRead),
                })}
              </span>
            ) : null}
            <Button
              onClick={() => {
                void load(false);
                void data.reload();
                setRefresh((count) => count + 1);
              }}
            >
              <RefreshCw size={14} aria-hidden="true" /> {t('manager.portal.refresh')}
            </Button>
            <Button aria-haspopup="dialog" onClick={() => setAppearance(true)}>
              <Palette size={14} aria-hidden="true" /> {t('manager.portal.appearance')}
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
          ) : !ready ? (
            <div className={styles.status} role="alert">
              <span>{error}</span>
              <Button onClick={() => void load()}>{t('common.retry')}</Button>
            </div>
          ) : (
            <div data-feature-tour-scope="manager-portal">
              {error ? (
                <p className={styles.refreshWarning} role="status">
                  {t('manager.staleDataHint')}: {error}
                </p>
              ) : null}
              {view === 'overview' ? (
                <ManagerOverviewPanel
                  accounts={pace}
                  now={now}
                  assignmentsKnown={assignmentsKnown}
                  partial={data.assignmentsState === 'error' || data.metricsState === 'error'}
                  onOpenAccounts={(filter) => navigateView('accounts', filter ?? 'all')}
                  onOpenAccount={openAccount}
                  onOpenUsage={() => navigateView('usage')}
                />
              ) : null}
              {view === 'usage' ? (
                <ManagerUsagePanel
                  accounts={accounts}
                  active
                  refresh={refresh}
                  search={search}
                  pace={pace}
                  forecasts={forecasts}
                  forecastState={data.metricsState}
                  trends={trends}
                  onOpenAccount={openAccount}
                />
              ) : null}
              {/* Kept mounted: leaving the area must not drop an open draft. */}
              <section hidden={view !== 'accounts'}>
                <ManagerAccountsPanel
                  portal
                  refresh={refresh}
                  showCosts={showCosts}
                  accounts={accounts}
                  now={now}
                  active={view === 'accounts'}
                  initialFilter={accountsFilter}
                  initialFocusedAccountId={focusedAccount}
                  onAssignmentSaved={() => void data.reload()}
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
              {view === 'teams' ? (
                <ManagerTeamsPanel
                  accounts={pace}
                  resources={accounts}
                  assignmentsKnown={assignmentsKnown}
                  showCosts={showCosts}
                  onAssign={() => navigateView('accounts', 'unassigned')}
                />
              ) : null}
              {view === 'values' ? (
                <ManagerValuesPanel
                  report={data.report}
                  unavailable={data.reportState === 'error'}
                  resources={accounts}
                  now={now}
                />
              ) : null}
            </div>
          )}
          <p className={styles.footer}>{t('manager.footerNote')}</p>
        </main>
      </div>
      <ManagerAppearanceDrawer
        open={appearance}
        onClose={() => setAppearance(false)}
        showCosts={showCosts}
        onShowCosts={setShowCosts}
      />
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
