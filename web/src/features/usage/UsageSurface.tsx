import React, { useCallback, useEffect, useMemo, useState } from 'react';
import {
  Cpu,
  Gauge,
  KeyRound,
  PanelRightClose,
  PanelRightOpen,
  Plus,
  RefreshCw,
  RotateCcw,
  Search,
  Stethoscope,
  Users,
} from 'lucide-react';
import type { LucideIcon } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { formatLocaleTime } from '../../lib/localeDate';
import { toast } from 'sonner';
import { Button, EmptyState, SearchInput, Spinner } from '../../design-system';
import { nexus } from '../../nexus/api';
import type {
  CapacityResourceStatus,
  CostSummary,
  ProviderAccount,
  ProviderInfo,
  RecommendationResult,
} from '../../types';
import { asArray, asStringArray } from '../../lib/safeArray';
import { useVisibilityInterval } from '../../lib/useVisibilityInterval';
import {
  summarizeHostSessionImports,
  type HostSessionImportSummary,
} from '../../lib/hostSessionImport';
import { AccountLoginModal } from './AccountLoginModal';
import { CostSummaryStrip } from './CostSummaryStrip';
import { ConsumptionAnalyticsPanel } from './ConsumptionAnalyticsPanel';
import { ConsumptionBreakdownPanel } from './ConsumptionBreakdownPanel';
import { RegisterProviderModal } from './RegisterProviderModal';
import { SchedulerExplainModal } from './SchedulerExplainModal';
import { UsageAccountCard } from './UsageAccountCard';
import { ManagerAccountsPanel } from './ManagerAccountsPanel';
import { ResetPanel } from './ResetPanel';
import { UsageDiagnosticsPanel } from './UsageDiagnosticsPanel';
import { UsagePolicyPanel } from './UsagePolicyPanel';
import { UsageRecommendRail } from './UsageRecommendRail';
import { UsageSummaryStrip } from './UsageSummaryStrip';
import { UsageBalancingPanel } from './UsageBalancingPanel';
import { HostSessionsDiscovery } from './HostSessionsDiscovery';
import { FeatureTour } from '../work';
import { FEATURE_REVEAL_REQUEST_EVENT, peekFeatureReveal } from '../work/featureReveal';
import {
  filterAccounts,
  groupAccountsByProvider,
  installedProvidersWithoutAccounts,
  readStoredUsageArea,
  summarizeAccounts,
  writeStoredUsageArea,
  type FleetFilterStatus,
  type UsageArea,
} from './usageModel';
import { FRESHNESS_TICK_MS, USAGE_POLL_MS } from './usageRefresh';
import styles from './UsageSurface.module.scss';

// Worst-first rank so one card shows the most severe monitor state when a
// provider/profile has several windows. UNKNOWN never outranks data.
const monitorSeverityRank = (state: string): number => {
  switch (state) {
    case 'EXHAUSTED':
      return 5;
    case 'CRITICAL':
      return 4;
    case 'WARNING':
      return 3;
    case 'RECOVERED':
      return 2;
    case 'HEALTHY':
      return 1;
    default:
      return 0;
  }
};

// Usage surface areas: "Contas e limites | Consumo | Diagnósticos".
const areaTabs: Array<{ id: UsageArea; labelKey: string; Icon: LucideIcon }> = [
  { id: 'accounts', labelKey: 'usage.areaAccounts', Icon: Users },
  { id: 'manager', labelKey: 'usage.areaManager', Icon: Users },
  { id: 'resets', labelKey: 'resets.title', Icon: RotateCcw },
  { id: 'consumption', labelKey: 'usage.areaConsumption', Icon: Gauge },
  { id: 'diagnostics', labelKey: 'usage.areaDiagnostics', Icon: Stethoscope },
];

const managerRevealItemIds = new Set([
  'manager-executive-portal',
  'manager-manual-subscriptions',
  'manager-allocation-history',
  'usage-manager-report-coverage',
]);

