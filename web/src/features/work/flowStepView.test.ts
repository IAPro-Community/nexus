import { describe, expect, it } from 'vitest';
import type { FlowDraftModel, FlowStepModel } from './flowModel';
import { dependencyNumbers, numberedSteps, stepChanges, stopsAtLimit } from './flowStepView';

const step = (id: string, dependencies: string[] = [], extra: Partial<FlowStepModel> = {}) =>
  ({
    id,
    title: id,
    goal: '',
    dependencies,
    acceptanceCriteria: [],
    verificationRequirements: [],
    relevantPaths: [],
    role: '',
    ...extra,
  }) as unknown as FlowStepModel;
const flow = (...steps: FlowStepModel[]) =>
  ({ steps, phases: [{ id: 'p', title: 'p', order: 1 }] }) as unknown as FlowDraftModel;

describe('flow steps on screen', () => {
  it('numbers steps in the order they run and lists what each one waits for', () => {
    const shown = numberedSteps(flow(step('c', ['b', 'a']), step('a'), step('b')));
    expect(shown.map((item) => item.step.id)).toEqual(['a', 'b', 'c']);
    expect(shown[2].after).toEqual([1, 2]);
  });

  it('keeps the saved order when the plan has a cycle', () => {
    const shown = numberedSteps(flow(step('b', ['a']), step('a', ['b'])));
    expect(shown.map((item) => item.step.id)).toEqual(['b', 'a']);
  });

  it('ignores dependencies that are not in the plan', () => {
    expect(dependencyNumbers(['gone', 'a'], ['a'])).toEqual([1]);
  });

  it('only says a step stops when it is fixed to one account', () => {
    expect(stopsAtLimit(step('a', [], { resourcePolicy: 'MANUAL', profile: 'work' }))).toBe(true);
    expect(stopsAtLimit(step('a', [], { resourcePolicy: 'MANUAL' }))).toBe(false);
    expect(stopsAtLimit(step('a', [], { resourcePolicy: 'AUTO', profile: 'work' }))).toBe(false);
  });

  it('lists only the fields that changed', () => {
    const before = step('a', [], { goal: 'Old', acceptanceCriteria: ['x'] });
    expect(stepChanges(before, { ...before, goal: 'New' })).toEqual([
      { field: 'goal', before: 'Old', now: 'New' },
    ]);
  });
});
