import React from 'react';
import {
  CircleAlert,
  CircleCheck,
  CirclePause,
  CirclePlay,
  FileDiff,
  Hand,
  Loader,
  Send,
  Unplug,
} from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { AttentionReply } from '../../components/AttentionReply';
import { agentProvider } from '../../shared/runtimeAgent';
import { formatOpenedAgo } from '../../shared/relativeTime';
import { findHarnessProfile } from './terminalProfiles';
import { StopAgentButton } from './StopAgentButton';
import type { RuntimeSession } from '../../types';
import type { AgentInboxItem, AgentInboxSectionKind } from './agentInboxModel';
import styles from './AgentInbox.module.scss';

const ICONS: Record<AgentInboxSectionKind, React.ElementType> = {
  needs_user: Hand,
  answered: Send,
  error: CircleAlert,
  disconnected: Unplug,
  working: Loader,
  active: CirclePlay,
  completed: CircleCheck,
  idle: CirclePause,
};

export const AgentInboxRow: React.FC<{
  item: AgentInboxItem;
  canControl: boolean;
  onOpen: (item: AgentInboxItem) => void;
  onReview: (item: AgentInboxItem) => void;
  onStopped: () => void;
  /** The answer given on this screen, to be shown until the agent reacts. */
  answer?: { text: string; revision?: number };
  onAnswered: (runtime: RuntimeSession, text: string) => void;
}> = ({ item, canControl, onOpen, onReview, onStopped, answer, onAnswered }) => {
  const { t, i18n } = useTranslation();
  const Icon = ICONS[item.kind];
  const { runtime } = item;
  const activity =
    runtime.dynamic_title && runtime.dynamic_title !== item.title ? runtime.dynamic_title : '';
  const since = formatOpenedAgo(runtime.updated_at || runtime.started_at, i18n.language, '');
  const rawProvider = agentProvider(runtime);
  const harnessLabel = findHarnessProfile(rawProvider)?.name || rawProvider || '';
  return (
    <li className={styles.row} data-kind={item.kind} data-runtime-id={runtime.runtime_id}>
      <div className={styles.top}>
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
            {item.answered ? (
              <span className={styles.meta}>
                {answer?.revision === runtime.attention_revision
                  ? t('mobile.answeredWith', { answer: answer?.text })
                  : t('mobile.answered')}
              </span>
            ) : null}
          </span>
        </button>
        {canControl && item.kind !== 'disconnected' ? (
          <StopAgentButton
            runtimeId={runtime.runtime_id}
            agentId={runtime.agent_id}
            name={item.title}
            projectName={item.projectName}
            onStopped={onStopped}
          />
        ) : null}
      </div>
      {item.question && canControl ? (
        <div
          className={styles.reply}
          role="group"
          aria-label={t('mobile.replyTo', { agent: item.title, project: item.projectName })}
        >
          <AttentionReply
            // A new question must not inherit the state of the previous answer.
            key={`${runtime.attention_fingerprint}:${runtime.attention_revision}`}
            runtime={runtime}
            onOpenTerminal={() => onOpen(item)}
            onAnswered={(text) => onAnswered(runtime, text)}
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
