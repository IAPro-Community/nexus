import type { Agent, Project } from '../../types';
import type { ProjectOutlineAttention } from './useProjectRailOutline';

/** Matches a project by its name, its folder, its agents or what it waits for. */
export function filterProjects(
  projects: Project[],
  query: string,
  agentsByProject: ReadonlyMap<string, Agent[]>,
  attentionByProject: ReadonlyMap<string, ProjectOutlineAttention>,
): Project[] {
  const q = query.trim().toLowerCase();
  if (!q) return projects;
  const hit = (value?: string) => (value || '').toLowerCase().includes(q);
  return projects.filter((project) => {
    if (hit(project.name || project.id) || hit(project.canonical_path)) return true;
    const agents = agentsByProject.get(project.id) ?? [];
    if (agents.some((agent) => hit(agent.name) || hit(agent.role))) return true;
    const attention = attentionByProject.get(project.id);
    return [...(attention?.needsYou ?? []), ...(attention?.failed ?? [])].some(
      (item) => hit(item.summary) || hit(item.question),
    );
  });
}
