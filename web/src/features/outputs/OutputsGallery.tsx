import React, { useCallback, useState } from 'react';
import { Images } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, EmptyState, InlineAlert, Spinner } from '../../design-system';
import type { Agent } from '../../types';
import { OutputCard } from './OutputCard';
import { listOutputs, PAGE_SIZE, type OutputFilter, type OutputItem } from './outputsApi';
import { usePolled } from './usePolled';
import styles from './OutputsGallery.module.scss';

/** What was produced in the project, newest first. Mounted again for each kind. */
export const OutputsGallery: React.FC<{
  projectId: string;
  agents: Agent[];
  kind: OutputFilter;
  query: string;
  onOpen: (item: OutputItem) => void;
}> = ({ projectId, agents, kind, query, onOpen }) => {
  const { t } = useTranslation();
  const [page, setPage] = useState(0);
  const read = useCallback(() => listOutputs(projectId, kind, page), [projectId, kind, page]);
  const { data, error, loading, refresh } = usePolled(read);

  const items = data?.items ?? [];
  const needle = query.trim().toLowerCase();
  const visible = items.filter((item) => item.path.toLowerCase().includes(needle));
  const paged = Boolean(data && (page > 0 || data.has_more));
  const authorOf = ({ origin, agent_id: id }: OutputItem) =>
    origin === 'agent' ? agents.find((agent) => agent.id === id)?.name || t('outputs.anAgent') : '';

  return (
    <>
      {error ? (
        <InlineAlert tone="danger" title={t('outputs.loadFailed')}>
          {error}{' '}
          <Button size="sm" onClick={() => void refresh()}>
            {t('common.retry')}
          </Button>
        </InlineAlert>
      ) : null}
      {data?.truncated ? <InlineAlert>{t('outputs.truncated')}</InlineAlert> : null}
      {needle && paged ? <InlineAlert>{t('outputs.searchThisPage')}</InlineAlert> : null}
      {loading ? <Spinner label={t('common.loading')} /> : null}
      {visible.length > 0 ? (
        <ul className={styles.grid} aria-label={t('nav.outputs')}>
          {visible.map((item) => (
            <OutputCard
              key={item.id}
              projectId={projectId}
              item={item}
              author={authorOf(item)}
              onOpen={onOpen}
            />
          ))}
        </ul>
      ) : data ? (
        <EmptyState
          icon={<Images size={28} aria-hidden="true" />}
          title={t(needle || kind !== 'all' ? 'outputs.emptyFilter' : 'outputs.empty')}
          hint={needle || kind !== 'all' ? undefined : t('outputs.emptyHint')}
        />
      ) : null}
      {data && paged ? (
        <nav className={styles.pages} aria-label={t('outputs.pages')}>
          <Button disabled={page === 0} onClick={() => setPage(page - 1)}>
            {t('outputs.newer')}
          </Button>
          <span role="status">
            {t('outputs.range', {
              from: items.length ? page * PAGE_SIZE + 1 : 0,
              to: items.length ? page * PAGE_SIZE + items.length : 0,
              total: data.total,
            })}
          </span>
          <Button disabled={!data.has_more} onClick={() => setPage(page + 1)}>
            {t('outputs.older')}
          </Button>
        </nav>
      ) : null}
    </>
  );
};
