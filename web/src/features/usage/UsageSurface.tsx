import React, { useEffect, useState } from 'react';
import { Plus, RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, InlineAlert, Spinner } from '../../design-system';
import { formatLocaleTime } from '../../lib/localeDate';
import { nexus } from '../../nexus/api';
import type { ProviderAccount } from '../../types';
import { FeatureTour } from '../work';
import { FEATURE_REVEAL_REQUEST_EVENT, peekFeatureReveal } from '../work/featureReveal';
import { AccountLoginModal } from './AccountLoginModal';
import { AccountsArea } from './AccountsArea';
import { ConsumptionAnalyticsPanel } from './ConsumptionAnalyticsPanel';
import { ConsumptionBreakdownPanel } from './ConsumptionBreakdownPanel';
import { CostSummaryStrip } from './CostSummaryStrip';
import { HostAccountsSection } from './HostAccountsSection';
import { ManagerAccountsPanel } from './ManagerAccountsPanel';
import { RegisterProviderModal } from './RegisterProviderModal';
import { ResetPanel } from './ResetPanel';
import { SchedulerExplainModal } from './SchedulerExplainModal';
import { UsageAreaTabs } from './UsageAreaTabs';
import { UsageDiagnosticsPanel } from './UsageDiagnosticsPanel';
import { useAccountsData } from './useAccountsData';
import {
  installedProvidersWithoutAccounts,
  readStoredUsageArea,
  writeStoredUsageArea,
  type UsageArea,
} from './usageModel';
import styles from './UsageSurface.module.scss';

/** Which area holds the target of each announcement about accounts. */
const REVEAL_AREA: Record<string, UsageArea> = {
  'usage-observed-windows': 'accounts',
  'usage-monitoring-policy': 'accounts',
  'account-balancing-panel': 'accounts',
  'provider-host-session-connect': 'accounts',
  'quota-resets': 'resets',
  'manager-executive-portal': 'manager',
  'manager-manual-subscriptions': 'manager',
  'manager-allocation-history': 'manager',
  'usage-manager-report-coverage': 'manager',
};

