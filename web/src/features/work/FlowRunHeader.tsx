import React, { useState } from 'react';
import { Pause, PenLine, Play, Square, TerminalSquare } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Badge, Button, ConfirmDialog } from '../../design-system';
import type { MissionRun } from '../../types';
import styles from './FlowEditor.module.scss';
import { flowRunStateFromMission } from './flowRunModel';
import { terminalMissionStates, toneFor } from './flowRunPresentation';
import type { FlowRunController } from './useFlowRun';

/** Where the run is now and what can be done about it. */
export const FlowRunHeader: React.FC<{
  run: MissionRun;
  title: string;
  flow: FlowRunController;
  canReplan: boolean;
}> = ({ run, title, flow, canReplan }) => {
  const { t } = useTranslation();
  const [canceling, setCanceling] = useState(false);
  const { steps, current } = flow;
  const busy = Boolean(flow.busy);
  const state = flowRunStateFromMission(run.state);
  const finished = terminalMissionStates.has(run.state);
  // Maestro owns its runs: Nexus only shows them.
  const canAct = (!run.execution_owner || run.execution_owner === 'NEXUS') && !finished;
  const paused = run.state === 'PAUSED';
  const blocked = run.state === 'BLOCKED_NEEDS_USER';

  return (
    <header className={styles.header}>
      <div className={styles.title} data-tour="flow-run-status">
        <h2>{title}</h2>
        <p role="status">
          {t('flowRun.stepsDone', {
            done: steps.filter((step) => step.state === 'VERIFIED').length,
            count: steps.length,
          })}{' '}
          {!finished && current ? t('flowRun.now', { title: current.title }) : ''}
        </p>
        {run.execution_owner === 'MAESTRO' ? <p>{t('flowRun.maestroOwns')}</p> : null}
      </div>
      <Badge tone={paused ? 'warning' : toneFor(state)}>
        {t(paused ? 'flowRun.paused' : `flow.state.${state}`)}
      </Badge>
      <div className={styles.buttons} data-tour="flow-run-actions">
        {canAct && paused ? (
          <Button
            tone="brand"
            data-mutation-action="resume"
            disabled={busy}
            onClick={() => void flow.resume()}
          >
            <Play size={14} aria-hidden="true" /> {t('flowRun.resume')}
          </Button>
        ) : null}
        {canAct && !paused && !blocked ? (
          <>
            <Button data-mutation-action="pause" disabled={busy} onClick={() => void flow.pause()}>
              <Pause size={14} aria-hidden="true" /> {t('flowRun.pause')}
            </Button>
            <Button
              data-mutation-action="take-control"
              disabled={busy}
              title={t('flowRun.takeControlHint')}
              onClick={() => void flow.takeControl()}
            >
              <TerminalSquare size={14} aria-hidden="true" /> {t('flowRun.takeControl')}
            </Button>
          </>
        ) : null}
        {canAct && canReplan ? (
          <Button
            data-mutation-action="planning-review"
            disabled={busy}
            title={t('flowRun.replanHint')}
            onClick={() => void flow.replan()}
          >
            <PenLine size={14} aria-hidden="true" />{' '}
            {t(flow.busy === 'replan' ? 'flowRun.replanning' : 'flow.requestChange')}
          </Button>
        ) : null}
        {canAct ? (
          <Button
            tone="danger"
            data-mutation-action="cancel"
            disabled={busy}
            onClick={() => setCanceling(true)}
          >
            <Square size={14} aria-hidden="true" /> {t('flowRun.cancel')}
          </Button>
        ) : null}
      </div>
      <ConfirmDialog
        open={canceling}
        title={t('flowRun.cancel')}
        description={t('flowRun.cancelConfirm', { title })}
        confirmLabel={t('flowRun.cancel')}
        cancelLabel={t('flowRun.keepRunning')}
        onCancel={() => setCanceling(false)}
        onConfirm={() => {
          setCanceling(false);
          void flow.cancel();
        }}
      />
    </header>
  );
};
