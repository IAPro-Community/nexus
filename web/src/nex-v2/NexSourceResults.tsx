import { useState } from 'react';
import { useTranslation } from 'react-i18next';
import type { NexDocument } from './nexDocument';
import { sourceExcerpt, type SourceEntry } from './nexSourceComparison';
import styles from './NexAttentionTab.module.scss';
import view from './NexSourceResults.module.scss';

interface Props {
  title: string;
  entries: SourceEntry[];
  query: string;
  document?: NexDocument;
}
export function NexSourceResults({ title, entries, query, document }: Props) {
  const { t, i18n } = useTranslation('nexSources');
  const [limit, setLimit] = useState(10);
  const numbers = new Intl.NumberFormat(i18n.language, { maximumFractionDigits: 6 });
  const reference = (ref: string) => (document?.kind === 'pdf' ? t('page', { number: ref }) : ref);
  return (
    <section className={styles.group}>
      <h3 className={styles.updateTitle}>
        <bdi>{title}</bdi>
      </h3>
      {document?.entries
        .filter((row) => row.unreadable)
        .map((row) => (
          <span key={row.ref}>
            {reference(row.ref)} · {t('unreadable')}
          </span>
        ))}
      {entries.length === 0 ? (
        <span>{t('missing')}</span>
      ) : (
        <table className={view.table} aria-label={title}>
          <thead>
            <tr>
              <th scope="col">{t('ref')}</th>
              <th scope="col">{t('value')}</th>
            </tr>
          </thead>
          <tbody>
            {entries.slice(0, limit).map(({ ref, text }) => (
              <tr key={ref}>
                <th scope="row">
                  <bdi>{reference(ref)}</bdi>
                </th>
                <td>
                  <details>
                    <summary>
                      <bdi>{sourceExcerpt(text, query)}</bdi>
                    </summary>
                    <p dir="auto">{text}</p>
                  </details>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
      {entries.length > limit && (
        <button type="button" className={styles.secondaryBtn} onClick={() => setLimit(limit + 10)}>
          {t('more')}
        </button>
      )}
      {!!document?.totals.length && (
        <table className={view.table} data-source-totals>
          <caption>{t('allRows')}</caption>
          <thead>
            <tr>
              {(['column', 'count', 'total', 'average'] as const).map((key) => (
                <th key={key} scope="col">
                  {t(key)}
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {document.totals.map(({ column, count, sum, average }) => (
              <tr key={column}>
                <th scope="row">{column}</th>
                <td>{numbers.format(count)}</td>
                <td>{numbers.format(sum)}</td>
                <td>{numbers.format(average)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      )}
    </section>
  );
}
