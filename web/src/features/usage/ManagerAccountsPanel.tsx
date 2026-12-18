import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, Input, Progress, Select } from '../../design-system';
import type { ManagerAssignment, ManagerWindowMetric, ProviderAccount } from '../../types';
import { nexus } from '../../nexus/api';
import { ManagerReportsPanel } from './ManagerReportsPanel';
import { formatMonthlyCost, parseMonthlyCost, subscriptionCurrencies } from './managerReportModel';
import { managerMetric, managerRows, managerScope, managerWindows } from './managerAccountsModel';
import styles from './ManagerAccountsPanel.module.scss';

interface Props {
  accounts: ProviderAccount[];
  now: number;
  onRegister?: () => void;
  onRefreshAccounts?: () => void;
}

type Edit = { account: ProviderAccount; assignment: ManagerAssignment };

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
export function ManagerAccountsPanel({ accounts, now, onRegister, onRefreshAccounts }: Props) {
  const { t, i18n } = useTranslation();
  const [showReports, setShowReports] = useState(false);
  const [assignments, setAssignments] = useState<ManagerAssignment[]>([]);
  const [metrics, setMetrics] = useState<ManagerWindowMetric[]>([]);
  const [target, setTarget] = useState('');
  const [monthlyCost, setMonthlyCost] = useState('');
  const [currency, setCurrency] = useState('BRL');
  const [renewalDate, setRenewalDate] = useState('');
  const [query, setQuery] = useState('');
  const [filter, setFilter] = useState('all');
  const [edit, setEdit] = useState<Edit>();
  const [expanded, setExpanded] = useState<string>('');
  const [busy, setBusy] = useState(false);
  const [loaded, setLoaded] = useState(false);
  const [error, setError] = useState('');
  const [message, setMessage] = useState('');
  const drawerRef = useRef<HTMLElement | null>(null);

  const reload = useCallback(async () => {
    setError('');
    setBusy(true);
    try {
      setAssignments(await nexus.listManagerAssignments());
      setLoaded(true);
    } catch (err) {
      setLoaded(false);
      setAssignments([]);
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  }, []);

  useEffect(() => {
    void reload();
  }, [reload]);

  useEffect(() => {
    let active = true;
    const loadMetrics = async () => {
      if (document.hidden) return;
      try {
        const result = await nexus.listManagerMetrics();
        if (active) setMetrics(result);
      } catch {
        if (active) setMetrics([]);
      }
    };
    void loadMetrics();
    const timer = window.setInterval(() => void loadMetrics(), 60_000);
    return () => {
      active = false;
      window.clearInterval(timer);
    };
  }, []);

  const rows = useMemo(() => managerRows(accounts, assignments), [accounts, assignments]);
  const assigned = rows.filter((row) => row.assignment?.assigned_to).length;
  const people = new Set(rows.map((row) => row.assignment?.assigned_to).filter(Boolean)).size;
  const atRisk = (account: ProviderAccount, assignment?: ManagerAssignment) =>
    managerWindows(account, now).some((window) => {
      const metric = managerMetric(metrics, account, window.group, window.kind, window.reset, now);
      return (
        100 - window.remaining >= (assignment?.target_percent ?? 90) ||
        (metric?.forecast?.projected_used_at_reset ?? 0) >= 100
      );
    });
  const riskCount = rows.filter(({ account, assignment }) => atRisk(account, assignment)).length;
  const unknownCount = rows.filter(
    ({ account }) => managerWindows(account, now).length === 0,
  ).length;
  const connectedCount = accounts.filter((account) => account.authenticated).length;

  const visible = rows.filter(
    ({ account, assignment }) =>
      (filter !== 'unassigned' || !assignment?.assigned_to) &&
      (filter !== 'risk' || atRisk(account, assignment)) &&
      (filter !== 'unknown' || managerWindows(account, now).length === 0) &&
      [
        account.display_name,
        account.provider,
        account.profile,
        assignment?.assigned_to,
        assignment?.team,
        assignment?.plan_label,
      ]
        .filter(Boolean)
        .join(' ')
        .toLocaleLowerCase()
        .includes(query.trim().toLocaleLowerCase()),
  );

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
  const openEditor = (account: ProviderAccount, assignment: ManagerAssignment | undefined) => {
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
    setEdit({ account, assignment: assignment || emptyAssignment(scope) });
    setMessage('');
  };

  const save = async () => {
    if (!edit || busy || !loaded || !validTarget || !validCost) return;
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
          subscription: {
            monthly_cost_minor: costMinor ?? null,
            currency: costMinor == null ? '' : currency,
            renewal_date: renewalDate,
          },
        },
      );
      setAssignments((old) => [
        ...old.filter((item) => item.scope_key !== result.scope_key),
        result,
      ]);
      setEdit(undefined);
      setMessage(t('usage.managerSaved'));
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    } finally {
      setBusy(false);
    }
  };

  // The drawer closes on Escape, like every other overlay in the workspace, and
  // keeps keyboard focus inside itself while open. Without the trap, Tab walked
  // straight into the table behind the scrim, which is aria-hidden only
  // visually — screen readers and the tab order both still reached it.
  const drawerOpen = !!edit;
  useEffect(() => {
    if (!drawerOpen) return;
    const previous = document.activeElement as HTMLElement | null;
    const drawer = drawerRef.current;
    const focusables = () =>
      Array.from(
        drawer?.querySelectorAll<HTMLElement>(
          'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])',
        ) ?? [],
      );
    focusables()[0]?.focus();

    const onKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') {
        setEdit(undefined);
        return;
      }
      if (event.key !== 'Tab') return;
      const items = focusables();
      if (items.length === 0) return;
      const first = items[0];
      const last = items[items.length - 1];
      if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault();
        first.focus();
      } else if (event.shiftKey && document.activeElement === first) {
        event.preventDefault();
        last.focus();
      }
    };
    window.addEventListener('keydown', onKey);
    return () => {
      window.removeEventListener('keydown', onKey);
      previous?.focus?.();
    };
  }, [drawerOpen]);

  const renderWindows = (account: ProviderAccount, assignment?: ManagerAssignment) => {
    const windows = managerWindows(account, now);
    if (windows.length === 0) {
      return <span className={styles.noData}>{t('usage.managerMissingQuota')}</span>;
    }
    const key = `${account.provider}:${account.profile}`;
    const isExpanded = expanded === key;
    const shown = isExpanded ? windows : windows.slice(0, INLINE_WINDOWS);
    const hidden = windows.length - shown.length;
    return (
      <div className={styles.windows}>
        {shown.map((window) => {
          const used = 100 - window.remaining;
          const tone = toneFor(used, assignment?.target_percent);
          return (
            <div className={styles.window} key={window.key}>
              <span className={styles.windowLabel} title={window.label}>
                {window.label}
              </span>
              <span className={styles.track} data-tone={tone}>
                <span style={{ width: `${Math.min(100, Math.max(0, used))}%` }} />
              </span>
              <span className={styles.windowValue}>{percent(used)}</span>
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

  return (
    <section className={styles.root} aria-label={t('usage.managerTitle')}>
      <div className={styles.summary} role="group" aria-label={t('usage.managerSummary')}>
        <div>
          <strong>{accounts.length}</strong>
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
          <strong>{loaded ? accounts.length - assigned : '—'}</strong>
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
          onChange={setFilter}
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
        <Button onClick={() => setShowReports(true)}>{t('usage.managerReports')}</Button>
        {onRegister ? (
          <Button tone="brand" onClick={onRegister}>
            {t('usage.managerRegister')}
          </Button>
        ) : null}
      </div>

      {error ? (
        <p role="alert" className={styles.alert}>
          {error}
        </p>
      ) : null}
      {message ? (
        <p role="status" className={styles.notice}>
          {message}
        </p>
      ) : null}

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
            {visible.map(({ account, assignment }) => {
              const windows = managerWindows(account, now);
              const canEdit = loaded && account.authenticated && !!managerScope(account);
              const worst = windows.reduce(
                (max, window) => Math.max(max, 100 - window.remaining),
                0,
              );
              const tone: Tone =
                windows.length === 0
                  ? 'unknown'
                  : atRisk(account, assignment)
                    ? 'risk'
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
                    if (canEdit) openEditor(account, assignment);
                  }}
                  className={canEdit ? styles.clickableRow : undefined}
                >
                  <td className={styles.cellAccount} data-label={t('usage.managerAccount')}>
                    <strong>{account.display_name || account.profile}</strong>
                    <small>
                      {account.provider} ·{' '}
                      {assignment?.plan_label || account.quota_view?.plan || '—'}
                    </small>
                    {formatMonthlyCost(assignment?.subscription, i18n.language) ? (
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
                    {renderWindows(account, assignment)}
                  </td>
                  <td className={styles.colReset}>
                    <span className={styles.reset}>{formatReset(firstReset)}</span>
                  </td>
                  <td className={styles.cellStatus} data-label={t('usage.managerStatus')}>
                    <Badge
                      tone={tone === 'risk' ? 'warning' : tone === 'unknown' ? 'default' : 'info'}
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
                        if (canEdit) openEditor(account, assignment);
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

      {edit ? (
        <>
          <div className={styles.scrim} aria-hidden="true" onClick={() => setEdit(undefined)} />
          <aside
            ref={drawerRef}
            className={styles.drawer}
            role="dialog"
            aria-modal="true"
            aria-labelledby="manager-drawer-title"
          >
            <header className={styles.drawerHead}>
              <div>
                <strong id="manager-drawer-title">
                  {edit.account.display_name || edit.account.profile}
                </strong>
                <small>
                  {edit.account.provider}
                  {edit.assignment.plan_label ? ` · ${edit.assignment.plan_label}` : ''}
                </small>
              </div>
              <Button size="sm" onClick={() => setEdit(undefined)} aria-label={t('common.close')}>
                {t('common.close')}
              </Button>
            </header>
            <div className={styles.drawerBody}>
              <div className={styles.drawerSection}>
                <span className={styles.drawerCaption}>{t('usage.managerQuota')}</span>
                {managerWindows(edit.account, now).length === 0 ? (
                  <span className={styles.noData}>{t('usage.managerMissingQuota')}</span>
                ) : (
                  managerWindows(edit.account, now).map((window) => {
                    const used = 100 - window.remaining;
                    const metric = managerMetric(
                      metrics,
                      edit.account,
                      window.group,
                      window.kind,
                      window.reset,
                      now,
                      edit.assignment?.assigned_at,
                    );
                    return (
                      <div className={styles.drawerWindow} key={window.key}>
                        <div className={styles.drawerWindowTop}>
                          <span>{window.label}</span>
                          <strong>{percent(used)}</strong>
                        </div>
                        <Progress
                          value={used}
                          label={t('usage.managerUsed', { percent: percent(used) })}
                        />
                        {window.reset ? (
                          <small>
                            {t('usage.managerResetAt', { time: formatReset(window.reset) })}
                          </small>
                        ) : null}
                        {metric?.forecast?.projected_used_at_reset != null ? (
                          <small>
                            {t('usage.managerProjected', {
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
                <span className={styles.drawerCaption}>{t('usage.managerLastObserved')}</span>
                <span>{formatDate(edit.account.quota_view?.fetched_at)}</span>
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
                <div className={styles.drawerActions}>
                  <Button
                    type="submit"
                    tone="brand"
                    disabled={busy || !loaded || !validTarget || !validCost}
                  >
                    {t('usage.managerSave')}
                  </Button>
                  <Button disabled={busy} onClick={() => setEdit(undefined)}>
                    {t('usage.managerCancel')}
                  </Button>
                </div>
              </form>

              <p className={styles.note}>{t('usage.managerNotActivity')}</p>
            </div>
          </aside>
        </>
      ) : null}
    </section>
  );
}
