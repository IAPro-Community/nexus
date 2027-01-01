import React from 'react';
import { Bot, Plus, Search } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, EmptyState, InlineAlert, Spinner } from '../../design-system';
import { FeatureTour } from '../work/FeatureTour';
import { asArray } from '../../lib/safeArray';
import type { AgentSummary, FinishedAgent, MissionTarget } from '../../nexus/api';
import type { RuntimeReading } from '../../app/useNexusData';
import { AccountsGlance } from './AccountsGlance';
import { AgentInboxFilters } from './AgentInboxFilters';
import { AgentInboxSection as InboxSection, type InboxAnswers } from './AgentInboxSection';
import { AgentSummaryBand } from './AgentSummaryBand';
import {
  countNeedsYou,
  filterAgentInbox,
  type AgentInboxItem,
  type AgentInboxSection,
} from './agentInboxModel';
import { InstallAppInvite } from './InstallAppInvite';
import { PushInvite } from './PushInvite';
import { useInboxFilter } from './useInboxFilter';
import { useKeptScroll } from './useKeptScroll';
import { useSessionRole } from '../../shared/useSessionRole';
import { ReopenViaConnect } from '../../shared/ReopenViaConnect';
import styles from './AgentInbox.module.scss';

/** Below this the whole list fits a phone and filters only take space. */
const FILTER_FROM = 6;

/** Phone home: every agent of every project, the ones waiting for you first. */
export const AgentInbox: React.FC<{
  projectId: string;
  sections: AgentInboxSection[];
  reading: RuntimeReading;
  onRefresh: () => void;
  onSearch: () => void;
  onOpenAccounts: () => void;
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
  reading,
  onRefresh,
  onSearch,
  onOpenAccounts,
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
  const { t, i18n } = useTranslation();
  const { filter, change } = useInboxFilter();
  const [answers, setAnswers] = React.useState<InboxAnswers>({});
  const known = reading.at > 0;
  const scrollRef = useKeptScroll<HTMLDivElement>('agents', known);
  const role = useSessionRole();
  const titleRef = React.useRef<HTMLHeadingElement>(null);
  const viewer = role === 'viewer';
  const waiting = countNeedsYou(sections);
  const total = sections.reduce((sum, section) => sum + section.items.length, 0);
  const visible = total >= FILTER_FROM ? filterAgentInbox(sections, filter) : sections;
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
    <div
      ref={scrollRef}
      className={styles.inbox}
      data-reading={reading.state}
      data-feature-tour-scope
      data-tour="mobile-agent-inbox"
    >
      <header className={styles.header}>
        <div>
          <h1 ref={titleRef} tabIndex={-1}>
            {t('nav.agents')}
          </h1>
          <p className={styles.statusLine} role="status">
            <span
              className={styles.statusDot}
              data-waiting={waiting + missions > 0}
              data-unknown={summaryStatus !== 'ready' || reading.state !== 'ready'}
              aria-hidden="true"
            />
            <span>
              {waiting > 0
                ? t('mobile.waitingForYou', { count: waiting })
                : missions > 0
                  ? t('mobile.summary.missions', { count: missions })
                  : summaryStatus === 'ready' && reading.state === 'ready'
                    ? t('mobile.nobodyWaits')
                    : summaryStatus === 'loading'
                      ? t('mobile.summary.checking')
                      : t('mobile.summary.unavailable')}
            </span>
          </p>
        </div>
        <FeatureTour projectId={projectId} surface="mobile" headless />
        {viewer ? null : (
          <Button tone="brand" onClick={onNewAgent} data-tour="mobile-new-agent">
            <Plus size={16} strokeWidth={2.2} aria-hidden="true" />
            {t('mobile.newAgent')}
          </Button>
        )}
      </header>
      <button type="button" className={styles.search} data-tour="mobile-search" onClick={onSearch}>
        <Search size={18} strokeWidth={1.9} aria-hidden="true" />
        {t('mobile.search')}
      </button>
      {reading.state === 'stale' ? (
        <div className={styles.stale}>
          <InlineAlert tone="warning" title={t('mobile.stale.title')}>
            {known
              ? t('mobile.stale.since', {
                  time: new Intl.DateTimeFormat(i18n.language, { timeStyle: 'short' }).format(
                    reading.at,
                  ),
                })
              : t('mobile.stale.never')}{' '}
            <Button size="sm" onClick={onRefresh}>
              {t('common.retry')}
            </Button>{' '}
            <ReopenViaConnect />
          </InlineAlert>
        </div>
      ) : null}
      {viewer ? <InlineAlert tone="info">{t('mobile.viewerNotice')}</InlineAlert> : null}
      {waiting === 0 ? band : null}
      {/* Whoever is waiting comes first; the offer can follow. */}
      {waiting === 0 && (
        <>
          <PushInvite />
          <InstallAppInvite />
        </>
      )}
      {total >= FILTER_FROM ? (
        <AgentInboxFilters sections={sections} filter={filter} onChange={change} />
      ) : null}
      {!known && reading.state === 'loading' ? (
        <Spinner label={t('mobile.summary.checking')} />
      ) : null}
      {total > 0 && visible.length === 0 ? (
        <EmptyState icon={<Bot size={28} aria-hidden="true" />} title={t('mobile.filter.none')} />
      ) : null}
      {known && total === 0 ? (
        <EmptyState
          icon={<Bot size={28} aria-hidden="true" />}
          title={t('mobile.emptyTitle')}
          hint={viewer ? undefined : t('mobile.emptyHint')}
        />
      ) : null}
      {visible.map((section) => (
        <React.Fragment key={section.kind}>
          <InboxSection
            section={section}
            canControl={role === 'controller'}
            expanded={filter.kind === section.kind}
            onOpen={onOpen}
            onReview={onReview}
            onStopped={onRefresh}
            answers={answers}
            onAnswered={(runtime, text) =>
              setAnswers((known) => ({
                ...known,
                [runtime.runtime_id]: { text, revision: runtime.attention_revision },
              }))
            }
          />
          {section.kind === 'needs_user' ? band : null}
        </React.Fragment>
      ))}
      <AccountsGlance onOpen={onOpenAccounts} />
      {waiting > 0 && (
        <>
          <PushInvite />
          <InstallAppInvite />
        </>
      )}
    </div>
  );
};
