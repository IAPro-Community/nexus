import type { MaestroSkill } from '../../types';

/** Text for an agent, not for the screen: the skill contract, or one built from its facts. */
export const skillPrompt = (skill: MaestroSkill) =>
  skill.prompt?.trim() ||
  [
    `Use the Maestro skill "${skill.name || skill.id}" for this task.`,
    skill.description,
    skill.triggers?.length ? `Relevant triggers: ${skill.triggers.join(', ')}` : '',
    'Respect the skill risk level, project instructions, verification requirements, and rollback constraints.',
  ]
    .filter(Boolean)
    .join('\n\n');

export const skillCategory = (skill: MaestroSkill) => (skill.category || '').toLowerCase();

export function matchesSkill(skill: MaestroSkill, query: string) {
  const needle = query.trim().toLowerCase();
  return [
    skill.name,
    skill.id,
    skill.description,
    ...(skill.triggers ?? []),
    ...(skill.aliases ?? []),
  ]
    .filter(Boolean)
    .some((text) => String(text).toLowerCase().includes(needle));
}
