import React, { useContext, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { api } from '../../api';
import { Button, Dialog, InlineAlert } from '../../design-system';
import { ResourcePicker } from '../../nexus/ResourcePicker';
import { ProjectHeadContext } from '../../nexus/useProjectHead';
import { useSessionRole } from '../../shared/useSessionRole';
import { useCompactViewport } from '../../shared/useCompactViewport';
import type { Agent, MissionRun, Project, RuntimeSession } from '../../types';
import { ProjectDiffDialog } from '../agents/ProjectDiffDialog';
import { ProjectCreateActions } from '../projects/ProjectCreateActions';
import { AccountCapacityList } from '../usage/AccountCapacityList';
import { FeatureTour } from '../work/FeatureTour';
import { DecisionsCard } from './DecisionsCard';
import { IdleAgentsCard } from './IdleAgentsCard';
import { OngoingWorkCard } from './OngoingWorkCard';
import { OverviewCard } from './OverviewCard';
import {
  buildOverviewResume,
  ongoingWork,
  pendingDecisions,
  runsNeedingYou,
  type ResumeItem,
} from './overviewResumeModel';
import { attachOverviewRuntime } from './overviewRuntimeActions';
import { ProviderReadinessBanner } from './ProviderReadinessBanner';
import { ReviewCard } from './ReviewCard';
import { useAgentLaunch } from './useAgentLaunch';
import styles from './ProjectOverviewSurface.module.scss';

export const ProjectOverviewSurface: React.FC<{
  project: Project;
  agents: Agent[];
  runtimes?: RuntimeSession[];
  flowRuns?: MissionRun[];
  onOpenAgent: (agent: Agent, runtimeId?: string) => void;
  onNewAISession: () => void;
  onProjectShell: () => void;
  onAttachRuntime: (runtime: RuntimeSession) => void;
  onOpenAgents?: () => void;
  onOpenRun?: (run: MissionRun) => void;
  onOpenResources?: () => void;
  onNewAgent?: () => void;
  onConfigureAgent?: (agent: Agent) => void;
  refreshAgents?: () => Promise<void>;
  onStartAgent?: (agent: Agent) => Promise<{ runtime?: RuntimeSession } | void>;
  onRecoverAgent?: (agent: Agent) => Promise<{ runtime?: RuntimeSession } | void>;
}> = ({
  project,
  agents,
  runtimes = [],
  flowRuns = [],
  onOpenAgent,
  onNewAISession,
  onProjectShell,
  onAttachRuntime,
  onOpenAgents,
  onOpenRun,
  onOpenResources,
  onNewAgent,
  onConfigureAgent,
  refreshAgents,
  onStartAgent,
  onRecoverAgent,
}) => {
  const { t } = useTranslation();
  const head = useContext(ProjectHeadContext);
  const role = useSessionRole();
  const compact = useCompactViewport();
  const [stopping, setStopping] = useState('');
  const [diffOpen, setDiffOpen] = useState(false);
  const [diffRevision, setDiffRevision] = useState(0);
  const launch = useAgentLaunch({ onOpenAgent, refreshAgents, onStartAgent, onRecoverAgent });

  const agentList = Array.isArray(agents) ? agents : [];
  const items = buildOverviewResume(project.id, runtimes, agentList, project.canonical_path);
  const decisions = pendingDecisions(items);
  const ongoing = ongoingWork(items);
  const live = new Set([...decisions, ...ongoing].map((item) => item.agent?.id));
  const idle = agentList.filter((agent) => !live.has(agent.id));

  const open = ({ runtime, agent }: ResumeItem) =>
    attachOverviewRuntime(runtime, agent, { onOpenAgent, onAttachRuntime });

  const stop = async (runtime: RuntimeSession) => {
    setStopping(runtime.runtime_id);
    launch.setError('');
    try {
      await api.stopRuntime(runtime.runtime_id);
      await refreshAgents?.();
    } catch (error) {
      launch.setError(error instanceof Error ? error.message : String(error));
    } finally {
      setStopping('');
    }
  };

  return (
    <div className={`nx-surface-scroll ${styles.page}`} data-feature-tour-scope="overview">
      {onOpenResources && <ProviderReadinessBanner onOpenAccounts={onOpenResources} />}
      {launch.error ? <InlineAlert tone="danger">{launch.error}</InlineAlert> : null}

      <div className={styles.columns}>
        <div className={styles.main}>
          <DecisionsCard
            items={decisions}
            runs={onOpenRun ? runsNeedingYou(project.id, flowRuns) : []}
            canReply={role === 'controller'}
            onOpen={open}
            onOpenRun={(run) => onOpenRun?.(run)}
            action={
              <FeatureTour projectId={project.id} surface="overview" compact headless={compact} />
            }
          />
          <OngoingWorkCard
            items={ongoing}
            stopping={stopping}
            onOpen={open}
            onStop={(runtime) => void stop(runtime)}
            onOpenAgents={onOpenAgents}
          >
            <ProjectCreateActions
              onNewAgent={onNewAgent}
              onNewAISession={onNewAISession}
              onProjectShell={onProjectShell}
              size="md"
              className={styles.create}
            />
          </OngoingWorkCard>
          {idle.length > 0 ? (
            <IdleAgentsCard
              agents={idle}
              busy={launch.busy}
              onOpen={(agent) => onOpenAgent(agent)}
              onStart={(agent) => void launch.start(agent)}
              onRecover={(agent) => void launch.recover(agent)}
              onConfigure={onConfigureAgent}
            />
          ) : null}
        </div>

        <div className={styles.side}>
          {onOpenResources ? (
            <OverviewCard
              id="overview-capacity-title"
              title={t('overview.capacity')}
              action={
                <Button size="sm" tone="ghost" onClick={onOpenResources}>
                  {t('nav.resources')}
                </Button>
              }
            >
              <AccountCapacityList />
            </OverviewCard>
          ) : null}
          <ReviewCard
            key={project.id}
            projectId={project.id}
            branch={head?.projectId === project.id ? head.label : t('git.branchUnknown')}
            revision={diffRevision}
            onReview={() => setDiffOpen(true)}
          />
        </div>
      </div>

      <Dialog
        open={Boolean(launch.resourceAgent)}
        onClose={launch.cancelResource}
        title={t('overview.chooseAccount', { name: launch.resourceAgent?.name ?? '' })}
        wide
      >
        <ResourcePicker
          agentId={launch.resourceAgent?.id}
          onSelected={() => launch.startWithResource()}
        />
      </Dialog>
      <ProjectDiffDialog
        open={diffOpen}
        onClose={() => {
          setDiffOpen(false);
          setDiffRevision((value) => value + 1);
        }}
        project={project}
        agents={agentList}
        onSentToAgent={(agent) => {
          void refreshAgents?.();
          onOpenAgent(agent);
        }}
      />
    </div>
  );
};
