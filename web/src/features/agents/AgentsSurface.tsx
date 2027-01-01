import React, { useMemo, useState } from 'react';
import { Bot } from 'lucide-react';
import { useTranslation } from 'react-i18next';
import { Button, ConfirmDialog, Dialog, EmptyState, InlineAlert } from '../../design-system';
import { TaskPreparationDialog } from '../../components/TaskPreparationDialog';
import { nexus } from '../../nexus/api';
import { ResourcePicker } from '../../nexus/ResourcePicker';
import type { Agent, AgentGroup, Project, RuntimeSession } from '../../types';
import { listSurfaces } from '../../workspace/model';
import { useWorkspace } from '../../workspace/WorkspaceProvider';
import { FeatureTour } from '../work/FeatureTour';
import { AgentGroupSummary } from './AgentGroupSummary';
import { AgentRosterTable } from './AgentRosterTable';
import { AgentsToolbar } from './AgentsToolbar';
import { ChangeCollisionsCard } from './ChangeCollisionsCard';
import { ChallengeComparison } from './challenge/ChallengeComparison';
import { ParallelChallengeDialog } from './challenge/ParallelChallengeDialog';
import { CreateGroupDialog } from './CreateGroupDialog';
import { useOptionalFeatures } from '../../app/composerFlowFlag';
import { DirectorAgentPanel } from './DirectorAgentPanel';
import { DirectorFleetPanel } from './DirectorFleetPanel';
import { ProjectDiffDialog } from './ProjectDiffDialog';
import { filterAgentsByGroup } from './agentGroupsModel';
import { agentTerminalSurfaceKey, isAgentSurfaceOpen } from './agentParkingModel';
import {
  byUrgency,
  countRoster,
  rosterRow,
  searchRoster,
  type RosterFilter,
} from './agentRosterModel';
import { askActionForStatus } from './askAgentModel';
import { useAgentGroups } from './useAgentGroups';
import { useAgentLifecycle } from './useAgentLifecycle';
import styles from './AgentsSurface.module.scss';

