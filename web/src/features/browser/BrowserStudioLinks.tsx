import { FileDiff, UserRoundSearch } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import type { Agent } from '../../types';
import styles from './BrowserStudioLinks.module.scss';

/** From the page being tested to who is changing it and to what changed. */
export function BrowserStudioLinks({
  agents,
  selectedId,
  onInspectAgent,
  onReview,
}: {
  agents: readonly Agent[];
  selectedId: string;
  onInspectAgent?: (agent: Agent) => void;
  onReview?: () => void;
}) {
  const { t } = useTranslation();
  const agent = agents.find((item) => item.id === selectedId) ?? agents[0];
  return (
    <div className={styles.links} data-tour="browser-studio-links">
      {onInspectAgent && agent ? (
        <button
          type="button"
          onClick={() => onInspectAgent(agent)}
          title={t('browserStudio.inspectorOf', { name: agent.name })}
          aria-label={t('browserStudio.inspectorOf', { name: agent.name })}
        >
          <UserRoundSearch size={14} aria-hidden="true" />
        </button>
      ) : null}
      {onReview ? (
        <button
          type="button"
          onClick={onReview}
          title={t('browserStudio.changes')}
          aria-label={t('browserStudio.changes')}
        >
          <FileDiff size={14} aria-hidden="true" />
        </button>
      ) : null}
    </div>
  );
}
