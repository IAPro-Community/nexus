import React, { useMemo, useState } from 'react';
import { History, RefreshCw } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { toast } from 'sonner';
import {
  Button,
  EmptyState,
  IconButton,
  InlineAlert,
  SearchInput,
  Segmented,
  Spinner,
} from '../../design-system';
import { asArray } from '../../lib/safeArray';
import { nexus } from '../../nexus/api';
import type { Agent, RuntimeSession } from '../../types';
import { FeatureTour } from '../work/FeatureTour';
import { SessionLog } from './SessionLog';
import { SessionsTable } from './SessionsTable';
import {
  filterSessions,
  SESSION_FILTERS,
  sessionRows,
  type SessionFilter,
  type SessionRow,
} from './sessionRowModel';
import { useAgentSessions } from './useAgentSessions';
import styles from './SessionsSurface.module.scss';

const PAGE = 50;

export const SessionsSurface: React.FC<{
  projectId: string;
  agents: Agent[];
  runtimes: RuntimeSession[];
  refresh: () => Promise<void>;
  onTerminal: (agent: Agent) => void;
}> = ({ projectId, agents, runtimes, refresh, onTerminal }) => {
  const { t } = useTranslation();
  const { details, missing, loading, reload } = useAgentSessions(
    asArray(agents),
    asArray(runtimes),
  );
  const [filter, setFilter] = useState<SessionFilter>('all');
  const [query, setQuery] = useState('');
  const [limit, setLimit] = useState(PAGE);
  const [busy, setBusy] = useState('');
  const [error, setError] = useState('');

  const rows = useMemo(() => sessionRows(details, asArray(runtimes)), [details, runtimes]);
  const visible = filterSessions(rows, filter, query);

  const act = async ({ action, agent, generation }: SessionRow) => {
    if (action === 'open') {
      onTerminal(agent);
      return;
    }
    setBusy(agent.id);
    setError('');
    try {
      const { runtime } = await nexus.startAgent(agent.id);
      // The provider may refuse the old conversation; say so instead of implying it continued.
      if (action === 'continue' && runtime?.provider_session_id !== generation.provider_session) {
        toast.info(t('sessions.startedNew'));
      }
      await refresh();
      onTerminal(agent);
    } catch (cause) {
      const message = cause instanceof Error ? cause.message : String(cause);
      // The terminal already asks for the missing account.
      if (message.includes('REQUIRED_RESOURCE_SELECTION')) onTerminal(agent);
      else setError(message);
    } finally {
      setBusy('');
    }
  };

  const copyId = async ({ generation }: SessionRow) => {
    try {
      await navigator.clipboard.writeText(generation.provider_session);
      toast.success(t('sessions.idCopied'));
    } catch {
      toast.error(t('sessions.idNotCopied'));
    }
  };

  return (
    <div className="nx-surface-scroll">
      <div className={styles.page} data-feature-tour-scope="sessions">
        <h1 className="nx-sr-only">{t('nav.sessions')}</h1>
        <div className={styles.toolbar}>
          <div className={styles.search}>
            <SearchInput
              value={query}
              onChange={setQuery}
              placeholder={t('sessions.searchPlaceholder')}
            />
          </div>
          <div className={styles.filters}>
            <Segmented
              ariaLabel={t('sessions.filterLabel')}
              value={filter}
              onChange={(value) => setFilter(value as SessionFilter)}
              options={SESSION_FILTERS.map((id) => ({
                value: id,
                label: `${t(`sessions.filter.${id}`)} ${filterSessions(rows, id, '').length}`,
              }))}
            />
          </div>
          <IconButton label={t('common.refresh')} onClick={() => void reload()}>
            <RefreshCw size={15} aria-hidden="true" />
          </IconButton>
        </div>

        {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
        {missing > 0 ? (
          <InlineAlert tone="warning">{t('sessions.missing', { count: missing })}</InlineAlert>
        ) : null}

        {visible.length > 0 ? (
          <>
            <SessionsTable
              rows={visible.slice(0, limit)}
              busy={busy}
              onAct={(row) => void act(row)}
              onCopyId={(row) => void copyId(row)}
            />
            {visible.length > limit ? (
              <Button className={styles.more} onClick={() => setLimit(limit + PAGE)}>
                {t('sessions.showMore', { count: visible.length - limit })}
              </Button>
            ) : null}
            <p className={styles.note}>{t('sessions.note')}</p>
          </>
        ) : loading ? (
          <Spinner label={t('sessions.loading')} />
        ) : rows.length > 0 ? (
          <EmptyState
            icon={<History size={28} aria-hidden="true" />}
            title={t('sessions.emptyFilter')}
            action={
              <Button
                onClick={() => {
                  setFilter('all');
                  setQuery('');
                }}
              >
                {t('sessions.clearFilter')}
              </Button>
            }
          />
        ) : missing > 0 ? null : (
          <EmptyState
            icon={<History size={28} aria-hidden="true" />}
            title={t('sessions.empty')}
            hint={t('sessions.emptyHint')}
          />
        )}

        <SessionLog />
        <FeatureTour projectId={projectId} surface="sessions" />
      </div>
    </div>
  );
};
