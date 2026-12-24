import { useCallback, useEffect, useRef, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { RefreshCw } from 'lucide-react';
import { Button, Card, InlineAlert, Select, SearchInput } from '../../design-system';
import { nexus } from '../../nexus/api';
import { useVisibilityInterval } from '../../lib/useVisibilityInterval';
import type { ResetAccount, ResetRequest, ResetView } from '../../typeDefs/resets';
import { ResetAccountRow } from './ResetAccountRow';
import styles from './ResetPanel.module.scss';
import metrics from './UsageSummaryStrip.module.scss';

function expiry(r: ResetAccount) {
  return Math.min(...(r.grants || []).map((g) => g.expires || Infinity));
}

export function ResetPanel() {
  const { t, i18n } = useTranslation();
  const [view, setView] = useState<ResetView>();
  const [busy, setBusy] = useState(false);
  const [message, setMessage] = useState('');
  const [error, setError] = useState(false);
  const [query, setQuery] = useState('');
  const [filter, setFilter] = useState('all');
  const [selected, setSelected] = useState<string[]>([]);
  const sequence = useRef(0);
  const review = useRef<HTMLDivElement>(null);
  const run = useCallback(async (payload?: ResetRequest) => {
    const seq = ++sequence.current;
    if (payload) {
      setBusy(true);
      setMessage('');
      setError(false);
    }
    try {
      const data = await nexus.resets(payload);
      if (seq !== sequence.current) return;
      setError(false);
      setView(data);
      if (payload?.operation === 'preview' && !data.token) setMessage('resets.none');
      if (payload?.operation === 'browser') setMessage('resets.private');
      if (payload?.operation === 'apply') setSelected([]);
    } catch {
      if (seq === sequence.current) {
        setError(true);
        if (payload?.operation === 'apply') setView(undefined);
      }
    } finally {
      if (seq === sequence.current) setBusy(false);
    }
  }, []);
  const invalidate = useCallback(() => {
    sequence.current++;
  }, []);
  useEffect(() => {
    void run();
    return () => {
      invalidate();
    };
  }, [run, invalidate]);
  useVisibilityInterval(() => void run(), view?.token || busy ? null : 30000, {
    refreshOnVisible: true,
  });
  useEffect(() => {
    if (view?.token) review.current?.focus();
  }, [view?.token]);
  const rows = view?.rows || [];
  const eligible = rows.filter((r) => r.next);
  const available = rows.filter(
    (r) => !r.alias && (r.status === 'ready' || r.status === 'partial') && r.count > 0,
  );
  const pending = rows.filter((r) => r.due);
  const sets = { all: rows, available, eligible, pending };
  const options = Object.entries(sets);
  const visible = (options.find(([id]) => id === filter)?.[1] || rows)
    .filter((r) => r.account.toLowerCase().includes(query.toLowerCase()))
    .sort(
      (a, b) =>
        Number(!!b.due) - Number(!!a.due) ||
        expiry(a) - expiry(b) ||
        b.count - a.count ||
        a.account.localeCompare(b.account),
    );
  const picked = eligible.filter((r) => selected.includes(r.account)).map((r) => r.account);
  const number = new Intl.NumberFormat(i18n.language, { maximumFractionDigits: 1 });
  const date = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' });
  const preview = (accounts: string[]) => void run({ operation: 'preview', accounts });
  const v = view;
  return (
    <div className={styles.panel} aria-busy={busy}>
      <header className={styles.actions}>
        <div className={styles.grow}>
          <h2>{t('resets.title')}</h2>
          <p>{t('resets.intro')}</p>
        </div>
        <Button
          tone="brand"
          disabled={busy || !!v?.token}
          onClick={() => void run({ operation: 'refresh', accounts: [], all: true })}
        >
          <RefreshCw size={14} aria-hidden />
          {t('resets.refreshAll')}
        </Button>
      </header>
      {error ? <p role="alert">{t('resets.error')}</p> : null}
      {busy || message ? <p role="status">{busy ? t('resets.working') : t(message)}</p> : null}
      {v ? (
        <>
          <div className={metrics.strip}>
            {options.map(([id, list]) => (
              <button
                type="button"
                className={metrics.metric}
                data-active={filter === id}
                aria-pressed={filter === id}
                key={id}
                onClick={() => setFilter(filter === id ? 'all' : id)}
              >
                <strong>
                  {number.format(
                    id === 'available'
                      ? available.reduce((sum, r) => sum + r.count, 0)
                      : list.length,
                  )}
                </strong>
                <span>{t('resets.' + id)}</span>
              </button>
            ))}
          </div>
          <p>
            {t(v.policy.automatic ? 'resets.active' : 'resets.off')} ·{' '}
            {t(v.monitoring ? 'resets.background' : 'resets.foreground')}
          </p>
          {v.token ? (
            <div ref={review} tabIndex={-1} className={styles.review}>
              <InlineAlert tone="warning" title={t('resets.confirmTitle')}>
                {t('resets.confirmBody')}
                <ul>
                  {(v.preview || []).map((id) => {
                    const g = rows.find((r) => r.account === id)?.next;
                    return (
                      <li key={id}>
                        <strong>{id}</strong> ·{' '}
                        {g?.program === 'web' ? t('resets.viaWeb') + ' · ' : null}
                        {(g?.windows || [])
                          .map((w) =>
                            t('resets.restore', {
                              window: t('resets.' + w.kind, { defaultValue: w.kind }),
                              usage: number.format(w.used),
                            }),
                          )
                          .join(' · ')}{' '}
                        ·{' '}
                        {g?.expires
                          ? t('resets.expires', { date: date.format(g.expires * 1000) })
                          : t('resets.noExpiry')}
                      </li>
                    );
                  })}
                </ul>
              </InlineAlert>
              <div className={styles.actions}>
                <Button disabled={busy} onClick={() => void run()}>
                  {t('resets.back')}
                </Button>
                <Button
                  disabled={busy}
                  tone="brand"
                  onClick={() => v.token && void run({ operation: 'apply', token: v.token })}
                >
                  {t('resets.confirm')}
                </Button>
              </div>
            </div>
          ) : null}
          {v.results ? (
            <div role="status">
              {Object.entries(v.results).map(([id, result]) => (
                <p key={id}>
                  {id} · {t('resets.' + result)}
                </p>
              ))}
            </div>
          ) : null}
          <div className={styles.actions}>
            <SearchInput value={query} onChange={setQuery} placeholder={t('resets.search')} />
            <div className={styles.filter}>
              <Select
                aria-label={t('resets.filter')}
                value={filter}
                onChange={setFilter}
                options={options.map(([id]) => ({ value: id, label: t('resets.' + id) }))}
              />
            </div>
            <Button
              disabled={busy || !!v.token || !eligible.length}
              onClick={() => preview(eligible.map((r) => r.account))}
            >
              {t('resets.previewAll')}
            </Button>
            {picked.length ? (
              <Button disabled={busy || !!v.token} tone="brand" onClick={() => preview(picked)}>
                {t('resets.previewSelected', { total: number.format(picked.length) })}
              </Button>
            ) : null}
          </div>
          {!visible.length ? <p>{t('resets.empty')}</p> : null}
          {visible.map((r) => (
            <ResetAccountRow
              key={r.account}
              row={r}
              busy={busy || !!v.token}
              policy={v.policy}
              run={run}
              selected={picked.includes(r.account)}
              toggle={() =>
                setSelected((prev) =>
                  prev.includes(r.account)
                    ? prev.filter((id) => id !== r.account)
                    : [...prev, r.account],
                )
              }
            />
          ))}
          <Card className={styles.panel}>
            <h3>{t('resets.month')}</h3>
            <div className={styles.actions}>
              {Object.entries(v.month).map(([k, val]) => (
                <span key={k}>
                  {t('resets.total.' + k)} <strong>{number.format(val)}</strong>
                </span>
              ))}
            </div>
            <details>
              <summary>{t('resets.history')}</summary>
              {(v.events || []).map((e) => (
                <p key={e.id}>
                  {date.format(e.at * 1000)} · {e.account} · {t('resets.' + e.kind)}{' '}
                  {e.amount > 1 ? number.format(e.amount) : null}
                </p>
              ))}
            </details>
          </Card>
        </>
      ) : null}
    </div>
  );
}
