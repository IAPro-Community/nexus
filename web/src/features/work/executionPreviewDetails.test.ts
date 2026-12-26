import type { TFunction } from 'i18next';
import { describe, expect, it } from 'vitest';
import type { PlanExecutionPreview, StepExecutionPreview } from '../../types';
import {
  planBlockers,
  previewAccount,
  previewAgent,
  previewBlockers,
  previewWarnings,
} from './executionPreviewDetails';

const t = ((key: string, data?: { role?: string }) =>
  data?.role ? `${key}(${data.role})` : key) as unknown as TFunction;
const step = (extra: object = {}) =>
  ({
    package_id: 'a',
    title: 'Step A',
    ready: false,
    agent: { reason: '' },
    resource: { reason: '' },
    model: { reason: '', evidence: 'UNKNOWN' },
    ...extra,
  }) as StepExecutionPreview;

describe('execution preview', () => {
  it('translates known reasons, once each, and keeps the others', () => {
    const blocked = step({
      blockers: ['no provider accounts discovered', 'No provider accounts discovered.', 'Quota'],
    });
    expect(previewBlockers(blocked, t)).toEqual(['flow.blocker.noAccounts', 'Quota']);
    expect(previewBlockers(step({ blockers: null }), t)).toEqual([]);
    expect(previewBlockers(undefined, t)).toEqual([]);
  });

  it('lists only the plan reasons that no step already shows', () => {
    const preview = {
      steps: [step({ blockers: ['Quota'] })],
      blockers: ['Step A: Quota', 'Open decision'],
    } as unknown as PlanExecutionPreview;
    expect(planBlockers(preview, t)).toEqual(['Open decision']);
    expect(planBlockers({ ...preview, blockers: undefined }, t)).toEqual([]);
  });

  it('translates the cost notices', () => {
    const preview = {
      warnings: ['Budget headroom is unverified: API-equivalent estimates.', 'Other'],
    } as unknown as PlanExecutionPreview;
    expect(previewWarnings(preview, t)).toEqual(['flow.costNotice.unknown', 'Other']);
    expect(previewWarnings(null, t)).toEqual([]);
  });

  it('names the agent and account only when the server chose them', () => {
    expect(previewAgent(step(), t)).toBe('');
    expect(previewAgent(step({ agent: { will_create: true, role: 'QA' } }), t)).toBe(
      'flow.execution.newAgent(QA)',
    );
    expect(previewAccount(step())).toBe('');
    expect(previewAccount(step({ resource: { provider: 'codex', profile: 'work' } }))).toBe(
      'codex / work',
    );
  });
});
