import React from 'react';
import {
  ChevronRight,
  CircleAlert,
  CircleCheck,
  CirclePause,
  FileDiff,
  Hand,
  Loader,
} from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { AttentionReply } from '../../components/AttentionReply';
import { formatOpenedAgo } from '../../shared/relativeTime';
import { findHarnessProfile } from './terminalProfiles';
import type { AgentInboxItem, AgentInboxSectionKind } from './agentInboxModel';
import styles from './AgentInbox.module.scss';

const ICONS: Record<AgentInboxSectionKind, React.ElementType> = {
  needs_user: Hand,
  error: CircleAlert,
  working: Loader,
  completed: CircleCheck,
  idle: CirclePause,
};

export const AgentInboxRow: React.FC<{
  item: AgentInboxItem;
  canReply: boolean;
  onOpen: (item: AgentInboxItem) => void;
  onReview: (item: AgentInboxItem) => void;
}> = ({ item, canReply, onOpen, onReview }) => {
  const { t, i18n } = useTranslation();
  const Icon = ICONS[item.kind];
  const { runtime } = item;
  const activity =
    runtime.dynamic_title && runtime.dynamic_title !== item.title ? runtime.dynamic_title : '';
  const since = formatOpenedAgo(runtime.updated_at || runtime.started_at, i18n.language, '');
  const rawProvider = runtime.provider_id || runtime.provider;
  const harnessLabel = findHarnessProfile(rawProvider)?.name || rawProvider || '';
  return (
    <li className={styles.row} data-kind={item.kind} data-runtime-id={runtime.runtime_id}>
      <button type="button" className={styles.open} onClick={() => onOpen(item)}>
        <span className={styles.state}>
          <Icon size={17} strokeWidth={1.9} aria-hidden="true" />
        </span>
        <span className={styles.body}>
          <span className={styles.title}>
            <strong>{item.title}</strong>
            <time>{since}</time>
          </span>
          <span className={styles.meta}>
            <span className={styles.projectName}>{item.projectName}</span>
            {harnessLabel ? <span className={styles.providerBadge}>{harnessLabel}</span> : null}
          </span>
          {item.question ? <span className={styles.question}>{item.question}</span> : null}
          {!item.question && activity ? <span className={styles.meta}>{activity}</span> : null}
          {item.answered ? <span className={styles.meta}>{t('mobile.answered')}</span> : null}
        </span>
        <ChevronRight size={17} strokeWidth={1.75} className={styles.chevron} aria-hidden="true" />
      </button>
      {item.question && canReply ? (
        <div className={styles.reply}>
          <AttentionReply
            // A new question must not inherit the state of the previous answer.
            key={`${runtime.attention_fingerprint}:${runtime.attention_revision}`}
            runtime={runtime}
            onOpenTerminal={() => onOpen(item)}
          />
        </div>
      ) : null}
      {(item.kind === 'completed' || item.kind === 'needs_user') && item.projectId ? (
        <div className={styles.reply}>
          <Button onClick={() => onReview(item)}>
            <FileDiff size={16} aria-hidden="true" /> {t('mobile.review.open')}
          </Button>
        </div>
      ) : null}
    </li>
  );
};
