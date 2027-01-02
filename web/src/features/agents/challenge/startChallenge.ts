import { asArray } from '../../../lib/safeArray';
import { nexus } from '../../../nexus/api';
import { withAgentExecutionMode } from '../../../nexus/agentExecutionMode';

export interface ChallengeAccount {
  provider: string;
  profile: string;
}

export interface ChallengeRequest {
  projectId: string;
  name: string;
  specification: string;
  accounts: ChallengeAccount[];
}

const messageOf = (error: unknown) => (error instanceof Error ? error.message : String(error));

/**
 * One agent per account, each in its own worktree and asking before it acts,
 * all with the same words. A participant that fails is reported; the others go on.
 */
export async function startChallenge({
  projectId,
  name,
  specification,
  accounts,
}: ChallengeRequest): Promise<{ groupId: string; failed: string[] }> {
  const modes = asArray<Awaited<ReturnType<typeof nexus.listAgentModes>>[number]>(
    await nexus.listAgentModes(),
  );
  const mode = modes.find((item) => item.role === 'developer') ?? modes[0];
  const group = await nexus.createAgentGroup(projectId, {
    name,
    task: specification,
    worktree: '',
    feature: 'challenge',
  });
  const members: string[] = [];
  const failed: string[] = [];
  for (const [index, account] of accounts.entries()) {
    const label = `${account.provider} · ${account.profile}`;
    try {
      // Numbered, not named after the account: agent names reach shared links.
      const agent = await nexus.createAgent(projectId, `${name} · ${index + 1}`, mode?.role);
      members.push(agent.id);
      // Saved as each one exists: closing the page leaves none of them loose.
      await nexus.updateAgentGroup(projectId, { ...group, agent_ids: [...members] });
      await nexus.applyAgentConfig(agent.id, {
        provider: account.provider,
        profile: account.profile,
        isolation: 'worktree',
        agent_spec: mode?.agent_spec,
        options: withAgentExecutionMode(
          { agent_mode_id: mode?.id, role_type: mode?.role, execution_adapter: 'native_alias' },
          'Safe',
        ),
      });
      await nexus.askAgent(agent.id, specification, true);
    } catch (error) {
      failed.push(`${label}: ${messageOf(error)}`);
    }
  }
  return { groupId: group.id, failed };
}