export const AgentsSurface: React.FC<{
  project: Project;
  agents: Agent[];
  runtimes: RuntimeSession[];
  refresh: () => Promise<void>;
  onTerminal: (agent: Agent) => void;
  onConfigure: (agent: Agent) => void;
  onNewAgent?: () => void;
  onRemoved?: (agentId: string) => void;
  /** Keeps the inspector open in a window beside the work. */
  onKeepInspector?: (agent: Agent) => void;
}> = ({
  project,
  agents,
  runtimes,
  refresh,
  onTerminal,
  onConfigure,
  onNewAgent,
  onRemoved,
  onKeepInspector,
}) => {
  const { t } = useTranslation();
  const workspace = useWorkspace();
  const [error, setError] = useState('');
  const [filter, setFilter] = useState<RosterFilter>('all');
  const [query, setQuery] = useState('');
  const [groupFilter, setGroupFilter] = useState('all');
  const [scanRevision, setScanRevision] = useState(0);
  const [askAgent, setAskAgent] = useState<Agent | null>(null);
  const [inspected, setInspected] = useState<Agent | null>(null);
  const [agentToDelete, setAgentToDelete] = useState<Agent | null>(null);
  const [groupToDelete, setGroupToDelete] = useState<AgentGroup | null>(null);
  const [open, setOpen] = useState<'' | 'group' | 'fleet' | 'diff' | 'challenge'>('');
  const [comparing, setComparing] = useState('');
  const challengeEnabled = useOptionalFeatures().FLAGS.PARALLEL_CHALLENGE;
  const groups = useAgentGroups(project.id, setError);
  const lifecycle = useAgentLifecycle(refresh, setError, onRemoved);

  const inGroup = useMemo(() => {
    const members = filterAgentsByGroup(agents || [], groups.groups, groupFilter);
    const rows = members.map((agent) => rosterRow(agent, runtimes || []));
    const order = groups.groups.find((group) => group.id === groupFilter)?.agent_ids;
    // Inside a group the person's own order wins over urgency.
    return order
      ? rows.sort((left, right) => order.indexOf(left.agent.id) - order.indexOf(right.agent.id))
      : byUrgency(rows);
  }, [agents, runtimes, groups.groups, groupFilter]);
  const visible = searchRoster(inGroup, query).filter(
    (row) => filter === 'all' || row.bucket === filter,
  );
  const selectedGroup = groups.groups.find((group) => group.id === groupFilter);
  const openKeys = listSurfaces(workspace.model.root).map((item) => item.logicalKey || item.id);
  const filtered = filter !== 'all' || groupFilter !== 'all' || query.trim() !== '';
  const close = () => setOpen('');

  return (
    <div className="nx-surface-scroll">
      <div className={styles.page} data-feature-tour-scope="agent-groups">
        <h1 className="nx-sr-only">{t('nav.agents')}</h1>
        <AgentsToolbar
          empty={agents.length === 0}
          counts={countRoster(inGroup)}
          filter={filter}
          onFilter={setFilter}
          query={query}
          onQuery={setQuery}
          groups={groups.groups}
          groupFilter={groupFilter}
          onGroupFilter={setGroupFilter}
          onCreateGroup={() => setOpen('group')}
          onReviewDiff={() => setOpen('diff')}
          onChallenge={challengeEnabled ? () => setOpen('challenge') : undefined}
          onRefresh={() => {
            setScanRevision((value) => value + 1);
            void refresh();
          }}
          onNewAgent={agents.length > 0 ? onNewAgent : undefined}
        />

        {error ? <InlineAlert tone="danger">{error}</InlineAlert> : null}
        <ChangeCollisionsCard
          projectId={project.id}
          revision={scanRevision}
          onCompare={() => setOpen('diff')}
        />
        {selectedGroup ? (
          <AgentGroupSummary
            group={selectedGroup}
            onDelete={() => setGroupToDelete(selectedGroup)}
            onCompare={() => setComparing(selectedGroup.id)}
          />
        ) : null}

        {visible.length > 0 ? (
          <AgentRosterTable
            rows={visible}
            groups={groups.groups}
            busy={lifecycle.busy}
            isTerminalOpen={(agent) => isAgentSurfaceOpen(openKeys, agent.id)}
            onTerminal={onTerminal}
            onLaunch={(row) => void lifecycle.act(row.agent, row.action)}
            actions={{
              onStop: (agent) => void lifecycle.act(agent, 'stop'),
              onPrepareTask: setAskAgent,
              onInspect: setInspected,
              onHideTerminal: (agent) => workspace.close(agentTerminalSurfaceKey(agent.id)),
              onConfigure,
              onRemove: setAgentToDelete,
              onAssignGroup: (agent, groupId) => void groups.assign(agent.id, groupId),
              onMove: (group, agent, delta) => void groups.reorder(group, agent.id, delta),
            }}
          />
        ) : filtered && agents.length > 0 ? (
          <EmptyState
            icon={<Bot size={28} aria-hidden="true" />}
            title={t('agents.emptyFilter')}
            action={
              <Button
                onClick={() => {
                  setFilter('all');
                  setGroupFilter('all');
                  setQuery('');
                }}
              >
                {t('agents.clearFilters')}
              </Button>
            }
          />
        ) : (
          <EmptyState
            icon={<Bot size={28} aria-hidden="true" />}
            title={t('agents.empty')}
            hint={t('agents.emptyHint')}
            action={
              onNewAgent ? (
                <Button tone="brand" onClick={onNewAgent}>
                  {t('agents.new')}
                </Button>
              ) : undefined
            }
          />
        )}

        {agents.length > 0 ? (
          <section className={styles.block} aria-labelledby="agents-fleet-title">
            <div className={styles.blockCopy}>
              <h2 className={styles.blockTitle} id="agents-fleet-title">
                {t('director.fleetOpen')}
              </h2>
              <span className={styles.muted}>{t('agents.fleetHint')}</span>
            </div>
            <Button onClick={() => setOpen('fleet')}>{t('agents.fleetOpen')}</Button>
          </section>
        ) : null}
        <FeatureTour projectId={project.id} surface="agents" compact />
      </div>

      <ParallelChallengeDialog
        open={open === 'challenge'}
        projectId={project.id}
        onClose={close}
        onStarted={(groupId, failed) => {
          close();
          if (failed.length) setError(failed.join(' · '));
          void groups.reload();
          void refresh();
          setGroupFilter(groupId);
          setComparing(groupId);
        }}
      />
      <Dialog
        open={comparing !== ''}
        onClose={() => setComparing('')}
        title={t('challenge.compareTitle')}
        wide
      >
        {comparing ? <ChallengeComparison projectId={project.id} groupId={comparing} /> : null}
      </Dialog>
      <CreateGroupDialog
        open={open === 'group'}
        onClose={close}
        onCreate={async (draft) => {
          setGroupFilter((await groups.create(draft)).id);
        }}
      />
      <Dialog open={open === 'fleet'} onClose={close} title={t('director.fleetTitle')} wide>
        {open === 'fleet' ? (
          <DirectorFleetPanel
            key={project.id}
            projectId={project.id}
            agents={agents}
            onInspect={(agent) => {
              close();
              setInspected(agent);
            }}
          />
        ) : null}
      </Dialog>
      <Dialog
        open={Boolean(inspected)}
        onClose={() => setInspected(null)}
        title={t('director.title')}
        wide
      >
        {inspected ? (
          <DirectorAgentPanel
            key={inspected.id}
            agent={inspected}
            onPrepare={() => {
              setInspected(null);
              setAskAgent(inspected);
            }}
            onTerminal={() => {
              setInspected(null);
              onTerminal(inspected);
            }}
            onDetach={
              onKeepInspector &&
              (() => {
                setInspected(null);
                onKeepInspector(inspected);
              })
            }
          />
        ) : null}
      </Dialog>
      <TaskPreparationDialog
        open={Boolean(askAgent)}
        agentId={askAgent?.id || ''}
        agentName={askAgent?.name}
        projectId={askAgent?.project_id}
        startIfNeeded={askActionForStatus(askAgent?.status || 'STOPPED').startIfNeeded}
        onClose={() => setAskAgent(null)}
        onSubmit={async (prompt, skills, startIfNeeded, contextFingerprintId) => {
          if (!askAgent) return;
          await nexus.askAgent(askAgent.id, prompt, startIfNeeded, skills, {
            projectId: askAgent.project_id,
            contextFingerprintId: contextFingerprintId || '',
          });
          await refresh();
          onTerminal(askAgent);
        }}
      />
      <Dialog
        open={Boolean(lifecycle.resourceAgent)}
        onClose={lifecycle.cancelResource}
        title={t('overview.chooseAccount', { name: lifecycle.resourceAgent?.name ?? '' })}
        wide
      >
        <ResourcePicker
          agentId={lifecycle.resourceAgent?.id}
          onSelected={lifecycle.startWithResource}
        />
      </Dialog>
      <ConfirmDialog
        open={Boolean(agentToDelete)}
        title={t('agents.confirmRemoveTitle')}
        description={t('agents.confirmRemove', { name: agentToDelete?.name || agentToDelete?.id })}
        onConfirm={() => {
          if (agentToDelete) void lifecycle.remove(agentToDelete);
          setAgentToDelete(null);
        }}
        onCancel={() => setAgentToDelete(null)}
      />
      <ConfirmDialog
        open={Boolean(groupToDelete)}
        title={t('agents.groupsDelete')}
        description={t('agents.groupsDeleteConfirm', { name: groupToDelete?.name || '' })}
        onConfirm={async () => {
          const group = groupToDelete;
          setGroupToDelete(null);
          if (group && (await groups.remove(group.id))) setGroupFilter('all');
        }}
        onCancel={() => setGroupToDelete(null)}
      />
      <ProjectDiffDialog
        open={open === 'diff'}
        onClose={close}
        project={project}
        agents={agents}
        onSentToAgent={(agent) => {
          void refresh();
          onTerminal(agent);
        }}
      />
    </div>
  );
};
