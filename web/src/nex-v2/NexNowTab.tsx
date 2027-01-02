import React from 'react';
import { NexAttentionTab, type NexAttentionTabProps } from './NexAttentionTab';
import { NexResourcesTab, type NexResourcesTabProps } from './NexResourcesTab';
import styles from './NexNowTab.module.scss';

export type NexNowTabProps = NexAttentionTabProps & NexResourcesTabProps;

/** What needs the person first, then quotas and costs. */
export const NexNowTab: React.FC<NexNowTabProps> = ({
  hudState,
  modelWatch,
  offline,
  privacyMode,
  events,
  onAckAlert,
  onSnoozeAlert,
  onOpenSession,
}) => (
  <div className={styles.stack}>
    <NexAttentionTab
      hudState={hudState}
      events={events}
      privacyMode={privacyMode}
      onAckAlert={onAckAlert}
      onSnoozeAlert={onSnoozeAlert}
      onOpenSession={onOpenSession}
    />
    <NexResourcesTab
      hudState={hudState}
      modelWatch={modelWatch}
      offline={offline}
      privacyMode={privacyMode}
    />
  </div>
);