const handleAreaTabKeyDown = (event: React.KeyboardEvent<HTMLDivElement>) => {
  // Manual activation: arrows move focus only, Enter/Space activates.
  if (
    event.key !== 'ArrowRight' &&
    event.key !== 'ArrowLeft' &&
    event.key !== 'Home' &&
    event.key !== 'End'
  )
    return;
  const tabs = Array.from(event.currentTarget.querySelectorAll<HTMLButtonElement>('[role="tab"]'));
  const current = tabs.indexOf(document.activeElement as HTMLButtonElement);
  if (current === -1) return;
  event.preventDefault();
  const next =
    event.key === 'Home'
      ? 0
      : event.key === 'End'
        ? tabs.length - 1
        : (current + (event.key === 'ArrowRight' ? 1 : -1) + tabs.length) % tabs.length;
  tabs[next]?.focus();
};

export const UsageSurface: React.FC<{
  projectId: string;
  onStartTerminalLogin?: (provider: string, profile: string) => void;
  onOpenProviderTerminal?: (provider: string, profile: string) => void;
}> = ({ projectId, onStartTerminalLogin, onOpenProviderTerminal }) => {
  const { t, i18n } = useTranslation();
  const [accounts, setAccounts] = useState<ProviderAccount[]>([]);
  const [canControl, setCanControl] = useState(false);
  const [policy, setPolicy] = useState('BALANCED');
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);
  const [error, setError] = useState('');
  const [loadedAt, setLoadedAt] = useState<number | null>(null);
  const [now, setNow] = useState(() => Date.now());
  const [recommend, setRecommend] = useState<RecommendationResult | null>(null);
  const [recommendLoading, setRecommendLoading] = useState(false);
  const [recommendError, setRecommendError] = useState('');
  const [installedProviders, setInstalledProviders] = useState<ProviderInfo[]>([]);
  const [monitorByAccount, setMonitorByAccount] = useState<Record<string, CapacityResourceStatus>>(
    {},
  );
  const [costSummary, setCostSummary] = useState<CostSummary | null>(null);
  const [importingHostSessions, setImportingHostSessions] = useState(false);
  const [hostSessionImportSummary, setHostSessionImportSummary] =
    useState<HostSessionImportSummary | null>(null);
  const [hostSessionImportError, setHostSessionImportError] = useState('');
  const [connectingProvider, setConnectingProvider] = useState<string | null>(null);

  // Area navigation ("Contas e limites | Consumo | Diagnósticos"). The last
  // selection is restored from sessionStorage, like Flow runs history.
  const [activeArea, setActiveArea] = useState<UsageArea>(() =>
    readStoredUsageArea(typeof window === 'undefined' ? null : window.sessionStorage),
  );
  const [pendingManagerRevealId, setPendingManagerRevealId] = useState<string>();
  const selectArea = (area: UsageArea) => {
    setActiveArea(area);
    writeStoredUsageArea(typeof window === 'undefined' ? null : window.sessionStorage, area);
  };

  useEffect(() => {
    const revealArea = (itemId: string) => {
      if (itemId === 'quota-resets') {
        selectArea('resets');
        return;
      }
      if (!managerRevealItemIds.has(itemId)) return;
      setActiveArea('manager');
      writeStoredUsageArea(window.sessionStorage, 'manager');
      setPendingManagerRevealId(itemId);
    };
    const onFeatureReveal = (event: Event) => {
      const detail = (event as CustomEvent<{ itemId?: unknown; projectId?: unknown }>).detail;
      if (detail?.projectId !== projectId || typeof detail.itemId !== 'string') return;
      revealArea(detail.itemId);
    };
    window.addEventListener(FEATURE_REVEAL_REQUEST_EVENT, onFeatureReveal);
    // Opened from another area, this surface mounts after the event was sent.
    const waiting = peekFeatureReveal(projectId, 'resources');
    if (waiting) revealArea(waiting.id);
    return () => window.removeEventListener(FEATURE_REVEAL_REQUEST_EVENT, onFeatureReveal);
  }, [projectId]);

  // Search & Filtering State
  const [search, setSearch] = useState('');
  const [providerFilter, setProviderFilter] = useState('all');
  const [statusFilter, setStatusFilter] = useState<FleetFilterStatus>('all');
  const [railCollapsed, setRailCollapsed] = useState(false);

  // Modals
  const [loginAccount, setLoginAccount] = useState<ProviderAccount | null>(null);
  const [showAddAccount, setShowAddAccount] = useState(false);
  const [addAccountTargetProvider, setAddAccountTargetProvider] = useState<string>('');
  const [showExplain, setShowExplain] = useState(false);

  const loadRecommend = useCallback(async (activePolicy: string) => {
    setRecommendLoading(true);
    setRecommendError('');
    try {
      const result = await nexus.recommendResources(
        { task_kind: 'general', role: 'developer' },
        activePolicy || 'BALANCED',
      );
      setRecommend(result);
    } catch (err) {
      setRecommend(null);
      setRecommendError(err instanceof Error ? err.message : String(err));
    } finally {
      setRecommendLoading(false);
    }
  }, []);

  const loadInstalledProviders = useCallback(async () => {
    try {
      const list = await nexus.listProviderInstallations();
      setInstalledProviders(list || []);
    } catch {
      // Non-blocking
    }
  }, []);

  const loadCostSummary = useCallback(async () => {
    try {
      setCostSummary(await nexus.getCostSummary(7));
    } catch {
      // Cost Intelligence is advisory. Missing evidence must not break quota UX.
      setCostSummary(null);
    }
  }, []);

  // Announce, once per profile, that the credential came from the host CLI
  // login. The link is a convenience, not a silent account switch.
  const announceLinkedAccounts = useCallback(
    (items: ProviderAccount[]) => {
      const storageKey = 'nexus.usage.linkedAccounts';
      let acknowledged: string[] = [];
      try {
        const raw = window.localStorage.getItem(storageKey);
        acknowledged = raw ? asStringArray(JSON.parse(raw)) : [];
      } catch {
        acknowledged = [];
      }
      const known = new Set(acknowledged);
      let changed = false;
      for (const account of items) {
        if (account.auth_source?.origin !== 'host') continue;
        const key = `${account.provider}:${account.profile}`;
        if (known.has(key)) continue;
        known.add(key);
        changed = true;
        toast.info(t('usage.linkedFromHostTitle', 'Conta vinculada do terminal'), {
          description: t('usage.linkedFromHostDescription', {
            provider: account.provider,
            plan: account.auth_source?.plan || '',
            defaultValue:
              'Usamos o login de {{provider}} já existente no seu computador ({{plan}}). Troque de conta em Uso/Contas quando quiser.',
          }),
        });
      }
      if (changed) {
        try {
          window.localStorage.setItem(storageKey, JSON.stringify([...known]));
        } catch {
          /* storage unavailable: the badge still explains the state */
        }
      }
    },
    [t],
  );

  const applyPayload = useCallback(
    (
      data: { accounts?: ProviderAccount[]; policy?: string; can_control?: boolean },
      options?: { recommend?: boolean },
    ) => {
      const nextAccounts = asArray<ProviderAccount>(data.accounts);
      const nextPolicy = data.policy || 'BALANCED';
      setAccounts(nextAccounts);
      setCanControl(data.can_control === true);
      announceLinkedAccounts(nextAccounts);
      setPolicy(nextPolicy);
      setLoadedAt(Date.now());
      setNow(Date.now());
      if (options?.recommend !== false) {
        void loadRecommend(nextPolicy);
      }
    },
    [loadRecommend, announceLinkedAccounts],
  );

  const load = useCallback(async () => {
    setLoading(true);
    setError('');
    try {
      applyPayload(await nexus.listResources());
      void loadInstalledProviders();
      void loadCostSummary();
      // Capacity status is advisory: a failure here must never break usage.
      try {
        const status = await nexus.getCapacityStatus();
        const byAccount: Record<string, CapacityResourceStatus> = {};
        for (const res of asArray<CapacityResourceStatus>(status.resources)) {
          const key = `${res.provider}/${res.profile}`;
          const prev = byAccount[key];
          if (!prev || monitorSeverityRank(res.state) > monitorSeverityRank(prev.state)) {
            byAccount[key] = res;
          }
        }
        setMonitorByAccount(byAccount);
      } catch {
        setMonitorByAccount({});
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
      setAccounts([]);
    } finally {
      setLoading(false);
    }
  }, [applyPayload, loadCostSummary, loadInstalledProviders]);

  const softReload = useCallback(async () => {
    if (document.hidden) return;
    try {
      applyPayload(await nexus.listResources(), { recommend: false });
    } catch {
      // Keep last good snapshot
    }
  }, [applyPayload]);

  const refresh = useCallback(
    async (provider?: string, profile?: string) => {
      setRefreshing(true);
      setError('');
      try {
        applyPayload(await nexus.refreshResources(provider, profile));
        void loadInstalledProviders();
        void loadCostSummary();
      } catch (err) {
        setError(err instanceof Error ? err.message : String(err));
      } finally {
        setRefreshing(false);
      }
    },
    [applyPayload, loadCostSummary, loadInstalledProviders],
  );

  useEffect(() => {
    void load();
  }, [load]);

  useVisibilityInterval(() => void softReload(), USAGE_POLL_MS, { refreshOnVisible: true });
  useVisibilityInterval(() => setNow(Date.now()), FRESHNESS_TICK_MS);

  const summary = useMemo(() => summarizeAccounts(accounts), [accounts]);

  const availableProviders = useMemo(() => {
    const set = new Set<string>();
    for (const a of accounts) {
      if (a.provider) set.add(a.provider);
    }
    return Array.from(set).sort();
  }, [accounts]);

  const filteredAccounts = useMemo(() => {
    return filterAccounts(accounts, {
      search,
      provider: providerFilter,
      status: statusFilter,
    });
  }, [accounts, search, providerFilter, statusFilter]);

  const groups = useMemo(() => groupAccountsByProvider(filteredAccounts), [filteredAccounts]);

  const bestLabel = recommend?.recommended
    ? recommend.recommended.account.display_name ||
      `${recommend.recommended.account.provider}:${recommend.recommended.account.profile}`
    : null;

  const unconfiguredClis = useMemo(
    () => installedProvidersWithoutAccounts(installedProviders, accounts),
    [accounts, installedProviders],
  );

  const handleSelectBest = () => {
    if (recommend?.recommended) {
      setSearch(recommend.recommended.account.profile || '');
    }
  };

  const importHostSessions = async () => {
    setImportingHostSessions(true);
    setHostSessionImportError('');
    setHostSessionImportSummary(null);
    try {
      const result = await nexus.importHostSessions();
      setHostSessionImportSummary(summarizeHostSessionImports(asArray(result.results)));
      await load();
    } catch {
      setHostSessionImportError(t('usage.importHostSessionsError'));
    } finally {
      setImportingHostSessions(false);
    }
  };

  const discoverableProviders = useMemo(() => {
    return installedProviders.filter((p) => {
      if (!p.installed || !p.host_session?.available || p.id.toLowerCase() === 'agy') return false;
      const hasAuthAccount = accounts.some(
        (acc) => acc.provider.toLowerCase() === p.id.toLowerCase() && acc.authenticated,
      );
      return !hasAuthAccount;
    });
  }, [installedProviders, accounts]);

  const handleQuickConnect = async (providerId: string) => {
    setConnectingProvider(providerId);
    try {
      const result = await nexus.registerProvider(providerId, providerId);
      const linkedFromHost = result.auth_source?.origin === 'host';
      if (linkedFromHost) {
        toast.success(
          t('usage.quickConnectSuccess', {
            provider: providerId,
            defaultValue: 'Conta de {{provider}} conectada com sucesso!',
          }),
        );
      } else {
        toast.success(t('usage.registerSuccess', 'Perfil registrado com sucesso!'));
      }
      await Promise.all([load(), loadInstalledProviders()]);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : String(err));
    } finally {
      setConnectingProvider(null);
    }
  };

  const handleConnectAll = async () => {
    for (const prov of discoverableProviders) {
      await handleQuickConnect(prov.id);
    }
  };

  return (
    <div className={`nx-surface-scroll ${styles.root}`} data-feature-tour-scope>
      <div className="nx-page-header">
        <div>
          <span className="nx-eyebrow">{t('surfaces.resourcesEyebrow')}</span>
          <h1>{t('surfaces.resourcesTitle')}</h1>
          <p>{t('surfaces.resourcesIntro')}</p>
        </div>
        <div className={styles.headerActions}>
          {loadedAt ? (
            <small className={styles.loadedAt}>
              {t('usage.loadedAt', 'Atualizado')}: {formatLocaleTime(loadedAt, i18n.language)}
            </small>
          ) : null}
          {activeArea === 'accounts' || activeArea === 'manager' ? (
            <>
              <Button
                size="sm"
                tone="default"
                disabled={loading || refreshing || importingHostSessions}
                data-testid="usage-import-host-sessions"
                onClick={() => void importHostSessions()}
              >
                <KeyRound size={13} aria-hidden="true" />
                {importingHostSessions
                  ? t('usage.importHostSessionsLoading')
                  : t('usage.importHostSessions')}
              </Button>
              <Button
                size="sm"
                tone="brand"
                disabled={loading || refreshing}
                onClick={() => setShowAddAccount(true)}
              >
                <Plus size={13} />
                {t('usage.addAccount', 'Adicionar conta')}
              </Button>
              <Button
                size="sm"
                tone="default"
                disabled={loading || refreshing}
                onClick={() => void refresh()}
              >
                <RefreshCw size={13} className={refreshing ? 'nx-spin' : ''} />
                {refreshing
                  ? t('usage.refreshing', 'Atualizando…')
                  : t('usage.refresh', 'Atualizar cota')}
              </Button>
            </>
          ) : null}
        </div>
      </div>

      {installedProviders.some((provider) => provider.installed) ? (
        <p className={styles.sessionImportHint}>{t('usage.importHostSessionsDescription')}</p>
      ) : null}
      {hostSessionImportSummary ? (
        <p className={styles.sessionImportStatus} role="status" aria-live="polite">
          {t('usage.importHostSessionsResult', hostSessionImportSummary)}
        </p>
      ) : null}

      {discoverableProviders.length > 0 ? (
        <div data-tour="usage-provider-discovery" data-feature-tour-scope>
          <HostSessionsDiscovery
            providers={discoverableProviders}
            connectingProvider={connectingProvider}
            onConnect={(id) => void handleQuickConnect(id)}
            onConnectAll={() => void handleConnectAll()}
          />
        </div>
      ) : null}
      <FeatureTour projectId={projectId} surface="resources" compact />
      {hostSessionImportError ? (
        <p className="nx-inline-error" role="alert">
          {hostSessionImportError}
        </p>
      ) : null}

      {error ? <div className="nx-inline-error">{error}</div> : null}
      {loading ? <Spinner label={t('resources.loading')} /> : null}

      <div
        className={styles.areaTabs}
        role="tablist"
        aria-label={t('usage.areasLabel', 'Áreas de uso')}
        onKeyDown={handleAreaTabKeyDown}
      >
        {areaTabs.map(({ id, labelKey, Icon }) => (
          <button
            key={id}
            type="button"
            role="tab"
            id={`usage-tab-${id}`}
            aria-selected={activeArea === id}
            aria-controls={`usage-panel-${id}`}
            tabIndex={activeArea === id ? 0 : -1}
            data-active={activeArea === id ? 'true' : 'false'}
            onClick={() => selectArea(id)}
          >
            <Icon size={13} aria-hidden="true" />
            {id === 'manager' ? <span data-tour="usage-manager">{t(labelKey)}</span> : t(labelKey)}
          </button>
        ))}
      </div>

      <div
        role="tabpanel"
        id={`usage-panel-${activeArea}`}
        aria-labelledby={`usage-tab-${activeArea}`}
        tabIndex={0}
        className={styles.areaPanel}
      >
        {activeArea === 'accounts' ? (
          <>
            {!loading && unconfiguredClis.length > 0 ? (
              <div className={styles.detectedBanner}>
                <div className={styles.detectedCopy}>
                  <strong>
                    <Cpu size={15} color="var(--nx-accent)" />
                    {t('usage.installedCliTitle', 'Provedores CLI detectados no sistema')}
                  </strong>
                  <span>{t('usage.installedCliSubtitle')}</span>
                  <div className={styles.detectedChips}>
                    {unconfiguredClis.map((provider) => (
                      <span key={provider.id} className={styles.detectedChip}>
                        {provider.id} ({provider.version || 'instalado'})
                      </span>
                    ))}
                  </div>
                </div>
                <Button
                  size="sm"
                  tone="brand"
                  onClick={() => {
                    setAddAccountTargetProvider(
                      unconfiguredClis.length === 1 ? unconfiguredClis[0].id : '',
                    );
                    setShowAddAccount(true);
                  }}
                >
                  <Plus size={13} />
                  {t('usage.addAccount', 'Registrar')}
                </Button>
              </div>
            ) : null}

            {!loading && accounts.length === 0 && unconfiguredClis.length === 0 ? (
              <EmptyState
                icon={<Gauge size={20} />}
                title={t('resources.empty')}
                hint={t('resources.emptyHint')}
                action={
                  <Button tone="brand" onClick={() => setShowAddAccount(true)}>
                    <Plus size={14} />
                    {t('usage.addAccount', 'Adicionar conta')}
                  </Button>
                }
              />
            ) : null}

            {!loading && accounts.length > 0 ? (
              <UsageSummaryStrip
                summary={summary}
                bestLabel={bestLabel}
                activeStatusFilter={statusFilter}
                onSelectStatusFilter={setStatusFilter}
                onSelectBest={handleSelectBest}
              />
            ) : null}

            {!loading && accounts.length > 0 ? <UsageBalancingPanel /> : null}

            {!loading && accounts.length > 0 ? (
              <>
                <div className={styles.toolbar}>
                  <div className={styles.searchWrap}>
                    <SearchInput
                      value={search}
                      onChange={setSearch}
                      placeholder={t('usage.searchPlaceholder')}
                    />
                  </div>

                  <div
                    className={styles.filterPills}
                    role="group"
                    aria-label="Filtro de provedores"
                  >
                    <button
                      type="button"
                      className={styles.filterPill}
                      data-active={providerFilter === 'all'}
                      onClick={() => setProviderFilter('all')}
                    >
                      {t('usage.filterProviderAll', 'Todos provedores')} ({accounts.length})
                    </button>
                    {availableProviders.map((prov) => {
                      const count = accounts.filter((a) => a.provider === prov).length;
                      return (
                        <button
                          key={prov}
                          type="button"
                          className={styles.filterPill}
                          data-active={providerFilter === prov}
                          onClick={() => setProviderFilter(providerFilter === prov ? 'all' : prov)}
                        >
                          {prov.toUpperCase()} ({count})
                        </button>
                      );
                    })}
                  </div>

                  <Button
                    size="sm"
                    tone="default"
                    onClick={() => setRailCollapsed((prev) => !prev)}
                    title={t('usage.toggleSidebar', 'Alternar scheduler')}
                  >
                    {railCollapsed ? <PanelRightOpen size={14} /> : <PanelRightClose size={14} />}
                    {railCollapsed ? 'Scheduler' : null}
                  </Button>
                </div>

                <div className={styles.layout} data-rail-collapsed={railCollapsed}>
                  <div className={styles.main}>
                    {groups.length === 0 ? (
                      <EmptyState
                        icon={<Search size={20} />}
                        title={t('common.noResults', 'Nenhuma conta encontrada')}
                        hint="Nenhum provedor corresponde aos filtros selecionados."
                        action={
                          <Button
                            size="sm"
                            onClick={() => {
                              setSearch('');
                              setProviderFilter('all');
                              setStatusFilter('all');
                            }}
                          >
                            Limpar filtros
                          </Button>
                        }
                      />
                    ) : null}

                    <div className={styles.fleet} data-tour="usage-observed-windows">
                      {groups.map((group) => (
                        <section key={group.provider} className={styles.providerGroup}>
                          <h2 className={styles.providerHeading}>
                            <span>{group.provider}</span>
                            <small>
                              {t('resources.accountCount', { count: group.accounts.length })}
                            </small>
                          </h2>
                          <div className={styles.accountGrid}>
                            {group.accounts.map((account) => (
                              <UsageAccountCard
                                key={account.id}
                                account={account}
                                canControl={canControl}
                                now={now}
                                isRecommended={
                                  recommend?.recommended?.account?.id === account.id ||
                                  (recommend?.recommended?.account?.provider === account.provider &&
                                    recommend?.recommended?.account?.profile === account.profile)
                                }
                                monitorState={
                                  monitorByAccount[`${account.provider}/${account.profile}`] || null
                                }
                                onRefreshNeeded={() => refresh(account.provider, account.profile)}
                                onCapacityChange={() => void load()}
                                onRequestLogin={(acc) => setLoginAccount(acc)}
                                onOpenTerminal={onOpenProviderTerminal}
                                onRequestExplain={() => setShowExplain(true)}
                                onAddProfile={(prov) => {
                                  setAddAccountTargetProvider(prov);
                                  setShowAddAccount(true);
                                }}
                              />
                            ))}
                          </div>
                        </section>
                      ))}
                    </div>
                  </div>

                  {!railCollapsed && (
                    <aside className={styles.rail}>
                      <UsageRecommendRail
                        loading={recommendLoading}
                        result={recommend}
                        error={recommendError}
                        onRequestExplain={() => setShowExplain(true)}
                        onOpenTerminal={onOpenProviderTerminal}
                      />
                      <UsagePolicyPanel policy={policy} />
                    </aside>
                  )}
                </div>
              </>
            ) : null}
          </>
        ) : null}

        {activeArea === 'resets' ? (
          <section data-tour="quota-resets">
            <ResetPanel />
          </section>
        ) : null}
        {activeArea === 'manager' && !loading ? (
          <ManagerAccountsPanel
            accounts={accounts}
            now={now}
            onRegister={() => setShowAddAccount(true)}
            executivePortalHref="/manager"
            pendingFeatureRevealId={pendingManagerRevealId}
            onFeatureRevealHandled={() => setPendingManagerRevealId(undefined)}
          />
        ) : null}

        {activeArea === 'consumption' && !loading ? (
          <>
            <CostSummaryStrip summary={costSummary} />
            <ConsumptionAnalyticsPanel />
            <ConsumptionBreakdownPanel />
          </>
        ) : null}

        {activeArea === 'diagnostics' && !loading ? (
          <div data-tour="usage-diagnostics">
            <UsageDiagnosticsPanel
              accounts={accounts}
              monitorByAccount={monitorByAccount}
              unconfiguredProviders={unconfiguredClis}
              now={now}
              onRefreshAccount={(provider, profile) => void refresh(provider, profile)}
              onRequestLogin={(account) => setLoginAccount(account)}
              onOpenProviderTerminal={onOpenProviderTerminal}
              onRegisterProvider={(provider) => {
                setAddAccountTargetProvider(provider);
                setShowAddAccount(true);
              }}
            />
          </div>
        ) : null}
      </div>

      <AccountLoginModal
        account={loginAccount}
        isOpen={Boolean(loginAccount)}
        onClose={() => setLoginAccount(null)}
        onStartTerminalLogin={onStartTerminalLogin}
        onLoginSuccess={async () => {
          await refresh();
        }}
      />

      <RegisterProviderModal
        isOpen={showAddAccount}
        initialProvider={addAccountTargetProvider}
        onClose={() => {
          setShowAddAccount(false);
          setAddAccountTargetProvider('');
        }}
        onRegistered={async (prov, name) => {
          // Use the fresh server response rather than the stale render closure.
          try {
            const latest = await nexus.listResources();
            applyPayload(latest);
            void loadInstalledProviders();
            const newlyAdded = (latest.accounts || []).find(
              (a) => a.provider === prov && a.profile === name,
            );
            if (newlyAdded && !newlyAdded.authenticated) setLoginAccount(newlyAdded);
          } catch {
            setError(
              'Conta registrada, mas ainda não foi possível consultar o estado do login. Atualize a lista para continuar.',
            );
          }
        }}
      />

      <SchedulerExplainModal
        isOpen={showExplain}
        onClose={() => setShowExplain(false)}
        result={recommend}
        policy={policy}
      />
    </div>
  );
};
