import { useCallback, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import { asArray, asStringArray } from '../../lib/safeArray';
import { useVisibilityInterval } from '../../lib/useVisibilityInterval';
import { nexus } from '../../nexus/api';
import type {
  CapacityResourceStatus,
  CostSummary,
  ProviderAccount,
  ProviderInfo,
  RecommendationResult,
} from '../../types';
import { FRESHNESS_TICK_MS, USAGE_POLL_MS } from './usageRefresh';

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

/** Accounts, limits and the advice around them, as the server last reported. */
export function useAccountsData() {
  const { t } = useTranslation();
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

  const loadRecommend = useCallback(async (activePolicy: string, quiet = false) => {
    if (!quiet) {
      setRecommendLoading(true);
      setRecommendError('');
    }
    try {
      const result = await nexus.recommendResources(
        { task_kind: 'general', role: 'developer' },
        activePolicy || 'BALANCED',
      );
      setRecommend(result);
    } catch (err) {
      // A failed background reload keeps the last order on screen.
      if (quiet) return;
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
        toast.info(t('usage.linkedFromHostTitle'), {
          description: t('usage.linkedFromHostDescription', {
            provider: account.provider,
            plan: account.auth_source?.plan || '',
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
      options?: { quiet?: boolean },
    ) => {
      const nextAccounts = asArray<ProviderAccount>(data.accounts);
      const nextPolicy = data.policy || 'BALANCED';
      setAccounts(nextAccounts);
      setCanControl(data.can_control === true);
      announceLinkedAccounts(nextAccounts);
      setPolicy(nextPolicy);
      setLoadedAt(Date.now());
      setNow(Date.now());
      void loadRecommend(nextPolicy, options?.quiet);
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
      applyPayload(await nexus.listResources(), { quiet: true });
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

  return {
    accounts,
    canControl,
    policy,
    loading,
    refreshing,
    error,
    loadedAt,
    now,
    recommend,
    recommendLoading,
    recommendError,
    installedProviders,
    monitorByAccount,
    costSummary,
    load,
    refresh,
    applyPayload,
    loadInstalledProviders,
    setError,
  };
}
