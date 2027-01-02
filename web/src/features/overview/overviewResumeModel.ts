import { typedAgentTitle } from '../../shared/runtimeAgent';
import { wasAttentionAnswered } from '../../shared/attentionAnswered';
import { asksSomething } from '../../shared/runtimeStatus';
import type { Agent, MissionRun, Project, RuntimeSession } from '../../types';

export type ResumeLane = 'needsYou' | 'active' | 'recoverable' | 'recent';

export interface ResumeItem {
  lane: ResumeLane;
  runtime: RuntimeSession;
  agent?: Agent;
}

const activeStates = new Set(['STARTING', 'RUNNING', 'HANDOFF']);
const recoverableStates = new Set(['FAILED', 'STALE', 'STOPPED']);

export function buildOverviewResume(
  projectId: string,
  runtimes: RuntimeSession[],
  agents: Agent[],
  projectPath: string,
): ResumeItem[] {
  const agentById = new Map(
    (Array.isArray(agents) ? agents : [])
      .filter((agent) => agent.project_id === projectId)
      .map((agent) => [agent.id, agent]),
  );
  return (Array.isArray(runtimes) ? runtimes : [])
    .filter((runtime) => {
      // Project IDs win. For legacy sessions without an ID, a matching title
      // or a shared directory prefix cannot establish ownership.
      if (runtime.project_id) return runtime.project_id === projectId;
      if (runtime.agent_id) return agentById.has(runtime.agent_id);
      return (
        runtime.workspace === projectId ||
        (Boolean(projectPath) && runtime.workspace === projectPath)
      );
    })
    .map((runtime) => {
      const agent = runtime.agent_id ? agentById.get(runtime.agent_id) : undefined;
      const lane: ResumeLane = asksSomething(runtime)
        ? 'needsYou'
        : activeStates.has(runtime.state)
          ? 'active'
          : recoverableStates.has(runtime.state) || agent?.status === 'RECOVERABLE'
            ? 'recoverable'
            : 'recent';
      return { lane, runtime, agent };
    })
    .sort(
      (a, b) => Date.parse(b.runtime.started_at || '') - Date.parse(a.runtime.started_at || ''),
    );
}

const isLive = ({ runtime }: ResumeItem) => !recoverableStates.has(runtime.state);

/** Live sessions whose question nobody has answered yet. */
export function pendingDecisions(items: ResumeItem[]): ResumeItem[] {
  return items.filter(
    (item) => item.lane === 'needsYou' && isLive(item) && !wasAttentionAnswered(item.runtime),
  );
}

/** Every other live session: nothing is hidden, only told apart. */
export function ongoingWork(items: ResumeItem[]): ResumeItem[] {
  const pending = new Set(pendingDecisions(items));
  return items.filter((item) => isLive(item) && !pending.has(item));
}

/** Flow runs of the project stopped on a question only a person can answer. */
export function runsNeedingYou(projectId: string, runs: MissionRun[]): MissionRun[] {
  return (Array.isArray(runs) ? runs : []).filter(
    (run) => run.project_id === projectId && run.needs_human && !run.needs_human.resolved,
  );
}

/** The number on the side menu: always the same as the list on the home page. */
export function countOverviewDecisions(
  project: Project,
  runtimes: RuntimeSession[],
  agents: Agent[],
  runs: MissionRun[],
): number {
  const items = buildOverviewResume(project.id, runtimes, agents, project.canonical_path);
  return pendingDecisions(items).length + runsNeedingYou(project.id, runs).length;
}

/** Short name of a session, without falling back to an internal id. */
export function resumeTitle({ agent, runtime }: ResumeItem): string {
  return (
    agent?.name ||
    typedAgentTitle(runtime) ||
    runtime.title ||
    runtime.dynamic_title ||
    runtime.provider_id ||
    ''
  );
}
