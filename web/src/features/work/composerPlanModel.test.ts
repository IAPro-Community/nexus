import { describe, expect, it } from 'vitest';
import { composerAiMissedLastTurn, composerPlanSections } from './composerPlanModel';
import { catalogSkillMatches, orderSkillProposals } from './composerSkillModel';
import type {
  ComposerSessionView,
  ComposerSkillCatalogItem,
  ComposerSkillProposal,
} from '../../types';

const view = (brief: object, turns: object[] | null = null) =>
  ({ session: { id: 's' }, brief, turns }) as unknown as ComposerSessionView;

describe('composerPlanSections', () => {
  it('shows only the parts that were filled in, once each', () => {
    const sections = composerPlanSections(
      view({
        goal: 'Exportar PDF',
        quality: { acceptance_criteria: ['Abre no leitor', 'Abre no leitor'], testing: null },
        decisions: null,
        risks: [],
        recommendations: [
          { value: 'Reusar o gerador', status: 'PROPOSED' },
          { value: 'Trocar tudo', status: 'DISMISSED' },
        ],
      }),
    );
    expect(sections).toEqual([
      { id: 'goal', lines: ['Exportar PDF'] },
      { id: 'criteria', lines: ['Abre no leitor'] },
      { id: 'recommendations', lines: ['Reusar o gerador'] },
    ]);
  });
});

describe('composerAiMissedLastTurn', () => {
  const missed = {
    role: 'ASSISTANT',
    content: 'Inteligência local indisponível nesta rodada; continuei com o brief atual.',
  };
  it('warns only while the last answer came without the AI', () => {
    expect(composerAiMissedLastTurn(view({}, [missed]))).toBe(true);
    expect(composerAiMissedLastTurn(view({}, [missed, { role: 'ASSISTANT', content: 'Ok' }]))).toBe(
      false,
    );
    expect(composerAiMissedLastTurn(view({}))).toBe(false);
  });
});

describe('skills in the plan', () => {
  const proposal = (skill_id: string, state: string, recommendation_score = 0) =>
    ({ skill_id, state, recommendation_score }) as ComposerSkillProposal;
  it('puts what is in use first and never offers it again', () => {
    const skills = [
      proposal('b', 'SUGGESTED', 9),
      proposal('no', 'REJECTED'),
      proposal('a', 'ACCEPTED'),
    ];
    expect(orderSkillProposals(skills, '').map((s) => s.skill_id)).toEqual(['a', 'b', 'no']);
    const catalog = [
      { id: 'a', name: 'test a' },
      { id: 'c', name: 'test c' },
    ] as ComposerSkillCatalogItem[];
    expect(catalogSkillMatches(catalog, skills, 'test').map((s) => s.id)).toEqual(['c']);
    expect(catalogSkillMatches(catalog, skills, 't')).toEqual([]);
  });
});
