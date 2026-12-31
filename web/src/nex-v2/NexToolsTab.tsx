import React, { Suspense } from 'react';
import { NexDailyRoutines } from './NexDailyRoutines';
import type { NexV2HudState } from './nexV2Types';
import styles from './NexNowTab.module.scss';

const NexSourceSearch = React.lazy(() => import('./NexSourceSearch'));
const NexLocalNotes = React.lazy(() => import('./NexLocalNotes'));

export interface NexToolsTabProps {
  hudState: NexV2HudState | null;
  offline: boolean;
  privacyMode: boolean;
}

/** Notes, project sources and daily routines. All of it stays on this machine. */
export const NexToolsTab: React.FC<NexToolsTabProps> = ({ hudState, offline, privacyMode }) => {
  if (!hudState) return null;
  const projectId = hudState.project_id ?? '';
  return (
    <div className={styles.stack} data-nex-tools>
      {!privacyMode && (
        <Suspense fallback={null}>
          <NexSourceSearch key={JSON.stringify(['sources', projectId])} projectId={projectId} />
          <NexLocalNotes key={projectId} projectId={projectId} privacy={privacyMode} />
        </Suspense>
      )}
      <NexDailyRoutines
        key={`routines:${projectId}`}
        hud={hudState}
        offline={offline}
        privacy={privacyMode}
      />
    </div>
  );
};
