import { useTranslation } from 'react-i18next';
import { Badge, Button, Card } from '../../design-system';
import type { ResetAccount, ResetPolicy, ResetRequest } from '../../typeDefs/resets';
import styles from './ResetPanel.module.scss';

interface Props {
  row: ResetAccount;
  busy: boolean;
  selected: boolean;
  toggle: () => void;
  run: (payload: ResetRequest) => Promise<void>;
  policy: ResetPolicy;
}

export function ResetAccountRow({ row: r, busy, selected, toggle, run, policy }: Props) {
  const { t, i18n } = useTranslation();
  const date = new Intl.DateTimeFormat(i18n.language, { dateStyle: 'short', timeStyle: 'short' });
  const number = new Intl.NumberFormat(i18n.language, { maximumFractionDigits: 1 });
  const available = r.status === 'ready' || r.status === 'partial';
  const supported = r.status !== 'unsupported' && r.status !== 'disabled';
  const excluded = policy.excluded || [];
  const skip = excluded.includes(r.account);
  const accounts = [r.account];
  const claude = r.account.startsWith('claude:');
  return (
    <Card className={styles.row}>
      <div className={styles.grow}>
        <div className={styles.actions}>
          <label>
            {r.next ? (
              <input type="checkbox" checked={selected} disabled={busy} onChange={toggle} />
            ) : null}
            <strong>{r.account}</strong>
          </label>
          <Badge tone={r.blocked ? 'warning' : r.next ? 'success' : 'default'}>
            {available
              ? r.count === 1
                ? t('resets.single')
                : t('resets.balance', { total: number.format(r.count) })
              : t('resets.' + r.status)}
          </Badge>
          {r.status === 'partial' ? <Badge tone="warning">{t('resets.partial')}</Badge> : null}
          {r.readOnly && supported ? <Badge>{t('resets.readOnly')}</Badge> : null}
          {r.alias ? <span>{t('resets.alias', { account: r.alias })}</span> : null}
          {r.observed ? (
            <small>{t('resets.checked', { date: date.format(r.observed * 1000) })}</small>
          ) : null}
        </div>
        {r.browserState && r.browser ? (
          <Badge>
            {t('resets.browser.' + r.browserState, {
              defaultValue: t('resets.browser.unverified'),
            })}
          </Badge>
        ) : null}
        {r.status === 'surface' && !r.blocked && !r.alias && !r.readOnly ? (
          <p>{t('resets.website')}</p>
        ) : null}
        {r.blocked ? <p role="alert">{t('resets.uncertain')}</p> : null}
        {r.due ? <p>{t('resets.due', { date: date.format(r.due * 1000) })}</p> : null}
        {(r.grants || []).map((g) => (
          <p key={g.key}>
            <strong>
              {g.expires
                ? t('resets.expires', { date: date.format(g.expires * 1000) })
                : t('resets.noExpiry')}
            </strong>{' '}
            ·{' '}
            {(g.windows || [])
              .map((w) => t('resets.' + w.kind, { defaultValue: w.kind }))
              .join(', ') || t('resets.unknown')}
            {g.usable ? '' : ' · ' + t('resets.restricted')}
          </p>
        ))}
        {r.count > 0 && claude && !policy.claude ? <p>{t('resets.claudeOff')}</p> : null}
        {(r.windows || []).length ? (
          <details>
            <summary>
              {(r.windows || [])
                .map(
                  (w) =>
                    t('resets.' + w.kind, { defaultValue: w.kind }) +
                    ' ' +
                    number.format(w.used) +
                    '%',
                )
                .join(' · ')}
            </summary>
            {(r.windows || []).map((w) => (
              <p key={w.kind}>
                {t('resets.' + w.kind, { defaultValue: w.kind })} ·{' '}
                {w.renews
                  ? t('resets.natural', { date: date.format(w.renews * 1000) })
                  : t('resets.unknown')}
              </p>
            ))}
          </details>
        ) : null}
      </div>
      {supported ? (
        <div className={styles.actions}>
          {!r.alias && !r.readOnly ? (
            <label>
              <input
                type="checkbox"
                checked={skip}
                disabled={busy}
                onChange={() =>
                  void run({
                    operation: 'policy',
                    policy: {
                      ...policy,
                      excluded: skip
                        ? excluded.filter((id) => id !== r.account)
                        : [...excluded, r.account],
                    },
                  })
                }
              />
              {t('resets.exclude')}
            </label>
          ) : null}
          <Button
            size="sm"
            disabled={busy}
            onClick={() => void run({ operation: 'refresh', accounts })}
          >
            {t('resets.refresh')}
          </Button>
          {r.browser ? (
            <Button
              size="sm"
              disabled={busy || r.browserState === 'busy'}
              onClick={() => void run({ operation: 'browser', accounts })}
            >
              {t('resets.open')}
            </Button>
          ) : null}
          {r.next ? (
            <Button
              size="sm"
              disabled={busy}
              tone="brand"
              onClick={() => void run({ operation: 'preview', accounts })}
            >
              {t('resets.preview')}
            </Button>
          ) : null}
          {r.due ? (
            <Button
              size="sm"
              tone="warning"
              disabled={busy}
              onClick={() => void run({ operation: 'cancel', accounts })}
            >
              {t('resets.cancel')}
            </Button>
          ) : null}
        </div>
      ) : null}
    </Card>
  );
}
