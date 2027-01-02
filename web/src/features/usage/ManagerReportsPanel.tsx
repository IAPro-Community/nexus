import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, Input, Progress, Select } from '../../design-system';
import { nexus } from '../../nexus/api';
import {
  aggregateManagerReportAccounts,
  formatRenewalDate,
  formatMonthlyCost,
  managerReportCSV,
  managerSubscriptionCSV,
  monthlyCostTotals,
  monthlyCostTotalsByOwnership,
  normalizeManagerSearch,
  renewalState,
  requiresCapacityReview,
  sumCostEvidence,
  type ManagerCostEvidence as ManagerCostEvidenceModel,
  type ManagerReportAccount,
  type ManagerReport,
} from './managerReportModel';
import { ManagerCycleHeatmap } from './ManagerCycleHeatmap';
import { ManagerReportGroups } from './ManagerReportGroups';
import { ManagerCostEvidence } from './ManagerCostEvidence';
import { managerReadOnce } from './managerReadRequests';
import { limitGroup } from './managerPaceModel';
import { useWindowKindLabel } from './useWindowKindLabel';
import styles from './ManagerReportsPanel.module.scss';

export function ManagerReportsPanel({
  onBack,
  showCosts = true,
}: {
  onBack?: () => void;
  showCosts?: boolean;
}) {
  const { t, i18n } = useTranslation();
  const kindLabel = useWindowKindLabel();
  const [days, setDays] = useState<7 | 30 | 90>(30);
  const [report, setReport] = useState<ManagerReport>();
  const [query, setQuery] = useState('');
  const [groupBy, setGroupBy] = useState<'person' | 'team' | 'provider'>('person');
  const [error, setError] = useState(false);
  const [refresh, setRefresh] = useState(0);
  useEffect(() => {
    let active = true;
    void managerReadOnce(`manager.report:${days}`, () => nexus.getManagerReport(days)).then(
      (value) => {
        if (active) {
          setReport(value);
          setError(false);
        }
      },
      () => {
        if (active) {
          setError(true);
        }
      },
    );
    return () => {
      active = false;
    };
  }, [days, refresh]);
  const current = report?.days === days ? report : undefined;
  const normalizedQuery = normalizeManagerSearch(query);
  const rows = (current?.accounts ?? []).filter((a) =>
    normalizeManagerSearch(
      [a.person, a.team, a.provider, a.name, a.plan, a.ownership].join(' '),
    ).includes(normalizedQuery),
  );
  const manualAvailable = Array.isArray(current?.manual_accounts);
  const manualRows = (current?.manual_accounts ?? []).filter((a) =>
    normalizeManagerSearch(
      [a.person, a.team, a.provider, a.name, a.plan, a.ownership].join(' '),
    ).includes(normalizedQuery),
  );
  const financeRows = [...rows, ...manualRows];
  const aggregates = aggregateManagerReportAccounts(financeRows, groupBy);
  const groupLabelKeys = {
    person: 'usage.managerPerson',
    team: 'usage.managerTeam',
    provider: 'usage.managerProvider',
  } as const;
  const ownershipLabelKeys = {
    company: 'usage.managerCompany',
    personal: 'usage.managerPersonal',
    unknown: 'usage.managerOwnershipUnknown',
  } as const;
  const cost = monthlyCostTotals(financeRows);
  const ownershipCosts = monthlyCostTotalsByOwnership(financeRows);
  const costEvidence = sumCostEvidence(financeRows);
  const percent = (n: number) =>
    new Intl.NumberFormat(i18n.language, {
      style: 'percent',
      maximumFractionDigits: 1,
    }).format(n / 100);
  const date = (s: string) => {
    const ms = Date.parse(s);
    return Number.isFinite(ms)
      ? new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' }).format(
          ms,
        )
      : '—';
  };
  const downloadCSV = (csv: string, filename: string) => {
    const url = URL.createObjectURL(new Blob([csv], { type: 'text/csv;charset=utf-8' }));
    const link = document.createElement('a');
    link.href = url;
    link.download = filename;
    document.body.appendChild(link);
    link.click();
    link.remove();
    window.setTimeout(() => URL.revokeObjectURL(url), 1000);
  };
  const exportSubscriptions = () => {
    const headers = [
      t('usage.managerPerson'),
      t('usage.managerTeam'),
      t('usage.managerProvider'),
      t('usage.managerAccount'),
      t('usage.managerPlan'),
      t('usage.managerOwnership'),
      t('usage.managerMonthlyCost'),
      t('usage.managerCurrency'),
      t('usage.managerRenewal'),
    ];
    const localizedFinanceRows = financeRows.map((row) =>
      row.subscription
        ? {
            ...row,
            subscription: {
              ...row.subscription,
              renewal_date: row.subscription.renewal_date
                ? formatRenewalDate(row.subscription.renewal_date, i18n.language)
                : '',
            },
          }
        : row,
    );
    downloadCSV(
      managerSubscriptionCSV(localizedFinanceRows, headers),
      'nexus-manager-subscriptions.csv',
    );
  };
  const exportReport = () => {
    const headers = [
      'managerPerson',
      'managerTeam',
      'managerAccount',
      'managerAccount',
      'managerPlan',
      'managerOwnership',
      'managerTarget',
      'managerWindow',
      'managerWindow',
      'managerReportMean',
      'managerReportMax',
      'managerReportCycles',
      'managerReportExhausted',
      'managerReportSamples',
      'managerReportFirst',
      'managerReportLast',
      'managerReportCoveredCycles',
      'managerReportCoverage',
      'managerReportIdleStatus',
      'managerReportMeasuredCost',
      'managerCostProviderReported',
      'managerCostApiEquivalent',
      'managerCostInferred',
      'managerCostUnclassified',
      'managerCostSources',
    ].map((key) => t('usage.' + key));
    headers[2] = t('usage.managerProvider');
    headers[7] = t('usage.managerReportQuotaGroup');
    headers.push(
      t('usage.managerReportPeriodColumn'),
      t('usage.managerReportGeneratedColumn'),
      t('usage.managerReportFilterColumn'),
    );
    if (!current) return;
    const evidenceRow = (
      name: string,
      evidence: ManagerCostEvidenceModel,
    ): ManagerReportAccount => ({
      provider: '',
      name,
      person: '',
      team: '',
      plan: '',
      ownership: 'unknown',
      target_percent: null,
      assigned_at: '',
      windows: [],
      cost_evidence: evidence,
      measured_cost_status:
        evidence.reported_observations > 0
          ? 'reported'
          : evidence.equivalent_observations > 0 || evidence.inferred_observations > 0
            ? 'partial'
            : 'not_reported',
    });
    const csvRows = [...rows];
    // These totals cover every account, so they never belong to a filtered file.
    const unfiltered = normalizedQuery === '' && showCosts;
    if (unfiltered && current.unattributed_cost?.observation_count) {
      csvRows.push(evidenceRow(t('usage.managerCostUnattributedTitle'), current.unattributed_cost));
    }
    if (unfiltered && current.pre_attribution_cost?.observation_count) {
      csvRows.push(
        evidenceRow(t('usage.managerCostPreAttributionTitle'), current.pre_attribution_cost),
      );
    }
    downloadCSV(
      managerReportCSV(
        csvRows,
        headers,
        {
          periodDays: days,
          generatedAt: date(current.generated_at),
          searchFilter: query.trim() || t('usage.managerAllAccountsFilter'),
        },
        showCosts,
      ),
      'nexus-manager-' + days + 'd.csv',
    );
  };
  return (
    <section
      className={styles.root}
      aria-label={t('usage.managerReportTitle')}
      data-feature-tour-scope="usage-manager-report"
    >
      <header className={styles.header}>
        <h2>{t('usage.managerReportTitle')}</h2>
        {onBack ? <Button onClick={onBack}>{t('usage.managerInventory')}</Button> : null}
      </header>
      <p className={styles.note}>{t('usage.managerReportNote')}</p>
      <div className={styles.toolbar}>
        <Select
          aria-label={t('usage.managerReportPeriod')}
          value={String(days)}
          onChange={(v) => {
            setReport(undefined);
            setError(false);
            setDays(Number(v) as 7 | 30 | 90);
          }}
          options={[7, 30, 90].map((n) => ({
            value: String(n),
            label: t('usage.managerReportDays', { days: n }),
          }))}
        />
        <Select
          aria-label={t('usage.managerReportGroupBy')}
          value={groupBy}
          onChange={(value) => setGroupBy(value as 'person' | 'team' | 'provider')}
          options={(['person', 'team', 'provider'] as const).map((dimension) => ({
            value: dimension,
            label: t(groupLabelKeys[dimension]),
          }))}
        />
        <Input
          value={query}
          onChange={setQuery}
          aria-label={t('usage.managerSearch')}
          placeholder={t('usage.managerSearch')}
        />
        <Button
          onClick={() => {
            setError(false);
            setRefresh((v) => v + 1);
          }}
        >
          {t('usage.managerReload')}
        </Button>
        <Button disabled={!current || rows.length === 0} tone="brand" onClick={exportReport}>
          {t('usage.managerReportExport')}
        </Button>
        {showCosts ? (
          <Button
            disabled={!current || !manualAvailable || financeRows.length === 0}
            onClick={exportSubscriptions}
          >
            {t('usage.managerExportSubscriptions')}
          </Button>
        ) : null}
      </div>
      {error ? (
        <p role="alert">
          {current ? t('usage.managerReportStale') : t('usage.managerReportError')}
        </p>
      ) : null}
      {!current && !error ? <p role="status">{t('common.loading')}</p> : null}
      {current ? (
        <div className={styles.content}>
          <small>
            {t('usage.managerReportGeneratedAt')}: {date(current.generated_at)}
          </small>
          {!manualAvailable ? <p role="alert">{t('usage.managerManualLoadError')}</p> : null}
          {showCosts && manualAvailable && financeRows.length > 0 ? (
            <section className={styles.account} aria-label={t('usage.managerKnownMonthly')}>
              <strong>{t('usage.managerKnownMonthly')}</strong>
              <dl className={styles.metrics}>
                {cost.totals.map(([currency, minor]) => (
                  <div key={currency}>
                    <dt>{currency}</dt>
                    <dd>
                      {new Intl.NumberFormat(i18n.language, { style: 'currency', currency }).format(
                        minor / 100,
                      )}
                    </dd>
                  </div>
                ))}
                <div>
                  <dt>{t('usage.managerUnknownCost')}</dt>
                  <dd>{cost.unknown}</dd>
                </div>
              </dl>
              <strong>{t('usage.managerAnnualEstimate')}</strong>
              <dl className={styles.metrics}>
                {cost.totals.map(([currency, minor]) => (
                  <div key={currency}>
                    <dt>{currency}</dt>
                    <dd>
                      {new Intl.NumberFormat(i18n.language, { style: 'currency', currency }).format(
                        (minor * 12) / 100,
                      )}
                    </dd>
                  </div>
                ))}
              </dl>
              <small>{t('usage.managerAnnualEstimateHint')}</small>
              <small>{t('usage.managerCostReportHint')}</small>
              {query.trim() ? (
                <small>{t('usage.managerFilteredTotalsHint', { filter: query.trim() })}</small>
              ) : null}
              <section
                className={styles.ownershipCosts}
                aria-label={t('usage.managerOwnershipCostBreakdown')}
              >
                <strong>{t('usage.managerOwnershipCostBreakdown')}</strong>
                {ownershipCosts.map((bucket) => (
                  <div key={bucket.ownership}>
                    <strong>{t(ownershipLabelKeys[bucket.ownership])}</strong>
                    <dl className={styles.metrics}>
                      {bucket.totals.map(([currency, minor]) => (
                        <div key={currency}>
                          <dt>{currency}</dt>
                          <dd>
                            {new Intl.NumberFormat(i18n.language, {
                              style: 'currency',
                              currency,
                            }).format(minor / 100)}
                          </dd>
                        </div>
                      ))}
                      <div>
                        <dt>{t('usage.managerUnknownCost')}</dt>
                        <dd>{bucket.unknown}</dd>
                      </div>
                    </dl>
                    {bucket.costEvidence ? (
                      <ManagerCostEvidence evidence={bucket.costEvidence} />
                    ) : null}
                  </div>
                ))}
              </section>
            </section>
          ) : null}
          {!showCosts ? null : costEvidence ? (
            <div data-tour="usage-manager-cost">
              <ManagerCostEvidence evidence={costEvidence} />
            </div>
          ) : rows.length > 0 ? (
            <p>
              {t('usage.managerReportMeasuredCost')}:{' '}
              {t('usage.managerReportProviderCostUnavailable')}
            </p>
          ) : null}
          <ManagerReportGroups groups={aggregates} showCosts={showCosts} />
          {showCosts &&
          current?.unattributed_cost &&
          current.unattributed_cost.observation_count > 0 ? (
            <section aria-label={t('usage.managerCostUnattributedTitle')}>
              <strong>{t('usage.managerCostUnattributedTitle')}</strong>
              <p>{t('usage.managerCostUnattributedHint')}</p>
              <ManagerCostEvidence evidence={current.unattributed_cost} />
            </section>
          ) : null}
          {showCosts &&
          current?.pre_attribution_cost &&
          current.pre_attribution_cost.observation_count > 0 ? (
            <section aria-label={t('usage.managerCostPreAttributionTitle')}>
              <strong>{t('usage.managerCostPreAttributionTitle')}</strong>
              <p>{t('usage.managerCostPreAttributionHint')}</p>
              <ManagerCostEvidence evidence={current.pre_attribution_cost} />
            </section>
          ) : null}
          {!rows.length ? (
            <p>{t('usage.managerReportEmpty')}</p>
          ) : (
            rows.map((a, index) => (
              <article
                key={JSON.stringify([a.person, a.provider, a.name, index])}
                className={styles.account}
              >
                <header className={styles.header}>
                  <div>
                    <strong>{a.person || t('usage.managerUnassigned')}</strong>
                    <small>
                      {[a.team, a.provider, a.name, a.plan].filter(Boolean).join(' · ')}
                    </small>
                    <small>
                      {a.observed_at
                        ? `${t('usage.managerQuotaObservedAt')}: ${date(a.observed_at)}`
                        : t('usage.managerNoCurrentQuotaSample')}
                    </small>
                    {showCosts ? (
                      <small>
                        {t('usage.managerMonthlyCost')}:{' '}
                        {formatMonthlyCost(a.subscription, i18n.language) ?? '—'}
                      </small>
                    ) : null}
                    {showCosts && a.subscription?.renewal_date ? (
                      <small>
                        {t('usage.managerRenewal')}:{' '}
                        {formatRenewalDate(a.subscription.renewal_date, i18n.language)} ·{' '}
                        {t(
                          'usage.renewalState.' +
                            renewalState(a.subscription.renewal_date, new Date()),
                        )}
                      </small>
                    ) : null}
                  </div>
                  <div className={styles.badges}>
                    {a.connected !== undefined ? (
                      <Badge tone={a.connected ? 'success' : 'warning'}>
                        {t(a.connected ? 'usage.managerConnected' : 'usage.managerDisconnected')}
                      </Badge>
                    ) : null}
                    {a.windows.some(requiresCapacityReview) ? (
                      <Badge tone="warning">{t('usage.managerReportReview')}</Badge>
                    ) : null}
                  </div>
                </header>
                {showCosts && a.cost_evidence && a.cost_evidence.observation_count > 0 ? (
                  <ManagerCostEvidence evidence={a.cost_evidence} />
                ) : null}
                {a.windows.length === 0 ? (
                  <p>{t('usage.managerReportNoCycles')}</p>
                ) : (
                  a.windows.map((w) => (
                    <section
                      className={styles.window}
                      key={JSON.stringify([w.provider, w.group, w.kind])}
                    >
                      <strong>
                        {[w.provider, limitGroup(w.group, a.windows), kindLabel(w.kind)]
                          .filter(Boolean)
                          .join(' · ')}
                      </strong>
                      {w.mean_peak === null || w.mean_peak === undefined ? (
                        <p>{t('usage.managerReportCoverageInsufficient')}</p>
                      ) : (
                        <Progress
                          value={w.mean_peak}
                          label={t('usage.managerReportMean') + ': ' + percent(w.mean_peak)}
                        />
                      )}
                      <dl className={styles.metrics}>
                        <div>
                          <dt>{t('usage.managerReportMax')}</dt>
                          <dd>{percent(w.max_peak)}</dd>
                        </div>
                        <div>
                          <dt>{t('usage.managerReportCycles')}</dt>
                          <dd>{w.cycles}</dd>
                        </div>
                        <div>
                          <dt>{t('usage.managerReportExhausted')}</dt>
                          <dd>{w.exhausted}</dd>
                        </div>
                        <div>
                          <dt>{t('usage.managerReportSamples')}</dt>
                          <dd>{w.samples}</dd>
                        </div>
                        <div>
                          <dt>{t('usage.managerReportFirst')}</dt>
                          <dd>{date(w.first)}</dd>
                        </div>
                        <div>
                          <dt>{t('usage.managerReportLast')}</dt>
                          <dd>{date(w.last)}</dd>
                        </div>
                      </dl>
                      {w.coverage ? (
                        <section data-tour="usage-manager-heatmap">
                          <p>
                            {t('usage.managerReportCoveredCycles')}: {w.coverage.covered_cycles}
                          </p>
                          {w.coverage.idle_signal ? (
                            <p role="status">
                              {t('usage.managerReportIdleSignal', {
                                count: w.coverage.covered_cycles,
                              })}
                            </p>
                          ) : (
                            <p>{t('usage.managerReportIdleInsufficient')}</p>
                          )}
                          <p>{t('usage.managerReportIdleHint')}</p>
                          <ManagerCycleHeatmap cycles={w.coverage.cycles} />
                        </section>
                      ) : null}
                      {requiresCapacityReview(w) ? (
                        <small>{t('usage.managerReportReviewHint')}</small>
                      ) : w.cycles < 5 ? (
                        <small>{t('usage.managerReportInsufficient')}</small>
                      ) : null}
                    </section>
                  ))
                )}
              </article>
            ))
          )}
        </div>
      ) : null}
    </section>
  );
}
