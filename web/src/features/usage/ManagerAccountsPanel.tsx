import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, ContextDrawer, Input, Progress, Select } from '../../design-system';
import type { ManagerAssignment, ManagerWindowMetric } from '../../types';
import type { ManagerProviderResource } from '../../typeDefs/usage';
import { nexus } from '../../nexus/api';
import { ManagerReportsPanel } from './ManagerReportsPanel';
import {
  formatMonthlyCost,
  normalizeManagerSearch,
  parseMonthlyCost,
  subscriptionCurrencies,
} from './managerReportModel';
import { AccountUsageHistory } from './AccountUsageHistory';
import { ManagerHistoryPanel } from './ManagerHistoryPanel';
import { ManagerManualSubscriptions } from './ManagerManualSubscriptions';
import {
  managerMetric,
  managerRows,
  managerSync,
  rebaseManagerDraft,
  managerScope,
  managerWindows,
  type ManagerObservedWindow,
} from './managerAccountsModel';
import { isRateLimitedStatus, quotaReadAt } from './usageModel';
import { useWindowKindLabel } from './useWindowKindLabel';
import { managerReadOnce } from './managerReadRequests';
import { ManagerAccountsTable } from './ManagerAccountsTable';
import { ManagerAccountsToolbar } from './ManagerAccountsToolbar';
import { PaceTrack, useManagerFormat } from './ManagerCharts';
import { ManagerPaceLegend } from './ManagerPaceLegend';
import {
  filterAccounts,
  limitGroup,
  paceAccounts,
  sortAccounts,
  windowAttention,
  type AccountsFilter,
} from './managerPaceModel';
import { useAccountsView } from './managerPreferences';
import styles from './ManagerAccountsPanel.module.scss';

type ManagerAccountFilter = AccountsFilter;

interface Props {
  accounts: ManagerProviderResource[];
  now: number;
  active?: boolean;
  initialFilter?: ManagerAccountFilter;
  initialFocusedAccountId?: string;
  onFilterChange?: (filter: ManagerAccountFilter) => void;
  onRegister?: () => void;
  onRefreshAccounts?: () => void;
  /** Entry link to the standalone Manager page; omitted inside that page. */
  executivePortalHref?: string;
  pendingFeatureRevealId?: string;
  onFeatureRevealHandled?: () => void;
  /** Inside the Manager page: other areas own the summary, reports and history,
   * and every verdict comes from the pace model. */
  portal?: boolean;
  /** Declared amounts and renewal dates. Hiding them never erases them. */
  showCosts?: boolean;
  onAssignmentSaved?: () => void;
  /** Changes when the person asks for a new reading. */
  refresh?: number;
}

type Edit = {
  account: ManagerProviderResource;
  assignment: ManagerAssignment;
  windows: ManagerObservedWindow[];
};

const emptyAssignment = (scope: string): ManagerAssignment => ({
  scope_key: scope,
  ownership: 'unknown',
  assigned_to: '',
  team: '',
  plan_label: '',
  revision: 0,
  updated_at: '',
  target_percent: null,
});

// A row shows at most this many quota windows inline. The rest stay behind an
// explicit "+N" disclosure so a dense table stays scannable; the drawer always
// carries the complete set.
const INLINE_WINDOWS = 2;

type Tone = 'ok' | 'warning' | 'risk' | 'unknown';

type ManagerErrorKey =
  | 'usage.managerForbidden'
  | 'usage.managerConflict'
  | 'usage.managerUnavailable'
  | 'usage.managerRequestFailed'
  | 'usage.managerNetworkFailure';

function managerErrorKey(error: unknown): ManagerErrorKey {
  if (typeof error === 'object' && error !== null && 'status' in error) {
    const status = (error as { status?: unknown }).status;
    if (status === 403) return 'usage.managerForbidden';
    if (status === 409) return 'usage.managerConflict';
    if (typeof status === 'number' && status >= 500) return 'usage.managerUnavailable';
    if (typeof status === 'number' && status >= 400) return 'usage.managerRequestFailed';
  }
  return 'usage.managerNetworkFailure';
}

function isRevisionConflict(error: unknown): boolean {
  if (typeof error !== 'object' || error === null || !('status' in error)) return false;
  return (error as { status?: unknown }).status === 409;
}

const toneFor = (usedPercent: number, target?: number | null): Tone => {
  const threshold = target ?? 90;
  if (usedPercent >= 100) return 'risk';
  if (usedPercent >= threshold) return 'risk';
  if (usedPercent >= threshold - 20) return 'warning';
  return 'ok';
};

/**
 * Manager account inventory.
 *
 * Presentation follows a fixed-height app shell: KPI strip, one sticky toolbar,
 * and a scrolling table region. The previous layout let the document grow to
 * ~2100px inside a shell that pins `body{overflow:hidden}`, so the page could
 * not scroll at all. Here only the table scrolls.
 *
 * Editing moved into a right-side drawer: an inline form used to push the table
 * down and lose the user's place.
 */
