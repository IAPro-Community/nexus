import React from 'react';
import { Trash2 } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import type { AgentGroup } from '../../types';
import styles from './AgentsSurface.module.scss';

/** What the chosen group is about, shown while the list is filtered by it. */
export const AgentGroupSummary: React.FC<{
  group: AgentGroup;
  onDelete: () => void;
  /** Only groups made by a parallel challenge have results to compare. */
  onCompare?: () => void;
}> = ({ group, onDelete, onCompare }) => {
  const { t } = useTranslation();
  const details = [
    group.task && `${t('agents.groupsTask')}: ${group.task}`,
    group.worktree && `${t('agents.groupsWorktree')}: ${group.worktree}`,
    group.feature &&
      group.feature !== 'challenge' &&
      `${t('agents.groupsFeature')}: ${group.feature}`,
  ].filter(Boolean);
  return (
    <section className={styles.block} aria-label={group.name}>
      <div className={styles.blockCopy}>
        <strong>{group.name}</strong>
        <span className={styles.muted}>{details.join(', ') || t('agents.groupsNoDetails')}</span>
      </div>
      {group.feature === 'challenge' && onCompare ? (
        <Button size="sm" onClick={onCompare}>
          {t('challenge.compare')}
        </Button>
      ) : null}
      <Button size="sm" tone="ghost" onClick={onDelete}>
        <Trash2 size={13} aria-hidden="true" /> {t('agents.groupsDelete')}
      </Button>
    </section>
  );
};
