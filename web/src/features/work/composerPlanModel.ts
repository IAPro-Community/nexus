import type { ComposerSessionView, ComposerTurn } from '../../types';
import { asArray, asStringArray } from '../../lib/safeArray';
import { composerConstraintLines, composerExpectedOutcome } from './composerModel';

export type PlanSection = { id: string; lines: string[] };

const texts = (items: unknown): string[] =>
  asArray<string | { value?: string; status?: string }>(items)
    .filter((item) => typeof item === 'string' || item?.status !== 'DISMISSED')
    .map((item) => (typeof item === 'string' ? item : item?.value || ''))
    .filter(Boolean);

/** What the plan already says, in reading order. A part nobody filled in is left out. */
export function composerPlanSections(view: ComposerSessionView): PlanSection[] {
  const { brief } = view;
  const criteria = asStringArray(brief.quality?.acceptance_criteria ?? brief.success_criteria);
  const outcome = composerExpectedOutcome(view);
  const sections: PlanSection[] = [
    { id: 'goal', lines: brief.goal ? [brief.goal] : [] },
    // Without its own definition of done the outcome only repeats the criteria.
    { id: 'expected', lines: outcome && outcome !== criteria.join(' · ') ? [outcome] : [] },
    { id: 'criteria', lines: criteria },
    { id: 'scope', lines: asStringArray(brief.scope?.in_scope) },
    { id: 'outOfScope', lines: asStringArray(brief.scope?.out_of_scope) },
    { id: 'constraints', lines: composerConstraintLines(view) },
    { id: 'decisions', lines: asStringArray(brief.decisions) },
    {
      id: 'tests',
      lines: [
        ...asStringArray(brief.quality?.testing),
        ...asStringArray(brief.quality?.verification),
      ],
    },
    { id: 'risks', lines: asStringArray(brief.risks) },
    { id: 'assumptions', lines: texts(brief.assumptions) },
    {
      id: 'recommendations',
      lines: [...texts(brief.recommendations), ...asStringArray(brief.alternatives)],
    },
  ];
  return sections
    .map(({ id, lines }) => ({ id, lines: [...new Set(lines)] }))
    .filter(({ lines }) => lines.length > 0);
}

/** The server answers with the plan it had when the AI fails, and says so only in the reply. */
export function composerAiMissedLastTurn(view: ComposerSessionView): boolean {
  const last = asArray<ComposerTurn>(view.turns).at(-1);
  return last?.role === 'ASSISTANT' && last.content.startsWith('Inteligência local indisponível');
}