export const UsageSurface: React.FC<{
  projectId: string;
  onStartTerminalLogin?: (provider: string, profile: string) => void;
  onOpenProviderTerminal?: (provider: string, profile: string) => void;
}> = ({ projectId, onStartTerminalLogin, onOpenProviderTerminal }) => {
  const { t, i18n } = useTranslation();
  const data = useAccountsData();
  const { accounts, loading, refreshing, error, loadedAt, now, installedProviders } = data;
  // A reload keeps the page: only the first read has nothing to show yet.
  const ready = !loading || loadedAt !== null;
  const [activeArea, setActiveArea] = useState<UsageArea>(() =>
    readStoredUsageArea(typeof window === 'undefined' ? null : window.sessionStorage),
  );
  const [pendingManagerRevealId, setPendingManagerRevealId] = useState<string>();
  const [loginAccount, setLoginAccount] = useState<ProviderAccount | null>(null);
  // Null while closed; an empty provider lets the person choose.
  const [registering, setRegistering] = useState<string | null>(null);
  const [showExplain, setShowExplain] = useState(false);

  const selectArea = (area: UsageArea) => {
    setActiveArea(area);
    writeStoredUsageArea(typeof window === 'undefined' ? null : window.sessionStorage, area);
  };

  useEffect(() => {
    const revealArea = (itemId: string) => {
      const area = REVEAL_AREA[itemId];
      if (!area) return;
      selectArea(area);
      if (area === 'manager') setPendingManagerRevealId(itemId);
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

  const onRegistered = async (provider: string, profile: string) => {
    // Use the fresh server response rather than the stale render closure.
    try {
      const latest = await nexus.listResources();
      data.applyPayload(latest);
      void data.loadInstalledProviders();
      const added = (latest.accounts || []).find(
        (item) => item.provider === provider && item.profile === profile,
      );
      if (added && !added.authenticated) setLoginAccount(added);
    } catch {
      data.setError(t('usage.registeredUnverified'));
    }
  };

  return (
    <div className="nx-surface-scroll">
      <div className={styles.page} data-feature-tour-scope>
        <h1 className="nx-sr-only">{t('nav.resources')}</h1>
        <div className={styles.bar}>
          <UsageAreaTabs active={activeArea} onSelect={selectArea} />
          {activeArea === 'accounts' || activeArea === 'manager' ? (
            <div className={styles.tools}>
              {loadedAt ? (
                <small className={styles.muted}>
                  {t('usage.readAt', { time: formatLocaleTime(loadedAt, i18n.language) })}
                </small>
              ) : null}
              <Button disabled={loading || refreshing} onClick={() => void data.refresh()}>
                <RefreshCw size={14} aria-hidden="true" className={refreshing ? 'nx-spin' : ''} />
                {refreshing ? t('usage.refreshing') : t('usage.refresh')}
              </Button>
              <Button tone="brand" disabled={loading} onClick={() => setRegistering('')}>
                <Plus size={14} aria-hidden="true" /> {t('usage.addAccount')}
              </Button>
            </div>
          ) : null}
        </div>

        {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
        {ready ? null : <Spinner label={t('resources.loading')} />}

        <div
          role="tabpanel"
          id={`usage-panel-${activeArea}`}
          aria-labelledby={`usage-tab-${activeArea}`}
          tabIndex={0}
          className={styles.panel}
        >
          {activeArea === 'accounts' && ready ? (
            <>
              {/* A failed read is not an empty list. */}
              {error && accounts.length === 0 ? null : (
                <AccountsArea
                  data={data}
                  onExplain={() => setShowExplain(true)}
                  onAddAccount={() => setRegistering('')}
                  onRefreshNeeded={(account) => data.refresh(account.provider, account.profile)}
                  onCapacityChange={() => void data.load()}
                  onRequestLogin={setLoginAccount}
                  onOpenTerminal={onOpenProviderTerminal}
                  onAddProfile={setRegistering}
                />
              )}
              <HostAccountsSection
                providers={installedProviders}
                accounts={accounts}
                onReload={() => Promise.all([data.load(), data.loadInstalledProviders()])}
                onRegister={setRegistering}
              />
            </>
          ) : null}

          {activeArea === 'resets' ? (
            <section data-tour="quota-resets">
              <ResetPanel />
            </section>
          ) : null}

          {activeArea === 'manager' && ready ? (
            <ManagerAccountsPanel
              accounts={accounts}
              now={now}
              onRegister={() => setRegistering('')}
              executivePortalHref="/manager"
              pendingFeatureRevealId={pendingManagerRevealId}
              onFeatureRevealHandled={() => setPendingManagerRevealId(undefined)}
            />
          ) : null}

          {activeArea === 'consumption' && ready ? (
            <>
              <CostSummaryStrip summary={data.costSummary} />
              <ConsumptionAnalyticsPanel />
              <ConsumptionBreakdownPanel />
            </>
          ) : null}

          {activeArea === 'diagnostics' && ready ? (
            <div data-tour="usage-diagnostics">
              <UsageDiagnosticsPanel
                accounts={accounts}
                monitorByAccount={data.monitorByAccount}
                unconfiguredProviders={installedProvidersWithoutAccounts(
                  installedProviders,
                  accounts,
                )}
                now={now}
                onRefreshAccount={(provider, profile) => void data.refresh(provider, profile)}
                onRequestLogin={setLoginAccount}
                onOpenProviderTerminal={onOpenProviderTerminal}
                onRegisterProvider={setRegistering}
              />
            </div>
          ) : null}
        </div>
        <FeatureTour projectId={projectId} surface="resources" compact />
      </div>

      <AccountLoginModal
        account={loginAccount}
        isOpen={Boolean(loginAccount)}
        onClose={() => setLoginAccount(null)}
        onStartTerminalLogin={onStartTerminalLogin}
        onLoginSuccess={() => data.refresh()}
      />
      <RegisterProviderModal
        isOpen={registering !== null}
        initialProvider={registering ?? ''}
        onClose={() => setRegistering(null)}
        onRegistered={onRegistered}
      />
      <SchedulerExplainModal
        isOpen={showExplain}
        onClose={() => setShowExplain(false)}
        result={data.recommend}
        policy={data.policy}
      />
    </div>
  );
};
