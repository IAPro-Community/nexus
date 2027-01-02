import { useTranslation } from 'react-i18next';
import { Badge } from '../../../design-system';
import { ready, type View } from './library';
import styles from './Extensions.module.scss';

export function SyncResults({ view }: { view: View }) {
  const { t, i18n } = useTranslation();
  const number = new Intl.NumberFormat(i18n.language);
  const targets = view.targets
    .map((target) => ({ target, rows: view.actions.filter((a) => a.target === target.id) }))
    .filter((g) => g.rows.length);
  return (
    <div className={styles.stack}>
      {targets.length === 0 && <p>{t('extensions.noActions')}</p>}
      {targets.map(({ target, rows }) => {
        const pending = rows.filter((a) => !ready(a));
        return (
          <details key={target.id} className={styles.package} open={pending.length > 0}>
            <summary>
              {target.provider} · {target.name}{' '}
              <Badge tone={pending.length ? 'warning' : 'success'}>
                {t('extensions.coverage', {
                  done: number.format(rows.length - pending.length),
                  total: number.format(rows.length),
                })}
              </Badge>
            </summary>
            {[...pending, ...rows.filter(ready)].map((a) => (
              <div className={styles.line} key={a.item}>
                <span>{a.item.split(':').at(-1)}</span>
                <Badge tone={ready(a) ? 'success' : 'warning'}>
                  {t('extensions.status.' + a.status)}
                </Badge>
              </div>
            ))}
          </details>
        );
      })}
    </div>
  );
}
