import React from 'react';
import { Bot, Plus } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, EmptyState, InlineAlert } from '../../design-system';
import { FeatureTour } from '../work/FeatureTour';
import { asArray } from '../../lib/safeArray';
import type { AgentSummary, FinishedAgent, MissionTarget } from '../../nexus/api';
import { AgentInboxRow } from './AgentInboxRow';
import { AgentSummaryBand } from './AgentSummaryBand';
import { countNeedsYou, type AgentInboxItem, type AgentInboxSection } from './agentInboxModel';
import { InstallAppInvite } from './InstallAppInvite';
import { PushInvite } from './PushInvite';
import { useSessionRole } from '../../shared/useSessionRole';
import styles from './AgentInbox.module.scss';

/** Phone home: every agent of every project, the ones waiting for you first. */
export const AgentInbox: React.FC<{
  projectId: string;
  sections: AgentInboxSection[];
  onOpen: (item: AgentInboxItem) => void;
  onNewAgent: () => void;
  onReview: (item: AgentInboxItem) => void;
  summary: AgentSummary | null;
  summaryStatus: 'loading' | 'ready' | 'unavailable';
  /** Ends not opened nor dismissed on this phone. */
  finished: FinishedAgent[];
  onOpenFinished: (item: FinishedAgent) => void;
  onDismissFinished: (items: FinishedAgent[]) => void;
  /** Absent while missions are turned off. */
  onOpenMissions?: (target?: MissionTarget) => void;
}> = ({
  projectId,
  sections,
  onOpen,
  onNewAgent,
  onReview,
  summary,
  summaryStatus,
  finished,
  onOpenFinished,
  onDismissFinished,
  onOpenMissions,
}) => {
  const { t } = useTranslation();
  const role = useSessionRole();
  const titleRef = React.useRef<HTMLHeadingElement>(null);
  const viewer = role === 'viewer';
  const waiting = countNeedsYou(sections);
  const missions = onOpenMissions ? (summary?.missions ?? 0) : 0;
  const missionTargets = asArray<MissionTarget>(summary?.mission_targets);
  // News never pushes down a question that waits for an answer.
  const band = (
    <AgentSummaryBand
      missions={missions}
      missionTargets={missionTargets}
      finished={finished}
      account={summary?.account}
      onOpenMissions={onOpenMissions}
      onOpen={onOpenFinished}
      onDismiss={(items) => {
        onDismissFinished(items);
        requestAnimationFrame(() => titleRef.current?.focus());
      }}
    />
  );
  return (
    <div className={styles.inbox} data-feature-tour-scope data-tour="mobile-agent-inbox">
      <header className={styles.header}>
        <div>
          <h1 ref={titleRef} tabIndex={-1}>
            {t('nav.agents')}
          </h1>
          <p className={styles.statusLine} role="status">
            <span
              className={styles.statusDot}
              data-waiting={waiting + missions > 0}
              aria-hidden="true"
            />
            <span>
              {waiting > 0
                ? t('mobile.waitingForYou', { count: waiting })
                : missions > 0
                  ? t('mobile.summary.missions', { count: missions })
                  : summaryStatus === 'ready'
                    ? t('mobile.nobodyWaits')
                    : summaryStatus === 'loading'
                      ? t('mobile.summary.checking')
                      : t('mobile.summary.unavailable')}
            </span>
          </p>
        </div>
        <FeatureTour projectId={projectId} surface="mobile" compact />
        {viewer ? null : (
          <Button tone="brand" onClick={onNewAgent} data-tour="mobile-new-agent">
            <Plus size={16} strokeWidth={2.2} aria-hidden="true" />
            {t('mobile.newAgent')}
          </Button>
        )}
      </header>
      {viewer ? <InlineAlert tone="info">{t('mobile.viewerNotice')}</InlineAlert> : null}
      {waiting === 0 ? band : null}
      {/* Whoever is waiting comes first; the offer can follow. */}
      {waiting === 0 && (
        <>
          <PushInvite />
          <InstallAppInvite />
        </>
      )}
      {sections.length === 0 ? (
        <EmptyState
          icon={<Bot size={28} aria-hidden="true" />}
          title={t('mobile.emptyTitle')}
          hint={viewer ? undefined : t('mobile.emptyHint')}
        />
      ) : null}
      {sections.map((section) => (
        <React.Fragment key={section.kind}>
          <section aria-labelledby={`nx-inbox-${section.kind}`}>
            <h2 id={`nx-inbox-${section.kind}`}>
              {t(`mobile.section.${section.kind}`)} <span>{section.items.length}</span>
            </h2>
            <ul>
              {section.items.map((item) => (
                <AgentInboxRow
                  key={item.runtime.runtime_id}
                  item={item}
                  canReply={role === 'controller'}
                  onOpen={onOpen}
                  onReview={onReview}
                />
              ))}
            </ul>
          </section>
          {section.kind === 'needs_user' ? band : null}
        </React.Fragment>
      ))}
      {waiting > 0 && (
        <>
          <PushInvite />
          <InstallAppInvite />
        </>
      )}
    </div>
  );
};
