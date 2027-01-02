import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, Input } from '../../../design-system';
import { participating, ready, toggle, type Choice, type Policy, type View } from './library';
import styles from './Extensions.module.scss';

export function PackageList({
  view,
  policy,
  change,
}: {
  view: View;
  policy: Policy;
  change: (next: Policy) => void;
}) {
  const { t, i18n } = useTranslation();
  const [query, setQuery] = useState('');
  const [filter, setFilter] = useState('all');
  const number = new Intl.NumberFormat(i18n.language);
  const shown = view.items.filter(
    (i) =>
      i.name.toLowerCase().includes(query.trim().toLowerCase()) &&
      (filter === 'all' ||
        filter === i.kind ||
        (filter === 'variants' && i.variants.length > 1) ||
        (filter === 'new' && !policy.items[i.id])),
  );
  const choose = (id: string, choice?: Choice) => {
    const items = { ...policy.items };
    if (choice) items[id] = choice;
    else delete items[id];
    change({ ...policy, items });
  };
  const selectVisible = () => {
    const items = { ...policy.items };
    for (const item of shown) {
      if (item.variants.length !== 1 || items[item.id]) continue;
      const [variant] = item.variants;
      if (item.kind === 'plugin') {
        // Cached downloads need individual review. Only include plugins
        // declared by an account when the user explicitly filters to plugins.
        if (
          filter !== 'plugin' ||
          !variant.sources.some((s) => s !== 'nexus' && !s.endsWith('/cache'))
        )
          continue;
      }
      items[item.id] = { digest: variant.digest };
    }
    change({ ...policy, items });
  };
  return (
    <div className={styles.stack}>
      <div className={styles.toolbar}>
        <Input
          value={query}
          onChange={setQuery}
          aria-label={t('extensions.search')}
          placeholder={t('extensions.search')}
        />
        <select
          value={filter}
          aria-label={t('extensions.filter')}
          onChange={(e) => setFilter(e.target.value)}
        >
          {['all', 'skill', 'plugin', 'variants', 'new'].map((key) => (
            <option key={key} value={key}>
              {t('extensions.' + key)}
            </option>
          ))}
        </select>
        <Button onClick={selectVisible}>
          {t(filter === 'plugin' ? 'extensions.selectPlugins' : 'extensions.selectSafe')}
        </Button>
      </div>
      <small>{t('extensions.importHint')}</small>
      {shown.length === 0 && <p>{t('extensions.empty')}</p>}
      {shown.map((item) => {
        const choice = policy.items[item.id];
        const candidates = view.targets.filter(
          (p) => participating(policy, p) && (!item.provider || item.provider === p.provider),
        );
        const active = view.actions.filter(
          (a) => a.item === item.id && a.status !== 'removed' && a.status !== 'remove',
        );
        const conflict = item.variants.length > 1;
        const variant = item.variants.find((v) => v.digest === choice?.digest) ?? item.variants[0];
        if (!variant) return null;
        return (
          <article key={item.id} className={styles.package}>
            <div className={styles.line}>
              <label>
                <input
                  type="checkbox"
                  disabled={conflict && !choice}
                  checked={Boolean(choice)}
                  onChange={() => choose(item.id, choice ? undefined : { digest: variant.digest })}
                />
                <strong>{item.name}</strong>
              </label>
              <Badge>{item.provider ?? t('extensions.skill')}</Badge>
              {conflict && <Badge tone="warning">{t('extensions.variants')}</Badge>}
              {active.length > 0 && (
                <Badge tone={active.every(ready) ? 'success' : 'warning'}>
                  {t('extensions.coverage', {
                    done: number.format(active.filter(ready).length),
                    total: number.format(active.length),
                  })}
                </Badge>
              )}
            </div>
            {conflict ? (
              <select
                value={choice?.digest ?? ''}
                aria-label={t('extensions.version', { name: item.name })}
                onChange={(e) =>
                  choose(
                    item.id,
                    e.target.value ? { ...choice, digest: e.target.value } : undefined,
                  )
                }
              >
                <option value="">{t('extensions.choose')}</option>
                {item.variants.map((v) => (
                  <option key={v.digest} value={v.digest}>
                    {v.sources[0]} · {v.version ?? v.digest.slice(0, 10)}
                  </option>
                ))}
              </select>
            ) : (
              <small>
                {variant.sources[0]} · {variant.version ?? variant.digest.slice(0, 10)}
              </small>
            )}
            <details>
              <summary>{t('extensions.sources')}</summary>
              <p>{variant.sources.join(' · ')}</p>
              {choice && (
                <fieldset className={styles.exceptions}>
                  <legend>{t('extensions.destinations')}</legend>
                  {candidates.map((p) => (
                    <label key={p.id}>
                      <input
                        type="checkbox"
                        checked={!choice.except?.includes(p.id)}
                        onChange={() =>
                          choose(item.id, { ...choice, except: toggle(choice.except ?? [], p.id) })
                        }
                      />
                      {p.provider} · {p.name}
                    </label>
                  ))}
                  {candidates.length === 0 && <small>{t('extensions.noProfiles')}</small>}
                </fieldset>
              )}
            </details>
          </article>
        );
      })}
    </div>
  );
}
