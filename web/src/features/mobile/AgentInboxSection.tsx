import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import { Button } from '../../design-system';
import { AgentInboxRow } from './AgentInboxRow';
import type { RuntimeSession } from '../../types';
import type { AgentInboxItem, AgentInboxSection as Section } from './agentInboxModel';

export type InboxAnswers = Record<string, { text: string; revision?: number }>;

const SHOWN = 5;
/** Whoever needs a person is never folded away. */
const ALWAYS_OPEN = new Set(['needs_user', 'answered', 'error']);

export const AgentInboxSection: React.FC<{
  section: Section;
  canControl: boolean;
  /** The person asked for this group: show all of it. */
  expanded: boolean;
  onOpen: (item: AgentInboxItem) => void;
  onReview: (item: AgentInboxItem) => void;
  onStopped: () => void;
  answers: InboxAnswers;
  onAnswered: (runtime: RuntimeSession, text: string) => void;
}> = ({ section, canControl, expanded, onOpen, onReview, onStopped, answers, onAnswered }) => {
  const { t } = useTranslation();
  const [open, setOpen] = useState(false);
  const all = open || expanded || ALWAYS_OPEN.has(section.kind);
  const items = all ? section.items : section.items.slice(0, SHOWN);
  const hidden = section.items.length - items.length;
  const headingId = `nx-inbox-${section.kind}`;
  return (
    <section aria-labelledby={headingId}>
      <h2 id={headingId}>
        {t(`mobile.section.${section.kind}`)} <span>{section.items.length}</span>
      </h2>
      <ul>
        {items.map((item) => (
          <AgentInboxRow
            key={item.runtime.runtime_id}
            item={item}
            canControl={canControl}
            onOpen={onOpen}
            onReview={onReview}
            onStopped={onStopped}
            answer={answers[item.runtime.runtime_id]}
            onAnswered={onAnswered}
          />
        ))}
      </ul>
      {hidden > 0 ? (
        <Button tone="ghost" onClick={() => setOpen(true)}>
          {t('mobile.showMore', { count: hidden })}
        </Button>
      ) : null}
    </section>
  );
};