export function ManagerAccountsPanel({
  accounts,
  now,
  active = true,
  initialFilter = 'all',
  initialFocusedAccountId = '',
  onFilterChange,
  onRegister,
  onRefreshAccounts,
  executivePortalHref,
  pendingFeatureRevealId,
  onFeatureRevealHandled,
  portal = false,
  showCosts = true,
  onAssignmentSaved,
  refresh,
}: Props) {
  const { t, i18n } = useTranslation();
  const [focusedAccountId, setFocusedAccountId] = useState(initialFocusedAccountId);
  const [showReports, setShowReports] = useState(false);
  const [showHistory, setShowHistory] = useState(false);
  const [showManual, setShowManual] = useState(false);
  const [assignments, setAssignments] = useState<ManagerAssignment[]>([]);
  const [metrics, setMetrics] = useState<ManagerWindowMetric[]>([]);
  const [metricsUnavailable, setMetricsUnavailable] = useState(false);
  const [metricsRecovered, setMetricsRecovered] = useState(false);
  const metricsFailed = useRef(false);
  const [syncUnavailable, setSyncUnavailable] = useState(false);
  const [target, setTarget] = useState('');
  const [monthlyCost, setMonthlyCost] = useState('');
  const [currency, setCurrency] = useState('BRL');
  const [renewalDate, setRenewalDate] = useState('');
  const [query, setQuery] = useState('');
  const [filter, setFilter] = useState<ManagerAccountFilter>(initialFilter);
  const [view, setView] = useAccountsView();
  const [provider, setProvider] = useState('');
  const [team, setTeam] = useState('');
  const [edit, setEdit] = useState<Edit>();
  const reloadInFlight = useRef(false);
  const [conflict, setConflict] = useState<ManagerAssignment>();
  const [expanded, setExpanded] = useState<string>('');
  const [busy, setBusy] = useState(false);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');
  useEffect(() => {
    if (!pendingFeatureRevealId) return;
    if (pendingFeatureRevealId === 'usage-manager-report-coverage') setShowReports(true);
    if (pendingFeatureRevealId === 'manager-manual-subscriptions') setShowManual(true);
    if (pendingFeatureRevealId === 'manager-allocation-history') setShowHistory(true);
    onFeatureRevealHandled?.();
  }, [onFeatureRevealHandled, pendingFeatureRevealId]);

  useEffect(() => {
    setFilter(initialFilter);
  }, [initialFilter]);

  useEffect(() => {
    setFocusedAccountId(initialFocusedAccountId);
  }, [initialFocusedAccountId]);

  const reload = useCallback(async () => {
    if (reloadInFlight.current) return;
    reloadInFlight.current = true;
    setError('');
    setBusy(true);
    try {
      setAssignments(
        await managerReadOnce('manager.assignments', () => nexus.listManagerAssignments()),
      );
      setLoaded(true);
      setSyncUnavailable(false);
    } catch (err) {
      setLoaded(false);
      setAssignments([]);
      setError(t(managerErrorKey(err)));
    } finally {
      reloadInFlight.current = false;
      setBusy(false);
    }
  }, [t]);

  useEffect(() => {
    if (!active) return;
    void reload();
  }, [active, refresh, reload]);

  useEffect(() => {
    if (!active || busy) return;
    let mounted = true;
    let pending = false;
    const synchronize = async () => {
      if (document.hidden || pending || reloadInFlight.current) return;
      pending = true;
      try {
        const latest = await managerReadOnce('manager.assignments', () =>
          nexus.listManagerAssignments(),
        );
        if (mounted) {
          const sync = managerSync(latest, edit?.assignment);
          setAssignments(sync.assignments);
          setLoaded(true);
          setSyncUnavailable(false);
          setConflict(sync.conflict);
          if (sync.removed) setError(t('usage.managerConflictRemoved'));
          else setError('');
        }
      } catch {
        if (mounted) setSyncUnavailable(true);
      } finally {
        pending = false;
      }
    };
    const onVisibilityChange = () => {
      if (!document.hidden) void synchronize();
    };
    document.addEventListener('visibilitychange', onVisibilityChange);
    const timer = window.setInterval(() => void synchronize(), 60_000);
    return () => {
      mounted = false;
      window.clearInterval(timer);
      document.removeEventListener('visibilitychange', onVisibilityChange);
    };
  }, [active, busy, edit, loaded, t]);

  useEffect(() => {
    if (!active) return;
    let mounted = true;
    let pending = false;
    const loadMetrics = async () => {
      if (document.hidden || pending) return;
      pending = true;
      try {
        const result = await managerReadOnce('manager.metrics', () => nexus.listManagerMetrics());
        if (mounted) {
          setMetrics(result);
          setMetricsUnavailable(false);
          if (metricsFailed.current) {
            metricsFailed.current = false;
            setMetricsRecovered(true);
          }
        }
      } catch {
        if (mounted) {
          metricsFailed.current = true;
          setMetricsUnavailable(true);
          setMetricsRecovered(false);
        }
      } finally {
        pending = false;
      }
    };
    void loadMetrics();
    const onVisibilityChange = () => {
      if (!document.hidden) void loadMetrics();
    };
    document.addEventListener('visibilitychange', onVisibilityChange);
    const timer = window.setInterval(() => void loadMetrics(), 60_000);
    return () => {
      mounted = false;
      window.clearInterval(timer);
      document.removeEventListener('visibilitychange', onVisibilityChange);
    };
  }, [active]);

  // The recovery notice is a status, not a permanent banner: it clears itself
  // after a few seconds so the next failure is still noticeable.
  useEffect(() => {
    if (!metricsRecovered) return;
    const timer = window.setTimeout(() => setMetricsRecovered(false), 6000);
    return () => window.clearTimeout(timer);
  }, [metricsRecovered]);

  const rows = useMemo(() => managerRows(accounts, assignments, now), [accounts, assignments, now]);
  const paced = useMemo(() => (portal ? paceAccounts(rows, now) : []), [now, portal, rows]);
  const verdicts = useMemo(() => new Map(paced.map((item) => [item.id, item])), [paced]);
  const assigned = rows.filter((row) => row.assignment?.assigned_to).length;
  const people = new Set(rows.map((row) => row.assignment?.assigned_to).filter(Boolean)).size;
  const accountLimited = (account: ManagerProviderResource) =>
    account.rate_limited || isRateLimitedStatus(account.quota_view?.status);
  const atRisk = (
    account: ManagerProviderResource,
    assignment: ManagerAssignment | undefined,
    windows = managerWindows(account, now),
  ) => {
    return (
      accountLimited(account) ||
      windows.some((window) => {
        if (window.limited) return true;
        if (window.remaining === null) return false;
        const metric = managerMetric(
          metrics,
          account,
          window.group,
          window.kind,
          window.reset,
          now,
        );
        return (
          100 - window.remaining >= (assignment?.target_percent ?? 90) ||
          (metric?.forecast?.projected_used_at_reset ?? 0) >= 100
        );
      })
    );
  };
  const isUnknown = (account: ManagerProviderResource, windows: ManagerObservedWindow[]) => {
    return !windows.some((window) => window.unlimited || window.remaining !== null);
  };
  const riskCount = rows.filter(({ account, assignment, windows }) =>
    atRisk(account, assignment, windows),
  ).length;
  const unknownCount = rows.filter(({ account, windows }) => isUnknown(account, windows)).length;
  const connectedCount = rows.filter(({ account }) => account.authenticated).length;

  // An alias of a merged account resolves to the row that represents it.
  const linkedAccount = accounts.find((account) => account.id === focusedAccountId);
  const focusedAccount = focusedAccountId
    ? (
        rows.find(({ account }) => account.id === focusedAccountId) ??
        (linkedAccount && managerScope(linkedAccount)
          ? rows.find(({ scope }) => scope === managerScope(linkedAccount))
          : undefined)
      )?.account
    : undefined;

  const search = normalizeManagerSearch(query);
  const matchesSearch = ({ account, assignment }: (typeof rows)[number]) =>
    normalizeManagerSearch(
      [
        account.display_name,
        account.provider,
        account.profile,
        assignment?.assigned_to,
        assignment?.team,
        assignment?.plan_label,
      ]
        .filter(Boolean)
        .join(' '),
    ).includes(search);
  const visible = rows.filter(
    (row) =>
      (!focusedAccount || row.account.id === focusedAccount.id) &&
      (filter !== 'unassigned' || !row.assignment?.assigned_to) &&
      (filter !== 'risk' || atRisk(row.account, row.assignment, row.windows)) &&
      (filter !== 'unknown' || isUnknown(row.account, row.windows)) &&
      matchesSearch(row),
  );

  // Manager page only: the counters show what each situation would list, so
  // they follow the search and the two lists but not the situation itself.
  const unique = (values: string[]) =>
    [...new Set(values.filter(Boolean))].sort((a, b) => a.localeCompare(b));
  const teamOf = (item: (typeof paced)[number]) => item.row.assignment?.team.trim() ?? '';
  const providers = unique(paced.map((item) => item.provider));
  const teams = unique(paced.map(teamOf));
  const searched = paced.filter(
    (item) =>
      (!providers.includes(provider) || item.provider === provider) &&
      (!teams.includes(team) || teamOf(item) === team) &&
      matchesSearch(item.row),
  );
  const listed = sortAccounts(
    filterAccounts(searched, filter).filter(
      (item) => !focusedAccount || item.id === focusedAccount.id,
    ),
    view.sort,
    view.direction,
  );
  const chooseFilter = (next: ManagerAccountFilter) => {
    setFilter(next);
    setFocusedAccountId('');
    onFilterChange?.(next);
  };
  const { when, within } = useManagerFormat();

  const formatter = new Intl.DateTimeFormat(i18n.language, {
    dateStyle: 'short',
    timeStyle: 'short',
  });
  const resetFormatter = new Intl.DateTimeFormat(i18n.language, {
    day: '2-digit',
    month: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  });
  const formatDate = (value?: string) => {
    const parsed = value ? Date.parse(value) : NaN;
    return Number.isFinite(parsed) ? formatter.format(parsed) : '—';
  };
  // Window resets arrive as epoch milliseconds, not ISO strings.
  const formatReset = (value?: number) =>
    typeof value === 'number' && Number.isFinite(value) ? resetFormatter.format(value) : '—';

  const validTarget =
    target === '' || (/^\d+$/.test(target) && Number(target) >= 1 && Number(target) <= 100);
  const percent = (value?: number | null) =>
    value != null && Number.isFinite(value)
      ? new Intl.NumberFormat(i18n.language, { style: 'percent', maximumFractionDigits: 1 }).format(
          value / 100,
        )
      : '—';

  const costMinor = parseMonthlyCost(monthlyCost);
  const validCost =
    costMinor !== undefined &&
    (costMinor === null || subscriptionCurrencies.some((c) => c === currency));
  const openEditor = (
    account: ManagerProviderResource,
    assignment: ManagerAssignment | undefined,
    windows: ManagerObservedWindow[],
  ) => {
    const scope = managerScope(account);
    if (!scope || !account.authenticated) return;
    setTarget(String(assignment?.target_percent ?? ''));
    const subscription = assignment?.subscription;
    setMonthlyCost(
      subscription?.monthly_cost_minor == null
        ? ''
        : (subscription.monthly_cost_minor / 100).toFixed(2),
    );
    setCurrency(subscription?.currency || 'BRL');
    setRenewalDate(subscription?.renewal_date ?? '');
    setEdit({ account, assignment: assignment || emptyAssignment(scope), windows });
    setConflict(undefined);
    setError('');
    setMessage('');
  };

  // A hidden amount cannot be fixed or reviewed here, so it is sent as stored.
  const canSave = loaded && validTarget && (validCost || !showCosts);
  const save = async () => {
    if (!edit || busy || !canSave) return;
    setBusy(true);
    setError('');
    setMessage('');
    try {
      const result = await nexus.saveManagerAssignment(
        edit.account.provider,
        edit.account.profile,
        {
          ...edit.assignment,
          target_percent: target === '' ? null : Number(target),
          subscription: showCosts
            ? {
                monthly_cost_minor: costMinor ?? null,
                currency: costMinor == null ? '' : currency,
                renewal_date: renewalDate,
              }
            : edit.assignment.subscription,
        },
      );
      setAssignments((old) => [
        ...old.filter((item) => item.scope_key !== result.scope_key),
        result,
      ]);
      setEdit(undefined);
      setConflict(undefined);
      setMessage(t('usage.managerSaved'));
      onAssignmentSaved?.();
    } catch (err) {
      if (!isRevisionConflict(err)) {
        setError(t(managerErrorKey(err)));
      } else {
        try {
          const latest = await nexus.listManagerAssignments();
          setAssignments(latest);
          setLoaded(true);
          setSyncUnavailable(false);
          const current = latest.find((item) => item.scope_key === edit.assignment.scope_key);
          if (current) {
            setConflict(current);
            setError('');
          } else {
            setError(t('usage.managerConflictRemoved'));
          }
        } catch {
          setSyncUnavailable(true);
          setError(t('usage.managerConflictReloadFailed'));
        }
      }
    } finally {
      setBusy(false);
    }
  };

  const kindLabel = useWindowKindLabel();
  const windowLabel = (window: { kind: string; label: string }) => {
    if (window.kind.toLowerCase() === 'unknown') {
      return window.label === window.kind ? '' : window.label.replace(/ · unknown$/i, '');
    }
    if (window.kind.toLowerCase() === 'unlimited') {
      return window.label === window.kind ? '' : window.label.replace(/ · unlimited$/i, '');
    }
    // A provider's own label is kept; only the raw code gets a readable name.
    if (!window.label.endsWith(window.kind)) return window.label;
    return `${window.label.slice(0, -window.kind.length)}${kindLabel(window.kind)}`;
  };

  const unmeasuredLabel = (window: { unlimited: boolean; limited: boolean }) => {
    const labels: string[] = [];
    if (window.unlimited) labels.push(t('usage.windowState.unlimited'));
    if (window.limited) labels.push(t('usage.windowState.limited'));
    return labels.join(' · ');
  };

  const renderWindows = (
    account: ManagerProviderResource,
    assignment: ManagerAssignment | undefined,
    windows: ManagerObservedWindow[],
  ) => {
    if (windows.length === 0) {
      return (
        <span className={styles.noData}>
          {t(accountLimited(account) ? 'usage.windowState.limited' : 'usage.managerMissingQuota')}
        </span>
      );
    }
    const key = `${account.provider}:${account.profile}`;
    const isExpanded = expanded === key;
    const shown = isExpanded ? windows : windows.slice(0, INLINE_WINDOWS);
    const hidden = windows.length - shown.length;
    return (
      <div className={styles.windows}>
        {shown.map((window) => {
          const label = windowLabel(window);
          if (window.remaining === null) {
            return (
              <div className={styles.window} key={window.key}>
                {label ? <span className={styles.windowLabel}>{label}</span> : null}
                <span className={`${styles.windowValue} ${styles.windowState}`}>
                  {unmeasuredLabel(window)}
                </span>
              </div>
            );
          }
          const tone = window.limited
            ? 'risk'
            : toneFor(100 - window.remaining, assignment?.target_percent);
          return (
            <div className={styles.window} key={window.key}>
              <span className={styles.windowLabel} title={label}>
                {label}
              </span>
              <span className={styles.track} data-tone={tone}>
                <span style={{ width: `${Math.min(100, Math.max(0, window.remaining))}%` }} />
              </span>
              <span className={styles.windowValue}>{percent(window.remaining)}</span>
              {window.limited ? (
                <span className={`${styles.windowValue} ${styles.windowState}`}>
                  {t('resources.rateLimited')}
                </span>
              ) : null}
            </div>
          );
        })}
        {hidden > 0 || isExpanded ? (
          <button
            type="button"
            className={styles.moreWindows}
            aria-expanded={isExpanded}
            onClick={(event) => {
              event.stopPropagation();
              setExpanded(isExpanded ? '' : key);
            }}
          >
            {isExpanded
              ? t('usage.managerFewerWindows')
              : t('usage.managerMoreWindows', { count: hidden })}
          </button>
        ) : null}
      </div>
    );
  };

  if (showReports) return <ManagerReportsPanel onBack={() => setShowReports(false)} />;
  if (showHistory)
    return <ManagerHistoryPanel accounts={accounts} onBack={() => setShowHistory(false)} />;
  if (showManual)
    return (
      <ManagerManualSubscriptions
        accounts={accounts}
        onBack={() => {
          setShowManual(false);
          void reload();
        }}
      />
    );

  return (
    <section className={styles.root} aria-label={t('usage.managerTitle')}>
      {portal ? null : <h1 className="nx-sr-only">{t('usage.managerTitle')}</h1>}
      {portal ? null : (
        <div className={styles.summary} role="group" aria-label={t('usage.managerSummary')}>
          <div>
            <strong>{rows.length}</strong>
            <small>{t('usage.managerTotal')}</small>
          </div>
          <div>
            <strong>{connectedCount}</strong>
            <small>{t('usage.managerConnected')}</small>
          </div>
          <div>
            <strong>{people}</strong>
            <small>{t('usage.managerPeople')}</small>
          </div>
          <div>
            <strong>{loaded ? rows.length - assigned : '—'}</strong>
            <small>{t('usage.managerUnassigned')}</small>
          </div>
          <div data-tone={riskCount > 0 ? 'risk' : 'ok'}>
            <strong>{riskCount}</strong>
            <small>{t('usage.managerAtRisk')}</small>
          </div>
          <div data-tone={unknownCount > 0 ? 'unknown' : 'ok'}>
            <strong>{unknownCount}</strong>
            <small>{t('usage.managerWithoutQuota')}</small>
          </div>
        </div>
      )}

      {portal ? (
        <>
          <ManagerAccountsToolbar
            accounts={searched}
            assignmentsKnown={loaded}
            filter={filter}
            onFilter={chooseFilter}
            query={query}
            onQuery={setQuery}
            providers={providers}
            provider={providers.includes(provider) ? provider : ''}
            onProvider={setProvider}
            teams={teams}
            team={teams.includes(team) ? team : ''}
            onTeam={setTeam}
            view={view}
            onView={setView}
          />
          <ManagerPaceLegend columns />
        </>
      ) : (
        <div className={styles.toolbar} role="search">
          <Input
            aria-label={t('usage.managerSearch')}
            placeholder={t('usage.managerSearch')}
            value={query}
            onChange={setQuery}
          />
          <Select
            aria-label={t('usage.managerAll')}
            value={filter}
            onChange={(value) => {
              const next = value as ManagerAccountFilter;
              setFilter(next);
              onFilterChange?.(next);
            }}
            options={[
              { value: 'all', label: t('usage.managerAll') },
              { value: 'unassigned', label: t('usage.managerUnallocatedFilter') },
              { value: 'risk', label: t('usage.managerAtRisk') },
              { value: 'unknown', label: t('usage.managerWithoutQuota') },
            ]}
          />
          <Button
            disabled={busy}
            onClick={() => {
              onRefreshAccounts?.();
              void reload();
            }}
          >
            {t('usage.managerReload')}
          </Button>
          <Button data-tour="usage-manager-reports" onClick={() => setShowReports(true)}>
            {t('usage.managerReports')}
          </Button>
          {executivePortalHref ? (
            <a
              className={styles.managerPortalLink}
              data-tour="manager-executive-overview"
              href={executivePortalHref}
            >
              {t('manager.openExecutivePortal')}
            </a>
          ) : null}
          {executivePortalHref ? (
            <a
              className={styles.managerPortalLink}
              data-tour="manager-usage"
              href={`${executivePortalHref}?view=usage`}
            >
              {t('manager.usage.openUsage')}
            </a>
          ) : null}
          <Button data-tour="usage-manager-history" onClick={() => setShowHistory(true)}>
            {t('usage.managerHistory')}
          </Button>
          <Button data-tour="usage-manager-manual" onClick={() => setShowManual(true)}>
            {t('usage.managerManualTitle')}
          </Button>
          {onRegister ? (
            <Button tone="brand" onClick={onRegister}>
              {t('usage.managerRegister')}
            </Button>
          ) : null}
        </div>
      )}

      {error ? (
        <p role="alert" className={styles.alert}>
          {error}
        </p>
      ) : null}
      {metricsUnavailable ? (
        <p role="status" className={styles.alert}>
          {t('usage.managerMetricsUnavailable')}
        </p>
      ) : null}
      {metricsRecovered ? (
        <p role="status" className={styles.notice}>
          {t('usage.managerMetricsRecovered')}
        </p>
      ) : null}
      {syncUnavailable ? (
        <p role="status" className={styles.alert}>
          {t('usage.managerSyncUnavailable')}
        </p>
      ) : null}
      {message ? (
        <p role="status" className={styles.notice}>
          {message}
        </p>
      ) : null}
      {focusedAccountId ? (
        <p role="status" className={styles.notice}>
          {focusedAccount
            ? t('usage.managerFilteredAccount', {
                account: focusedAccount.display_name || focusedAccount.profile,
              })
            : t('usage.managerFilteredAccountMissing')}{' '}
          <Button
            tone="ghost"
            size="sm"
            onClick={() => {
              setFocusedAccountId('');
              onFilterChange?.(filter);
            }}
          >
            {t('usage.managerAll')}
          </Button>
        </p>
      ) : null}

      {portal ? (
        <ManagerAccountsTable
          accounts={listed}
          now={now}
          view={view}
          onView={setView}
          assignmentsKnown={loaded}
          busy={busy}
          showCosts={showCosts}
          onEdit={({ row }) => openEditor(row.account, row.assignment, row.windows)}
          onClear={() => {
            setQuery('');
            setProvider('');
            setTeam('');
            chooseFilter('all');
          }}
        />
      ) : (
        <div className={styles.tableWrap}>
          <table className={styles.table}>
            <caption className="nx-sr-only">{t('usage.managerTableCaption')}</caption>
            <thead>
              <tr>
                <th scope="col">{t('usage.managerAccount')}</th>
                <th scope="col">{t('usage.managerPerson')}</th>
                <th scope="col">{t('usage.managerQuota')}</th>
                <th scope="col" className={styles.colReset}>
                  {t('usage.managerResetColumn')}
                </th>
                <th scope="col">{t('usage.managerStatus')}</th>
                <th scope="col">
                  <span className="nx-sr-only">{t('usage.managerEdit')}</span>
                </th>
              </tr>
            </thead>
            <tbody>
              {!visible.length ? (
                <tr>
                  <td colSpan={6} className={styles.emptyRow}>
                    {t('usage.managerEmpty')}
                  </td>
                </tr>
              ) : null}
              {visible.map(({ account, assignment, windows }) => {
                const canEdit = loaded && account.authenticated && !!managerScope(account);
                const worst = windows.reduce(
                  (max, window) =>
                    window.remaining === null ? max : Math.max(max, 100 - window.remaining),
                  0,
                );
                const tone: Tone = atRisk(account, assignment, windows)
                  ? 'risk'
                  : isUnknown(account, windows)
                    ? 'unknown'
                    : toneFor(worst, assignment?.target_percent);
                const resets = windows.flatMap((window) =>
                  window.reset == null ? [] : [window.reset],
                );
                const firstReset = resets.length ? Math.min(...resets) : undefined;
                return (
                  <tr
                    key={account.id}
                    data-tone={tone}
                    onClick={() => {
                      if (canEdit) openEditor(account, assignment, windows);
                    }}
                    className={canEdit ? styles.clickableRow : undefined}
                  >
                    <td className={styles.cellAccount} data-label={t('usage.managerAccount')}>
                      <strong>{account.display_name || account.profile}</strong>
                      <small>
                        {account.provider} ·{' '}
                        {assignment?.plan_label || account.quota_view?.plan || '—'}
                      </small>
                      {showCosts && formatMonthlyCost(assignment?.subscription, i18n.language) ? (
                        <small>
                          {t('usage.managerMonthlyCost')}:{' '}
                          {formatMonthlyCost(assignment?.subscription, i18n.language)}
                        </small>
                      ) : null}
                    </td>
                    <td className={styles.cellPerson} data-label={t('usage.managerPerson')}>
                      {loaded ? (
                        assignment?.assigned_to ? (
                          <>
                            <strong>{assignment.assigned_to}</strong>
                            <small>
                              {[
                                assignment.team,
                                assignment.ownership === 'company'
                                  ? t('usage.managerCompany')
                                  : assignment.ownership === 'personal'
                                    ? t('usage.managerPersonal')
                                    : '',
                              ]
                                .filter(Boolean)
                                .join(' · ') || '—'}
                            </small>
                          </>
                        ) : (
                          <span className={styles.muted}>{t('usage.managerUnassigned')}</span>
                        )
                      ) : (
                        '—'
                      )}
                    </td>
                    <td className={styles.cellQuota} data-label={t('usage.managerQuota')}>
                      {renderWindows(account, assignment, windows)}
                    </td>
                    <td className={styles.colReset}>
                      <span className={styles.reset}>{formatReset(firstReset)}</span>
                    </td>
                    <td className={styles.cellStatus} data-label={t('usage.managerStatus')}>
                      <Badge
                        tone={
                          tone === 'risk'
                            ? 'danger'
                            : tone === 'warning'
                              ? 'warning'
                              : tone === 'unknown'
                                ? 'default'
                                : 'info'
                        }
                      >
                        {tone === 'risk'
                          ? t('usage.managerStatusRisk')
                          : tone === 'warning'
                            ? t('usage.managerStatusWarning')
                            : tone === 'unknown'
                              ? t('usage.managerStatusUnknown')
                              : t('usage.managerStatusOk')}
                      </Badge>
                    </td>
                    <td className={styles.cellAction}>
                      <Button
                        size="sm"
                        disabled={!canEdit || busy}
                        title={!canEdit ? t('usage.managerIdentity') : undefined}
                        onClick={(event) => {
                          event.stopPropagation();
                          if (canEdit) openEditor(account, assignment, windows);
                        }}
                      >
                        {t('usage.managerEdit')}
                      </Button>
                    </td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}

      <ContextDrawer
        open={!!edit}
        onClose={() => setEdit(undefined)}
        title={edit ? edit.account.display_name || edit.account.profile : ''}
        description={
          edit
            ? [edit.account.provider, edit.assignment.plan_label].filter(Boolean).join(' · ')
            : undefined
        }
        width={420}
      >
        {edit ? (
          <div className={styles.drawerBody}>
            {conflict ? (
              <div className={styles.conflict} role="alert">
                <p>
                  {t('usage.managerConflictNotice', {
                    person: conflict.assigned_to || '—',
                    team: conflict.team || '—',
                  })}
                </p>
                <Button
                  disabled={busy}
                  onClick={() => {
                    setEdit({
                      ...edit,
                      assignment: {
                        ...rebaseManagerDraft(edit.assignment, conflict),
                        // Hidden amounts follow the server: nobody saw them change.
                        ...(showCosts ? {} : { subscription: conflict.subscription }),
                      },
                    });
                    setConflict(undefined);
                    setError('');
                  }}
                >
                  {t('usage.managerKeepDraft')}
                </Button>
                <Button
                  disabled={busy}
                  onClick={() => openEditor(edit.account, conflict, edit.windows)}
                >
                  {t('usage.managerUseLatest')}
                </Button>
              </div>
            ) : null}
            <div className={styles.drawerSection}>
              <span className={styles.drawerCaption}>
                {t(portal ? 'manager.portal.guide.columns.usage.name' : 'usage.managerQuota')}
              </span>
              {edit.windows.length === 0 ? (
                <span className={styles.noData}>
                  {t(
                    accountLimited(edit.account)
                      ? 'usage.windowState.limited'
                      : 'usage.managerMissingQuota',
                  )}
                </span>
              ) : (
                edit.windows.map((window) => {
                  if (window.remaining === null) {
                    const label = windowLabel(window);
                    return (
                      <div className={styles.drawerWindow} key={window.key}>
                        {label ? <span>{label}</span> : null}
                        <strong>{unmeasuredLabel(window)}</strong>
                      </div>
                    );
                  }
                  const metric = managerMetric(
                    metrics,
                    edit.account,
                    window.group,
                    window.kind,
                    window.reset,
                    now,
                    edit.assignment?.assigned_at,
                  );
                  const verdict = verdicts.get(edit.account.id);
                  const measured =
                    verdict?.windows.find(
                      (item) => item.kind === window.kind && item.group === window.group,
                    ) ?? verdict?.windows.find((item) => item.kind === window.kind);
                  return (
                    <div className={styles.drawerWindow} key={window.key}>
                      <div className={styles.drawerWindowTop}>
                        <span>
                          {portal
                            ? [limitGroup(window.group, edit.windows), kindLabel(window.kind)]
                                .filter(Boolean)
                                .join(' · ')
                            : windowLabel(window)}
                        </span>
                        <strong>
                          {portal
                            ? t('manager.portal.barUsed', {
                                used: percent(100 - window.remaining),
                              })
                            : percent(window.remaining)}
                          {window.limited ? ` · ${t('resources.rateLimited')}` : ''}
                        </strong>
                      </div>
                      {portal ? (
                        <div aria-hidden="true" className={styles.drawerTrack}>
                          <PaceTrack
                            used={100 - window.remaining}
                            elapsed={measured?.elapsed ?? null}
                            attention={
                              !!verdict && !!measured && windowAttention(verdict, measured)
                            }
                          />
                        </div>
                      ) : (
                        <Progress
                          value={window.remaining}
                          label={`${t('usage.managerQuota')}: ${percent(window.remaining)}`}
                        />
                      )}
                      {portal ? (
                        <small>
                          {measured?.elapsed == null
                            ? t('manager.portal.calendarFree', {
                                percent: percent(window.remaining),
                              })
                            : t('manager.portal.drawerWindow', {
                                free: percent(window.remaining),
                                elapsed: percent(measured.elapsed),
                              })}
                        </small>
                      ) : null}
                      {window.reset ? (
                        <small>
                          {portal
                            ? t('manager.portal.hint.renews', {
                                when: when(window.reset, now),
                                within: within(window.reset, now),
                              })
                            : t('usage.managerResetAt', { time: formatReset(window.reset) })}
                        </small>
                      ) : null}
                      {metric?.forecast?.projected_used_at_reset != null ? (
                        <small>
                          {t(portal ? 'manager.portal.projected' : 'usage.managerProjected', {
                            percent: percent(metric.forecast.projected_used_at_reset),
                          })}
                        </small>
                      ) : null}
                      {metric?.mean_peak != null ? (
                        <small>
                          {t('usage.managerMeanPeak', {
                            percent: percent(metric.mean_peak),
                            count: metric.cycles,
                          })}
                        </small>
                      ) : null}
                    </div>
                  );
                })
              )}
            </div>

            <div className={styles.drawerSection}>
              <span className={styles.drawerCaption}>{t('manager.usage.accountHistory')}</span>
              <AccountUsageHistory
                key={edit.account.id}
                provider={edit.account.provider}
                profile={edit.account.profile}
              />
            </div>

            <div className={styles.drawerSection}>
              <span className={styles.drawerCaption}>{t('usage.managerLastObserved')}</span>
              <span>{formatDate(quotaReadAt(edit.account.quota_view))}</span>
            </div>

            <form
              className={styles.drawerSection}
              onSubmit={(event) => {
                event.preventDefault();
                void save();
              }}
            >
              <span className={styles.drawerCaption}>{t('usage.managerAllocation')}</span>
              <label>
                {t('usage.managerPerson')}
                <Input
                  value={edit.assignment.assigned_to}
                  maxLength={120}
                  onChange={(value) =>
                    setEdit({ ...edit, assignment: { ...edit.assignment, assigned_to: value } })
                  }
                />
              </label>
              <label>
                {t('usage.managerTeam')}
                <Input
                  value={edit.assignment.team}
                  maxLength={120}
                  onChange={(value) =>
                    setEdit({ ...edit, assignment: { ...edit.assignment, team: value } })
                  }
                />
              </label>
              <label>
                {t('usage.managerPlan')}
                <Input
                  value={edit.assignment.plan_label}
                  maxLength={120}
                  onChange={(value) =>
                    setEdit({ ...edit, assignment: { ...edit.assignment, plan_label: value } })
                  }
                />
              </label>
              <label>
                {t('usage.managerOwnership')}
                <Select
                  value={edit.assignment.ownership}
                  onChange={(value) => {
                    if (value === 'company' || value === 'personal' || value === 'unknown')
                      setEdit({ ...edit, assignment: { ...edit.assignment, ownership: value } });
                  }}
                  options={[
                    { value: 'unknown', label: t('usage.managerUnspecified') },
                    { value: 'company', label: t('usage.managerCompany') },
                    { value: 'personal', label: t('usage.managerPersonal') },
                  ]}
                />
              </label>
              <label>
                {t('usage.managerTarget')}
                <Input type="number" min={1} max={100} value={target} onChange={setTarget} />
              </label>
              <small className={styles.hint}>{t('usage.managerTargetHint')}</small>
              {showCosts ? (
                <>
                  <span className={styles.drawerCaption}>{t('usage.managerSubscription')}</span>
                  <label>
                    {t('usage.managerMonthlyCost')}
                    <Input
                      inputMode="decimal"
                      value={monthlyCost}
                      onChange={setMonthlyCost}
                      placeholder="—"
                    />
                  </label>
                  <label>
                    {t('usage.managerCurrency')}
                    <Select
                      value={currency}
                      onChange={setCurrency}
                      options={subscriptionCurrencies.map((c) => ({ value: c, label: c }))}
                    />
                  </label>
                  <label>
                    {t('usage.managerRenewal')}
                    <Input type="date" value={renewalDate} onChange={setRenewalDate} />
                  </label>
                  <small className={styles.hint}>{t('usage.managerSubscriptionHint')}</small>
                </>
              ) : null}
              <div className={styles.drawerActions}>
                <Button type="submit" tone="brand" disabled={busy || !canSave}>
                  {t('usage.managerSave')}
                </Button>
                <Button disabled={busy} onClick={() => setEdit(undefined)}>
                  {t('usage.managerCancel')}
                </Button>
              </div>
            </form>

            <p className={styles.note}>{t('usage.managerNotActivity')}</p>
          </div>
        ) : null}
      </ContextDrawer>
    </section>
  );
}
