import React from 'react';
import { FileDiff, Plus, RefreshCw, Split } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, IconButton, SearchInput, Segmented } from '../../design-system';
import type { AgentGroup } from '../../types';
import { ROSTER_BUCKETS, type RosterFilter } from './agentRosterModel';
import styles from './AgentsSurface.module.scss';

export const AgentsToolbar: React.FC<{
  /** No agent yet: there is nothing to filter, search or group. */
  empty?: boolean;
  counts: Record<RosterFilter, number>;
  filter: RosterFilter;
  onFilter: (filter: RosterFilter) => void;
  query: string;
  onQuery: (query: string) => void;
  groups: AgentGroup[];
  groupFilter: string;
  onGroupFilter: (groupId: string) => void;
  onCreateGroup: () => void;
  onReviewDiff: () => void;
  onRefresh: () => void;
  onNewAgent?: () => void;
  /** Absent while parallel challenges are turned off. */
  onChallenge?: () => void;
}> = ({
  empty = false,
  counts,
  filter,
  onFilter,
  query,
  onQuery,
  groups,
  groupFilter,
  onGroupFilter,
  onCreateGroup,
  onReviewDiff,
  onRefresh,
  onNewAgent,
  onChallenge,
}) => {
  const { t } = useTranslation();
  // An empty state is noise, unless it is the one being filtered.
  const options = (['all', ...ROSTER_BUCKETS] as const).filter(
    (id) => id === 'all' || id === filter || counts[id] > 0,
  );

  return (
    <div className={styles.toolbar}>
      {empty ? null : (
        <div className={styles.filters}>
          <Segmented
            ariaLabel={t('agents.filterLabel')}
            value={filter}
            onChange={(value) => onFilter(value as RosterFilter)}
            options={options.map((id) => ({
              value: id,
              label: `${t(`agents.filter.${id}`)} ${counts[id]}`,
            }))}
          />
        </div>
      )}
      <div className={styles.tools}>
        {empty ? null : (
          <>
            <div className={styles.search}>
              <SearchInput
                value={query}
                onChange={onQuery}
                placeholder={t('agents.searchPlaceholder')}
              />
            </div>
            <label className={styles.groupFilter} data-tour="agent-groups">
              <span>{t('agents.groupsAssign')}</span>
              <select
                className="nx-select"
                aria-label={t('agents.groupsFilter')}
                value={groupFilter}
                onChange={(event) => onGroupFilter(event.target.value)}
              >
                <option value="all">{t('agents.groupsAll')}</option>
                <option value="">{t('agents.groupsUngrouped')}</option>
                {groups.map((group) => (
                  <option key={group.id} value={group.id}>
                    {group.name}
                  </option>
                ))}
              </select>
            </label>
            <Button tone="ghost" onClick={onCreateGroup}>
              <Plus size={14} aria-hidden="true" /> {t('agents.groupsCreate')}
            </Button>
          </>
        )}
        <IconButton label={t('common.refresh')} onClick={onRefresh}>
          <RefreshCw size={15} aria-hidden="true" />
        </IconButton>
        {onChallenge ? (
          <Button data-tour="parallel-challenge" onClick={onChallenge}>
            <Split size={14} aria-hidden="true" /> {t('challenge.title')}
          </Button>
        ) : null}
        <Button data-tour="project-diff-review" onClick={onReviewDiff}>
          <FileDiff size={14} aria-hidden="true" /> {t('agents.reviewDiff')}
        </Button>
        {onNewAgent ? (
          <Button tone="brand" onClick={onNewAgent}>
            <Plus size={14} aria-hidden="true" /> {t('agents.new')}
          </Button>
        ) : null}
      </div>
    </div>
  );
};
