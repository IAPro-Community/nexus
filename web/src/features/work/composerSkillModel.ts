import type { ComposerSkillCatalogItem, ComposerSkillProposal } from '../../types';
import { asStringArray } from '../../lib/safeArray';

const PRIORITY = ['SUGGESTED', 'ACCEPTED', 'APPLIED'];
const has = (values: Array<string | undefined>, query: string) =>
  values.some((value) => value?.toLowerCase().includes(query.toLowerCase()));

/** What is already in the plan first, then the best suggestions. */
export function orderSkillProposals(
  skills: ComposerSkillProposal[],
  query: string,
): ComposerSkillProposal[] {
  return skills
    .filter(
      (skill) =>
        !query || has([skill.skill_id, skill.source, skill.reason, skill.applicability], query),
    )
    .sort(
      (left, right) =>
        PRIORITY.indexOf(right.state) - PRIORITY.indexOf(left.state) ||
        Number(right.recommendation_score || 0) - Number(left.recommendation_score || 0) ||
        left.skill_id.localeCompare(right.skill_id),
    );
}

/** Catalog skills that match the search and are not in the plan yet. */
export function catalogSkillMatches(
  catalog: ComposerSkillCatalogItem[],
  skills: ComposerSkillProposal[],
  query: string,
): ComposerSkillCatalogItem[] {
  if (query.length < 2) return [];
  const known = new Set(skills.map(({ skill_id }) => skill_id));
  return catalog
    .filter(({ id }) => !known.has(id))
    .filter((item) =>
      has(
        [
          item.id,
          item.name,
          item.description,
          item.source,
          ...asStringArray(item.capabilities),
          ...asStringArray(item.triggers),
        ],
        query,
      ),
    )
    .slice(0, 8);
}
