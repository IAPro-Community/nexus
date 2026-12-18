import { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, Input, Progress, Select } from '../../design-system';
import { nexus } from '../../nexus/api';
import { managerReportCSV, requiresCapacityReview, type ManagerReport } from './managerReportModel';
import styles from './ManagerReportsPanel.module.scss';

export function ManagerReportsPanel({ onBack }: { onBack: () => void }) {
  const { t, i18n } = useTranslation();
  const [days, setDays] = useState<7 | 30 | 90>(30);
  const [report, setReport] = useState<ManagerReport>();
  const [query, setQuery] = useState('');
  const [error, setError] = useState(false);
  const [refresh, setRefresh] = useState(0);
  useEffect(() => {
    let active = true;
    void nexus.getManagerReport(days).then(
      (value) => {
        if (active) {
          setReport(value);
          setError(false);
        }
      },
      () => {
        if (active) {
          setReport(undefined);
          setError(true);
        }
      },
    );
    return () => {
      active = false;
    };
  }, [days, refresh]);
  const current = report?.days === days ? report : undefined;
  const rows = (current?.accounts ?? []).filter((a) =>
    [a.person, a.team, a.provider, a.name, a.plan]
      .join(' ')
      .toLocaleLowerCase()
      .includes(query.trim().toLocaleLowerCase()),
  );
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
    ].map((key) => t('usage.' + key));
    headers[2] = 'provider';
    headers[7] = 'quota_group';
    const url = URL.createObjectURL(
      new Blob([managerReportCSV(rows, headers)], { type: 'text/csv;charset=utf-8' }),
    );
    const link = document.createElement('a');
    link.href = url;
    link.download = 'nexus-manager-' + days + 'd.csv';
    document.body.appendChild(link);
    link.click();
    link.remove();
    window.setTimeout(() => URL.revokeObjectURL(url), 1000);
  };
  return (
    <section className={styles.root} aria-label={t('usage.managerReportTitle')}>
      <header className={styles.header}>
        <h2>{t('usage.managerReportTitle')}</h2>
        <Button onClick={onBack}>{t('usage.managerInventory')}</Button>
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
        <Input
          value={query}
          onChange={setQuery}
          aria-label={t('usage.managerSearch')}
          placeholder={t('usage.managerSearch')}
        />
        <Button
          onClick={() => {
            setError(false);
            setReport(undefined);
            setRefresh((v) => v + 1);
          }}
        >
          {t('usage.managerReload')}
        </Button>
        <Button disabled={!current || rows.length === 0} tone="brand" onClick={exportReport}>
          {t('usage.managerReportExport')}
        </Button>
      </div>
      {error ? (
        <p role="alert">{t('usage.managerReportError')}</p>
      ) : !current ? (
        <p role="status">{t('common.loading')}</p>
      ) : (
        <div className={styles.content}>
          <small>
            {t('usage.managerLastObserved')}: {date(current.generated_at)}
          </small>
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
                    <strong>{a.person}</strong>
                    <small>
                      {[a.team, a.provider, a.name, a.plan].filter(Boolean).join(' · ')}
                    </small>
                  </div>
                  {a.windows.some(requiresCapacityReview) ? (
                    <Badge tone="warning">{t('usage.managerReportReview')}</Badge>
                  ) : null}
                </header>
                {a.windows.length === 0 ? (
                  <p>{t('usage.managerReportNoCycles')}</p>
                ) : (
                  a.windows.map((w) => (
                    <section className={styles.window} key={JSON.stringify([w.group, w.kind])}>
                      <strong>{[w.group, w.kind].filter(Boolean).join(' · ')}</strong>
                      <Progress
                        value={w.mean_peak}
                        label={t('usage.managerReportMean') + ': ' + percent(w.mean_peak)}
                      />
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
      )}
    </section>
  );
}
